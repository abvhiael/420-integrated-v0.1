// Package grownotice defines the private, versioned 420Grow notification contract.
package grownotice

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const Route = "/v1/grow/notifications"

var uuid = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
var token = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}// Package grownotice defines the private, versioned 420Grow notification contract.
package grownotice

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const Route = "/v1/grow/notifications"

var uuid = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)
var subject = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,180}// Package grownotice defines the private, versioned 420Grow notification contract.
package grownotice

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const Route = "/v1/grow/notifications"

var uuid = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)
var hex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)
var errUnavailable = errors.New("Grow notification authority unavailable")

type Event struct {
	Tenant string `json:"tenant"`
	Facility string `json:"facility"`
	Zone string `json:"zone"`
	EventID string `json:"eventId"`
	Kind string `json:"kind"`
	SourceID string `json:"sourceId"`
	Subject string `json:"subject"`
}

type Request struct {
	Schema string `json:"schema"`
	Nonce string `json:"nonce"`
	Key string `json:"idempotencyKey"`
	Event Event `json:"event"`
}

type ProviderRequest struct {
	Key string `json:"idempotencyKey"`
	Destination string `json:"destination"`
	Template string `json:"template"`
}

type ProviderReceipt struct {
	Key string `json:"idempotencyKey"`
	Binding string `json:"binding"`
	ID string `json:"deliveryId"`
	Status string `json:"status"`
}

type Receipt struct {
	Schema string `json:"schema"`
	Owner string `json:"owner"`
	Key string `json:"idempotencyKey"`
	Nonce string `json:"nonce"`
	RequestDigest string `json:"requestDigest"`
	IssuedAt int64 `json:"issuedAt"`
	ExpiresAt int64 `json:"expiresAt"`
	ID string `json:"deliveryId"`
	Status string `json:"status"`
	ProviderDigest string `json:"providerDigest"`
	ProviderProof string `json:"providerProof"`
	ProviderSignature string `json:"providerSignature"`
}

type Signed struct {
	Payload string `json:"payload"`
	Signature string `json:"signature"`
}

type Approval struct {
	Binding string `json:"binding"`
	Approved bool `json:"approved"`
	Destination string `json:"destination"`
}

func Hash(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func Key(e Event) string {
	return Hash([]byte("420grow-notification-v1\x00" + e.Tenant + "\x00" + e.EventID))
}

func validEvent(e Event) bool {
	return uuid.MatchString(e.Tenant) && uuid.MatchString(e.Facility) && uuid.MatchString(e.Zone) &&
		uuid.MatchString(e.EventID) && uuid.MatchString(e.SourceID) && subject.MatchString(e.Subject) &&
		(e.Kind == "HARVEST_RECORDED" || e.Kind == "EQUIPMENT_ALERT" || e.Kind == "AI_REVIEW_READY")
}

func ValidTenant(s string) bool { return uuid.MatchString(s) }

func canonical(raw []byte, v any) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		return false
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return false
	}
	// Both sides use canonical struct JSON; rejects duplicate fields and ambiguity.
	b, err := json.Marshal(v)
	return err == nil && bytes.Equal(raw, b)
}

func credential(s string) bool {
	return len(s) >= 32 && len(s) <= 4096 && !strings.ContainsAny(s, " \r\n\t")
}

func endpoint(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && u.Opaque == ""
}

func client(c *http.Client) *http.Client {
	if c == nil {
		c = &http.Client{}
	}
	cc := *c
	cc.Timeout = 8 * time.Second
	cc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &cc
}

func call(ctx context.Context, c *http.Client, endpoint, secret string, body []byte, key string) ([]byte, http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, nil, errUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+secret)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	res, err := c.Do(req)
	if err != nil {
		return nil, nil, errUnavailable
	}
	defer res.Body.Close()
	kind, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	raw, err := io.ReadAll(io.LimitReader(res.Body, 16385))
	if err != nil || len(raw) > 16384 || res.StatusCode != http.StatusOK || kind != "application/json" {
		return nil, nil, errUnavailable
	}
	return raw, res.Header, nil
}

