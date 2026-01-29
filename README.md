# 🕵️ JS Analyzer — Bug-Bounty Friendly JavaScript Inspector

A **security-focused JavaScript analysis platform** powered by a **Go backend** and **Streamlit GUI frontend**, designed for deep JS reconnaissance without triggering bans, DoS, or WAF blocks.

## ✨ Key Features

### 🔍 JS Static & Dynamic Analysis
- Minification detection + beautification
- Regex-based secret extraction & validation
- Hardcoded credential and API key discovery
- JS sink and dangerous function tracing
- Imported/child/chunk JS asset discovery
- Security header inspection (CSP, HSTS, X-Frame-Options, etc.)
- Source map probing and parsing
- WebSocket and GraphQL endpoint detection

### ☁️ Cloud & Identity Exposure Recon
- **AWS Cognito:** UserPool ID, IdentityPool ID, AppClient ID, regions, OAuth flows
- **AWS:** S3 bucket references, access key detection
- **GCP & Azure:** Service account hints, storage URLs
- **Stripe:** Publishable & secret key detection
- **Firebase, New Relic, Sentry, Raygun** API keys

### 🧠 Bug-Bounty Safety Controls
- Per-host request rate limiting (RPS, burst, concurrency)
- Redirect limits & exponential backoff
- `Retry-After` respecting
- Request stats & monitoring to prevent abuse
- Graceful shutdown & context cancellation

---

## 📋 Prerequisites

- **Go 1.21+**
- **Python 3.10+**
- **pip** and **python venv** (optional but recommended)

---

## 🚀 Quick Start

### 1️⃣ Clone & Install Go Backend

```bash
git clone <repo_url>
cd js-analyzer/backend
go mod download
```

### 2️⃣ Run Backend

```bash
go run .
```

You should see:
```
[+] JS Analyzer backend listening on :8080
```

Test the health endpoint:
```bash
curl http://localhost:8080/health
# Output: ok
```

### 3️⃣ Run Frontend (in a separate terminal)

```bash
cd frontend
python -m venv venv
source venv/bin/activate  # On Windows: venv\Scripts\activate
pip install -r requirements.txt
streamlit run app.py
```

The Streamlit app will open at `http://localhost:8501`.

---

## 🔧 Configuration

### Backend (`backend/`)

**Environment Variables:**
- `BACKEND_PORT` (default: `:8080`) — Server listen address

**Config struct in `analyzer/analysis.go`:**
```go
cfg := analyzer.DefaultConfig()
cfg.FetchTimeout = 25 * time.Second
cfg.MaxFetchBytes = 10 << 20 // 10 MB
cfg.Concurrency = 6
cfg.RPS = 1.0                 // Requests/sec per host
cfg.Burst = 2
cfg.PerHostConcurrency = 1
cfg.MaxRetries = 1
```

### Frontend (`frontend/`)

**Environment Variables:**
- `BACKEND_URL` (default: `http://localhost:8080`) — Backend API endpoint

---

## 📡 API Reference

### `POST /analyze/one_url`

Analyze a single URL and return findings.

**Request:**
```json
{
  "url": "https://example.com/app.js",
  "max_depth": 2,
  "max_assets": 30
}
```

**Response:**
```json
{
  "started_at": "2026-01-29T10:30:00Z",
  "checks": [
    "Minified detection",
    "Secrets regex",
    "Cognito pools",
    ...
  ],
  "results": [
    {
      "name": "app.js",
      "source": "https://example.com/app.js",
      "size_bytes": 12345,
      "sha256": "abc123...",
      "minified_likely": false,
      "findings": [
        {
          "title": "AWS Access Key (AKIA...)",
          "category": "Secrets",
          "severity": "CRITICAL",
          "confidence": 0.95,
          "evidence": "AKIAIOSFODNN7EXAMPLE",
          "impact": "AWS account compromise",
          "remediation": "Rotate immediately"
        }
      ],
      "extracted_data": {
        "urls": ["https://api.example.com", ...],
        "hosts": ["example.com", "cdn.example.com"],
        "cognito": {...},
        "sourcemap": {...}
      }
    }
  ],
  "errors": []
}
```

### `POST /analyze/urls`

Batch analyze multiple URLs.

**Request:**
```json
{
  "urls": ["https://example.com/app.js", "https://example.com/vendor.js"],
  "max_depth": 2,
  "max_assets": 30
}
```

### `POST /analyze/upload`

Analyze uploaded JS files directly (no network fetch).

**Request:** `multipart/form-data` with field `files` containing `.js` files

**Response:** Same format as `/analyze/one_url`

### `GET /health`

Health check endpoint.

**Response:** `ok`

### `GET /checks`

Retrieve list of checks performed.

**Response:**
```json
[
  "Minified detection",
  "Secrets/tokens detection (AWS/GCP/Stripe/JWT/Private keys/Generic)",
  "AWS Cognito pools",
  ...
]
```

---

## 🧪 Testing

### Run Go Tests

```bash
cd backend
go test ./... -v
go test ./... -race         # Run with race detector
```

### Run Python Linters

```bash
cd frontend
pip install black ruff pytest
ruff check .
black --check .
```

### Run All Checks Locally

