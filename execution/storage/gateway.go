package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	ErrGatewayRoute        = errors.New("gateway route failure")
	ErrGatewayUnauthorized = errors.New("gateway access unauthorized")
)

type GatewayAccessMode string

const (
	GatewayAccessPublic  GatewayAccessMode = "public"
	GatewayAccessPrivate GatewayAccessMode = "private"
	GatewayAccessRead    string            = "read"
)

type GatewayAccess struct {
	Mode       GatewayAccessMode
	Subject    string
	SessionID  string
	Capability string
}

type GatewayRequest struct {
	CacheKey     CacheKey
	CommitmentID string
	Access       GatewayAccess
}

type GatewayAccessAuthorizer interface {
	AuthorizeGatewayAccess(context.Context, GatewayAccess, GatewayRequest) error
}

// GatewayPublicAccessGuard is an optional fail-closed check invoked before
// public-mode routing. Dedicated private evidence Gateways implement it to
// prohibit an anonymous caller from bypassing private authorization simply
// by omitting the private access header. Existing public routers are unchanged.
type GatewayPublicAccessGuard interface {
	AuthorizeGatewayPublicRead(context.Context, GatewayRequest) error
}

type GatewaySource interface {
	FetchGatewayObject(context.Context, GatewayRequest) ([]byte, error)
}

type GatewayCapability string

const (
	GatewayCapabilityCache GatewayCapability = "cache"
	GatewayCapabilityStore GatewayCapability = "store"
)

type GatewayCandidate struct {
	ProviderID string
	NodeID     string
	Capability GatewayCapability
	Priority   uint32
	Active     bool
	Source     GatewaySource
}

type GatewayDiscovery interface {
	DiscoverGatewaySources(context.Context, GatewayRequest) ([]GatewayCandidate, error)
}

type GatewayAttempt struct {
	Tier       string
	Source     int
	ProviderID string
	NodeID     string
	Error      string
}

type GatewayResult struct {
	Payload    []byte
	Tier       string
	Source     int
	ProviderID string
	NodeID     string
	Attempts   []GatewayAttempt
}

type GatewayRouter struct {
	Cache      []GatewaySource
	Store      []GatewaySource
	Discovery  GatewayDiscovery
	Authorizer GatewayAccessAuthorizer
	// PrivateStore is a dedicated, non-public custody path. Private requests never enter shared cache or discovery.
	PrivateStore []GatewaySource
}

type gatewayRouteSource struct {
	Source     GatewaySource
	ProviderID string
	NodeID     string
}

