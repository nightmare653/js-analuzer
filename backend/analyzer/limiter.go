package analyzer

import (
	"context"
	"net/url"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type HostLimiterManager struct {
	mu         sync.Mutex
	limiters   map[string]*rate.Limiter
	semaphores map[string]chan struct{}

	rps                float64
	burst              int
	perHostConcurrency int
}

func NewHostLimiterManager(rps float64, burst int, perHostConcurrency int) *HostLimiterManager {
	if rps <= 0 {
		rps = 1.0
	}
	if burst <= 0 {
		burst = 3
	}
	if perHostConcurrency <= 0 {
		perHostConcurrency = 2
	}

	return &HostLimiterManager{
		limiters:           make(map[string]*rate.Limiter),
		semaphores:         make(map[string]chan struct{}),
		rps:                rps,
		burst:              burst,
		perHostConcurrency: perHostConcurrency,
	}
}

func (m *HostLimiterManager) getHostKey(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return "unknown"
	}
	return u.Host
}

func (m *HostLimiterManager) getLimiter(host string) *rate.Limiter {
	m.mu.Lock()
	defer m.mu.Unlock()

	lim, ok := m.limiters[host]
	if !ok {
		lim = rate.NewLimiter(rate.Limit(m.rps), m.burst)
		m.limiters[host] = lim
	}
	return lim
}

func (m *HostLimiterManager) getSemaphore(host string) chan struct{} {
	m.mu.Lock()
	defer m.mu.Unlock()

	sem, ok := m.semaphores[host]
	if !ok {
		sem = make(chan struct{}, m.perHostConcurrency)
		m.semaphores[host] = sem
	}
	return sem
}

// Acquire enforces BOTH rate limit and per-host concurrency.
func (m *HostLimiterManager) Acquire(ctx context.Context, rawURL string) (release func(), err error) {
	host := m.getHostKey(rawURL)

	lim := m.getLimiter(host)
	sem := m.getSemaphore(host)

	// Per-host concurrency first
	select {
	case sem <- struct{}{}:
		// ok
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	// Rate limit next
	if err := lim.Wait(ctx); err != nil {
		<-sem
		return nil, err
	}

	return func() { <-sem }, nil
}

// Sleep helper (so we can unit-test later if needed)
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
