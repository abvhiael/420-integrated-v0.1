package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	reefer "github.com/420integrated/420-integrated/reefer-review"
)

// Each engine receives its own real persistent publication/news stores and
// integrated runtime. Only dependency providers and Wallet device are fixtures.
func TestRRR14BrowserUX(t *testing.T) {
	engine := os.Getenv("RR14_ENGINE")
	if engine == "" {
		t.Skip("set RR14_ENGINE to chromium, firefox or webkit")
	}
	if engine != "chromium" && engine != "firefox" && engine != "webkit" {
		t.Fatal("invalid engine")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var handler http.Handler
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler.ServeHTTP(w, r) }))
	defer server.Close()
	origin := "https://" + server.Listener.Addr().String()
	cfg, transport, _ := rrRuntimeFixtureWithIdentity(t, rr12Identity(origin), rr12Author, rr12Wallet)
	cfg.integrated.ArticleURL = origin
	sources := reefer.NewsSourceRegistry{Schema: "420-reefer-review-news-sources-v1", Sources: []reefer.NewsSource{{ID: "rr14-publisher", Name: "RR14 fixture publisher", FeedURL: "https://publisher.example/feed", HomeURL: "https://publisher.example/", Enabled: true, Category: "canada", Language: "en", PollIntervalMinutes: 60, Attribution: "Fixture headline; read original publisher."}}}
	data, err := json.Marshal(sources)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(cfg.newsSources, data, 0600); err != nil {
		t.Fatal(err)
	}
	store, err := reefer.OpenFileNewsStore(cfg.newsDB)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	items := []reefer.ExternalNewsItem{}
	for i := 0; i < 22; i++ {
		stamp := now.Add(-time.Duration(i) * time.Minute)
		items = append(items, reefer.ExternalNewsItem{ID: fmt.Sprintf("news_rr14_%02d", i), SourceID: "rr14-publisher", SourceName: "RR14 fixture publisher", Title: fmt.Sprintf("RR14 cannabis coverage %02d", i), CanonicalURL: fmt.Sprintf("https://publisher.example/news/%02d", i), Topics: []string{"canada", "cannabis"}, Status: reefer.NewsVisible, DiscoveredAt: stamp, LastSeenAt: stamp, PublishedAt: &stamp})
	}
	if _, err = store.UpsertMany(ctx, items); err != nil {
		t.Fatal(err)
	}
	newsSnapshot, err := os.ReadFile(cfg.newsDB)
	if err != nil {
		t.Fatal(err)
	}
	app, err := composeRuntime(ctx, cfg, transport)
	if err != nil {
		t.Fatal(err)
	}
	// Explicitly manipulate real health and persistent storage within this
	// loopback-only test harness, not intercept browser API responses.
	app.health.set("outbox", false, true)
	web, err := filepath.Abs("../../reefer-review/web")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/__rr14_fixture/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		switch r.URL.Path {
		case "/__rr14_fixture/degrade":
			app.health.set("outbox", false, false)
		case "/__rr14_fixture/news-outage":
			if e := os.WriteFile(cfg.newsDB, []byte("unavailable"), 0600); e != nil {
				w.WriteHeader(500)
				return
			}
		case "/__rr14_fixture/recover":
			if e := os.WriteFile(cfg.newsDB, newsSnapshot, 0600); e != nil {
				w.WriteHeader(500)
				return
			}
			app.health.set("outbox", false, true)
		default:
			w.WriteHeader(404)
			return
		}
		w.WriteHeader(204)
	})
	mux.Handle("/v1/", app.handler)
	mux.Handle("/readyz", app.handler)
	mux.Handle("/healthz", app.handler)
	mux.Handle("/livez", app.handler)
	mux.Handle("/", http.FileServer(http.Dir(web)))
	handler = mux
	server.StartTLS()
	cmd := exec.CommandContext(ctx, "node", filepath.Join(web, "rr14.browser.cjs"))
	cmd.Env = append(os.Environ(), "RR14_URL="+server.URL)
	out, err := cmd.CombinedOutput()
	t.Log(string(out))
	if err != nil || !strings.Contains(string(out), "PASS RR14 "+engine+" integrated browser journeys") {
		t.Fatal("integrated browser qualification failed", err)
	}
}
