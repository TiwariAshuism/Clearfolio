package kit

import (
	"context"
	"fmt"
	"time"

	"github.com/go-kit/kit/endpoint"
	"github.com/go-kit/kit/metrics"
	"github.com/go-kit/kit/metrics/prometheus"
	"github.com/go-kit/kit/transport"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"
	stdprometheus "github.com/prometheus/client_golang/prometheus"
)

// Default metrics names
const (
	RequestCountName   = "request_count"
	RequestLatencyName = "request_latency_microseconds"
)

// SetupMetrics creates standardized Prometheus metrics
func SetupMetrics(namespace, subsystem string) (metrics.Counter, metrics.Histogram) {
	fieldKeys := []string{"method", "error"}

	count := prometheus.NewCounterFrom(stdprometheus.CounterOpts{
		Namespace: namespace,
		Subsystem: subsystem,
		Name:      RequestCountName,
		Help:      "Number of requests received.",
	}, fieldKeys)

	latency := prometheus.NewSummaryFrom(stdprometheus.SummaryOpts{
		Namespace: namespace,
		Subsystem: subsystem,
		Name:      RequestLatencyName,
		Help:      "Total duration of requests in microseconds.",
	}, fieldKeys)

	return count, latency
}

// NewServer helper creates a Go Kit HTTP server with default error handling
func NewServer(
	e endpoint.Endpoint,
	dec kithttp.DecodeRequestFunc,
	enc kithttp.EncodeResponseFunc,
	logger log.Logger,
) *kithttp.Server {
	return kithttp.NewServer(
		e,
		dec,
		enc,
		kithttp.ServerErrorHandler(transport.NewLogErrorHandler(logger)),
	)
}

// LoggingMiddleware returns a service middleware that logs the method and duration
func LoggingMiddleware(logger log.Logger) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			defer func(begin time.Time) {
				_ = logger.Log(
					"transport_error", err,
					"took", time.Since(begin),
				)
			}(time.Now())
			return next(ctx, request)
		}
	}
}

// InstrumentingMiddleware returns an endpoint middleware that records metrics
func InstrumentingMiddleware(duration metrics.Histogram, counter metrics.Counter) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			defer func(begin time.Time) {
				lvs := []string{"method", "unknown", "error", fmt.Sprint(err != nil)}
				duration.With(lvs...).Observe(time.Since(begin).Seconds())
				counter.With(lvs...).Add(1)
			}(time.Now())
			return next(ctx, request)
		}
	}
}
