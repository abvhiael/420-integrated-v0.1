package runtime

import (
	"crypto/ed25519"
	"encoding/json"
	"github.com/420integrated/420-integrated/internal/bnbnotice"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPrivateBnBProviderRecovery(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(nil)
	count := 0
	provider := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		data, _ := io.ReadAll(r.Body)
		if r.Header.Get("Idempotency-Key") != "stable" || strings.Contains(string(data), "guest") {
			t.Error("invalid provider metadata")
		}
		if count == 1 {
			w.WriteHeader(503)
			return
		}
		sig := ed25519.Sign(key, append(data, []byte("\ndelivered")...))
		if count == 2 {
			sig[0] ^= 1
		}
		json.NewEncoder(w).Encode(map[string]any{"Status": "delivered", "Signature": sig})
	}))
	defer provider.Close()
	expiry := time.Now().Unix() + 60
	c := &bnbnotice.Call{ID: "stable", Config: bnbnotice.Config{ProviderURL: provider.URL, ProviderReceiptKey: pub, ProviderCredential: strings.Repeat("x", 32), Expires: expiry, SigningSeed: make([]byte, 32)}, Route: bnbnotice.Route{Consent: true, Verified: true, Destination: "opaque", Expires: expiry}}
	c.Request.Scope.Recipient = "guest"
	for _, code := range []int{503, 503, 200} {
		w := httptest.NewRecorder()
		deliverBnB(w, httptest.NewRequest("POST", "/", nil), c, provider.Client().Transport)
		if w.Code != code || strings.Contains(w.Body.String(), "delivered") != (code == 200) {
			t.Fatal("invalid outcome", w.Code)
		}
	}
}
