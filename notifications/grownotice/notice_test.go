package grownotice

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

var event = Event{"aaaaaaaa-1111-4111-8111-111111111111", "aaaaaaaa-3333-4333-8333-333333333333", "aaaaaaaa-4444-4444-8444-444444444444", "aaaaaaaa-0000-4000-8000-000000000001", "EQUIPMENT_ALERT", "aaaaaaaa-0000-4000-8000-000000000002", "operator"}

func TestR12OwnerReceiptAndIdempotency(t *testing.T) {
	ownerSeed := bytes.Repeat([]byte{1}, 32)
	owner := ed25519.NewKeyFromSeed(ownerSeed)
	provider := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{2}, 32))
	var mu sync.Mutex
	approved, forged, wrongBinding, redirect := true, false, false, false
	status := "pending"
	sends := 0
	seen := map[string]ProviderReceipt{}
	mux := http.NewServeMux()
	server := httptest.NewTLSServer(mux)
	defer server.Close()
	mux.HandleFunc("/authority", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		raw, _ := io.ReadAll(r.Body)
		var req Request
		if r.Header.Get("Authorization") != "Bearer "+strings.Repeat("a", 32) || !canonical(raw, &req) || req.Event != event {
			w.WriteHeader(403)
			return
		}
		a := Approval{Binding: Hash(raw), Approved: approved}
		if approved {
			a.Destination = "private-destination"
		}
		b, _ := json.Marshal(a)
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
	mux.HandleFunc("/provider", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if redirect {
			http.Redirect(w, r, server.URL+"/unexpected", 307)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		var req ProviderRequest
		if !canonical(raw, &req) || req.Key != Key(event) || req.Template != "private_update" ||
			req.Destination != "private-destination" || r.Header.Get("Idempotency-Key") != req.Key ||
			r.Header.Get("Authorization") != "Bearer "+strings.Repeat("p", 32) {
			w.WriteHeader(403)
			return
		}
		result, exists := seen[req.Key]
		if !exists {
			sends++
			result = ProviderReceipt{req.Key, Hash(raw), "delivery-1", status}
		}
		if result.Status == "pending" {
			result.Status = status
		}
		seen[req.Key] = result
		if wrongBinding {
			result.Binding = strings.Repeat("0", 64)
		}
		b, _ := json.Marshal(result)
		sign := ed25519.Sign(provider, b)
		if forged {
			sign[0] ^= 1
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Delivery-Signature", base64.RawURLEncoding.EncodeToString(sign))
		w.Write(b)
	})
	mux.HandleFunc("/unexpected", func(w http.ResponseWriter, r *http.Request) { t.Error("redirect followed") })
	cfg := Config{Credential: strings.Repeat("g", 32), AuthorityURL: server.URL + "/authority", AuthorityCredential: strings.Repeat("a", 32),
		ProviderURL: server.URL + "/provider", ProviderCredential: strings.Repeat("p", 32), SigningSeed: ownerSeed, ProviderReceiptKey: provider.Public().(ed25519.PublicKey)}
	h, err := NewHandler(cfg, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	mux.Handle(Route, h)
	c, err := NewClient(server.URL+Route, cfg.Credential, owner.Public().(ed25519.PublicKey), server.Client())
	if err != nil {
		t.Fatal(err)
	}
	send := func(expected string) {
		t.Helper()
		r, s, err := c.Send(context.Background(), event)
		if err != nil || r.Status != expected || s.Payload == "" || s.Signature == "" {
			t.Fatalf("expected %s, got %+v %v", expected, r, err)
		}
	}
	send("pending")
	mu.Lock()
	status = "delivered"
	mu.Unlock()
	send("delivered")
	send("delivered")
	mu.Lock()
	if sends != 1 {
		t.Fatalf("duplicate external delivery: %d", sends)
	}
	approved = false
	mu.Unlock()
	send("suppressed")
	mu.Lock()
	approved, forged = true, true
	mu.Unlock()
	if _, _, err := c.Send(context.Background(), event); err == nil {
		t.Fatal("invalid provider signature accepted")
	}
	mu.Lock()
	forged, wrongBinding = false, true
	mu.Unlock()
	if _, _, err := c.Send(context.Background(), event); err == nil {
		t.Fatal("wrong provider request binding accepted")
	}
	mu.Lock()
	wrongBinding, redirect = false, true
	mu.Unlock()
	if _, _, err := c.Send(context.Background(), event); err == nil {
		t.Fatal("provider redirect accepted")
	}
	bad, _ := NewClient(server.URL+Route, strings.Repeat("x", 32), owner.Public().(ed25519.PublicKey), server.Client())
	if _, _, err := bad.Send(context.Background(), event); err == nil {
		t.Fatal("unauthenticated request accepted")
	}
	bad, _ = NewClient(server.URL+Route, cfg.Credential, provider.Public().(ed25519.PublicKey), server.Client())
	mu.Lock()
	redirect = false
	mu.Unlock()
	if _, _, err := bad.Send(context.Background(), event); err == nil {
		t.Fatal("untrusted owner key accepted")
	}
	if _, err := NewClient("http://localhost"+Route, cfg.Credential, owner.Public().(ed25519.PublicKey), nil); err == nil {
		t.Fatal("plaintext accepted")
	}
	if _, err := NewHandler(Config{}, nil); err == nil {
		t.Fatal("unconfigured owner enabled")
	}
}
