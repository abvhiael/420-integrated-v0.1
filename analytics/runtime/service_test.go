package runtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/analytics/indexerclient"
)

func TestRefreshQualifiesIndexerAndMarksReady(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "apiVersion": "v1"})
		case "/ready":
			_ = json.NewEncoder(w).Encode(map[string]any{"apiVersion": "v1", "data": map[string]any{"ready": true, "databaseReady": true, "chainId": "420", "indexedHead": "100"}})
		case "/v1/status":
			_ = json.NewEncoder(w).Encode(map[string]any{"apiVersion": "v1", "data": map[string]any{"chainId": "420", "indexedHead": "100", "indexedHeadHash": "0x" + strings.Repeat("a", 64), "indexedHeadTimestamp": strconv.FormatInt(now.Unix(), 10), "lag": "0", "authoritative": false, "finality": map[string]any{"mode": "confirmations", "confirmations": "5", "safeHead": "95"}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := indexerclient.New(server.URL, 420, time.Second, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	catalog := NewCatalog()
	service, err := New(client, catalog, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !catalog.Ready() {
		t.Fatal("catalog should be ready")
	}
	status := catalog.Status()
	if status.ChainID != 420 || status.IndexedHeight != 100 || status.SafeHeight != 95 || status.Canonical || status.Stale {
		t.Fatalf("unexpected status: %#v", status)
	}
}

func TestRefreshFailsClosed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", http.StatusServiceUnavailable) }))
	defer server.Close()
	client, _ := indexerclient.New(server.URL, 420, time.Second, time.Minute)
	catalog := NewCatalog()
	service, _ := New(client, catalog, time.Minute)
	if err := service.Refresh(context.Background()); err == nil {
		t.Fatal("expected refresh error")
	}
	if catalog.Ready() {
		t.Fatal("failed qualification must fail readiness closed")
	}
	if !catalog.Status().Stale {
		t.Fatal("failed qualification should expose stale status")
	}
}

func TestSingleCheckpointReorgAndOutageRecovery(t *testing.T) {
	stamp := strconv.FormatInt(time.Now().Unix(), 10)
	var calls atomic.Int64
	var state atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if state.Load() == 2 {
			w.WriteHeader(503)
			return
		}
		enc := json.NewEncoder(w)
		switch r.URL.Path {
		case "/health":
			_ = enc.Encode(map[string]any{"status": "ok", "apiVersion": "v1"})
		case "/ready":
			_ = enc.Encode(map[string]any{"apiVersion": "v1", "data": map[string]any{"chainId": "420", "indexedHead": "100", "ready": true, "databaseReady": true}})
		case "/v1/status":
			calls.Add(1)
			hash := strings.Repeat("a", 64)
			if state.Load() == 1 {
				hash = strings.Repeat("b", 64)
			}
			_ = enc.Encode(map[string]any{"apiVersion": "v1", "data": map[string]any{"chainId": "420", "indexedHead": "100", "indexedHeadHash": "0x" + hash,
				"indexedHeadTimestamp": stamp, "finality": map[string]any{"mode": "head", "safeHead": "100"}}})
		}
	}))
	defer server.Close()
	client, _ := indexerclient.New(server.URL, 420, time.Second, time.Minute)
	cat := NewCatalog()
	s, _ := New(client, cat, time.Minute)
	ctx := context.Background()
	if err := s.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	first := cat.View()
	if calls.Load() != 1 || !first.Ready || first.Status.SafeHeight != 0 || first.Status.FinalizedHeight != 0 || len(first.Metrics) != 1 {
		t.Fatalf("invalid head response: %+v", first)
	}
	state.Store(1)
	if err := s.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	second := cat.View()
	if !second.Ready || len(second.Snapshots) != 1 || second.Snapshot.ID == first.Snapshot.ID || second.Status.IndexedHeadHash == first.Status.IndexedHeadHash {
		t.Fatalf("head replacement failed: %+v", second)
	}
	state.Store(2)
	if err := s.Refresh(ctx); err == nil || cat.View().Ready || !cat.View().Status.Stale {
		t.Fatal("outage did not invalidate projection")
	}
	state.Store(1)
	if err := s.Refresh(ctx); err != nil || !cat.View().Ready {
		t.Fatalf("recovery failed: %v", err)
	}
}
