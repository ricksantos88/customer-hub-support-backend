// Package ratelimit provides a small in-memory, per-key sliding-window limiter
// used to defend the public auth endpoints against brute force (spec 02 §Seg.).
package ratelimit

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gwtech/customer-hub-support-backend/pkg/apperrors"
	"github.com/gwtech/customer-hub-support-backend/pkg/httputil"
)

// Limiter allows up to `max` events per `window` per key.
type Limiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	max    int
	window time.Duration
}

// New builds a limiter (e.g. New(5, time.Minute) for ~5 req/min).
func New(max int, window time.Duration) *Limiter {
	return &Limiter{hits: map[string][]time.Time{}, max: max, window: window}
}

// allow records an event for key and reports whether it is within the limit.
func (l *Limiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := now.Add(-l.window)
	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.max {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	return true
}

// Middleware limits by client IP. Over the limit returns 429 (RN: rate limit).
func (l *Limiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.allow(clientIP(r), time.Now()) {
			httputil.Error(w, r, apperrors.TooManyRequests(""))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
