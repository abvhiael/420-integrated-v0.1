package qualification

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appapi "github.com/420integrated/420-integrated/appstore/api"
	"github.com/420integrated/420-integrated/appstore/catalog"
	"github.com/420integrated/420-integrated/appstore/registry"
	appwallet "github.com/420integrated/420-integrated/appstore/wallet"
	indexerapi "github.com/420integrated/420-integrated/indexer/api"
	"github.com/420integrated/420-integrated/indexer/decoder"
	"github.com/420integrated/420-integrated/indexer/ingest"
	"github.com/420integrated/420-integrated/indexer/model"
	"github.com/420integrated/420-integrated/indexer/rpc"
	"github.com/420integrated/420-integrated/indexer/store"
	"github.com/420integrated/420-integrated/indexer/version"
)

func TestLocalProtocolRegistrySnapshot(t *testing.T) {
	if os.Getenv("APPSTORE_QUALIFY_REGISTRY") != "1" {
		t.Skip("set APPSTORE_QUALIFY_REGISTRY=1 to run with Anvil and Cast")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()
	dir := t.TempDir()
	rpcURL := startAnvil(t, ctx)
	address := decoder.ProtocolRegistryCanonicalAddress420
	var artifact struct {
		DeployedBytecode string
		RuntimeCodeHash  string
		SourceBlobSHA1   string
		Constructor      struct{ Arguments map[string]string }
	}
	raw := read(t, "../../contracts/artifacts/ProtocolRegistry.json")
	if err := json.Unmarshal(raw, &artifact); err != nil {
		t.Fatal(err)
	}
	source := read(t, "../../contracts/src/apps/ProtocolRegistry.sol")
	blob := append([]byte(fmt.Sprintf("blob %d\x00", len(source))), source...)
	if got := fmt.Sprintf("%x", sha1.Sum(blob)); got != artifact.SourceBlobSHA1 {
		t.Fatalf("ProtocolRegistry artifact source mismatch: %s", got)
	}
	cast := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, "cast", append(args, "--rpc-url", rpcURL)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("cast %s: %v\n%s", args[0], err, out)
		}
		return strings.TrimSpace(string(out))
	}
	cast("rpc", "anvil_setCode", address, artifact.DeployedBytecode)
	governance := artifact.Constructor.Arguments["timelock_"]
	cast("rpc", "anvil_setBalance", governance, "0x1000000000000000000")
	cast("rpc", "anvil_impersonateAccount", governance)
	hash := "0x" + strings.Repeat("a", 64)
	for _, fixture := range []struct{ name, kind string }{{"420/service/appstore/v1", "2"}, {"420/service/indexer/v1", "6"}} {
		id, err := exec.CommandContext(ctx, "cast", "keccak", fixture.name).Output()
		if err != nil {
			t.Fatal(err)
		}
		serviceID := strings.TrimSpace(string(id))
		// Approve a fixture ID where the release contract does not preapprove it.
		if cast("call", address, "isGenesisCanonicalServiceId(bytes32)(bool)", serviceID) == "false" {
			cast("send", "--unlocked", "--from", governance, address, "approveServiceId(bytes32,bytes32)", serviceID, hash)
		}
		cast("send", "--unlocked", "--from", governance, address,
			"publishRegisteredService(bytes32,address,bytes32,uint32,bool,uint8,bytes32,bytes32,bytes32)",
			serviceID, address, hash, "1", "true", fixture.kind, hash, hash, hash)
	}
	cast("rpc", "anvil_mine", "0x4")

	rpcClient := rpc.NewClient(rpcURL, time.Second)
	genesis, err := rpcClient.BlockByTag(ctx, 420, "0x0", model.FinalityFinalized, version.Schema)
	if err != nil {
		t.Fatal(err)
	}
	binding := model.RegistryBinding{
		ChainID: 420, GenesisHash: genesis.Hash, RegistryAddress: address,
		RegistryRuntimeHash: artifact.RuntimeCodeHash, FinalityMode: model.RPCFinalized,
	}
	indexPath := filepath.Join(dir, "index.json")
	cataloguePath := filepath.Join(dir, "catalogue.json")

	openIndexer := func() (*store.FileStore, *indexerapi.StoreBackend) {
		t.Helper()
		db, err := store.NewFileStore(indexPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := ingest.New(420, version.Schema, rpcClient, db).CatchUp(ctx); err != nil {
			t.Fatal(err)
		}
		backend := indexerapi.NewStoreBackend(db, nil)
		if err := backend.ConfigureRegistrySnapshot(binding, rpcClient); err != nil {
			t.Fatal(err)
		}
		return db, backend
	}

	bootstrap := func(url string) (catalog.Document, error) {
		t.Helper()
		source, err := registry.NewBoundIndexerSource(url, binding, rpcClient, 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		db, err := catalog.Open(cataloguePath)
		if err != nil {
			t.Fatal(err)
		}
		lifecycle, err := catalog.NewLifecycle(db, source, 420, address)
		if err != nil {
			t.Fatal(err)
		}
		if err := lifecycle.Bootstrap(ctx); err != nil {
			return catalog.Document{}, err
		}
		doc, _ := lifecycle.Snapshot()
		return doc, nil
	}

	db, backend := openIndexer()
	server := httptest.NewServer(indexerapi.NewServer(backend).Handler())
	first, err := bootstrap(server.URL)
	if err != nil || len(first.Versions) != 2 || first.Checkpoint.RegistryBinding != binding {
		t.Fatalf("bootstrap from real Indexer: %+v, %v", first, err)
	}
	views, err := appapi.ComposeApplications(first, 420, appapi.CompositionInputs{SchemaVersion: appapi.CompositionInputsSchemaVersion})
	if err != nil || len(views) != 1 || !views[0].Listing.Canonical.Active || views[0].Listing.Canonical.ComponentType != 2 {
		t.Fatalf("public application admission: %+v, %v", views, err)
	}
	original := read(t, cataloguePath)
	server.Close()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, backend = openIndexer()
	defer db.Close()
	server = httptest.NewServer(indexerapi.NewServer(backend).Handler())
	defer server.Close()
	if _, err := bootstrap(server.URL); err != nil || !bytes.Equal(original, read(t, cataloguePath)) {
		t.Fatalf("restart changed the canonical catalogue: %v", err)
	}

	wrongHash := "0x" + strings.Repeat("f", 64)
	for _, scenario := range []struct {
		name   string
		mutate func(*model.RegistrySnapshot)
	}{
		{"wrong-genesis", func(s *model.RegistrySnapshot) { s.GenesisHash = wrongHash }},
		{"wrong-runtime", func(s *model.RegistrySnapshot) { s.RegistryRuntimeHash = wrongHash }},
		{"mixed-checkpoint", func(s *model.RegistrySnapshot) { s.Logs[0].BlockNumber = s.FinalizedBlock + 1 }},
		{"replaced-event-block", func(s *model.RegistrySnapshot) {
			height := s.Logs[0].BlockNumber
			for i := range s.Logs {
				if s.Logs[i].BlockNumber == height {
					s.Logs[i].BlockHash = wrongHash
				}
			}
		}},
		{"replaced-finalized-block", func(s *model.RegistrySnapshot) { s.FinalizedHash = wrongHash }},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			snapshot, err := backend.FinalizedRegistrySnapshot(ctx)
			if err != nil {
				t.Fatal(err)
			}
			scenario.mutate(&snapshot)
			modified := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode(indexerapi.ReadResponse[model.RegistrySnapshot]{Data: snapshot})
			}))
			defer modified.Close()
			if _, err := bootstrap(modified.URL); err == nil {
				t.Fatal("invalid snapshot was accepted")
			}
			if !bytes.Equal(original, read(t, cataloguePath)) {
				t.Fatal("rejected snapshot mutated the durable catalogue")
			}
		})
	}
	// Use the real AppStore-generated fragment and the production Wallet
	// resolver against the same deployed Registry over execution RPC.
	serviceID := views[0].Listing.Canonical.ServiceID
	release := appwallet.Release{ServiceID: serviceID, Version: 1, Origin: "https://apps.example.org", URL: "https://apps.example.org/launch"}
	walletConfig, err := json.Marshal(map[string]any{
		"network": map[string]any{"chainId": 420},
		"appstoreLaunch": map[string]any{
			"schema": "420-appstore-launch-v1", "chainId": 420, "registryAddress": address,
			"genesisHash": genesis.Hash, "registryRuntimeHash": artifact.RuntimeCodeHash,
			"releases": []appwallet.Release{release},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	releaseConfig, err := json.Marshal(map[string]any{
		"schema": "420-appstore-launch-v1", "chainId": 420, "releases": []appwallet.Release{release},
	})
	if err != nil {
		t.Fatal(err)
	}
	policyPath := filepath.Join(dir, "launch-policy.json")
	if err := os.WriteFile(policyPath, releaseConfig, 0o600); err != nil {
		t.Fatal(err)
	}
	policy, err := appwallet.LoadLaunchPolicy(policyPath, "https://wallet.example.org/appstore-launch.html", 420)
	if err != nil {
		t.Fatal(err)
	}
	launchViews, err := appapi.ComposeApplications(first, 420, appapi.CompositionInputs{
		SchemaVersion: appapi.CompositionInputsSchemaVersion, LaunchPolicy: policy,
	})
	if err != nil || len(launchViews) != 1 {
		t.Fatalf("launch composition: %v", err)
	}
	handoff, err := url.Parse(launchViews[0].Wallet.URI)
	if err != nil || handoff.Fragment == "" {
		t.Fatalf("Wallet handoff: %v", err)
	}
	walletReview := func(want string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, "node", "--input-type=module", "-e", `
import { parseAppStoreLaunch, resolveAppStoreLaunch } from '../../wallet/web/core/appstore-launch.js';
const [endpoint, handoff, config, expected] = process.argv.slice(1);
let id = 0;
const rpc = async (method, params) => {
  const response = await fetch(endpoint, {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ jsonrpc: '2.0', id: ++id, method, params }),
  });
  const result = await response.json();
  if (result.error) throw new Error(result.error.message);
  return result.result;
};
try {
  const route = await resolveAppStoreLaunch(parseAppStoreLaunch(new URL(handoff).hash), JSON.parse(config), rpc);
  if (expected !== 'pass' || route.url !== 'https://apps.example.org/launch') throw new Error('Unexpected Wallet continuation');
} catch (error) {
  if (expected === 'pass' || !error.message.includes(expected)) throw error;
}
`, rpcURL, handoff.String(), string(walletConfig), want)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Wallet review (%s): %v\n%s", want, err, out)
		}
	}
	t.Run("wallet-active-release", func(t *testing.T) { walletReview("pass") })
	t.Run("wallet-deprecated-release", func(t *testing.T) {
		cast("send", "--unlocked", "--from", governance, address, "deprecateService(bytes32)", serviceID)
		walletReview("inactive or deprecated")
	})
	t.Run("wallet-superseded-release", func(t *testing.T) {
		cast("send", "--unlocked", "--from", governance, address,
			"publishRegisteredService(bytes32,address,bytes32,uint32,bool,uint8,bytes32,bytes32,bytes32)",
			serviceID, address, hash, "2", "true", "2", hash, hash, hash)
		walletReview("superseded")
	})

	checkpoint := first.Checkpoint
	checkpoint.RegistryRuntimeHash = wrongHash
	if err := rpcClient.VerifyRegistryCheckpoint(ctx, checkpoint); err == nil || !strings.Contains(err.Error(), "runtime hash mismatch") {
		t.Fatalf("RPC did not reject wrong Registry runtime: %v", err)
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func startAnvil(t *testing.T, ctx context.Context) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	cmd := exec.CommandContext(ctx, "anvil", "--host", "127.0.0.1", "--port", fmt.Sprint(port), "--chain-id", "420", "--slots-in-an-epoch", "1")
	var logs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &logs, &logs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if t.Failed() {
			t.Log(logs.String())
		}
	})
	url := fmt.Sprintf("http://127.0.0.1:%d", port)
	client := rpc.NewClient(url, 200*time.Millisecond)
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		if id, err := client.ChainID(); err == nil && id == 420 {
			return url
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("local Anvil did not start")
	return ""
}
