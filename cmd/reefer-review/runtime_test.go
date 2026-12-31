package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/420integrated/420-integrated/mail/reefermail"
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	"github.com/420integrated/420-integrated/search/reeferprojection"
	"time"

	mail420 "github.com/420integrated/420-integrated/mail"
	reefer "github.com/420integrated/420-integrated/reefer-review"
	storage420 "github.com/420integrated/420-integrated/sdk/storage420"
)

func rrRuntimeFixture(t *testing.T) (runtimeConfig, *http.Client, *atomic.Bool) {
	t.Helper()
	return rrRuntimeFixtureWithIdentity(t, nil, "writer.420", "0x1111111111111111111111111111111111111111")
}

func rrRuntimeFixtureWithIdentity(t *testing.T, identityHandler http.Handler, actor, wallet string) (runtimeConfig, *http.Client, *atomic.Bool) {
	t.Helper()
	dir := t.TempDir()
	c := runtimeConfig{
		mode: "integrated", addr: "127.0.0.1:0", interval: time.Second,
		newsDB: filepath.Join(dir, "news.json"), newsSources: filepath.Join(dir, "sources.json"),
		checkpoint: filepath.Join(dir, "feed.json"),
		integrated: integratedConfig{ChainID: 420, Network: "local", ArticleURL: "https://reefer.example", MailSender: "publisher.420", PublicationDB: filepath.Join(dir, "publications.json"), OutboxDB: filepath.Join(dir, "outbox.json")},
	}
	if err := os.WriteFile(c.newsSources, []byte(`{"schema":"420-reefer-review-news-sources-v1","sources":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	c.integrated.StorageKeyEnv = "RR_R02_STORAGE_KEY"
	t.Setenv(c.integrated.StorageKeyEnv, strings.Repeat("07", 32))
	var identityDown atomic.Bool
	var mu sync.Mutex
	blobs := map[string][]byte{}
	services := map[string]string{}
	for _, spec := range providerSpecs(c.integrated) {
		services[spec.name] = spec.service
	}
	profile := reefer.BlobSecurityProfile{Qualified420Storage: true, EncryptedAtRest: true, ExternalKeyCustody: true, OwnerScopedAccess: true, SHA256Integrity: true}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasPrefix(path, reefermail.ProviderPath) {
			path = "/mail/" + strings.TrimPrefix(path, reefermail.ProviderPath)
		}
		parts := strings.Split(strings.Trim(path, "/"), "/")
		if len(parts) != 2 || r.Header.Get("Authorization") != "Bearer "+strings.Repeat("x", 32)+parts[0] {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		name, op := parts[0], parts[1]
		if name == "identity" && identityHandler != nil {
			request := r.Clone(r.Context())
			request.URL.Path = "/" + op
			identityHandler.ServeHTTP(w, request)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if op == "health" {
			protocol := reefer.WalletSessionProtocol
			if name == "rights" {
				protocol = reefer.CanonicalRightsProtocol
			}
			if name == "search" {
				protocol = reeferprojection.Protocol
			}
			if name == "mail" {
				protocol = reefermail.Protocol
			}
			if name == "notifications" {
				protocol = reefernotice.Protocol
			}
			if name == "storage" {
				protocol = reefer.CanonicalStorageProtocol
			}
			_ = json.NewEncoder(w).Encode(providerHealth{ServiceID: services[name], ChainID: 420, Network: "local", Ready: name != "identity" || !identityDown.Load(), Storage: profile, Protocol: protocol, Origin: "https://reefer.example", Sender: "publisher.420"})
			return
		}
		switch name + "/" + op {
		case "identity/verify":
			var in struct{ Token, Audience string }
			if json.NewDecoder(r.Body).Decode(&in) != nil || in.Token != "writer" || in.Audience != reefer.ServiceID {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(reefer.SessionClaims{SessionID: "session", Subject: actor, Wallet: wallet, Audience: reefer.ServiceID, ChainID: 420, Network: "local", ExpiresAt: time.Now().Add(time.Hour), IdentityActive: true, Capabilities: map[string]bool{reefer.CapabilityAuthor: true}})
		case "storage/put":
			var in struct {
				Digest string
				Body   []byte
			}
			if json.NewDecoder(r.Body).Decode(&in) != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			mu.Lock()
			blobs[in.Digest] = append([]byte(nil), in.Body...)
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(storage420.ObjectRef{ObjectID: in.Digest, ManifestID: "manifest", CommitmentID: "commitment", ShardRoot: in.Digest, SizeBytes: uint64(len(in.Body))})
		case "storage/get":
			var in struct {
				Owner  string
				Object storage420.ObjectRef
			}
			if json.NewDecoder(r.Body).Decode(&in) != nil || in.Owner != actor {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			mu.Lock()
			body, ok := blobs[in.Object.ObjectID]
			mu.Unlock()
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string][]byte{"body": body})
		case "rights/assert":
			var in reefer.RightsAssertionRequest
			if json.NewDecoder(r.Body).Decode(&in) != nil || in.Actor != actor || in.Wallet != wallet {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			subject, right, err := reefer.RevisionRightsIDs(in)
			if err != nil {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			word := "0x" + strings.Repeat("a", 64)
			addr := "0x" + strings.Repeat("a", 40)
			_ = json.NewEncoder(w).Encode(reefer.RightsProvenance{
				ServiceID: reefer.RightsServiceID, SubjectID: subject, RightID: right, ClaimID: right,
				Actor: in.Actor, PublicationID: in.PublicationID, Revision: in.Revision,
				HolderWallet: in.Wallet, EvidenceHash: word, ProvenanceHash: "0x" + in.BodyDigest, BodyDigest: in.BodyDigest,
				ChainID: 420, Network: "local", RegistryRef: addr, RouterRef: addr,
				GenesisHash: word, ManifestHash: word, DependencyRoot: word, InterfaceHash: word, RouterCodeHash: word, RegistryVersion: 1,
				BlockNumber: 42, BlockHash: word, VerifiedAt: time.Now().UTC(),
			})
		case "rights/revalidate":
			var e reefer.RightsProvenance
			if json.NewDecoder(r.Body).Decode(&e) != nil || reefer.ValidateRevisionRights(reefer.RightsRequestFromEvidence(e), e) != nil {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case "search/upsert", "search/delete":
			w.WriteHeader(http.StatusNoContent)
		case "notifications/publish":
			var in reefer.NotificationPublishRequest
			if json.NewDecoder(r.Body).Decode(&in) != nil || in.SourceService != reefer.ServiceID || in.IdempotencyKey == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(reefernotice.NewReceipt(in, true, time.Now()))
		case "mail/publish":
			var in reefermail.Event
			if json.NewDecoder(r.Body).Decode(&in) != nil || in.Sender != "publisher.420" {
				w.WriteHeader(400)
				return
			}
			_ = json.NewEncoder(w).Encode(reefermail.NewReceipt(in, true, time.Now()))
		case "mail/recipients":
			_ = json.NewEncoder(w).Encode([]string{"reader.420"})
		case "mail/send":
			var in mail420.SendRequest
			if json.NewDecoder(r.Body).Decode(&in) != nil || in.Sender != "publisher.420" || in.Recipient != "reader.420" || in.Source != mail420.ServiceID || in.IdempotencyKey == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(mail420.Message{ID: "message", Sender: in.Sender, Recipient: in.Recipient, Source: in.Source})
		default:
			w.WriteHeader(http.StatusNotImplemented)
		}
	}))
	t.Cleanup(server.Close)
	// Test-only transport trusts the local TLS fixture; executable uses normal TLS.
	client := server.Client()
	client.Timeout = 5 * time.Second
	client.CheckRedirect = providerHTTPClient().CheckRedirect
	bind := func(name string, operations ...string) providerConfig {
		key := "RR_R02_TEST_" + strings.ToUpper(name)
		t.Setenv(key, strings.Repeat("x", 32)+name)
		paths := map[string]string{"health": "/" + name + "/health"}
		for _, op := range operations {
			paths[op] = "/" + name + "/" + op
		}
		return providerConfig{URL: server.URL, TokenEnv: key, Paths: paths}
	}
	c.integrated.Identity = bind("identity", "verify", "begin", "complete", "logout")
	c.integrated.Rights = bind("rights", "assert", "revalidate")
	c.integrated.Storage = bind("storage", "put", "get")
	c.integrated.Search = bind("search", "upsert", "delete", "list")
	c.integrated.SearchSourceTokenEnv = "RR07_TEST_SOURCE_TOKEN"
	t.Setenv(c.integrated.SearchSourceTokenEnv, strings.Repeat("s", 48))
	c.integrated.Notifications = bind("notifications", "publish")
	c.integrated.NotificationSourceTokenEnv = "RR08_SOURCE_TOKEN"
	t.Setenv(c.integrated.NotificationSourceTokenEnv, strings.Repeat("n", 48))
	c.integrated.Mail = bind("mail", "publish")
	c.integrated.Mail.Paths["health"] = reefermail.ProviderPath + "health"
	c.integrated.Mail.Paths["publish"] = reefermail.ProviderPath + "publish"
	c.integrated.MailSourceTokenEnv = "RR09_MAIL_SOURCE_TOKEN"
	t.Setenv(c.integrated.MailSourceTokenEnv, strings.Repeat("m", 48))
	return c, client, &identityDown
}

func runtimeRequest(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRRR02IntegratedStartupAndDurableDraft(t *testing.T) {
	c, client, down := rrRuntimeFixture(t)
	ctx := context.Background()
	r, err := composeRuntime(ctx, c, client)
	if err != nil {
		t.Fatal(err)
	}
	if rec := runtimeRequest(r.handler, "GET", "/livez", "", ""); rec.Code != 200 {
		t.Fatalf("liveness: %d", rec.Code)
	}
	body := `{"idempotency_key":"runtime-draft","title":"Runtime draft","body":"content","visibility":"PRIVATE"}`
	if rec := runtimeRequest(r.handler, "POST", "/v1/publications", "", body); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unverified publication accepted: %d", rec.Code)
	}
	rec := runtimeRequest(r.handler, "POST", "/v1/publications", "writer", body)
	if rec.Code < 200 || rec.Code >= 300 {
		t.Fatalf("canonical adapter draft failed: %d %s", rec.Code, rec.Body.String())
	}
	restarted, err := composeRuntime(ctx, c, client)
	if err != nil {
		t.Fatal(err)
	}
	rec = runtimeRequest(restarted.handler, "GET", "/v1/editorial/publications", "writer", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Runtime draft") {
		t.Fatalf("durable restart: %d %s", rec.Code, rec.Body.String())
	}
	down.Store(true)
	if _, err := composeRuntime(ctx, c, client); err == nil {
		t.Fatal("unavailable required provider accepted")
	}
}

func TestRRR02ConfigurationFailsClosed(t *testing.T) {
	c, client, _ := rrRuntimeFixture(t)
	ctx := context.Background()
	c.integrated.Storage.Paths["get"] = ""
	if _, err := composeRuntime(ctx, c, client); err == nil {
		t.Fatal("incomplete provider configuration accepted")
	}
	c, client, _ = rrRuntimeFixture(t)
	c.integrated.Rights.URL = "http://localhost"
	if _, err := composeRuntime(ctx, c, client); err == nil {
		t.Fatal("plaintext provider configuration accepted")
	}
}

func TestRRR02StandaloneAndWorkerHealth(t *testing.T) {
	c, client, _ := rrRuntimeFixture(t)
	c.mode = "news-only"
	c.integrated = integratedConfig{}
	r, err := composeRuntime(context.Background(), c, client)
	if err != nil {
		t.Fatal(err)
	}
	if rec := runtimeRequest(r.handler, "GET", "/v1/publications", "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("news-only exposes publishing: %d", rec.Code)
	}
	h := newHealth(reefer.ServiceID)
	h.set("authority", true, true)
	h.set("delivery", false, false)
	wrapped := h.wrap(http.NotFoundHandler(), "integrated")
	if rec := runtimeRequest(wrapped, "GET", "/readyz", "", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "degraded") {
		t.Fatalf("optional degradation not reported: %d %s", rec.Code, rec.Body.String())
	}
	h.set("authority", true, false)
	if rec := runtimeRequest(wrapped, "GET", "/readyz", "", ""); rec.Code != 503 {
		t.Fatalf("critical readiness: %d", rec.Code)
	}
	if rec := runtimeRequest(wrapped, "GET", "/livez", "", ""); rec.Code != 200 {
		t.Fatalf("liveness coupled to authority: %d", rec.Code)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var count atomic.Int32
	r = runtime{health: h, workers: []worker{{"test", false, time.Second, func(context.Context) error {
		count.Add(1)
		return nil
	}}}}
	wg := r.supervise(ctx)
	deadline := time.Now().Add(time.Second)
	for count.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	wg.Wait()
	if count.Load() == 0 {
		t.Fatal("worker never ran")
	}
}

func TestRRR02ProviderBackedPublishAndRead(t *testing.T) {
	c, client, _ := rrRuntimeFixture(t)
	ctx := context.Background()
	r, err := composeRuntime(ctx, c, client)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"idempotency_key":"runtime-public","title":"Runtime public","body":"provider backed content","visibility":"PUBLIC"}`
	rec := runtimeRequest(r.handler, "POST", "/v1/publications", "writer", body)
	var draft struct {
		Data reefer.Publication `json:"data"`
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &draft) != nil || draft.Data.ID == "" {
		t.Fatalf("draft failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = runtimeRequest(r.handler, "POST", "/v1/publications/"+draft.Data.ID+"/publish", "writer", "")
	var published struct {
		Data     reefer.Publication `json:"data"`
		Warnings []string           `json:"warnings"`
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &published) != nil || published.Data.Status != reefer.StatusPublished || published.Data.RightsProvenance == nil || len(published.Warnings) != 0 {
		t.Fatalf("publish or downstream integration failed: %d %s", rec.Code, rec.Body.String())
	}
	restarted, err := composeRuntime(ctx, c, client)
	if err != nil {
		t.Fatal(err)
	}
	rec = runtimeRequest(restarted.handler, "GET", "/v1/publications/"+draft.Data.ID, "", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "provider backed content") {
		t.Fatalf("public read after restart failed: %d %s", rec.Code, rec.Body.String())
	}
	outbox, err := reefer.OpenIntegrationOutbox(c.integrated.OutboxDB)
	if err != nil {
		t.Fatal(err)
	}
	pending, err := outbox.Pending(ctx)
	if err != nil || len(pending) != 0 {
		t.Fatalf("successful downstream operations remained queued: %v %v", pending, err)
	}
}
