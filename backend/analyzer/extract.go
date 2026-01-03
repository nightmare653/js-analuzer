package analyzer

import (
	"regexp"
	"strings"
)

func extractNetworkArtifacts(rep *FileReport, text string) {
	reURL := regexp.MustCompile(`https?://[^\s"'<>]+`)
	rep.Extracted.URLs = appendUnique(rep.Extracted.URLs, reURL.FindAllString(text, 300)...)

	reWS := regexp.MustCompile(`wss?://[^\s"'<>]+`)
	rep.Extracted.WebSockets = appendUnique(rep.Extracted.WebSockets, reWS.FindAllString(text, 200)...)

	reHost := regexp.MustCompile(`\b([a-z0-9-]+\.)+[a-z]{2,}\b`)
	rep.Extracted.Hosts = appendUnique(rep.Extracted.Hosts, reHost.FindAllString(text, 300)...)

	rePath := regexp.MustCompile(`(?i)(/api/[a-z0-9/_\-?&=.%]+|/graphql\b|/auth/[a-z0-9/_\-?&=.%]+|/admin\b|/v\d+/[a-z0-9/_\-?&=.%]+|/upload\b|/download\b|/files?\b|/checkout\b|/billing\b|/payments?\b)`)
	rep.Extracted.Endpoints = appendUnique(rep.Extracted.Endpoints, rePath.FindAllString(text, 300)...)

	// Params
	reParam := regexp.MustCompile(`(?i)\b(redirect|return|next|url|dest|destination|callback|continue|id|uid|user|email|q|query|search|token|code|state|scope|role|account|tenant|file|path|filename|template)\b`)
	pm := reParam.FindAllString(text, 400)
	for _, p := range pm {
		rep.Extracted.QueryParameters = appendUnique(rep.Extracted.QueryParameters, strings.ToLower(p))
	}

	// Bucket endpoints
	rep.Extracted.EndpointBuckets = bucketEndpoints(rep.Extracted.Endpoints)

	// Param risk hints
	rep.Extracted.ParamRiskHints = paramRiskHints(rep.Extracted.QueryParameters)

	// GraphQL
	if regexp.MustCompile(`(?i)\b/graphql\b`).FindStringIndex(text) != nil {
		rep.Extracted.GraphQLEndpoints = appendUnique(rep.Extracted.GraphQLEndpoints, "/graphql")
	}
}

func bucketEndpoints(endpoints []string) map[string][]string {
	b := map[string][]string{
		"auth":     {},
		"admin":    {},
		"upload":   {},
		"files":    {},
		"payments": {},
		"graphql":  {},
		"api":      {},
		"other":    {},
	}
	for _, e := range endpoints {
		le := strings.ToLower(e)
		switch {
		case strings.Contains(le, "/auth") || strings.Contains(le, "login") || strings.Contains(le, "oauth") || strings.Contains(le, "token"):
			b["auth"] = append(b["auth"], e)
		case strings.Contains(le, "/admin") || strings.Contains(le, "manage"):
			b["admin"] = append(b["admin"], e)
		case strings.Contains(le, "upload"):
			b["upload"] = append(b["upload"], e)
		case strings.Contains(le, "file") || strings.Contains(le, "download"):
			b["files"] = append(b["files"], e)
		case strings.Contains(le, "checkout") || strings.Contains(le, "billing") || strings.Contains(le, "payment"):
			b["payments"] = append(b["payments"], e)
		case strings.Contains(le, "graphql"):
			b["graphql"] = append(b["graphql"], e)
		case strings.Contains(le, "/api/") || strings.Contains(le, "/v1/") || strings.Contains(le, "/v2/") || strings.Contains(le, "/v3/"):
			b["api"] = append(b["api"], e)
		default:
			b["other"] = append(b["other"], e)
		}
	}
	for k, v := range b {
		b[k] = uniqueSorted(v)
	}
	return b
}

func paramRiskHints(params []string) map[string][]string {
	h := map[string][]string{
		"Open Redirect":      {},
		"SSRF":               {},
		"IDOR":               {},
		"XSS/Injection":      {},
		"Path Traversal/LFI": {},
		"SSTI":               {},
		"OAuth Misuse":       {},
	}

	for _, p := range params {
		switch p {
		case "redirect", "return", "next", "continue", "callback":
			h["Open Redirect"] = append(h["Open Redirect"], p)
			h["OAuth Misuse"] = append(h["OAuth Misuse"], p)
		case "url", "dest", "destination", "target":
			h["SSRF"] = append(h["SSRF"], p)
			h["Open Redirect"] = append(h["Open Redirect"], p)
		case "id", "uid", "user", "account", "tenant", "role":
			h["IDOR"] = append(h["IDOR"], p)
		case "q", "query", "search":
			h["XSS/Injection"] = append(h["XSS/Injection"], p)
		case "file", "path", "filename":
			h["Path Traversal/LFI"] = append(h["Path Traversal/LFI"], p)
		case "template":
			h["SSTI"] = append(h["SSTI"], p)
		case "token", "code", "state", "scope":
			h["OAuth Misuse"] = append(h["OAuth Misuse"], p)
		}
	}

	for k, v := range h {
		h[k] = uniqueSorted(v)
	}
	return h
}
