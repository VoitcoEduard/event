package handlers

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type rateBucket struct {
	count     int
	windowEnd time.Time
}

type ipRateLimiter struct {
	mu      sync.Mutex
	buckets map[string]rateBucket
	lastGC  time.Time
}

func newIPRateLimiter() *ipRateLimiter {
	return &ipRateLimiter{
		buckets: make(map[string]rateBucket),
		lastGC:  time.Now(),
	}
}

func (l *ipRateLimiter) allow(key string, limit int, window time.Duration) bool {
	if l == nil || limit <= 0 {
		return true
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastGC) > 5*time.Minute {
		for k, b := range l.buckets {
			if now.After(b.windowEnd) {
				delete(l.buckets, k)
			}
		}
		l.lastGC = now
	}

	b, ok := l.buckets[key]
	if !ok || now.After(b.windowEnd) {
		l.buckets[key] = rateBucket{count: 1, windowEnd: now.Add(window)}
		return true
	}
	if b.count >= limit {
		return false
	}
	b.count++
	l.buckets[key] = b
	return true
}

var globalSoloRateLimiter = newIPRateLimiter()
var globalHostCreationRateLimiter = newIPRateLimiter()

func clientIPFromRequest(r *http.Request) string {
	if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
		return cf
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if first, _, ok := strings.Cut(xff, ","); ok {
			if trimmed := strings.TrimSpace(first); trimmed != "" {
				return trimmed
			}
		} else {
			return xff
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func enforceRateLimit(w http.ResponseWriter, r *http.Request, scope string, limit int, window time.Duration) bool {
	key := scope + "|" + clientIPFromRequest(r)
	if !globalSoloRateLimiter.allow(key, limit, window) {
		http.Error(w, "Too many requests", http.StatusTooManyRequests)
		return false
	}
	return true
}

func enforceUserCreationRateLimit(w http.ResponseWriter, r *http.Request, userID, scope string, limit int, window time.Duration) bool {
	subject := strings.TrimSpace(userID)
	if subject == "" {
		subject = clientIPFromRequest(r)
	}
	key := scope + "|" + subject
	if !globalHostCreationRateLimiter.allow(key, limit, window) {
		http.Error(w, "Too many requests", http.StatusTooManyRequests)
		return false
	}
	return true
}
