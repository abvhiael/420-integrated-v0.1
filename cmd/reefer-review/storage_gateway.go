package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	canonical "github.com/420integrated/420-integrated/execution/storage"
	reefer "github.com/420integrated/420-integrated/reefer-review"
	storage420 "github.com/420integrated/420-integrated/sdk/storage420"
)

const rrStorageServiceID = "420/service/resource-protocol/v1"
const rrStorageFileLimit = 4 << 20
const rrStorageCipherLimit = (1 << 20) + 16

var errRRStorage = errors.New("canonical article Storage unavailable or invalid")

type rrStorageConfig struct {
	ChainID        uint64                        `json:"chain_id"`
	Network        string                        `json:"network"`
	Listen         string                        `json:"listen"`
	TLSCert        string                        `json:"tls_cert"`
	TLSKey         string                        `json:"tls_key"`
	TokenEnv       string                        `json:"token_env"`
	RPCURL         string                        `json:"rpc_url"`
	Contracts      canonical.RPCStorageContracts `json:"contracts"`
	ProviderOrigin string                        `json:"provider_origin"`
	ProviderID     string                        `json:"provider_service_id"`
	ReadTokenEnv   string                        `json:"read_token_env"`
	WriteTokenEnv  string                        `json:"write_token_env"`
	DiscoveryFile  string                        `json:"discovery_file"`
	PlacementFile  string                        `json:"placement_file"`
	IntentDir      string                        `json:"intent_dir"`
}

type rrStorageBinding struct {
	Owner     string                   `json:"owner"`
	Placement canonical.MediaPlacement `json:"placement"`
}

type rrStorageCatalog struct {
	Schema  string             `json:"schema"`
	ChainID uint64             `json:"chain_id"`
	Network string             `json:"network"`
	Entries []rrStorageBinding `json:"entries"`
}

type rrStorageDiscoverySnapshot struct {
	ObservedAt time.Time                    `json:"ObservedAt"`
	Endpoints  []canonical.ResourceEndpoint `json:"Endpoints"`
}

type rrStorageDiscovery struct {
	path string
}

