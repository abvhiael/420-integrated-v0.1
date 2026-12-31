package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	canonical "github.com/420integrated/420-integrated/execution/storage"
	"github.com/420integrated/420-integrated/media/node/ethadapter"
	reefer "github.com/420integrated/420-integrated/reefer-review"
)

// Owner-approved binding, not addresses supplied by article authors.
// Live binding verification is read-only; the integrated app still refuses
// deployment to a live network until RR-R18.
type rrRightsConfig struct {
	ChainID            uint64 `json:"chain_id"`
	Network            string `json:"network"`
	RPCURL             string `json:"rpc_url"`
	GenesisHash        string `json:"genesis_hash"`
	Registry           string `json:"registry"`
	RegistryCodeHash   string `json:"registry_code_hash"`
	CapabilityCodeHash string `json:"capability_code_hash"`
	MaxHeadAgeSeconds  uint64 `json:"max_head_age_seconds"`
	ManifestHash       string `json:"manifest_hash"`
	InterfaceHash      string `json:"interface_hash"`
	DependencyRoot     string `json:"dependency_root"`
	Confirmations      uint64 `json:"confirmations"`
	Listen             string `json:"listen"`
	TLSCert            string `json:"tls_cert"`
	TLSKey             string `json:"tls_key"`
	TokenEnv           string `json:"token_env"`
}

type rrRightsBlock struct {
	Number    string `json:"number"`
	Hash      string `json:"hash"`
	Timestamp string `json:"timestamp"`
}

type rrRightsWord [32]byte

type rrRightsBinding struct {
	Registry, Router, Claims, Assets, Policy, Licenses, Authorization, Capability string
	Version                                                                       uint32
	RouterCodeHash, ManifestHash, DependencyRoot, InterfaceHash                   string
}

type rrRightsGateway struct {
	cfg   rrRightsConfig
	rpc   ethadapter.RPC
	token string
}

func rrRightsHash(raw []byte) string { return canonical.EventTopic(string(raw)) }

func rrRightsID(s string) rrRightsWord {
	var w rrRightsWord
	b, _ := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	copy(w[:], b)
	return w
}

func rrRightsUint(n uint64) (w rrRightsWord) {
	binary.BigEndian.PutUint64(w[24:], n)
	return
}

func (w rrRightsWord) hex() string { return "0x" + hex.EncodeToString(w[:]) }

func (w rrRightsWord) address() string {
	if !bytes.Equal(w[:12], make([]byte, 12)) {
		return ""
	}
	a := "0x" + hex.EncodeToString(w[12:])
	if !rrStorageHex(a, 20, true) {
		return ""
	}
	return a
}

func (w rrRightsWord) number() (uint64, bool) {
	return binary.BigEndian.Uint64(w[24:]), bytes.Equal(w[:24], make([]byte, 24))
}

func rrRightsAddressWord(a string) (w rrRightsWord) {
	b, _ := hex.DecodeString(strings.TrimPrefix(a, "0x"))
	copy(w[12:], b)
	return
}

func rrRightsQuantity(s string) (uint64, error) {
	if !strings.HasPrefix(s, "0x") || len(s) < 3 || (len(s) > 3 && s[2] == '0') {
		return 0, reefer.ErrRightsUnavailable
	}
	return strconv.ParseUint(s[2:], 16, 64)
}

func (g rrRightsGateway) block(ctx context.Context, tag string) (rrRightsBlock, error) {
	var b rrRightsBlock
	if err := g.rpc.Call(ctx, "eth_getBlockByNumber", []any{tag, false}, &b); err != nil {
		return b, reefer.ErrRightsUnavailable
	}
	if _, err := rrRightsQuantity(b.Number); err != nil || !rrStorageHex(b.Hash, 32, true) {
		return b, reefer.ErrRightsUnavailable
	}
	if _, err := rrRightsQuantity(b.Timestamp); err != nil {
		return b, reefer.ErrRightsUnavailable
	}
	return b, nil
}

func (g rrRightsGateway) unchanged(ctx context.Context, b rrRightsBlock) error {
	now, err := g.block(ctx, b.Number)
	if err != nil || now != b {
		return reefer.ErrRightsUnavailable
	}
	return nil
}

