package mail

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/420integrated/420-integrated/notifications/delivery"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestSB08ShutterBudMailDelivery(t *testing.T) {
	ctx := context.Background()
	s, _ := testService()
	path := filepath.Join(t.TempDir(), "mail.json")
	store, e := OpenDurableStore(path)
	if e != nil {
		t.Fatal(e)
	}
	s.Store = store
	event := "01234567-1234-4123-8123-012345678901"
	recipient := "01234567-1234-4123-8123-012345678902"
	sourceSecret := strings.Repeat("s", 40)
	secret := strings.Repeat("n", 40)
	seed := bytes.Repeat([]byte{4}, 32)
	var approved atomic.Bool
	approved.Store(true)
	source := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q sbMailSourceRequest
		if r.Header.Get("Authorization") != "Bearer "+sourceSecret || json.NewDecoder(r.Body).Decode(&q) != nil || q.EventID != event || q.Channel != "email" {
			w.WriteHeader(403)
			return
		}
		a := sbMailApproval{Request: q, Approved: approved.Load()}
		if a.Approved {
			a.Recipient = recipient
		}
		_ = json.NewEncoder(w).Encode(a)
	}))
	defer source.Close()
	dest := "bob.420"
	cfg := ShutterBudMailConfig{Credential: secret, SourceCredential: sourceSecret, SourceURL: source.URL + "/api/v1/internal/notice-source", Sender: "alice.420", SigningSeed: seed, Resolve: func(_ context.Context, id string) (string, bool, error) { return dest, id == recipient, nil }}
	h, e := NewShutterBudMailHandler(s, cfg, source.Client())
	if e != nil {
		t.Fatal(e)
	}
	k, e := delivery.DeterministicKey("shutterbud:email", event, "420notifications", recipient)
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256([]byte(k))
	q := sbMailRequest{event, hex.EncodeToString(sum[:]), recipient, "email", "private_update"}
	raw, _ := json.Marshal(q)
	call := func(want int, status, credential string) {
		t.Helper()
		r := httptest.NewRequest("POST", "https://mail.example/v1/shutterbud/notification", bytes.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer "+credential)
		r.Header.Set("Idempotency-Key", q.Key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("want %d got %d: %s", want, w.Code, w.Body.String())
		}
		if want == 200 {
			var a sbMailReceipt
			if json.Unmarshal(w.Body.Bytes(), &a) != nil || a.Key != q.Key || a.Status != status || !ed25519.Verify(ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey), append(append([]byte{}, raw...), []byte("\n"+status)...), a.Signature) {
				t.Fatal("invalid signed receipt")
			}
		}
	}
	call(403, "", "invalid")
	call(200, "delivered", secret)
	s.Store, e = OpenDurableStore(path)
	if e != nil {
		t.Fatal(e)
	}
	h, e = NewShutterBudMailHandler(s, cfg, source.Client())
	if e != nil {
		t.Fatal(e)
	}
	call(200, "delivered", secret)
	page, e := s.Inbox(ctx, "bob.420", "", 10)
	if e != nil || len(page.Items) != 1 {
		t.Fatal("duplicate mail", page, e)
	}
	dest = "alice.420"
	call(503, "", secret)
	approved.Store(false)
	call(200, "suppressed", secret)
	if e = s.Store.View(ctx, func(d *storeData) error {
		if d.ShutterBudNoticeRoutes[q.Key] != "bob.420" {
			t.Fatal("durable destination changed")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}
