package mail

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net"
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

// Keep the encryption key outside the restored directory. Each body is
// authenticated against both its mailbox owner and its random object ID.
type r15Bodies struct {
	dir  string
	aead cipher.AEAD
}

func r15Store(dir, keyPath string) (PrivateBlobStore, error) {
	if keyPath == "" {
		return &secureBlobStore{}, nil
	}
	key, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &r15Bodies{dir, aead}, nil
}
func (b *r15Bodies) PrivateBlobSecurity() PrivateBlobSecurityProfile {
	return PrivateBlobSecurityProfile{EncryptedAtRest: true, ExternalKeyCustody: true, OwnerScopedAccess: true}
}
func (b *r15Bodies) path(owner, ref string) string {
	digest := sha256.Sum256([]byte(owner + "\x00" + ref))
	return filepath.Join(b.dir, "body-"+hex.EncodeToString(digest[:]))
}
func (b *r15Bodies) PutPrivate(_ context.Context, owner string, data []byte) (string, string, error) {
	random := make([]byte, 32+b.aead.NonceSize())
	if _, err := rand.Read(random); err != nil {
		return "", "", err
	}
	ref := hex.EncodeToString(random[:32])
	nonce := random[32:]
	sealed := b.aead.Seal(nil, nonce, data, []byte(owner+":"+ref))
	err := os.WriteFile(b.path(owner, ref), append(nonce, sealed...), 0600)
	return ref, privateBodyDigest(data), err
}
func (b *r15Bodies) GetPrivate(_ context.Context, owner, ref string) ([]byte, error) {
	raw, err := os.ReadFile(b.path(owner, ref))
	n := b.aead.NonceSize()
	if err != nil || len(raw) < n+b.aead.Overhead() {
		return nil, ErrPrivateBlobIntegrity
	}
	return b.aead.Open(nil, raw[:n], raw[n:], []byte(owner+":"+ref))
}
func (b *r15Bodies) DeletePrivate(_ context.Context, owner, ref string) error {
	return os.Remove(b.path(owner, ref))
}

// Account for quarantine without changing sender trust or spam thresholds.
// Only the owning mailbox may release an inspected generic notification.
func r15Review(s *Service, owners []string, want int, release bool) error {
	ctx := context.Background()
	held := 0
	for _, owner := range owners {
		page, err := s.Inbox(ctx, owner, "", 10)
		if err != nil {
			return err
		}
		quarantine, err := s.ListQuarantine(ctx, owner)
		if err != nil {
			return err
		}
		if len(page.Items)+len(quarantine) != want {
			return fmt.Errorf("incorrect durable mailbox count %d + %d", len(page.Items), len(quarantine))
		}
		held += len(quarantine)
		for _, record := range quarantine {
			if record.Sender != "notices.420" || record.Owner != owner || !strings.Contains(strings.Join(record.Reasons, ","), "DUPLICATE_CONTENT") {
				return fmt.Errorf("unexpected quarantine")
			}
			body, msg, err := s.ReadBody(ctx, owner, record.MessageID)
			if err != nil || msg.Subject != "Private 420BnB update" || string(body) != "Open 420BnB to review your private update." {
				return fmt.Errorf("invalid quarantined message")
			}
			if release {
				if _, err = s.ReleaseQuarantine(ctx, owner, record.MessageID); err != nil {
					return err
				}
			}
		}
	}
	if held != 2*want-(DuplicateSpamThreshold-1) {
		return fmt.Errorf("unexpected quarantine count %d", held)
	}
	fmt.Printf("R15.6 durable messages=%d quarantined=%d recipient review=%t\n", 2*want, held, release)
	return nil
}

type r15Probe struct{}

func (r15Probe) ChainID(context.Context) (uint64, error) { return 1, nil }
func (r15Probe) Ready(context.Context) error             { return nil }