func validStatus(s string) bool {
	return s == "pending" || s == "delivered" || s == "permanent_failure"
}

type Client struct {
	endpoint string
	secret string
	ownerKey ed25519.PublicKey
	http *http.Client
}

func NewClient(address, secret string, key []byte, c *http.Client) (*Client, error) {
	u, err := url.Parse(address)
	if err != nil || !endpoint(address) || u.Path != Route || u.RawPath != "" || !credential(secret) || len(key) != ed25519.PublicKeySize {
		return nil, errUnavailable
	}
	transport := client(c)
	transport.Timeout = 18 * time.Second
	return &Client{address, secret, append(ed25519.PublicKey(nil), key...), transport}, nil
}

// Send verifies a fresh owner-signed receipt for the exact request; an HTTP
// success or pending receipt does not imply delivery.
func (c *Client) Send(ctx context.Context, e Event) (Receipt, Signed, error) {
	var receipt Receipt
	var signed Signed
	if c == nil || !validEvent(e) {
		return receipt, signed, errUnavailable
	}
	var n [32]byte
	if _, err := rand.Read(n[:]); err != nil {
		return receipt, signed, errUnavailable
	}
	req := Request{"420grow-notification-v1", hex.EncodeToString(n[:]), Key(e), e}
	body, _ := json.Marshal(req)
	raw, _, err := call(ctx, c.http, c.endpoint, c.secret, body, req.Key)
	if err != nil || !canonical(raw, &signed) {
		return receipt, signed, errUnavailable
	}
	p, pe := base64.RawURLEncoding.Strict().DecodeString(signed.Payload)
	sig, se := base64.RawURLEncoding.Strict().DecodeString(signed.Signature)
	if pe != nil || se != nil || len(p) > 6000 || !ed25519.Verify(c.ownerKey, p, sig) || !canonical(p, &receipt) {
		return Receipt{}, Signed{}, errUnavailable
	}
	now := time.Now().Unix()
	if receipt.Schema != "420grow-notification-receipt-v1" || receipt.Owner != "420Notifications" ||
		receipt.Key != req.Key || receipt.Nonce != req.Nonce || receipt.RequestDigest != Hash(body) ||
		receipt.IssuedAt > now+5 || receipt.IssuedAt < now-45 || receipt.ExpiresAt <= now || receipt.ExpiresAt > receipt.IssuedAt+30 || !token.MatchString(receipt.ID) {
		return Receipt{}, Signed{}, errUnavailable
	}
	if receipt.Status == "suppressed" {
		if receipt.ID != req.Key || receipt.ProviderDigest != "" || receipt.ProviderProof != "" || receipt.ProviderSignature != "" {
			return Receipt{}, Signed{}, errUnavailable
		}
	} else {
		p, pe := base64.RawURLEncoding.Strict().DecodeString(receipt.ProviderProof)
		s, se := base64.RawURLEncoding.Strict().DecodeString(receipt.ProviderSignature)
		var provider ProviderReceipt
		if pe != nil || se != nil || len(s) != ed25519.SignatureSize || !validStatus(receipt.Status) ||
			Hash(p) != receipt.ProviderDigest || !canonical(p, &provider) || provider.Key != req.Key ||
			provider.ID != receipt.ID || provider.Status != receipt.Status || !hex64.MatchString(provider.Binding) {
			return Receipt{}, Signed{}, errUnavailable
		}
	}
	return receipt, signed, nil
}

type Config struct {
	Credential string
	AuthorityURL string
	AuthorityCredential string
	ProviderURL string
	ProviderCredential string
	SigningSeed []byte
	ProviderReceiptKey []byte
}

