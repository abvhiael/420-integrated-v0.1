package main

import (
	"context"
	"encoding/json"
	reefer "github.com/420integrated/420-integrated/reefer-review"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type rr11Transport func(*http.Request) (*http.Response, error)

func (f rr11Transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRRR11RSSRuntimeParityAndChainOutage(t *testing.T) {
	ctx := context.Background()
	var identityDown atomic.Bool
	identity := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if identityDown.Load() {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/health" {
			_ = json.NewEncoder(w).Encode(providerHealth{ServiceID: "420/service/identity/v1", ChainID: 420, Network: "local", Ready: true, Protocol: reefer.WalletSessionProtocol, Origin: "https://reefer.example"})
			return
		}
		var q reefer.WalletSessionToken
		if r.URL.Path != "/verify" || json.NewDecoder(r.Body).Decode(&q) != nil || q.Audience != reefer.ServiceID || (q.Token != "writer" && q.Token != "moderator") {
			w.WriteHeader(401)
			return
		}
		_ = json.NewEncoder(w).Encode(reefer.SessionClaims{SessionID: "rss-session", Subject: "writer.420", Wallet: "0x1111111111111111111111111111111111111111", Audience: reefer.ServiceID, ChainID: 420, Network: "local", ExpiresAt: time.Now().Add(time.Hour), IdentityActive: true, Capabilities: map[string]bool{reefer.CapabilityAuthor: true, reefer.CapabilityModerator: q.Token == "moderator"}})
	})
	c, client, _ := rrRuntimeFixtureWithIdentity(t, identity, "writer.420", "0x1111111111111111111111111111111111111111")
	src := reefer.NewsSource{ID: "rss-test", Name: "Test publisher", HomeURL: "https://publisher.example/", FeedURL: "https://publisher.example/feed/", Enabled: true, Category: "canada", Language: "en", PollIntervalMinutes: 30, Attribution: "Publisher RSS"}
	reg := reefer.NewsSourceRegistry{Schema: "420-reefer-review-news-sources-v1", Sources: []reefer.NewsSource{src}}
	raw, _ := json.Marshal(reg)
	if e := os.WriteFile(c.newsSources, raw, 0600); e != nil {
		t.Fatal(e)
	}
	var calls atomic.Int32
	fetcher := reefer.FeedFetcher{HTTP: &http.Client{Transport: rr11Transport(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`<rss><channel><item><title>Cannabis news fixture</title><link>https://publisher.example/article</link><guid>article</guid><description>Cannabis body excluded</description></item></channel></rss>`))}, nil
	})}}
	c.poll = true
	integrated, e := composeRuntimeWithFeed(ctx, c, client, fetcher)
	if e != nil {
		t.Fatal(e)
	}
	standaloneConfig := c
	standaloneConfig.mode = "news-only"
	standaloneConfig.integrated = integratedConfig{}
	standaloneConfig.newsAdmin = strings.Repeat("n", 40)
	standalone, e := composeRuntimeWithFeed(ctx, standaloneConfig, nil, fetcher)
	if e != nil {
		t.Fatal(e)
	}
	check := func(h http.Handler, method, path, token, body string, want int) *httpResponse {
		t.Helper()
		w := runtimeRequest(h, method, path, token, body)
		if w.Code != want {
			t.Fatalf("%s %s %d want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return &httpResponse{w.Body.String()}
	}
	wctx, cancel := context.WithCancel(ctx)
	a := integrated.supervise(wctx)
	b := standalone.supervise(wctx)
	defer func() { cancel(); a.Wait(); b.Wait() }()
	until := time.Now().Add(6 * time.Second)
	for time.Now().Before(until) {
		w := runtimeRequest(standalone.handler, "GET", "/v1/news", "", "")
		if strings.Contains(w.Body.String(), "Cannabis news fixture") {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	for _, h := range []http.Handler{integrated.handler, standalone.handler} {
		w := check(h, "GET", "/v1/news", "", "", 200)
		if !strings.Contains(w.body, "Cannabis news fixture") || strings.Contains(w.body, "Cannabis body excluded") {
			t.Fatal("RSS runtime parity", w.body)
		}
	}
	check(integrated.handler, "GET", "/v1/admin/news/health", "writer", "", 403)
	check(integrated.handler, "GET", "/v1/admin/news/health", "moderator", "", 200)
	health := check(standalone.handler, "GET", "/v1/admin/news/health", standaloneConfig.newsAdmin, "", 200)
	if !strings.Contains(health.body, "\"state\":\"fresh\"") {
		t.Fatal("freshness missing", health.body)
	}
	identityDown.Store(true)
	until = time.Now().Add(5 * time.Second)
	for time.Now().Before(until) {
		if runtimeRequest(integrated.handler, "GET", "/readyz", "", "").Code == 503 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	check(integrated.handler, "GET", "/readyz", "", "", 503)
	check(integrated.handler, "GET", "/v1/news", "", "", 200)
	check(standalone.handler, "GET", "/readyz", "", "", 200)
	check(standalone.handler, "GET", "/v1/news", "", "", 200)
	check(standalone.handler, "GET", "/v1/publications", "", "", 404)
	cancel()
	a.Wait()
	b.Wait()
	if calls.Load() != 1 {
		t.Fatal("duplicate scheduler fetch", calls.Load())
	}
	restarted, e := composeRuntimeWithFeed(ctx, standaloneConfig, nil, fetcher)
	if e != nil {
		t.Fatal(e)
	}
	check(restarted.handler, "GET", "/v1/news", "", "", 200)
	for _, w := range restarted.workers {
		if w.name == "rss" {
			if e = w.run(ctx); e != nil {
				t.Fatal(e)
			}
		}
	}
	if calls.Load() != 1 {
		t.Fatal("checkpoint lost on restart", calls.Load())
	}
	t.Log("PASS actual integrated and standalone supervisors, shared durable RSS and independent chain outage availability")
}

type httpResponse struct{ body string }
