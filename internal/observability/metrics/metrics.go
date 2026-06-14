package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Recorder struct {
	ops *prometheus.HistogramVec
}

func New(reg prometheus.Registerer) *Recorder {
	ops := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "mis_operation_duration_seconds",
		Help:    "Marketplace integration service operation duration.",
		Buckets: prometheus.DefBuckets,
	}, []string{"operation", "status"})
	reg.MustRegister(ops)
	return &Recorder{ops: ops}
}

func (r *Recorder) ObserveOperation(operation, status string, duration time.Duration) {
	r.ops.WithLabelValues(operation, status).Observe(duration.Seconds())
}

func Handler(reg prometheus.Gatherer) http.Handler {
	return promhttp.HandlerFor(reg, promhttp.HandlerOpts{})
}
