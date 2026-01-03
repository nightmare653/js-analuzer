package analyzer

import (
	"regexp"
	"strings"
)

func fingerprintLibraries(rep *FileReport, text string) {
	type hint struct {
		name string
		re   *regexp.Regexp
	}
	hints := []hint{
		{"React", regexp.MustCompile(`(?i)\breact\b|__REACT_DEVTOOLS_GLOBAL_HOOK__`)},
		{"Next.js", regexp.MustCompile(`(?i)\b__NEXT_DATA__\b|\bnext/router\b|\b_next/static\b`)},
		{"Angular", regexp.MustCompile(`(?i)\bangular\.module\b|\bngVersion\b`)},
		{"Vue", regexp.MustCompile(`(?i)\b__VUE_DEVTOOLS_GLOBAL_HOOK__\b|\bVue\.config\b`)},
		{"jQuery", regexp.MustCompile(`(?i)\bjQuery\b|\$\.\w+\(`)},
		{"webpack", regexp.MustCompile(`(?i)__webpack_require__|webpackJsonp`)},
		{"vite", regexp.MustCompile(`(?i)\bimport\.meta\b|\b__vite__\b`)},
		{"sourcemap hint", regexp.MustCompile(`(?i)sourceMappingURL=`)},
	}

	for _, h := range hints {
		if h.re.FindStringIndex(text) != nil {
			rep.Extracted.LibraryFingerprints = appendUnique(rep.Extracted.LibraryFingerprints, h.name)
		}
	}

	// crude version extraction patterns (best-effort)
	versionPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)\bjquery(?:\.min)?\.js\?v=([0-9.]+)`),
		regexp.MustCompile(`(?i)\breact(?:\.production\.min)?\.js\?v=([0-9.]+)`),
		regexp.MustCompile(`(?i)\bnext(?:\.min)?\.js\?v=([0-9.]+)`),
		regexp.MustCompile(`(?i)\bversion["']\s*[:=]\s*["']([0-9]+\.[0-9]+(?:\.[0-9]+)?)["']`),
	}
	for _, re := range versionPatterns {
		m := re.FindAllStringSubmatch(text, 10)
		for _, mm := range m {
			if len(mm) > 1 {
				rep.Extracted.LibraryVersions = appendUnique(rep.Extracted.LibraryVersions, mm[1])
			}
		}
	}

	// Local CVE hints (very small, non-exhaustive) — you can expand this list later.
	// This avoids web browsing and still gives useful warning hints.
	for _, v := range rep.Extracted.LibraryVersions {
		if strings.HasPrefix(v, "1.") { // common for old jQuery etc.
			rep.Findings = append(rep.Findings, Finding{
				Severity:    SevMedium,
				Category:    "Dependency Risk Hint",
				Title:       "Old dependency version detected (heuristic)",
				Evidence:    "Detected version: " + v,
				Confidence:  "LOW",
				Impact:      "Older JS libraries often have known security issues. Confirm exact library and version.",
				HowToVerify: "Confirm exact library file header or package metadata; compare against org-approved versions.",
				Remediation: "Upgrade to a maintained version; remove unused libraries; apply SRI and dependency scanning.",
			})
		}
	}
}
