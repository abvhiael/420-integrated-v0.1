package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/media/node/ethadapter"
	reefer "github.com/420integrated/420-integrated/reefer-review"
)

func rr06BodyDigest(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

// Only the ephemeral loopback Anvil fixture can be mutated by this test.
// The production gateway uses read-only canonical RPC methods.
func TestRRR06LocalCanonicalRightsEVM(t *testing.T) {
	fixture := strings.ToLower(os.Getenv("RR06_LOCAL_FIXTURE"))
	if fixture == "" {
		t.Skip("explicit local EVM fixture not configured")
	}
	if !rrStorageHex(fixture, 20, true) {
		t.Fatal("invalid local fixture")
	}
	const rpcURL = "http://127.0.0.1:18546"
	const wallet = "0xf39fd6e51aad88f6f4ce6ab8827279cfffb92266"
	const actor = "writer.420"
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	rpc, err := ethadapter.NewHTTPRPC(rpcURL, providerHTTPClient())
	if err != nil {
		t.Fatal(err)
	}
	cast := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, "cast", append(args, "--rpc-url", rpcURL)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("local cast %s: %v %s", args[0], err, out)
		}
		return strings.TrimSpace(string(out))
	}
	read := func(sig string) string {
		t.Helper()
		return strings.ToLower(strings.Fields(cast("call", fixture, sig))[0])
	}
	send := func(addr, method string, args ...string) {
		t.Helper()
		cast(append([]string{"send", "--unlocked", "--from", wallet, addr, method}, args...)...)
	}
	mine := func() {
		t.Helper()
		var result any
		if err := rpc.Call(ctx, "anvil_mine", []any{"0x5", "0x0"}, &result); err != nil {
			t.Fatal(err)
		}
	}
	var chain string
	if err := rpc.Call(ctx, "eth_chainId", []any{}, &chain); err != nil || chain != "0x1a4" {
		t.Fatal("incorrect local chain", chain, err)
	}
	mine()
	var genesis rrRightsBlock
	if err := rpc.Call(ctx, "eth_getBlockByNumber", []any{"0x0", false}, &genesis); err != nil {
		t.Fatal(err)
	}
	cfg := rrRightsConfig{
		ChainID: 420, Network: "local", RPCURL: rpcURL, GenesisHash: genesis.Hash,
		Registry: read("registry()(address)"), ManifestHash: read("MANIFEST()(bytes32)"),
		DependencyRoot: read("dependencyRoot()(bytes32)"), InterfaceHash: read("INTERFACE()(bytes32)"),
		Confirmations: 1, MaxHeadAgeSeconds: 300,
		TokenEnv: "RR06_TEST_RIGHTS_TOKEN",
	}
	codeHash := func(addr string) string {
		t.Helper()
		var code string
		if err := rpc.Call(ctx, "eth_getCode", []any{addr, "latest"}, &code); err != nil {
			t.Fatal(err)
		}
		raw, err := hex.DecodeString(strings.TrimPrefix(code, "0x"))
		if err != nil || len(raw) == 0 {
			t.Fatal("missing code", err)
		}
		return rrRightsHash(raw)
	}
	cfg.RegistryCodeHash = codeHash(cfg.Registry)
	cfg.CapabilityCodeHash = codeHash(read("caps()(address)"))
	c, client, _ := rrRuntimeFixtureWithIdentity(t, nil, actor, wallet)
	cfg.TokenEnv = c.integrated.Rights.TokenEnv
	g, err := newRRRightsGateway(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	f, l, binding, err := g.binding(ctx)
	if err != nil {
		t.Fatalf("canonical Registry/ABI/graph binding: %v (final=%+v latest=%+v)", err, f, l)
	}
	if binding.Version != 1 || binding.Router != read("router()(address)") || binding.Claims != read("claims()(address)") {
		t.Fatal("wrong resolved canonical authority", binding)
	}
	t.Logf("LOCAL_REGISTRY_BINDING genesis=%s registry=%s router=%s code=%s dependency=%s final=%s", cfg.GenesisHash, binding.Registry, binding.Router, binding.RouterCodeHash, binding.DependencyRoot, f.Hash)
	bad := g
	bad.cfg.GenesisHash = "0x" + strings.Repeat("f", 64)
	if _, _, _, err := bad.binding(ctx); err == nil {
		t.Fatal("foreign genesis accepted")
	}
	bad = g
	bad.cfg.DependencyRoot = "0x" + strings.Repeat("f", 64)
	if _, _, _, err := bad.binding(ctx); err == nil {
		t.Fatal("foreign dependency commitment accepted")
	}
	bad = g
	bad.cfg.RegistryCodeHash = "0x" + strings.Repeat("f", 64)
	if _, _, _, err := bad.binding(ctx); err == nil {
		t.Fatal("foreign registry bytecode accepted")
	}

	var down atomic.Bool
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		g.ServeHTTP(w, r)
	}))
	defer server.Close()
	c.integrated.Rights.URL = server.URL
	c.integrated.Rights.Paths = map[string]string{"health": "/health", "assert": "/assert", "revalidate": "/revalidate"}
	app, err := composeRuntime(ctx, c, client)
	if err != nil {
		t.Fatal(err)
	}
	const body1 = "canonical article one"
	const body2 = "canonical article two"
	draft := runtimeRequest(app.handler, "POST", "/v1/publications", "writer", `{"idempotency_key":"rr06-evm","title":"Canonical article","body":"canonical article one","visibility":"PUBLIC"}`)
	var first struct {
		Data reefer.Publication `json:"data"`
	}
	if draft.Code != 200 || json.Unmarshal(draft.Body.Bytes(), &first) != nil || first.Data.ID == "" {
		t.Fatalf("draft: %d %s", draft.Code, draft.Body.String())
	}
	path := "/v1/publications/" + first.Data.ID
	request := func(rev int, body string) reefer.RightsAssertionRequest {
		return reefer.RightsAssertionRequest{Actor: actor, Wallet: wallet, PublicationID: first.Data.ID, Revision: rev, BodyDigest: rr06BodyDigest(body), ChainID: 420, Network: "local"}
	}
	grant := func(req reefer.RightsAssertionRequest) {
		t.Helper()
		subject, right, err := reefer.RevisionRightsIDs(req)
		if err != nil {
			t.Fatal(err)
		}
		send(binding.Assets, "registerSubject(bytes32,bytes32,address,bytes32,bytes32)", subject,
			rrRightsHash([]byte("420/REEFER-REVIEW/ARTICLE-REVISION/V1")), wallet, subject, "0x"+req.BodyDigest)
		send(binding.Claims, "declareClaim(bytes32,bytes32,bytes32,address,bytes32,bytes32,uint64,uint64)", right, subject,
			rrRightsHash([]byte("420/RIGHTS/CLASS/COPYRIGHT/V1")), wallet, rrRightsHash([]byte("local jurisdiction")),
			rrRightsHash([]byte("local evidence "+strconv.Itoa(req.Revision))), "0", "0")
	}
	if rec := runtimeRequest(app.handler, "POST", path+"/publish", "writer", ""); rec.Code != 403 {
		t.Fatalf("missing canonical claim accepted: %d %s", rec.Code, rec.Body.String())
	}
	grant(request(1, body1))
	if rec := runtimeRequest(app.handler, "POST", path+"/publish", "writer", ""); rec.Code == 200 {
		t.Fatal("unfinalized grant accepted")
	}
	mine()
	rec := runtimeRequest(app.handler, "POST", path+"/publish", "writer", "")
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &first) != nil || first.Data.RightsProvenance == nil {
		t.Fatalf("actual canonical publication: %d %s", rec.Code, rec.Body.String())
	}
	old := *first.Data.RightsProvenance
	if err := reefer.ValidateRevisionRights(request(1, body1), old); err != nil {
		t.Fatal(err)
	}
	if rec := runtimeRequest(app.handler, "GET", path, "", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), body1) {
		t.Fatalf("authorized public body: %d %s", rec.Code, rec.Body.String())
	}
	for _, change := range []func(*reefer.RightsAssertionRequest){
		func(q *reefer.RightsAssertionRequest) { q.Wallet = "0x0000000000000000000000000000000000000001" },
		func(q *reefer.RightsAssertionRequest) { q.Actor = "another.420" },
		func(q *reefer.RightsAssertionRequest) { q.Revision = 2 },
		func(q *reefer.RightsAssertionRequest) { q.BodyDigest = rr06BodyDigest("different") },
		func(q *reefer.RightsAssertionRequest) { q.ChainID = 421 },
		func(q *reefer.RightsAssertionRequest) { q.Network = "testnet" },
	} {
		q := request(1, body1)
		change(&q)
		if _, err := g.assert(ctx, q); err == nil {
			t.Fatal("foreign claim context accepted", q)
		}
	}
	down.Store(true)
	if rec := runtimeRequest(app.handler, "GET", path, "", ""); rec.Code != 503 || strings.Contains(rec.Body.String(), body1) {
		t.Fatalf("outage disclosed publication: %d %s", rec.Code, rec.Body.String())
	}
	down.Store(false)
	if rec := runtimeRequest(app.handler, "GET", path, "", ""); rec.Code != 200 {
		t.Fatalf("provider recovery: %d", rec.Code)
	}
	edit := `{"title":"Canonical article revision","body":"canonical article two","visibility":"PUBLIC","expected_revision":1}`
	if rec := runtimeRequest(app.handler, "PUT", path, "writer", edit); rec.Code != 403 {
		t.Fatalf("new revision without rights accepted: %d %s", rec.Code, rec.Body.String())
	}
	var snapshot string
	if err := rpc.Call(ctx, "evm_snapshot", []any{}, &snapshot); err != nil {
		t.Fatal(err)
	}
	grant(request(2, body2))
	mine()
	rec = runtimeRequest(app.handler, "PUT", path, "writer", edit)
	var second struct {
		Data reefer.Publication `json:"data"`
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &second) != nil || second.Data.Revision != 2 || second.Data.RightsProvenance == nil {
		t.Fatalf("canonical revision: %d %s", rec.Code, rec.Body.String())
	}
	e := *second.Data.RightsProvenance
	if e.RightID == old.RightID || reefer.ValidateRevisionRights(request(2, body2), e) != nil {
		t.Fatal("revision reused unrelated evidence", e)
	}
	store, err := reefer.OpenDurableStore(c.integrated.PublicationDB)
	if err != nil {
		t.Fatal(err)
	}
	revisions, err := store.ListRevisions(ctx, first.Data.ID)
	if err != nil || len(revisions) != 2 || revisions[0].RightsProvenance == nil || revisions[1].RightsProvenance == nil {
		t.Fatalf("revision provenance lost: %+v %v", revisions, err)
	}
	// Current-state invalidation must precede finality of a holder transfer.
	send(binding.Claims, "transferHolder(bytes32,address,bytes32)", e.RightID, "0x0000000000000000000000000000000000000001", rrRightsHash([]byte("local succession")))
	if rec := runtimeRequest(app.handler, "GET", path, "", ""); rec.Code == 200 {
		t.Fatal("transferred right still authorized")
	}
	mine()
	if err := g.revalidate(ctx, e); !errors.Is(err, reefer.ErrRightsInvalidated) {
		t.Fatalf("transferred right not invalidated: %v", err)
	}
	if rec := runtimeRequest(app.handler, "GET", "/v1/publications", "", ""); rec.Code != 200 || strings.Contains(rec.Body.String(), first.Data.ID) {
		t.Fatalf("invalidated publication listed: %d %s", rec.Code, rec.Body.String())
	}
	var reverted bool
	if err := rpc.Call(ctx, "evm_revert", []any{snapshot}, &reverted); err != nil || !reverted {
		t.Fatal("local reorg", err)
	}
	mine()
	if err := g.revalidate(ctx, e); err == nil {
		t.Fatal("reorganized grant accepted")
	}
	// Reopen the actual application against durable state, not a new fixture.
	app, err = composeRuntime(ctx, c, client)
	if err != nil {
		t.Fatal(err)
	}
	if rec := runtimeRequest(app.handler, "GET", path, "", ""); rec.Code == 200 {
		t.Fatal("reorganized publication accepted on restart")
	}
	if err := g.revalidate(ctx, old); err != nil {
		t.Fatalf("unaffected historical revision lost: %v", err)
	}
	send(fixture, "deprecate()")
	if _, _, _, err := g.binding(ctx); err == nil {
		t.Fatal("deprecated Registry service accepted")
	}
	mine()
	send(fixture, "recover()")
	mine()
	if _, _, recovered, err := g.binding(ctx); err != nil || recovered.Version != 2 {
		t.Fatalf("Registry version recovery: %+v %v", recovered, err)
	}
	if err := g.revalidate(ctx, old); err == nil {
		t.Fatal("old Registry version evidence silently accepted")
	}
	if fresh, err := g.assert(ctx, request(1, body1)); err != nil || fresh.RegistryVersion != 2 {
		t.Fatalf("new canonical version did not authorize fresh evidence: %+v %v", fresh, err)
	}
	send(fixture, "copyrightActive(bool)", "false")
	if _, err := g.assert(ctx, request(1, body1)); err == nil {
		t.Fatal("inactive copyright class accepted")
	}
	t.Log("PASS actual Registry/Rights contracts: revision and digest binding, holder, finality, outage/recovery, transfer, reorg, deprecation/version recovery, policy invalidation")
}
