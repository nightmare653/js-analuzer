package main

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"jsanalyzer/analyzer"
)

type AnalyzeURLsRequest struct {
	URLs      []string `json:"urls"`
	MaxDepth  int      `json:"max_depth"`
	MaxAssets int      `json:"max_assets"`
}

type AnalyzeOneURLRequest struct {
	URL       string `json:"url"`
	MaxDepth  int    `json:"max_depth"`
	MaxAssets int    `json:"max_assets"`
}

type AnalyzeResponse struct {
	StartedAt time.Time             `json:"started_at"`
	Checks    []string              `json:"checks"`
	Results   []analyzer.FileReport `json:"results"`
	Errors    []string              `json:"errors,omitempty"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("/checks", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, analyzer.Checklist())
	})

	mux.HandleFunc("/analyze/one_url", handleAnalyzeOneURL)
	mux.HandleFunc("/analyze/urls", handleAnalyzeURLs)
	mux.HandleFunc("/analyze/upload", handleAnalyzeUpload)

	addr := ":8080"
	fmt.Printf("[+] JS Analyzer backend listening on %s\n", addr)
	srv := &http.Server{
		Addr:         addr,
		Handler:      withCORS(withJSONContentType(mux)),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 300 * time.Second,
	}
	_ = srv.ListenAndServe()
}

func handleAnalyzeOneURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var req AnalyzeOneURLRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 5<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	req.URL = strings.TrimSpace(req.URL)
	if req.URL == "" {
		http.Error(w, "missing url", http.StatusBadRequest)
		return
	}

	cfg := analyzer.DefaultConfig()
	if req.MaxDepth > 0 {
		cfg.AssetGraphMaxDepth = req.MaxDepth
	}
	if req.MaxAssets > 0 {
		cfg.AssetGraphMaxAssets = req.MaxAssets
	}

	reps, errs := analyzer.AnalyzeFromURLs([]string{req.URL}, cfg)
	resp := AnalyzeResponse{
		StartedAt: time.Now(),
		Checks:    analyzer.Checklist(),
		Results:   reps,
	}
	for _, e := range errs {
		resp.Errors = append(resp.Errors, e.Error())
	}
	writeJSON(w, resp)
}

func handleAnalyzeURLs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var req AnalyzeURLsRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 5<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	urls := normalizeURLs(req.URLs)
	if len(urls) == 0 {
		http.Error(w, "no urls provided", http.StatusBadRequest)
		return
	}

	cfg := analyzer.DefaultConfig()
	if req.MaxDepth > 0 {
		cfg.AssetGraphMaxDepth = req.MaxDepth
	}
	if req.MaxAssets > 0 {
		cfg.AssetGraphMaxAssets = req.MaxAssets
	}

	reports, errs := analyzer.AnalyzeFromURLs(urls, cfg)
	resp := AnalyzeResponse{
		StartedAt: time.Now(),
		Checks:    analyzer.Checklist(),
		Results:   reports,
	}
	for _, e := range errs {
		resp.Errors = append(resp.Errors, e.Error())
	}
	writeJSON(w, resp)
}

func handleAnalyzeUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(50 << 20); err != nil {
		http.Error(w, "failed to parse multipart form", http.StatusBadRequest)
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		http.Error(w, "no files uploaded (field name: files)", http.StatusBadRequest)
		return
	}

	cfg := analyzer.DefaultConfig()

	var reports []analyzer.FileReport
	var errs []error
	for _, fh := range files {
		rep, err := analyzeFileHeader(fh, cfg)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		reports = append(reports, rep)
	}

	resp := AnalyzeResponse{
		StartedAt: time.Now(),
		Checks:    analyzer.Checklist(),
		Results:   reports,
	}
	for _, e := range errs {
		resp.Errors = append(resp.Errors, e.Error())
	}
	writeJSON(w, resp)
}

func analyzeFileHeader(fh *multipart.FileHeader, cfg analyzer.Config) (analyzer.FileReport, error) {
	f, err := fh.Open()
	if err != nil {
		return analyzer.FileReport{}, err
	}
	defer f.Close()

	b, err := io.ReadAll(io.LimitReader(f, 10<<20))
	if err != nil {
		return analyzer.FileReport{}, err
	}

	name := sanitizeName(fh.Filename)
	source := "upload:" + name
	return analyzer.AnalyzeJSBytes(source, name, "", 0, b, cfg), nil
}

func normalizeURLs(urls []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, u := range urls {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			u = "https://" + u
		}
		if !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	return out
}

func sanitizeName(s string) string {
	s = filepath.Base(s)
	s = strings.ReplaceAll(s, "..", "")
	s = strings.TrimSpace(s)
	if s == "" {
		return "uploaded.js"
	}
	return s
}

func writeJSON(w http.ResponseWriter, v any) {
	w.WriteHeader(http.StatusOK)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func withJSONContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
