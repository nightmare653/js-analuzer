Great — here’s a **clean and detailed README.md** you can directly use to upload your project to GitHub.
I kept it structured for a **bug-bounty / pentest JS analysis tool**, matching your Go backend + Streamlit frontend.

---

```markdown
# 🕵️ JS Analyzer — Bug-Bounty Friendly JavaScript Inspector

A **security-focused JavaScript analysis platform** powered by a **Go backend** and **Streamlit GUI frontend**, designed for deep JS reconnaissance without triggering bans, DoS, or WAF blocks.

---

## 🚀 Features Implemented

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
- AWS Cognito:
  - UserPool ID extraction
  - IdentityPool ID extraction
  - AppClient ID extraction
  - Region identification
  - Hosted UI endpoint discovery
  - OAuth/Auth flow enumeration
- S3 bucket reference detection
- Firebase DB endpoint hints
- New Relic / Sentry / Raygun key pattern detection

### 🧠 Bug-Bounty Safety Controls
- Per-host request rate limiting (RPS)
- Burst token limits
- Per-host concurrency caps
- Redirect limits
- Exponential backoff + `Retry-After` respect
- Request stats monitoring to prevent abusive traffic patterns

---

## 🧰 Tech Stack

| Component | Technology |
|---|---|
| Backend | Go (Fast static analysis + asset graph resolution) |
| Frontend | Streamlit (GUI upload + multi-URL analysis) |
| Proxy Support (future-ready) | Burp Suite / headless proxy replay |
| Local Models (optional later) | LLaMA 3 / DeepSeek integration-ready |

---



## ⚙️ Setup Instructions

### 1️⃣ Clone the repository
```bash
git clone <repo_url>
cd js-analyzer/backend
````

### 2️⃣ Initialize Go modules and run backend

```bash
go mod tidy
go run .
```

### 3️⃣ Run the Streamlit frontend

```bash
cd ../frontend
streamlit run app.py
```

---

## 🛡️ Scan Modes (Safe by Default)

| Mode       | RPS | Burst | Max Retries | Per-Host Concurrency | Notes                         |
| ---------- | --- | ----- | ----------- | -------------------- | ----------------------------- |
| **Safe**   | 1.0 | 2     | 1           | 1                    | Best for bug-bounty recon     |
| Balanced   | 1.5 | 3     | 1           | 2                    | Normal crawler-like behavior  |
| Aggressive | 3.0 | 6     | 2           | 4                    | Use only if allowed by target |

---

## 📊 What the Tool Reports

After each scan, the system returns:

```json
{
  "target": "example.com",
  "status_code": 200,
  "requests_hint": "RPS limited to 1.0, burst 2, concurrency 1",
  "checked": [ "Minified detection", "Secrets regex", "Cognito pools", ... ],
  "findings": [ ... ],
  "requests_total": 120,
  "retries_total": 2,
  "rate_limited_events": 1,
  "elapsed_ms": 34200,
  "requests_by_host": { "example.com": 100, "cdn.example.com": 20 }
}
```

Streamlit renders this with:

* Summary metrics
* Finding severity breakdown
* Downloadable JSON security report

---

## 🔐 Ethical Usage Notice

This tool is for **authorized security testing, penetration testing, and public bug-bounty reconnaissance**.

It performs **polite crawling and analysis** and is intentionally built to:

* mimic browser-like traffic
* avoid service disruption
* respect rate limits
* prevent bans or abuse flags

---


## 🧪 Future Enhancements Planned

* Deep JS dependency CVE matching
* Burp Suite `.burp` file replay ingestion
* AI-powered attack plan generation from JS findings
* FAISS semantic search over JS recon outputs
* Multi-world symbolic recon agent integration

---

## 📜 License

MIT License — Free for ethical and defensive security use.

---

### ⚠️ Disclaimer

The authors and contributors are **not responsible for misuse, DoS, scraping abuse, or illegal scanning**.
Always test only with permission or on public bug-bounty scopes.

````

