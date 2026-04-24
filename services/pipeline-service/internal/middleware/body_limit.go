package middleware

import (
	"net/http"
	"strings"
)

// BodyLimit enforces a max request body size for selected endpoints.
func BodyLimit(maxBytes int64) func(http.Handler) http.Handler {
	if maxBytes <= 0 {
		maxBytes = 1 << 20
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path
			if strings.HasPrefix(path, "/internal/pipeline/csv/trades") {
				r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
			} else if strings.HasPrefix(path, "/internal/pipeline/ingest") ||
				strings.HasPrefix(path, "/internal/pipeline/binance/trade") {
				r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			}

			next.ServeHTTP(w, r)
		})
	}
}

