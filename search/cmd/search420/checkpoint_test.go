package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/search/httpapi"
	"github.com/420integrated/420-integrated/search/indexerclient"
)

const checkpointQuery = "checkpoint fixture"

type checkpointFixture struct {
	mu        sync.Mutex
	hash      string
	mode      string
	replaceOn string
	blockHash string
}

func checkpointHash(digit string) string {
	return "0x" + strings.Repeat(digit, 64)
}

func (f *checkpointFixture) replace(hash, mode, on string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hash, f.mode, f.replaceOn = hash, mode, on
}

func (f *checkpointFixture) serveIndexer(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.replaceOn == r.URL.Path {
		f.hash, f.replaceOn = checkpointHash("b"), ""
	}
	var data any
	switch r.URL.Path {
	case "/health":
		_ = json.NewEncoder(w).Encode(indexerclient.Health{Status: "ok", APIVersion: "v1"})
		return
	case "/ready":
		data = indexerclient.Readiness{Ready: true, DatabaseReady: true, ChainID: "420", IndexedHead: "100"}
	case "/v1/status":
		status := indexerclient.Status{ChainID: "420", IndexedHead: "100", IndexedHeadHash: f.hash,
			IndexedHeadTimestamp: strconv.FormatInt(time.Now().Unix(), 10)}
		status.Finality.Mode, status.Finality.SafeHead = f.mode, "100"
		if f.mode == "confirmations" {
			status.Finality.Confirmations = "12"
		}
		data = status
	case "/v1/search":
		hits := []indexerclient.SearchResult{}
		if r.URL.Query().Get("q") == "100" {
			hits = append(hits, indexerclient.SearchResult{Type: "block", Key: "100"})
		}
		data = hits
	case "/v1/blocks/100":
		hash := f.blockHash
		if hash == "" {
			hash = f.hash
		}
		data = indexerclient.Block{ChainID: "420", Number: "100", Hash: hash}
	case "/v1/services":
		fork := "original"
		if f.hash == checkpointHash("b") {
			fork = "replacement"
		}
		services := make([]indexerclient.ServiceSummary, 27)
		for i := range services {
			services[i] = indexerclient.ServiceSummary{
				ServiceID: fmt.Sprintf("%s %s %02d", checkpointQuery, fork, i), LatestVersion: 1,
			}
		}
		data = services
	default:
		http.NotFound(w, r)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"apiVersion": "v1", "data": data})
}

func newCheckpointApp(t *testing.T) (*httptest.Server, *checkpointFixture) {
	t.Helper()
	f := &checkpointFixture{hash: checkpointHash("a"), mode: "confirmations"}
	indexer := httptest.NewServer(http.HandlerFunc(f.serveIndexer))
	t.Cleanup(indexer.Close)
	cfg, err := loadConfig(env(map[string]string{"SEARCH_INDEXER_URL": indexer.URL}))
	if err != nil {
		t.Fatal(err)
	}
	server, err := newHTTPServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", server.Handler)
	mux.HandleFunc("POST /fixture/reorg", func(w http.ResponseWriter, _ *http.Request) {
		f.replace(checkpointHash("b"), "confirmations", "")
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /fixture/mid-query", func(w http.ResponseWriter, _ *http.Request) {
		f.replace(checkpointHash("a"), "finalized", "/v1/services")
		w.WriteHeader(http.StatusNoContent)
	})
	app := httptest.NewServer(mux)
	t.Cleanup(app.Close)
	return app, f
}

