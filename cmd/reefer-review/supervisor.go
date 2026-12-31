package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync"
	"syscall"
	"time"

	reefer "github.com/420integrated/420-integrated/reefer-review"
)

var runtimeOperationalLogger = slog.New(slog.NewJSONHandler(os.Stderr, nil))

type runtimeHealth struct {
	mu       sync.RWMutex
	critical map[string]bool
	optional map[string]bool
	service  string
	stopping bool
	logger   *slog.Logger
}

func newHealth(service string) *runtimeHealth {
	return &runtimeHealth{critical: map[string]bool{}, optional: map[string]bool{}, service: service, logger: runtimeOperationalLogger}
}

func (h *runtimeHealth) set(name string, critical, ok bool) {
	h.mu.Lock()
	states := h.optional
	if critical {
		states = h.critical
	}
	previous, known := states[name]
	states[name] = ok
	h.mu.Unlock()
	if known && previous == ok {
		return
	}
	logger := h.logger
	if logger == nil {
		logger = runtimeOperationalLogger
	}
	if !ok {
		level := slog.LevelWarn
		action := "inspect dependency health and retry/backoff state"
		if critical {
			level = slog.LevelError
			action = "inspect critical dependency and keep release traffic gated"
		}
		logger.Log(context.Background(), level, "reefer_dependency_unavailable", "component", name, "critical", critical, "action", action)
	} else if known {
		logger.Info("reefer_dependency_recovered", "component", name, "critical", critical)
	}
}

type healthMetrics struct {
	CriticalUnavailable int  `json:"critical_unavailable"`
	OptionalUnavailable int  `json:"optional_unavailable"`
	Stopping            bool `json:"stopping"`
}

func (h *runtimeHealth) snapshot() healthMetrics {
	h.mu.RLock()
	defer h.mu.RUnlock()
	result := healthMetrics{Stopping: h.stopping}
	for _, ok := range h.critical {
		if !ok {
			result.CriticalUnavailable++
		}
	}
	for _, ok := range h.optional {
		if !ok {
			result.OptionalUnavailable++
		}
	}
	return result
}

func (h *runtimeHealth) stop() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stopping = true
}

func (h *runtimeHealth) wrap(handler http.Handler, mode string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/livez" && r.URL.Path != "/readyz" && r.URL.Path != "/healthz" {
			handler.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		h.mu.RLock()
		ready, degraded := !h.stopping, false
		for _, ok := range h.critical {
			ready = ready && ok
		}
		for _, ok := range h.optional {
			degraded = degraded || !ok
		}
		h.mu.RUnlock()
		status, code := "ready", http.StatusOK
		if r.URL.Path == "/livez" {
			status = "alive"
		} else if !ready {
			status, code = "not_ready", http.StatusServiceUnavailable
		} else if degraded {
			status = "degraded"
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": status, "service": h.service, "mode": mode})
	})
}

type worker struct {
	name     string
	critical bool
	interval time.Duration
	run      func(context.Context) error
}

type runtime struct {
	handler         http.Handler
	health          *runtimeHealth
	workers         []worker
	publicationPath string
	metrics         *reefer.HTTPMetrics
}

// reportOperationalHealth emits process-local metrics to the operator log, not
// an unauthenticated public endpoint. Health transitions are separately alerted.
func (r runtime) reportOperationalHealth(previous reefer.HTTPMetricsSnapshot) reefer.HTTPMetricsSnapshot {
	current := r.metrics.Snapshot()
	health := r.health.snapshot()
	logger := r.health.logger
	if logger == nil {
		logger = runtimeOperationalLogger
	}
	logger.Info("reefer_operational_metrics", "http", current, "health", health)
	completed := current.Requests - previous.Requests
	serverErrors := current.ServerErrors - previous.ServerErrors
	limited := current.Limited - previous.Limited
	if completed >= 10 && serverErrors >= 5 && float64(serverErrors)/float64(completed) >= 0.05 {
		logger.Warn("reefer_http_error_alert", "server_errors", serverErrors, "requests", completed, "action", "inspect readiness and dependency health")
	}
	if limited >= 10 {
		logger.Warn("reefer_http_rate_limit_alert", "limited", limited, "action", "review ingress capacity and approved edge abuse controls")
	}
	return current
}

func (r runtime) supervise(ctx context.Context) *sync.WaitGroup {
	wg := new(sync.WaitGroup)
	if r.metrics != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ticker := time.NewTicker(time.Minute)
			defer ticker.Stop()
			previous := r.metrics.Snapshot()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					previous = r.reportOperationalHealth(previous)
				}
			}
		}()
	}
	for _, w := range r.workers {
		wg.Add(1)
		go func(w worker) {
			defer wg.Done()
			timer := time.NewTimer(0)
			defer timer.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-timer.C:
				}
				if ctx.Err() != nil {
					return
				}
				err := w.run(ctx)
				if ctx.Err() == nil {
					r.health.set(w.name, w.critical, err == nil)
				}
				// Wait after completion, rather than accumulating missed ticks.
				timer.Reset(w.interval)
			}
		}(w)
	}
	return wg
}

// serveRuntime owns the listener and cancels the workers on every exit path.
func serveRuntime(ctx context.Context, listener net.Listener, mode string, r runtime) error {
	defer listener.Close()
	if r.publicationPath != "" {
		lease, err := acquirePublicationRuntimeLease(r.publicationPath)
		if err != nil {
			return err
		}
		defer lease.Close()
	}
	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	wg := r.supervise(workerCtx)
	server := &http.Server{Handler: r.handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	errs := make(chan error, 1)
	go func() { errs <- server.Serve(listener) }()
	log.Printf("ReeferReview mode=%s listening on %s", mode, listener.Addr())
	var err error
	select {
	case err = <-errs:
	case <-ctx.Done():
	}
	r.health.stop()
	cancel()
	shutdownCtx, stop := context.WithTimeout(context.Background(), 15*time.Second)
	defer stop()
	shutdownErr := server.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		_ = server.Close()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-shutdownCtx.Done():
		shutdownErr = errors.Join(shutdownErr, shutdownCtx.Err())
	}
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	return errors.Join(err, shutdownErr)
}

func acquirePublicationRuntimeLease(path string) (*os.File, error) {
	f, err := os.OpenFile(path+".runtime-lock", os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		_ = f.Close()
		return nil, errors.New("invalid publication runtime lease")
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, errors.New("publication state already has a serving runtime")
	}
	return f, nil
}
