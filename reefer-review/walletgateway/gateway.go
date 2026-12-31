// Package walletgateway is the independent ReeferReview app-session issuer.
// It consumes canonical Wallet proof and finalized Identity420 authority;
// the publishing service never issues its own credentials.
package walletgateway

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	reefer "github.com/420integrated/420-integrated/reefer-review"
	account "github.com/420integrated/420-integrated/services/420id"
)

const (
	challengeTTL = 2 * time.Minute
	sessionTTL   = 15 * time.Minute
	maxRecords   = 4096
)

var (
	addressPattern     = regexp.MustCompile(`^0x[0-9a-f]{40}$`)
	profilePattern     = regexp.MustCompile(`^0x[0-9a-f]{64}$`)
	publicationPattern = regexp.MustCompile(`^pub_[0-9a-f]{24}$`)
	tokenPattern       = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
)

type RoleBinding struct {
	Profile string `json:"profile"`
	Wallet  string `json:"wallet"`
}

// AudienceGrant is an explicit operator-authorized publication entitlement.
type AudienceGrant struct {
	Binding       RoleBinding       `json:"binding"`
	PublicationID string            `json:"publication_id"`
	Visibility    reefer.Visibility `json:"visibility"`
}

type Config struct {
	Origin           string          `json:"origin"`
	ChainID          uint64          `json:"chain_id"`
	Network          string          `json:"network"`
	RPCURL           string          `json:"rpc_url"`
	IdentityAddress  string          `json:"identity_address"`
	IdentityCodeHash string          `json:"identity_code_hash"`
	NamesAddress     string          `json:"names_address"`
	NamesCodeHash    string          `json:"names_code_hash"`
	Probe            RoleBinding     `json:"probe"`
	Publishers       []RoleBinding   `json:"publishers"`
	Moderators       []RoleBinding   `json:"moderators"`
	AudienceGrants   []AudienceGrant `json:"audience_grants"`
}

type identityReader interface {
	Verify(context.Context, int64, string, string, string) (account.OnChainIdentityDisplay, error)
}

type contractVerifier interface {
	VerifyContractSignature(context.Context, int64, string, string, string) (bool, error)
}

type challenge struct {
	request reefer.WalletSessionBegin
	message string
	expires time.Time
}

type session struct {
	claims    reefer.SessionClaims
	kind      string
	message   string
	signature string
}

type Gateway struct {
	config    Config
	identity  identityReader
	contract  contractVerifier
	now       func() time.Time
	mu        sync.Mutex
	pending   map[[32]byte]challenge
	sessions  map[[32]byte]session
	publisher map[RoleBinding]bool
	moderator map[RoleBinding]bool
	grants    map[RoleBinding]map[string]map[reefer.Visibility]bool
}

func nonzero(value string, pattern *regexp.Regexp, digits int) bool {
	return pattern.MatchString(value) && value != "0x"+strings.Repeat("0", digits)
}

func validBinding(b RoleBinding) bool {
	return nonzero(b.Wallet, addressPattern, 40) && nonzero(b.Profile, profilePattern, 64)
}

func New(c Config, client *http.Client) (*Gateway, error) {
	if c.ChainID == 0 || c.ChainID > uint64(1<<63-1) {
		return nil, reefer.ErrSessionInvalid
	}
	reader, err := account.NewIdentityNamesRPC(c.RPCURL, int64(c.ChainID), c.IdentityAddress, c.IdentityCodeHash, c.NamesAddress, c.NamesCodeHash, client)
	if err != nil {
		return nil, err
	}
	contract, err := account.NewWallet1271RPC(c.RPCURL, int64(c.ChainID), client)
	if err != nil {
		return nil, err
	}
	return newGateway(c, reader, contract)
}