// TestR15DeliveryChild runs a real service handler in an independently
// killable test executable. External provider and indexer remain disposable.
func TestR15DeliveryChild(t *testing.T) {
	role := os.Getenv("R15_CHILD_ROLE")
	if role == "" {
		t.Skip("child only")
	}
	if os.Getenv("R15_DISPOSABLE_DATABASE") != "yes" {
		t.Fatal("disposable database required")
	}
	var handler http.Handler
	var notify *testNotify
	switch role {
	case "mail":
		ids := testIDs{"notices.420": true, os.Getenv("R15_GUEST_420Mail"): true, os.Getenv("R15_HOST_420Mail"): true}
		notify = &testNotify{}
		blobs, err := r15Store(os.Getenv("R15_CHILD_STATE"), os.Getenv("R15_BODY_KEY_PATH"))
		if err != nil {
			t.Fatal(err)
		}
		svc, err := NewDurableService(ids, testPolicy{}, blobs, notify, filepath.Join(os.Getenv("R15_CHILD_STATE"), "mail.json"))
		if err != nil {
			t.Fatal(err)
		}
		handler = HTTPHandler{Service: svc}
	case "notifications":
		roots, err := x509.SystemCertPool()
		if err != nil {
			t.Fatal(err)
		}
		cert, err := os.ReadFile(os.Getenv("R15_CHILD_CERT"))
		if err != nil || !roots.AppendCertsFromPEM(cert) {
			t.Fatal("provider CA unavailable")
		}
		tr := http.DefaultTransport.(*http.Transport).Clone()
		tr.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
		http.DefaultTransport = tr
		svc, err := runtime.NewService(runtime.Config{ChainID: 1, IndexerURL: "https://indexer.test", ListenAddr: ":1", RequestTimeout: time.Second}, r15Probe{})
		if err != nil {
			t.Fatal(err)
		}
		if err = svc.Qualify(context.Background()); err != nil {
			t.Fatal(err)
		}
		handler = svc.Handler()
	default:
		t.Fatal("invalid child role")
	}
	var mu sync.Mutex
	mux := http.NewServeMux()
	mux.HandleFunc("/r15-process-ready", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, os.Getpid())
	})
	mux.HandleFunc("/r15-process-count", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if notify == nil {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, notify.Count())
	})
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		handler.ServeHTTP(w, r)
	}))
	srv := &http.Server{Addr: os.Getenv("R15_CHILD_ADDR"), Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	t.Fatal(srv.ListenAndServeTLS(os.Getenv("R15_CHILD_CERT"), os.Getenv("R15_CHILD_KEY")))
}

type r15Child struct {
	role, addr, cert, key string
	cmd                   *exec.Cmd
	client                *http.Client
}

func (c *r15Child) url() string { return "https://" + c.addr }

