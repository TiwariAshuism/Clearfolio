package middleware

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ashutoshkumar/crypto-app/shared/utils"
)

func jsonErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// RequireAdminInternalJWT protects /internal/price/* with a valid Bearer JWT
// whose role claim is admin.
func RequireAdminInternalJWT(jwtManager *utils.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if jwtManager == nil || !strings.HasPrefix(r.URL.Path, "/internal/price") {
				next.ServeHTTP(w, r)
				return
			}

			raw := r.Header.Get("Authorization")
			if raw == "" {
				jsonErr(w, http.StatusUnauthorized, "authorization header is required")
				return
			}
			const prefix = "Bearer "
			if !strings.HasPrefix(raw, prefix) {
				jsonErr(w, http.StatusUnauthorized, "invalid authorization scheme")
				return
			}

			token := strings.TrimSpace(strings.TrimPrefix(raw, prefix))
			claims, err := jwtManager.Verify(token)
			if err != nil {
				msg := "invalid or expired token"
				if err == utils.ErrExpiredToken {
					msg = "token expired"
				}
				jsonErr(w, http.StatusUnauthorized, msg)
				return
			}
			if !utils.IsAdminRole(claims.Role) {
				jsonErr(w, http.StatusForbidden, "admin role required")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
