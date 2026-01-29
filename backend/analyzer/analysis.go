// Package analyzer provides JavaScript static analysis capabilities for security reconnaissance.
// It performs pattern matching for secrets, cloud service exposure, vulnerable code patterns,
// and generates security findings reports.
//
// Core functionality includes:
// - Secret and credential detection (AWS, GCP, Stripe, private keys, etc.)
// - AWS Cognito pool identification and configuration discovery
// - Source map probing and reverse-mapping to original source code
// - Asset graph resolution (following JavaScript imports and dynamic chunks)
// - Rate limiting and per-host concurrency controls for safe scanning
// - Cache management for improved performance on repeated analyses
package analyzer

import (
	"context"
	"errors"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

type Config struct {
	FetchTimeout        time.Duration
	MaxFetchBytes       int64
	MaxRedirects        int
	UserAgent           string
	Concurrency         int
	EnableHead          bool
	EnableAssetGraph    bool
	AssetGraphMaxDepth  int
	AssetGraphMaxAssets int
	EnableSourceMap     bool
	EnableHeaderCheck   bool

	// --- Safety / Throttling (NEW) ---
	RPS                float64
	Burst              int
	PerHostConcurrency int
	MaxRetries         int
	BackoffBase        time.Duration
}

type TargetResult struct {
	Target       string    `json:"target"`
	StatusCode   int       `json:"status_code"`
	RequestsHint string    `json:"requests_hint"`
	Checked      []string  `json:"checked"`
	Findings     []Finding `json:"findings"`
	Error        string    `json:"error,omitempty"`

	// NEW:
	RequestsTotal     int            `json:"requests_total"`
	RetriesTotal      int            `json:"retries_total"`
	RateLimitedEvents int            `json:"rate_limited_events"`
	ElapsedMs         int64          `json:"elapsed_ms"`
	RequestsByHost    map[string]int `json:"requests_by_host"`
}

func DefaultConfig() Config {
	return Config{
		FetchTimeout:        25 * time.Second,
		MaxFetchBytes:       10 << 20,
		MaxRedirects:        5,
		UserAgent:           "JS-Analyzer/2.0 (defensive-security)",
		Concurrency:         6,
		EnableHead:          true,
		EnableAssetGraph:    true,
		AssetGraphMaxDepth:  2,
		AssetGraphMaxAssets: 30,
		EnableSourceMap:     true,
		EnableHeaderCheck:   true,

		// --- Safety defaults ---
		RPS:                1.0,
		Burst:              2,
		PerHostConcurrency: 1,
		MaxRetries:         1,
		BackoffBase:        900 * time.Millisecond,
	}
}

var globalCache = NewCache("./cache")

func AnalyzeFromURLs(ctx context.Context, urls []string, cfg Config) ([]FileReport, []error) {
	type job struct{ u string }
	jobs := make(chan job)
	results := make(chan FileReport)
	errs := make(chan error)

	var wg sync.WaitGroup
	worker := func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case j, ok := <-jobs:
				if !ok {
					return
				}
				reps, e := analyzeURLWithGraph(j.u, cfg)
				if e != nil {
					select {
					case errs <- e:
					case <-ctx.Done():
						return
					}
					continue
				}
				for _, r := range reps {
					select {
					case results <- r:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}

	n := cfg.Concurrency
	if n < 1 {
		n = 4
	}
	wg.Add(n)
	for i := 0; i < n; i++ {
		go worker()
	}

	go func() {
		for _, u := range urls {
			jobs <- job{u: u}
		}
		close(jobs)
		wg.Wait()
		close(results)
		close(errs)
	}()

	var reps []FileReport
	var allErrs []error

	for results != nil || errs != nil {
		select {
		case r, ok := <-results:
			if !ok {
				results = nil
				continue
			}
			reps = append(reps, r)
		case e, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			allErrs = append(allErrs, e)
		}
	}

	sort.Slice(reps, func(i, j int) bool { return reps[i].Source < reps[j].Source })
	return reps, allErrs
}

func analyzeURLWithGraph(u string, cfg Config) ([]FileReport, error) {
	u = strings.TrimSpace(u)
	if u == "" {
		return nil, errors.New("empty url")
	}
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		u = "https://" + u
	}
	pu, err := url.Parse(u)
	if err != nil || pu.Scheme == "" || pu.Host == "" {
		return nil, errors.New("invalid url: " + u)
	}

	seen := map[string]bool{}
	var queue []struct {
		url   string
		depth int
	}
	queue = append(queue, struct {
		url   string
		depth int
	}{url: u, depth: 0})

	var reports []FileReport
	var assetsDiscovered []string
	var assetsFetched []string

	for len(queue) > 0 && len(assetsFetched) < cfg.AssetGraphMaxAssets {
		cur := queue[0]
		queue = queue[1:]

		if seen[cur.url] {
			continue
		}
		seen[cur.url] = true
		assetsFetched = append(assetsFetched, cur.url)

		fr, err := fetchURL(cur.url, cfg)
		if err != nil {
			return reports, err
		}

		name := pathNameFromURL(cur.url)
		rep := AnalyzeJSBytes("url:"+cur.url, name, fr.URL, fr.StatusCode, fr.Bytes, cfg)
		rep.Extracted.AssetGraph.Depth = cfg.AssetGraphMaxDepth
		rep.Extracted.AssetGraph.MaxAssets = cfg.AssetGraphMaxAssets
		rep.Extracted.AssetGraph.AssetsFetched = uniqueSorted(assetsFetched)

		// header check
		if cfg.EnableHeaderCheck {
			rep.Extracted.SecurityHeaderNotes = append(rep.Extracted.SecurityHeaderNotes, checkSecurityHeaders(cur.url, fr.Headers)...)
			if len(rep.Extracted.SecurityHeaderNotes) > 0 {
				rep.Findings = append(rep.Findings, Finding{
					Severity:    SevInfo,
					Category:    "Security Headers",
					Title:       "Security header observations for origin",
					Evidence:    strings.Join(rep.Extracted.SecurityHeaderNotes, " | "),
					Confidence:  "HIGH",
					Impact:      "Missing or weak headers can increase XSS/clickjacking/transport downgrade risk.",
					HowToVerify: "Verify at the origin response headers (not CDN-only) and confirm policy correctness.",
					Remediation: "Add/strengthen CSP, HSTS, X-Frame-Options or frame-ancestors, X-Content-Type-Options, Referrer-Policy.",
				})
			}
		}

		reports = append(reports, rep)

		if cfg.EnableAssetGraph && cur.depth < cfg.AssetGraphMaxDepth {
			// Discover next JS assets (chunks/imports)
			jsText := string(fr.Bytes)
			if rep.MinifiedLikely {
				jsText = cheapBeautify(jsText)
			}
			next := discoverJSAssets(fr.URL, jsText)
			if len(next) > 0 {
				assetsDiscovered = appendUnique(assetsDiscovered, next...)
				for _, nurl := range next {
					if nurl == "" || seen[nurl] {
						continue
					}
					queue = append(queue, struct {
						url   string
						depth int
					}{url: nurl, depth: cur.depth + 1})
				}
			}
		}
	}

	// annotate asset graph summary into each report (same run context)
	ad := uniqueSorted(assetsDiscovered)
	for i := range reports {
		reports[i].Extracted.AssetGraph.AssetsDiscovered = ad
		reports[i].Extracted.AssetGraph.AssetsFetched = uniqueSorted(assetsFetched)
	}

	return reports, nil
}

func pathNameFromURL(u string) string {
	pu, err := url.Parse(u)
	if err != nil || pu.Path == "" {
		return "remote.js"
	}
	p := pu.Path
	if strings.HasSuffix(p, "/") {
		return "remote.js"
	}
	parts := strings.Split(p, "/")
	name := parts[len(parts)-1]
	if name == "" {
		return "remote.js"
	}
	return name
}

func AnalyzeJSBytes(source, name, fetchedURL string, status int, b []byte, cfg Config) FileReport {
	sha := sha256Hex(b)
	if cached, ok := globalCache.Get(sha); ok {
		// keep source/name/url/status updated for this run
		cached.Source = source
		cached.Name = name
		cached.FetchedURL = fetchedURL
		cached.FetchStatus = status
		return cached
	}

	textRaw := string(b)
	minLikely := looksMinified(textRaw)
	text := textRaw
	if minLikely {
		text = cheapBeautify(textRaw)
	}

	rep := FileReport{
		Source:         source,
		Name:           name,
		FetchedURL:     fetchedURL,
		FetchStatus:    status,
		SizeBytes:      len(b),
		SHA256:         sha,
		AnalyzedAt:     time.Now(),
		ChecksRun:      Checklist(),
		MinifiedLikely: minLikely,
		EntropyHint:    entropyHint(textRaw),
	}

	// Patterns + sinks
	patterns, sinks := buildPatterns()

	for _, p := range patterns {
		loc := p.Regex.FindStringIndex(text)
		if loc == nil {
			continue
		}
		line, col := indexToLineCol(text, loc[0])

		ev := excerptAround(text, loc[0], loc[1])
		rep.Findings = append(rep.Findings, Finding{
			Severity:    p.Severity,
			Category:    p.Category,
			Title:       p.Name,
			Evidence:    ev,
			Location:    formatLoc(line, col),
			Confidence:  p.Confidence,
			Impact:      p.Impact,
			HowToVerify: p.Verify,
			Remediation: p.Remediation,
		})

		// cloud refs extraction
		if p.Category == "Cloud" {
			rep.Extracted.CloudRefs = appendUnique(rep.Extracted.CloudRefs, p.Regex.FindAllString(textRaw, 50)...)
		}
	}

	for _, s := range sinks {
		loc := s.Regex.FindStringIndex(text)
		if loc == nil {
			continue
		}
		line, col := indexToLineCol(text, loc[0])
		rep.Findings = append(rep.Findings, Finding{
			Severity:    s.Severity,
			Category:    "Dangerous JS Sinks",
			Title:       s.Name,
			Evidence:    excerptAround(text, loc[0], loc[1]),
			Location:    formatLoc(line, col),
			Confidence:  "MEDIUM",
			Impact:      s.Impact,
			HowToVerify: s.Verify,
			Remediation: s.Remediation,
		})
	}

	// Anti-pattern checks (client-side)
	antiPatternChecks(&rep, text)

	// Extract endpoints/urls/params + buckets + risk hints
	extractNetworkArtifacts(&rep, text)

	// Cognito extraction + safe helper commands
	extractCognito(&rep, text)

	// library fingerprint + versions + local risk hints
	fingerprintLibraries(&rep, textRaw)

	// Source map reference + probe + download + analyze sourcesContent
	if cfg.EnableSourceMap && fetchedURL != "" {
		handleSourceMaps(&rep, fetchedURL, textRaw, cfg)
	}

	// Framework-specific checks
	frameworkSpecificChecks(&rep, textRaw)

	// Summarize and score
	buildSummary(&rep)

	// normalize
	rep.Extracted.URLs = uniqueSorted(rep.Extracted.URLs)
	rep.Extracted.Hosts = uniqueSorted(rep.Extracted.Hosts)
	rep.Extracted.WebSockets = uniqueSorted(rep.Extracted.WebSockets)
	rep.Extracted.Endpoints = uniqueSorted(rep.Extracted.Endpoints)
	rep.Extracted.QueryParameters = uniqueSorted(rep.Extracted.QueryParameters)
	rep.Extracted.LibraryFingerprints = uniqueSorted(rep.Extracted.LibraryFingerprints)
	rep.Extracted.LibraryVersions = uniqueSorted(rep.Extracted.LibraryVersions)
	rep.Extracted.CloudRefs = uniqueSorted(rep.Extracted.CloudRefs)

	rep.Extracted.Cognito.Regions = uniqueSorted(rep.Extracted.Cognito.Regions)
	rep.Extracted.Cognito.UserPoolIDs = uniqueSorted(rep.Extracted.Cognito.UserPoolIDs)
	rep.Extracted.Cognito.IdentityPoolIDs = uniqueSorted(rep.Extracted.Cognito.IdentityPoolIDs)
	rep.Extracted.Cognito.AppClientIDs = uniqueSorted(rep.Extracted.Cognito.AppClientIDs)
	rep.Extracted.Cognito.AuthFlows = uniqueSorted(rep.Extracted.Cognito.AuthFlows)
	rep.Extracted.Cognito.IDPEndpoints = uniqueSorted(rep.Extracted.Cognito.IDPEndpoints)

	globalCache.Set(sha, rep)
	return rep
}

func buildSummary(rep *FileReport) {
	var c, h, m, l, i int
	for _, f := range rep.Findings {
		switch f.Severity {
		case SevCritical:
			c++
		case SevHigh:
			h++
		case SevMedium:
			m++
		case SevLow:
			l++
		default:
			i++
		}
	}
	total := len(rep.Findings)
	score := c*28 + h*16 + m*8 + l*3 + i*1
	if score > 100 {
		score = 100
	}
	rep.Summary = Summary{
		Score:    score,
		Critical: c,
		High:     h,
		Medium:   m,
		Low:      l,
		Info:     i,
		Total:    total,
	}
}