```bash
# Backend
cd backend
gofmt -w .
go vet ./...
golangci-lint run

# Frontend
cd frontend
black .
ruff check --fix .
```

---

## 🔐 Security & Best Practices

### Secrets Management
- **Never commit** `frontend/.streamlit/secrets.toml` — added to `.gitignore`
- Use environment variables for sensitive config
- Run `pip-audit` and `safety` in CI to detect vulnerable dependencies

### CORS Configuration
- In production, replace `Access-Control-Allow-Origin: *` with a specific origin
- Update in `backend/main.go`:
  ```go
  w.Header().Set("Access-Control-Allow-Origin", "https://your-frontend.com")
  ```

### Rate Limiting
- Configured by default to **1.0 RPS per host** (safe for bug bounty)
- Adjust via frontend "Scan mode" dropdown (Safe/Balanced/Aggressive)
- Never exceed target's ToS or fair use policy

### File Upload Limits
- Frontend skips files >10 MB to prevent OOM
- Backend accepts up to 50 MB multipart uploads
- Adjust in `backend/main.go` if needed

---

## 📊 Scan Modes

| Mode       | RPS | Burst | Per-Host Concurrency | Max Retries | Use Case |
|-----------|-----|-------|----------------------|-------------|----------|
| **Safe**   | 1.0 | 2     | 1                    | 1           | 🟢 Bug bounty (recommended) |
| Balanced   | 1.5 | 3     | 2                    | 1           | 🟡 Normal crawler behavior |
| Aggressive | 3.0 | 6     | 4                    | 2           | 🔴 Only if authorized |

---

## 📁 Project Structure

```
js-analyzer/
├── backend/
│   ├── main.go                      # HTTP server + graceful shutdown
│   ├── main_test.go                 # Integration tests
│   ├── go.mod                       # Go dependencies
│   ├── analyzer/
│   │   ├── analysis.go              # Core analysis logic
│   │   ├── patterns.go              # Regex patterns for secrets/findings
│   │   ├── patterns_test.go         # Pattern unit tests
│   │   ├── cognito.go               # Cognito ID extraction
│   │   ├── fetch.go                 # HTTP fetching + caching
│   │   ├── limiter.go               # Rate limiting
│   │   ├── sourcemap.go             # Source map handling
│   │   ├── extract.go               # JS content extraction
│   │   ├── beautify.go              # Beautification
│   │   └── [other analysis modules]
│   ├── cache/                       # Cached analysis results (gitignored)
│   └── .gitignore
├── frontend/
│   ├── app.py                       # Streamlit UI
│   ├── requirements.txt             # Python dependencies
│   └── .streamlit/secrets.toml      # (gitignored)
├── scripts/
│   └── cleanup_cache.py             # Cache management utility
├── .github/
│   └── workflows/
│       ├── go.yml                   # Go CI/CD pipeline
│       └── python.yml               # Python CI/CD pipeline
├── .gitignore
└── README.md
```

---

## 🛠️ Maintenance & Operations

### Clean Old Cache Entries

```bash
python scripts/cleanup_cache.py --retention-days 7
```

Or with dry-run:
```bash
python scripts/cleanup_cache.py --retention-days 7 --dry-run
```

View cache stats:
```bash
python scripts/cleanup_cache.py --stats
```

### Run Linters Locally

```bash
# Go
gofmt -w ./backend
go vet ./backend/...
golangci-lint run ./backend/...

# Python
black frontend/
ruff check frontend/ --fix
```

### Monitor Logs

Backend logs include:
- Request timestamps and durations
- Rate-limit events
- Analysis errors with context
- Graceful shutdown events

---

## 🚀 Deployment

### Docker (Optional)

Add a `Dockerfile` in the root:
```dockerfile
FROM golang:1.21 AS builder
WORKDIR /app
COPY backend/ .
RUN go build -o analyzer .

FROM scratch
COPY --from=builder /app/analyzer /
EXPOSE 8080
ENTRYPOINT ["/analyzer"]
```

### Kubernetes

Create a `k8s-deployment.yaml` with resource limits and health checks.

---

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Make your changes and add tests
4. Run linters: `gofmt`, `golangci-lint`, `black`, `ruff`
5. Commit: `git commit -m "feat: describe your change"`
6. Push and open a PR

### Development Setup

```bash
# Backend
cd backend
go mod tidy
go test ./... -race

# Frontend
cd frontend
pip install -r requirements.txt
pip install black ruff pytest
```

---

## ⚠️ Disclaimer

This tool is for **authorized security testing** and **public bug-bounty reconnaissance only**.

It is **intentionally built** to:
- ✅ Mimic browser-like traffic
- ✅ Avoid service disruption
- ✅ Respect rate limits
- ✅ Prevent abuse

**You are responsible for:**
- ✅ Obtaining written authorization before testing
- ✅ Complying with applicable laws and terms of service
- ✅ Using only on authorized targets or public scopes

The authors are **not liable** for misuse, DoS, scraping abuse, or illegal scanning.

---

## 📜 License

MIT License — Free for ethical and defensive security use.

---

## 📞 Support & Issues

For bugs, feature requests, or questions:
1. Check existing GitHub Issues
2. Review the API docs above
3. Run local tests to isolate problems
4. Submit a detailed issue with logs and reproduction steps

