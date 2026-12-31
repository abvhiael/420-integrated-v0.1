package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	walletworker "github.com/420integrated/420-integrated/compute/worker"
	reefer "github.com/420integrated/420-integrated/reefer-review"
	rrclient "github.com/420integrated/420-integrated/reefer-review/client"
	"github.com/420integrated/420-integrated/reefer-review/walletgateway"
	account "github.com/420integrated/420-integrated/services/420id"
)

// Exercise the actual independent gateway, canonical RPC reader and EIP-191
// signing implementation through the executable's real HTTPS provider proxy.
// The RPC server is a deterministic finalized-chain fixture, not a deployed
// Identity420 or Names420 contract.
func TestRRR03CanonicalGatewayRuntimeAndGoClient(t *testing.T) {
	key, err := walletworker.NewSecp256k1ExecutionKey(bytes.Repeat([]byte{0x42}, 32))
	if err != nil {
		t.Fatal(err)
	}
	wallet := key.Address()
	profile := "0x" + strings.Repeat("3", 64)
	identity := "0x" + strings.Repeat("1", 40)
	names := "0x" + strings.Repeat("2", 40)
	block := "0x" + strings.Repeat("5", 64)
	var inactive, unavailable atomic.Bool
	word := func(n uint64) string { return fmt.Sprintf("%064x", n) }
	rpc := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if unavailable.Load() {
			w.WriteHeader(503)
			return
		}
		var q struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			w.WriteHeader(400)
			return
		}
		var result any
		switch q.Method {
		case "eth_chainId":
			result = "0x1a4"
		case "eth_getBlockByNumber":
			if len(q.Params) != 2 || string(q.Params[0]) != `"finalized"` {
				t.Error("non-finalized read")
				w.WriteHeader(400)
				return
			}
			result = map[string]string{"number": "0x100", "hash": block, "timestamp": fmt.Sprintf("0x%x", time.Now().Unix())}
		case "eth_getCode", "eth_call":
			if len(q.Params) != 2 {
				t.Error("missing block reference")
				w.WriteHeader(400)
				return
			}
			var ref map[string]any
			if json.Unmarshal(q.Params[1], &ref) != nil || ref["blockHash"] != block || ref["requireCanonical"] != true {
				t.Error("unbound finalized read")
				w.WriteHeader(400)
				return
			}
			if q.Method == "eth_getCode" {
				var address string
				_ = json.Unmarshal(q.Params[0], &address)
				switch address {
				case identity:
					result = "0x60016001"
				case names:
					result = "0x60026002"
				default:
					w.WriteHeader(400)
					return
				}
				break
			}
			var call map[string]string
			_ = json.Unmarshal(q.Params[0], &call)
			switch {
			case (call["to"] == identity || call["to"] == names) && call["data"] == "0x2ae9c600":
				result = "0x" + word(3)
			case call["to"] == identity && call["data"] == "0x52f33682"+profile[2:]:
				active := uint64(1)
				if inactive.Load() {
					active = 0
				}
				result = "0x" + strings.Repeat("0", 24) + wallet[2:] + word(0) + word(0) + word(0) + word(1) + word(1) + word(active)
			default:
				t.Error("unexpected canonical contract read")
				w.WriteHeader(400)
				return
			}
		default:
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": result})
	}))
	defer rpc.Close()
	gateway, err := walletgateway.New(walletgateway.Config{
		Origin: "https://reefer.example", ChainID: 420, Network: "local", RPCURL: rpc.URL,
		IdentityAddress: identity, IdentityCodeHash: "0xe3f692da70c47018a18623a0b9f5a3fa1536819c36d4377c27ec4bccfda58d02",
		NamesAddress: names, NamesCodeHash: "0xd2ee78b8bc95f6a8df6f94c6e4c0a49d77639f5b7697eaf06b0c6b6b38134766",
		Probe: walletgateway.RoleBinding{Profile: profile, Wallet: wallet},
	}, rpc.Client())
	if err != nil {
		t.Fatal(err)
	}
	handler, err := gateway.Handler(strings.Repeat("x", 32) + "identity")
	if err != nil {
		t.Fatal(err)
	}
	c, transport, _ := rrRuntimeFixtureWithIdentity(t, handler, profile, wallet)
	ctx := context.Background()
	runtime, err := composeRuntime(ctx, c, transport)
	if err != nil {
		t.Fatal(err)
	}
	app := httptest.NewTLSServer(runtime.handler)
	defer app.Close()
	client := rrclient.Client{BaseURL: app.URL, HTTP: app.Client()}
	cfg, err := client.WalletConfig(ctx)
	if err != nil || cfg.Protocol != reefer.WalletSessionProtocol || cfg.ChainID != 420 {
		t.Fatal("wallet configuration unavailable", err)
	}
	prove := func() string {
		t.Helper()
		challenge, err := client.BeginWalletSession(ctx, reefer.WalletSessionBegin{Wallet: wallet, Profile: profile, Kind: "eoa", Capability: reefer.CapabilityAuthor, ChainID: 420})
		if err != nil {
			t.Fatal(err)
		}
		signature, err := key.SignDigest(account.ApplicationWalletProofDigest(challenge.Message))
		if err != nil {
			t.Fatal(err)
		}
		grant, err := client.CompleteWalletSession(ctx, reefer.WalletSessionComplete{ChallengeID: challenge.ID, Signature: "0x" + hex.EncodeToString(signature)})
		if err != nil || grant.Subject != profile || grant.Wallet != wallet {
			t.Fatal("Wallet grant not bound to identity", err)
		}
		client.Session = rrclient.SessionTokenProviderFunc(func(context.Context) (string, error) { return grant.Token, nil })
		return grant.Token
	}
	prove()
	claims, err := client.WalletSessionStatus(ctx)
	if err != nil || !claims.Capabilities[reefer.CapabilityAuthor] {
		t.Fatal("canonical status rejected", err)
	}
	created, err := client.CreateDraft(ctx, reefer.CreateDraftRequest{IdempotencyKey: "rrr03-draft", Title: "Canonical identity draft", Body: "private draft", Visibility: reefer.VisibilityPrivate})
	if err != nil {
		t.Fatal(err)
	}
	data, ok := created["data"].(map[string]any)
	if !ok || data["author"] != profile {
		t.Fatal("publication author not bound to canonical profile")
	}
	id, _ := data["id"].(string)
	if id == "" {
		t.Fatal("draft identifier absent")
	}
	anonymous := rrclient.Client{BaseURL: app.URL, HTTP: app.Client()}
	if _, err := anonymous.GetPublication(ctx, id); err == nil {
		t.Fatal("anonymous private draft disclosed")
	}
	if _, err := client.GetPublication(ctx, id); err != nil {
		t.Fatal("owner private read failed", err)
	}
	inactive.Store(true)
	if _, err := client.GetPublication(ctx, id); err == nil {
		t.Fatal("inactive identity read accepted")
	}
	inactive.Store(false)
	unavailable.Store(true)
	if _, err := client.WalletSessionStatus(ctx); err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatal("identity outage not fail closed", err)
	}
	if _, err := anonymous.List(ctx, "", 10); err != nil {
		t.Fatal("anonymous list unavailable during Identity outage", err)
	}
	unavailable.Store(false)
	old := prove()
	prove()
	prior := client
	prior.Session = rrclient.SessionTokenProviderFunc(func(context.Context) (string, error) { return old, nil })
	if _, err := prior.WalletSessionStatus(ctx); err == nil {
		t.Fatal("previous session not replaced")
	}
	if err := client.EndWalletSession(ctx); err != nil {
		t.Fatal("logout unconfirmed", err)
	}
	if _, err := client.WalletSessionStatus(ctx); err == nil {
		t.Fatal("revoked credential accepted")
	}
}
