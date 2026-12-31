package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRRR02HealthTransitions(t *testing.T) {
	h := newHealth("reefer-test")
	h.set("authority", true, true)
	h.set("delivery", false, false)
	wrapped := h.wrap(http.NotFoundHandler(), "integrated")
	check := func(method, path string, want int, text string) {
		t.Helper()
		rec := httptest.NewRecorder()
		wrapped.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		if rec.Code != want || !strings.Contains(rec.Body.String(), text) {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body.String())
		}
	}
	check("GET", "/readyz", 200, `"status":"degraded"`)
	h.set("delivery", false, true)
	check("GET", "/readyz", 200, `"status":"ready"`)
	h.set("authority", true, false)
	check("GET", "/readyz", 503, `"status":"not_ready"`)
	check("GET", "/livez", 200, `"status":"alive"`)
	check("POST", "/healthz", 405, "")
	check("GET", "/not-a-health-route", 404, "")
	h.set("authority", true, true)
	h.stop()
	check("GET", "/readyz", 503, `"status":"not_ready"`)
}

func TestRRR02WorkerRetriesAndCancels(t *testing.T) {
	h := newHealth("reefer-test")
	var count atomic.Int32
	entered := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := runtime{health: h, workers: []worker{{"retry", false, 10 * time.Millisecond, func(ctx context.Context) error {
		if count.Add(1) == 1 {
			return errors.New("temporary outage")
		}
		close(entered)
		<-ctx.Done()
		return ctx.Err()
	}}}}
	wg := r.supervise(ctx)
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("worker did not retry")
	}
	cancel()
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
	if count.Load() != 2 {
		t.Fatalf("unexpected worker invocation count %d", count.Load())
	}
}

func TestRRR02GracefulHTTPShutdown(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h := newHealth("reefer-test")
	workerStarted, workerStopped := make(chan struct{}), make(chan struct{})
	r := runtime{health: h, handler: h.wrap(http.NotFoundHandler(), "integrated"), workers: []worker{{"shutdown", true, time.Second, func(ctx context.Context) error {
		close(workerStarted)
		<-ctx.Done()
		close(workerStopped)
		return ctx.Err()
	}}}}
	done := make(chan error, 1)
	go func() { done <- serveRuntime(ctx, listener, "integrated", r) }()
	select {
	case <-workerStarted:
	case <-time.After(time.Second):
		t.Fatal("worker did not start")
	}
	client := &http.Client{Timeout: time.Second}
	response, err := client.Get("http://" + listener.Addr().String() + "/livez")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil || response.StatusCode != 200 || !strings.Contains(string(body), `"status":"alive"`) {
		t.Fatalf("live HTTP server: %d %s %v", response.StatusCode, body, err)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("HTTP server did not shut down")
	}
	select {
	case <-workerStopped:
	default:
		t.Fatal("shutdown completed before worker stopped")
	}
	if response, err := client.Get("http://" + listener.Addr().String() + "/livez"); err == nil {
		response.Body.Close()
		t.Fatal("listener remained open after shutdown")
	}
}
