package analyzer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type FetchResult struct {
	URL        string
	StatusCode int
	Headers    http.Header
	Bytes      []byte
}

type Fetcher struct {
	Client  *http.Client
	Limiter *HostLimiterManager
	Opts    Options
	Stats   *RequestStats
}

// -----------------------------
// Public helpers (used by analysis.go)
// -----------------------------

func fetchURL(u string, cfg Config) (FetchResult, error) {
	// For backward compatibility: create a default limiter+stats per call
	// (Better approach is to create one Fetcher per target run and reuse it.)
	stats := NewRequestStats()
	lim := NewHostLimiterManager(cfg.RPS, cfg.Burst, cfg.PerHostConcurrency)

	client := httpClientFromConfig(cfg)

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, u, nil)
	req.Header.Set("User-Agent", cfg.UserAgent)

	resp, err := doRequestWithSafety(context.Background(), client, lim, stats, req, cfg.MaxRetries, cfg.BackoffBase)
	if err != nil {
		return FetchResult{}, err
	}
	defer drainAndClose(resp.Body)

	b, err := io.ReadAll(io.LimitReader(resp.Body, cfg.MaxFetchBytes))
	if err != nil {
		return FetchResult{}, err
	}

	return FetchResult{
		URL:        u,
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Bytes:      b,
	}, nil
}

func headURL(u string, cfg Config) (int, http.Header, error) {
	stats := NewRequestStats()
	lim := NewHostLimiterManager(cfg.RPS, cfg.Burst, cfg.PerHostConcurrency)
	client := httpClientFromConfig(cfg)

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodHead, u, nil)
	req.Header.Set("User-Agent", cfg.UserAgent)

	resp, err := doRequestWithSafety(context.Background(), client, lim, stats, req, cfg.MaxRetries, cfg.BackoffBase)
	if err != nil {
		return 0, nil, err
	}
	defer drainAndClose(resp.Body)

	return resp.StatusCode, resp.Header, nil
}

// -----------------------------
// HTTP client builder
// -----------------------------

func httpClientFromConfig(cfg Config) *http.Client {
	timeout := cfg.FetchTimeout
	if timeout <= 0 {
		timeout = 25 * time.Second
	}
	maxRedirs := cfg.MaxRedirects
	if maxRedirs <= 0 {
		maxRedirs = 5
	}
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirs {
				return errors.New("too many redirects")
			}
			return nil
		},
	}
}

// -----------------------------
// URL helpers
// -----------------------------

func originFromURL(u string) string {
	pu, err := url.Parse(u)
	if err != nil {
		return ""
	}
	if pu.Scheme == "" || pu.Host == "" {
		return ""
	}
	return pu.Scheme + "://" + pu.Host
}

func resolveURL(base, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	// already absolute
	if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") {
		return ref
	}
	pu, err := url.Parse(base)
	if err != nil {
		return ""
	}
	ru, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	return pu.ResolveReference(ru).String()
}

// -----------------------------
// SAFE REQUEST EXECUTION
// - per-host rate limit + per-host concurrency
// - retries + Retry-After for 429/503
// - request stats
// -----------------------------

func doRequestWithSafety(
	ctx context.Context,
	client *http.Client,
	lim *HostLimiterManager,
	stats *RequestStats,
	req *http.Request,
	maxRetries int,
	backoffBase time.Duration,
) (*http.Response, error) {

	if maxRetries < 0 {
		maxRetries = 0
	}
	if backoffBase <= 0 {
		backoffBase = 700 * time.Millisecond
	}

	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		// 1) acquire (per-host concurrency + per-host RPS)
		rel, err := lim.Acquire(ctx, req.URL.String())
		if err != nil {
			return nil, err
		}

		// 2) stats: count request
		if stats != nil {
			host := ""
			if req.URL != nil {
				host = req.URL.Host
			} else if pu, perr := url.Parse(req.URL.String()); perr == nil {
				host = pu.Host
			}
			stats.IncRequest(host)
		}

		// 3) do request
		resp, err := client.Do(req)
		rel()

		if err == nil && resp != nil {
			// Respect rate-limit responses
			if resp.StatusCode == 429 || resp.StatusCode == 503 {
				if stats != nil {
					stats.IncRateLimited()
					if attempt < maxRetries {
						stats.IncRetry()
					}
				}

				retryDelay := parseRetryAfter(resp)
				_ = drainAndClose(resp.Body)

				// Fallback exponential backoff
				if retryDelay <= 0 {
					retryDelay = backoffBase * time.Duration(1<<attempt)
				}

				lastErr = fmt.Errorf("rate limited (%d). retry in %s", resp.StatusCode, retryDelay)

				if attempt == maxRetries {
					return nil, lastErr
				}
				if err := sleep(ctx, retryDelay); err != nil {
					return nil, err
				}
				continue
			}

			// Normal response
			return resp, nil
		}

		// Network error (retry if allowed)
		lastErr = err
		if attempt == maxRetries {
			break
		}
		if stats != nil {
			stats.IncRetry()
		}

		// exponential backoff on errors
		d := backoffBase * time.Duration(1<<attempt)
		if err := sleep(ctx, d); err != nil {
			return nil, err
		}
	}

	if lastErr == nil {
		lastErr = errors.New("request failed")
	}
	return nil, lastErr
}

func parseRetryAfter(resp *http.Response) time.Duration {
	ra := strings.TrimSpace(resp.Header.Get("Retry-After"))
	if ra == "" {
		return 0
	}
	// Retry-After can be seconds or a HTTP date.
	if secs, err := strconv.Atoi(ra); err == nil && secs >= 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(ra); err == nil {
		d := time.Until(t)
		if d < 0 {
			return 0
		}
		return d
	}
	return 0
}

func drainAndClose(body io.ReadCloser) error {
	if body == nil {
		return nil
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(body, 64*1024))
	return body.Close()
}
