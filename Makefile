.PHONY: help test lint fmt clean run-backend run-frontend run-all

help:
	@echo "JS Analyzer - Development Commands"
	@echo ""
	@echo "Backend commands:"
	@echo "  make lint-go         - Run Go linters (gofmt, go vet, golangci-lint)"
	@echo "  make test-go         - Run Go tests with race detector"
	@echo "  make run-backend     - Start backend server on :8080"
	@echo "  make fmt-go          - Format Go code"
	@echo ""
	@echo "Frontend commands:"
	@echo "  make lint-py         - Run Python linters (black, ruff)"
	@echo "  make run-frontend    - Start Streamlit frontend"
	@echo "  make fmt-py          - Format Python code"
	@echo ""
	@echo "General commands:"
	@echo "  make lint            - Run all linters (Go + Python)"
	@echo "  make test            - Run all tests"
	@echo "  make run-all         - Start backend and frontend"
	@echo "  make clean           - Clean build artifacts and cache"
	@echo "  make cache-clean     - Clean cache files (retention: 7 days)"
	@echo ""

# Backend targets
lint-go:
	@echo "🔍 Running Go linters..."
	cd backend && gofmt -d . && echo "✅ gofmt OK"
	cd backend && go vet ./... && echo "✅ go vet OK"
	cd backend && golangci-lint run ./... && echo "✅ golangci-lint OK"

test-go:
	@echo "🧪 Running Go tests..."
	cd backend && go test ./... -v -race && echo "✅ Tests passed"

fmt-go:
	@echo "📝 Formatting Go code..."
	cd backend && gofmt -w . && echo "✅ Go formatted"

run-backend:
	@echo "🚀 Starting backend on :8080..."
	cd backend && go run .

# Frontend targets
lint-py:
	@echo "🔍 Running Python linters..."
	cd frontend && black --check . && echo "✅ black OK"
	cd frontend && ruff check . && echo "✅ ruff OK"

fmt-py:
	@echo "📝 Formatting Python code..."
	cd frontend && black . && echo "✅ Python formatted"

run-frontend:
	@echo "🚀 Starting Streamlit frontend on :8501..."
	cd frontend && streamlit run app.py

# Combined targets
lint: lint-go lint-py
	@echo "✅ All linters passed"

test: test-go
	@echo "✅ All tests passed"

fmt: fmt-go fmt-py
	@echo "✅ All code formatted"

run-all:
	@echo "🚀 Starting backend and frontend..."
	@echo "Backend: http://localhost:8080"
	@echo "Frontend: http://localhost:8501"
	@echo ""
	@echo "Run in separate terminals:"
	@echo "  Terminal 1: make run-backend"
	@echo "  Terminal 2: make run-frontend"

clean:
	@echo "🧹 Cleaning..."
	cd backend && go clean && echo "✅ Backend cleaned"
	find . -type d -name __pycache__ -exec rm -rf {} + 2>/dev/null || true
	find . -type f -name "*.pyc" -delete 2>/dev/null || true
	@echo "✅ Python cache cleaned"

cache-clean:
	@echo "🗑️ Cleaning cache (retention: 7 days)..."
	python scripts/cleanup_cache.py --retention-days 7

cache-stats:
	@echo "📊 Cache statistics:"
	python scripts/cleanup_cache.py --stats

# CI simulation (run all checks)
ci: fmt lint test
	@echo "✅ CI checks passed"

.DEFAULT_GOAL := help