func rrStorageReadJSON(path string, out any) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return errRRStorage
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil || parent != filepath.Dir(path) {
		return errRRStorage
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() <= 0 || st.Size() > rrStorageFileLimit {
		return errRRStorage
	}
	f, err := os.Open(path)
	if err != nil {
		return errRRStorage
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(st, opened) {
		return errRRStorage
	}
	d := json.NewDecoder(io.LimitReader(f, rrStorageFileLimit+1))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil || d.Decode(new(any)) != io.EOF {
		return errRRStorage
	}
	return nil
}

func (d rrStorageDiscovery) DiscoverResources(ctx context.Context, req canonical.ResourceDiscoveryRequest) ([]canonical.ResourceEndpoint, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var snap rrStorageDiscoverySnapshot
	if err := rrStorageReadJSON(d.path, &snap); err != nil {
		return nil, err
	}
	now := time.Now()
	if snap.ObservedAt.After(now) || now.Sub(snap.ObservedAt) > time.Minute || len(snap.Endpoints) == 0 || len(snap.Endpoints) > 64 {
		return nil, errRRStorage
	}
	var out []canonical.ResourceEndpoint
	for _, ep := range snap.Endpoints {
		for _, cap := range req.Capabilities {
			if ep.Capability == cap && ep.State == canonical.ResourceServiceRunning {
				out = append(out, ep)
				break
			}
		}
	}
	return out, ctx.Err()
}

func rrStorageHex(s string, n int, prefix bool) bool {
	if prefix {
		if !strings.HasPrefix(s, "0x") {
			return false
		}
		s = s[2:]
	}
	if len(s) != 2*n || strings.ToLower(s) != s {
		return false
	}
	b, err := hex.DecodeString(s)
	return err == nil && !bytes.Equal(b, make([]byte, n))
}

func rrStorageOwner(s string) bool {
	return s != "" && len(s) <= 256 && strings.TrimSpace(s) == s && !strings.ContainsRune(s, 0)
}

func rrStorageDigest(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func rrStorageValidBinding(b rrStorageBinding) bool {
	p := b.Placement
	o := p.Object
	return rrStorageOwner(b.Owner) && rrStorageHex(p.Consumer, 20, true) &&
		rrStorageHex(o.ObjectID, 32, true) && rrStorageHex(o.ManifestID, 32, true) &&
		rrStorageHex(o.CommitmentID, 32, true) && rrStorageHex(o.ShardRoot, 32, false) &&
		rrStorageHex(p.Preconditions.AgreementID, 32, true) &&
		rrStorageHex(p.Preconditions.CapacityReservationID, 32, true) &&
		rrStorageHex(p.NodeID, 32, true) && p.Preconditions.CommitmentID == o.CommitmentID &&
		o.ShardIndex == 0 && o.SizeBytes > 16 && o.SizeBytes <= rrStorageCipherLimit
}

type rrStorageGateway struct {
	config   rrStorageConfig
	provider canonical.MediaProvider
	token    string
}

func (g rrStorageGateway) catalog() (rrStorageCatalog, error) {
	var cat rrStorageCatalog
	if err := rrStorageReadJSON(g.config.PlacementFile, &cat); err != nil {
		return cat, err
	}
	if cat.Schema != "420-reefer-storage-placement-v1" || cat.ChainID != g.config.ChainID || cat.Network != g.config.Network || cat.Entries == nil || len(cat.Entries) > 4096 {
		return cat, errRRStorage
	}
	owners := make(map[string]string)
	objects := make(map[string]bool)
	commitments := make(map[string]bool)
	bindings := make(map[string]bool)
	for _, b := range cat.Entries {
		p := b.Placement
		if !rrStorageValidBinding(b) || objects[p.Object.ObjectID] || commitments[p.Object.CommitmentID] ||
			bindings[b.Owner+"\x00"+p.Object.ShardRoot] || (owners[b.Owner] != "" && owners[b.Owner] != p.Consumer) {
			return cat, errRRStorage
		}
		owners[b.Owner] = p.Consumer
		objects[p.Object.ObjectID] = true
		commitments[p.Object.CommitmentID] = true
		bindings[b.Owner+"\x00"+p.Object.ShardRoot] = true
	}
	return cat, nil
}

func (g rrStorageGateway) find(owner, digest string) (rrStorageBinding, error) {
	if !rrStorageOwner(owner) || !rrStorageHex(digest, 32, false) {
		return rrStorageBinding{}, errRRStorage
	}
	cat, err := g.catalog()
	if err != nil {
		return rrStorageBinding{}, err
	}
	for _, b := range cat.Entries {
		if b.Owner == owner && b.Placement.Object.ShardRoot == digest {
			return b, nil
		}
	}
	return rrStorageBinding{}, errRRStorage
}

func (g rrStorageGateway) ready(ctx context.Context) error {
	if err := g.provider.Reader.Backend.VerifyMediaChain(ctx, g.config.ChainID); err != nil {
		return errRRStorage
	}
	if _, err := g.catalog(); err != nil {
		return err
	}
	if err := g.checkIntentDir(); err != nil {
		return err
	}
	ep, err := g.provider.Discovery.DiscoverResources(ctx, canonical.ResourceDiscoveryRequest{Capabilities: []canonical.ResourceCapability{canonical.ResourceCapabilityStore}})
	if err != nil {
		return errRRStorage
	}
	matches := 0
	for _, e := range ep {
		if e.ServiceID == g.provider.ServiceID && e.Endpoint == g.provider.Origin && e.State == canonical.ResourceServiceRunning &&
			rrStorageHex(e.ProviderID, 32, true) && rrStorageHex(e.NodeID, 32, true) {
			matches++
		}
	}
	if matches != 1 {
		return errRRStorage
	}
	// Discovery is routing evidence, not proof that the provider is reachable.
	for _, path := range []string{"/healthz", "/v1/capacity"} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.provider.Origin+path, nil)
		if err != nil {
			return errRRStorage
		}
		if path == "/v1/capacity" {
			req.Header.Set("Authorization", "Bearer "+g.provider.ReadToken)
		}
		resp, err := g.provider.Client.Do(req)
		if err != nil {
			return errRRStorage
		}
		status := resp.StatusCode
		_ = resp.Body.Close()
		if status != http.StatusOK {
			return errRRStorage
		}
	}
	return nil
}

func (g rrStorageGateway) verify(ctx context.Context, b rrStorageBinding) error {
	current, err := g.find(b.Owner, b.Placement.Object.ShardRoot)
	if err != nil || current != b || g.readIntent(b) != nil {
		return errRRStorage
	}
	if err := g.provider.Reader.Backend.VerifyMediaChain(ctx, g.config.ChainID); err != nil {
		return errRRStorage
	}
	p := b.Placement
	e, err := g.provider.Reader.VerifyMediaPlacement(ctx, p, false)
	if err != nil || e.DataShards != 1 || e.TotalShards != 1 || e.ObjectSize != p.Object.SizeBytes ||
		e.ObjectRoot != "0x"+p.Object.ShardRoot || !e.Assignment.Active ||
		time.Now().Before(e.Assignment.StartTime) || !time.Now().Before(e.Assignment.EndTime) {
		return errRRStorage
	}
	return nil
}

