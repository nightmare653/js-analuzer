package analyzer

import (
	"math"
	"regexp"
	"strings"
)

func MustRegex(pattern string) *regexp.Regexp {
	return regexp.MustCompile(pattern)
}

func formatLoc(line, col int) string {
	return "line:" + itoa(line) + " col:" + itoa(col)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + (n % 10))
		n /= 10
	}
	return sign + string(b[i:])
}

func entropyHint(s string) string {
	// quick heuristic: character distribution
	if len(s) < 2000 {
		return ""
	}
	freq := make(map[byte]int)
	for i := 0; i < len(s); i++ {
		freq[s[i]]++
	}
	var ent float64
	n := float64(len(s))
	for _, c := range freq {
		p := float64(c) / n
		ent += -p * math.Log2(p)
	}
	if ent > 5.1 {
		return "High entropy (possible minified/packed/obfuscated)"
	}
	if ent > 4.5 {
		return "Moderate entropy"
	}
	return "Low entropy"
}

func antiPatternChecks(rep *FileReport, text string) {
	// localStorage token patterns
	reLS := regexp.MustCompile(`(?i)localStorage\.setItem\s*\(\s*["'][^"']*(token|jwt|auth)["']`)
	if loc := reLS.FindStringIndex(text); loc != nil {
		l, c := indexToLineCol(text, loc[0])
		rep.Findings = append(rep.Findings, Finding{
			Severity:    SevMedium,
			Category:    "Client-side Anti-Patterns",
			Title:       "Token stored in localStorage (heuristic)",
			Evidence:    excerptAround(text, loc[0], loc[1]),
			Location:    formatLoc(l, c),
			Confidence:  "MEDIUM",
			Impact:      "Tokens in localStorage are accessible to XSS and browser extensions; increases account takeover risk if XSS exists.",
			HowToVerify: "Confirm this code runs in production and stores real auth tokens. Check whether tokens are HttpOnly cookies instead.",
			Remediation: "Prefer HttpOnly Secure cookies for session tokens; minimize token lifetime; apply strict CSP and XSS mitigations.",
		})
	}

	// postMessage receiver origin check missing (very heuristic)
	if strings.Contains(text, "addEventListener(\"message\"") || strings.Contains(text, "addEventListener('message'") {
		// if code uses event.origin checks?
		if !strings.Contains(text, ".origin") {
			rep.Findings = append(rep.Findings, Finding{
				Severity:    SevLow,
				Category:    "Client-side Anti-Patterns",
				Title:       "postMessage receiver without obvious origin validation (heuristic)",
				Confidence:  "LOW",
				Impact:      "If a message handler processes attacker-controlled messages without origin checks, it can lead to data leakage or DOM XSS.",
				HowToVerify: "Manually review message handler logic to confirm origin checks and schema validation exist.",
				Remediation: "Validate event.origin against allowlist and enforce message schema validation.",
			})
		}
	}
}

func frameworkSpecificChecks(rep *FileReport, text string) {
	libs := strings.Join(rep.Extracted.LibraryFingerprints, " | ")

	if strings.Contains(libs, "Next.js") {
		// Next.js public env variable hints
		if strings.Contains(text, "NEXT_PUBLIC_") {
			rep.Findings = append(rep.Findings, Finding{
				Severity:    SevInfo,
				Category:    "Framework Checks",
				Title:       "Next.js public env variables found (NEXT_PUBLIC_*)",
				Confidence:  "HIGH",
				Impact:      "NEXT_PUBLIC_* variables are embedded into client bundles and are publicly visible.",
				HowToVerify: "Review what values are exposed (endpoints, IDs, feature flags). Confirm no secrets are included.",
				Remediation: "Ensure only non-sensitive config is exposed; keep secrets server-side.",
			})
		}
	}

	if strings.Contains(libs, "Angular") {
		if strings.Contains(text, "environment") && (strings.Contains(text, "production") || strings.Contains(text, "staging")) {
			rep.Findings = append(rep.Findings, Finding{
				Severity:    SevInfo,
				Category:    "Framework Checks",
				Title:       "Angular environment/config hints detected (heuristic)",
				Confidence:  "LOW",
				Impact:      "May reveal API base URLs, feature flags, or staging endpoints.",
				HowToVerify: "Check extracted endpoints/hosts for staging domains and confirm exposure isn’t unintended.",
				Remediation: "Avoid shipping sensitive env values; ensure staging endpoints are protected.",
			})
		}
	}
}

func checkSecurityHeaders(targetURL string, hdrs map[string][]string) []string {
	notes := []string{}
	get := func(k string) string {
		v := hdrs[k]
		if len(v) == 0 {
			// case-insensitive fallback
			for kk, vv := range hdrs {
				if strings.EqualFold(kk, k) && len(vv) > 0 {
					return vv[0]
				}
			}
			return ""
		}
		return v[0]
	}

	if get("Content-Security-Policy") == "" {
		notes = append(notes, "Missing Content-Security-Policy (CSP)")
	}
	if get("Strict-Transport-Security") == "" && strings.HasPrefix(targetURL, "https://") {
		notes = append(notes, "Missing HSTS (Strict-Transport-Security)")
	}
	if get("X-Frame-Options") == "" && get("Content-Security-Policy") == "" {
		notes = append(notes, "No X-Frame-Options or CSP frame-ancestors (clickjacking risk)")
	}
	if get("X-Content-Type-Options") == "" {
		notes = append(notes, "Missing X-Content-Type-Options: nosniff")
	}
	if get("Referrer-Policy") == "" {
		notes = append(notes, "Missing Referrer-Policy")
	}
	return notes
}