func (g GatewayRouter) Route(ctx context.Context, req GatewayRequest) (GatewayResult, error) {
	if _, err := CanonicalCacheKey(req.CacheKey); err != nil || strings.TrimSpace(req.CommitmentID) == "" {
		return GatewayResult{}, ErrGatewayRoute
	}
	if err := g.authorize(ctx, req); err != nil {
		return GatewayResult{}, err
	}
	if ctx.Err() != nil {
		return GatewayResult{}, ErrGatewayRoute
	}
	if req.Access.Mode == GatewayAccessPrivate {
		for i, source := range g.PrivateStore {
			if ctx.Err() != nil { return GatewayResult{}, ctx.Err() }
			if source == nil { continue }
			payload, err := source.FetchGatewayObject(ctx, req)
			if err == nil && ctx.Err() == nil && verifyCachePayload(req.CacheKey, payload) == nil {
				// Recheck revocation/expiry after potentially slow upstream retrieval.
				if err := g.authorize(ctx, req); err != nil { return GatewayResult{}, err }
				return GatewayResult{Payload:payload,Tier:"store",Source:i},nil
			}
		}
		return GatewayResult{}, ErrGatewayRoute
	}
	attempts := make([]GatewayAttempt, 0, len(g.Cache)+len(g.Store))
	cacheSources := make([]gatewayRouteSource, 0, len(g.Cache))
	storeSources := make([]gatewayRouteSource, 0, len(g.Store))
	if g.Discovery != nil {
		candidates, err := g.Discovery.DiscoverGatewaySources(ctx, req)
		if err != nil {
			attempts = append(attempts, GatewayAttempt{Tier: "discovery", Source: -1, Error: err.Error()})
		} else {
			sort.SliceStable(candidates, func(i, j int) bool {
				left, right := candidates[i], candidates[j]
				if left.Capability != right.Capability {
					return gatewayCapabilityRank(left.Capability) < gatewayCapabilityRank(right.Capability)
				}
				if left.Priority != right.Priority {
					return left.Priority < right.Priority
				}
				if strings.ToLower(left.ProviderID) != strings.ToLower(right.ProviderID) {
					return strings.ToLower(left.ProviderID) < strings.ToLower(right.ProviderID)
				}
				return strings.ToLower(left.NodeID) < strings.ToLower(right.NodeID)
			})
			seen := make(map[string]struct{}, len(candidates))
			for _, candidate := range candidates {
				if !candidate.Active || candidate.Source == nil || strings.TrimSpace(candidate.ProviderID) == "" || strings.TrimSpace(candidate.NodeID) == "" {
					continue
				}
				if candidate.Capability != GatewayCapabilityCache && candidate.Capability != GatewayCapabilityStore {
					continue
				}
				key := strings.ToLower(string(candidate.Capability) + "\x00" + candidate.ProviderID + "\x00" + candidate.NodeID)
				if _, ok := seen[key]; ok {
					continue
				}
				seen[key] = struct{}{}
				routeSource := gatewayRouteSource{Source: candidate.Source, ProviderID: candidate.ProviderID, NodeID: candidate.NodeID}
				if candidate.Capability == GatewayCapabilityCache {
					cacheSources = append(cacheSources, routeSource)
				} else {
					storeSources = append(storeSources, routeSource)
				}
			}
		}
	}
	for _, source := range g.Cache {
		cacheSources = append(cacheSources, gatewayRouteSource{Source: source})
	}
	for _, source := range g.Store {
		storeSources = append(storeSources, gatewayRouteSource{Source: source})
	}
	try := func(tier string, sources []gatewayRouteSource) (GatewayResult, bool) {
		for i, source := range sources {
			if ctx.Err() != nil {
				return GatewayResult{}, false
			}
			if source.Source == nil {
				attempts = append(attempts, GatewayAttempt{Tier: tier, Source: i, ProviderID: source.ProviderID, NodeID: source.NodeID, Error: ErrGatewayRoute.Error()})
				continue
			}
			payload, err := source.Source.FetchGatewayObject(ctx, req)
			if err == nil && ctx.Err() != nil {
				err = ctx.Err()
			}
			if err == nil {
				err = verifyCachePayload(req.CacheKey, payload)
			}
			if err == nil {
				return GatewayResult{Payload: payload, Tier: tier, Source: i, ProviderID: source.ProviderID, NodeID: source.NodeID, Attempts: append([]GatewayAttempt(nil), attempts...)}, true
			}
			attempts = append(attempts, GatewayAttempt{Tier: tier, Source: i, ProviderID: source.ProviderID, NodeID: source.NodeID, Error: err.Error()})
			if ctx.Err() != nil {
				return GatewayResult{}, false
			}
		}
		return GatewayResult{}, false
	}
	if result, ok := try("cache", cacheSources); ok {
		return result, nil
	}
	if ctx.Err() != nil {
		return GatewayResult{Attempts: attempts}, ErrGatewayRoute
	}
	if result, ok := try("store", storeSources); ok {
		return result, nil
	}
	return GatewayResult{Attempts: attempts}, ErrGatewayRoute
}

func (g GatewayRouter) authorize(ctx context.Context, req GatewayRequest) error {
	access := req.Access
	mode := access.Mode
	if mode == "" {
		mode = GatewayAccessPublic
	}
	if mode == GatewayAccessPublic {
		if g.Authorizer != nil {
			if _, ok := g.Authorizer.(GatewayPublicAccessGuard); !ok { return ErrGatewayUnauthorized }
		}
		if guard, ok := g.Authorizer.(GatewayPublicAccessGuard); ok {
			if err := guard.AuthorizeGatewayPublicRead(ctx, req); err != nil {
				return fmt.Errorf("%w: public object policy denied", ErrGatewayUnauthorized)
			}
		}
		return nil
	}
	if mode != GatewayAccessPrivate {
		return ErrGatewayUnauthorized
	}
	access.Subject = strings.TrimSpace(access.Subject)
	access.SessionID = strings.TrimSpace(access.SessionID)
	access.Capability = strings.TrimSpace(strings.ToLower(access.Capability))
	if access.Subject == "" || access.SessionID == "" || access.Capability != GatewayAccessRead || g.Authorizer == nil {
		return ErrGatewayUnauthorized
	}
	if err := g.Authorizer.AuthorizeGatewayAccess(ctx, access, req); err != nil {
		return fmt.Errorf("%w: %v", ErrGatewayUnauthorized, err)
	}
	return nil
}

func gatewayCapabilityRank(capability GatewayCapability) int {
	switch capability {
	case GatewayCapabilityCache:
		return 0
	case GatewayCapabilityStore:
		return 1
	default:
		return 2
	}
}

type GatewayRetryPolicy struct {
	MaxAttempts    uint32
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
}

