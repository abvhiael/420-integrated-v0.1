package main

import (
 "github.com/420integrated/420-integrated/internal/hzprojection"
 "github.com/420integrated/420-integrated/internal/smokeprojection"
 "github.com/420integrated/420-integrated/internal/shutterprojection"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/420integrated/420-integrated/analytics/cloudflare"
	"github.com/420integrated/420-integrated/analytics/httpapi"
	"github.com/420integrated/420-integrated/analytics/indexerclient"
	analyticsruntime "github.com/420integrated/420-integrated/analytics/runtime"
)

var releaseSHA string

type config struct {
	GenesisHash     string
	ListenAddr      string
	IndexerURL      string
	RequiredChainID uint64
	StaleAfter      time.Duration
	IndexerTimeout  time.Duration
	RefreshInterval time.Duration
	ShutdownTimeout time.Duration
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
	server, service, err := newHTTPServer(cfg)
	if err != nil {
		fatal(err)
	}

	encoded, _ := json.Marshal(startup{
		Service: "420Analytics", Phase: "ANALYTICS-8", Runtime: analyticsruntime.RuntimeVersion,
		ListenAddr: cfg.ListenAddr, IndexerConfigured: cfg.IndexerURL != "", RequiredChainID: cfg.RequiredChainID,
		CanonicalAuthority: false, DirectRPC: false, ConsumerQualification: "QUALIFIED_INDEXER_API_CONSUMER",
	})
	fmt.Println(string(encoded))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go service.RunRefreshLoop(ctx, cfg.RefreshInterval)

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
			fatal(fmt.Errorf("shutdown 420Analytics: %w", err))
		}
		if err := <-errCh; err != nil {
			fatal(err)
		}
	}
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		ListenAddr: ":8424", RequiredChainID: 420, StaleAfter: 2 * time.Minute,
		IndexerTimeout: 10 * time.Second, RefreshInterval: 15 * time.Second, ShutdownTimeout: 10 * time.Second,
	}
	cfg.GenesisHash = strings.ToLower(strings.TrimSpace(getenv("ANALYTICS_GENESIS_HASH")))
	if (releaseSHA != "" || cfg.GenesisHash != "") && !indexerclient.ValidHash(cfg.GenesisHash) {
		return config{}, errors.New("release requires a valid ANALYTICS_GENESIS_HASH")
	}
	cfg.IndexerURL = strings.TrimSpace(getenv("ANALYTICS_INDEXER_URL"))
	if cfg.IndexerURL == "" {
		return config{}, errors.New("ANALYTICS_INDEXER_URL is required")
	}
	if value := strings.TrimSpace(getenv("ANALYTICS_LISTEN_ADDR")); value != "" {
		cfg.ListenAddr = value
	}
	if value := strings.TrimSpace(getenv("ANALYTICS_CHAIN_ID")); value != "" {
		parsed, err := strconv.ParseUint(value, 10, 64)
		if err != nil || parsed == 0 {
			return config{}, errors.New("ANALYTICS_CHAIN_ID must be a non-zero uint64")
		}
		cfg.RequiredChainID = parsed
	}
	var err error
	if cfg.StaleAfter, err = envDuration(getenv, "ANALYTICS_STALE_AFTER", cfg.StaleAfter); err != nil {
		return config{}, err
	}
	if cfg.IndexerTimeout, err = envDuration(getenv, "ANALYTICS_INDEXER_TIMEOUT", cfg.IndexerTimeout); err != nil {
		return config{}, err
	}
	if cfg.RefreshInterval, err = envDuration(getenv, "ANALYTICS_REFRESH_INTERVAL", cfg.RefreshInterval); err != nil {
		return config{}, err
	}
	if cfg.ShutdownTimeout, err = envDuration(getenv, "ANALYTICS_SHUTDOWN_TIMEOUT", cfg.ShutdownTimeout); err != nil {
		return config{}, err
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

func newHTTPServer(cfg config) (*http.Server, *analyticsruntime.Service, error) {
	client, err := indexerclient.New(cfg.IndexerURL, cfg.RequiredChainID, cfg.IndexerTimeout, cfg.StaleAfter)
	if err != nil {
		return nil, nil, err
	}
	catalog := analyticsruntime.NewCatalog()
	service, err := analyticsruntime.New(client, catalog, cfg.StaleAfter)
	if err != nil {
		return nil, nil, err
	}
	service.BindGenesis(cfg.GenesisHash)
	api, err := httpapi.NewWithRateLimiter(catalog, &httpapi.ProductionLimiter{})
	if err != nil {
		return nil, nil, err
	}
	mux := http.NewServeMux()
 mux.Handle("GET /v1/applications/420hz/aggregate",hzprojection.ConsumerHandler(cfg.IndexerURL,"analytics",cfg.RequiredChainID))
 smokeSource,_:=smokeprojection.New(os.Getenv("SMOKE_SIGNALS_SOURCE_ORIGIN"),smokeprojection.ScopeAnalytics,os.Getenv("SMOKE_SIGNALS_SOURCE_CREDENTIAL"),nil)
 mux.Handle("/v1/applications/smoke-signals/aggregate",smokeSource.Handler())
 shutterSource,_:=shutterprojection.New(os.Getenv("SHUTTERBUD_SOURCE_ORIGIN"),shutterprojection.ScopeAnalytics,os.Getenv("SHUTTERBUD_SOURCE_CREDENTIAL"),nil)
 mux.Handle("/v1/applications/shutterbud/aggregate",shutterSource.Handler())
	indexerID := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.TrimRight(cfg.IndexerURL, "/"))))
	routes := api.Handler()
	apiHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-420Analytics-Release", releaseSHA)
		w.Header().Set("X-420Analytics-Indexer", indexerID)
		routes.ServeHTTP(w, r)
	})
	mux.Handle("GET /v1/", apiHandler)
	mux.Handle("GET /health", apiHandler)
	mux.Handle("GET /ready", apiHandler)
	mux.HandleFunc("GET /dashboard", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/", http.StatusTemporaryRedirect) })
	mux.Handle("GET /", cloudflare.Handler())
	return &http.Server{
		Addr: cfg.ListenAddr, Handler: mux,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}, service, nil
}

func fatal(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
