package analyzer

import "regexp"

// Pattern represents a regex-based security finding pattern.
// It describes a secret, vulnerability, or suspicious code pattern to search for in JavaScript files.
type Pattern struct {
	Name        string         // Human-readable name of the pattern (e.g., "AWS Access Key ID")
	Category    string         // Category (e.g., "Secrets", "Vulnerable Code")
	Severity    Severity       // Severity level (CRITICAL, HIGH, MEDIUM, LOW, INFO)
	Regex       *regexp.Regexp // Compiled regex for pattern matching
	Confidence  string         // Confidence level ("HIGH", "MEDIUM", "LOW")
	Impact      string         // Business impact if vulnerability is exploited
	Verify      string         // How to verify the finding
	Remediation string         // How to fix the issue
}

// Sink represents a dangerous JavaScript sink or function that could be exploited.
type Sink struct {
	Name        string         // Dangerous function name (e.g., "eval")
	Regex       *regexp.Regexp // Compiled regex to find usages
	Severity    Severity       // Severity level
	Impact      string         // Impact of misuse
	Verify      string         // Verification steps
	Remediation string         // Remediation guidance
}

// buildPatterns constructs and returns all security patterns and sinks to be checked.
// Patterns are organized by category: secrets, cloud services, vulnerable patterns, etc.
func buildPatterns() ([]Pattern, []Sink) {
	pats := []Pattern{
		// Secrets/tokens
		{
			Name:        "AWS Access Key ID (AKIA...)",
			Category:    "Secrets",
			Severity:    SevCritical,
			Regex:       regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
			Confidence:  "HIGH",
			Impact:      "Leaked AWS access keys can lead to cloud account compromise (depending on IAM permissions).",
			Verify:      "Confirm key validity in AWS logs/IAM (do NOT test in unauthorized environments). Rotate immediately if real.",
			Remediation: "Rotate keys, remove from client-side assets, use secret scanning in CI, enforce least-privilege IAM.",
		},
		{
			Name:        "GCP API Key (AIza...)",
			Category:    "Secrets",
			Severity:    SevHigh,
			Regex:       regexp.MustCompile(`\bAIza[0-9A-Za-z\-_]{35}\b`),
			Confidence:  "MEDIUM",
			Impact:      "Exposed GCP API keys can be abused if not restricted by referrer/IP/API restrictions.",
			Verify:      "Check GCP console restrictions and usage logs; validate it is intended to be public.",
			Remediation: "Restrict key usage, rotate if exposed, move sensitive operations server-side.",
		},
		{
			Name:        "Stripe Secret Key (sk_live/rk_live)",
			Category:    "Secrets",
			Severity:    SevCritical,
			Regex:       regexp.MustCompile(`\bsk_live_[0-9a-zA-Z]{20,}\b|\brk_live_[0-9a-zA-Z]{20,}\b`),
			Confidence:  "HIGH",
			Impact:      "Stripe secret keys enable payment/account actions depending on privileges.",
			Verify:      "Check Stripe dashboard key type and rotation history; confirm it is not a publishable key.",
			Remediation: "Rotate immediately; ensure only publishable keys appear in frontend; store secrets server-side.",
		},
		{
			Name:        "JWT-like token embedded",
			Category:    "Tokens",
			Severity:    SevHigh,
			Regex:       regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`),
			Confidence:  "MEDIUM",
			Impact:      "Embedded JWTs can allow account/session hijacking if valid and scoped improperly.",
			Verify:      "Determine if token is a real runtime token vs example. Check exp/aud/iss and whether it grants access.",
			Remediation: "Avoid embedding tokens in bundles; use secure token exchange; prefer HttpOnly cookies where possible.",
		},
		{
			Name:        "Private key block",
			Category:    "Secrets",
			Severity:    SevCritical,
			Regex:       regexp.MustCompile(`-----BEGIN (?:RSA|EC|OPENSSH|DSA|PGP) PRIVATE KEY-----`),
			Confidence:  "HIGH",
			Impact:      "Private keys enable impersonation/decryption depending on usage.",
			Verify:      "Confirm key belongs to org; check git history and deployment pipeline exposure.",
			Remediation: "Remove immediately, rotate keys/certs, investigate blast radius, add secret scanning.",
		},
		{
			Name:        "Generic secret assignment (apiKey/secret/token/password)",
			Category:    "Secrets",
			Severity:    SevHigh,
			Regex:       regexp.MustCompile(`(?i)\b(api[_-]?key|secret|client[_-]?secret|access[_-]?token|refresh[_-]?token|private[_-]?key|password|passwd|pwd)\b\s*[:=]\s*["'][^"']{8,}["']`),
			Confidence:  "MEDIUM",
			Impact:      "Hardcoded secrets in JS are exposed to anyone who can fetch the file.",
			Verify:      "Confirm value is not placeholder; check if it grants access to APIs or admin actions.",
			Remediation: "Remove from frontend; store in server-side secret manager; use short-lived tokens.",
		},

		// Hardcoded headers
		{
			Name:        "Hardcoded Authorization header",
			Category:    "Hardcoded Headers",
			Severity:    SevHigh,
			Regex:       regexp.MustCompile(`(?i)\bAuthorization\b\s*[:=]\s*["'](Bearer|Basic)\s+[^"']+["']`),
			Confidence:  "MEDIUM",
			Impact:      "Hardcoded auth headers can enable unauthorized API access.",
			Verify:      "Confirm header is not test data; check whether token still valid.",
			Remediation: "Never ship static auth headers; use runtime auth; rotate leaked tokens.",
		},
		{
			Name:        "Hardcoded x-api-key / internal API key",
			Category:    "Hardcoded Headers",
			Severity:    SevHigh,
			Regex:       regexp.MustCompile(`(?i)\b(x-api-key|x-internal-api-key|internalxapikey)\b\s*[:=]\s*["'][^"']{8,}["']`),
			Confidence:  "MEDIUM",
			Impact:      "Exposed API keys can allow direct API access or bypass client controls.",
			Verify:      "Determine scope of the key and required IP/referrer restrictions.",
			Remediation: "Rotate and restrict keys; move protected actions to authenticated server-side endpoints.",
		},

		// Cloud refs
		{
			Name:        "API Gateway execute-api reference",
			Category:    "Cloud",
			Severity:    SevMedium,
			Regex:       regexp.MustCompile(`\b[a-z0-9]+\.(execute-api)\.[a-z0-9-]+\.amazonaws\.com\b`),
			Confidence:  "MEDIUM",
			Impact:      "Direct API Gateway endpoints may be callable and can reveal API surface.",
			Verify:      "Check auth requirements, rate limiting, and WAF settings.",
			Remediation: "Require auth, throttle, and restrict CORS; avoid exposing unnecessary endpoints.",
		},
		{
			Name:        "Amazon S3 reference",
			Category:    "Cloud",
			Severity:    SevMedium,
			Regex:       regexp.MustCompile(`(?i)\b[a-z0-9.\-]+\.s3\.amazonaws\.com\b|\bs3://[a-z0-9.\-]+\b`),
			Confidence:  "MEDIUM",
			Impact:      "Public buckets or misconfigured permissions can leak sensitive data.",
			Verify:      "Check bucket public access settings and object listing exposure.",
			Remediation: "Enable Block Public Access, least privilege, and audit ACL/bucket policies.",
		},
		{
			Name:        "Firebase reference",
			Category:    "Cloud",
			Severity:    SevMedium,
			Regex:       regexp.MustCompile(`(?i)\b[a-z0-9\-]+\.firebaseio\.com\b|\bfirebasestorage\.googleapis\.com\b`),
			Confidence:  "MEDIUM",
			Impact:      "Weak Firebase rules can allow unauthorized reads/writes.",
			Verify:      "Review Firebase rules; test with permitted accounts only.",
			Remediation: "Lock down rules; require auth; audit data exposure.",
		},
		{
			Name:        "Supabase reference",
			Category:    "Cloud",
			Severity:    SevMedium,
			Regex:       regexp.MustCompile(`(?i)\b[a-z0-9\-]+\.supabase\.co\b|\bSUPABASE_(?:URL|ANON_KEY)\b`),
			Confidence:  "MEDIUM",
			Impact:      "RLS misconfig can expose rows to anon access even if anon key is intended.",
			Verify:      "Check RLS policies and anon permissions.",
			Remediation: "Enable RLS, tighten policies, restrict anon usage.",
		},

		// Cognito
		{
			Name:        "Cognito Identity Pool ID",
			Category:    "AWS Cognito",
			Severity:    SevHigh,
			Regex:       regexp.MustCompile(`\b[a-z]{2}-[a-z]+-\d:[0-9a-fA-F-]{30,}\b`),
			Confidence:  "HIGH",
			Impact:      "If unauth identities are enabled, attackers may obtain temporary AWS credentials.",
			Verify:      "Confirm unauth identities disabled or roles are least-privileged. Review IAM roles and CloudTrail.",
			Remediation: "Disable unauth identities or restrict roles; enforce least privilege; monitor credential issuance.",
		},
		{
			Name:        "Cognito User Pool ID",
			Category:    "AWS Cognito",
			Severity:    SevMedium,
			Regex:       regexp.MustCompile(`\b[a-z]{2}-[a-z]+-\d_[0-9A-Za-z]{8,}\b`),
			Confidence:  "MEDIUM",
			Impact:      "User pool IDs are often public, but auth controls must be hardened to prevent brute force.",
			Verify:      "Confirm MFA/rate limiting/lockout policies are in place.",
			Remediation: "Enable MFA where appropriate, rate limit auth, avoid weak auth flows.",
		},
		{
			Name:        "Cognito IDP endpoint",
			Category:    "AWS Cognito",
			Severity:    SevInfo,
			Regex:       regexp.MustCompile(`\bcognito-idp\.[a-z0-9-]+\.amazonaws\.com\b`),
			Confidence:  "HIGH",
			Impact:      "Identifies auth provider endpoint for further configuration review.",
			Verify:      "Review app client settings, OAuth flows, token lifetimes, CORS.",
			Remediation: "Harden Cognito settings; monitor suspicious auth patterns.",
		},
		{
			Name:        "Cognito Auth Flow usage",
			Category:    "AWS Cognito",
			Severity:    SevMedium,
			Regex:       regexp.MustCompile(`\b(USER_PASSWORD_AUTH|ADMIN_NO_SRP_AUTH|CUSTOM_AUTH|REFRESH_TOKEN_AUTH)\b`),
			Confidence:  "HIGH",
			Impact:      "Weak flows (e.g., ADMIN_NO_SRP_AUTH) can reduce protections against interception/brute force.",
			Verify:      "Confirm actual flow used in production and rate limiting/MFA policies.",
			Remediation: "Prefer SRP-based flows where applicable; enforce MFA/lockout/rate limits.",
		},

		// Telemetry
		{
			Name:        "Sentry DSN",
			Category:    "Telemetry",
			Severity:    SevMedium,
			Regex:       regexp.MustCompile(`https://[0-9a-f]+@o[0-9]+\.ingest\.sentry\.io/[0-9]+`),
			Confidence:  "HIGH",
			Impact:      "Telemetry configs can unintentionally leak PII/secrets if not scrubbed.",
			Verify:      "Review SDK scrubbers and server-side scrubbing configuration.",
			Remediation: "Enable data scrubbing; avoid logging secrets; restrict project access.",
		},
	}

	sinks := []Sink{
		{
			Name:        "eval() usage",
			Regex:       regexp.MustCompile(`\beval\s*\(`),
			Severity:    SevHigh,
			Impact:      "Dynamic code execution increases XSS/RCE risk if any attacker-controlled input reaches it.",
			Verify:      "Trace data flow into eval(); check CSP for 'unsafe-eval'.",
			Remediation: "Remove eval(); refactor to safe parsing and strict CSP without 'unsafe-eval'.",
		},
		{
			Name:        "new Function() usage",
			Regex:       regexp.MustCompile(`\bnew\s+Function\s*\(`),
			Severity:    SevHigh,
			Impact:      "Dynamic code generation can enable code injection.",
			Verify:      "Identify sources of input used to build the function body.",
			Remediation: "Avoid Function constructor; enforce CSP; use safe alternatives.",
		},
		{
			Name:        "innerHTML assignment",
			Regex:       regexp.MustCompile(`(?i)\.innerHTML\s*=`),
			Severity:    SevMedium,
			Impact:      "If untrusted input is written to innerHTML, DOM XSS is likely.",
			Verify:      "Check whether user-controlled data reaches innerHTML without sanitization.",
			Remediation: "Use textContent or sanitize with a well-maintained sanitizer; enforce CSP.",
		},
		{
			Name:        "document.write() usage",
			Regex:       regexp.MustCompile(`(?i)\bdocument\.write\s*\(`),
			Severity:    SevMedium,
			Impact:      "document.write can introduce XSS and unexpected DOM injection issues.",
			Verify:      "Identify what content is written and whether it can be influenced.",
			Remediation: "Remove document.write usage and refactor to safe DOM updates.",
		},
		{
			Name:        "postMessage wildcard targetOrigin",
			Regex:       regexp.MustCompile(`(?i)\bpostMessage\s*\([^,]+,\s*["']\*["']\s*\)`),
			Severity:    SevMedium,
			Impact:      "Using '*' can leak sensitive messages to any origin if combined with an unsafe receiver.",
			Verify:      "Check message content and receiver origin checks.",
			Remediation: "Use strict targetOrigin and validate message schema/origin.",
		},
	}

	return pats, sinks
}

// Patterns and Sinks are the exported pattern and sink definitions used for analysis.
var (
	Patterns []Pattern
	Sinks    []Sink
)

func init() {
	Patterns, Sinks = buildPatterns()
}
