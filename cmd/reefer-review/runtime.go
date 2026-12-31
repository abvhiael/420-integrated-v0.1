package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	reefer "github.com/420integrated/420-integrated/reefer-review"
)

type runtimeHealth struct {
	mu       sync.RWMutex
	critical map[string]bool
	optional map[string]bool
	stopping bool
}

func newHealth() *runtimeHealth {
	return &runtimeHealth{critical: map[string]bool{}, optional: map[string]bool{}}
}

func (h *runtimeHealth) set(name string, critical, ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if critical {
		h.critical[name] = ok
	} else {
		h.optional[name] = ok
	}
}

func (h *runtimeHealth) stop() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stopping = true
}

func (h *runtimeHealth) wrap(handler http.Handler, mode string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/livez" && r.URL.Path != "/readyz" && r.URL.Path != "/healthz" {
			handler.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		h.mu.RLock()
		defer h.mu.RUnlock()
		ready, degraded := !h.stopping, false
		for _, ok := range h.critical {
			ready = ready && ok
		}
		for _, ok := range h.optional {
			degraded = degraded || !ok
		}
		status, code := "ready", http.StatusOK
		if r.URL.Path == "/livez" {
			status = "alive"
		} else if !ready {
			status, code = "not_ready", http.StatusServiceUnavailable
		} else if degraded {
			status = "degraded"
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(code)
		service := reefer.ServiceID
		if mode == "news-only" {
			service = "reefer-review-news-only"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": status, "service": service, "mode": mode})
	})
}

type worker struct {
	name     string
	critical bool
	interval time.Duration
	run      func(context.Context) error
}

type runtime struct {
	handler http.Handler
	health  *runtimeHealth
	workers []worker
}

