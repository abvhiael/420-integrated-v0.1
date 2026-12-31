package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/420integrated/420-integrated/mail/reefermail"
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	"github.com/420integrated/420-integrated/search/reeferprojection"

	reefer "github.com/420integrated/420-integrated/reefer-review"
)

func composeRuntime(ctx context.Context, c runtimeConfig, client *http.Client) (runtime, error) {
	return composeRuntimeWithFeed(ctx, c, client, reefer.FeedFetcher{})
}

func composeRuntimeWithFeed(ctx context.Context, c runtimeConfig, client *http.Client, fetcher reefer.FeedFetcher) (runtime, error) {
	serviceID := reefer.ServiceID
	if c.mode == "news-only" {
		serviceID = "reefer-review-news-only"
	}
	h := newHealth(serviceID)
	r := runtime{health: h, metrics: &reefer.HTTPMetrics{}}
	if err := c.validateHosting(); err != nil {
		return r, err
	}
	if c.interval < time.Second {
		return r, errors.New("invalid supervision interval")
	}
	if c.mode == "integrated" {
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
		ops := &reefer.FeedOperations{Path: c.checkpoint, Sources: registry, SourcesPath: c.newsSources, Ingestor: reefer.NewsIngestor{Store: newsStore, Fetcher: fetcher}}
		h.set("rss", false, false)
		r.workers = append(r.workers, worker{"rss", false, c.interval, func(ctx context.Context) error {
			if _, err := ops.PollDue(ctx); err != nil {
				return err
			}
			states, err := ops.Health(ctx)
			if err != nil {
				return err
			}
			return rssOperationalHealth(states)
		}})
	}
	r.workers = append(r.workers, worker{"news-registry", true, c.interval, func(context.Context) error {
		_, err := reefer.LoadNewsSourceRegistry(c.newsSources)
		return err
	}})
	h.set("news-registry", true, true)
	switch c.mode {
	case "news-only":
		r.handler = h.wrap((reefer.HTTP{News: news, NewsAdminKey: []byte(c.newsAdmin), NewsFeedCheckpointPath: c.checkpoint}).NewsOnlyHandlerWithMetrics(r.metrics), c.mode)
	case "development":
		mem := reefer.NewMemory()
		svc := reefer.Service{Identity: reefer.AllowIdentity{}, Auth: reefer.DevAuthorizer{}, Rights: reefer.DevRights{}, Blobs: reefer.MemoryBlob{M: mem}, Store: mem, Search: reefer.NoopSearch{}, Notifications: reefer.NoopNotifications{}, Mail: reefer.NoopMail{}}
		// Preserve development's existing fail-closed readiness and auth.
		legacy := (reefer.HTTP{Service: svc, News: news}).HandlerWithMetrics(r.metrics)
		r.handler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path == "/livez" {
				h.wrap(legacy, c.mode).ServeHTTP(w, req)
				return
			}
			legacy.ServeHTTP(w, req)
		})
	case "integrated":
		if client == nil {
			client = providerHTTPClient()
		}
		i := c.integrated
		providers := map[string]*provider{}
		var storageProfile reefer.BlobSecurityProfile
		articleURL, err := url.Parse(i.ArticleURL)
		if err != nil {
			return r, err
		}
		origin := articleURL.Scheme + "://" + articleURL.Host
		for _, spec := range providerSpecs(i) {
			p := newProvider(spec, i, client)
			providers[spec.name] = p
			critical := spec.name == "identity" || spec.name == "rights" || spec.name == "storage"
			info, err := p.health(ctx)
			if err != nil && critical {
				return r, fmt.Errorf("startup: %s provider unavailable or identity mismatch", spec.name)
			}
			if spec.name == "identity" && info.Origin != origin {
				return r, errors.New("Wallet gateway origin does not match publication origin")
			}
			if spec.name == "storage" {
				storageProfile = info.Storage
			}
			h.set(spec.name, critical, err == nil)
			r.workers = append(r.workers, worker{spec.name, critical, c.interval, func(ctx context.Context) error {
				_, err := p.health(ctx)
				return err
			}})
		}
		search := reefer.Search420Adapter{Writer: providers["search"], ArticleBaseURL: i.ArticleURL}
		notify := reefer.Notifications420Adapter{Authority: providers["notifications"], ArticleBaseURL: i.ArticleURL}
		mail := reefer.CanonicalMailAdapter{Client: providers["mail"], Sender: i.MailSender, ArticleBaseURL: i.ArticleURL}
		bundle, err := reefer.NewEcosystemIntegrationBundle(i.OutboxDB, search, notify, mail)
		if err != nil {
			return r, err
		}
		key, err := hex.DecodeString(os.Getenv(i.StorageKeyEnv))
		if err != nil {
			return r, reefer.ErrStorageSecurity
		}
		blobs, err := reefer.NewEncryptedStorage420BlobAdapter(privateStorage{providers["storage"], storageProfile}, key, i.ChainID, i.Network)
		clear(key)
		if err != nil {
			return r, err
		}
		base := reefer.Service{
			Identity: reefer.SessionIdentity{}, Auth: reefer.SessionAuthorizer{},
			Rights: providers["rights"], Blobs: blobs,
			Search: bundle.Search, Notifications: bundle.Notifications, Mail: bundle.Mail,
		}
		svc, err := reefer.NewDurablePublishingService(base, i.PublicationDB)
		if err != nil {
			return r, err
		}
		store := svc.Store.(*reefer.DurableStore)
		h.set("publication-state", true, true)
		r.workers = append(r.workers, worker{"publication-state", true, c.interval, store.Check})
		api, err := reefer.NewIdentityBoundHTTP(svc, news, reefer.SessionSecurity{Verifier: providers["identity"], ExpectedChainID: i.ChainID, ExpectedNetwork: i.Network})
		if err != nil {
			return r, err
		}
		api.NewsFeedCheckpointPath = c.checkpoint
		api.WalletSession = walletSessionProxy(providers["identity"], origin)
		h.set("outbox", false, false)
		bundle.Reconciler.Store = svc.Store
		bundle.Reconciler.VerifyRights = svc.VerifyPublicationRights
		r.workers = append(r.workers, worker{"outbox", false, c.interval, func(ctx context.Context) error {
			_, err := bundle.Reconciler.ReconcileOnce(ctx)
			return err
		}})
		r.publicationPath = store.Path()
		mux := http.NewServeMux()
		mux.Handle(reeferprojection.SourcePath, reefer.SearchProjectionHandler(svc, i.ArticleURL, os.Getenv(i.SearchSourceTokenEnv), i.Network, i.ChainID))
		mux.Handle(reefernotice.SourcePath, reefer.NotificationAuthorityHandler(svc, reefer.SessionSecurity{Verifier: providers["identity"], ExpectedChainID: i.ChainID, ExpectedNetwork: i.Network}, i.ArticleURL, os.Getenv(i.NotificationSourceTokenEnv)))
		mux.Handle(reefermail.AuthorityPath, reefer.MailPublicationAuthority(svc, reefer.SessionSecurity{Verifier: providers["identity"], ExpectedChainID: i.ChainID, ExpectedNetwork: i.Network}, i.ArticleURL, os.Getenv(i.MailSourceTokenEnv)))
		mux.Handle("/", c.hostedIngress(api.HandlerWithMetrics(r.metrics), origin))
		r.handler = h.wrap(mux, c.mode)
	default:
		return r, errors.New("unknown runtime mode")
	}
	return r, nil
}

// rssOperationalHealth keeps a scheduled backoff or stale source visible
// even when PollDue has no work to perform.
func rssOperationalHealth(states []reefer.FeedSourceHealth) error {
	for _, state := range states {
		if state.Enabled && state.State != "fresh" {
			return errors.New("enabled news source requires operational attention")
		}
	}
	return nil
}

func run(ctx context.Context, c runtimeConfig) error {
	r, err := composeRuntime(ctx, c, nil)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", c.addr)
	if err != nil {
		return err
	}
	return serveRuntime(ctx, listener, c.mode, r)
}

// Keep the main executable's exit path in one place.
func exitOnError(err error) {
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
