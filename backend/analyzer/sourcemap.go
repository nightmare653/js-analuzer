package analyzer

import (
	"encoding/json"
	"strings"
)

type sourceMap struct {
	Version        int      `json:"version"`
	Sources        []string `json:"sources"`
	SourcesContent []string `json:"sourcesContent"`
	SourceRoot     string   `json:"sourceRoot"`
}

func detectSourceMapReferences(text string) []string {
	// //# sourceMappingURL=app.js.map
	re := `sourceMappingURL=([^\s*]+)`
	rx := MustRegex(re)
	m := rx.FindAllStringSubmatch(text, 20)
	var out []string
	for _, mm := range m {
		if len(mm) > 1 {
			out = append(out, strings.TrimSpace(mm[1]))
		}
	}
	return uniqueSorted(out)
}

func parseSourceMapBytes(b []byte) (sourceMap, bool) {
	var sm sourceMap
	if err := json.Unmarshal(b, &sm); err != nil {
		return sourceMap{}, false
	}
	return sm, true
}
