package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type OutboxMetrics struct {
	Pending   prometheus.Gauge
	Published *prometheus.CounterVec
	Failed    *prometheus.CounterVec
}

func NewOutboxMetrics(reg prometheus.Registerer) *OutboxMetrics {
	if reg == nil {
		reg = prometheus.DefaultRegisterer
	}

	m := &OutboxMetrics{
		Pending: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "pipeline_outbox_pending",
			Help: "Number of pending outbox records.",
		}),
		Published: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "pipeline_outbox_published_total",
			Help: "Total outbox messages published.",
		}, []string{"topic"}),
		Failed: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "pipeline_outbox_failed_total",
			Help: "Total outbox messages failed to publish.",
		}, []string{"topic"}),
	}

	reg.MustRegister(m.Pending, m.Published, m.Failed)
	return m
}

func Handler() http.Handler {
	return promhttp.Handler()
}

