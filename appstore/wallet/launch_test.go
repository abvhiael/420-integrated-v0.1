package wallet

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/420integrated/420-integrated/indexer/model"
)

func TestBoundLaunchPinsAndMissingReceiver(t *testing.T) {
	id := "0x" + strings.Repeat("a", 64)
	checkpoint := model.RegistryCheckpoint{
		RegistryBinding: model.RegistryBinding{
			ChainID: 420, GenesisHash: id, RegistryAddress: "0x" + strings.Repeat("a", 40),
			RegistryRuntimeHash: id, FinalityMode: model.RPCFinalized,
		},
		FinalizedBlock: 9, FinalizedHash: id,
	}
	pin := filepath.Join(t.TempDir(), "release.json")
	data := `{"schema":"420-appstore-launch-v1","chainId":420,"releases":[{"serviceId":"` + id +
		`","version":2,"origin":"https://app.example.org","url":"https://app.example.org/path"}]}`
	if err := os.WriteFile(pin, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	missing, err := LoadLaunchPolicy(pin, "", 420)
	if err != nil || missing.URI(checkpoint, id, 2) != "" {
		t.Fatalf("missing receiver must disable launch: %v", err)
	}
	policy, err := LoadLaunchPolicy(pin, "https://wallet.example.org/appstore-launch.html", 420)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(policy.URI(checkpoint, id, 2))
	if err != nil {
		t.Fatal(err)
	}
	q, err := url.ParseQuery(u.Fragment)
	if err != nil || len(q) != 6 || q.Get("destination") != "https://app.example.org/path" ||
		q.Get("version") != "2" || q.Get("chainId") != "420" || q.Get("checkpoint") != "9" ||
		q.Get("serviceId") != id || q.Get("blockHash") != id || u.RawQuery != "" {
		t.Fatalf("unexpected Wallet context: %s, %v", u, err)
	}
	if policy.URI(checkpoint, id, 1) != "" {
		t.Fatal("superseded release pin generated a URL")
	}
	if _, err := LoadLaunchPolicy(pin, "https://wallet.example.org/other.html", 420); err == nil {
		t.Fatal("unsupported Wallet receiver allowed")
	}
}

func TestWalletReceiverDiscoveryRequiresSupportedPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/appstore-launch.html":
			_, _ = w.Write([]byte(ReceiverMarker))
		case "/redirect":
			http.Redirect(w, r, "/appstore-launch.html", http.StatusFound)
		case "/fallback":
			_, _ = w.Write([]byte("<html>Other Wallet page</html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	for _, tc := range []struct {
		path      string
		available bool
	}{
		{"/appstore-launch.html", true}, {"/redirect", false}, {"/fallback", false}, {"/absent", false},
	} {
		receiver, err := url.Parse(server.URL + tc.path)
		if err != nil {
			t.Fatal(err)
		}
		policy := &LaunchPolicy{receiver: receiver, releases: map[string]Release{"test": {}}}
		if got := policy.Available(context.Background()); got != tc.available {
			t.Errorf("%s availability=%v, want %v", tc.path, got, tc.available)
		}
	}
}
