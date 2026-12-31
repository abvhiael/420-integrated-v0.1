package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	mail420 "github.com/420integrated/420-integrated/mail"
	"github.com/420integrated/420-integrated/mail/reefermail"
	reefer "github.com/420integrated/420-integrated/reefer-review"
)

// Controlled local Identity, Messenger and encrypted owner-bound blob
// fixtures. The actual canonical Mail HTTP, Send, store and mailbox read
// implementations are not replaced.
type rr09IDs map[string]bool

func (d rr09IDs) ResolveIdentity(ctx context.Context, id string) error {
	if !d[id] {
		return mail420.ErrUnauthorized
	}
	return ctx.Err()
}

type rr09Messenger struct{}

func (rr09Messenger) CanMessage(ctx context.Context, from, to string) error { return ctx.Err() }

type rr09Blobs struct {
	mu   sync.Mutex
	key  [32]byte
	data map[string][]byte
	fail atomic.Bool
}

func (b *rr09Blobs) PrivateBlobSecurity() mail420.PrivateBlobSecurityProfile {
	return mail420.PrivateBlobSecurityProfile{EncryptedAtRest: true, ExternalKeyCustody: true, OwnerScopedAccess: true}
}
func (b *rr09Blobs) PutPrivate(ctx context.Context, owner string, body []byte) (string, string, error) {
	if b.fail.Load() {
		return "", "", errors.New("controlled blob outage")
	}
	if e := ctx.Err(); e != nil {
		return "", "", e
	}
	block, _ := aes.NewCipher(b.key[:])
	a, _ := cipher.NewGCM(block)
	nonce := make([]byte, a.NonceSize())
	if _, e := rand.Read(nonce); e != nil {
		return "", "", e
	}
	digest := sha256.Sum256(body)
	ref := "private:" + owner + ":" + hex.EncodeToString(digest[:])
	raw := a.Seal(nonce, nonce, body, []byte(owner))
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data[ref] = raw
	return ref, hex.EncodeToString(digest[:]), nil
}
func (b *rr09Blobs) GetPrivate(ctx context.Context, owner, ref string) ([]byte, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	b.mu.Lock()
	raw := b.data[ref]
	b.mu.Unlock()
	block, _ := aes.NewCipher(b.key[:])
	a, _ := cipher.NewGCM(block)
	if len(raw) < a.NonceSize() {
		return nil, errors.New("missing blob")
	}
	return a.Open(nil, raw[:a.NonceSize()], raw[a.NonceSize():], []byte(owner))
}

type rr09NoExternal struct{ calls atomic.Int32 }

func (n *rr09NoExternal) NotifyMail(context.Context, mail420.Notification) error {
	n.calls.Add(1)
	return nil
}