// EIP-1898 pins every read to the block hash; no fallback to unpinned
// latest or to a node without the finalized tag.
func rrRightsBlockArg(b rrRightsBlock) map[string]any {
	return map[string]any{"blockHash": b.Hash, "requireCanonical": true}
}

func (g rrRightsGateway) words(ctx context.Context, b rrRightsBlock, addr, sig string, n int, args ...rrRightsWord) ([]rrRightsWord, error) {
	if !rrStorageHex(addr, 20, true) {
		return nil, reefer.ErrRightsUnavailable
	}
	data := rrRightsHash([]byte(sig))[:10]
	for _, w := range args {
		data += hex.EncodeToString(w[:])
	}
	var raw string
	err := g.rpc.Call(ctx, "eth_call", []any{map[string]string{"to": addr, "data": data}, rrRightsBlockArg(b)}, &raw)
	if err != nil || !strings.HasPrefix(raw, "0x") || len(raw) != 2+n*64 {
		return nil, reefer.ErrRightsUnavailable
	}
	v, err := hex.DecodeString(raw[2:])
	if err != nil {
		return nil, reefer.ErrRightsUnavailable
	}
	out := make([]rrRightsWord, n)
	for i := range out {
		copy(out[i][:], v[i*32:(i+1)*32])
	}
	return out, nil
}

func (g rrRightsGateway) codeHash(ctx context.Context, b rrRightsBlock, addr string) (string, error) {
	if !rrStorageHex(addr, 20, true) {
		return "", reefer.ErrRightsUnavailable
	}
	var code string
	if err := g.rpc.Call(ctx, "eth_getCode", []any{addr, rrRightsBlockArg(b)}, &code); err != nil || !strings.HasPrefix(code, "0x") {
		return "", reefer.ErrRightsUnavailable
	}
	raw, err := hex.DecodeString(code[2:])
	if err != nil || len(raw) == 0 {
		return "", reefer.ErrRightsUnavailable
	}
	return rrRightsHash(raw), nil
}

func (g rrRightsGateway) address(ctx context.Context, b rrRightsBlock, addr, sig string) (string, error) {
	w, err := g.words(ctx, b, addr, sig, 1)
	if err != nil || w[0].address() == "" {
		return "", reefer.ErrRightsUnavailable
	}
	return w[0].address(), nil
}

