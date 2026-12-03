package api

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type rateEntry struct {
	tokens   float64
	updated  time.Time
	lastSeen time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	entries map[string]rateEntry
	rate    float64
	burst   float64
	maxKeys int
	now     func() time.Time
}

func newRateLimiter(perMinute, burst, maxKeys int) *rateLimiter {
	return &rateLimiter{entries: make(map[string]rateEntry), rate: float64(perMinute) / 60, burst: float64(burst), maxKeys: maxKeys, now: time.Now}
}

func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	entry, ok := l.entries[key]
	if !ok {
		if len(l.entries) >= l.maxKeys {
			var oldestKey string
			var oldest time.Time
			for candidate, value := range l.entries {
				if oldestKey == "" || value.lastSeen.Before(oldest) {
					oldestKey, oldest = candidate, value.lastSeen
				}
			}
			delete(l.entries, oldestKey)
		}
		entry = rateEntry{tokens: l.burst, updated: now}
	}
	elapsed := now.Sub(entry.updated).Seconds()
	entry.tokens = min(l.burst, entry.tokens+elapsed*l.rate)
	entry.updated, entry.lastSeen = now, now
	allowed := entry.tokens >= 1
	if allowed {
		entry.tokens--
	}
	l.entries[key] = entry
	return allowed
}

func (s *Server) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/health" {
			next.ServeHTTP(w, r)
			return
		}
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		if !s.limiter.allow(host + "|" + s.origin(r)) {
			w.Header().Set("Retry-After", "1")
			errOut(w, http.StatusTooManyRequests, "rate limit exceeded")
			return
		}
		next.ServeHTTP(w, r)
	})
}
