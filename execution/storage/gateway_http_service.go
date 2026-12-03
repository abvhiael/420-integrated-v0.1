package storage

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	GatewayHeaderAccessMode = "X-420-Access-Mode"
	GatewayHeaderSubject    = "X-420-Subject"
	GatewayHeaderSessionID  = "X-420-Session-ID"
	GatewayHeaderCapability = "X-420-Capability"
	GatewayHeaderTier       = "X-420-Gateway-Tier"
	GatewayHeaderProviderID = "X-420-Provider-ID"
	GatewayHeaderNodeID     = "X-420-Node-ID"
)

type GatewayHTTPHandler struct {
	Router GatewayRouter
}

func (h GatewayHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Vary", "X-420-Access-Mode, X-420-Subject, X-420-Session-ID, X-420-Capability, Authorization")
	if r.URL.Path != "/v1/gateway" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	req, err := gatewayRequestFromHTTP(r)
	if err != nil {
		http.Error(w, "invalid gateway request", http.StatusBadRequest)
		return
	}
	result, err := h.Router.Route(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, ErrGatewayUnauthorized):
			http.Error(w, "gateway access unauthorized", http.StatusForbidden)
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			http.Error(w, "gateway request canceled", http.StatusGatewayTimeout)
		default:
			http.Error(w, "gateway object unavailable", http.StatusBadGateway)
		}
		return
	}

	etag := gatewayETag(req)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("ETag", etag)
	w.Header().Set(GatewayHeaderTier, result.Tier)
	if result.ProviderID != "" {
		w.Header().Set(GatewayHeaderProviderID, result.ProviderID)
	}
	if result.NodeID != "" {
		w.Header().Set(GatewayHeaderNodeID, result.NodeID)
	}

	if gatewayETagMatches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	payload := result.Payload
	status := http.StatusOK
	if rangeHeader := strings.TrimSpace(r.Header.Get("Range")); rangeHeader != "" {
		start, end, ok := gatewayByteRange(rangeHeader, int64(len(payload)))
		if !ok {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", len(payload)))
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(payload)))
		payload = payload[start : end+1]
		status = http.StatusPartialContent
	}

	w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
	w.WriteHeader(status)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(payload)
}

