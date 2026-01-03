package analyzer

import (
	"strings"
)

func handleSourceMaps(rep *FileReport, fetchedURL string, rawJS string, cfg Config) {
	refs := detectSourceMapReferences(rawJS)
	if len(refs) > 0 {
		rep.Extracted.SourceMap.Referenced = appendUnique(rep.Extracted.SourceMap.Referenced, refs...)
	}

	// probe app.js.map if no refs
	probeURL := fetchedURL + ".map"
	if cfg.EnableHead {
		if status, _, err := headURL(probeURL, cfg); err == nil && status >= 200 && status < 400 {
			rep.Extracted.SourceMap.Probed = appendUnique(rep.Extracted.SourceMap.Probed, probeURL)
		}
	}

	// decide map urls to try
	var mapURLs []string
	for _, r := range refs {
		mapURLs = append(mapURLs, resolveURL(fetchedURL, r))
	}
	if len(mapURLs) == 0 {
		mapURLs = append(mapURLs, probeURL)
	}
	mapURLs = uniqueSorted(mapURLs)

	for _, mu := range mapURLs {
		fr, err := fetchURL(mu, cfg)
		if err != nil || fr.StatusCode < 200 || fr.StatusCode >= 400 {
			continue
		}

		sm, ok := parseSourceMapBytes(fr.Bytes)
		if !ok {
			continue
		}

		rep.Extracted.SourceMap.Downloaded = appendUnique(rep.Extracted.SourceMap.Downloaded, mu)

		if len(sm.Sources) > 0 {
			rep.Extracted.SourceMap.Sources = appendUnique(rep.Extracted.SourceMap.Sources, sm.Sources...)
		}

		// analyze sourcesContent if available
		if len(sm.SourcesContent) > 0 {
			rep.Findings = append(rep.Findings, Finding{
				Severity:    SevHigh,
				Category:    "Source Maps",
				Title:       "Source map accessible (may expose original source code)",
				Evidence:    mu,
				Confidence:  "HIGH",
				Impact:      "Sourcemaps can reveal original code, endpoints, comments, keys, and internal logic.",
				HowToVerify: "Download the map file and inspect 'sourcesContent' and referenced sources.",
				Remediation: "Disable public sourcemaps in production or restrict access; audit build pipelines.",
			})

			// scan each embedded source quickly (no recursion beyond same AnalyzeJSBytes)
			max := len(sm.SourcesContent)
			if max > 30 {
				max = 30
			}
			for i := 0; i < max; i++ {
				srcText := sm.SourcesContent[i]
				if strings.TrimSpace(srcText) == "" {
					continue
				}
				// run a small subset: patterns/sinks/extraction for embedded sources
				embedded := AnalyzeJSBytes("sourcemap:"+mu, "sourcemap_source", "", 0, []byte(srcText), cfg)
				// merge top findings (cap)
				for _, f := range embedded.Findings {
					rep.Findings = append(rep.Findings, f)
					if len(rep.Findings) > 120 {
						break
					}
				}
				rep.Extracted.Notes = appendUnique(rep.Extracted.Notes, "Analyzed sourcemap embedded sources (up to 30).")
				break
			}
		}
		break
	}
}