func (c *r15Child) start(state string) error {
	if c.cmd != nil {
		return fmt.Errorf("child already started")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "-test.run=^TestR15DeliveryChild$")
	cmd.Env = append(os.Environ(), "R15_CHILD_ROLE="+c.role, "R15_CHILD_ADDR="+c.addr, "R15_CHILD_CERT="+c.cert, "R15_CHILD_KEY="+c.key, "R15_CHILD_STATE="+state)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	c.cmd = cmd
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := c.client.Get(c.url() + "/r15-process-ready")
		if err == nil {
			body, readErr := io.ReadAll(resp.Body)
			resp.Body.Close()
			if readErr == nil && resp.StatusCode == 200 && string(body) == fmt.Sprint(cmd.Process.Pid) {
				fmt.Printf("R15.6 %s process ready pid=%d\n", c.role, cmd.Process.Pid)
				return nil
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = c.stop()
	return fmt.Errorf("%s child startup timed out", c.role)
}

func (c *r15Child) stop() error {
	if c.cmd == nil {
		return nil
	}
	cmd := c.cmd
	c.cmd = nil
	if err := cmd.Process.Kill(); err != nil && err != os.ErrProcessDone {
		return err
	}
	_ = cmd.Wait()
	c.client.CloseIdleConnections()
	if resp, err := c.client.Get(c.url() + "/r15-process-ready"); err == nil {
		resp.Body.Close()
		return fmt.Errorf("%s remained reachable after shutdown", c.role)
	}
	fmt.Printf("R15.6 %s process stopped pid=%d\n", c.role, cmd.Process.Pid)
	return nil
}

func TestR15CanonicalJournalDelivery(t *testing.T) {
	if os.Getenv("R15_DISPOSABLE_DATABASE") != "yes" || os.Getenv("R15_GUEST") == "" {
		t.Skip("requires provisioned isolated directory")
	}
	bridge := os.Getenv("R15_BRIDGE")
	unified := bridge != ""
	dir := t.TempDir()
	active := filepath.Join(dir, "active")
	if err := os.Mkdir(active, 0700); err != nil {
		t.Fatal(err)
	}
	var stateMu sync.Mutex
	guest, host := os.Getenv("R15_GUEST_420Mail"), os.Getenv("R15_HOST_420Mail")
	ids := testIDs{"notices.420": true, guest: true, host: true}
	if unified {
		ids[os.Getenv("R15_OTHER_420Mail")] = true
	}
	keyPath := ""
	if unified {
		keyPath = filepath.Join(dir, "mail.key")
		secret := make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(keyPath, secret, 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("R15_BODY_KEY_PATH", keyPath)
	}
	notify := &testNotify{}
	restart := func() *Service {
		blobs, err := r15Store(active, keyPath)
		if err != nil {
			t.Fatal(err)
		}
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
	var chain int64 = 1
	genesis := strings.Repeat("a", 64)
	if unified {
		var pins struct {
			Chain      int64
			Genesis    string
			Checkpoint map[string]any
			Messenger  map[string]any
		}
		if json.Unmarshal([]byte(os.Getenv("R15_PINS")), &pins) != nil || pins.Chain <= 0 {
			t.Fatal("invalid local EVM pins")
		}
		chain, genesis, checkpoint = pins.Chain, pins.Genesis, pins.Checkpoint
		services["messenger"] = pins.Messenger
	}
	manifest, _ := json.Marshal(map[string]any{"schema": "bnb-communication/v1", "environment": "test", "chain_id": chain, "genesis_hash": genesis, "checkpoint": checkpoint, "expires_at": time.Now().Unix() + 600, "registry_revision": 1, "services": services})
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
	certPath, tlsKeyPath := filepath.Join(dir, "tls.crt"), filepath.Join(dir, "tls.key")
	cert := provider.TLS.Certificates[0]
	keyBytes, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]}), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(tlsKeyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyBytes}), 0600); err != nil {
		t.Fatal(err)
	}
	makeChild := func(role string) *r15Child {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		addr := l.Addr().String()
		l.Close()
		child := &r15Child{role: role, addr: addr, cert: certPath, key: tlsKeyPath, client: &http.Client{Transport: provider.Client().Transport.(*http.Transport).Clone(), Timeout: time.Second}}
		t.Cleanup(func() {
			if err := child.stop(); err != nil {
				t.Error(err)
			}
		})
		if err := child.start(active); err != nil {
			t.Fatal(err)
		}
		return child
	}
	mailChild := makeChild("mail")
	noticeChild := makeChild("notifications")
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
		if unified && r.URL.Path == "/review" {
			if err := mailChild.stop(); err != nil {
				w.WriteHeader(500)
				return
			}
			blobs, err := r15Store(active, keyPath)
			if err == nil {
				var svc *Service
				svc, err = NewDurableService(ids, testPolicy{}, blobs, notify, filepath.Join(active, "mail.json"))
				if err == nil {
					err = r15Review(svc, []string{guest, host}, 3, true)
				}
			}
			if err != nil || mailChild.start(active) != nil {
				fmt.Println("recipient review failed", err)
				w.WriteHeader(500)
				return
			}
			w.WriteHeader(204)
			return
		}
		if unified && r.URL.Path == "/resume" {
			if active != filepath.Join(dir, "restored") || mailChild.start(active) != nil || noticeChild.start(active) != nil {
				w.WriteHeader(500)
				return
			}
			fmt.Println("R15.6 Mail and Notifications resumed on verified copies")
			w.WriteHeader(204)
			return
		}
		if unified && r.URL.Path == "/restart" {
			for _, c := range []*r15Child{mailChild, noticeChild} {
				if c.stop() != nil || c.start(active) != nil {
					w.WriteHeader(500)
					return
				}
			}
			w.WriteHeader(204)
			return
		}
		if active != filepath.Join(dir, "active") {
			w.WriteHeader(409)
			return
		}
		restored := filepath.Join(dir, "restored")
		if err := os.Mkdir(restored, 0700); err != nil {
			w.WriteHeader(500)
			return
		}
		// No service may be writing while its durable state is copied.
		resp, err := mailChild.client.Get(mailChild.url() + "/r15-process-count")
		if err != nil {
			w.WriteHeader(500)
			return
		}
		count, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		expected := "2"
		if unified {
			expected = fmt.Sprint(DuplicateSpamThreshold - 1)
		}
		if readErr != nil || resp.StatusCode != 200 || string(count) != expected {
			w.WriteHeader(500)
			return
		}
		if err := mailChild.stop(); err != nil {
			w.WriteHeader(500)
			return
		}
		if err := noticeChild.stop(); err != nil {
			w.WriteHeader(500)
			return
		}
		if unified {
			blobs, err := r15Store(active, keyPath)
			if err != nil {
				w.WriteHeader(500)
				return
			}
			svc, err := NewDurableService(ids, testPolicy{}, blobs, notify, filepath.Join(active, "mail.json"))
			if err == nil {
				err = r15Review(svc, []string{guest, host}, 2, false)
			}
			if err != nil {
				fmt.Println("pre-restore mailbox check failed", err)
				w.WriteHeader(500)
				return
			}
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
		if unified {
			w.WriteHeader(204)
			return
		}
		if err := mailChild.start(active); err != nil {
			w.WriteHeader(500)
			return
		}
		if err := noticeChild.start(active); err != nil {
			w.WriteHeader(500)
			return
		}
		fmt.Println("R15.6 independent Mail and Notifications processes restarted against restored durable state")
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
		"R15_MAIL_URL="+mailChild.url(), "R15_NOTIFICATIONS_URL="+noticeChild.url(),
		"R15_TLS_CERT="+base64.StdEncoding.EncodeToString(provider.Certificate().Raw),
	)
	if unified {
		// Exchange only the signed configuration over a private temporary file.
		settings := map[string]string{}
		for _, item := range cmd.Env {
			k, v, _ := strings.Cut(item, "=")
			if strings.HasPrefix(k, "BNB_COMMUNICATION_") || strings.HasPrefix(k, "R15_RESTORE_") || k == "R15_MAIL_URL" || k == "R15_NOTIFICATIONS_URL" || k == "R15_TLS_CERT" {
				settings[k] = v
			}
		}
		settings["BNB_COMMUNICATION_CHAIN_ID"] = fmt.Sprint(chain)
		settings["BNB_COMMUNICATION_GENESIS_HASH"] = genesis
		raw, err := json.Marshal(settings)
		if err != nil || os.WriteFile(bridge+".tmp", raw, 0600) != nil || os.Rename(bridge+".tmp", bridge) != nil {
			t.Fatal("configuration handoff failed")
		}
		var action string
		if _, err := fmt.Fscanln(os.Stdin, &action); err != nil || action != "verify" {
			t.Fatal("browser interrupted")
		}
		stateMu.Lock()
		defer stateMu.Unlock()
		if active != filepath.Join(dir, "restored") {
			t.Fatal("missing restoration")
		}
		counts := map[string]int{}
		files, err := filepath.Glob(filepath.Join(active, "provider-*"))
		if err != nil || len(files) != 6 {
			t.Fatal("unexpected provider count", len(files))
		}
		for _, file := range files {
			data, err := os.ReadFile(file)
			var payload map[string]string
			if err != nil || json.Unmarshal(data, &payload) != nil || len(payload) != 3 || payload["template"] != "private_update" {
				t.Fatal("provider disclosure")
			}
			counts[payload["destination"]]++
		}
		for role, want := range map[string]int{"GUEST": 3, "HOST": 3, "OTHER": 0} {
			recipient := os.Getenv("R15_" + role + "_420Mail")
			page, err := restart().Inbox(context.Background(), recipient, "", 10)
			if err != nil || len(page.Items) != want || counts[os.Getenv("R15_"+role+"_420Notifications")] != want {
				t.Fatal("delivery mismatch", role, len(page.Items), err)
			}
			for _, item := range page.Items {
				body, _, err := restart().ReadBody(context.Background(), recipient, item.ID)
				if err != nil || string(body) != "Open 420BnB to review your private update." {
					t.Fatal("private body unavailable or unexpected")
				}
				if item.Subject != "Private 420BnB update" || item.Recipient != recipient || item.Sender != "notices.420" {
					t.Fatal("mail disclosure")
				}
			}
			fmt.Printf("R15.6 durable %s mailbox=%d provider=%d\n", role, want, want)
		}
		return
	}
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
	if active != filepath.Join(dir, "restored") || err != nil || len(files) != 2 {
		t.Fatal("duplicate or missing canonical delivery")
	}
}