func gatewayETag(req GatewayRequest) string {
	canonical, _ := CanonicalCacheKey(req.CacheKey)
	sum := sha256.Sum256([]byte(canonical + "\n" + req.CommitmentID))
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

func gatewayETagMatches(header, etag string) bool {
	header = strings.TrimSpace(header)
	if header == "" {
		return false
	}
	for _, candidate := range strings.Split(header, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "*" || candidate == etag || strings.TrimPrefix(candidate, "W/") == etag {
			return true
		}
	}
	return false
}

func gatewayByteRange(header string, size int64) (int64, int64, bool) {
	if size <= 0 || !strings.HasPrefix(header, "bytes=") {
		return 0, 0, false
	}
	spec := strings.TrimSpace(strings.TrimPrefix(header, "bytes="))
	if spec == "" || strings.Contains(spec, ",") {
		return 0, 0, false
	}
	parts := strings.SplitN(spec, "-", 2)
	if len(parts) != 2 {
		return 0, 0, false
	}
	left, right := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	if left == "" {
		suffix, err := strconv.ParseInt(right, 10, 64)
		if err != nil || suffix <= 0 {
			return 0, 0, false
		}
		if suffix > size {
			suffix = size
		}
		return size - suffix, size - 1, true
	}
	start, err := strconv.ParseInt(left, 10, 64)
	if err != nil || start < 0 || start >= size {
		return 0, 0, false
	}
	if right == "" {
		return start, size - 1, true
	}
	end, err := strconv.ParseInt(right, 10, 64)
	if err != nil || end < start {
		return 0, 0, false
	}
	if end >= size {
		end = size - 1
	}
	return start, end, true
}

func gatewayRequestFromHTTP(r *http.Request) (GatewayRequest, error) {
	q := r.URL.Query()
	shardIndex, err := strconv.ParseUint(strings.TrimSpace(q.Get("shard_index")), 10, 32)
	if err != nil {
		return GatewayRequest{}, ErrGatewayRoute
	}
	sizeBytes, err := strconv.ParseUint(strings.TrimSpace(q.Get("size_bytes")), 10, 64)
	if err != nil {
		return GatewayRequest{}, ErrGatewayRoute
	}
	mode := GatewayAccessMode(strings.ToLower(strings.TrimSpace(r.Header.Get(GatewayHeaderAccessMode))))
	if mode == "" {
		mode = GatewayAccessPublic
	}
	req := GatewayRequest{
		CacheKey: CacheKey{
			ObjectID: strings.TrimSpace(q.Get("object_id")),
			ManifestID: strings.TrimSpace(q.Get("manifest_id")),
			ShardIndex: uint32(shardIndex),
			ShardRoot: strings.TrimSpace(q.Get("shard_root")),
			SizeBytes: sizeBytes,
		},
		CommitmentID: strings.TrimSpace(q.Get("commitment_id")),
		Access: GatewayAccess{
			Mode: mode,
			Subject: strings.TrimSpace(r.Header.Get(GatewayHeaderSubject)),
			SessionID: strings.TrimSpace(r.Header.Get(GatewayHeaderSessionID)),
			Capability: strings.TrimSpace(r.Header.Get(GatewayHeaderCapability)),
		},
	}
	if _, err := CanonicalCacheKey(req.CacheKey); err != nil || req.CommitmentID == "" {
		return GatewayRequest{}, ErrGatewayRoute
	}
	return req, nil
}

type GatewayHTTPPolicy struct {
	MaxConcurrentRequests uint32
	RateLimitRequests      uint32
	RateLimitWindow        time.Duration
}

type GatewayHTTPTransportPolicy struct {
	TLSCertFile  string
	TLSKeyFile   string
	AllowedHosts []string
}

type gatewayRateEntry struct {
	windowStart time.Time
	requests    uint32
}

const gatewayMaxRateClients = 4096

type gatewayAbuseGuard struct {
	sem     chan struct{}
	rate    uint32
	window  time.Duration
	mu      sync.Mutex
	clients map[string]gatewayRateEntry
	nextSweep time.Time
}

func newGatewayAbuseGuard(policy GatewayHTTPPolicy) (*gatewayAbuseGuard, error) {
	if policy.MaxConcurrentRequests == 0 || policy.RateLimitRequests == 0 || policy.RateLimitWindow <= 0 {
		return nil, fmt.Errorf("%w: invalid gateway abuse policy", ErrGatewayRoute)
	}
	return &gatewayAbuseGuard{
		sem: make(chan struct{}, policy.MaxConcurrentRequests),
		rate: policy.RateLimitRequests,
		window: policy.RateLimitWindow,
		clients: make(map[string]gatewayRateEntry),
	}, nil
}

func (g *gatewayAbuseGuard) allowClient(remoteAddr string, now time.Time) (bool, time.Duration) {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil || strings.TrimSpace(host) == "" {
		host = strings.TrimSpace(remoteAddr)
	}
	if host == "" {
		host = "unknown"
	}
	now = now.UTC()
	g.mu.Lock()
	defer g.mu.Unlock()
	if !now.Before(g.nextSweep) {
		for key, entry := range g.clients {
			if now.Sub(entry.windowStart) >= g.window { delete(g.clients, key) }
		}
		g.nextSweep = now.Add(g.window)
	}
	entry, exists := g.clients[host]
	if !exists && len(g.clients) >= gatewayMaxRateClients {
		return false, g.window
	}
	if entry.windowStart.IsZero() || now.Sub(entry.windowStart) >= g.window {
		g.clients[host] = gatewayRateEntry{windowStart: now, requests: 1}
		return true, 0
	}
	if entry.requests >= g.rate {
		return false, g.window - now.Sub(entry.windowStart)
	}
	entry.requests++
	g.clients[host] = entry
	return true, 0
}

func (g *gatewayAbuseGuard) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowed, retryAfter := g.allowClient(r.RemoteAddr, time.Now())
		if !allowed {
			seconds := int64(retryAfter.Round(time.Second) / time.Second)
			if seconds < 1 {
				seconds = 1
			}
			w.Header().Set("Retry-After", strconv.FormatInt(seconds, 10))
			http.Error(w, "gateway rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		select {
		case g.sem <- struct{}{}:
			defer func() { <-g.sem }()
			next.ServeHTTP(w, r)
		default:
			w.Header().Set("Retry-After", "1")
			http.Error(w, "gateway concurrency limit exceeded", http.StatusTooManyRequests)
		}
	})
}

