//go:build ss07_canonical_fixture

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	canonical "github.com/420integrated/420-integrated/execution/storage"
	reefer "github.com/420integrated/420-integrated/reefer-review"
)

func rr05Word(n uint64) (w [32]byte) {
	binary.BigEndian.PutUint64(w[24:], n)
	return w
}

func rr05Hex(w [32]byte) string { return "0x" + hex.EncodeToString(w[:]) }

func rr05Address(w [32]byte) string { return "0x" + hex.EncodeToString(w[12:]) }

func rr05Words(words [][32]byte) string {
	var out strings.Builder
	out.WriteString("0x")
	for _, w := range words {
		out.WriteString(hex.EncodeToString(w[:]))
	}
	return out.String()
}

func rr05WriteJSON(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestRRR05CanonicalProviderEncryptedHTTPRecovery(t *testing.T) {
	ctx := context.Background()
	c, client, _ := rrRuntimeFixture(t)
	const owner = "writer.420"
	const wallet = "0x1111111111111111111111111111111111111111"
	const article = "A confidential article retained as canonical encrypted storage."
	key, err := hex.DecodeString(os.Getenv(c.integrated.StorageKeyEnv))
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := reefer.NewEncryptedStorage420BlobAdapter(nil, key, 420, "local")
	if err != nil {
		t.Fatal(err)
	}
	root, size, err := cipher.PlacementDigest(owner, []byte(article))
	if err != nil {
		t.Fatal(err)
	}
	var rootWord, ownerWord [32]byte
	rb, _ := hex.DecodeString(root)
	wb, _ := hex.DecodeString(wallet[2:])
	copy(rootWord[:], rb)
	copy(ownerWord[12:], wb)
	aid, rid, cid, oid, mid, nid, pid, scheme, mhash := rr05Word(1), rr05Word(2), rr05Word(3), rr05Word(4), rr05Word(5), rr05Word(6), rr05Word(7), rr05Word(8), rr05Word(9)
	now := time.Now().UTC()
	start, end, amount := rr05Word(uint64(now.Add(-time.Hour).Unix())), rr05Word(uint64(now.Add(time.Hour).Unix())), rr05Word(size)
	one := rr05Word(1)
	p := canonical.MediaPlacement{
		Consumer: wallet, NodeID: rr05Hex(nid),
		Object:        canonical.DeveloperObjectRef{ObjectID: rr05Hex(oid), ManifestID: rr05Hex(mid), ShardRoot: root, SizeBytes: size, CommitmentID: rr05Hex(cid)},
		Preconditions: canonical.DeveloperUploadPreconditions{AgreementID: rr05Hex(aid), CapacityReservationID: rr05Hex(rid), CommitmentID: rr05Hex(cid)},
	}
	agreement := make([][32]byte, 18)
	agreement[0], agreement[2], agreement[3], agreement[4], agreement[7], agreement[8], agreement[9] = ownerWord, oid, rootWord, mhash, scheme, cid, rid
	agreement[10], agreement[11], agreement[12], agreement[13], agreement[14], agreement[15], agreement[16], agreement[17] = amount, start, end, rr05Word(60), one, one, rr05Word(2), one
	manifest := make([][32]byte, 13)
	manifest[0], manifest[1], manifest[2], manifest[3], manifest[6] = ownerWord, oid, rootWord, mhash, amount
	manifest[8], manifest[9], manifest[10], manifest[11], manifest[12] = one, one, one, one, one
	placement := [][32]byte{mid, aid, cid, nid, rootWord, amount, rr05Word(0), one}
	commitment := make([][32]byte, 10)
	commitment[0], commitment[1], commitment[2], commitment[3], commitment[6], commitment[7], commitment[8], commitment[9] = pid, nid, scheme, rootWord, amount, start, end, one
	reservation := [][32]byte{nid, aid, amount, end, one, one}
	var wrongChain atomic.Bool
	// Explicit local ABI fixture; the actual 420Store HTTP runtime and
	// durable FileStore below are not mocked.
	rpc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Method string
			Params []json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			http.Error(w, "invalid fixture request", 400)
			return
		}
		var result any
		switch q.Method {
		case "eth_chainId":
			result = "0x1a4"
			if wrongChain.Load() {
				result = "0x1a5"
			}
		case "eth_blockNumber":
			result = "0x10"
		case "eth_getBlockByNumber":
			result = map[string]string{"number": "0x10", "hash": rr05Hex(rr05Word(99))}
		case "eth_call":
			if len(q.Params) != 2 {
				http.Error(w, "invalid fixture call", 400)
				return
			}
			var call map[string]string
			var tag string
			_ = json.Unmarshal(q.Params[0], &call)
			_ = json.Unmarshal(q.Params[1], &tag)
			raw := call["data"]
			if tag != "0x10" || len(raw) < 74 {
				http.Error(w, "unpinned fixture call", 400)
				return
			}
			selector := raw[2:10]
			switch selector {
			case "f42eb765":
				result = rr05Words(agreement)
			case "a7f3a0b6":
				result = rr05Words([][32]byte{mid})
			case "7858c268":
				result = rr05Words(manifest)
			case "3f1a839d":
				result = rr05Words(placement)
			case "7795820c":
				result = rr05Words(commitment)
			case "ec68555f":
				result = rr05Words(reservation)
			case "2edee207", "cedd3a0e", "fda445d7":
				result = rr05Words([][32]byte{one})
			default:
				t.Errorf("unknown canonical fixture selector %s", selector)
				http.Error(w, "unknown", 400)
				return
			}
		default:
			http.Error(w, "unknown", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	defer rpc.Close()
	contracts := canonical.RPCStorageContracts{Agreement: rr05Address(rr05Word(1)), Commitment: rr05Address(rr05Word(2)), Capacity: rr05Address(rr05Word(3)), Settlement: rr05Address(rr05Word(4)), Scheme: rr05Address(rr05Word(5)), Manifest: rr05Address(rr05Word(6))}
	reader := canonical.RPCStorageReader{Backend: canonical.RPCBackend{URL: rpc.URL, Client: rpc.Client()}, Contracts: contracts}
	ev, err := reader.VerifyMediaPlacement(ctx, p, false)
	if err != nil {
		t.Fatal(err)
	}
	providerDir := t.TempDir()
	read, write := strings.Repeat("r", 32), strings.Repeat("w", 32)
	handler, rt, err := canonical.SS07FixtureTransport(ev.Assignment, providerDir, read, write)
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.RWMutex
	var lostAck, down atomic.Bool
	var shardReads atomic.Int64
	lostAck.Store(true)
	storeServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			http.Error(w, "unavailable", 503)
			return
		}
		mu.RLock()
		defer mu.RUnlock()
		if r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/v1/shards/") {
			shardReads.Add(1)
		}
		if r.Method == "PUT" && lostAck.CompareAndSwap(true, false) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, r)
			if rec.Code != 200 && rec.Code != 201 {
				t.Errorf("provider ingest: %d %s", rec.Code, rec.Body.String())
			}
			http.Error(w, "acknowledgement interrupted", 503)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	defer storeServer.Close()
	dir := t.TempDir()
	intent := filepath.Join(dir, "intents")
	if err := os.Mkdir(intent, 0700); err != nil {
		t.Fatal(err)
	}
	catalog := filepath.Join(dir, "placements.json")
	discovery := filepath.Join(dir, "discovery.json")
	binding := rrStorageBinding{Owner: owner, Placement: p}
	cat := rrStorageCatalog{Schema: "420-reefer-storage-placement-v1", ChainID: 420, Network: "local", Entries: []rrStorageBinding{binding}}
	rr05WriteJSON(t, catalog, cat)
	rr05WriteJSON(t, discovery, rrStorageDiscoverySnapshot{ObservedAt: time.Now().UTC(), Endpoints: []canonical.ResourceEndpoint{{ProviderID: rr05Hex(pid), NodeID: rr05Hex(nid), ServiceID: "store-fixture", Capability: canonical.ResourceCapabilityStore, State: canonical.ResourceServiceRunning, Endpoint: storeServer.URL}}})
	t.Setenv("RR05_READ_TOKEN", read)
	t.Setenv("RR05_WRITE_TOKEN", write)
	cfg := rrStorageConfig{ChainID: 420, Network: "local", Listen: "127.0.0.1:0", RPCURL: rpc.URL, Contracts: contracts, ProviderOrigin: storeServer.URL, ProviderID: "store-fixture", TokenEnv: c.integrated.Storage.TokenEnv, ReadTokenEnv: "RR05_READ_TOKEN", WriteTokenEnv: "RR05_WRITE_TOKEN", DiscoveryFile: discovery, PlacementFile: catalog, IntentDir: intent}
	g, err := newRRStorageGateway(cfg, storeServer.Client())
	if err != nil {
		t.Fatal(err)
	}
	gatewayServer := httptest.NewTLSServer(g)
	defer gatewayServer.Close()
	c.integrated.Storage.URL = gatewayServer.URL
	c.integrated.Storage.Paths = map[string]string{"health": "/health", "put": "/put", "get": "/get"}
	app, err := composeRuntime(ctx, c, client)
	if err != nil {
		t.Fatal(err)
	}
	draftBody, _ := json.Marshal(reefer.CreateDraftRequest{IdempotencyKey: "canonical-recovery", Title: "Encrypted article", Body: article, Visibility: reefer.VisibilityPrivate})
	if rec := runtimeRequest(app.handler, "POST", "/v1/publications", "writer", string(draftBody)); rec.Code < 400 {
		t.Fatal("interrupted acknowledgement committed metadata")
	}
	if rt.Capacity().UsedBytes != size || g.readIntent(binding) != nil {
		t.Fatal("interrupted write not durably pinned")
	}
	// A different canonical commitment cannot silently replace a pending
	// intent. The pin survives a newly composed gateway and process restart.
	changed := binding
	changed.Placement.Object.CommitmentID = rr05Hex(rr05Word(77))
	changed.Placement.Preconditions.CommitmentID = changed.Placement.Object.CommitmentID
	if g.pinIntent(changed) == nil {
		t.Fatal("interrupted placement pin replaced")
	}
	mu.Lock()
	handler, rt, err = canonical.SS07FixtureTransport(ev.Assignment, providerDir, read, write)
	mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	app, err = composeRuntime(ctx, c, client)
	if err != nil {
		t.Fatal(err)
	}
	rec := runtimeRequest(app.handler, "POST", "/v1/publications", "writer", string(draftBody))
	var draft struct {
		Data reefer.Publication `json:"data"`
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &draft) != nil || draft.Data.ID == "" || rt.Capacity().UsedBytes != size {
		t.Fatalf("canonical retry: %d %s", rec.Code, rec.Body.String())
	}
	path := "/v1/publications/" + draft.Data.ID
	before := shardReads.Load()
	if rec := runtimeRequest(app.handler, "GET", path, "", ""); rec.Code != 404 || shardReads.Load() != before {
		t.Fatal("unauthorized article read reached provider")
	}
	// Verify the stored provider file is ciphertext, not article text.
	shardFiles := 0
	if err := filepath.WalkDir(providerDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if bytes.Contains(raw, []byte(article)) {
			t.Fatal("provider persisted article plaintext")
		}
		if filepath.Ext(path) == ".bin" {
			shardFiles++
			if rrStorageDigest(raw) != root || uint64(len(raw)) != size {
				t.Fatal("provider ciphertext differs from canonical commitment")
			}
		}
		return nil
	}); err != nil || shardFiles != 1 {
		t.Fatalf("durable ciphertext: %d %v", shardFiles, err)
	}
	down.Store(true)
	if rec := runtimeRequest(app.handler, "POST", path+"/publish", "writer", ""); rec.Code < 400 {
		t.Fatal("publication committed during Storage outage")
	}
	if g.ready(ctx) == nil {
		t.Fatal("unreachable canonical provider reported ready")
	}
	down.Store(false)
	if rec := runtimeRequest(app.handler, "POST", path+"/publish", "writer", ""); rec.Code != 200 {
		t.Fatalf("publication recovery: %d %s", rec.Code, rec.Body.String())
	}
	wrongChain.Store(true)
	if rec := runtimeRequest(app.handler, "GET", path, "writer", ""); rec.Code < 400 {
		t.Fatal("wrong chain retrieval accepted")
	}
	wrongChain.Store(false)
	backupKey := bytes.Repeat([]byte{9}, 32)
	archive, err := reefer.BackupPublications(ctx, c.integrated.PublicationDB, backupKey)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := reefer.RestorePublications(archive, backupKey, filepath.Join(t.TempDir(), "restored"))
	if err != nil {
		t.Fatal(err)
	}
	c.integrated.PublicationDB = restored
	app, err = composeRuntime(ctx, c, client)
	if err != nil {
		t.Fatal(err)
	}
	rec = runtimeRequest(app.handler, "GET", path, "writer", "")
	var restoredBody struct {
		Body string `json:"body"`
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &restoredBody) != nil || restoredBody.Body != article {
		t.Fatalf("restored canonical retrieval: %d %s", rec.Code, rec.Body.String())
	}
	if rec := runtimeRequest(app.handler, "POST", path+"/tombstone", "writer", `{"reason":"withdraw"}`); rec.Code != 200 {
		t.Fatalf("tombstone: %d %s", rec.Code, rec.Body.String())
	}
	before = shardReads.Load()
	if rec := runtimeRequest(app.handler, "GET", path, "writer", ""); rec.Code != 404 || shardReads.Load() != before || rt.Capacity().UsedBytes != size {
		t.Fatal("tombstone disclosed or prematurely deleted canonical storage")
	}
}
