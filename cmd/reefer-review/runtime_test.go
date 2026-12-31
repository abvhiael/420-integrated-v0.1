package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	reefer "github.com/420integrated/420-integrated/reefer-review"
	storage420 "github.com/420integrated/420-integrated/sdk/storage420"
)

func rrRuntimeFixture(t *testing.T) (runtimeConfig, *http.Client, *atomic.Bool) {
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
	var identityDown atomic.Bool
	services := map[string]string{}
	for _, spec := range providerSpecs(c.integrated) {
		services[spec.name] = spec.service
	}
	profile := reefer.BlobSecurityProfile{Qualified420Storage: true, EncryptedAtRest: true, ExternalKeyCustody: true, OwnerScopedAccess: true, SHA256Integrity: true}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) != 2 || r.Header.Get("Authorization") != "Bearer "+strings.Repeat("x", 32)+parts[0] {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		name, op := parts[0], parts[1]
		w.Header().Set("Content-Type", "application/json")
		if op == "health" {
			_ = json.NewEncoder(w).Encode(providerHealth{ServiceID: services[name], ChainID: 420, Network: "local", Ready: name != "identity" || !identityDown.Load(), Storage: profile})
			return
		}
		switch name + "/" + op {
		case "identity/verify":
			var in struct{ Token, Audience string }
			if json.NewDecoder(r.Body).Decode(&in) != nil || in.Token != "writer" || in.Audience != reefer.ServiceID {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(reefer.SessionClaims{SessionID: "session", Subject: "writer.420", Wallet: "0x1111111111111111111111111111111111111111", Audience: reefer.ServiceID, ChainID: 420, Network: "local", ExpiresAt: time.Now().Add(time.Hour), IdentityActive: true, Capabilities: map[string]bool{reefer.CapabilityAuthor: true}})
		case "storage/put":
			var in struct {
				Digest string
				Body   []byte
			}
			if json.NewDecoder(r.Body).Decode(&in) != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(storage420.ObjectRef{ObjectID: "object", ManifestID: "manifest", CommitmentID: "commitment", ShardRoot: in.Digest, SizeBytes: uint64(len(in.Body))})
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
	c.integrated.Identity = bind("identity", "verify")
	c.integrated.Rights = bind("rights", "assert")
	c.integrated.Storage = bind("storage", "put", "get")
	c.integrated.Search = bind("search", "upsert", "delete", "list")
	c.integrated.Notifications = bind("notifications", "publish")
	c.integrated.Mail = bind("mail", "recipients", "send")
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
