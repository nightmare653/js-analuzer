package analyzer

import (
	"regexp"
	"strings"
)

func discoverJSAssets(baseURL string, jsText string) []string {
	// Go/RE2 does NOT support backreferences (\1), so we avoid it.
	// We just capture anything ending in .js inside quotes.
	//
	// Matches:
	//  "chunk-abc123.js"
	//  '/assets/app.123.js?x=y'
	//  "_next/static/chunks/....js"
	re := regexp.MustCompile(`(?i)["']([^"'<>\\\s]+?\.js)(\?[^"'<>\\\s]*)?["']`)
	matches := re.FindAllStringSubmatch(jsText, 600)

	var assets []string
	for _, mm := range matches {
		if len(mm) < 2 {
			continue
		}
		ref := mm[1]
		if strings.HasPrefix(ref, "data:") {
			continue
		}
		assets = append(assets, resolveURL(baseURL, ref))
	}

	return uniqueSorted(assets)
}
