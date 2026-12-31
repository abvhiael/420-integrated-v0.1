package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	reefer "github.com/420integrated/420-integrated/reefer-review"
)

func TestRRR15OperationalAlertsAndRecovery(t *testing.T) {
	var logs bytes.Buffer
	h := newHealth("reefer-test")
	h.logger = slog.New(slog.NewJSONHandler(&logs, nil))
	m := &reefer.HTTPMetrics{}
	r := runtime{health: h, metrics: m}
	h.set("authority", true, true)
	h.set("authority", true, false)
	h.set("authority", true, false)
	h.set("delivery", false, false)
	if s := h.snapshot(); s.CriticalUnavailable != 1 || s.OptionalUnavailable != 1 {
		t.Fatalf("unexpected health counts: %+v", s)
	}
	m.Requests.Add(20)
	m.ServerErrors.Add(5)
	m.Limited.Add(10)
	prior := r.reportOperationalHealth(reefer.HTTPMetricsSnapshot{})
	r.reportOperationalHealth(prior)
	h.set("authority", true, true)
	h.set("delivery", false, true)
	if s := h.snapshot(); s.CriticalUnavailable != 0 || s.OptionalUnavailable != 0 {
		t.Fatalf("recovery not reflected: %+v", s)
	}
	counts := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var event map[string]any
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatal(err)
		}
		counts[event["msg"].(string)]++
	}
	for event, expected := range map[string]int{
		"reefer_dependency_unavailable": 2,
		"reefer_dependency_recovered":   2,
		"reefer_operational_metrics":    2,
		"reefer_http_error_alert":       1,
		"reefer_http_rate_limit_alert":  1,
	} {
		if counts[event] != expected {
			t.Errorf("%s: got %d, want %d", event, counts[event], expected)
		}
	}
}

func TestRRR15TelemetrySupervisorCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	r := runtime{health: newHealth("reefer-test"), metrics: &reefer.HTTPMetrics{}}
	wg := r.supervise(ctx)
	cancel()
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("telemetry worker failed to terminate")
	}
}

func TestRRR15RSSOperationalHealth(t *testing.T) {
	for _, state := range []string{"pending", "stale", "backoff", "circuit-open"} {
		if err := rssOperationalHealth([]reefer.FeedSourceHealth{{Enabled: true, State: state}}); err == nil {
			t.Errorf("enabled %s source was incorrectly healthy", state)
		}
	}
	if err := rssOperationalHealth([]reefer.FeedSourceHealth{{Enabled: true, State: "fresh"}, {Enabled: false, State: "disabled"}}); err != nil {
		t.Fatal(err)
	}
}
