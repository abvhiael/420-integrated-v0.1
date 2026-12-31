package main

import (
	"bufio"
	"context"
	"encoding/json"
	"encoding/pem"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	reefer "github.com/420integrated/420-integrated/reefer-review"
	"github.com/420integrated/420-integrated/search/indexerclient"
	"github.com/420integrated/420-integrated/search/reeferprojection"
	searchresult "github.com/420integrated/420-integrated/search/result"
)

type rr07IndexerState struct {
	Head        int    `json:"head"`
	BlockHash   string `json:"block_hash"`
	Genesis     string `json:"genesis"`
	Stale       bool   `json:"stale"`
	Unavailable bool   `json:"unavailable"`
}

func rr07Word(v string) string { return "0x" + strings.Repeat(v, 64) }
func rr07Child(t *testing.T, cmd *exec.Cmd) func() {
	t.Helper()
	var once sync.Once
	stop := func() {
		once.Do(func() {
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		})
	}
	t.Cleanup(stop)
	return stop
}
func rr07Indexer(t *testing.T) (string, func(rr07IndexerState)) {
	t.Helper()
	statePath := filepath.Join(t.TempDir(), "chain.json")
	set := func(s rr07IndexerState) {
		raw, e := json.Marshal(s)
		if e != nil {
			t.Fatal(e)
		}
		tmp := statePath + ".tmp"
		if e = os.WriteFile(tmp, raw, 0600); e != nil {
			t.Fatal(e)
		}
		if e = os.Rename(tmp, statePath); e != nil {
			t.Fatal(e)
		}
	}
	set(rr07IndexerState{Head: 45, BlockHash: rr07Word("a"), Genesis: rr07Word("a")})
	if dist := os.Getenv("RR07_INDEXER_DIST"); dist != "" {
		cmd := exec.Command("node", "testdata/rr07-indexer.mjs", dist, statePath)
		stdout, e := cmd.StdoutPipe()
		if e != nil {
			t.Fatal(e)
		}
		cmd.Stderr = os.Stderr
		if e = cmd.Start(); e != nil {
			t.Fatal(e)
		}
		rr07Child(t, cmd)
		ready := make(chan string, 1)
		go func() {
			s := bufio.NewScanner(stdout)
			if s.Scan() {
				ready <- s.Text()
			} else {
				ready <- ""
			}
			for s.Scan() {
			}
		}()
		select {
		case endpoint := <-ready:
			if !strings.HasPrefix(endpoint, "http://127.0.0.1:") {
				t.Fatalf("Indexer fixture: %q", endpoint)
			}
			t.Log("RR07 actual canonical Indexer HTTP adapter with local SQL row fixture")
			return endpoint, set
		case <-time.After(15 * time.Second):
			t.Fatal("Indexer fixture startup timeout")
		}
	}
	if os.Getenv("RR07_REQUIRE_ACTUAL") == "1" {
		t.Fatal("actual Indexer adapter required")
	}
	// Standard Go test fallback uses the exact public DTO/HTTP contract. The
	// isolated qualification supplies the compiled canonical Indexer adapter.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, e := os.ReadFile(statePath)
		var s rr07IndexerState
		if e != nil || json.Unmarshal(raw, &s) != nil || s.Unavailable {
			w.WriteHeader(503)
			return
		}
		stamp := time.Now().Unix()
		if s.Stale {
			stamp -= 3600
		}
		var data any
		switch r.URL.Path {
		case "/health":
			data = map[string]any{"status": "ok", "apiVersion": "v1"}
		case "/ready":
			data = map[string]any{"ready": true, "databaseReady": true, "chainId": "420", "indexedHead": strconv.Itoa(s.Head)}
		case "/v1/status":
			data = map[string]any{"chainId": "420", "indexedHead": strconv.Itoa(s.Head), "indexedHeadHash": rr07Word("c"), "indexedHeadTimestamp": strconv.FormatInt(stamp, 10), "authoritative": false, "finality": map[string]any{"mode": "finalized", "safeHead": strconv.Itoa(s.Head)}}
		case "/v1/blocks/0":
			data = map[string]any{"chainId": "420", "number": "0", "hash": s.Genesis}
		case "/v1/blocks/42":
			data = map[string]any{"chainId": "420", "number": "42", "hash": s.BlockHash}
		default:
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"apiVersion": "v1", "data": data})
	}))
	t.Cleanup(srv.Close)
	return srv.URL, set
}
func rr07Search(t *testing.T, source *httptest.Server, idx, sourceToken, providerToken, base string) (http.Handler, func()) {
	t.Helper()
	if bin := os.Getenv("RR07_SEARCH_BIN"); bin != "" {
		l, e := net.Listen("tcp", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		addr := l.Addr().String()
		_ = l.Close()
		ca := filepath.Join(t.TempDir(), "source-ca.pem")
		if e = os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: source.Certificate().Raw}), 0600); e != nil {
			t.Fatal(e)
		}
		cmd := exec.Command(bin)
		cmd.Env = append(os.Environ(), "SEARCH_LISTEN_ADDR="+addr, "SEARCH_INDEXER_URL="+idx, "SEARCH_CHAIN_ID=420", "SEARCH_REEFER_SOURCE_ORIGIN="+source.URL, "SEARCH_REEFER_SOURCE_TOKEN="+sourceToken, "SEARCH_REEFER_PROVIDER_TOKEN="+providerToken, "SEARCH_REEFER_ARTICLE_BASE="+base, "SEARCH_REEFER_NETWORK=local", "SSL_CERT_FILE="+ca)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if e = cmd.Start(); e != nil {
			t.Fatal(e)
		}
		stop := rr07Child(t, cmd)
		endpoint := "http://" + addr
		client := &http.Client{Timeout: time.Second}
		ready := false
		for i := 0; i < 100; i++ {
			req, _ := http.NewRequest("GET", endpoint+reeferprojection.ProviderPath+"health", nil)
			req.Header.Set("Authorization", "Bearer "+providerToken)
			resp, e := client.Do(req)
			if e == nil {
				_ = resp.Body.Close()
				if resp.StatusCode == 200 {
					ready = true
					break
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
		if !ready {
			t.Fatal("actual Search executable startup failed")
		}
		u, _ := url.Parse(endpoint)
		t.Log("RR07 actual 420Search executable")
		return httputil.NewSingleHostReverseProxy(u), stop
	}
	if os.Getenv("RR07_REQUIRE_ACTUAL") == "1" {
		t.Fatal("actual Search executable required")
	}
	reader, e := indexerclient.New(idx, 420, time.Second, time.Minute)
	if e != nil {
		t.Fatal(e)
	}
	c, e := reeferprojection.New(source.URL, sourceToken, providerToken, base, "local", 420, reader, source.Client())
	if e != nil {
		t.Fatal(e)
	}
	return c.Handler(), func() {}
}

func TestRRR07ActualSearchLifecycle(t *testing.T) {
	ctx := context.Background()
	const actor = "writer.420"
	const wallet = "0x1111111111111111111111111111111111111111"
	identity := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(providerHealth{ServiceID: "420/service/identity/v1", ChainID: 420, Network: "local", Ready: true, Protocol: reefer.WalletSessionProtocol, Origin: "https://reefer.example"})
		case "/verify":
			var in reefer.WalletSessionToken
			if json.NewDecoder(r.Body).Decode(&in) != nil || in.Token != "writer" || in.Audience != reefer.ServiceID {
				w.WriteHeader(401)
				return
			}
			_ = json.NewEncoder(w).Encode(reefer.SessionClaims{SessionID: "rr07-session", Subject: actor, Wallet: wallet, Audience: reefer.ServiceID, ChainID: 420, Network: "local", ExpiresAt: time.Now().Add(time.Hour), IdentityActive: true, Capabilities: map[string]bool{reefer.CapabilityAuthor: true, reefer.CapabilityModerator: true, reefer.CapabilityPublisher: true}})
		default:
			w.WriteHeader(404)
		}
	})
	cfg, client, _ := rrRuntimeFixtureWithIdentity(t, identity, actor, wallet)
	// Retain the qualified Rights boundary fixture for this Search-specific test,
	// with explicit invalidation/outage controls. RR-R06 actual EVM is unchanged.
	var rightsMode atomic.Int32
	original, _ := url.Parse(cfg.integrated.Rights.URL)
	rightsProxy := httputil.NewSingleHostReverseProxy(original)
	rightsProxy.Transport = client.Transport
	rights := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == cfg.integrated.Rights.Paths["revalidate"] {
			switch rightsMode.Load() {
			case 1:
				w.WriteHeader(403)
				return
			case 2:
				w.WriteHeader(503)
				return
			}
		}
		rightsProxy.ServeHTTP(w, r)
	}))
	defer rights.Close()
	cfg.integrated.Rights.URL = rights.URL
	type currentHandler struct{ h http.Handler }
	var owner atomic.Pointer[currentHandler]
	var sourceDown atomic.Bool
	source := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := owner.Load()
		if h == nil || sourceDown.Load() {
			w.WriteHeader(503)
			return
		}
		h.h.ServeHTTP(w, r)
	}))
	defer source.Close()
	idx, setIndex := rr07Indexer(t)
	sourceToken := os.Getenv(cfg.integrated.SearchSourceTokenEnv)
	providerToken := os.Getenv(cfg.integrated.Search.TokenEnv)
	h, stop := rr07Search(t, source, idx, sourceToken, providerToken, cfg.integrated.ArticleURL)
	defer stop()
	var search atomic.Pointer[currentHandler]
	search.Store(&currentHandler{h})
	var searchDown atomic.Bool
	searchTLS := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if searchDown.Load() {
			w.WriteHeader(503)
			return
		}
		search.Load().h.ServeHTTP(w, r)
	}))
	defer searchTLS.Close()
	cfg.integrated.Search.URL = searchTLS.URL
	for _, op := range []string{"health", "upsert", "delete", "list"} {
		cfg.integrated.Search.Paths[op] = reeferprojection.ProviderPath + op
	}
	app, e := composeRuntime(ctx, cfg, client)
	if e != nil {
		t.Fatal(e)
	}
	owner.Store(&currentHandler{app.handler})
	request := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		rec := runtimeRequest(app.handler, method, path, "writer", body)
		if rec.Code != 200 {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body.String())
		}
		return rec
	}
	create := func(key, title, visibility string) string {
		t.Helper()
		raw, _ := json.Marshal(map[string]string{"idempotency_key": key, "title": title, "summary": "public summary " + title, "body": "BODY-SECRET-" + key, "visibility": visibility})
		rec := request("POST", "/v1/publications", string(raw))
		var v struct {
			Data reefer.Publication `json:"data"`
		}
		if json.Unmarshal(rec.Body.Bytes(), &v) != nil || v.Data.ID == "" {
			t.Fatal("draft ID missing")
		}
		return "/v1/publications/" + v.Data.ID
	}
	discovery := func(q string, status, count int) []searchresult.Result {
		t.Helper()
		rec := runtimeRequest(search.Load().h, "GET", reeferprojection.DiscoveryPath+"?q="+url.QueryEscape(q), "", "")
		if rec.Code != status {
			t.Fatalf("discovery %q: %d %s", q, rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "BODY-SECRET") || strings.Contains(rec.Body.String(), "body_ref") || strings.Contains(rec.Body.String(), "holder_wallet") || strings.Contains(rec.Body.String(), "rights_provenance") {
			t.Fatal("nonprojection metadata leaked")
		}
		if status != 200 {
			return nil
		}
		var v struct {
			Items     []searchresult.Result `json:"items"`
			Canonical bool                  `json:"canonicalAuthority"`
		}
		if json.Unmarshal(rec.Body.Bytes(), &v) != nil || v.Canonical || len(v.Items) != count {
			t.Fatalf("discovery %q unexpected: %s", q, rec.Body.String())
		}
		return v.Items
	}
	list := func() []searchresult.Result {
		t.Helper()
		rec := runtimeRequest(search.Load().h, "GET", reeferprojection.ProviderPath+"list", providerToken, "")
		var rows []searchresult.Result
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &rows) != nil {
			t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
		}
		return rows
	}
	path := create("rr07-public", "Alpha article", "PUBLIC")
	_ = create("rr07-private", "private marker", "PRIVATE")
	discovery("Alpha", 200, 0)
	rec := request("POST", path+"/publish", "")
	if strings.Contains(rec.Body.String(), "search:") {
		t.Fatalf("real Search upsert failed: %s", rec.Body.String())
	}
	before := discovery("Alpha", 200, 1)[0]
	if before.Provenance.Finality != searchresult.FinalityFinalized || before.Presentation.Snippet != "public summary Alpha article" {
		t.Fatal("incorrect projection", before)
	}
	discovery("private marker", 200, 0)
	discovery("BODY-SECRET", 200, 0)
	if rec := runtimeRequest(app.handler, "GET", reeferprojection.SourcePath, "", ""); rec.Code != 401 {
		t.Fatal("source endpoint exposed")
	}
	if rec := runtimeRequest(search.Load().h, "GET", reeferprojection.ProviderPath+"list", "", ""); rec.Code != 401 {
		t.Fatal("provider endpoint exposed")
	}
	old := list()[0]
	edit := func(title, visibility string, revision int) {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"title": title, "summary": "summary " + title, "body": "BODY-SECRET-edit", "visibility": visibility, "expected_revision": revision})
		request("PUT", path, string(body))
	}
	searchDown.Store(true)
	edit("Beta revision", "PUBLIC", 1)
	searchDown.Store(false)
	discovery("Alpha", 200, 0)
	after := discovery("Beta", 200, 1)[0]
	if before.ID != after.ID {
		t.Fatal("stable ID changed on revision")
	}
	raw, _ := json.Marshal(old)
	rec = runtimeRequest(search.Load().h, "POST", reeferprojection.ProviderPath+"upsert", providerToken, string(raw))
	if rec.Code != 409 {
		t.Fatalf("stale upsert accepted: %d", rec.Code)
	}
	raw, _ = json.Marshal(map[string]string{"id": old.ID})
	rec = runtimeRequest(search.Load().h, "POST", reeferprojection.ProviderPath+"delete", providerToken, string(raw))
	if rec.Code != 409 {
		t.Fatalf("stale delete accepted: %d", rec.Code)
	}
	for _, worker := range app.workers {
		if worker.name == "outbox" {
			if e = worker.run(ctx); e != nil {
				t.Fatal(e)
			}
		}
	}
	outbox, e := reefer.OpenIntegrationOutbox(cfg.integrated.OutboxDB)
	if e != nil {
		t.Fatal(e)
	}
	pending, e := outbox.Pending(ctx)
	if e != nil || len(pending) != 0 {
		t.Fatalf("projection recovery: %v %v", pending, e)
	}
	request("POST", path+"/moderate", `{"action":"HIDE","reason":"private moderation reason"}`)
	discovery("Beta", 200, 0)
	request("POST", path+"/moderate", `{"action":"RESTORE"}`)
	discovery("Beta", 200, 1)
	edit("Hidden private", "PRIVATE", 2)
	discovery("Hidden private", 200, 0)
	if len(list()) != 0 {
		t.Fatal("private projection listed")
	}
	edit("Gamma restored", "PUBLIC", 3)
	discovery("Gamma", 200, 1)
	rightsMode.Store(1)
	discovery("Gamma", 200, 0)
	rightsMode.Store(2)
	discovery("Gamma", 503, 0)
	rightsMode.Store(0)
	discovery("Gamma", 200, 1)
	sourceDown.Store(true)
	discovery("Gamma", 503, 0)
	sourceDown.Store(false)
	good := rr07IndexerState{Head: 45, BlockHash: rr07Word("a"), Genesis: rr07Word("a")}
	bad := good
	bad.Head = 41
	setIndex(bad)
	discovery("Gamma", 200, 0)
	bad = good
	bad.BlockHash = rr07Word("b")
	setIndex(bad)
	discovery("Gamma", 200, 0)
	bad = good
	bad.Genesis = rr07Word("b")
	setIndex(bad)
	discovery("Gamma", 503, 0)
	bad = good
	bad.Stale = true
	setIndex(bad)
	discovery("Gamma", 503, 0)
	bad = good
	bad.Unavailable = true
	setIndex(bad)
	discovery("Gamma", 503, 0)
	setIndex(good)
	discovery("Gamma", 200, 1)
	// Cold Search rebuild and cold ReeferReview runtime against the same durable
	// authoritative publications. No independent Search index can replay stale data.
	stop()
	h, stop2 := rr07Search(t, source, idx, sourceToken, providerToken, cfg.integrated.ArticleURL)
	defer stop2()
	search.Store(&currentHandler{h})
	app, e = composeRuntime(ctx, cfg, client)
	if e != nil {
		t.Fatal(e)
	}
	owner.Store(&currentHandler{app.handler})
	discovery("Gamma", 200, 1)
	if len(list()) != 1 {
		t.Fatal("rebuild did not converge")
	}
	request("POST", path+"/tombstone", `{"reason":"withdrawn"}`)
	discovery("Gamma", 200, 0)
	if len(list()) != 0 {
		t.Fatal("tombstone remained indexed")
	}
	t.Log("PASS actual Search lifecycle: discovery, stable revision, lost write recovery, moderation, privacy, Rights invalidation, Indexer lag/reorg/genesis/outage, cold rebuild, tombstone")
}
