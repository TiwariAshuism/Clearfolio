package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// adminAuditLogger records admin/internal gateway requests into Postgres when
// AUDIT_LOG_DB_URL is configured.
func adminAuditLogger(pool *pgxpool.Pool, jwtMgr *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if !strings.HasPrefix(path, "/internal/") && !strings.HasPrefix(path, "/api/v1/admin/") {
			c.Next()
			return
		}

		start := time.Now()
		c.Next()
		latencyMs := time.Since(start).Milliseconds()

		var actorUserID uint64
		var actorRole string
		if jwtMgr != nil {
			if claims := tryVerifyBearer(jwtMgr, c.Request); claims != nil {
				actorUserID = claims.UserID
				actorRole = claims.Role
			}
		}

		actAs := strings.TrimSpace(c.Request.Header.Get("X-Act-As-User"))
		apiKeyHash := ""
		if k := strings.TrimSpace(c.Request.Header.Get("X-API-Key")); k != "" {
			sum := sha256.Sum256([]byte(k))
			apiKeyHash = hex.EncodeToString(sum[:])
		}

		ip := clientIPFromRequest(c.Request)
		ua := c.Request.UserAgent()
		method := c.Request.Method
		status := c.Writer.Status()

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		_, _ = pool.Exec(
			ctx,
			`INSERT INTO admin_audit_logs
			 (ts, method, path, status, latency_ms, ip, user_agent,
			  actor_user_id, actor_role, act_as_user, api_key_sha256)
			 VALUES (NOW(), $1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			method,
			path,
			status,
			latencyMs,
			ip,
			ua,
			actorUserID,
			actorRole,
			actAs,
			apiKeyHash,
		)
	}
}

func tryVerifyBearer(jwtMgr *utils.JWTManager, r *http.Request) *utils.UserClaims {
	raw := strings.TrimSpace(r.Header.Get("Authorization"))
	if raw == "" {
		return nil
	}
	const prefix = "Bearer "
	if !strings.HasPrefix(raw, prefix) {
		return nil
	}
	token := strings.TrimSpace(strings.TrimPrefix(raw, prefix))
	claims, err := jwtMgr.Verify(token)
	if err != nil {
		return nil
	}
	return claims
}

