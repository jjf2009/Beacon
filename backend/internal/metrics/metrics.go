package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	ChecksTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "beacon_checks_total",
			Help: "Total number of endpoint checks.",
		},
		[]string{"status"},
	)

	CheckDuration = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "beacon_check_duration_ms",
			Help:    "Duration of endpoint checks in milliseconds.",
			Buckets: []float64{10, 50, 100, 200, 500, 1000, 5000},
		},
	)
)

func init() {
	prometheus.MustRegister(ChecksTotal, CheckDuration)
}

// RecordCheck increments the check counter and records the duration histogram.
func RecordCheck(status string, durationMs float64) {
	ChecksTotal.WithLabelValues(status).Inc()
	CheckDuration.Observe(durationMs)
}
