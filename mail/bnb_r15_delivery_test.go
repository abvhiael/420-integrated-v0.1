package mail

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/internal/bnbnotice"
	runtime "github.com/420integrated/420-integrated/notifications/runtime"
)

type r15Probe struct{}

func (r15Probe) ChainID(context.Context) (uint64, error) { return 1, nil }
func (r15Probe) Ready(context.Context) error             { return nil }

func TestR15CanonicalJournalDelivery(t *testing.T) {
	if os.Getenv("R15_DISPOSABLE_DATABASE") != "yes" || os.Getenv("R15_GUEST") == "" {
		t.Skip("requires provisioned isolated directory")
	}
	dir := t.TempDir()
	active := filepath.Join(dir, "active")
	if err := os.Mkdir(active, 0700); err != nil {
		t.Fatal(err)
	}
	var stateMu sync.Mutex
	guest, host := os.Getenv("R15_GUEST_420Mail"), os.Getenv("R15_HOST_420Mail")
	ids := testIDs{"notices.420": true, guest: true, host: true}
	blobs, notify := &secureBlobStore{}, &testNotify{}
	restart := func() *Service {
		s, err := NewDurableService(ids, testPolicy{}, blobs, notify, filepath.Join(active, "mail.json"))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	providerPub, providerKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	provider := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stateMu.Lock()
		defer stateMu.Unlock()
		data, err := io.ReadAll(io.LimitReader(r.Body, 4096))
		var req map[string]string
		if err != nil || json.Unmarshal(data, &req) != nil || req["id"] != r.Header.Get("Idempotency-Key") || len(req["id"]) != 64 || r.Header.Get("Authorization") != "Bearer "+strings.Repeat("p", 32) {
			w.WriteHeader(400)
			return
		}
		if req["destination"] != os.Getenv("R15_GUEST_420Notifications") && req["destination"] != os.Getenv("R15_HOST_420Notifications") {
			w.WriteHeader(403)
			return
		}
		if len(req) != 3 || req["template"] != "private_update" {
			w.WriteHeader(400)
			return
		}
		p := filepath.Join(active, "provider-"+hex.EncodeToString([]byte(req["id"])))
		if old, err := os.ReadFile(p); err == nil {
			if string(old) != string(data) {
				w.WriteHeader(409)
				return
			}
		} else if err := os.WriteFile(p, data, 0600); err != nil {
			w.WriteHeader(500)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"Status": "delivered", "Signature": ed25519.Sign(providerKey, append(data, []byte("\ndelivered")...))})
	}))
	defer provider.Close()
	previous := http.DefaultTransport
	http.DefaultTransport = provider.Client().Transport
	defer func() { http.DefaultTransport = previous }()
	n, err := runtime.NewService(runtime.Config{ChainID: 1, IndexerURL: "https://indexer.test", ListenAddr: ":1", RequestTimeout: time.Second}, r15Probe{})
	if err != nil {
		t.Fatal(err)
	}
	if err := n.Qualify(context.Background()); err != nil {
		t.Fatal(err)
	}
	services := map[string]any{}
	configs := map[string]bnbnotice.Config{}
	for _, service := range []string{"420Messenger", "420Mail", "420Notifications"} {
		pub, key, err := ed25519.GenerateKey(nil)
		if err != nil {
			t.Fatal(err)
		}
		services[map[string]string{"420Messenger": "messenger", "420Mail": "mail", "420Notifications": "notifications"}[service]] = map[string]any{"identity": service, "origin": "https://" + strings.ToLower(service) + ".test", "api_version": 1, "key_id": "fixture", "revoked": false, "receipt_key": base64.StdEncoding.EncodeToString(pub)}
		configs[service] = bnbnotice.Config{Service: service, KeyID: "fixture", Credential: strings.Repeat("c", 32), Sender: "notices.420", ProviderURL: provider.URL, ProviderCredential: strings.Repeat("p", 32), SigningSeed: key.Seed(), ProviderReceiptKey: providerPub, DirectoryDSN: os.Getenv("R15_TEST_DIRECTORY_DSN"), Expires: time.Now().Unix() + 600}
	}
	checkpoint := map[string]any{"height": 1, "hash": strings.Repeat("b", 64), "finality": "finalized"}
	manifest, _ := json.Marshal(map[string]any{"schema": "bnb-communication/v1", "environment": "test", "chain_id": 1, "genesis_hash": strings.Repeat("a", 64), "checkpoint": checkpoint, "expires_at": time.Now().Unix() + 600, "registry_revision": 1, "services": services})
	digest := sha256.Sum256(manifest)
	for _, name := range []string{"420Mail", "420Notifications"} {
		cfg := configs[name]
		cfg.Manifest = hex.EncodeToString(digest[:])
		raw, _ := json.Marshal(cfg)
		p := "/run/secrets/" + name + "-bnb.json"
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Remove(p) })
		if _, err := f.Write(raw); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	mailServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stateMu.Lock()
		defer stateMu.Unlock()
		HTTPHandler{Service: restart()}.ServeHTTP(w, r)
	}))
	defer mailServer.Close()
	notices := httptest.NewTLSServer(n.Handler())
	defer notices.Close()
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	cp, _ := json.Marshal(checkpoint)
	// Test-only control endpoint: quiesce actual service handlers and switch
	// to the restored durable state before retrying pending deliveries.
	control := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer "+hex.EncodeToString(digest[:]) {
			w.WriteHeader(403)
			return
		}
		stateMu.Lock()
		defer stateMu.Unlock()
		if active != filepath.Join(dir, "active") {
			w.WriteHeader(409)
			return
		}
		restored := filepath.Join(dir, "restored")
		if err := os.Mkdir(restored, 0700); err != nil {
			w.WriteHeader(500)
			return
		}
		entries, err := os.ReadDir(active)
		if err != nil {
			w.WriteHeader(500)
			return
		}
		for _, entry := range entries {
			if entry.IsDir() {
				w.WriteHeader(500)
				return
			}
			data, err := os.ReadFile(filepath.Join(active, entry.Name()))
			if err != nil {
				w.WriteHeader(500)
				return
			}
			if err := os.WriteFile(filepath.Join(restored, entry.Name()), data, 0600); err != nil {
				w.WriteHeader(500)
				return
			}
			check, err := os.ReadFile(filepath.Join(restored, entry.Name()))
			if err != nil || sha256.Sum256(data) != sha256.Sum256(check) {
				w.WriteHeader(500)
				return
			}
		}
		active = restored
		w.WriteHeader(204)
	}))
	defer control.Close()
	cmd := exec.Command("python", "-u", "../services/420bnb/tests/r15_delivery_canonical.py")
	cmd.Env = append(os.Environ(),
		"BNB_ENV=test", "PYTHONPATH=../services/420bnb",
		"BNB_COMMUNICATION_CHAIN_ID=1", "BNB_COMMUNICATION_GENESIS_HASH="+strings.Repeat("a", 64),
		"BNB_COMMUNICATION_CHECKPOINT="+string(cp),
		"BNB_COMMUNICATION_MANIFEST="+base64.StdEncoding.EncodeToString(manifest),
		"BNB_COMMUNICATION_SIGNATURE="+base64.StdEncoding.EncodeToString(ed25519.Sign(key, manifest)),
		"BNB_COMMUNICATION_APPROVAL_KEY="+base64.StdEncoding.EncodeToString(pub),
		"R15_RESTORE_CONTROL="+control.URL, "R15_RESTORE_TOKEN="+hex.EncodeToString(digest[:]),
		"R15_MAIL_URL="+mailServer.URL, "R15_NOTIFICATIONS_URL="+notices.URL,
		"R15_TLS_CERT="+base64.StdEncoding.EncodeToString(mailServer.Certificate().Raw),
	)
	out, err := cmd.CombinedOutput()
	t.Log(string(out))
	if err != nil {
		t.Fatal(err)
	}
	for _, recipient := range []string{guest, host} {
		page, err := restart().Inbox(context.Background(), recipient, "", 10)
		if err != nil || len(page.Items) != 1 {
			t.Fatal(fmt.Sprintf("mailbox %s: %d %v", recipient, len(page.Items), err))
		}
	}
	files, err := filepath.Glob(filepath.Join(active, "provider-*"))
	if active != filepath.Join(dir, "restored") || err != nil || len(files) != 2 || notify.Count() != 2 {
		t.Fatal("duplicate or missing canonical delivery")
	}
}
