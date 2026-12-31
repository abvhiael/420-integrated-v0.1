package mail

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/420integrated/420-integrated/notifications/delivery"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

type ShutterBudMailConfig struct {
	Credential, SourceURL, SourceCredential, Sender string
	SigningSeed                                     []byte
	// Resolve is the Mail-owned, current verified delivery directory. An empty
	// destination or consent=false suppresses delivery, never guesses an address.
	Resolve func(context.Context, string) (destination string, consent bool, err error)
}
type sbMailRequest struct {
	EventID   string `json:"eventId"`
	Key       string `json:"idempotencyKey"`
	Recipient string `json:"recipient"`
	Channel   string `json:"channel"`
	Template  string `json:"template"`
}
type sbMailReceipt struct {
	Key       string `json:"idempotencyKey"`
	Status    string `json:"status"`
	Signature []byte `json:"signature"`
}
type sbMailSourceRequest struct {
	EventID string `json:"eventId"`
	Channel string `json:"channel"`
}
type sbMailApproval struct {
	Request   sbMailSourceRequest `json:"request"`
	Approved  bool                `json:"approved"`
	Recipient string              `json:"recipient,omitempty"`
}

var sbMailUUID = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$")

func NewShutterBudMailHandler(service *Service, cfg ShutterBudMailConfig, client *http.Client) (http.Handler, error) {
	u, e := url.Parse(cfg.SourceURL)
	secret := func(s string) bool {
		return len(s) >= 32 && len(s) <= 4096 && regexp.MustCompile("^[!-~]+$").MatchString(s)
	}
	if service == nil || service.Store == nil || !service.Store.Durable() || cfg.Resolve == nil || cfg.Sender == "" || len(cfg.SigningSeed) != 32 || !secret(cfg.Credential) || !secret(cfg.SourceCredential) || cfg.Credential == cfg.SourceCredential || e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "/api/v1/internal/notice-source" || u.RawQuery != "" || u.Fragment != "" {
		return nil, ErrInvalidInput
	}
	var c http.Client
	if client != nil {
		c = *client
	}
	c.Timeout = 5 * time.Second
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	key := ed25519.NewKeyFromSeed(cfg.SigningSeed)
	approved := func(ctx context.Context, p sbMailRequest) (bool, error) {
		q := sbMailSourceRequest{p.EventID, "email"}
		b, _ := json.Marshal(q)
		r, e := http.NewRequestWithContext(ctx, "POST", cfg.SourceURL, bytes.NewReader(b))
		if e != nil {
			return false, e
		}
		r.Header.Set("Authorization", "Bearer "+cfg.SourceCredential)
		r.Header.Set("Content-Type", "application/json")
		res, e := c.Do(r)
		if e != nil {
			return false, e
		}
		defer res.Body.Close()
		var a sbMailApproval
		d := json.NewDecoder(io.LimitReader(res.Body, 8193))
		d.DisallowUnknownFields()
		if res.StatusCode != 200 || res.TLS == nil || d.Decode(&a) != nil || d.Decode(new(any)) != io.EOF || a.Request != q || (a.Approved && a.Recipient != p.Recipient) || (!a.Approved && a.Recipient != "") {
			return false, errors.New("source unavailable")
		}
		return a.Approved, nil
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != "POST" || r.URL.RawQuery != "" || r.Header.Get("Cookie") != "" || r.Header.Get("Origin") != "" || len(r.Header.Values("Authorization")) != 1 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+cfg.Credential)) != 1 {
			w.WriteHeader(403)
			return
		}
		var p sbMailRequest
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		d.DisallowUnknownFields()
		if r.Header.Get("Content-Type") != "application/json" || d.Decode(&p) != nil || d.Decode(new(any)) != io.EOF || !sbMailUUID.MatchString(p.EventID) || !sbMailUUID.MatchString(p.Recipient) || p.Channel != "email" || p.Template != "private_update" {
			w.WriteHeader(400)
			return
		}
		k, e := delivery.DeterministicKey("shutterbud:email", p.EventID, "420notifications", p.Recipient)
		sum := sha256.Sum256([]byte(k))
		if e != nil || p.Key != hex.EncodeToString(sum[:]) || r.Header.Get("Idempotency-Key") != p.Key {
			w.WriteHeader(400)
			return
		}
		status := "suppressed"
		ok, e := approved(r.Context(), p)
		if e != nil {
			w.WriteHeader(503)
			return
		}
		if ok {
			dest, consent, e := cfg.Resolve(r.Context(), p.Recipient)
			if e != nil {
				w.WriteHeader(503)
				return
			}
			if consent && dest != "" {
				// Bind the delivery key to its first verified destination durably.
				if e = service.Store.Update(r.Context(), func(data *storeData) error {
					if old := data.ShutterBudNoticeRoutes[p.Key]; old != "" && old != dest {
						return ErrIdempotencyConflict
					}
					data.ShutterBudNoticeRoutes[p.Key] = dest
					return nil
				}); e != nil {
					w.WriteHeader(503)
					return
				}
				q, e := service.QueueDelivery(r.Context(), cfg.Sender, SendRequest{Sender: cfg.Sender, Recipient: dest, Subject: "Private ShutterBud update", Body: "Open ShutterBud to review your private update.", Source: ServiceID, IdempotencyKey: "shutterbud-" + p.Key})
				if e != nil {
					w.WriteHeader(503)
					return
				}
				// Check both source consent and destination again before a delivery side effect.
				now, consent, e := cfg.Resolve(r.Context(), p.Recipient)
				if e != nil || now != dest {
					w.WriteHeader(503)
					return
				}
				ok, e = approved(r.Context(), p)
				if e != nil {
					w.WriteHeader(503)
					return
				}
				if !ok || !consent {
					if q.Status == DeliveryQueued || q.Status == DeliveryRetrying || q.Status == DeliveryFailed {
						if _, e = service.CancelDelivery(r.Context(), cfg.Sender, q.ID); e != nil {
							w.WriteHeader(503)
							return
						}
					}
				}
				if ok && consent {
					if q.Status == DeliveryQueued || q.Status == DeliveryRetrying || q.Status == DeliverySending {
						q, e = service.ProcessDelivery(r.Context(), cfg.Sender, q.ID)
						if e != nil {
							w.WriteHeader(503)
							return
						}
					}
					if q.Status != DeliveryDelivered {
						w.WriteHeader(503)
						return
					}
					status = "delivered"
				}
			}
		}
		raw, _ := json.Marshal(p)
		sig := ed25519.Sign(key, append(raw, []byte("\n"+status)...))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(sbMailReceipt{p.Key, status, sig})
	}), nil
}
