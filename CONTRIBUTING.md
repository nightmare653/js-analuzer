# Contributing to JS Analyzer

Thank you for your interest in contributing! This document outlines guidelines and processes for contributing to the JS Analyzer project.

## 🎯 Getting Started

### Prerequisites
- **Go 1.21+**
- **Python 3.10+**
- **Git**
- Basic familiarity with Go and Python

### Clone & Setup

```bash
git clone <repo_url>
cd js-analyzer

# Backend setup
cd backend
go mod download
go mod tidy

# Frontend setup (optional)
cd ../frontend
python -m venv venv
source venv/bin/activate  # Windows: venv\Scripts\activate
pip install -r requirements.txt
```

---

## 🔧 Development Workflow

### 1. Create a Feature Branch

```bash
git checkout -b feature/your-feature-name
```

### 2. Make Changes

Follow the guidelines below for each language.

### 3. Run Tests & Linters Locally

**Backend (Go):**
```bash
cd backend
gofmt -w .
go vet ./...
go test ./... -v
go test ./... -race  # Race detector
golangci-lint run ./...
```

**Frontend (Python):**
```bash
cd frontend
black .
ruff check . --fix
pytest tests/  # if tests exist
```

### 4. Commit & Push

```bash
git commit -m "feat: add AWS Cognito AppClient ID detection"
git push origin feature/your-feature-name
```

### 5. Open a Pull Request

- Provide a clear description of changes
- Reference related issues (e.g., "Closes #123")
- Ensure CI passes before requesting review

---

## 📝 Code Style Guidelines

### Go

- Use `gofmt` for formatting (enforced by CI)
- Follow Go idioms: https://golang.org/doc/effective_go
- Add doc comments to all exported types and functions:
  ```go
  // AnalyzeFromURLs fetches and analyzes JavaScript from given URLs.
  // It respects rate limits and per-host concurrency constraints.
  func AnalyzeFromURLs(ctx context.Context, urls []string, cfg Config) ([]FileReport, []error) {
  ```
- Use meaningful variable names; avoid single-letter vars except in loops
- Keep functions focused (aim for <50 lines)
- Wrap errors with context: `fmt.Errorf("analyzing %s: %w", url, err)`

### Python

- Use `black` for formatting (enforced by CI)
- Use `ruff` for linting
- Type hints are encouraged:
  ```python
  def render_results(resp: dict[str, Any]) -> None:
      ...
  ```
- Keep functions focused and well-documented
- Use meaningful names; avoid globals when possible

---

## 🧪 Testing

### Writing Go Tests

Place tests in `*_test.go` files alongside the code they test:

```go
func TestAWSAccessKeyDetection(t *testing.T) {
    tests := []struct {
        name        string
        input       string
        expectMatch bool
    }{
        {name: "Valid key", input: "AKIAIOSFODNN7EXAMPLE", expectMatch: true},
        {name: "Invalid", input: "AKIA123", expectMatch: false},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test logic
        })
    }
}
```

### Writing Python Tests

Place tests in `frontend/tests/` directory (create if needed):

```python
def test_executive_summary_with_none():
    # Ensure None results are handled gracefully
    results = [None, {"findings": [...]}]
    # Test that rendering doesn't crash
```

---

## 🔒 Security Contributions

### Reporting Vulnerabilities

**Do NOT open a public issue for security vulnerabilities.**

Instead, email: [security contact email] with:
- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)

### Security Improvements

If adding secret detection patterns:
1. Test against real-world examples (sanitized)
2. Document false positive rates
3. Include remediation steps in pattern definition

Example:
```go
{
    Name:        "GitHub Personal Access Token",
    Category:    "Secrets",
    Severity:    SevCritical,
    Regex:       regexp.MustCompile(`ghp_[0-9a-zA-Z]{36}`),
    Confidence:  "HIGH",
    Impact:      "Can be used to access GitHub repositories and perform actions as the token owner.",
    Verify:      "Check token validity via GitHub API (do NOT test maliciously).",
    Remediation: "Rotate token immediately, review access logs, use fine-grained PATs.",
}
```

---

## 📚 Documentation Updates

If your change affects:
- **API endpoints**: Update [README.md](README.md#-api-reference)
- **Configuration**: Add to [README.md](README.md#-configuration)
- **New checks**: Update analyzer comments and checklist

Example API doc update:
```markdown
### `POST /analyze/cognito`

Analyze Cognito pool configuration for misconfigurations.

**Request:** `{ "pool_id": "us-east-1_abc123" }`

**Response:** `{ "findings": [...], "config": {...} }`
```

---

## 🐛 Reporting Bugs

When reporting bugs, include:
1. **Minimal reproduction** (exact steps to trigger)
2. **Expected behavior**
3. **Actual behavior**
4. **Environment** (OS, Go/Python versions, etc.)
5. **Logs** (if relevant)

Example issue:
```
Title: Frontend crashes on empty `results` list

Steps:
1. Send POST /analyze/one_url with a non-existent URL
2. Backend returns {"results": null, "errors": ["404"]}
3. Frontend attempts to render, TypeError in executive_summary()

Expected: Graceful error message

Actual: JavaScript TypeError

Logs: [traceback...]
```

---

## ✅ Review Process

- Maintainers will review within 2-7 days
- We may request changes (be open to feedback!)
- Ensure CI passes: linters, tests, coverage
- At least one approval needed before merge

---

## 📦 Release Process

(For maintainers)

1. Update version in code/docs
2. Create a GitHub release with:
   - Summary of changes
   - Breaking changes (if any)
   - New features
   - Bug fixes
3. Tag: `git tag v1.2.3 && git push --tags`
4. Archive published to releases

---

## 📖 Additional Resources

- **Go:** https://golang.org/doc/effective_go
- **Python:** https://peps.python.org/pep-0008/
- **Testing:** https://pkg.go.dev/testing
- **GitHub Flow:** https://guides.github.com/introduction/flow/

---

## 💬 Questions?

- Open a GitHub Discussion
- Review existing issues/PRs
- Check [README.md](README.md) for documentation

Thank you for contributing! 🎉