// The approved placement is immutable for an owner/ciphertext digest.
// Identical retries use the same provider plan and commitment, including
// after a lost response or an application metadata transaction failure.
func (g rrStorageGateway) put(ctx context.Context, owner, wallet, digest string, delegated bool, body []byte) (storage420.ObjectRef, error) {
	if len(body) <= 16 || len(body) > rrStorageCipherLimit || rrStorageDigest(body) != digest {
		return storage420.ObjectRef{}, errRRStorage
	}
	b, err := g.find(owner, digest)
	if err != nil || b.Placement.Object.SizeBytes != uint64(len(body)) ||
		(!delegated && wallet != b.Placement.Consumer) || (delegated && wallet != "") {
		return storage420.ObjectRef{}, errRRStorage
	}
	// Independently verify the approved canonical placement before recording
	// a durable intent. The application service is not a wallet signer.
	if err := g.provider.Reader.Backend.VerifyMediaChain(ctx, g.config.ChainID); err != nil {
		return storage420.ObjectRef{}, errRRStorage
	}
	if _, err := g.provider.Reader.VerifyMediaPlacement(ctx, b.Placement, false); err != nil {
		return storage420.ObjectRef{}, errRRStorage
	}
	if err := g.pinIntent(b); err != nil {
		return storage420.ObjectRef{}, err
	}
	if err := g.verify(ctx, b); err != nil {
		return storage420.ObjectRef{}, err
	}
	idem := rrStorageDigest([]byte("reefer-storage/v1\x00" + owner + "\x00" + digest))
	plan, err := g.provider.Prepare(ctx, b.Placement, idem)
	if err != nil {
		return storage420.ObjectRef{}, errRRStorage
	}
	receipt, err := g.provider.Ingest(ctx, b.Placement, plan, bytes.NewReader(body))
	if err != nil || receipt.Object != b.Placement.Object || receipt.UploadID != plan.UploadID ||
		receipt.SizeBytes != uint64(len(body)) || receipt.ShardRoot != digest {
		return storage420.ObjectRef{}, errRRStorage
	}
	if err := g.verify(ctx, b); err != nil {
		return storage420.ObjectRef{}, err
	}
	return storage420.ObjectRef(b.Placement.Object), nil
}

func (g rrStorageGateway) get(ctx context.Context, owner string, ref storage420.ObjectRef) ([]byte, error) {
	b, err := g.find(owner, ref.ShardRoot)
	if err != nil || storage420.ObjectRef(b.Placement.Object) != ref {
		return nil, errRRStorage
	}
	if err := g.verify(ctx, b); err != nil {
		return nil, err
	}
	data, evidence, err := g.provider.ReadStored(ctx, b.Placement)
	if err != nil || evidence.DataShards != 1 || evidence.TotalShards != 1 ||
		evidence.ObjectSize != ref.SizeBytes || evidence.ObjectRoot != "0x"+ref.ShardRoot ||
		uint64(len(data)) != ref.SizeBytes || rrStorageDigest(data) != ref.ShardRoot {
		return nil, errRRStorage
	}
	if err := g.verify(ctx, b); err != nil {
		return nil, err
	}
	return data, nil
}

func rrStorageRequest(w http.ResponseWriter, r *http.Request, out any) bool {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil || d.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return false
	}
	return true
}