func gatewayListenIsLoopback(listenAddr string) bool {
	host, _, err := net.SplitHostPort(strings.TrimSpace(listenAddr))
	if err != nil {
		return false
	}
	host = strings.TrimSpace(strings.Trim(host, "[]"))
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func normalizeGatewayHost(host string) string {
	host = strings.TrimSpace(strings.ToLower(host))
	if parsed, _, err := net.SplitHostPort(host); err == nil {
		host = parsed
	}
	return strings.Trim(strings.TrimSpace(host), "[]")
}

func validateGatewayAllowedHosts(hosts []string) (map[string]struct{}, error) {
	allowed := make(map[string]struct{}, len(hosts))
	for _, raw := range hosts {
		raw = strings.TrimSpace(raw)
		if raw == "" || strings.Contains(raw, "://") || strings.ContainsAny(raw, "/\\* \t\r\n") {
			return nil, fmt.Errorf("%w: invalid gateway allowed host", ErrGatewayRoute)
		}
		host := normalizeGatewayHost(raw)
		if host == "" || strings.ContainsAny(host, "/\\* \t\r\n") {
			return nil, fmt.Errorf("%w: invalid gateway allowed host", ErrGatewayRoute)
		}
		allowed[host] = struct{}{}
	}
	return allowed, nil
}

func gatewayHostGuard(allowed map[string]struct{}, next http.Handler) http.Handler {
	if len(allowed) == 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := allowed[normalizeGatewayHost(r.Host)]; !ok {
			http.Error(w, "gateway host not allowed", http.StatusMisdirectedRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type GatewayHTTPService struct {
	server    *http.Server
	ln        net.Listener
	tlsConfig *tls.Config
}

func NewGatewayHTTPService(listenAddr string, handler GatewayHTTPHandler) (*GatewayHTTPService, error) {
	return NewGatewayHTTPServiceWithTransport(listenAddr, handler, GatewayHTTPPolicy{
		MaxConcurrentRequests: 128,
		RateLimitRequests:     240,
		RateLimitWindow:       time.Minute,
	}, GatewayHTTPTransportPolicy{})
}

func NewGatewayHTTPServiceWithPolicy(listenAddr string, handler GatewayHTTPHandler, policy GatewayHTTPPolicy) (*GatewayHTTPService, error) {
	return NewGatewayHTTPServiceWithTransport(listenAddr, handler, policy, GatewayHTTPTransportPolicy{})
}

func NewGatewayHTTPServiceWithTransport(listenAddr string, handler GatewayHTTPHandler, policy GatewayHTTPPolicy, transport GatewayHTTPTransportPolicy) (*GatewayHTTPService, error) {
	listenAddr = strings.TrimSpace(listenAddr)
	if listenAddr == "" {
		return nil, fmt.Errorf("%w: empty gateway listen address", ErrGatewayRoute)
	}
	guard, err := newGatewayAbuseGuard(policy)
	if err != nil {
		return nil, err
	}
	allowed, err := validateGatewayAllowedHosts(transport.AllowedHosts)
	if err != nil {
		return nil, err
	}
	certFile := strings.TrimSpace(transport.TLSCertFile)
	keyFile := strings.TrimSpace(transport.TLSKeyFile)
	if (certFile == "") != (keyFile == "") {
		return nil, fmt.Errorf("%w: gateway TLS certificate and key must be configured together", ErrGatewayRoute)
	}
	publicBind := !gatewayListenIsLoopback(listenAddr)
	if publicBind && (certFile == "" || len(allowed) == 0) {
		return nil, fmt.Errorf("%w: non-loopback gateway requires TLS and allowed hosts", ErrGatewayRoute)
	}
	var tlsConfig *tls.Config
	if certFile != "" {
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			return nil, fmt.Errorf("%w: gateway TLS: %v", ErrGatewayRoute, err)
		}
		tlsConfig = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
	}
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return nil, err
	}
	wrapped := gatewayHostGuard(allowed, guard.wrap(handler))
	return &GatewayHTTPService{
		server: &http.Server{
			Handler:           wrapped,
			ReadHeaderTimeout: 5 * time.Second,
			IdleTimeout:       30 * time.Second,
		},
		ln:        ln,
		tlsConfig: tlsConfig,
	}, nil
}

func (s *GatewayHTTPService) Addr() net.Addr {
	if s == nil || s.ln == nil {
		return nil
	}
	return s.ln.Addr()
}

func (s *GatewayHTTPService) Run(ctx context.Context) error {
	if s == nil || s.server == nil || s.ln == nil {
		return ErrGatewayRoute
	}
	errCh := make(chan error, 1)
	go func() {
		ln := s.ln
		if s.tlsConfig != nil {
			ln = tls.NewListener(ln, s.tlsConfig.Clone())
		}
		errCh <- s.server.Serve(ln)
	}()
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.server.Shutdown(shutdownCtx); err != nil {
			_ = s.server.Close()
			return err
		}
		err := <-errCh
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
