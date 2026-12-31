package reeferreview

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRRR11ConcurrentStoreAndPollerRecovery(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "news.json")
	checkpoint := filepath.Join(dir, "checkpoint.json")
	a, e := OpenFileNewsStore(path)
	if e != nil {
		t.Fatal(e)
	}
	b, e := OpenFileNewsStore(path)
	if e != nil {
		t.Fatal(e)
	}
	at := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	src := testNewsSource()
	makeItem := func(title, url, guid string) ExternalNewsItem {
		v, e := normalizeNewsEntry(src, RawNewsEntry{Title: title, URL: url, GUID: guid}, at)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	one := makeItem("Cannabis one", "https://example.test/one", "one")
	two := makeItem("Cannabis two", "https://example.test/two", "two")
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i, store := range []*FileNewsStore{a, b} {
		wg.Add(1)
		go func(i int, s *FileNewsStore) {
			defer wg.Done()
			_, e := s.UpsertMany(ctx, []ExternalNewsItem{[]ExternalNewsItem{one, two}[i]})
			errs <- e
		}(i, store)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, s := range []*FileNewsStore{a, b} {
		p, e := s.List(ctx, NewsListOptions{})
		if e != nil || len(p.Items) != 2 {
			t.Fatal("lost concurrent writer", p, e)
		}
	}
	var calls atomic.Int32
	var failed atomic.Bool
	var conditional atomic.Bool
	fetch := FeedFetcher{HTTP: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		code := 200
		body := `<rss><channel><item><title>Cannabis story</title><link>https://example.test/story?utm_source=x</link><guid>story</guid><description>Cannabis research</description></item></channel></rss>`
		if failed.Load() {
			code = 503
			body = ""
		} else if conditional.Load() {
			if r.Header.Get("If-None-Match") != "\"v1\"" {
				t.Error("missing checkpoint validator")
			}
			code = 304
			body = ""
		}
		return &http.Response{StatusCode: code, Header: http.Header{"Etag": []string{"\"v1\""}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	op := func(store NewsRepository) *FeedOperations {
		return &FeedOperations{Path: checkpoint, Sources: testNewsRegistry(), Ingestor: NewsIngestor{Store: store, Fetcher: fetch}, Now: func() time.Time { return at }}
	}
	first, second := op(a), op(b)
	errs = make(chan error, 2)
	for _, v := range []*FeedOperations{first, second} {
		wg.Add(1)
		go func(v *FeedOperations) { defer wg.Done(); _, e := v.PollDue(ctx); errs <- e }(v)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("duplicate upstream polling", calls.Load())
	}
	p, e := b.List(ctx, NewsListOptions{})
	if e != nil || len(p.Items) != 3 {
		t.Fatal("reader failed to reload snapshot", p, e)
	}
	at = at.Add(31 * time.Minute)
	failed.Store(true)
	if _, e = second.PollDue(ctx); e == nil {
		t.Fatal("failure ignored")
	}
	if _, e = first.PollDue(ctx); e == nil || calls.Load() != 2 {
		t.Fatal("backoff falsely healthy or contacted source", e, calls.Load())
	}
	health, e := first.Health(ctx)
	if e != nil || health[0].State != "backoff" || health[0].ConsecutiveFailures != 1 {
		t.Fatal("wrong persisted health", health, e)
	}
	at = at.Add(time.Hour)
	health, e = second.Health(ctx)
	if e != nil || !health[0].Stale {
		t.Fatal("stale feed not reported", health, e)
	}
	failed.Store(false)
	conditional.Store(true)
	if _, e = op(b).PollDue(ctx); e != nil {
		t.Fatal(e)
	}
	health, e = first.Health(ctx)
	if e != nil || health[0].State != "fresh" || !health[0].LastNotModified {
		t.Fatal("recovery health", health, e)
	}
	// Same canonical URL from a second source does not replace publisher attribution.
	other := src
	other.ID = "other"
	other.Name = "Other"
	v, e := normalizeNewsEntry(other, RawNewsEntry{Title: "Cannabis different", URL: one.CanonicalURL, GUID: "other"}, at)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.UpsertMany(ctx, []ExternalNewsItem{v}); e != nil {
		t.Fatal(e)
	}
	got, e := b.Get(ctx, one.ID)
	if e != nil || got.SourceID != src.ID || got.Title != one.Title {
		t.Fatal("publisher attribution changed", got, e)
	}
	// Registry policy immediately controls old stored material.
	registry := testNewsRegistry()
	regPath := filepath.Join(dir, "sources.json")
	if e = persistNewsRegistry(regPath, registry); e != nil {
		t.Fatal(e)
	}
	api := NewsService{Store: b, SourcesPath: regPath}
	registry.Sources[0].AllowExcerpt = false
	if e = persistNewsRegistry(regPath, registry); e != nil {
		t.Fatal(e)
	}
	story, e := api.Get(ctx, stableNewsID("https://example.test/story"))
	if e != nil || story.Summary != "" {
		t.Fatal("old excerpt exposed", story, e)
	}
	registry.Sources[0].Enabled = false
	if e = persistNewsRegistry(regPath, registry); e != nil {
		t.Fatal(e)
	}
	p, e = api.List(ctx, NewsListOptions{})
	if e != nil || len(p.Items) != 0 {
		t.Fatal("disabled source remains public", p, e)
	}
	if _, e = api.Get(ctx, one.ID); e == nil {
		t.Fatal("disabled item readable")
	}
	if topics, e := api.Topics(ctx); e != nil || len(topics) != 0 {
		t.Fatal("disabled topics visible", topics, e)
	}
	raw, _ := json.Marshal(health)
	if len(raw) == 0 {
		t.Fatal("health serialization")
	}
	t.Log("PASS shared disk snapshots, duplicate polling prevention, restart, backoff/freshness and canonical source policy")
}

func TestRRR11SourceChangeDuringPoll(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	regPath := filepath.Join(dir, "sources.json")
	reg := testNewsRegistry()
	if e := persistNewsRegistry(regPath, reg); e != nil {
		t.Fatal(e)
	}
	store, e := OpenFileNewsStore(filepath.Join(dir, "news.json"))
	if e != nil {
		t.Fatal(e)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	op := &FeedOperations{Path: filepath.Join(dir, "checkpoint.json"), SourcesPath: regPath, Ingestor: NewsIngestor{Store: store, Fetcher: FeedFetcher{HTTP: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		close(entered)
		<-release
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`<rss><channel><item><title>Cannabis headline</title><link>https://example.test/article</link></item></channel></rss>`))}, nil
	})}}}}
	go func() { _, e := op.PollDue(ctx); done <- e }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("poll not started")
	}
	reg.Sources[0].Enabled = false
	unlock, e := lockNewsFile(ctx, regPath)
	if e != nil {
		t.Fatal(e)
	}
	e = persistNewsRegistry(regPath, reg)
	unlock()
	close(release)
	if e != nil {
		t.Fatal(e)
	}
	if e = <-done; e != nil {
		t.Fatal(e)
	}
	p, e := store.List(ctx, NewsListOptions{})
	if e != nil || len(p.Items) != 0 {
		t.Fatal("superseded source ingested", p, e)
	}
	health, e := op.Health(ctx)
	if e != nil || health[0].State != "disabled" {
		t.Fatal("source change not reflected", health, e)
	}
	t.Log("PASS concurrent registry withdrawal and pending fetch reconciliation")
}
