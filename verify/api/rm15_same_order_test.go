//go:build doobr_rm15_integration

package api

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/verify/compiler"
	"github.com/420integrated/420-integrated/verify/evidence"
	"github.com/420integrated/420-integrated/verify/matcher"
	"github.com/420integrated/420-integrated/verify/processor"
	"github.com/420integrated/420-integrated/verify/store"
	"github.com/420integrated/420-integrated/verify/submission"
)

func TestRM15ActualVerifyAndSameOrder(t *testing.T) {
	if os.Getenv("RM15_LOCAL_EVM") != "1" {
		t.Fatal("isolated local EVM required")
	}
	root, bin := filepath.Dir(os.Getenv("RM15_SOLC")), filepath.Base(os.Getenv("RM15_SOLC"))
	version := "0.8.24+commit.e11b9ed9"
	catalog, e := compiler.NewCatalog(root, []compiler.Release{{Version: version, SHA256: os.Getenv("RM15_SOLC_SHA256"), Binary: bin}})
	if e != nil {
		t.Fatal(e)
	}
	worker, e := compiler.NewWorker(catalog, compiler.Limits{MaxInputBytes: 2 << 20, MaxOutputBytes: 8 << 20, Timeout: 40 * time.Second})
	if e != nil {
		t.Fatal(e)
	}
	sources := map[string]string{}
	for _, p := range []string{"src/apps/Identity420.sol", "src/system/SystemAccess.sol", "src/interfaces/I420System.sol", "src/interfaces/genesis/IIdentityCredential420.sol", "src/interfaces/genesis/Types420.sol"} {
		raw, e := os.ReadFile(filepath.Join("../../contracts", p))
		if e != nil {
			t.Fatal(e)
		}
		sources[p] = string(raw)
	}
	account := strings.TrimPrefix(os.Getenv("RM15_ANVIL_ACCOUNT"), "0x")
	if len(account) != 40 {
		t.Fatal("local deployer account missing")
	}
	sub, e := submission.NewMultiFile(sources, submission.BuildSettings{CompilerVersion: version, OptimizerEnabled: true, OptimizerRuns: 200, EVMVersion: "cancun", ViaIR: true, MetadataHashMode: "ipfs", ConstructorArgsKnown: true, ConstructorArguments: "0x" + strings.Repeat("0", 24) + account})
	if e != nil {
		t.Fatal(e)
	}
	sub.TargetSource = "src/apps/Identity420.sol"
	sub.TargetContract = "Identity420"
	sub.PublicationRequested = true
	build, e := worker.Compile(context.Background(), sub)
	if e != nil {
		t.Fatal(e)
	}
	if !build.HasImmutables || !build.ImmutableConstructorReplay {
		t.Fatal("actual Identity420 immutable replay required")
	}
	dir := t.TempDir()
	material := filepath.Join(dir, "identity.json")
	raw, e := json.Marshal(map[string]any{"creation": build.CreationBytecode, "submission": sub})
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(material, raw, 0600); e != nil {
		t.Fatal(e)
	}
	db, e := store.Open(filepath.Join(dir, "records"))
	if e != nil {
		t.Fatal(e)
	}
	chain, e := evidence.NewRPCClient("http://127.0.0.1:8545")
	if e != nil {
		t.Fatal(e)
	}
	proc, e := processor.New(chain, worker, db)
	if e != nil {
		t.Fatal(e)
	}
	svc, e := New(db, proc)
	if e != nil {
		t.Fatal(e)
	}
	server := httptest.NewTLSServer(svc.Handler())
	defer server.Close()
	cert := filepath.Join(dir, "cert.pem")
	if e = os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); e != nil {
		t.Fatal(e)
	}
	binary := os.Getenv("RM15_COMPLIANCE_TEST")
	if !filepath.IsAbs(binary) {
		t.Fatal("compiled Compliance test required")
	}
	cmd := exec.Command(binary, "-test.run=^TestRM15UnifiedActualComplianceAndNotifications$", "-test.v", "-test.timeout=5m")
	cmd.Dir = "../../services/complianceauth"
	cmd.Env = append(os.Environ(), "RM15_VERIFY_CERT="+cert, "RM15_VERIFY_URL="+server.URL, "RM15_IDENTITY_BUILD="+material, "RM15_SAME_ORDER=1")
	output, e := cmd.CombinedOutput()
	t.Log(string(output))
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(output), "RM15_ACTUAL_IDENTITY_VERIFY_CREDENTIAL_PASS") || !strings.Contains(string(output), "SAME_ORDER actual financial") {
		t.Fatal("missing positive same-order evidence")
	}
	bindings := db.Bindings()
	if len(bindings) != 1 {
		t.Fatal("expected one actual verified deployment", bindings)
	}
	// Restart verifies persisted exact replay, source/build commitments and classification.
	restored, e := store.Open(filepath.Join(dir, "records"))
	if e != nil {
		t.Fatal(e)
	}
	record, ok := restored.Latest(bindings[0])
	if !ok || string(record.Classification.Class) != "FULL_MATCH" {
		t.Fatal("persisted FULL_MATCH missing")
	}
	// Mutate the exact live observed bytecode, constructor and value independently.
	for _, tc := range []string{"runtime", "creation", "nonzero-value", "missing-value"} {
		bad := record.Deployment
		creation := *bad.Creation
		bad.Creation = &creation
		switch tc {
		case "runtime":
			i := strings.Index(bad.RuntimeBytecode[2:], account) + 2
			if i < 2 {
				t.Fatal("deployed immutable account not located")
			}
			replacement := "0"
			if bad.RuntimeBytecode[i] == '0' {
				replacement = "1"
			}
			bad.RuntimeBytecode = bad.RuntimeBytecode[:i] + replacement + bad.RuntimeBytecode[i+1:]
		case "creation":
			i := len(creation.CreationBytecode) - 1
			replacement := "0"
			if creation.CreationBytecode[i] == '0' {
				replacement = "1"
			}
			creation.CreationBytecode = creation.CreationBytecode[:i] + replacement
		case "nonzero-value":
			creation.TransactionValue = "0x1"
		case "missing-value":
			creation.TransactionValue = ""
		}
		if string(matcher.Classify(bad, record.Build, record.Submission, record.Build.HasImmutables).Class) == "FULL_MATCH" {
			t.Fatalf("invalid constructor evidence accepted: %s", tc)
		}
	}
	t.Log("RM15_ACTUAL_VERIFY_RESTART_AND_NEGATIVES_PASS")
}
