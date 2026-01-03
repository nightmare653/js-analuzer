package analyzer

import (
	"sync"
	"time"
)

type RequestStats struct {
	mu sync.Mutex

	StartedAt time.Time

	// overall
	TotalRequests int
	TotalRetries  int
	RateLimited   int // count of 429/503 events

	// host -> count
	HostRequests map[string]int
}

func NewRequestStats() *RequestStats {
	return &RequestStats{
		StartedAt:    time.Now(),
		HostRequests: make(map[string]int),
	}
}

func (s *RequestStats) IncRequest(host string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.TotalRequests++
	if host != "" {
		s.HostRequests[host]++
	}
}

func (s *RequestStats) IncRetry() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.TotalRetries++
}

func (s *RequestStats) IncRateLimited() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.RateLimited++
}

func (s *RequestStats) Snapshot() (total int, retries int, rateLimited int, host map[string]int, elapsedMs int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	hostCopy := make(map[string]int, len(s.HostRequests))
	for k, v := range s.HostRequests {
		hostCopy[k] = v
	}
	return s.TotalRequests, s.TotalRetries, s.RateLimited, hostCopy, time.Since(s.StartedAt).Milliseconds()
}