func newGateway(c Config, reader identityReader, contract contractVerifier) (*Gateway, error) {
	u, err := url.Parse(c.Origin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" || u.String() != c.Origin || c.Network != "local" || c.ChainID == 0 || c.ChainID > uint64(1<<63-1) || reader == nil || contract == nil || !validBinding(c.Probe) {
		return nil, reefer.ErrSessionInvalid
	}
	g := &Gateway{config: c, identity: reader, contract: contract, now: time.Now, pending: map[[32]byte]challenge{}, sessions: map[[32]byte]session{}, publisher: map[RoleBinding]bool{}, moderator: map[RoleBinding]bool{}, grants: map[RoleBinding]map[string]map[reefer.Visibility]bool{}}
	for _, pair := range []struct {
		values []RoleBinding
		target map[RoleBinding]bool
	}{{c.Publishers, g.publisher}, {c.Moderators, g.moderator}} {
		for _, binding := range pair.values {
			if !validBinding(binding) || pair.target[binding] {
				return nil, reefer.ErrSessionInvalid
			}
			pair.target[binding] = true
		}
	}
	if len(c.AudienceGrants) > maxRecords {
		return nil, reefer.ErrSessionInvalid
	}
	for _, grant := range c.AudienceGrants {
		if !validBinding(grant.Binding) || !publicationPattern.MatchString(grant.PublicationID) ||
			(grant.Visibility != reefer.VisibilityFollowers && grant.Visibility != reefer.VisibilityCommunityOnly && grant.Visibility != reefer.VisibilityOrganizationMembers) {
			return nil, reefer.ErrSessionInvalid
		}
		if g.grants[grant.Binding] == nil {
			g.grants[grant.Binding] = map[string]map[reefer.Visibility]bool{}
		}
		perPublication := g.grants[grant.Binding]
		if perPublication[grant.PublicationID] == nil {
			if len(perPublication) >= 256 {
				return nil, reefer.ErrSessionInvalid
			}
			perPublication[grant.PublicationID] = map[reefer.Visibility]bool{}
		}
		if perPublication[grant.PublicationID][grant.Visibility] {
			return nil, reefer.ErrSessionInvalid
		}
		perPublication[grant.PublicationID][grant.Visibility] = true
	}
	return g, nil
}

func digest(token string) [32]byte { return sha256.Sum256([]byte(token)) }

func opaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (g *Gateway) purgeLocked(now time.Time) {
	for key, item := range g.pending {
		if !now.Before(item.expires) {
			delete(g.pending, key)
		}
	}
	for key, item := range g.sessions {
		if !now.Before(item.claims.ExpiresAt) {
			delete(g.sessions, key)
		}
	}
}

func (g *Gateway) allowed(b RoleBinding, role string) bool {
	switch role {
	case reefer.CapabilityAuthor:
		return true
	case reefer.CapabilityPublisher:
		return g.publisher[b]
	case reefer.CapabilityModerator:
		return g.moderator[b]
	default:
		return false
	}
}

func (g *Gateway) active(ctx context.Context, b RoleBinding) error {
	value, err := g.identity.Verify(ctx, int64(g.config.ChainID), b.Wallet, b.Profile, "")
	if err != nil {
		if errors.Is(err, account.ErrAuthentication) || errors.Is(err, account.ErrInvalid) {
			return reefer.ErrSessionScope
		}
		return reefer.ErrSessionUnavailable
	}
	if !value.IdentityActive || value.IdentityProfileID != b.Profile || value.WalletAddress != b.Wallet || value.ChainID != int64(g.config.ChainID) || !nonzero(value.FinalizedBlockHash, profilePattern, 64) || value.VerifiedAt.IsZero() || value.VerifiedAt.After(g.now().Add(time.Minute)) || value.VerifiedAt.Before(g.now().Add(-30*time.Minute)) {
		return reefer.ErrSessionScope
	}
	return nil
}

func (g *Gateway) Ready(ctx context.Context) error { return g.active(ctx, g.config.Probe) }

func (g *Gateway) Begin(q reefer.WalletSessionBegin) (reefer.WalletSessionChallenge, error) {
	var out reefer.WalletSessionChallenge
	if !validBinding(RoleBinding{Profile: q.Profile, Wallet: q.Wallet}) || q.ChainID != g.config.ChainID || (q.Kind != "eoa" && q.Kind != "contract") || !g.allowed(RoleBinding{Profile: q.Profile, Wallet: q.Wallet}, q.Capability) {
		return out, reefer.ErrSessionScope
	}
	id, err := opaqueToken()
	if err != nil {
		return out, reefer.ErrSessionUnavailable
	}
	now := g.now().UTC()
	expires := now.Add(challengeTTL).Truncate(time.Second)
	message := fmt.Sprintf("ReeferReview application session\nOrigin: %s\nAudience: %s\nChain ID: %d\nNetwork: %s\nWallet: %s\nIdentity profile: %s\nKind: %s\nCapability: %s\nNonce: %s\nExpires (Unix): %d\nPurpose: editorial application access only. No transaction, spending, contract execution or financial authority.", g.config.Origin, reefer.ServiceID, q.ChainID, g.config.Network, q.Wallet, q.Profile, q.Kind, q.Capability, id, expires.Unix())
	g.mu.Lock()
	defer g.mu.Unlock()
	g.purgeLocked(now)
	if len(g.pending) >= maxRecords {
		return out, reefer.ErrSessionUnavailable
	}
	g.pending[digest(id)] = challenge{request: q, message: message, expires: expires}
	return reefer.WalletSessionChallenge{ID: id, Message: message, ExpiresAt: expires}, nil
}