func (g rrStorageGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json")
	if g.token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+g.token)) != 1 {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.URL.RawQuery != "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	switch r.URL.Path {
	case "/health":
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if err := g.ready(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(providerHealth{ServiceID: rrStorageServiceID, ChainID: g.config.ChainID, Network: g.config.Network, Ready: true, Protocol: reefer.CanonicalStorageProtocol, Storage: reefer.BlobSecurityProfile{Qualified420Storage: true, EncryptedAtRest: true, ExternalKeyCustody: true, OwnerScopedAccess: true, SHA256Integrity: true}})
	case "/put":
		var in struct {
			Owner       string `json:"owner"`
			OwnerWallet string `json:"owner_wallet"`
			Digest      string `json:"digest"`
			Delegated   bool   `json:"delegated"`
			Body        []byte `json:"body"`
		}
		if !rrStorageRequest(w, r, &in) {
			return
		}
		ref, err := g.put(r.Context(), in.Owner, in.OwnerWallet, in.Digest, in.Delegated, in.Body)
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(ref)
	case "/get":
		var in struct {
			Owner  string               `json:"owner"`
			Object storage420.ObjectRef `json:"object"`
		}
		if !rrStorageRequest(w, r, &in) {
			return
		}
		body, err := g.get(r.Context(), in.Owner, in.Object)
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(struct {
			Body []byte `json:"body"`
		}{body})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func rrStorageRPCURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Hostname() != "" && u.User == nil && u.Fragment == "" && u.RawQuery == "" &&
		(u.Scheme == "https" || (u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "::1")))
}

func newRRStorageGateway(c rrStorageConfig, client *http.Client) (rrStorageGateway, error) {
	g := rrStorageGateway{config: c}
	token, read, write := os.Getenv(c.TokenEnv), os.Getenv(c.ReadTokenEnv), os.Getenv(c.WriteTokenEnv)
	if c.ChainID == 0 || c.Network != "local" || c.Listen == "" || c.ProviderID == "" ||
		!rrStorageRPCURL(c.RPCURL) || !httpsURL(c.ProviderOrigin, true) || strings.HasSuffix(c.ProviderOrigin, "/") ||
		len(token) < 32 || len(read) < 32 || len(write) < 32 || token == read || token == write || read == write ||
		strings.ContainsAny(token+read+write, " \t\r\n,") || c.DiscoveryFile == c.PlacementFile || !filepath.IsAbs(c.IntentDir) || filepath.Clean(c.IntentDir) != c.IntentDir {
		return g, errRRStorage
	}
	for _, addr := range []string{c.Contracts.Agreement, c.Contracts.Commitment, c.Contracts.Capacity, c.Contracts.Settlement, c.Contracts.Scheme, c.Contracts.Manifest} {
		if !rrStorageHex(addr, 20, true) {
			return g, errRRStorage
		}
	}
	if client == nil {
		client = providerHTTPClient()
		client.Timeout = 45 * time.Second
	}
	// Use a copy, including when a test supplies its own trusted TLS client.
	transport := *client
	transport.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	client = &transport
	if err := g.checkIntentDir(); err != nil {
		return g, err
	}
	g.token = token
	g.provider = canonical.MediaProvider{Reader: canonical.RPCStorageReader{Backend: canonical.RPCBackend{URL: c.RPCURL, Client: client}, Contracts: c.Contracts},
		Discovery: rrStorageDiscovery{path: c.DiscoveryFile}, Origin: c.ProviderOrigin, ServiceID: c.ProviderID, ReadToken: read, WriteToken: write, Client: client}
	return g, nil
}

func runRRStorageGateway(ctx context.Context) error {
	var c rrStorageConfig
	if err := rrStorageReadJSON(os.Getenv("REEFER_STORAGE_GATEWAY_CONFIG"), &c); err != nil {
		return err
	}
	g, err := newRRStorageGateway(c, nil)
	if err != nil {
		return err
	}
	if err := g.ready(ctx); err != nil {
		return err
	}
	s := &http.Server{Addr: c.Listen, Handler: g, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 2 * time.Minute, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	done := make(chan error, 1)
	go func() { done <- s.ListenAndServeTLS(c.TLSCert, c.TLSKey) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		stop, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.Shutdown(stop)
	}
}

func runRRStoragePlacement(owner string) error {
	// A trusted operator supplies the same externally managed app key and
	// exact local network configuration used by the application.
	c, err := loadRuntimeConfig()
	if err != nil || c.mode != "integrated" {
		return errRRStorage
	}
	key, err := hex.DecodeString(os.Getenv(c.integrated.StorageKeyEnv))
	if err != nil {
		return errRRStorage
	}
	a, err := reefer.NewEncryptedStorage420BlobAdapter(nil, key, c.integrated.ChainID, c.integrated.Network)
	clear(key)
	if err != nil {
		return err
	}
	body, err := io.ReadAll(io.LimitReader(os.Stdin, (1<<20)+1))
	if err != nil {
		return errRRStorage
	}
	root, size, err := a.PlacementDigest(owner, body)
	clear(body)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(os.Stdout, "{\"ciphertext_sha256\":%q,\"size_bytes\":%d}\n", root, size)
	return err
}
