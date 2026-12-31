package main

import (
	"context"
	"encoding/json"
	share "github.com/420integrated/420-integrated/internal/ecosystemshare"
	"github.com/420integrated/420-integrated/mail/reefermail"
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	reefer "github.com/420integrated/420-integrated/reefer-review"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRRR10IntegratedDependencyOutage(t *testing.T) {
	ctx := context.Background()
	const writer = "writer.420"
	const wallet = "0x1111111111111111111111111111111111111111"
	identity := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/health" {
			_ = json.NewEncoder(w).Encode(providerHealth{ServiceID: "420/service/identity/v1", ChainID: 420, Network: "local", Ready: true, Protocol: reefer.WalletSessionProtocol, Origin: "https://reefer.example"})
			return
		}
		var q reefer.WalletSessionToken
		if r.URL.Path != "/verify" || json.NewDecoder(r.Body).Decode(&q) != nil || q.Audience != reefer.ServiceID || q.Token != "writer" {
			w.WriteHeader(401)
			return
		}
		_ = json.NewEncoder(w).Encode(reefer.SessionClaims{SessionID: "rr10-author", Subject: writer, Wallet: wallet, Audience: reefer.ServiceID, ChainID: 420, Network: "local", ExpiresAt: time.Now().Add(time.Hour), IdentityActive: true, Capabilities: map[string]bool{reefer.CapabilityAuthor: true, reefer.CapabilityModerator: true}})
	})
	cfg, client, _ := rrRuntimeFixtureWithIdentity(t, identity, writer, wallet)
	original, _ := url.Parse(cfg.integrated.Search.URL)
	proxy := httputil.NewSingleHostReverseProxy(original)
	proxy.Transport = client.Transport
	var searchDown, noticeDown, mailDown, storageDown atomic.Bool
	var rightsMode atomic.Int32
	searchDown.Store(true)
	noticeDown.Store(true)
	mailDown.Store(true)
	var mu sync.Mutex
	counts := map[string]int{}
	noticeIDs, mailIDs := []string{}, []string{}
	ingress := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasPrefix(path, "/search/") && searchDown.Load() || strings.HasPrefix(path, "/notifications/") && noticeDown.Load() || strings.HasPrefix(path, reefermail.ProviderPath) && mailDown.Load() || path == cfg.integrated.Storage.Paths["get"] && storageDown.Load() {
			w.WriteHeader(503)
			return
		}
		if path == cfg.integrated.Rights.Paths["revalidate"] {
			switch rightsMode.Load() {
			case 1:
				w.WriteHeader(403)
				return
			case 2:
				w.WriteHeader(503)
				return
			}
		}
		if r.Method == "POST" && (strings.HasPrefix(path, "/search/") || strings.HasPrefix(path, "/notifications/") || strings.HasPrefix(path, reefermail.ProviderPath)) {
			raw, e := io.ReadAll(r.Body)
			if e != nil {
				w.WriteHeader(400)
				return
			}
			r.Body = io.NopCloser(strings.NewReader(string(raw)))
			mu.Lock()
			counts[path]++
			if path == cfg.integrated.Notifications.Paths["publish"] {
				var v reefernotice.Event
				_ = json.Unmarshal(raw, &v)
				noticeIDs = append(noticeIDs, v.PublicationID)
			}
			if path == cfg.integrated.Mail.Paths["publish"] {
				var v reefermail.Event
				_ = json.Unmarshal(raw, &v)
				mailIDs = append(mailIDs, v.Publication.PublicationID)
			}
			mu.Unlock()
		}
		proxy.ServeHTTP(w, r)
	}))
	defer ingress.Close()
	cfg.integrated.Search.URL = ingress.URL
	cfg.integrated.Notifications.URL = ingress.URL
	cfg.integrated.Mail.URL = ingress.URL
	cfg.integrated.Rights.URL = ingress.URL
	cfg.integrated.Storage.URL = ingress.URL
	app, e := composeRuntime(ctx, cfg, client)
	if e != nil {
		t.Fatal("optional outage blocked canonical startup", e)
	}
	req := func(method, path, token, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := runtimeRequest(app.handler, method, path, token, body)
		if w.Code != status {
			t.Fatalf("%s %s: %d want %d %s", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	if !strings.Contains(req("GET", "/readyz", "", "", 200).Body.String(), "degraded") {
		t.Fatal("downstream outage not reported")
	}
	store, e := reefer.OpenDurableStore(cfg.integrated.PublicationDB)
	if e != nil {
		t.Fatal(e)
	}
	outbox, e := reefer.OpenIntegrationOutbox(cfg.integrated.OutboxDB)
	if e != nil {
		t.Fatal(e)
	}
	makePub := func(key, vis string) string {
		t.Helper()
		raw, _ := json.Marshal(map[string]string{"idempotency_key": key, "title": "Title " + key, "summary": "Public summary", "body": "BODY-SECRET-" + key, "visibility": vis})
		w := req("POST", "/v1/publications", "writer", string(raw), 200)
		var v struct {
			Data reefer.Publication `json:"data"`
		}
		if json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Data.ID == "" {
			t.Fatal("draft missing")
		}
		req("POST", "/v1/publications/"+v.Data.ID+"/publish", "writer", "", 200)
		return v.Data.ID
	}
	sharePath := func(id string) string { return "/v1/ecosystem-shares/" + id }
	view := func(id, title string, status int) {
		t.Helper()
		w := req("GET", sharePath(id), "", "", status)
		if status != 200 {
			return
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("share cached")
		}
		var p share.Projection
		if json.Unmarshal(w.Body.Bytes(), &p) != nil || p.App != "reefer-review" || p.Kind != "publication" || p.ID != id || p.Title != title || p.Path != "/#article/"+id || !p.Public || !p.Shareable {
			t.Fatal("share contract", w.Body.String())
		}
		for _, s := range []string{"BODY-SECRET", "writer.420", "body_ref", "rights_provenance"} {
			if strings.Contains(w.Body.String(), s) {
				t.Fatal("private data in share")
			}
		}
	}
	live := makePub("live", "PUBLIC")
	obsolete := makePub("obsolete", "PUBLIC")
	withdrawn := makePub("withdrawn", "PUBLIC")
	private := makePub("private", "PRIVATE")
	unlisted := makePub("unlisted", "UNLISTED")
	view(live, "Title live", 200)
	view(private, "", 404)
	view(unlisted, "", 404)
	path := "/v1/publications/" + obsolete
	req("POST", path+"/moderate", "writer", `{"action":"HIDE","reason":"policy"}`, 200)
	view(obsolete, "", 404)
	req("POST", path+"/moderate", "writer", `{"action":"RESTORE","reason":"resolved"}`, 200)
	view(obsolete, "Title obsolete", 200)
	req("PUT", path, "writer", `{"title":"Latest revision","summary":"current","body":"BODY-SECRET-edit","visibility":"PUBLIC","expected_revision":1}`, 200)
	view(obsolete, "Latest revision", 200)
	req("POST", "/v1/publications/"+withdrawn+"/tombstone", "writer", `{"reason":"withdrawn"}`, 200)
	view(withdrawn, "", 404)
	rightsMode.Store(1)
	view(live, "", 404)
	rightsMode.Store(2)
	view(live, "", 404)
	rightsMode.Store(0)
	storageDown.Store(true)
	view(live, "", 404)
	storageDown.Store(false)
	view(live, "Title live", 200)
	// Simulate loss of the entire separate queue. Publication-transaction
	// intent must survive a restart with all three downstreams unavailable.
	before, e := store.ListAll(ctx)
	if e != nil {
		t.Fatal(e)
	}
	q, e := outbox.Pending(ctx)
	if e != nil || len(q) == 0 {
		t.Fatal("outage queue missing", e)
	}
	for _, op := range q {
		if op.PublicationID == live || op.PublicationID == withdrawn {
			if e = outbox.Complete(ctx, op.ID); e != nil {
				t.Fatal(e)
			}
		}
	}
	app, e = composeRuntime(ctx, cfg, client)
	if e != nil {
		t.Fatal("restart during optional outage", e)
	}
	for _, w := range app.workers {
		if w.name == "outbox" {
			if e = w.run(ctx); e == nil {
				t.Fatal("outage reported successful")
			}
		}
	}
	after, e := store.ListAll(ctx)
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("dependency failure modified publication authority", e)
	}
	// Run actual supervision after recovery, with Search still unavailable.
	noticeDown.Store(false)
	mailDown.Store(false)
	for _, w := range app.workers {
		if w.name == "notifications" || w.name == "mail" {
			if e = w.run(ctx); e != nil {
				t.Fatal(e)
			}
		}
	}
	workerCtx, cancel := context.WithCancel(ctx)
	wg := app.supervise(workerCtx)
	defer func() { cancel(); wg.Wait() }()
	wait := func(check func() bool) {
		t.Helper()
		until := time.Now().Add(8 * time.Second)
		for time.Now().Before(until) {
			if check() {
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatal("supervised convergence timeout")
	}
	wait(func() bool {
		n, err := store.PendingNotifications(ctx)
		m, err2 := store.PendingMail(ctx)
		return err == nil && err2 == nil && len(n) == 0 && len(m) == 0
	})
	mu.Lock()
	nids, mids := append([]string(nil), noticeIDs...), append([]string(nil), mailIDs...)
	mu.Unlock()
	if !reflect.DeepEqual(nids, []string{live}) || !reflect.DeepEqual(mids, []string{live}) {
		t.Fatal("obsolete or duplicate communication", nids, mids)
	}
	searchDown.Store(false)
	wait(func() bool {
		raw, e := os.ReadFile(cfg.integrated.PublicationDB)
		if e != nil {
			return false
		}
		var x struct {
			SearchPending map[string]uint64 `json:"search_pending"`
		}
		if json.Unmarshal(raw, &x) != nil || len(x.SearchPending) != 0 {
			return false
		}
		q, e := outbox.Pending(ctx)
		return e == nil && len(q) == 0
	})
	wait(func() bool {
		return strings.Contains(runtimeRequest(app.handler, "GET", "/readyz", "", "").Body.String(), "\"status\":\"ready\"")
	})
	cancel()
	wg.Wait()
	mu.Lock()
	u, d, n, m := counts[cfg.integrated.Search.Paths["upsert"]], counts[cfg.integrated.Search.Paths["delete"]], len(noticeIDs), len(mailIDs)
	mu.Unlock()
	if u != 2 || d != 1 || n != 1 || m != 1 {
		t.Fatal("unexpected recovered dispatch counts", u, d, n, m)
	}
	after, e = store.ListAll(ctx)
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("reconciliation modified authority", e)
	}
	t.Log("PASS supervised integrated outage: optional startup, atomic recovery, current-state collapse, independent channel recovery, share withdrawal, no duplicate delivery or authority change")
}