func (r runtime) supervise(ctx context.Context) *sync.WaitGroup {
	wg := new(sync.WaitGroup)
	for _, w := range r.workers {
		wg.Add(1)
		go func(w worker) {
			defer wg.Done()
			ticker := time.NewTicker(w.interval)
			defer ticker.Stop()
			for {
				if ctx.Err() != nil {
					return
				}
				err := w.run(ctx)
				r.health.set(w.name, w.critical, err == nil)
				if err != nil && ctx.Err() == nil {
					log.Printf("reefer worker=%s status=degraded", w.name)
				}
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		}(w)
	}
	return wg
}

func composeRuntime(ctx context.Context, c runtimeConfig, client *http.Client) (runtime, error) {
	h := newHealth()
	r := runtime{health: h}
	if c.interval < time.Second {
		return r, errors.New("invalid supervision interval")
	}
	if c.mode == "integrated" || c.mode == "testnet" {
		if err := c.validateIntegrated(); err != nil {
			return r, err
		}
	}
	newsStore, err := reefer.OpenFileNewsStore(c.newsDB)
	if err != nil {
		return r, err
	}
	registry, err := reefer.LoadNewsSourceRegistry(c.newsSources)
	if err != nil {
		return r, err
	}
	news := &reefer.NewsService{Store: newsStore, Sources: registry, SourcesPath: c.newsSources}
	if c.poll && c.mode != "development" {
		ops := &reefer.FeedOperations{Path: c.checkpoint, Sources: registry, SourcesPath: c.newsSources, Ingestor: reefer.NewsIngestor{Store: newsStore, Fetcher: reefer.FeedFetcher{}}}
		h.set("rss", false, false)
		r.workers = append(r.workers, worker{"rss", false, c.interval, func(ctx context.Context) error {
			_, err := ops.PollDue(ctx)
			return err
		}})
	}
	r.workers = append(r.workers, worker{"news-registry", true, c.interval, func(context.Context) error {
		_, err := reefer.LoadNewsSourceRegistry(c.newsSources)
		return err
	}})
	h.set("news-registry", true, true)
	switch c.mode {
	case "news-only":
		r.handler = h.wrap((reefer.HTTP{News: news, NewsAdminKey: []byte(c.newsAdmin), NewsFeedCheckpointPath: c.checkpoint}).NewsOnlyHandler(), c.mode)
	case "development":
		mem := reefer.NewMemory()
		svc := reefer.Service{Identity: reefer.AllowIdentity{}, Auth: reefer.DevAuthorizer{}, Rights: reefer.DevRights{}, Blobs: reefer.MemoryBlob{M: mem}, Store: mem, Search: reefer.NoopSearch{}, Notifications: reefer.NoopNotifications{}, Mail: reefer.NoopMail{}}
		// Preserve development's existing fail-closed readiness and auth.
		legacy := (reefer.HTTP{Service: svc, News: news}).Handler()
		r.handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/livez" {
				h.wrap(legacy, c.mode).ServeHTTP(w, req)
				return
			}
			legacy.ServeHTTP(w, req)
		})
	case "integrated", "testnet":
		if client == nil {
			client = providerHTTPClient()
		}
		i := c.integrated
		providers := map[string]*provider{}
		var storageProfile reefer.BlobSecurityProfile
		for _, spec := range providerSpecs(i) {
			p := newProvider(spec, i, client)
			providers[spec.name] = p
			info, err := p.health(ctx)
			if err != nil {
				return r, fmt.Errorf("startup: %s provider unavailable or identity mismatch", spec.name)
			}
			if spec.name == "storage" {
				storageProfile = info.Storage
			}
			critical := spec.name == "identity" || spec.name == "rights" || spec.name == "storage"
			h.set(spec.name, critical, true)
			r.workers = append(r.workers, worker{spec.name, critical, c.interval, func(ctx context.Context) error {
				_, err := p.health(ctx)
				return err
			}})
		}
		search := reefer.Search420Adapter{Writer: providers["search"], ArticleBaseURL: i.ArticleURL}
		notify := reefer.Notifications420Adapter{Authority: providers["notifications"], ArticleBaseURL: i.ArticleURL}
		mail := reefer.Mail420Adapter{Sender: providers["mail"], Audience: providers["mail"], FromIdentity: i.MailSender, ArticleBaseURL: i.ArticleURL}
		bundle, err := reefer.NewEcosystemIntegrationBundle(i.OutboxDB, search, notify, mail)
		if err != nil {
			return r, err
		}
		base := reefer.Service{
			Identity: reefer.SessionIdentity{}, Auth: reefer.SessionAuthorizer{},
			Rights: providers["rights"], Blobs: reefer.Storage420BlobAdapter{Provider: privateStorage{providers["storage"], storageProfile}},
			Search: bundle.Search, Notifications: bundle.Notifications, Mail: bundle.Mail,
		}
		svc, err := reefer.NewDurablePublishingService(base, i.PublicationDB)
		if err != nil {
			return r, err
		}
		api, err := reefer.NewIdentityBoundHTTP(svc, news, reefer.SessionSecurity{Verifier: providers["identity"], ExpectedChainID: i.ChainID, ExpectedNetwork: i.Network})
		if err != nil {
			return r, err
		}
		api.NewsFeedCheckpointPath = c.checkpoint
		h.set("outbox", false, false)
		bundle.Reconciler.Store = svc.Store
		r.workers = append(r.workers, worker{"outbox", false, c.interval, func(ctx context.Context) error {
			_, err := bundle.Reconciler.ReconcileOnce(ctx)
			return err
		}})
		r.handler = h.wrap(api.Handler(), c.mode)
	default:
		return r, errors.New("unknown runtime mode")
	}
	return r, nil
}

func run(ctx context.Context, c runtimeConfig) error {
	r, err := composeRuntime(ctx, c, nil)
	if err != nil {
		return err
	}
	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	wg := r.supervise(workerCtx)
	server := &http.Server{Addr: c.addr, Handler: r.handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	errs := make(chan error, 1)
	go func() { errs <- server.ListenAndServe() }()
	log.Printf("ReeferReview mode=%s listening on %s", c.mode, c.addr)
	select {
	case err = <-errs:
	case <-ctx.Done():
	}
	r.health.stop()
	cancel()
	shutdownCtx, stop := context.WithTimeout(context.Background(), 15*time.Second)
	defer stop()
	shutdownErr := server.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		_ = server.Close()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-shutdownCtx.Done():
		shutdownErr = errors.Join(shutdownErr, shutdownCtx.Err())
	}
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	return errors.Join(err, shutdownErr)
}

// Keep the main executable's exit path in one place.
func exitOnError(err error) {
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
