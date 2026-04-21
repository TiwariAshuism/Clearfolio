package app

import (
	"log"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/gin-gonic/gin"
)

func Run() error {
	router := gin.Default()

	upstream := os.Getenv("USER_SERVICE_URL")
	if upstream == "" {
		upstream = "http://localhost:8081"
	}

	userServiceURL, err := url.Parse(upstream)
	if err != nil {
		return err
	}

	proxy := httputil.NewSingleHostReverseProxy(userServiceURL)

	router.Any("/api/v1/auth/*path", func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	})

	router.Any("/api/v1/user/*path", func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	})

	log.Println("API Gateway listening on :8080, upstream:", userServiceURL.String())
	return router.Run(":8080")
}
