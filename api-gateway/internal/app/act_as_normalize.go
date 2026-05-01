package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"github.com/gin-gonic/gin"
)

// normalizeActAsUserMiddleware rewrites X-Act-As-User from an admin email to a
// numeric user id so downstream services can use ResolveEffectiveUserID.
func normalizeActAsUserMiddleware(jwtMgr *utils.JWTManager) gin.HandlerFunc {
	client := &http.Client{Timeout: 5 * time.Second}
	return func(c *gin.Context) {
		if jwtMgr == nil {
			c.Next()
			return
		}
		raw := strings.TrimSpace(c.Request.Header.Get("X-Act-As-User"))
		if raw == "" || !strings.Contains(raw, "@") {
			c.Next()
			return
		}
		claims := bearerClaims(jwtMgr, c.Request)
		if claims == nil || !utils.IsAdminRole(claims.Role) {
			c.Next()
			return
		}

		base := strings.TrimSpace(os.Getenv("USER_SERVICE_URL"))
		if base == "" {
			base = "http://localhost:8081"
		}
		base = strings.TrimSuffix(base, "/")

		u, err := url.Parse(base + "/api/v1/admin/users/by-email")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "act-as normalization misconfigured",
			})
			return
		}
		q := u.Query()
		q.Set("email", raw)
		u.RawQuery = q.Encode()

		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, u.String(), nil)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "act-as lookup failed"})
			return
		}
		if auth := strings.TrimSpace(c.Request.Header.Get("Authorization")); auth != "" {
			req.Header.Set("Authorization", auth)
		}

		resp, err := client.Do(req)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": "user-service unreachable for act-as lookup",
			})
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if resp.StatusCode == http.StatusNotFound {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "unknown X-Act-As-User email",
			})
			return
		}
		if resp.StatusCode != http.StatusOK {
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": fmt.Sprintf("act-as lookup failed (%d)", resp.StatusCode),
			})
			return
		}
		id, err := decodeUserSummaryID(body)
		if err != nil || id == 0 {
			c.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": "invalid user-service response for act-as lookup",
			})
			return
		}
		c.Request.Header.Set("X-Act-As-User", strconv.FormatUint(id, 10))
		c.Next()
	}
}

func bearerClaims(jwtMgr *utils.JWTManager, r *http.Request) *utils.UserClaims {
	raw := strings.TrimSpace(r.Header.Get("Authorization"))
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

func decodeUserSummaryID(body []byte) (uint64, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(body, &top); err != nil {
		return 0, err
	}
	candidates := [][]byte{body}
	if raw, ok := top["data"]; ok && len(raw) > 0 {
		candidates = append(candidates, raw)
	}
	for _, c := range candidates {
		var u struct {
			ID uint64 `json:"id"`
		}
		if json.Unmarshal(c, &u) == nil && u.ID != 0 {
			return u.ID, nil
		}
	}
	return 0, fmt.Errorf("no user id in JSON")
}