func (g rrRightsGateway) resolve(ctx context.Context, b rrRightsBlock) (rrRightsBinding, error) {
	var out rrRightsBinding
	c := g.cfg
	hash, err := g.codeHash(ctx, b, c.Registry)
	if err != nil || hash != c.RegistryCodeHash {
		return out, reefer.ErrRightsUnavailable
	}
	id := rrRightsID(rrRightsHash([]byte(reefer.RightsServiceID)))
	current, err := g.words(ctx, b, c.Registry, "getService(bytes32)", 6, id)
	if err != nil {
		return out, err
	}
	version, ok := current[3].number()
	activated, valid := current[4].number()
	stamp, _ := rrRightsQuantity(b.Timestamp)
	if !ok || version == 0 || version > 1<<32-1 || !valid || activated > stamp || current[5] != rrRightsUint(1) ||
		current[0].address() == "" || current[1] == (rrRightsWord{}) || current[2] == (rrRightsWord{}) {
		return out, reefer.ErrRightsInvalidated
	}
	resolved, err := g.words(ctx, b, c.Registry, "resolveActive(bytes32)", 2, id)
	if err != nil || resolved[0] != current[0] || resolved[1] != current[3] {
		return out, reefer.ErrRightsUnavailable
	}
	component, err := g.words(ctx, b, c.Registry, "resolve(bytes32)", 1, rrRightsID(rrRightsHash([]byte("420/RIGHTS/COMPONENT/V1"))))
	if err != nil || component[0] != current[0] {
		return out, reefer.ErrRightsUnavailable
	}
	profile, err := g.words(ctx, b, c.Registry, "getRegistrationProfile(bytes32,uint32)", 4, id, current[3])
	if err != nil || profile[0] != rrRightsUint(3) || profile[1].hex() != c.ManifestHash ||
		profile[2].hex() != c.DependencyRoot || profile[3].hex() != c.InterfaceHash {
		return out, reefer.ErrRightsUnavailable
	}
	out = rrRightsBinding{Registry: c.Registry, Router: current[0].address(), Version: uint32(version), RouterCodeHash: current[1].hex(),
		ManifestHash: c.ManifestHash, DependencyRoot: c.DependencyRoot, InterfaceHash: c.InterfaceHash}
	if out.Claims, err = g.address(ctx, b, out.Router, "claims()"); err != nil {
		return out, err
	}
	if out.Licenses, err = g.address(ctx, b, out.Router, "licenses()"); err != nil {
		return out, err
	}
	if out.Assets, err = g.address(ctx, b, out.Claims, "assets()"); err != nil {
		return out, err
	}
	if out.Policy, err = g.address(ctx, b, out.Claims, "policy()"); err != nil {
		return out, err
	}
	if out.Authorization, err = g.address(ctx, b, out.Claims, "authorization()"); err != nil {
		return out, err
	}
	if out.Capability, err = g.address(ctx, b, out.Authorization, "capabilityRegistry()"); err != nil {
		return out, err
	}
	for _, link := range []struct{ from, sig, to string }{
		{out.Assets, "authorization()", out.Authorization}, {out.Licenses, "authorization()", out.Authorization},
		{out.Licenses, "claims()", out.Claims},
	} {
		target, err := g.address(ctx, b, link.from, link.sig)
		if err != nil || target != link.to {
			return out, reefer.ErrRightsUnavailable
		}
	}
	// Exact ordered dependency commitment from RightsDeploymentBinding420.
	addrs := []string{out.Capability, out.Authorization, out.Policy, out.Assets, out.Claims, out.Licenses, out.Router}
	seen := map[string]bool{c.Registry: true}
	var encoded []byte
	for _, addr := range addrs {
		if seen[addr] {
			return out, reefer.ErrRightsUnavailable
		}
		seen[addr] = true
		w := rrRightsAddressWord(addr)
		encoded = append(encoded, w[:]...)
	}
	for _, addr := range addrs[1:] {
		hash, err := g.codeHash(ctx, b, addr)
		if err != nil || (addr == out.Router && hash != out.RouterCodeHash) {
			return out, reefer.ErrRightsUnavailable
		}
		w := rrRightsID(hash)
		encoded = append(encoded, w[:]...)
	}
	if capHash, err := g.codeHash(ctx, b, out.Capability); err != nil || capHash != c.CapabilityCodeHash || rrRightsHash(encoded) != c.DependencyRoot {
		return out, reefer.ErrRightsUnavailable
	}
	return out, nil
}

func (g rrRightsGateway) snapshots(ctx context.Context) (rrRightsBlock, rrRightsBlock, error) {
	var chain string
	if err := g.rpc.Call(ctx, "eth_chainId", []any{}, &chain); err != nil {
		return rrRightsBlock{}, rrRightsBlock{}, reefer.ErrRightsUnavailable
	}
	n, err := rrRightsQuantity(chain)
	if err != nil || n != g.cfg.ChainID {
		return rrRightsBlock{}, rrRightsBlock{}, reefer.ErrRightsUnavailable
	}
	genesis, err := g.block(ctx, "0x0")
	if err != nil || genesis.Number != "0x0" || genesis.Hash != g.cfg.GenesisHash {
		return rrRightsBlock{}, rrRightsBlock{}, reefer.ErrRightsUnavailable
	}
	final, err := g.block(ctx, "finalized")
	if err != nil {
		return final, rrRightsBlock{}, err
	}
	head, err := g.block(ctx, "latest")
	if err != nil {
		return final, head, err
	}
	f, _ := rrRightsQuantity(final.Number)
	l, _ := rrRightsQuantity(head.Number)
	ft, _ := rrRightsQuantity(final.Timestamp)
	lt, _ := rrRightsQuantity(head.Timestamp)
	now := uint64(time.Now().Unix())
	if f == 0 || l < f || l-f < g.cfg.Confirmations || lt < ft || (l == f && final.Hash != head.Hash) || lt > now+120 || now > lt+g.cfg.MaxHeadAgeSeconds {
		return final, head, reefer.ErrRightsUnavailable
	}
	return final, head, nil
}

