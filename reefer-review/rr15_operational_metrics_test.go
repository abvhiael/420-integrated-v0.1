package reeferreview

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestRRR15MetricsConcurrentAndRedacted(t *testing.T) {
	var logs bytes.Buffer
	m := &HTTPMetrics{logger: slog.New(slog.NewJSONHandler(&logs, nil))}
	h := m.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			method := "GET"
			if i%2 == 0 {
				method = "POST"
			}
			req := httptest.NewRequest(method, "/v1/news?ignored=private-marker", strings.NewReader("private-body"))
			req.Header.Set("Authorization", "Bearer private-token")
			h.ServeHTTP(httptest.NewRecorder(), req)
		}(i)
	}
	wg.Wait()
	s := m.Snapshot()
	if s.Requests != 20 || s.Errors != 20 || s.ServerErrors != 10 || s.Limited != 10 || s.Active != 0 {
		t.Fatalf("unexpected counters: %+v", s)
	}
	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 20 {
		t.Fatalf("expected 20 log records, got %d", len(lines))
	}
	for _, line := range lines {
		var row map[string]any
		if err := json.Unmarshal([]byte(line), &row); err != nil || row["msg"] != "reefer_http" {
			t.Fatalf("invalid structured log: %v", err)
		}
		if strings.Contains(line, "private-") || strings.Contains(line, "/v1/news") {
			t.Fatal("unexpected request content in operational log")
		}
	}
}

func TestRRR15RuntimeOwnedAPIMetrics(t *testing.T) {
	m := &HTTPMetrics{logger: slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))}
	h := (HTTP{}).NewsOnlyHandlerWithMetrics(m)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/readyz", nil))
	if s := m.Snapshot(); s.Requests != 1 || s.ServerErrors != 1 || s.Active != 0 {
		t.Fatalf("unexpected bound runtime metrics: %+v", s)
	}
}
