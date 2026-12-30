
package metrics

import (
    "log"
    "net/http"
    "runtime"
    "time"

    "github.com/northwindlight/cputemp"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
    cpuTemp  prometheus.Gauge
    numOfCPU prometheus.Gauge
    memAlloc prometheus.Gauge

    checksTotal   *prometheus.CounterVec
    checkDuration *prometheus.HistogramVec
}

func NewMetrics(reg prometheus.Registerer) *Metrics {
    m := &Metrics{
        cpuTemp: prometheus.NewGauge(prometheus.GaugeOpts{
            Name: "cpu_temperature_celsius",
            Help: "Current temperature of the CPU.",
        }),

        numOfCPU: prometheus.NewGauge(prometheus.GaugeOpts{
            Name: "number_of_cpus",
            Help: "Number of logical CPUs available.",
        }),

        memAlloc: prometheus.NewGauge(prometheus.GaugeOpts{
            Name: "memory_allocated_bytes",
            Help: "Total bytes of allocated memory.",
        }),

        checksTotal: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "beacon_checks_total",
                Help: "Total number of endpoint checks.",
            },
            []string{"status"},
        ),

        checkDuration: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "beacon_check_duration_seconds",
                Help:    "Duration of endpoint checks in seconds.",
                Buckets: prometheus.DefBuckets,
            },
            []string{"status"},
        ),
    }

    reg.MustRegister(
        m.cpuTemp,
        m.numOfCPU,
        m.memAlloc,
        m.checksTotal,
        m.checkDuration,
    )

    return m
}

// Record an endpoint check.
func (m *Metrics) RecordCheck(status string, duration time.Duration) {
    m.checksTotal.WithLabelValues(status).Inc()
    m.checkDuration.WithLabelValues(status).Observe(duration.Seconds())
}

func main() {
    reg := prometheus.NewRegistry()

    var mem runtime.MemStats
    runtime.ReadMemStats(&mem)

    temp, err := cputemp.GetCPUTemperature()
    if err != nil {
        log.Printf("Unable to read CPU temperature: %v", err)
    }

    m := NewMetrics(reg)

    if err == nil {
        m.cpuTemp.Set(temp)
    }

    m.numOfCPU.Set(float64(runtime.NumCPU()))
    m.memAlloc.Set(float64(mem.Alloc))

    http.Handle("/metrics", promhttp.HandlerFor(
        reg,
        promhttp.HandlerOpts{},
    ))

    log.Println("Prometheus metrics available at :8080/metrics")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
