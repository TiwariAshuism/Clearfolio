package handler

import (
	"bytes"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
	"gofr.dev/pkg/gofr"
	resTypes "gofr.dev/pkg/gofr/http/response"
)

func Metrics(g prometheus.Gatherer) func(*gofr.Context) (any, error) {
	return func(c *gofr.Context) (any, error) {
		if g == nil {
			g = prometheus.DefaultGatherer
		}

		mfs, err := g.Gather()
		if err != nil {
			return nil, err
		}

		var buf bytes.Buffer
		enc := expfmt.NewEncoder(&buf, expfmt.FmtText)
		for _, mf := range mfs {
			if err := enc.Encode(mf); err != nil {
				return nil, err
			}
		}

		return resTypes.File{
			ContentType: "text/plain; version=0.0.4; charset=utf-8",
			Content:     buf.Bytes(),
		}, nil
	}
}

