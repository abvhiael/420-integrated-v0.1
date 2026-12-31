package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/420integrated/420-integrated/internal/hzprojection"
	"github.com/420integrated/420-integrated/internal/shutterprojection"
	"github.com/420integrated/420-integrated/internal/smokeprojection"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/420integrated/420-integrated/location/doobrpresence"
	"github.com/420integrated/420-integrated/search/discovery"
	"github.com/420integrated/420-integrated/search/httpapi"
	"github.com/420integrated/420-integrated/search/indexerclient"
	"github.com/420integrated/420-integrated/search/qualification"
	"github.com/420integrated/420-integrated/search/reeferprojection"
	searchruntime "github.com/420integrated/420-integrated/search/runtime"
	searchweb "github.com/420integrated/420-integrated/search/web"
)

// releaseSHA is injected when building the release image.
var releaseSHA string

type config struct {
	ListenAddr                                                                             string
	IndexerURL                                                                             string
	RequiredChainID                                                                        uint64
	StaleAfter                                                                             time.Duration
	IndexerTimeout                                                                         time.Duration
	ShutdownTimeout                                                                        time.Duration
	PublicCommonsVisibility                                                                []string
	MediaOrigin                                                                            string
	MediaNetwork                                                                           string
	ReeferOrigin, ReeferSourceToken, ReeferProviderToken, ReeferArticleBase, ReeferNetwork string
}

type startup struct {
	Service               string `json:"service"`
	Phase                 string `json:"phase"`
	Runtime               string `json:"runtime"`
	ListenAddr            string `json:"listenAddr"`
	IndexerConfigured     bool   `json:"indexerConfigured"`
	RequiredChainID       uint64 `json:"requiredChainId"`
	CanonicalAuthority    bool   `json:"canonicalAuthority"`
	DirectRPC             bool   `json:"directRpc"`
	ConsumerQualification string `json:"consumerQualification"`
}

func main() {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		fatal(err)
	}
	server, err := newHTTPServer(cfg)
	if err != nil {
		fatal(err)
	}
	encoded, _ := json.Marshal(startup{
		Service: "420Search", Phase: "SEARCH-8", Runtime: searchruntime.RuntimeVersion,
		ListenAddr: cfg.ListenAddr, IndexerConfigured: cfg.IndexerURL != "", RequiredChainID: cfg.RequiredChainID,
		CanonicalAuthority: false, DirectRPC: false, ConsumerQualification: "QUALIFIED_INDEXER_API_CONSUMER",
	})
	fmt.Println(string(encoded))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()
	select {
	case err := <-errCh:
		if err != nil {
			fatal(err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			fatal(fmt.Errorf("shutdown 420Search: %w", err))
		}
		if err := <-errCh; err != nil {
			fatal(err)
		}
	}
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		ListenAddr: ":8421", RequiredChainID: 420, StaleAfter: 2 * time.Minute,
		IndexerTimeout: 10 * time.Second, ShutdownTimeout: 10 * time.Second,
		PublicCommonsVisibility: []string{"public"},
	}
	cfg.IndexerURL = strings.TrimSpace(getenv("SEARCH_INDEXER_URL"))
	cfg.ReeferOrigin = getenv("SEARCH_REEFER_SOURCE_ORIGIN")
	cfg.ReeferSourceToken = getenv("SEARCH_REEFER_SOURCE_TOKEN")
	cfg.ReeferProviderToken = getenv("SEARCH_REEFER_PROVIDER_TOKEN")
	cfg.ReeferArticleBase = getenv("SEARCH_REEFER_ARTICLE_BASE")
	cfg.ReeferNetwork = getenv("SEARCH_REEFER_NETWORK")
	cfg.MediaOrigin = strings.TrimSpace(getenv("SEARCH_MEDIA_ORIGIN"))
	cfg.MediaNetwork = strings.TrimSpace(getenv("SEARCH_MEDIA_NETWORK"))
	if (cfg.MediaOrigin == "") != (cfg.MediaNetwork == "") {
		return config{}, errors.New("partial Media visibility configuration")
	}
	if cfg.IndexerURL == "" {
		return config{}, errors.New("SEARCH_INDEXER_URL is required")
	}
	if value := strings.TrimSpace(getenv("SEARCH_LISTEN_ADDR")); value != "" {
		cfg.ListenAddr = value
	}
	if value := strings.TrimSpace(getenv("SEARCH_CHAIN_ID")); value != "" {
		parsed, err := strconv.ParseUint(value, 10, 64)
		if err != nil || parsed == 0 {
			return config{}, errors.New("SEARCH_CHAIN_ID must be a non-zero uint64")
		}
		cfg.RequiredChainID = parsed
	}
	var err error
	if cfg.StaleAfter, err = envDuration(getenv, "SEARCH_STALE_AFTER", cfg.StaleAfter); err != nil {
		return config{}, err
	}
	if cfg.IndexerTimeout, err = envDuration(getenv, "SEARCH_INDEXER_TIMEOUT", cfg.IndexerTimeout); err != nil {
		return config{}, err
	}
	if cfg.ShutdownTimeout, err = envDuration(getenv, "SEARCH_SHUTDOWN_TIMEOUT", cfg.ShutdownTimeout); err != nil {
		return config{}, err
	}
	if value := strings.TrimSpace(getenv("SEARCH_PUBLIC_COMMONS_VISIBILITY")); value != "" {
		cfg.PublicCommonsVisibility = splitCSV(value)
		if err := discovery.ValidatePublicCommonsVisibility(cfg.PublicCommonsVisibility); err != nil {
			return config{}, err
		}
	}
	return cfg, nil
}

