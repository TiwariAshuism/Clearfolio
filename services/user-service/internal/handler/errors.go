package handler

import (
	"net/http"

	"gofr.dev/pkg/gofr/logging"
)

// errUnauthorized maps to HTTP 401 for failed login attempts.
type errUnauthorized struct{}

func (errUnauthorized) Error() string { return "invalid credentials" }

func (errUnauthorized) StatusCode() int { return http.StatusUnauthorized }

func (errUnauthorized) LogLevel() logging.Level { return logging.INFO }