func (g rrRightsGateway) claim(ctx context.Context, b rrRightsBlock, binding rrRightsBinding, req reefer.RightsAssertionRequest) (rrRightsWord, error) {
	var zero rrRightsWord
	subjectID, rightID, err := reefer.RevisionRightsIDs(req)
	if err != nil {
		return zero, err
	}
	exists, err := g.words(ctx, b, binding.Assets, "exists(bytes32)", 1, rrRightsID(subjectID))
	if err != nil {
		return zero, err
	}
	if exists[0] != rrRightsUint(1) {
		return zero, reefer.ErrRightsInvalidated
	}
	effective, err := g.words(ctx, b, binding.Router, "isRightEffective(bytes32)", 1, rrRightsID(rightID))
	if err != nil {
		return zero, err
	}
	if effective[0] != rrRightsUint(1) {
		return zero, reefer.ErrRightsInvalidated
	}
	subject, err := g.words(ctx, b, binding.Assets, "subject(bytes32)", 6, rrRightsID(subjectID))
	if err != nil {
		return zero, err
	}
	class := rrRightsID(rrRightsHash([]byte("420/RIGHTS/CLASS/COPYRIGHT/V1")))
	typeID := rrRightsID(rrRightsHash([]byte("420/REEFER-REVIEW/ARTICLE-REVISION/V1")))
	if subject[0] != typeID || subject[1].address() != req.Wallet || subject[2] != rrRightsID(subjectID) ||
		subject[3] != rrRightsID(req.BodyDigest) || subject[4] != rrRightsUint(1) || subject[5] != rrRightsUint(1) {
		return zero, reefer.ErrRightsInvalidated
	}
	claim, err := g.words(ctx, b, binding.Claims, "claim(bytes32)", 10, rrRightsID(rightID))
	if err != nil {
		return zero, err
	}
	from, ok := claim[5].number()
	until, valid := claim[6].number()
	stamp, _ := rrRightsQuantity(b.Timestamp)
	if claim[0] != rrRightsID(subjectID) || claim[1] != class || claim[2].address() != req.Wallet ||
		claim[3] == zero || claim[4] == zero || !ok || !valid || stamp < from || (until != 0 && stamp > until) ||
		claim[7] != rrRightsUint(1) || claim[8] != rrRightsUint(1) || claim[9] != zero {
		return zero, reefer.ErrRightsInvalidated
	}
	policy, err := g.words(ctx, b, binding.Policy, "getRightClass(bytes32)", 4, class)
	if err != nil {
		return zero, err
	}
	if policy[0] == zero || policy[1] == zero || policy[2] != rrRightsUint(1) || policy[3] != rrRightsUint(1) {
		return zero, reefer.ErrRightsInvalidated
	}
	return claim[4], nil
}

func (g rrRightsGateway) binding(ctx context.Context) (rrRightsBlock, rrRightsBlock, rrRightsBinding, error) {
	f, l, err := g.snapshots(ctx)
	if err != nil {
		return f, l, rrRightsBinding{}, err
	}
	fb, err := g.resolve(ctx, f)
	if err != nil {
		return f, l, fb, err
	}
	lb, err := g.resolve(ctx, l)
	if err != nil || lb != fb {
		return f, l, fb, reefer.ErrRightsUnavailable
	}
	if g.unchanged(ctx, f) != nil || g.unchanged(ctx, l) != nil {
		return f, l, fb, reefer.ErrRightsUnavailable
	}
	return f, l, fb, nil
}

