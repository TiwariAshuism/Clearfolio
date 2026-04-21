package observability

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	CacheHits       prometheus.Counter
	CacheMisses     prometheus.Counter
	FetchLatencySec *prometheus.HistogramVec
	ProviderErrors  *prometheus.CounterVec
	GlitchDrops     prometheus.Counter
}

func NewMetrics(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		CacheHits: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "price_cache_hits_total",
			Help: "Number of cache hits for price reads.",
		}),
		CacheMisses: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "price_cache_misses_total",
			Help: "Number of cache misses for price reads.",
		}),
		FetchLatencySec: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "price_fetch_latency_seconds",
			Help:    "Provider fetch latency in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"provider"}),
		ProviderErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "price_provider_errors_total",
			Help: "Provider failures by provider name.",
		}, []string{"provider"}),
		GlitchDrops: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "price_glitch_drops_total",
			Help: "Quotes dropped by sanity checks.",
		}),
	}

	reg.MustRegister(
		m.CacheHits,
		m.CacheMisses,
		m.FetchLatencySec,
		m.ProviderErrors,
		m.GlitchDrops,
	)

	return m
}

