package reeferreview

import (
	"log/slog"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

var operationalHTTPLogger = slog.New(slog.NewJSONHandler(os.Stderr, nil))

// HTTPMetrics records bounded, non-sensitive request statistics. Never log
// request paths, query parameters, credentials, user identities or content.
type HTTPMetrics struct {
	Requests       atomic.Uint64
	Errors         atomic.Uint64
	Limited        atomic.Uint64
	ServerErrors   atomic.Uint64
	Active         atomic.Int64
	TotalLatencyNS atomic.Uint64
	logger         *slog.Logger
}

// HTTPMetricsSnapshot is a process-local cumulative operational readout.
// Requests counts completed responses; Active counts in-flight requests.
type HTTPMetricsSnapshot struct {
	Requests       uint64 `json:"requests"`
	Errors         uint64 `json:"errors"`
	Limited        uint64 `json:"limited"`
	ServerErrors   uint64 `json:"server_errors"`
	Active         int64  `json:"active"`
	TotalLatencyNS uint64 `json:"total_latency_ns"`
}

func (m *HTTPMetrics) Snapshot() HTTPMetricsSnapshot {
	return HTTPMetricsSnapshot{
		Requests:       m.Requests.Load(),
		Errors:         m.Errors.Load(),
		Limited:        m.Limited.Load(),
		ServerErrors:   m.ServerErrors.Load(),
		Active:         m.Active.Load(),
		TotalLatencyNS: m.TotalLatencyNS.Load(),
	}
}

type statusObserver struct {
	http.ResponseWriter
	status int
}

func (w *statusObserver) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *statusObserver) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusObserver) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func metricMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions:
		return method
	default:
		return "OTHER"
	}
}

func (m *HTTPMetrics) Middleware(next http.Handler) http.Handler {
	logger := m.logger
	if logger == nil {
		logger = operationalHTTPLogger
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		m.Active.Add(1)
		defer m.Active.Add(-1)
		observed := &statusObserver{ResponseWriter: w}
		next.ServeHTTP(observed, r)
		status := observed.status
		if status == 0 {
			status = http.StatusOK
		}
		if status >= 400 {
			m.Errors.Add(1)
		}
		if status == http.StatusTooManyRequests {
			m.Limited.Add(1)
		}
		if status >= 500 {
			m.ServerErrors.Add(1)
		}
		duration := time.Since(start)
		m.TotalLatencyNS.Add(uint64(duration.Nanoseconds()))
		m.Requests.Add(1)
		logger.Info("reefer_http", "method", metricMethod(r.Method), "status", status, "duration_ms", duration.Milliseconds())
	})
}
