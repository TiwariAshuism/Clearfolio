package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/ashutoshkumar/crypto-app/shared/db"
	"github.com/ashutoshkumar/crypto-app/shared/utils"
	"golang.org/x/time/rate"
)

func proxyFromEnv(envKey string, fallback string) (*url.URL, *httputil.ReverseProxy, error) {
	upstream := os.Getenv(envKey)
	if upstream == "" {
		upstream = fallback
	}
	targetURL, err := url.Parse(upstream)
	if err != nil {
		return nil, nil, err
	}
	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	proxy.Transport = &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   3 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   64,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
	}
	proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) {
		status := http.StatusBadGateway
		if errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(status)
		_, _ = rw.Write([]byte(`{"error":"upstream request failed"}` + "\n"))
	}
	return targetURL, proxy, nil
}

func Run() error {
	router := gin.Default()

	reqsTotal := promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_http_requests_total",
		Help: "Total HTTP requests handled by the API gateway.",
	}, []string{"method", "path", "status"})
	reqDuration := promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gateway_http_request_duration_seconds",
		Help:    "HTTP request latency distributions for API gateway.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path"})

	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	router.Use(corsFromEnv())

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	var jwtMgr *utils.JWTManager
	if jwtSecret != "" {
		jwtMgr = utils.NewJWTManager(jwtSecret, "", 24*time.Hour, "")
	}

	router.Use(normalizeActAsUserMiddleware(jwtMgr))

	auditPool, err := newAuditPoolFromEnv()
	if err != nil {
		return err
	}
	if auditPool != nil {
		defer auditPool.Close()
		router.Use(adminAuditLogger(auditPool, jwtMgr))
	}

	router.Use(internalAuthGuard())

	// Edge guardrails: avoid overload during launch bursts.
	router.Use(requestTimeout(envOrDefaultSeconds("GATEWAY_REQUEST_TIMEOUT_SECONDS", 60)))
	router.Use(requestMetrics(reqsTotal, reqDuration))
	router.Use(rateLimitByPrefix(map[string]rateLimitConfig{
		"/api/v1/auth":        {RPS: 25, Burst: 50},
		"/internal/pipeline":  {RPS: 10, Burst: 20},
		"/internal/ledger":   {RPS: 15, Burst: 30},
		"/api/v1/pipeline":    {RPS: 20, Burst: 40},
		"/internal/tax":       {RPS: 5, Burst: 10},
		"/internal/price":     {RPS: 5, Burst: 10},
		"/api/v1/price":       {RPS: 50, Burst: 100},
		"/api/v1/prices":      {RPS: 50, Burst: 100},
	}))

	userServiceURL, userProxy, err := proxyFromEnv("USER_SERVICE_URL", "http://localhost:8081")
	if err != nil {
		return err
	}
	ledgerServiceURL, ledgerProxy, err := proxyFromEnv("LEDGER_SERVICE_URL", "http://localhost:8082")
	if err != nil {
		return err
	}
	pipelineServiceURL, pipelineProxy, err := proxyFromEnv("PIPELINE_SERVICE_URL", "http://localhost:8083")
	if err != nil {
		return err
	}
	pipelineUploadServiceURL, pipelineUploadProxy, err := proxyFromEnv("PIPELINE_UPLOAD_SERVICE_URL", "http://localhost:8084")
	if err != nil {
		return err
	}
	insightsServiceURL, insightsProxy, err := proxyFromEnv("INSIGHTS_SERVICE_URL", "http://localhost:8085")
	if err != nil {
		return err
	}
	notificationServiceURL, notificationProxy, err := proxyFromEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8086")
	if err != nil {
		return err
	}
	taxServiceURL, taxProxy, err := proxyFromEnv("TAX_SERVICE_URL", "http://localhost:8087")
	if err != nil {
		return err
	}
	portfolioServiceURL, portfolioProxy, err := proxyFromEnv("PORTFOLIO_SERVICE_URL", "http://localhost:8088")
	if err != nil {
		return err
	}
	priceServiceURL, priceProxy, err := proxyFromEnv("PRICE_SERVICE_URL", "http://localhost:8089")
	if err != nil {
		return err
	}

	router.Any("/api/v1/auth/*path", func(c *gin.Context) {
		userProxy.ServeHTTP(c.Writer, c.Request)
	})

	router.Any("/api/v1/user/*path", func(c *gin.Context) {
		userProxy.ServeHTTP(c.Writer, c.Request)
	})

	// Gateway-owned admin audit log API (centralized).
	router.GET("/api/v1/admin/audit-logs", adminJWTRequired(jwtMgr), adminAuditLogsHandler(auditPool))

	// NOTE: Gin cannot register both `/api/v1/admin/*path` and
	// `/api/v1/admin/audit-logs` because the wildcard conflicts with the static
	// segment. Proxy only the currently supported admin routes explicitly.
	router.Any("/api/v1/admin/users", func(c *gin.Context) {
		userProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.Any("/api/v1/admin/users/*path", func(c *gin.Context) {
		userProxy.ServeHTTP(c.Writer, c.Request)
	})

	router.Any("/api/v1/books/*path", func(c *gin.Context) {
		ledgerProxy.ServeHTTP(c.Writer, c.Request)
	})

	router.Any("/api/v1/ledger/*path", func(c *gin.Context) {
		ledgerProxy.ServeHTTP(c.Writer, c.Request)
	})

	router.Any("/internal/ledger/ingest", func(c *gin.Context) {
		limitRequestBodyBytes(c, 1<<20) // 1 MiB
		ledgerProxy.ServeHTTP(c.Writer, c.Request)
	})

	// pipeline-service (internal ingestion + health)
	// Streaming CSV upload endpoint is served by a separate HTTP server.
	// Register this exact path before the wildcard to avoid gin route conflicts.
	router.Any("/internal/pipeline/csv/upload", func(c *gin.Context) {
		limitRequestBodyBytes(c, 25<<20) // 25 MiB
		pipelineUploadProxy.ServeHTTP(c.Writer, c.Request)
	})

	// Note: gin disallows mixing a catch-all like `/internal/pipeline/*path`
	// with a more specific route like `/internal/pipeline/csv/upload`.
	// Keep internal pipeline routing explicit to allow the separate upload server.
	router.Any("/internal/pipeline/binance/trade", func(c *gin.Context) {
		limitRequestBodyBytes(c, 1<<20) // 1 MiB
		pipelineProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.Any("/internal/pipeline/csv/trades", func(c *gin.Context) {
		limitRequestBodyBytes(c, 5<<20) // 5 MiB
		pipelineProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.Any("/internal/pipeline/ingest", func(c *gin.Context) {
		limitRequestBodyBytes(c, 1<<20) // 1 MiB
		pipelineProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.Any("/api/v1/pipeline/*path", func(c *gin.Context) {
		pipelineProxy.ServeHTTP(c.Writer, c.Request)
	})

	// tax-service (public + internal)
	router.Any("/api/v1/tax/*path", func(c *gin.Context) {
		taxProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.Any("/internal/tax/*path", func(c *gin.Context) {
		limitRequestBodyBytes(c, 2<<20) // 2 MiB
		taxProxy.ServeHTTP(c.Writer, c.Request)
	})

	// portfolio-service
	router.Any("/api/v1/portfolio/*path", func(c *gin.Context) {
		portfolioProxy.ServeHTTP(c.Writer, c.Request)
	})

	// insights-service
	router.Any("/api/v1/insights/*path", func(c *gin.Context) {
		insightsProxy.ServeHTTP(c.Writer, c.Request)
	})

	// notification-service
	// Keep notification routing explicit; gin route matching conflicts when mixing
	// a catch-all wildcard with a specific health path.
	router.Any("/api/v1/notifications/health", func(c *gin.Context) {
		c.Request.URL.Path = "/health"
		notificationProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.GET("/api/v1/notifications", func(c *gin.Context) {
		notificationProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.Any("/api/v1/notifications/:id/open", func(c *gin.Context) {
		notificationProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.Any("/api/v1/notifications/:id/click", func(c *gin.Context) {
		notificationProxy.ServeHTTP(c.Writer, c.Request)
	})

	// price-service
	router.Any("/api/v1/price/*path", func(c *gin.Context) {
		priceProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.Any("/api/v1/prices", func(c *gin.Context) {
		priceProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.Any("/internal/price/*path", func(c *gin.Context) {
		limitRequestBodyBytes(c, 1<<20) // 1 MiB
		priceProxy.ServeHTTP(c.Writer, c.Request)
	})

	log.Println(
		"API Gateway listening on :8080, upstreams:",
		"user=", userServiceURL.String(),
		"ledger=", ledgerServiceURL.String(),
		"pipeline=", pipelineServiceURL.String(),
		"pipeline_upload=", pipelineUploadServiceURL.String(),
		"insights=", insightsServiceURL.String(),
		"notification=", notificationServiceURL.String(),
		"tax=", taxServiceURL.String(),
		"portfolio=", portfolioServiceURL.String(),
		"price=", priceServiceURL.String(),
	)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadTimeout:       envOrDefaultSeconds("GATEWAY_READ_TIMEOUT_SECONDS", 10),
		ReadHeaderTimeout: envOrDefaultSeconds("GATEWAY_READ_HEADER_TIMEOUT_SECONDS", 5),
		WriteTimeout:      envOrDefaultSeconds("GATEWAY_WRITE_TIMEOUT_SECONDS", 20),
		IdleTimeout:       envOrDefaultSeconds("GATEWAY_IDLE_TIMEOUT_SECONDS", 120),
		MaxHeaderBytes:    1 << 20,
	}
	return srv.ListenAndServe()
}

type rateLimitConfig struct {
	RPS   float64
	Burst int
}

func requestMetrics(
	reqsTotal *prometheus.CounterVec,
	reqDuration *prometheus.HistogramVec,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		c.Next()

		status := c.Writer.Status()
		reqsTotal.WithLabelValues(c.Request.Method, path, fmt.Sprintf("%d", status)).Inc()
		reqDuration.WithLabelValues(c.Request.Method, path).Observe(time.Since(start).Seconds())
	}
}

func rateLimitByPrefix(prefixes map[string]rateLimitConfig) gin.HandlerFunc {
	type limiter struct {
		mu   sync.Mutex
		byIP map[string]*rate.Limiter
		cfg  rateLimitConfig
	}

	compiled := make([]struct {
		prefix string
		lim    *limiter
	}, 0, len(prefixes))
	for prefix, cfg := range prefixes {
		c := cfg
		if c.RPS <= 0 {
			c.RPS = 10
		}
		if c.Burst <= 0 {
			c.Burst = 20
		}
		compiled = append(compiled, struct {
			prefix string
			lim    *limiter
		}{
			prefix: prefix,
			lim: &limiter{
				byIP: make(map[string]*rate.Limiter),
				cfg:  c,
			},
		})
	}

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		var target *limiter
		for _, entry := range compiled {
			if strings.HasPrefix(path, entry.prefix) {
				target = entry.lim
				break
			}
		}
		if target == nil {
			c.Next()
			return
		}

		ip := clientIPFromRequest(c.Request)
		target.mu.Lock()
		lim, ok := target.byIP[ip]
		if !ok {
			lim = rate.NewLimiter(rate.Limit(target.cfg.RPS), target.cfg.Burst)
			target.byIP[ip] = lim
		}
		target.mu.Unlock()

		if !lim.Allow() {
			c.Header("Retry-After", "1")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}

		c.Next()
	}
}

func requestTimeout(d time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), d)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func limitRequestBodyBytes(c *gin.Context, maxBytes int64) {
	if maxBytes <= 0 || c.Request.Body == nil {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
}

func internalAuthGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/internal/") {
			if isAuthorizedInternalRequest(c.Request) {
				c.Next()
				return
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization or X-API-Key required for internal routes",
			})
			return
		}
		c.Next()
	}
}

func envOrDefaultSeconds(key string, fallback int) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return time.Duration(fallback) * time.Second
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return time.Duration(fallback) * time.Second
	}
	return time.Duration(n) * time.Second
}

func isAuthorizedInternalRequest(r *http.Request) bool {
	if strings.TrimSpace(r.Header.Get("Authorization")) != "" {
		return true
	}
	key := strings.TrimSpace(r.Header.Get("X-API-Key"))
	if key == "" {
		return false
	}
	allowed := strings.TrimSpace(os.Getenv("INTERNAL_API_KEYS"))
	if allowed == "" {
		return false
	}
	for _, candidate := range strings.Split(allowed, ",") {
		if strings.TrimSpace(candidate) == key {
			return true
		}
	}
	return false
}

func newAuditPoolFromEnv() (*pgxpool.Pool, error) {
	url := strings.TrimSpace(os.Getenv("AUDIT_LOG_DB_URL"))
	if url == "" {
		return nil, nil
	}
	return db.NewPostgresPool(context.Background(), url)
}

func clientIPFromRequest(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if xrip := r.Header.Get("X-Real-IP"); xrip != "" {
		return strings.TrimSpace(xrip)
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
