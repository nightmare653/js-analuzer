package analyzer

import "strings"

// Very lightweight “prettify” for better regex extraction on minified bundles.
// Not a full JS parser — but helps visibility and endpoint extraction.
func cheapBeautify(js string) string {
	var b strings.Builder
	b.Grow(len(js) + len(js)/10)

	inStr := byte(0) // ', ", `
	escape := false

	for i := 0; i < len(js); i++ {
		ch := js[i]

		if inStr != 0 {
			b.WriteByte(ch)
			if escape {
				escape = false
				continue
			}
			if ch == '\\' {
				escape = true
				continue
			}
			if ch == inStr {
				inStr = 0
			}
			continue
		}

		if ch == '"' || ch == '\'' || ch == '`' {
			inStr = ch
			b.WriteByte(ch)
			continue
		}

		b.WriteByte(ch)

		// insert newlines after common separators
		if ch == ';' || ch == '{' || ch == '}' {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func looksMinified(js string) bool {
	// heuristic: very long lines, low newline count relative to size
	if len(js) < 1500 {
		return false
	}
	newlines := strings.Count(js, "\n")
	if newlines == 0 {
		return true
	}
	if len(js)/newlines > 2000 { // average line length huge
		return true
	}
	return false
}
