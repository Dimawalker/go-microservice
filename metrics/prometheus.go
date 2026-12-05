package metrics

import (
    "net/http"
    "strconv"
    "time"

    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
    TotalRequests = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "endpoint", "status"},
    )

    RequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "Request duration",
            Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1},
        },
        []string{"method", "endpoint"},
    )

    InFlight = prometheus.NewGauge(
        prometheus.GaugeOpts{
            Name: "http_in_flight_requests",
            Help: "Current number of in-flight requests",
        },
    )
)

func init() {
    prometheus.MustRegister(TotalRequests, RequestDuration, InFlight)
}

type statusRecorder struct {
    http.ResponseWriter
    status int
}

func (r *statusRecorder) WriteHeader(code int) {
    r.status = code
    r.ResponseWriter.WriteHeader(code)
}

func MetricsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        InFlight.Inc()
        rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
        next.ServeHTTP(rec, r)
        InFlight.Dec()

        path := r.URL.Path
        // нормализация: /api/users/42 -> /api/users/{id}
        if len(path) > len("/api/users/") && path[:len("/api/users/")] == "/api/users/" {
            if _, err := strconv.Atoi(path[len("/api/users/"):]); err == nil {
                path = "/api/users/{id}"
            }
        }

        TotalRequests.WithLabelValues(r.Method, path, strconv.Itoa(rec.status)).Inc()
        RequestDuration.WithLabelValues(r.Method, path).Observe(time.Since(start).Seconds())
    })
}

func Handler() http.Handler { return promhttp.Handler() }