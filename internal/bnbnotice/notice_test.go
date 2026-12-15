package bnbnotice

import (
	"crypto/ed25519"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPrivateReceipt(t *testing.T) {
	now := time.Now().Unix()
	cfg := Config{Service: "420Mail", Credential: strings.Repeat("x", 32), SigningSeed: make([]byte, 32), KeyID: "mail", Manifest: strings.Repeat("a", 64), Expires: now + 60, resolveRoute: func(id string) (Route, error) {
		if id != "guest" {
			return Route{}, invalid
		}
		return Route{"guest.420", true, true, now + 60}, nil
	}}
	raw := `{"schema": "bnb-communication-request/v1", "manifest_sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "nonce": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "operation": "notify", "scope": {"recipient": "guest"}, "payload": {"kind": "message_available", "event_id": "event-001"}}`
	open := func(body string, service string) (*Call, error) {
		r := httptest.NewRequest("POST", "/v1/bnb/communication", strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+cfg.Credential)
		return verify(r, service, cfg)
	}
	for _, bad := range []string{raw + "{}", strings.Replace(raw, "guest", "host", 1), strings.Replace(raw, "message_available", "secret", 1), strings.Replace(raw, "scope", "extra", 1)} {
		if _, err := open(bad, cfg.Service); err == nil {
			t.Fatal("bad request accepted")
		}
	}
	if _, err := open(raw, "420Notifications"); err == nil {
		t.Fatal("service substitution")
	}
	c, err := open(raw, cfg.Service)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	c.Reply(w, "queued")
	var out struct {
		Claims    json.RawMessage
		Signature []byte
	}
	if json.Unmarshal(w.Body.Bytes(), &out) != nil || !ed25519.Verify(ed25519.NewKeyFromSeed(cfg.SigningSeed).Public().(ed25519.PublicKey), out.Claims, out.Signature) || strings.Contains(w.Body.String(), "guest.420") || !strings.Contains(w.Body.String(), "queued") {
		t.Fatal("receipt invalid")
	}
	c.Route.Consent = false
	w = httptest.NewRecorder()
	c.Reply(w, "delivered")
	if w.Code != 503 {
		t.Fatal("missing consent")
	}
}
