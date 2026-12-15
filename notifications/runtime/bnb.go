package runtime

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"github.com/420integrated/420-integrated/internal/bnbnotice"
	"io"
	"net/http"
	"net/url"
	"time"
)

// The provider must persist the idempotency key across retries and sign
// the exact destination-bound delivery outcome. HTTP acceptance alone is pending.
func (s *Service) bnb(w http.ResponseWriter, r *http.Request) {
	if !s.ready.Load() {
		w.WriteHeader(503)
		return
	}
	c, err := bnbnotice.Open(r, "420Notifications")
	if err != nil {
		w.WriteHeader(403)
		return
	}
	deliverBnB(w, r, c, http.DefaultTransport)
}

func deliverBnB(w http.ResponseWriter, r *http.Request, c *bnbnotice.Call, transport http.RoundTripper) {
	if err := c.Refresh(); err != nil {
		w.WriteHeader(503)
		return
	}
	if !c.Route.Consent {
		c.Reply(w, "suppressed")
		return
	}
	cfg := c.Config
	u, err := url.Parse(cfg.ProviderURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || len(cfg.ProviderReceiptKey) != 32 || len(cfg.ProviderCredential) < 32 {
		w.WriteHeader(503)
		return
	}
	data, _ := json.Marshal(map[string]string{"id": c.ID, "destination": c.Route.Destination, "template": "private_update"})
	req, err := http.NewRequestWithContext(r.Context(), "POST", cfg.ProviderURL, bytes.NewReader(data))
	if err != nil {
		w.WriteHeader(503)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.ProviderCredential)
	req.Header.Set("Idempotency-Key", c.ID)
	client := http.Client{Transport: transport, Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	defer resp.Body.Close()
	var result struct {
		Status    string
		Signature []byte
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&result) != nil || !ed25519.Verify(cfg.ProviderReceiptKey, append(data, []byte("\n"+result.Status)...), result.Signature) {
		w.WriteHeader(503)
		return
	}
	c.Reply(w, result.Status)
}