func (g rrRightsGateway) assert(ctx context.Context, req reefer.RightsAssertionRequest) (reefer.RightsProvenance, error) {
	var e reefer.RightsProvenance
	subject, right, err := reefer.RevisionRightsIDs(req)
	if err != nil || req.ChainID != g.cfg.ChainID || req.Network != g.cfg.Network || req.Wallet != strings.ToLower(req.Wallet) {
		return e, reefer.ErrRightsInvalidated
	}
	f, l, binding, err := g.binding(ctx)
	if err != nil {
		return e, err
	}
	claim, err := g.claim(ctx, f, binding, req)
	if err != nil {
		return e, err
	}
	current, err := g.claim(ctx, l, binding, req)
	if err != nil {
		return e, err
	}
	if current != claim {
		return e, reefer.ErrRightsInvalidated
	}
	if g.unchanged(ctx, f) != nil || g.unchanged(ctx, l) != nil {
		return e, reefer.ErrRightsUnavailable
	}
	height, _ := rrRightsQuantity(f.Number)
	e = reefer.RightsProvenance{ServiceID: reefer.RightsServiceID, SubjectID: subject, RightID: right, ClaimID: right,
		Actor: req.Actor, PublicationID: req.PublicationID, Revision: req.Revision,
		HolderWallet: req.Wallet, EvidenceHash: claim.hex(), ProvenanceHash: "0x" + req.BodyDigest, BodyDigest: req.BodyDigest,
		ChainID: req.ChainID, Network: req.Network, RegistryRef: binding.Registry, RouterRef: binding.Router,
		GenesisHash: g.cfg.GenesisHash, RegistryVersion: binding.Version, ManifestHash: binding.ManifestHash,
		DependencyRoot: binding.DependencyRoot, InterfaceHash: binding.InterfaceHash, RouterCodeHash: binding.RouterCodeHash,
		BlockNumber: height, BlockHash: f.Hash, VerifiedAt: time.Now().UTC()}
	return e, reefer.ValidateRevisionRights(req, e)
}

func (g rrRightsGateway) revalidate(ctx context.Context, old reefer.RightsProvenance) error {
	req := reefer.RightsRequestFromEvidence(old)
	if reefer.ValidateRevisionRights(req, old) != nil {
		return reefer.ErrRightsInvalidated
	}
	current, err := g.assert(ctx, req)
	if err != nil {
		return err
	}
	if old.BlockNumber > current.BlockNumber || old.RegistryRef != current.RegistryRef || old.GenesisHash != current.GenesisHash ||
		old.RouterRef != current.RouterRef || old.RegistryVersion != current.RegistryVersion ||
		old.ManifestHash != current.ManifestHash || old.DependencyRoot != current.DependencyRoot ||
		old.InterfaceHash != current.InterfaceHash || old.RouterCodeHash != current.RouterCodeHash || old.EvidenceHash != current.EvidenceHash {
		return reefer.ErrRightsInvalidated
	}
	b, err := g.block(ctx, fmt.Sprintf("0x%x", old.BlockNumber))
	if err != nil {
		return err
	}
	if b.Hash != old.BlockHash || b.Number != fmt.Sprintf("0x%x", old.BlockNumber) {
		return reefer.ErrRightsInvalidated
	}
	historical, err := g.resolve(ctx, b)
	if err != nil {
		return err
	}
	if historical.Registry != old.RegistryRef || historical.Router != old.RouterRef || historical.Version != old.RegistryVersion || historical.RouterCodeHash != old.RouterCodeHash {
		return reefer.ErrRightsInvalidated
	}
	claim, err := g.claim(ctx, b, historical, req)
	if err != nil {
		return err
	}
	if claim.hex() != old.EvidenceHash {
		return reefer.ErrRightsInvalidated
	}
	return g.unchanged(ctx, b)
}

func rrRightsRespond(w http.ResponseWriter, err error) {
	switch err {
	case reefer.ErrRightsInvalidated, reefer.ErrRightsProvenance:
		w.WriteHeader(http.StatusForbidden)
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
	}
}

