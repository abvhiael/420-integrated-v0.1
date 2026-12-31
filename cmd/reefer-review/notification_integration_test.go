package main

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	notifyruntime "github.com/420integrated/420-integrated/notifications/runtime"
	reefer "github.com/420integrated/420-integrated/reefer-review"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func rr08Start(t *testing.T, c notifyruntime.ReeferNoticeConfig, source *httptest.Server) (http.Handler, func()) {
	t.Helper()
	idx := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/identity":
			_, _ = w.Write([]byte(`{"chainId":420}`))
		case "/readyz":
			_, _ = w.Write([]byte(`{"ready":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
	if bin := os.Getenv("RR08_NOTIFICATIONS_BIN"); bin != "" {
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
		cmd.Env = append(os.Environ(), "NOTIFICATIONS_CHAIN_ID=420", "NOTIFICATIONS_INDEXER_URL="+idx.URL, "NOTIFICATIONS_LISTEN_ADDR="+addr, "NOTIFICATIONS_REEFER_ROOT="+c.Root, "NOTIFICATIONS_REEFER_NETWORK="+c.Network, "NOTIFICATIONS_REEFER_SOURCE_ORIGIN="+c.SourceOrigin, "NOTIFICATIONS_REEFER_ARTICLE_BASE="+c.ArticleBase, "NOTIFICATIONS_REEFER_SOURCE_TOKEN="+c.SourceToken, "NOTIFICATIONS_REEFER_PROVIDER_TOKEN="+c.ProviderToken, "SSL_CERT_FILE="+ca)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if e = cmd.Start(); e != nil {
			t.Fatal(e)
		}
		kill := rr07Child(t, cmd)
		var once sync.Once
		stop := func() { once.Do(func() { kill(); idx.Close() }) }
		t.Cleanup(stop)
		endpoint := "http://" + addr
		hc := &http.Client{Timeout: time.Second}
		ready := false
		for i := 0; i < 100; i++ {
			q, _ := http.NewRequest("GET", endpoint+reefernotice.ProviderPath+"health", nil)
			q.Header.Set("Authorization", "Bearer "+c.ProviderToken)
			resp, e := hc.Do(q)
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
			t.Fatal("canonical Notifications executable startup failed")
		}
		u, _ := url.Parse(endpoint)
		t.Log("RR08 actual 420Notifications executable")
		return httputil.NewSingleHostReverseProxy(u), stop
	}
	if os.Getenv("RR08_REQUIRE_ACTUAL") == "1" {
		idx.Close()
		t.Fatal("actual Notifications executable required")
	}
	store, e := notifyruntime.OpenReeferNotices(c, source.Client())
	if e != nil {
		idx.Close()
		t.Fatal(e)
	}
	cfg := notifyruntime.Config{ChainID: 420, IndexerURL: idx.URL, ListenAddr: "127.0.0.1:0", RequestTimeout: time.Second}
	probe, e := notifyruntime.NewHTTPIndexerProbe(idx.URL, time.Second)
	if e != nil {
		t.Fatal(e)
	}
	svc, e := notifyruntime.NewService(cfg, probe)
	if e != nil {
		t.Fatal(e)
	}
	if e = svc.Qualify(context.Background()); e != nil {
		t.Fatal(e)
	}
	if e = svc.ConfigureReeferNotices(store); e != nil {
		t.Fatal(e)
	}
	var once sync.Once
	stop := func() { once.Do(func() { _ = store.Close(); idx.Close() }) }
	t.Cleanup(stop)
	return svc.Handler(), stop
}

func TestRRR08ActualConsentedDelivery(t *testing.T) {
	ctx := context.Background()
	const writer = "writer.420"
	const wallet = "0x1111111111111111111111111111111111111111"
	var revoke atomic.Bool
	identity := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/health" {
			_ = json.NewEncoder(w).Encode(providerHealth{ServiceID: "420/service/identity/v1", ChainID: 420, Network: "local", Ready: true, Protocol: reefer.WalletSessionProtocol, Origin: "https://reefer.example"})
			return
		}
		var q reefer.WalletSessionToken
		if r.URL.Path != "/verify" || json.NewDecoder(r.Body).Decode(&q) != nil || q.Audience != reefer.ServiceID {
			w.WriteHeader(401)
			return
		}
		name, addr := writer, wallet
		switch q.Token {
		case "writer":
		case "reader":
			name = "reader.420"
			addr = "0x" + strings.Repeat("2", 40)
		case "other":
			name = "other.420"
			addr = "0x" + strings.Repeat("3", 40)
		default:
			w.WriteHeader(401)
			return
		}
		_ = json.NewEncoder(w).Encode(reefer.SessionClaims{SessionID: q.Token + "-session", Subject: name, Wallet: addr, Audience: reefer.ServiceID, ChainID: 420, Network: "local", ExpiresAt: time.Now().Add(time.Hour), IdentityActive: true, Revoked: q.Token == "reader" && revoke.Load(), Capabilities: map[string]bool{reefer.CapabilityAuthor: name == writer, reefer.CapabilityModerator: name == writer}})
	})
	cfg, client, _ := rrRuntimeFixtureWithIdentity(t, identity, writer, wallet)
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
	type holder struct{ h http.Handler }
	var owner atomic.Pointer[holder]
	var sourceDown atomic.Bool
	source := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		x := owner.Load()
		if x == nil || sourceDown.Load() {
			w.WriteHeader(503)
			return
		}
		x.h.ServeHTTP(w, r)
	}))
	defer source.Close()
	root := t.TempDir()
	if e := os.Chmod(root, 0700); e != nil {
		t.Fatal(e)
	}
	providerToken := os.Getenv(cfg.integrated.Notifications.TokenEnv)
	nc := notifyruntime.ReeferNoticeConfig{Root: root, Chain: 420, Network: "local", ArticleBase: cfg.integrated.ArticleURL, SourceOrigin: source.URL, SourceToken: os.Getenv(cfg.integrated.NotificationSourceTokenEnv), ProviderToken: providerToken}
	h, stop := rr08Start(t, nc, source)
	defer stop()
	var target atomic.Pointer[holder]
	target.Store(&holder{h})
	var down, lost, forgeReceipt atomic.Bool
	var mu sync.Mutex
	var event reefernotice.Event
	var lastReceipt reefernotice.Receipt
	var calls int
	provider := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != reefernotice.ProviderPath+"publish" {
			target.Load().h.ServeHTTP(w, r)
			return
		}
		raw, e := io.ReadAll(r.Body)
		if e != nil {
			w.WriteHeader(400)
			return
		}
		var q reefernotice.Event
		if json.Unmarshal(raw, &q) != nil {
			w.WriteHeader(400)
			return
		}
		mu.Lock()
		event = q
		calls++
		mu.Unlock()
		if down.Load() {
			w.WriteHeader(503)
			return
		}
		r.Body = io.NopCloser(strings.NewReader(string(raw)))
		rec := httptest.NewRecorder()
		target.Load().h.ServeHTTP(rec, r)
		var receipt reefernotice.Receipt
		if rec.Code == 200 && json.Unmarshal(rec.Body.Bytes(), &receipt) == nil {
			mu.Lock()
			lastReceipt = receipt
			mu.Unlock()
			if lost.Swap(false) {
				w.WriteHeader(503)
				return
			}
			if forgeReceipt.Swap(false) {
				receipt.EventDigest = strings.Repeat("f", 64)
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(receipt)
				return
			}
		}
		for k, vs := range rec.Header() {
			for _, v := range vs {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(rec.Code)
		_, _ = w.Write(rec.Body.Bytes())
	}))
	defer provider.Close()
	cfg.integrated.Notifications.URL = provider.URL
	cfg.integrated.Notifications.Paths["health"] = reefernotice.ProviderPath + "health"
	cfg.integrated.Notifications.Paths["publish"] = reefernotice.ProviderPath + "publish"
	app, e := composeRuntime(ctx, cfg, client)
	if e != nil {
		t.Fatal(e)
	}
	owner.Store(&holder{app.handler})
	req := func(h http.Handler, method, path, token, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != status {
			t.Fatalf("%s %s: want %d got %d %s", method, path, status, rec.Code, rec.Body.String())
		}
		return rec
	}
	notice := func(method, path, token, body string, status int) *httptest.ResponseRecorder {
		return req(target.Load().h, method, path, token, body, status)
	}
	pref := func(token string, enabled, muted bool, rev uint64, status int) {
		t.Helper()
		raw, _ := json.Marshal(map[string]any{"Enabled": enabled, "Muted": muted, "ExpectedRevision": rev})
		notice("PUT", reefernotice.UserPath+"preferences", token, string(raw), status)
	}
	feed := func(token string, status, count int) []notifyruntime.ReeferNoticeItem {
		t.Helper()
		rec := notice("GET", reefernotice.UserPath+"feed", token, "", status)
		if status != 200 {
			return nil
		}
		var page struct {
			Items         []notifyruntime.ReeferNoticeItem
			Authoritative bool
		}
		if json.Unmarshal(rec.Body.Bytes(), &page) != nil || page.Authoritative || len(page.Items) != count {
			t.Fatalf("feed count %d: %s", count, rec.Body.String())
		}
		for _, s := range []string{"SECRET", "body_ref", "RightsClaim", "HolderWallet", "recipient", "author", "writer.420", "reader.420"} {
			if strings.Contains(rec.Body.String(), s) {
				t.Fatal("private payload leaked", s)
			}
		}
		return page.Items
	}
	publish := func(key, vis string) (string, *httptest.ResponseRecorder) {
		t.Helper()
		raw, _ := json.Marshal(map[string]string{"idempotency_key": key, "title": "SECRET-TITLE-" + key, "summary": "SECRET-SUMMARY", "body": "SECRET-BODY", "visibility": vis})
		rec := req(app.handler, "POST", "/v1/publications", "writer", string(raw), 200)
		var d struct {
			Data reefer.Publication `json:"data"`
		}
		if json.Unmarshal(rec.Body.Bytes(), &d) != nil || d.Data.ID == "" {
			t.Fatal("draft ID missing")
		}
		path := "/v1/publications/" + d.Data.ID
		return path, req(app.handler, "POST", path+"/publish", "writer", "", 200)
	}
	captured := func() (reefernotice.Event, reefernotice.Receipt, int) {
		mu.Lock()
		defer mu.Unlock()
		return event, lastReceipt, calls
	}
	recoverNotice := func() {
		t.Helper()
		for _, w := range app.workers {
			if w.name == "outbox" {
				if e := w.run(ctx); e != nil {
					t.Fatal(e)
				}
				return
			}
		}
		t.Fatal("outbox worker missing")
	}
	pending := func(want int) {
		t.Helper()
		s, e := reefer.OpenDurableStore(cfg.integrated.PublicationDB)
		if e != nil {
			t.Fatal(e)
		}
		rows, e := s.PendingNotifications(ctx)
		if e != nil || len(rows) != want {
			t.Fatalf("pending notice count %d: %d %v", want, len(rows), e)
		}
	}
	// Default denial and stable suppression; no retroactive fan-out.
	feed("reader", 200, 0)
	feed("", 401, 0)
	notice("GET", reefernotice.ProviderPath+"health", "reader", "", 401)
	_, rec := publish("no-consent", "PUBLIC")
	if strings.Contains(rec.Body.String(), "notifications:") {
		t.Fatal("suppression was treated as failure")
	}
	first, suppressed, n := captured()
	if !suppressed.Suppressed || !suppressed.Valid(first) {
		t.Fatal("unbound suppression receipt")
	}
	pref("reader", true, false, 0, 200)
	pref("reader", false, false, 0, 409)
	pref("other", true, true, 0, 200)
	feed("reader", 200, 0)
	raw, _ := json.Marshal(first)
	notice("POST", reefernotice.ProviderPath+"publish", providerToken, string(raw), 200)
	feed("reader", 200, 0)
	// Restricted content must never enter the Notifications transport.
	_, _ = publish("private", "PRIVATE")
	_, _ = publish("unlisted", "UNLISTED")
	_, _, got := captured()
	if got != n {
		t.Fatal("restricted publication submitted to Notifications")
	}
	// Commit succeeds but acknowledgement is deliberately lost.
	lost.Store(true)
	path, rec := publish("lost-ack", "PUBLIC")
	if !strings.Contains(rec.Body.String(), "notifications:") {
		t.Fatal("lost ack not reported")
	}
	pending(1)
	ev, receipt, _ := captured()
	if !receipt.Accepted || !receipt.Valid(ev) || ev.Title != "" {
		t.Fatal("unbound delivery receipt or title leakage")
	}
	raw, _ = json.Marshal(ev)
	if strings.Contains(string(raw), "SECRET") {
		t.Fatal("event content leaked")
	}
	items := feed("reader", 200, 1)
	if items[0].PublicationID != ev.PublicationID || items[0].Status != "available_in_app" {
		t.Fatal("unexpected notification")
	}
	feed("other", 200, 0)
	// Tampered request is rejected, replay remains exactly one accepted delivery.
	bad := ev
	bad.Title = "SECRET"
	b, _ := json.Marshal(bad)
	notice("POST", reefernotice.ProviderPath+"publish", providerToken, string(b), 400)
	bad = ev
	bad.BlockHash = "0x" + strings.Repeat("b", 64)
	b, _ = json.Marshal(bad)
	notice("POST", reefernotice.ProviderPath+"publish", providerToken, string(b), 503)
	repeat := notice("POST", reefernotice.ProviderPath+"publish", providerToken, string(raw), 200)
	var repeated reefernotice.Receipt
	if json.Unmarshal(repeat.Body.Bytes(), &repeated) != nil || repeated.EventDigest != receipt.EventDigest || repeated.DeliveryID != receipt.DeliveryID || !repeated.AcceptedAt.Equal(receipt.AcceptedAt) {
		t.Fatal("idempotent receipt changed")
	}
	// Cold restart retains both consent and receipt; recovery clears atomic intent.
	stop()
	h2, stop2 := rr08Start(t, nc, source)
	defer stop2()
	target.Store(&holder{h2})
	app, e = composeRuntime(ctx, cfg, client)
	if e != nil {
		t.Fatal(e)
	}
	owner.Store(&holder{app.handler})
	recoverNotice()
	pending(0)
	feed("reader", 200, 1)
	rightsMode.Store(1)
	feed("reader", 200, 0)
	rightsMode.Store(2)
	feed("reader", 503, 0)
	rightsMode.Store(0)
	sourceDown.Store(true)
	feed("reader", 503, 0)
	sourceDown.Store(false)
	revoke.Store(true)
	feed("reader", 401, 0)
	revoke.Store(false)
	req(app.handler, "POST", path+"/moderate", "writer", `{"action":"HIDE","reason":"SECRET-MODERATION"}`, 200)
	feed("reader", 200, 0)
	req(app.handler, "POST", path+"/moderate", "writer", `{"action":"RESTORE"}`, 200)
	feed("reader", 200, 1)
	// No duplicate delivery following a forged acknowledgement.
	forgeReceipt.Store(true)
	path2, rec := publish("forged-receipt", "PUBLIC")
	if !strings.Contains(rec.Body.String(), "notifications:") {
		t.Fatal("forged receipt accepted")
	}
	pending(1)
	recoverNotice()
	pending(0)
	feed("reader", 200, 2)
	req(app.handler, "POST", path2+"/tombstone", "writer", `{"reason":"SECRET"}`, 200)
	feed("reader", 200, 1)
	// Recover after publication commit but before the separate outbox exists.
	down.Store(true)
	path3, rec := publish("atomic-intent", "PUBLIC")
	if !strings.Contains(rec.Body.String(), "notifications:") {
		t.Fatal("outage not reported")
	}
	pending(1)
	outbox, e := reefer.OpenIntegrationOutbox(cfg.integrated.OutboxDB)
	if e != nil {
		t.Fatal(e)
	}
	ops, e := outbox.Pending(ctx)
	if e != nil {
		t.Fatal(e)
	}
	removed := false
	for _, op := range ops {
		if op.Kind == reefer.IntegrationNotifications {
			if e = outbox.Complete(ctx, op.ID); e != nil {
				t.Fatal(e)
			}
			removed = true
		}
	}
	if !removed {
		t.Fatal("expected outbox intent")
	}
	down.Store(false)
	app, e = composeRuntime(ctx, cfg, client)
	if e != nil {
		t.Fatal(e)
	}
	owner.Store(&holder{app.handler})
	recoverNotice()
	pending(0)
	feed("reader", 200, 2)
	// Revocation/mute is enforced on feed and no retrospective delivery on re-enable.
	pref("reader", true, true, 1, 200)
	feed("reader", 200, 0)
	_, _ = publish("muted", "PUBLIC")
	pref("reader", true, false, 2, 200)
	feed("reader", 200, 0)
	_, _ = publish("fresh", "PUBLIC")
	feed("reader", 200, 1)
	pref("reader", false, false, 3, 200)
	feed("reader", 200, 0)
	req(app.handler, "POST", path3+"/tombstone", "writer", `{"reason":"withdrawn"}`, 200)
	feed("other", 200, 0)
	pending(0)
	t.Log("PASS actual Notifications lifecycle: explicit consent, muted/revoked isolation, restricted exclusion, bound receipts, duplicate suppression, lost acknowledgement, atomic intent recovery, restart, Rights and source outage, hide/restore/tombstone")
}
