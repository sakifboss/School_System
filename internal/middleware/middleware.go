package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"school-management/internal/httpx"
)

// CORS allows the listed origins to call the API from a browser.
// Requests without an Origin header, or from unlisted origins, are
// passed through without CORS headers (non-browser clients unaffected).
func CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(allowedOrigins))
	allowAll := false
	for _, origin := range allowedOrigins {
		origin = strings.TrimSpace(origin)
		if origin == "*" {
			allowAll = true
		}
		allowed[origin] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}
			if allowAll {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else if allowed[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Add("Vary", "Origin")
			} else {
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "3600")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RateLimit allows at most limit requests per client IP (from RemoteAddr,
// after any RealIP middleware) within window, using a sliding window.
func RateLimit(limit int, window time.Duration) func(http.Handler) http.Handler {
	var mu sync.Mutex
	hits := make(map[string][]time.Time)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			now := time.Now()
			cutoff := now.Add(-window)
			mu.Lock()
			kept := hits[ip][:0]
			for _, at := range hits[ip] {
				if at.After(cutoff) {
					kept = append(kept, at)
				}
			}
			if len(kept) >= limit {
				hits[ip] = kept
				mu.Unlock()
				httpx.WriteError(w, http.StatusTooManyRequests, "too many requests, please try again later")
				return
			}
			hits[ip] = append(kept, now)
			mu.Unlock()
			next.ServeHTTP(w, r)
		})
	}
}