func (g rrRightsGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	switch r.URL.Path {
	case "/health":
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if _, _, _, err := g.binding(ctx); err != nil {
			rrRightsRespond(w, err)
			return
		}
		_ = json.NewEncoder(w).Encode(providerHealth{ServiceID: reefer.RightsServiceID, ChainID: g.cfg.ChainID, Network: g.cfg.Network, Ready: true, Protocol: reefer.CanonicalRightsProtocol})
	case "/assert":
		var req reefer.RightsAssertionRequest
		if !rrStorageRequest(w, r, &req) {
			return
		}
		e, err := g.assert(ctx, req)
		if err != nil {
			rrRightsRespond(w, err)
			return
		}
		_ = json.NewEncoder(w).Encode(e)
	case "/revalidate":
		var e reefer.RightsProvenance
		if !rrStorageRequest(w, r, &e) {
			return
		}
		if err := g.revalidate(ctx, e); err != nil {
			rrRightsRespond(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func newRRRightsGateway(c rrRightsConfig, client *http.Client) (rrRightsGateway, error) {
	g := rrRightsGateway{cfg: c}
	if c.ChainID == 0 || (c.Network != "local" && c.Network != "testnet") ||
		!rrStorageRPCURL(c.RPCURL) || !rrStorageHex(c.Registry, 20, true) || c.Confirmations < 1 ||
		c.MaxHeadAgeSeconds < 30 || c.MaxHeadAgeSeconds > 300 ||
		(c.Network == "testnet" && !strings.HasPrefix(c.RPCURL, "https://")) ||
		(c.Network == "testnet" && c.Registry != "0x0000000000000000000000000000000000000434") {
		return g, reefer.ErrRightsUnavailable
	}
	for _, hash := range []string{c.GenesisHash, c.RegistryCodeHash, c.CapabilityCodeHash, c.ManifestHash, c.InterfaceHash, c.DependencyRoot} {
		if !rrStorageHex(hash, 32, true) {
			return g, reefer.ErrRightsUnavailable
		}
	}
	if client == nil {
		client = providerHTTPClient()
	}
	copyClient := *client
	copyClient.CheckRedirect = providerHTTPClient().CheckRedirect
	g.rpc, _ = ethadapter.NewHTTPRPC(c.RPCURL, &copyClient)
	g.token = os.Getenv(c.TokenEnv)
	return g, nil
}

func loadRRRightsGateway() (rrRightsGateway, error) {
	var c rrRightsConfig
	if err := rrStorageReadJSON(os.Getenv("REEFER_RIGHTS_GATEWAY_CONFIG"), &c); err != nil {
		return rrRightsGateway{}, err
	}
	return newRRRightsGateway(c, nil)
}

func runRRRightsBinding(ctx context.Context) error {
	g, err := loadRRRightsGateway()
	if err != nil {
		return err
	}
	f, l, b, err := g.binding(ctx)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"chain_id": g.cfg.ChainID, "network": g.cfg.Network,
		"genesis_hash": g.cfg.GenesisHash, "finalized": f, "current": l, "binding": b, "checked_at": time.Now().UTC()})
}

func runRRRightsGateway(ctx context.Context) error {
	g, err := loadRRRightsGateway()
	if err != nil {
		return err
	}
	if g.cfg.Network != "local" || g.cfg.Listen == "" || len(g.token) < 32 || strings.ContainsAny(g.token, " \t\r\n,") {
		return reefer.ErrRightsUnavailable
	}
	if _, _, _, err := g.binding(ctx); err != nil {
		return err
	}
	s := &http.Server{Addr: g.cfg.Listen, Handler: g, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	done := make(chan error, 1)
	go func() { done <- s.ListenAndServeTLS(g.cfg.TLSCert, g.cfg.TLSKey) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		stop, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.Shutdown(stop)
	}
}

func runRRRightsSubject() error {
	var req reefer.RightsAssertionRequest
	d := json.NewDecoder(io.LimitReader(os.Stdin, 16385))
	d.DisallowUnknownFields()
	if d.Decode(&req) != nil || d.Decode(new(any)) != io.EOF {
		return reefer.ErrRightsProvenance
	}
	subject, right, err := reefer.RevisionRightsIDs(req)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]string{
		"subject_id": subject, "right_id": right,
		"subject_type":  rrRightsHash([]byte("420/REEFER-REVIEW/ARTICLE-REVISION/V1")),
		"metadata_hash": subject, "provenance_hash": "0x" + req.BodyDigest,
		"right_class": rrRightsHash([]byte("420/RIGHTS/CLASS/COPYRIGHT/V1")),
	})
}
