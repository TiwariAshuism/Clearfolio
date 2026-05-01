package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/ashutoshkumar/crypto-app/shared/httpjwt"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
)

func UserIDFromContext(ctx context.Context) (uint64, bool) {
	return httpjwt.UserID(ctx)
}

// BearerRoleFromContext returns the JWT role claim (not affected by act-as).
func BearerRoleFromContext(ctx context.Context) (string, bool) {
	return httpjwt.BearerRole(ctx)
}

var protectedPrefixes = []string{
	"/api/v1/ledger",
	"/api/v1/books",
	"/internal/ledger",
}

func JWTHTTPMiddleware(jwtManager *utils.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			protected := false
			for _, p := range protectedPrefixes {
				if strings.HasPrefix(r.URL.Path, p) {
					protected = true
					break
				}
			}

			if !protected {
				next.ServeHTTP(w, r)
				return
			}

			raw := r.Header.Get("Authorization")
			if raw == "" {
				writeJSONError(w, http.StatusUnauthorized, "authorization header is required")
				return
			}

			const prefix = "Bearer "
			if !strings.HasPrefix(raw, prefix) {
				writeJSONError(w, http.StatusUnauthorized, "invalid authorization scheme")
				return
			}

			token := strings.TrimSpace(strings.TrimPrefix(raw, prefix))
			claims, err := jwtManager.Verify(token)
			if err != nil {
				msg := "invalid or expired token"
				if err == utils.ErrExpiredToken {
					msg = "token expired"
				}
				writeJSONError(w, http.StatusUnauthorized, msg)
				return
			}

			effective, err := utils.ResolveEffectiveUserID(claims, r.Header.Get("X-Act-As-User"))
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, err.Error())
				return
			}

			ctx := httpjwt.WithAuth(r.Context(), effective, claims.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
