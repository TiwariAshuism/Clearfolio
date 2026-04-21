package middleware

import (
	"net/http"
	"strings"
	"sync"

	"golang.org/x/time/rate"
)

// PublicRateLimit limits traffic to public endpoints (per remote address).
//
// This service stores no user-specific data, but rate limiting protects upstream
// providers and keeps latency predictable under load.
func PublicRateLimit(rps float64, burst int) func(http.Handler) http.Handler {
	if rps <= 0 {
		rps = 50
	}
	if burst <= 0 {
		burst = 100
	}

	var mu sync.Mutex
	limiters := make(map[string]*rate.Limiter)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path
			if !(strings.HasPrefix(path, "/price") ||
				strings.HasPrefix(path, "/prices") ||
				strings.HasPrefix(path, "/api/v1/price") ||
				strings.HasPrefix(path, "/api/v1/prices")) {
				next.ServeHTTP(w, r)
				return
			}

			ip := r.RemoteAddr
			if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
				ip = strings.TrimSpace(strings.Split(xff, ",")[0])
			}

			mu.Lock()
			lim, ok := limiters[ip]
			if !ok {
				lim = rate.NewLimiter(rate.Limit(rps), burst)
				limiters[ip] = lim
			}
			mu.Unlock()

			if !lim.Allow() {
				w.Header().Set("Retry-After", "1")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":{"message":"rate limit exceeded"}}` + "\n"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

