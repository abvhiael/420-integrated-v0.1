// Package bnbnotice verifies private BnB service calls. Each receiving service
// owns its own short-lived route directory, credentials and signing key.
package bnbnotice

import (
	"bytes"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"regexp"
	"time"
)

type Route struct {
	Destination string
	Verified    bool
	Consent     bool
	Expires     int64
}
type Config struct {
	Service, Manifest, KeyID, Credential, Sender, ProviderURL, ProviderCredential string
	SigningSeed, ProviderReceiptKey                                               []byte
	DirectoryDSN                                                                  string
	resolveRoute                                                                  func(string) (Route, error)
	Expires                                                                       int64
}
type Request struct {
	Schema    string `json:"schema"`
	Operation string `json:"operation"`
	Manifest  string `json:"manifest_sha256"`
	Nonce     string `json:"nonce"`
	Scope     struct {
		Recipient string `json:"recipient"`
	} `json:"scope"`
	Payload struct {
		Event string `json:"event_id"`
		Kind  string `json:"kind"`
	} `json:"payload"`
}
type Call struct {
	Config  Config
	Request Request
	Route   Route
	ID      string
	digest  string
}

var token = regexp.MustCompile("^[a-zA-Z0-9_.:-]{1,256}$")
var hex64 = regexp.MustCompile("^[a-f0-9]{64}$")
var invalid = errors.New("invalid private delivery")

func Open(r *http.Request, service string) (*Call, error) {
	raw, err := os.ReadFile("/run/secrets/" + service + "-bnb.json")
	if err != nil {
		return nil, invalid
	}
	var cfg Config
	if json.Unmarshal(raw, &cfg) != nil {
		return nil, invalid
	}
	if cfg.DirectoryDSN == "" {
		return nil, invalid
	}
	cfg.resolveRoute = func(recipient string) (Route, error) {
		return resolve(r.Context(), cfg.DirectoryDSN, service, recipient)
	}
	return verify(r, service, cfg)
}
func verify(r *http.Request, service string, cfg Config) (*Call, error) {
	now := time.Now().Unix()
	if r.Method != "POST" || cfg.Service != service || cfg.Expires <= now || len(cfg.Credential) < 32 || !hmac.Equal([]byte(r.Header.Get("Authorization")), []byte("Bearer "+cfg.Credential)) || len(cfg.SigningSeed) != 32 || !token.MatchString(cfg.KeyID) || !hex64.MatchString(cfg.Manifest) {
		return nil, invalid
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 65537))
	if err != nil || len(raw) > 65536 {
		return nil, invalid
	}
	var req Request
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&req) != nil || dec.Decode(new(any)) != io.EOF || req.Schema != "bnb-communication-request/v1" || req.Operation != "notify" || req.Manifest != cfg.Manifest || !hex64.MatchString(req.Nonce) || !token.MatchString(req.Scope.Recipient) || !token.MatchString(req.Payload.Event) {
		return nil, invalid
	}
	switch req.Payload.Kind {
	case "conversation_requested", "conversation_accepted", "conversation_closed", "message_available", "booking_updated", "recovery_updated":
	default:
		return nil, invalid
	}
	if cfg.resolveRoute == nil {
		return nil, invalid
	}
	route, lookupErr := cfg.resolveRoute(req.Scope.Recipient)
	if lookupErr != nil || !route.Verified || route.Expires <= now || route.Destination == "" {
		return nil, invalid
	}
	return &Call{cfg, req, route, hash([]byte(service + "\x00" + req.Scope.Recipient + "\x00" + req.Payload.Event + "\x00" + req.Payload.Kind)), hash(raw)}, nil
}
func hash(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// Refresh checks the independently owned directory immediately before a delivery
// side effect. Never use a replacement destination for an existing call.
func (c *Call) Refresh() error {
	if c.Config.resolveRoute == nil {
		return nil // direct component fixtures
	}
	route, err := c.Config.resolveRoute(c.Request.Scope.Recipient)
	if err != nil || !route.Verified || route.Expires <= time.Now().Unix() || route.Destination != c.Route.Destination {
		return invalid
	}
	c.Route = route
	return nil
}

func (c *Call) Reply(w http.ResponseWriter, status string) {
	switch status {
	case "delivered", "suppressed", "permanent_failure", "queued":
	default:
		w.WriteHeader(503)
		return
	}
	now := time.Now().Unix()
	if now >= c.Config.Expires || now >= c.Route.Expires || (!c.Route.Consent && status != "suppressed") {
		w.WriteHeader(503)
		return
	}
	result := map[string]string{"event_id": c.Request.Payload.Event, "recipient": c.Request.Scope.Recipient, "status": status, "delivery_id": c.ID}
	claims := map[string]any{"schema": "bnb-communication-receipt/v1", "service": c.Config.Service, "key_id": c.Config.KeyID, "request_sha256": c.digest, "nonce": c.Request.Nonce, "issued_at": now, "expires_at": now + 30, "result": result}
	body, err := json.Marshal(claims)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	sig := ed25519.Sign(ed25519.NewKeyFromSeed(c.Config.SigningSeed), body)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"claims": claims, "signature": sig})
}
