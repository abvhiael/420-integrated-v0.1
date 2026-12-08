package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	appregistry "github.com/420integrated/420-integrated/appstore/registry"
	appwallet "github.com/420integrated/420-integrated/appstore/wallet"
	"github.com/420integrated/420-integrated/indexer/model"
	indexerrpc "github.com/420integrated/420-integrated/indexer/rpc"
	notifyruntime "github.com/420integrated/420-integrated/notifications/runtime"
)

func main() {
	cfg := notifyruntime.Config{
		ChainID:        mustUint64("NOTIFICATIONS_CHAIN_ID"),
		IndexerURL:     mustEnv("NOTIFICATIONS_INDEXER_URL"),
		ListenAddr:     envOr("NOTIFICATIONS_LISTEN_ADDR", ":8421"),
		RequestTimeout: durationOr("NOTIFICATIONS_REQUEST_TIMEOUT", 5*time.Second),
	}
	rpcURL := mustEnv("NOTIFICATIONS_RPC_URL")
	if err := transportURL(cfg.IndexerURL); err != nil {
		log.Fatal(err)
	}
	if err := transportURL(rpcURL); err != nil {
		log.Fatal(err)
	}
	var pin model.RegistryCheckpoint
	raw, err := os.ReadFile(mustEnv("NOTIFICATIONS_RELEASE_BINDING"))
	if err != nil {
		log.Fatal(err)
	}
	if err = json.Unmarshal(raw, &pin); err != nil || !pin.Valid() || pin.ChainID != cfg.ChainID {
		log.Fatal("invalid Notifications Registry release binding")
	}
	rpcClient := indexerrpc.NewClient(rpcURL, cfg.RequestTimeout)
	bound, err := appregistry.NewBoundIndexerSource(cfg.IndexerURL, pin.RegistryBinding, rpcClient, cfg.RequestTimeout)
	if err != nil {
		log.Fatal(err)
	}
	source, err := notifyruntime.BindFinalizedSource(bound, rpcClient)
	if err != nil {
		log.Fatal(err)
	}
	walletPolicy, err := appwallet.LoadLaunchPolicy(os.Getenv("NOTIFICATIONS_WALLET_LAUNCH_POLICY"),
		os.Getenv("NOTIFICATIONS_WALLET_RECEIVER_URL"), cfg.ChainID)
	if err != nil {
		log.Fatal(err)
	}
	inboxStore, err := notifyruntime.OpenInboxStore(mustEnv("NOTIFICATIONS_INBOX_STORE"), pin)
	if err != nil {
		log.Fatal(err)
	}
	defer inboxStore.Close()
	inbox, err := notifyruntime.OpenInbox(inboxStore, source, pin, mustEnv("NOTIFICATIONS_OWNER_CREDENTIALS"), walletPolicy)
	if err != nil {
		log.Fatal(err)
	}
	service, err := notifyruntime.NewInboxService(cfg, inbox)
	if err != nil {
		log.Fatal(err)
	}
	// Fail closed on partially supplied service-to-service authorization.
	var dispatch func(context.Context) error
	keys := []string{"NOTIFICATIONS_DELIVERY_STORE", "NOTIFICATIONS_DELIVERY_API_TOKEN",
		"NOTIFICATIONS_DELIVERY_TENANT", "NOTIFICATIONS_DELIVERY_AUTHORITY_URL",
		"NOTIFICATIONS_DELIVERY_AUTHORITY_TOKEN", "NOTIFICATIONS_DELIVERY_PROVIDER_URL", "NOTIFICATIONS_DELIVERY_PROVIDER_TOKEN"}
	present := 0
	for _, key := range keys {
		if os.Getenv(key) != "" {
			present++
		}
	}
	if present != 0 && present != len(keys) {
		log.Fatal("partial native delivery configuration is forbidden")
	}
	if present == len(keys) {
		if os.Getenv("NOTIFICATIONS_DELIVERY_TENANT") != "420bet" {
			log.Fatal("unsupported delivery tenant")
		}
		principal := notifyruntime.DeliveryPrincipal{ServiceID: "bet-worker", Tenant: "420bet"}
		auth, e := notifyruntime.BearerServiceAuthenticator(os.Getenv("NOTIFICATIONS_DELIVERY_API_TOKEN"), principal)
		if e != nil {
			log.Fatal(e)
		}
		authority, e := notifyruntime.NewHTTPDeliveryAuthority(
			os.Getenv("NOTIFICATIONS_DELIVERY_AUTHORITY_URL"),
			os.Getenv("NOTIFICATIONS_DELIVERY_AUTHORITY_TOKEN"), nil)
		if e != nil {
			log.Fatal(e)
		}
		store, e := notifyruntime.OpenDeliveryStore(os.Getenv("NOTIFICATIONS_DELIVERY_STORE"))
		if e != nil {
			log.Fatal(e)
		}
		defer store.Close()
		provenance := func(ctx context.Context, request notifyruntime.DeliverySubmit) (bool, error) {
			if request.Event.ChainID != strconv.FormatUint(cfg.ChainID, 10) {
				return false, nil
			}
			return authority.Provenance(ctx, request)
		}
		api, e := notifyruntime.NewDeliveryAPI(store, auth, authority.Consent, provenance)
		if e != nil {
			log.Fatal(e)
		}
		if e = service.ConfigureDeliveryAPI(api); e != nil {
			log.Fatal(e)
		}
		send, e := notifyruntime.NewHTTPDeliverySender(os.Getenv("NOTIFICATIONS_DELIVERY_PROVIDER_URL"),
			os.Getenv("NOTIFICATIONS_DELIVERY_PROVIDER_TOKEN"), nil)
		if e != nil {
			log.Fatal(e)
		}
		if os.Getenv("NOTIFICATIONS_DELIVERY_PROVIDER_TOKEN") == os.Getenv("NOTIFICATIONS_DELIVERY_AUTHORITY_TOKEN") ||
			os.Getenv("NOTIFICATIONS_DELIVERY_PROVIDER_TOKEN") == os.Getenv("NOTIFICATIONS_DELIVERY_API_TOKEN") ||
			os.Getenv("NOTIFICATIONS_DELIVERY_AUTHORITY_TOKEN") == os.Getenv("NOTIFICATIONS_DELIVERY_API_TOKEN") {
			log.Fatal("private delivery credentials must be distinct")
		}
		dispatch = func(ctx context.Context) error {
			return api.DispatchOne(ctx, principal, send, service.Ready, time.Now())
		}
		log.Print("private Notifications delivery API and provider worker enabled")

	}
	server := &http.Server{
		Addr: cfg.ListenAddr, Handler: service.Handler(), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second,
	}
	listener, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		log.Fatal(err)
	}
	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pollDone := make(chan struct{})
	pollInterval := durationOr("NOTIFICATIONS_POLL_INTERVAL", 5*time.Second)
	go func() {
		defer close(pollDone)
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()
		for {
			ctx, cancel := context.WithTimeout(stopCtx, cfg.RequestTimeout)
			err := service.Qualify(ctx)
			cancel()
			if err != nil && stopCtx.Err() == nil {
				log.Print("Notifications Indexer qualification unavailable")
			}
			if err == nil && dispatch != nil {
				workerCtx, done := context.WithTimeout(stopCtx, 15*time.Second)
				if e := dispatch(workerCtx); e != nil && stopCtx.Err() == nil {
					log.Print("Notifications delivery worker unavailable")
				}
				done()
			}
			select {
			case <-stopCtx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	go func() {
		<-stopCtx.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			_ = server.Close()
		}
	}()
	log.Printf("420Notifications listening on %s", listener.Addr())
	err = server.Serve(listener)
	stop()
	<-pollDone
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func transportURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("invalid Notifications upstream URL")
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "https" && (u.Scheme != "http" || ip == nil || !ip.IsLoopback()) {
		return errors.New("Notifications upstream requires HTTPS or literal local loopback")
	}
	return nil
}

func mustEnv(name string) string {
	v := os.Getenv(name)
	if v == "" {
		log.Fatalf("%s is required", name)
	}
	return v
}

func mustUint64(name string) uint64 {
	v, err := strconv.ParseUint(mustEnv(name), 10, 64)
	if err != nil || v == 0 {
		log.Fatalf("%s must be a positive integer", name)
	}
	return v
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func durationOr(name string, fallback time.Duration) time.Duration {
	if v := os.Getenv(name); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			log.Fatalf("%s must be a positive duration", name)
		}
		return d
	}
	return fallback
}