// NewHandler is the canonical Notifications owner boundary. An independent
// authority binds the actual scoped event, current consent and destination.
// The external provider receives only a stable key, destination and generic
// template, and must implement durable idempotency on that key.
func NewHandler(cfg Config, hc *http.Client) (http.Handler, error) {
	if !credential(cfg.Credential) || !credential(cfg.AuthorityCredential) || !credential(cfg.ProviderCredential) ||
		cfg.Credential == cfg.AuthorityCredential || cfg.Credential == cfg.ProviderCredential || cfg.AuthorityCredential == cfg.ProviderCredential ||
		!endpoint(cfg.AuthorityURL) || !endpoint(cfg.ProviderURL) || cfg.AuthorityURL == cfg.ProviderURL ||
		len(cfg.SigningSeed) != ed25519.SeedSize || len(cfg.ProviderReceiptKey) != ed25519.PublicKeySize {
		return nil, errUnavailable
	}
	private := ed25519.NewKeyFromSeed(cfg.SigningSeed)
	providerKey := append(ed25519.PublicKey(nil), cfg.ProviderReceiptKey...)
	if bytes.Equal(private.Public().(ed25519.PublicKey), providerKey) {
		return nil, errUnavailable
	}
	c := client(hc)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		deny := func(code int) { http.Error(w, "notification unavailable", code) }
		got := sha256.Sum256([]byte(r.Header.Get("Authorization")))
		want := sha256.Sum256([]byte("Bearer " + cfg.Credential))
		if r.Method != http.MethodPost || r.URL.Path != Route || r.URL.RawQuery != "" ||
			r.Header.Get("Origin") != "" || r.Header.Get("Cookie") != "" || subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			deny(http.StatusForbidden)
			return
		}
		kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
		var req Request
		if err != nil || kind != "application/json" || !canonical(raw, &req) || req.Schema != "420grow-notification-v1" ||
			!hex64.MatchString(req.Nonce) || !validEvent(req.Event) || req.Key != Key(req.Event) || r.Header.Get("Idempotency-Key") != req.Key {
			deny(http.StatusBadRequest)
			return
		}
		// The authority is queried immediately before provider dispatch on every
		// attempt, including a retry or replay. No caller-supplied recipient.
		reply, _, err := call(r.Context(), c, cfg.AuthorityURL, cfg.AuthorityCredential, raw, "")
		var a Approval
		if err != nil || !canonical(reply, &a) || a.Binding != Hash(raw) ||
			(a.Approved && !token.MatchString(a.Destination)) || (!a.Approved && a.Destination != "") {
			deny(http.StatusServiceUnavailable)
			return
		}
		proof := Receipt{Schema: "420grow-notification-receipt-v1", Owner: "420Notifications", Key: req.Key,
			Nonce: req.Nonce, RequestDigest: Hash(raw), ID: req.Key, Status: "suppressed"}
		if a.Approved {
			p := ProviderRequest{req.Key, a.Destination, "private_update"}
			payload, _ := json.Marshal(p)
			result, headers, err := call(r.Context(), c, cfg.ProviderURL, cfg.ProviderCredential, payload, req.Key)
			var pr ProviderReceipt
			if err != nil {
				deny(http.StatusServiceUnavailable)
				return
			}
			signature := headers.Get("X-Delivery-Signature")
			sig, se := base64.RawURLEncoding.Strict().DecodeString(signature)
			if se != nil || !ed25519.Verify(providerKey, result, sig) || !canonical(result, &pr) ||
				pr.Key != req.Key || pr.Binding != Hash(payload) || !token.MatchString(pr.ID) || !validStatus(pr.Status) {
				deny(http.StatusServiceUnavailable)
				return
			}
			proof.ID, proof.Status, proof.ProviderDigest = pr.ID, pr.Status, Hash(result)
			proof.ProviderProof, proof.ProviderSignature = base64.RawURLEncoding.EncodeToString(result), signature
		}
		proof.IssuedAt = time.Now().Unix()
		proof.ExpiresAt = proof.IssuedAt + 30
		encoded, _ := json.Marshal(proof)
		signed := Signed{base64.RawURLEncoding.EncodeToString(encoded), base64.RawURLEncoding.EncodeToString(ed25519.Sign(private, encoded))}
		output, _ := json.Marshal(signed)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(output)
	}), nil
}