func TestRRR09ActualInternalMailLifecycle(t *testing.T) {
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
		_ = json.NewEncoder(w).Encode(reefer.SessionClaims{SessionID: "rr09-writer", Subject: writer, Wallet: wallet, Audience: reefer.ServiceID, ChainID: 420, Network: "local", ExpiresAt: time.Now().Add(time.Hour), IdentityActive: true, Capabilities: map[string]bool{reefer.CapabilityAuthor: true, reefer.CapabilityModerator: true}})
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
	const reader = "reader.420"
	const other = "other.420"
	const sender = "publisher.420"
	ids := rr09IDs{reader: true, other: true, sender: true}
	blobs := &rr09Blobs{data: map[string][]byte{}}
	if _, e := rand.Read(blobs.key[:]); e != nil {
		t.Fatal(e)
	}
	var external rr09NoExternal
	root := t.TempDir()
	if e := os.Chmod(root, 0700); e != nil {
		t.Fatal(e)
	}
	mailPath := filepath.Join(root, "canonical-mail.json")
	providerToken := os.Getenv(cfg.integrated.Mail.TokenEnv)
	nc := mail420.ReeferMailConfig{Root: root, Chain: 420, Network: "local", ArticleBase: cfg.integrated.ArticleURL, SourceOrigin: source.URL, SourceToken: os.Getenv(cfg.integrated.MailSourceTokenEnv), ProviderToken: providerToken, Sender: sender}
	var revoked atomic.Bool
	auth := func(r *http.Request) (string, error) {
		switch r.Header.Get("Authorization") {
		case "Bearer reader":
			if !revoked.Load() {
				return reader, nil
			}
		case "Bearer other":
			return other, nil
		}
		return "", mail420.ErrUnauthorized
	}
	var target atomic.Pointer[holder]
	start := func() (*mail420.ReeferMailHandler, *mail420.Service) {
		t.Helper()
		s, e := mail420.NewDurableService(ids, rr09Messenger{}, blobs, &external, mailPath)
		if e != nil {
			t.Fatal(e)
		}
		h, e := mail420.OpenReeferMail(s, auth, nc, source.Client())
		if e != nil {
			t.Fatal(e)
		}
		target.Store(&holder{mail420.HTTPHandler{Service: s, Authenticate: auth, ReeferMail: h}})
		return h, s
	}
	h, mailSvc := start()
	defer func() { _ = h.Close() }()
	var down, lost, forge atomic.Bool
	var mu sync.Mutex
	var event reefermail.Event
	var receipt reefermail.Receipt
	var calls int
	provider := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != reefermail.ProviderPath+"publish" {
			target.Load().h.ServeHTTP(w, r)
			return
		}
		raw, e := io.ReadAll(r.Body)
		if e != nil {
			w.WriteHeader(400)
			return
		}
		var ev reefermail.Event
		if json.Unmarshal(raw, &ev) != nil {
			w.WriteHeader(400)
			return
		}
		mu.Lock()
		event = ev
		calls++
		mu.Unlock()
		if down.Load() {
			w.WriteHeader(503)
			return
		}
		r.Body = io.NopCloser(strings.NewReader(string(raw)))
		rec := httptest.NewRecorder()
		target.Load().h.ServeHTTP(rec, r)
		var got reefermail.Receipt
		if rec.Code == 200 && json.Unmarshal(rec.Body.Bytes(), &got) == nil {
			mu.Lock()
			receipt = got
			mu.Unlock()
			if lost.Swap(false) {
				w.WriteHeader(503)
				return
			}
			if forge.Swap(false) {
				got.EventDigest = strings.Repeat("f", 64)
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(got)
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
	cfg.integrated.Mail.URL = provider.URL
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
			t.Fatalf("%s %s want %d got %d %s", method, path, status, rec.Code, rec.Body.String())
		}
		return rec
	}
	pref := func(token string, enabled, muted bool, rev uint64, status int) {
		t.Helper()
		raw, _ := json.Marshal(reefermail.PreferenceUpdate{Enabled: enabled, Muted: muted, ExpectedRevision: rev})
		req(target.Load().h, "PUT", reefermail.PreferencePath, token, string(raw), status)
	}
	inbox := func(token string, count int) []mail420.Message {
		t.Helper()
		rec := req(target.Load().h, "GET", "/v1/inbox", token, "", 200)
		var p mail420.Page
		if json.Unmarshal(rec.Body.Bytes(), &p) != nil || len(p.Items) != count {
			t.Fatalf("inbox want %d got %s", count, rec.Body.String())
		}
		return p.Items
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
		p := "/v1/publications/" + d.Data.ID
		return p, req(app.handler, "POST", p+"/publish", "writer", "", 200)
	}
	captured := func() (reefermail.Event, reefermail.Receipt, int) {
		mu.Lock()
		defer mu.Unlock()
		return event, receipt, calls
	}
	pending := func(want int) {
		t.Helper()
		s, e := reefer.OpenDurableStore(cfg.integrated.PublicationDB)
		if e != nil {
			t.Fatal(e)
		}
		rows, e := s.PendingMail(ctx)
		if e != nil || len(rows) != want {
			t.Fatalf("pending mail want %d got %d %v", want, len(rows), e)
		}
	}
	recoverMail := func(wantError bool) {
		t.Helper()
		for _, w := range app.workers {
			if w.name == "outbox" {
				e := w.run(ctx)
				if (e != nil) != wantError {
					t.Fatalf("recover %v", e)
				}
				return
			}
		}
		t.Fatal("outbox worker missing")
	}
	replay := func(ev reefermail.Event, status int) *httptest.ResponseRecorder {
		t.Helper()
		raw, _ := json.Marshal(ev)
		return req(target.Load().h, "POST", reefermail.ProviderPath+"publish", providerToken, string(raw), status)
	}
	// Default opt-out and no retrospective delivery.
	inbox("reader", 0)
	req(target.Load().h, "GET", reefermail.PreferencePath, "", "", 401)
	req(target.Load().h, "GET", reefermail.ProviderPath+"health", "reader", "", 401)
	_, rec := publish("no-consent", "PUBLIC")
	if strings.Contains(rec.Body.String(), "mail:") {
		t.Fatal("suppression not accepted")
	}
	first, suppressed, n := captured()
	if suppressed.Status != "suppressed" || !suppressed.Valid(first) {
		t.Fatal("suppression receipt invalid")
	}
	pref("reader", true, false, 0, 200)
	pref("reader", false, false, 0, 409)
	pref("other", true, true, 0, 200)
	replay(first, 200)
	inbox("reader", 0)
	_, _ = publish("private", "PRIVATE")
	_, _ = publish("unlisted", "UNLISTED")
	_, _, got := captured()
	if got != n {
		t.Fatal("restricted publication entered Mail")
	}
	// Actual private canonical mailbox commit, response lost.
	lost.Store(true)
	_, rec = publish("lost-ack", "PUBLIC")
	if !strings.Contains(rec.Body.String(), "mail:") {
		t.Fatal("lost acknowledgement not reported")
	}
	pending(1)
	ev, accepted, _ := captured()
	if accepted.Status != "delivered" || !accepted.Valid(ev) {
		t.Fatal("receipt not bound")
	}
	raw, _ := json.Marshal(ev)
	if strings.Contains(string(raw), "SECRET") || strings.Contains(string(raw), reader) || strings.Contains(string(raw), other) {
		t.Fatal("event leaked content or recipient")
	}
	items := inbox("reader", 1)
	inbox("other", 0)
	body, msg, e := mailSvc.ReadBody(ctx, reader, items[0].ID)
	if e != nil || msg.Source != mail420.ServiceID || msg.Sender != sender || msg.Visibility != "PRIVATE" || !strings.Contains(string(body), ev.Publication.CanonicalURL) || strings.Contains(string(body), "SECRET") {
		t.Fatalf("canonical delivery mismatch %v", e)
	}
	if _, _, e = mailSvc.ReadBody(ctx, other, msg.ID); !errors.Is(e, mail420.ErrUnauthorized) {
		t.Fatal("foreign body read permitted")
	}
	req(target.Load().h, "GET", "/v1/messages/"+msg.ID, "other", "", 403)
	bad := ev
	bad.Sender = other
	replay(bad, 400)
	bad = ev
	bad.Publication.Title = "SECRET"
	replay(bad, 400)
	bad = ev
	bad.Publication.BlockHash = "0x" + strings.Repeat("b", 64)
	replay(bad, 409)
	rr := replay(ev, 200)
	var again reefermail.Receipt
	if json.Unmarshal(rr.Body.Bytes(), &again) != nil || again.ReceiptID != accepted.ReceiptID || !again.CompletedAt.Equal(accepted.CompletedAt) {
		t.Fatal("replayed receipt differs")
	}
	// Cold restart of both runtimes, then exact recovery with no duplicate.
	if e = h.Close(); e != nil {
		t.Fatal(e)
	}
	h, mailSvc = start()
	app, e = composeRuntime(ctx, cfg, client)
	if e != nil {
		t.Fatal(e)
	}
	owner.Store(&holder{app.handler})
	recoverMail(false)
	pending(0)
	inbox("reader", 1)
	// Failed private storage cannot produce a delivered receipt. Revocation
	// while pending prevents that delayed delivery even when storage recovers.
	blobs.fail.Store(true)
	_, rec = publish("pending-revoke", "PUBLIC")
	if !strings.Contains(rec.Body.String(), "mail:") {
		t.Fatal("storage outage not reported")
	}
	pending(1)
	pref("reader", false, false, 1, 200)
	blobs.fail.Store(false)
	recoverMail(false)
	pending(0)
	inbox("reader", 1)
	pref("reader", true, false, 2, 200)
	inbox("reader", 1)
	// Lost separate outbox entry: atomic publication intent still recovers.
	down.Store(true)
	_, rec = publish("atomic-intent", "PUBLIC")
	if !strings.Contains(rec.Body.String(), "mail:") {
		t.Fatal("transport outage not reported")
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
		if op.Kind == reefer.IntegrationMail {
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
	recoverMail(false)
	pending(0)
	inbox("reader", 2)
	// An invalidated or withdrawn publication cannot be delivered later.
	down.Store(true)
	_, _ = publish("invalidated", "PUBLIC")
	pending(1)
	down.Store(false)
	rightsMode.Store(1)
	recoverMail(false)
	pending(0)
	rightsMode.Store(0)
	inbox("reader", 2)
	down.Store(true)
	p, _ := publish("hidden", "PUBLIC")
	pending(1)
	req(app.handler, "POST", p+"/moderate", "writer", `{"action":"HIDE","reason":"SECRET"}`, 200)
	down.Store(false)
	recoverMail(false)
	pending(0)
	inbox("reader", 2)
	// Source outage and Rights outage both fail closed; forged receipt does
	// not clear the durable intent even when canonical delivery succeeds.
	sourceDown.Store(true)
	_, _ = publish("source-down", "PUBLIC")
	pending(1)
	sourceDown.Store(false)
	recoverMail(false)
	pending(0)
	inbox("reader", 3)
	forge.Store(true)
	_, rec = publish("forged-ack", "PUBLIC")
	if !strings.Contains(rec.Body.String(), "mail:") {
		t.Fatal("forged receipt accepted")
	}
	pending(1)
	recoverMail(false)
	pending(0)
	inbox("reader", 4)
	revoked.Store(true)
	req(target.Load().h, "GET", reefermail.PreferencePath, "reader", "", 401)
	revoked.Store(false)
	if external.calls.Load() != 0 {
		t.Fatal("external notification connector invoked")
	}
	t.Log("PASS actual canonical Mail lifecycle: consent, private inbox/body, source/provenance, duplicate suppression, interrupted acknowledgements, atomic recovery, withdrawal, no external dispatch")
}
