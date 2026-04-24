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

	log.Println("API Gateway listening on :8080, user upstream:", userServiceURL.String(), "ledger upstream:", ledgerServiceURL.String())
	return router.Run(":8080")
}
