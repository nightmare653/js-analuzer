package analyzer

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
)

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func uniqueSorted(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

func appendUnique(dst []string, vals ...string) []string {
	seen := map[string]bool{}
	for _, d := range dst {
		seen[d] = true
	}
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if !seen[v] {
			seen[v] = true
			dst = append(dst, v)
		}
	}
	return dst
}

// indexToLineCol returns 1-based line and col
func indexToLineCol(s string, idx int) (int, int) {
	if idx < 0 {
		return 1, 1
	}
	line := 1
	col := 1
	for i, r := range s {
		if i >= idx {
			break
		}
		if r == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

func excerptAround(s string, start, end int) string {
	const window = 90
	if start < 0 {
		start = 0
	}
	if end > len(s) {
		end = len(s)
	}
	a := start - window
	b := end + window
	if a < 0 {
		a = 0
	}
	if b > len(s) {
		b = len(s)
	}
	ex := s[a:b]
	ex = strings.ReplaceAll(ex, "\r", " ")
	// keep newlines minimal
	ex = strings.ReplaceAll(ex, "\n", " ")
	if len(ex) > 280 {
		ex = ex[:280] + "..."
	}
	return ex
}
