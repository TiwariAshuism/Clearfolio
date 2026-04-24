package app

import (
	"log"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/gin-gonic/gin"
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
	return targetURL, httputil.NewSingleHostReverseProxy(targetURL), nil
}

func Run() error {
	router := gin.Default()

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

	router.Any("/api/v1/books/*path", func(c *gin.Context) {
		ledgerProxy.ServeHTTP(c.Writer, c.Request)
	})

	router.Any("/api/v1/ledger/*path", func(c *gin.Context) {
		ledgerProxy.ServeHTTP(c.Writer, c.Request)
	})

	// pipeline-service (internal ingestion + health)
	// Streaming CSV upload endpoint is served by a separate HTTP server.
	// Register this exact path before the wildcard to avoid gin route conflicts.
	router.Any("/internal/pipeline/csv/upload", func(c *gin.Context) {
		pipelineUploadProxy.ServeHTTP(c.Writer, c.Request)
	})

	// Note: gin disallows mixing a catch-all like `/internal/pipeline/*path`
	// with a more specific route like `/internal/pipeline/csv/upload`.
	// Keep internal pipeline routing explicit to allow the separate upload server.
	router.Any("/internal/pipeline/binance/trade", func(c *gin.Context) {
		pipelineProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.Any("/internal/pipeline/csv/trades", func(c *gin.Context) {
		pipelineProxy.ServeHTTP(c.Writer, c.Request)
	})
	router.Any("/internal/pipeline/ingest", func(c *gin.Context) {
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
	return router.Run(":8080")
}
