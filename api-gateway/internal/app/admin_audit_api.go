package app

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func adminJWTRequired(jwtMgr *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		if jwtMgr == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "JWT_SECRET not configured on gateway",
			})
			return
		}
		raw := strings.TrimSpace(c.GetHeader("Authorization"))
		const prefix = "Bearer "
		if !strings.HasPrefix(raw, prefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Bearer token required",
			})
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(raw, prefix))
		claims, err := jwtMgr.Verify(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired token",
			})
			return
		}
		if !utils.IsAdminRole(claims.Role) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "admin role required",
			})
			return
		}
		c.Next()
	}
}

func adminAuditLogsHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if pool == nil {
			c.AbortWithStatusJSON(http.StatusNotImplemented, gin.H{
				"error": "audit log backend not configured (set AUDIT_LOG_DB_URL)",
			})
			return
		}

		limit := parseLimit(c.Query("limit"), 100, 1000)
		offset := parseOffset(c.Query("offset"))

		rows, err := pool.Query(
			c.Request.Context(),
			`SELECT id, ts, method, path, status, latency_ms, ip, user_agent,
			        actor_user_id, actor_role, act_as_user
			   FROM admin_audit_logs
			  ORDER BY id DESC
			  LIMIT $1 OFFSET $2`,
			limit,
			offset,
		)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "failed to query audit logs",
			})
			return
		}
		defer rows.Close()

		type row struct {
			ID          int64     `json:"id"`
			TS          time.Time `json:"ts"`
			Method      string    `json:"method"`
			Path        string    `json:"path"`
			Status      int32     `json:"status"`
			LatencyMS   int64     `json:"latency_ms"`
			IP          string    `json:"ip"`
			UserAgent   string    `json:"user_agent"`
			ActorUserID int64     `json:"actor_user_id"`
			ActorRole   string    `json:"actor_role"`
			ActAsUser   string    `json:"act_as_user"`
		}

		out := make([]row, 0, limit)
		for rows.Next() {
			var r row
			if err := rows.Scan(
				&r.ID,
				&r.TS,
				&r.Method,
				&r.Path,
				&r.Status,
				&r.LatencyMS,
				&r.IP,
				&r.UserAgent,
				&r.ActorUserID,
				&r.ActorRole,
				&r.ActAsUser,
			); err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "failed to scan audit logs",
				})
				return
			}
			out = append(out, r)
		}
		if err := rows.Err(); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "failed to iterate audit logs",
			})
			return
		}

		c.JSON(http.StatusOK, out)
	}
}

func parseLimit(raw string, fallback int, max int) int {
	v := strings.TrimSpace(raw)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	if n > max {
		return max
	}
	return n
}

func parseOffset(raw string) int {
	v := strings.TrimSpace(raw)
	if v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