func (p GatewayRetryPolicy) normalized() GatewayRetryPolicy {
	if p.MaxAttempts == 0 {
		p.MaxAttempts = 1
	}
	if p.MaxAttempts > 1 {
		if p.InitialBackoff <= 0 {
			p.InitialBackoff = 100 * time.Millisecond
		}
		if p.MaxBackoff <= 0 {
			p.MaxBackoff = time.Second
		}
		if p.MaxBackoff < p.InitialBackoff {
			p.MaxBackoff = p.InitialBackoff
		}
	}
	return p
}

type HTTPGatewayCacheSource struct {
	BaseURL string
	Client  *http.Client
	Token   string
	Retry   GatewayRetryPolicy
}

func (s HTTPGatewayCacheSource) FetchGatewayObject(ctx context.Context, req GatewayRequest) ([]byte, error) {
	if req.Access.Mode == GatewayAccessPrivate { return nil, ErrGatewayUnauthorized }
	base := strings.TrimRight(strings.TrimSpace(s.BaseURL), "/")
	if base == "" {
		return nil, ErrGatewayRoute
	}
	q := url.Values{}
	q.Set("object_id", req.CacheKey.ObjectID)
	q.Set("manifest_id", req.CacheKey.ManifestID)
	q.Set("shard_index", strconv.FormatUint(uint64(req.CacheKey.ShardIndex), 10))
	q.Set("shard_root", req.CacheKey.ShardRoot)
	q.Set("size_bytes", strconv.FormatUint(req.CacheKey.SizeBytes, 10))
	return gatewayHTTPGetWithRetry(ctx, s.Client, base+"/v1/cache?"+q.Encode(), s.Token, req.CacheKey.SizeBytes, s.Retry)
}

type HTTPGatewayStoreSource struct {
	BaseURL string
	Client  *http.Client
	Token   string
	Retry   GatewayRetryPolicy
}

func (s HTTPGatewayStoreSource) FetchGatewayObject(ctx context.Context, req GatewayRequest) ([]byte, error) {
	base := strings.TrimRight(strings.TrimSpace(s.BaseURL), "/")
	commitment := strings.TrimSpace(req.CommitmentID)
	if base == "" || commitment == "" {
		return nil, ErrGatewayRoute
	}
	return gatewayHTTPGetWithRetry(ctx, s.Client, base+"/v1/shards/"+url.PathEscape(commitment), s.Token, req.CacheKey.SizeBytes, s.Retry)
}

func gatewayHTTPGet(ctx context.Context, client *http.Client, endpoint, token string, size uint64) ([]byte, error) {
	return gatewayHTTPGetWithRetry(ctx, client, endpoint, token, size, GatewayRetryPolicy{MaxAttempts: 1})
}

func gatewayHTTPGetWithRetry(ctx context.Context, client *http.Client, endpoint, token string, size uint64, policy GatewayRetryPolicy) ([]byte, error) {
	policy = policy.normalized()
	if err := ValidateResourceHTTPOrigin(strings.SplitN(endpoint, "?", 2)[0], token); err != nil { return nil, err }
	if size == 0 || size >= math.MaxInt64 { return nil, ErrGatewayRoute }
	client, err := resourceVerifiedClient(client)
	if err != nil { return nil, err }
	var lastErr error
	for attempt := uint32(1); attempt <= policy.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(token) != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := client.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			lastErr = err
		} else {
			if resp.StatusCode == http.StatusOK {
				payload, readErr := io.ReadAll(io.LimitReader(resp.Body, int64(size)+1))
				_ = resp.Body.Close()
				if readErr != nil {
					return nil, readErr
				}
				if uint64(len(payload)) != size {
					return nil, ErrCacheIntegrity
				}
				return payload, nil
			}
			status := resp.StatusCode
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			lastErr = fmt.Errorf("%w: upstream status %d", ErrGatewayRoute, status)
			if !gatewayRetryableHTTPStatus(status) {
				return nil, lastErr
			}
		}
		if attempt == policy.MaxAttempts {
			break
		}
		if err := waitGatewayRetry(ctx, gatewayRetryBackoff(policy, attempt)); err != nil {
			return nil, err
		}
	}
	if lastErr == nil {
		lastErr = ErrGatewayRoute
	}
	return nil, lastErr
}

func gatewayRetryableHTTPStatus(status int) bool {
	return status == http.StatusRequestTimeout || status == http.StatusTooEarly || status == http.StatusTooManyRequests || status >= 500
}

func gatewayRetryBackoff(policy GatewayRetryPolicy, failedAttempt uint32) time.Duration {
	backoff := policy.InitialBackoff
	for i := uint32(1); i < failedAttempt && backoff < policy.MaxBackoff; i++ {
		if backoff > policy.MaxBackoff/2 {
			return policy.MaxBackoff
		}
		backoff *= 2
	}
	if backoff > policy.MaxBackoff {
		return policy.MaxBackoff
	}
	return backoff
}

func waitGatewayRetry(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
