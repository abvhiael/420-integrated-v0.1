package mail

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"github.com/420integrated/420-integrated/internal/bnbnotice"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBnBMailboxRetry(t *testing.T) {
	s, n := testService()
	h := HTTPHandler{Service: s}
	expiry := time.Now().Unix() + 60
	c := &bnbnotice.Call{ID: "event-bnb", Config: bnbnotice.Config{Sender: "alice.420", Expires: expiry, SigningSeed: make([]byte, 32)}, Route: bnbnotice.Route{Consent: true, Verified: true, Destination: "bob.420", Expires: expiry}}
	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		h.deliverBnB(w, httptest.NewRequest("POST", "/", nil), c)
		if !strings.Contains(w.Body.String(), `"status":"delivered"`) || strings.Contains(w.Body.String(), "bob.420") {
			t.Fatal(w.Body.String())
		}
	}
	if n.Count() != 1 {
		t.Fatal("duplicate mail")
	}
	c.Route.Consent = false
	w := httptest.NewRecorder()
	h.deliverBnB(w, httptest.NewRequest("POST", "/", nil), c)
	if !strings.Contains(w.Body.String(), "suppressed") || n.Count() != 1 {
		t.Fatal("consent")
	}
}

func TestBnBDurableGuestAndHostAcknowledgments(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "mail.json")
	ids := testIDs{"notices.420": true, "guest.420": true, "host.420": true}
	blobs, notify := &secureBlobStore{}, &testNotify{}
	restart := func() *Service {
		service, err := NewDurableService(ids, testPolicy{}, blobs, notify, path)
		if err != nil {
			t.Fatal(err)
		}
		return service
	}
	for _, recipient := range []string{"guest", "host"} {
		expiry := time.Now().Unix() + 60
		call := &bnbnotice.Call{ID: "event-" + recipient, Config: bnbnotice.Config{Service: "420Mail", Sender: "notices.420", Expires: expiry, SigningSeed: key.Seed()}, Route: bnbnotice.Route{Consent: true, Verified: true, Destination: recipient + ".420", Expires: expiry}}
		call.Request.Scope.Recipient = recipient
		call.Request.Payload.Event = call.ID
		for attempt := 0; attempt < 2; attempt++ {
			w := httptest.NewRecorder()
			h := HTTPHandler{Service: restart()}
			h.deliverBnB(w, httptest.NewRequest("POST", "/", nil), call)
			var signed struct {
				Claims    json.RawMessage
				Signature []byte
			}
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &signed) != nil || !ed25519.Verify(pub, signed.Claims, signed.Signature) {
				t.Fatal("missing signed delivery")
			}
			var receipt struct{ Result map[string]string }
			if json.Unmarshal(signed.Claims, &receipt) != nil || receipt.Result["recipient"] != recipient || receipt.Result["event_id"] != call.ID || receipt.Result["status"] != "delivered" {
				t.Fatal("incorrect recipient or status")
			}
			signed.Claims[0] ^= 1
			if ed25519.Verify(pub, signed.Claims, signed.Signature) {
				t.Fatal("altered receipt accepted")
			}
		}
	}
	for _, recipient := range []string{"guest.420", "host.420"} {
		page, err := restart().Inbox(context.Background(), recipient, "", 10)
		if err != nil || len(page.Items) != 1 || page.Items[0].Recipient != recipient || page.Items[0].Sender != "notices.420" {
			t.Fatalf("mailbox mismatch: %v", err)
		}
	}
	if notify.Count() != 2 {
		t.Fatal("duplicate delivery after restart")
	}
}