func checkpointPage(t *testing.T, app *httptest.Server, cursor string, want int) httpapi.SearchResponse {
	t.Helper()
	params := url.Values{"q": {checkpointQuery}, "limit": {"2"}}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	resp, err := app.Client().Get(app.URL + "/v1/search?" + params.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != want {
		t.Fatalf("status = %d, want %d, body = %s", resp.StatusCode, want, body)
	}
	var page httpapi.SearchResponse
	if want == http.StatusOK {
		if err := json.Unmarshal(body, &page); err != nil {
			t.Fatal(err)
		}
		if len(page.Results) != 2 || page.NextCursor == nil {
			t.Fatalf("missing results or cursor: %s", body)
		}
	} else if want == http.StatusConflict && (!strings.Contains(string(body), `"code":"snapshot_changed"`) ||
		strings.Contains(string(body), `"results"`)) {
		t.Fatalf("expected snapshot conflict with no results: %s", body)
	}
	return page
}

func TestSearchSnapshotReplayAndReorg(t *testing.T) {
	app, fixture := newCheckpointApp(t)
	first := checkpointPage(t, app, "", http.StatusOK)
	if first.Snapshot.IndexedBlockHash != checkpointHash("a") || first.Snapshot.SafeHeight != 100 ||
		first.Snapshot.FinalizedHeight != 0 || first.Snapshot.Confirmations != 12 {
		t.Fatalf("incorrect snapshot: %+v", first.Snapshot)
	}
	second := checkpointPage(t, app, *first.NextCursor, http.StatusOK)
	replay := checkpointPage(t, app, *first.NextCursor, http.StatusOK)
	if second.Snapshot != first.Snapshot || *second.NextCursor != *replay.NextCursor ||
		second.Results[0].ID == first.Results[0].ID || second.Results[0].ID == first.Results[1].ID ||
		!reflect.DeepEqual([]string{second.Results[0].ID, second.Results[1].ID}, []string{replay.Results[0].ID, replay.Results[1].ID}) {
		t.Fatal("cursor replay changed page membership or checkpoint")
	}
	fixture.replace(checkpointHash("b"), "confirmations", "")
	checkpointPage(t, app, *first.NextCursor, http.StatusConflict)
	recovered := checkpointPage(t, app, "", http.StatusOK)
	if recovered.Snapshot.IndexedHeight != first.Snapshot.IndexedHeight ||
		recovered.Snapshot.IndexedBlockHash != checkpointHash("b") || !strings.Contains(recovered.Results[0].SourceKey, "replacement") {
		t.Fatalf("first page did not recover on the replacement block: %+v", recovered.Snapshot)
	}
	// Changing only the finality context also invalidates the cursor.
	fixture.replace(checkpointHash("b"), "finalized", "")
	checkpointPage(t, app, *recovered.NextCursor, http.StatusConflict)
	finalized := checkpointPage(t, app, "", http.StatusOK)
	if finalized.Snapshot.FinalizedHeight != 100 || finalized.Snapshot.SafeHeight != 100 {
		t.Fatalf("finalized context missing: %+v", finalized.Snapshot)
	}
	fixture.replace(checkpointHash("b"), "head", "")
	head := checkpointPage(t, app, "", http.StatusOK)
	if head.Snapshot.FinalityMode != "head" || head.Snapshot.SafeHeight != 0 || head.Snapshot.FinalizedHeight != 0 {
		t.Fatalf("head policy overstated finality: %+v", head.Snapshot)
	}
}

func TestSearchRejectsMidQueryCheckpointChanges(t *testing.T) {
	for _, route := range []string{"/v1/search", "/v1/services"} {
		t.Run(route, func(t *testing.T) {
			app, fixture := newCheckpointApp(t)
			fixture.replace(checkpointHash("a"), "confirmations", route)
			checkpointPage(t, app, "", http.StatusConflict)
			recovered := checkpointPage(t, app, "", http.StatusOK)
			if recovered.Snapshot.IndexedBlockHash != checkpointHash("b") {
				t.Fatalf("expected replacement checkpoint: %+v", recovered.Snapshot)
			}
		})
	}
}

func TestSearchSnapshotChecksTipAndReportsResultFinality(t *testing.T) {
	app, fixture := newCheckpointApp(t)
	for _, check := range []struct {
		mode, badge     string
		safe, finalized bool
	}{
		{"head", "head", false, false},
		{"confirmations", "safe", true, false},
		{"finalized", "finalized", true, true},
	} {
		fixture.replace(checkpointHash("a"), check.mode, "")
		resp, err := app.Client().Get(app.URL + "/v1/search?q=100")
		if err != nil {
			t.Fatal(err)
		}
		var page httpapi.SearchResponse
		err = json.NewDecoder(resp.Body).Decode(&page)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 || len(page.Results) != 1 {
			t.Fatalf("expected head result in %s mode, got %d (%v)", check.mode, resp.StatusCode, err)
		}
		p := page.Results[0].Provenance
		if string(p.Finality) != check.badge || (p.SafeHeight != nil) != check.safe || (p.FinalizedHeight != nil) != check.finalized {
			t.Fatalf("incorrect row finality in %s mode: %+v", check.mode, p)
		}
	}
	fixture.mu.Lock()
	fixture.blockHash = checkpointHash("b")
	fixture.mu.Unlock()
	resp, err := app.Client().Get(app.URL + "/v1/search?q=100")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("accepted result from a different block at the checkpoint height: %d", resp.StatusCode)
	}
}

func TestBrowserSearchCheckpoint(t *testing.T) {
	if os.Getenv("SEARCH_BROWSER_TEST") != "1" {
		t.Skip("Chromium qualification is run separately")
	}
	app, _ := newCheckpointApp(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "../../web/test/checkpoint.mjs", app.URL, checkpointQuery)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Search snapshot Chromium qualification: %v\n%s", err, output)
	}
	t.Log(string(output))
}
