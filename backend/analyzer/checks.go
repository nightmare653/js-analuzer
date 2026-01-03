package analyzer

type Options struct {
	// existing fields...

	RPS                float64 `json:"rps"`
	Burst              int     `json:"burst"`
	PerHostConcurrency int     `json:"per_host_concurrency"`
	MaxRetries         int     `json:"max_retries"`
	BackoffBaseMs      int     `json:"backoff_base_ms"`
}

func (o *Options) ApplyDefaults() {
	// existing defaults...

	if o.RPS <= 0 {
		o.RPS = 1.2
	}
	if o.Burst <= 0 {
		o.Burst = 3
	}
	if o.PerHostConcurrency <= 0 {
		o.PerHostConcurrency = 2
	}
	if o.MaxRetries < 0 {
		o.MaxRetries = 1
	}
	if o.BackoffBaseMs <= 0 {
		o.BackoffBaseMs = 700
	}
}

func Checklist() []string {
	return []string{
		"1) Beautify / de-minify hints + minification & entropy detection",
		"2) Source map detection + probe + download + parse + analyze original sources",
		"3) Asset Graph: discover/follow chunk JS files (depth+max assets limit)",
		"4) Framework fingerprint + framework-specific checks (Next/Angular/Vue/React)",
		"5) Endpoint extraction + bucketing (auth/admin/upload/payment/graphql/ws/etc.)",
		"6) Parameter extraction + param risk scoring hints (IDOR/SSRF/XSS/OpenRedirect/etc.)",
		"7) Secrets/tokens detection (AWS/GCP/Stripe/JWT/Private keys/Generic)",
		"8) Hardcoded auth headers (Authorization/x-api-key/x-internal-api-key/etc.)",
		"9) Cloud references (S3/Firebase/Supabase/API Gateway/Amplify/etc.)",
		"10) Dangerous sinks (eval/new Function/innerHTML/document.write/postMessage misuse)",
		"11) Client-side security anti-patterns (localStorage tokens, weak cookie hints, etc.)",
		"12) Security headers check for URL origin (CSP/HSTS/XFO/XCTO/Referrer-Policy)",
		"13) Evidence with line:col mapping",
		"14) Caching (sha-based memory + disk cache) to avoid repeat analysis",
		"15) Executive summary friendliness (scores, top findings, report-ready text fields)",
	}
}