func envDuration(getenv func(string) string, key string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration", key)
	}
	return parsed, nil
}

func splitCSV(value string) []string {
	seen := map[string]struct{}{}
	out := []string{}
	for _, token := range strings.Split(value, ",") {
		token = strings.ToLower(strings.TrimSpace(token))
		if token == "" {
			continue
		}
		if _, ok := seen[token]; ok {
			continue
		}
		seen[token] = struct{}{}
		out = append(out, token)
	}
	return out
}

func newHTTPServer(cfg config) (*http.Server, error) {
	client, err := indexerclient.New(cfg.IndexerURL, cfg.RequiredChainID, cfg.IndexerTimeout, cfg.StaleAfter)
	if err != nil {
		return nil, err
	}
	service, err := searchruntime.New(client, cfg.PublicCommonsVisibility)
	if err != nil {
		return nil, err
	}
	if cfg.MediaOrigin != "" {
		v, e := searchruntime.NewMediaVisibility(cfg.MediaOrigin, cfg.MediaNetwork, cfg.RequiredChainID, nil)
		if e != nil {
			return nil, e
		}
		if e = service.ConfigureMediaVisibility(v); e != nil {
			return nil, e
		}
	}
	api, err := httpapi.New(service)
	if err != nil {
		return nil, err
	}
	indexerIdentity := qualification.IndexerIdentity(cfg.IndexerURL)
	mux := http.NewServeMux()
	var rr *reeferprojection.Consumer
	if cfg.ReeferOrigin != "" || cfg.ReeferSourceToken != "" || cfg.ReeferProviderToken != "" || cfg.ReeferArticleBase != "" || cfg.ReeferNetwork != "" {
		rr, err = reeferprojection.New(cfg.ReeferOrigin, cfg.ReeferSourceToken, cfg.ReeferProviderToken, cfg.ReeferArticleBase, cfg.ReeferNetwork, cfg.RequiredChainID, client, nil)
		if err != nil {
			return nil, err
		}
	}
	mux.Handle(reeferprojection.DiscoveryPath, rr.Handler())
	mux.Handle(reeferprojection.ProviderPath, rr.Handler())
	mux.Handle("GET /v1/discovery/420hz", hzprojection.ConsumerHandler(cfg.IndexerURL, "search", cfg.RequiredChainID))
	smokeSource, _ := smokeprojection.New(os.Getenv("SMOKE_SIGNALS_SOURCE_ORIGIN"), smokeprojection.ScopeSearch, os.Getenv("SMOKE_SIGNALS_SOURCE_CREDENTIAL"), nil)
	mux.Handle("/v1/discovery/smoke-signals", smokeSource.Handler())
	shutterSource, _ := shutterprojection.New(os.Getenv("SHUTTERBUD_SOURCE_ORIGIN"), shutterprojection.ScopeSearch, os.Getenv("SHUTTERBUD_SOURCE_CREDENTIAL"), nil)
	mux.Handle("/v1/discovery/shutterbud", shutterSource.Handler())
	regional, _ := doobrpresence.FromEnv(os.Getenv) // missing or invalid configuration fails closed on the regional route
	mux.Handle("/v1/discovery/doobr/", discovery.NewDOOBrIndex(regional))
	mux.Handle("/v1/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if qualification.IsDigest(releaseSHA, 20) {
			w.Header().Set(qualification.ReleaseHeader, releaseSHA)
			w.Header().Set(qualification.IndexerHeader, indexerIdentity)
		}
		api.ServeHTTP(w, r)
	}))
	mux.Handle("/", searchweb.Handler())
	return &http.Server{
		Addr: cfg.ListenAddr, Handler: mux,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}, nil
}

func fatal(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
