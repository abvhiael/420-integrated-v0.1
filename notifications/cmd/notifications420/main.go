package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"github.com/420integrated/420-integrated/doobtube/authgateway"
	"github.com/420integrated/420-integrated/internal/hzprojection"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/420integrated/420-integrated/notifications/grownotice"
	notifyruntime "github.com/420integrated/420-integrated/notifications/runtime"
)

func main() {
	cfg := notifyruntime.Config{
		ChainID:        mustUint64("NOTIFICATIONS_CHAIN_ID"),
		IndexerURL:     mustEnv("NOTIFICATIONS_INDEXER_URL"),
		ListenAddr:     envOr("NOTIFICATIONS_LISTEN_ADDR", ":8421"),
		RequestTimeout: durationOr("NOTIFICATIONS_REQUEST_TIMEOUT", 5*time.Second),
	}
	probe, err := notifyruntime.NewHTTPIndexerProbe(cfg.IndexerURL, cfg.RequestTimeout)
	if err != nil {
		log.Fatal(err)
	}
	service, err := notifyruntime.NewService(cfg, probe)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.RequestTimeout)
	defer cancel()
	if err := service.Qualify(ctx); err != nil {
		log.Fatalf("notifications startup qualification failed: %v", err)
	}
	// Fail closed on partially supplied service-to-service authorization.
	keys := []string{"NOTIFICATIONS_DELIVERY_STORE", "NOTIFICATIONS_DELIVERY_API_TOKEN",
		"NOTIFICATIONS_DELIVERY_TENANT", "NOTIFICATIONS_DELIVERY_AUTHORITY_URL",
		"NOTIFICATIONS_DELIVERY_AUTHORITY_TOKEN"}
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
		tenant := os.Getenv("NOTIFICATIONS_DELIVERY_TENANT")
		serviceID := "bet-worker"
		switch tenant {
		case "420bet":
		case "420commerce":
			serviceID = "commerce-worker"
		default:
			log.Fatal("unsupported delivery tenant")
		}
		principal := notifyruntime.DeliveryPrincipal{ServiceID: serviceID, Tenant: tenant}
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
		api, e := notifyruntime.NewDeliveryAPI(store, auth, authority.Consent, authority.Provenance)
		if e != nil {
			log.Fatal(e)
		}
		if e = service.ConfigureDeliveryAPI(api); e != nil {
			log.Fatal(e)
		}
		log.Print("private Notifications delivery API enabled with approved external authority")
	}
	dtKeys := []string{"NOTIFICATIONS_DOOBTUBE_ROOT", "NOTIFICATIONS_DOOBTUBE_NETWORK", "NOTIFICATIONS_DOOBTUBE_INTROSPECTION_URL", "NOTIFICATIONS_DOOBTUBE_INTROSPECTION_SECRET_HEX", "NOTIFICATIONS_DOOBTUBE_MEDIA_ORIGIN"}
	dtPresent := 0
	for _, k := range dtKeys {
		if os.Getenv(k) != "" {
			dtPresent++
		}
	}
	if dtPresent != 0 && dtPresent != len(dtKeys) {
		log.Fatal("partial DoobTube subscription configuration")
	}
	if dtPresent == len(dtKeys) {
		secret, e := hex.DecodeString(os.Getenv(dtKeys[3]))
		if e != nil {
			log.Fatal("invalid DoobTube introspection credential")
		}
		verifier, e := authgateway.NewRemoteVerifier(os.Getenv(dtKeys[2]), secret, nil)
		if e != nil {
			log.Fatal("invalid DoobTube issuer")
		}
		source, e := notifyruntime.NewDoobTubeMediaReader(os.Getenv(dtKeys[4]), cfg.ChainID, os.Getenv(dtKeys[1]), nil)
		if e != nil {
			log.Fatal("invalid DoobTube Media owner")
		}
		subs, e := notifyruntime.OpenCreatorSubscriptions(os.Getenv(dtKeys[0]), cfg.ChainID, os.Getenv(dtKeys[1]), verifier, source)
		if e != nil {
			log.Fatal("DoobTube subscription store unavailable")
		}
		defer subs.Close()
		if service.ConfigureDoobTubeSubscriptions(subs) != nil {
			log.Fatal("DoobTube subscription scope unavailable")
		}
	}
	if path := os.Getenv("NOTIFICATIONS_GROW_CONFIG"); path != "" {
		st, e := os.Lstat(path)
		if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > 65536 {
			log.Fatal("Grow notice config requires an owner-only regular file")
		}
		raw, e := os.ReadFile(path)
		var c grownotice.Config
		if e != nil || json.Unmarshal(raw, &c) != nil {
			log.Fatal("invalid Grow notice config")
		}
		h, e := grownotice.NewHandler(c, nil)
		if e != nil || service.ConfigureGrowNotice(h) != nil {
			log.Fatal("Grow notice configuration rejected")
		}
	}
	if path := os.Getenv("NOTIFICATIONS_LIFTD_CONFIG"); path != "" {
		st, e := os.Lstat(path)
		if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 {
			log.Fatal("LIFTd notice config requires an owner-only regular file")
		}
		raw, e := os.ReadFile(path)
		if e != nil || len(raw) > 65536 {
			log.Fatal("LIFTd notice config unavailable")
		}
		var c notifyruntime.LiftdNoticeConfig
		if json.Unmarshal(raw, &c) != nil {
			log.Fatal("invalid LIFTd notice config")
		}
		h, e := notifyruntime.NewLiftdNoticeHandler(c, nil)
		if e != nil {
			log.Fatal("invalid LIFTd notice configuration")
		}
		if service.ConfigureLiftdNotice(h) != nil {
			log.Fatal("LIFTd notice configuration rejected")
		}
	}
	if path := os.Getenv("NOTIFICATIONS_DOOBR_CONFIG"); path != "" {
		st, e := os.Lstat(path)
		if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > 65536 {
			log.Fatal("DOOBr notice config requires an owner-only regular file")
		}
		raw, e := os.ReadFile(path)
		if e != nil {
			log.Fatal("DOOBr notice config unavailable")
		}
		var c notifyruntime.DOOBrNoticeConfig
		if json.Unmarshal(raw, &c) != nil {
			log.Fatal("invalid DOOBr notice config")
		}
		h, e := notifyruntime.NewDOOBrNoticeHandler(c, nil)
		if e != nil {
			log.Fatal("invalid DOOBr notice configuration")
		}
		if service.ConfigureDOOBrNotice(h) != nil {
			log.Fatal("DOOBr notice configuration rejected")
		}
	}
	var devices *notifyruntime.SmokeDevices
	if path := os.Getenv("NOTIFICATIONS_SMOKESIGNALS_DEVICES_CONFIG"); path != "" {
		st, e := os.Lstat(path)
		if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > 65536 {
			log.Fatal("unsafe native device config")
		}
		raw, e := os.ReadFile(path)
		var cfg notifyruntime.SmokeDeviceConfig
		if e != nil || json.Unmarshal(raw, &cfg) != nil {
			log.Fatal("invalid native device config")
		}
		devices, e = notifyruntime.OpenSmokeDevices(cfg, nil)
		if e != nil {
			log.Fatal("native device registry unavailable")
		}
		defer devices.Close()
		if service.ConfigureSmokeSignalsDevices(devices) != nil {
			log.Fatal("native device route unavailable")
		}
	}
	if path := os.Getenv("NOTIFICATIONS_SHUTTERBUD_CONFIG"); path != "" {
		st, e := os.Lstat(path)
		if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > 65536 {
			log.Fatal("unsafe ShutterBud notice configuration")
		}
		raw, e := os.ReadFile(path)
		var c notifyruntime.ShutterBudNoticeConfig
		if e != nil || json.Unmarshal(raw, &c) != nil {
			log.Fatal("invalid ShutterBud notice configuration")
		}
		h, e := notifyruntime.NewShutterBudNoticeHandler(c, nil)
		if e != nil || service.ConfigureShutterBudNotice(h) != nil {
			log.Fatal("ShutterBud notice configuration rejected")
		}
	}
	if path := os.Getenv("NOTIFICATIONS_SMOKESIGNALS_CONFIG"); path != "" {
		st, e := os.Lstat(path)
		if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > 65536 {
			log.Fatal("SmokeSignals notice config requires owner-only regular file")
		}
		raw, e := os.ReadFile(path)
		if e != nil {
			log.Fatal("SmokeSignals notice config unavailable")
		}
		var c notifyruntime.SmokeNoticeConfig
		if json.Unmarshal(raw, &c) != nil {
			log.Fatal("invalid SmokeSignals notice config")
		}
		h, e := notifyruntime.NewSmokeNoticeHandlerWithDevices(c, nil, devices)
		if e != nil || service.ConfigureSmokeSignalsNotice(h) != nil {
			log.Fatal("SmokeSignals notice configuration rejected")
		}
	}
	rrKeys := []string{"NOTIFICATIONS_REEFER_ROOT", "NOTIFICATIONS_REEFER_NETWORK", "NOTIFICATIONS_REEFER_SOURCE_ORIGIN", "NOTIFICATIONS_REEFER_ARTICLE_BASE", "NOTIFICATIONS_REEFER_SOURCE_TOKEN", "NOTIFICATIONS_REEFER_PROVIDER_TOKEN"}
	rrPresent := 0
	for _, k := range rrKeys {
		if os.Getenv(k) != "" {
			rrPresent++
		}
	}
	if rrPresent != 0 && rrPresent != len(rrKeys) {
		log.Fatal("partial ReeferReview Notifications binding")
	}
	if rrPresent == len(rrKeys) {
		rr, e := notifyruntime.OpenReeferNotices(notifyruntime.ReeferNoticeConfig{Root: os.Getenv(rrKeys[0]), Network: os.Getenv(rrKeys[1]), SourceOrigin: os.Getenv(rrKeys[2]), ArticleBase: os.Getenv(rrKeys[3]), SourceToken: os.Getenv(rrKeys[4]), ProviderToken: os.Getenv(rrKeys[5]), Chain: cfg.ChainID}, nil)
		if e != nil {
			log.Fatal("ReeferReview notification store unavailable")
		}
		defer rr.Close()
		if service.ConfigureReeferNotices(rr) != nil {
			log.Fatal("ReeferReview notification scope unavailable")
		}
	}
	mux := http.NewServeMux()
	mux.Handle("/", service.Handler())
	if dsn := os.Getenv("HZ_PROJECTION_DATABASE_URL"); dsn != "" {
		c, e := hzprojection.ConfigFromEnv("notifications", cfg.ChainID, os.Getenv)
		if e != nil {
			log.Fatal("invalid HZ notification configuration")
		}
		key, e := hex.DecodeString(os.Getenv("HZ_PROJECTION_STORAGE_KEY"))
		if e != nil {
			log.Fatal("invalid HZ notification storage key")
		}
		store, e := hzprojection.Open(ctx, dsn, c, key)
		if e != nil {
			log.Fatal("HZ notification store unavailable")
		}
		defer store.Close()
		source, e := hzprojection.Fetch(os.Getenv("HZ_PROJECTION_SOURCE_ORIGIN"), "/internal/420hz/projection/notifications", os.Getenv("HZ_PROJECTION_SOURCE_CREDENTIAL"))
		if e != nil {
			log.Fatal("invalid HZ notification source")
		}
		mux.Handle("/internal/420hz/", store.Handler(hzprojection.HTTPCheckpoint(cfg.IndexerURL, cfg.ChainID, os.Getenv("HZ_PROJECTION_GENESIS_HASH")), source))
	}
	server := &http.Server{Addr: cfg.ListenAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("420Notifications listening on %s", cfg.ListenAddr)
	// Graceful stop releases the exclusive delivery writer lock and avoids
	// abandoning active receipt files during supervised container shutdown.
	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-stopCtx.Done()
		shutdownCtx, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		_ = server.Shutdown(shutdownCtx)
	}()
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("420Notifications server failed: %v", err)
		return
	}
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