func (g *Gateway) proof(ctx context.Context, kind, wallet, message, signature string) error {
	if len(signature) > 4098 || len(signature) < 132 {
		return reefer.ErrSessionInvalid
	}
	if kind == "eoa" {
		if account.VerifyApplicationWalletProof(message, wallet, signature) {
			return nil
		}
		return reefer.ErrSessionInvalid
	}
	ok, err := g.contract.VerifyContractSignature(ctx, int64(g.config.ChainID), wallet, message, signature)
	if err != nil {
		return reefer.ErrSessionUnavailable
	}
	if !ok {
		return reefer.ErrSessionInvalid
	}
	return nil
}

func (g *Gateway) Complete(ctx context.Context, q reefer.WalletSessionComplete) (reefer.WalletSessionGrant, error) {
	var out reefer.WalletSessionGrant
	if !tokenPattern.MatchString(q.ChallengeID) {
		return out, reefer.ErrSessionInvalid
	}
	key := digest(q.ChallengeID)
	g.mu.Lock()
	item, ok := g.pending[key]
	// Consume the challenge before any external validation. Concurrent
	// requests cannot issue multiple credentials from the same proof.
	delete(g.pending, key)
	g.mu.Unlock()
	if !ok || !g.now().Before(item.expires) {
		return out, reefer.ErrSessionExpired
	}
	b := RoleBinding{Profile: item.request.Profile, Wallet: item.request.Wallet}
	if err := g.proof(ctx, item.request.Kind, b.Wallet, item.message, q.Signature); err != nil {
		return out, err
	}
	if err := g.active(ctx, b); err != nil {
		return out, err
	}
	token, err := opaqueToken()
	if err != nil {
		return out, reefer.ErrSessionUnavailable
	}
	id, err := opaqueToken()
	if err != nil {
		return out, reefer.ErrSessionUnavailable
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now().UTC()
	g.purgeLocked(now)
	if !now.Before(item.expires) || !g.allowed(b, item.request.Capability) || len(g.sessions) >= maxRecords {
		return out, reefer.ErrSessionScope
	}
	claims := reefer.SessionClaims{
		SessionID: id, Subject: b.Profile, Wallet: b.Wallet, Audience: reefer.ServiceID,
		ChainID: g.config.ChainID, Network: g.config.Network, IssuedAt: now,
		ExpiresAt: now.Add(sessionTTL), IdentityActive: true,
		Capabilities: map[string]bool{item.request.Capability: true},
	}
	// Reconnection replaces the previous session for this binding and scope.
	for k, previous := range g.sessions {
		if previous.claims.Subject == b.Profile && previous.claims.Wallet == b.Wallet && previous.claims.Capabilities[item.request.Capability] {
			delete(g.sessions, k)
		}
	}
	g.sessions[digest(token)] = session{claims: claims, kind: item.request.Kind, message: item.message, signature: q.Signature}
	return reefer.WalletSessionGrant{Token: token, Subject: b.Profile, Wallet: b.Wallet, Capabilities: []string{item.request.Capability}, ExpiresAt: claims.ExpiresAt}, nil
}

func (g *Gateway) Verify(ctx context.Context, token string) (reefer.SessionClaims, error) {
	var out reefer.SessionClaims
	if !tokenPattern.MatchString(token) {
		return out, reefer.ErrSessionRequired
	}
	key := digest(token)
	g.mu.Lock()
	item, ok := g.sessions[key]
	g.mu.Unlock()
	if !ok {
		return out, reefer.ErrSessionRevoked
	}
	if !g.now().Before(item.claims.ExpiresAt) {
		g.Revoke(token)
		return out, reefer.ErrSessionExpired
	}
	if item.kind == "contract" {
		if err := g.proof(ctx, item.kind, item.claims.Wallet, item.message, item.signature); err != nil {
			return out, err
		}
	}
	b := RoleBinding{Profile: item.claims.Subject, Wallet: item.claims.Wallet}
	if err := g.active(ctx, b); err != nil {
		return out, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	current, ok := g.sessions[key]
	if !ok || current.claims.SessionID != item.claims.SessionID || !g.now().Before(current.claims.ExpiresAt) {
		return out, reefer.ErrSessionRevoked
	}
	out = current.claims
	out.Capabilities = map[string]bool{}
	for role := range current.claims.Capabilities {
		if !g.allowed(b, role) {
			return reefer.SessionClaims{}, reefer.ErrSessionScope
		}
		out.Capabilities[role] = true
	}
	// Restricted audience membership is never inferred from proof of Wallet
	// control or Identity activation. No blanket membership grants are issued.
	out.VisibilityGrants = nil
	out.PublicationGrants = map[string]map[reefer.Visibility]bool{}
	for id, grants := range g.grants[b] {
		out.PublicationGrants[id] = map[reefer.Visibility]bool{}
		for visibility := range grants {
			out.PublicationGrants[id][visibility] = true
		}
	}
	return out, nil
}

func (g *Gateway) Revoke(token string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.sessions, digest(token))
}

func reply(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, err error) {
	code, name := http.StatusUnauthorized, "SESSION_REQUIRED"
	switch {
	case errors.Is(err, reefer.ErrSessionUnavailable):
		code, name = http.StatusServiceUnavailable, "SESSION_VERIFIER_UNAVAILABLE"
	case errors.Is(err, reefer.ErrSessionScope):
		code, name = http.StatusForbidden, "SESSION_SCOPE"
	case errors.Is(err, reefer.ErrSessionExpired):
		name = "SESSION_EXPIRED"
	case errors.Is(err, reefer.ErrSessionRevoked):
		name = "SESSION_REVOKED"
	case errors.Is(err, reefer.ErrSessionInvalid):
		name = "INVALID_SESSION"
	}
	reply(w, code, map[string]string{"error": name})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Content-Encoding") != "" {
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	d.DisallowUnknownFields()
	return d.Decode(dst) == nil && d.Decode(new(any)) == io.EOF
}

// Handler is for the separate TLS owner-to-owner listener, never browser
// exposure. The publishing runtime mediates the app's browser/Go API.
func (g *Gateway) Handler(secret string) (http.Handler, error) {
	if len(secret) < 32 || strings.ContainsAny(secret, " \t\r\n,") {
		return nil, reefer.ErrSessionInvalid
	}
	expected := []byte("Bearer " + secret)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || r.URL.RawQuery != "" || r.URL.RawPath != "" || r.Header.Get("Origin") != "" || r.Header.Get("Cookie") != "" || len(r.Header.Values("Authorization")) != 1 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), expected) != 1 {
			reply(w, http.StatusForbidden, map[string]string{"error": "FORBIDDEN"})
			return
		}
		if r.URL.Path == "/health" && r.Method == http.MethodGet {
			if err := g.Ready(r.Context()); err != nil {
				fail(w, reefer.ErrSessionUnavailable)
				return
			}
			reply(w, 200, map[string]any{"service_id": "420/service/identity/v1", "chain_id": g.config.ChainID, "network": g.config.Network, "ready": true, "protocol": reefer.WalletSessionProtocol, "origin": g.config.Origin})
			return
		}
		if r.Method != http.MethodPost {
			reply(w, 405, map[string]string{"error": "METHOD_NOT_ALLOWED"})
			return
		}
		switch r.URL.Path {
		case "/begin":
			var q reefer.WalletSessionBegin
			if !decode(w, r, &q) {
				reply(w, 400, map[string]string{"error": "BAD_JSON"})
				return
			}
			v, err := g.Begin(q)
			if err != nil {
				fail(w, err)
				return
			}
			reply(w, 200, v)
		case "/complete":
			var q reefer.WalletSessionComplete
			if !decode(w, r, &q) {
				reply(w, 400, map[string]string{"error": "BAD_JSON"})
				return
			}
			v, err := g.Complete(r.Context(), q)
			if err != nil {
				fail(w, err)
				return
			}
			reply(w, 200, v)
		case "/verify", "/logout":
			var q reefer.WalletSessionToken
			if !decode(w, r, &q) || q.Audience != reefer.ServiceID || !tokenPattern.MatchString(q.Token) {
				fail(w, reefer.ErrSessionInvalid)
				return
			}
			if r.URL.Path == "/logout" {
				g.Revoke(q.Token)
				reply(w, 200, map[string]bool{"revoked": true})
				return
			}
			v, err := g.Verify(r.Context(), q.Token)
			if err != nil {
				fail(w, err)
				return
			}
			reply(w, 200, v)
		default:
			reply(w, 404, map[string]string{"error": "NOT_FOUND"})
		}
	}), nil
}
