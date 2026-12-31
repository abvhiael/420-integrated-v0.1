package mail

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"github.com/420integrated/420-integrated/mail/reefermail"
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

const rrMailLimit = 4096
const rrMailBytes = 8 << 20

type ReeferMailConfig struct {
	Root, Network, SourceOrigin, ArticleBase, SourceToken, ProviderToken, Sender string
	Chain                                                                        uint64
}
type rrMailAudience struct {
	Revision uint64
	State    string
}
type rrMailRecord struct {
	Event    reefermail.Event
	Audience map[string]rrMailAudience
	Receipt  *reefermail.Receipt
}
type rrMailDisk struct {
	Chain           uint64
	Network, Sender string
	Preferences     map[string]reefermail.Preference
	Events          map[string]rrMailRecord
}
type ReeferMailHandler struct {
	mu      sync.Mutex
	cfg     ReeferMailConfig
	service *Service
	auth    AuthenticateFunc
	client  *http.Client
	lock    *os.File
	disk    rrMailDisk
	failed  bool
}

func rrMailDecode(raw []byte, v any) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}
func OpenReeferMail(service *Service, auth AuthenticateFunc, c ReeferMailConfig, client *http.Client) (*ReeferMailHandler, error) {
	if service == nil || service.Store == nil || !service.Store.Durable() || service.Identities == nil || service.Messenger == nil || service.Now == nil || validatePrivateBlobSecurity(service.Blobs) != nil || auth == nil || !filepath.IsAbs(c.Root) || filepath.Clean(c.Root) != c.Root || c.Chain == 0 || c.Network == "" || !reefermail.ValidIdentity(c.Sender) || !reefernotice.HTTPS(c.SourceOrigin, true) || !reefernotice.HTTPS(c.ArticleBase, false) || !reefernotice.ValidSecret(c.SourceToken) || !reefernotice.ValidSecret(c.ProviderToken) || c.SourceToken == c.ProviderToken {
		return nil, ErrInvalidInput
	}
	st, e := os.Lstat(c.Root)
	resolved, re := filepath.EvalSymlinks(c.Root)
	if e != nil || re != nil || resolved != c.Root || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return nil, ErrInvalidInput
	}
	lock, e := os.OpenFile(filepath.Join(c.Root, ".reefer-mail.lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return nil, e
	}
	ls, e := lock.Stat()
	if e != nil || !ls.Mode().IsRegular() || ls.Mode().Perm()&0077 != 0 || syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		lock.Close()
		return nil, ErrInvalidInput
	}
	hc := http.Client{}
	if client != nil {
		hc = *client
	}
	hc.Timeout = 4 * time.Second
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	// This topic is internal Mail only. Do not invoke an optional external
	// notification connector when creating the canonical recipient mailbox copy.
	internal := *service
	internal.Notify = nil
	h := &ReeferMailHandler{cfg: c, service: &internal, auth: auth, client: &hc, lock: lock, disk: rrMailDisk{c.Chain, c.Network, c.Sender, map[string]reefermail.Preference{}, map[string]rrMailRecord{}}}
	p := filepath.Join(c.Root, "reefer-mail.json")
	if st, e = os.Lstat(p); e == nil {
		if !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > rrMailBytes {
			h.Close()
			return nil, ErrInvalidInput
		}
		b, e := os.ReadFile(p)
		if e != nil || !rrMailDecode(b, &h.disk) || !h.valid() {
			h.Close()
			return nil, ErrStoreCorrupt
		}
	} else if !os.IsNotExist(e) {
		h.Close()
		return nil, e
	} else if e = h.save(); e != nil {
		h.Close()
		return nil, e
	}
	return h, nil
}
func (h *ReeferMailHandler) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lock == nil {
		return nil
	}
	e := h.lock.Close()
	h.lock = nil
	return e
}
func (h *ReeferMailHandler) valid() bool {
	d := h.disk
	if d.Chain != h.cfg.Chain || d.Network != h.cfg.Network || d.Sender != h.cfg.Sender || d.Preferences == nil || d.Events == nil || len(d.Preferences) > rrMailLimit || len(d.Events) > rrMailLimit {
		return false
	}
	for owner, p := range d.Preferences {
		if !reefermail.ValidIdentity(owner) || owner == d.Sender || p.Revision == 0 || p.ConsentAt.IsZero() || p.Muted && !p.Enabled {
			return false
		}
	}
	for k, v := range d.Events {
		if k != v.Event.Key || !v.Event.Valid(h.cfg.ArticleBase, h.cfg.Network, h.cfg.Sender, h.cfg.Chain) || v.Audience == nil {
			return false
		}
		delivered, pending := false, false
		for owner, a := range v.Audience {
			p, ok := d.Preferences[owner]
			if !ok || a.Revision == 0 || a.Revision > p.Revision {
				return false
			}
			switch a.State {
			case "pending":
				pending = true
			case "delivered":
				delivered = true
			case "suppressed":
			default:
				return false
			}
		}
		if v.Receipt != nil && (!v.Receipt.Valid(v.Event) || pending || (v.Receipt.Status == "delivered") != delivered) {
			return false
		}
	}
	return true
}
func (h *ReeferMailHandler) save() error {
	if !h.valid() {
		return ErrStoreCorrupt
	}
	raw, e := json.Marshal(h.disk)
	if e != nil || len(raw) > rrMailBytes {
		return ErrStoreTransaction
	}
	f, e := os.CreateTemp(h.cfg.Root, ".reefer-mail-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(raw); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	if e = os.Rename(f.Name(), filepath.Join(h.cfg.Root, "reefer-mail.json")); e != nil {
		return e
	}
	d, e := os.Open(h.cfg.Root)
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}
func (h *ReeferMailHandler) persist() bool {
	if h.save() != nil {
		h.failed = true
		return false
	}
	return true
}
func (h *ReeferMailHandler) approve(ctx context.Context, event reefermail.Event) (bool, error) {
	b, e := json.Marshal(event.Publication)
	if e != nil {
		return false, e
	}
	r, e := http.NewRequestWithContext(ctx, "POST", h.cfg.SourceOrigin+reefermail.AuthorityPath, bytes.NewReader(b))
	if e != nil {
		return false, e
	}
	r.Header.Set("Authorization", "Bearer "+h.cfg.SourceToken)
	r.Header.Set("Content-Type", "application/json")
	resp, e := h.client.Do(r)
	if e != nil {
		return false, e
	}
	defer resp.Body.Close()
	raw, e := io.ReadAll(io.LimitReader(resp.Body, 8193))
	var v reefernotice.Approval
	if e != nil || resp.TLS == nil || resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") || len(raw) > 8192 || !rrMailDecode(raw, &v) || v.EventDigest != event.Publication.Digest() {
		return false, reefernotice.ErrUnavailable
	}
	return v.Eligible, nil
}
func rrMailBody(event reefermail.Event) string {
	return "A new ReeferReview publication is available. Open ReeferReview to check its current availability.\n\n" + event.Publication.CanonicalURL
}
func (h *ReeferMailHandler) delivered(ctx context.Context, event reefermail.Event, owner string) (bool, error) {
	req := SendRequest{Sender: h.cfg.Sender, Recipient: owner, Subject: "New ReeferReview publication", Body: rrMailBody(event), Source: ServiceID, IdempotencyKey: event.RecipientKey(owner)}
	var found bool
	e := h.service.Store.View(ctx, func(d *storeData) error {
		if id, ok := d.ByIdem[req.Sender+"\x00"+req.IdempotencyKey]; ok {
			m, ok := d.Messages[id]
			if !ok || m.ID != deterministicMessageID(req.Sender, owner, req.IdempotencyKey) || m.Fingerprint != requestFingerprint(req) || m.Status != "DELIVERED" || m.Visibility != "PRIVATE" || m.Source != ServiceID || m.BodyDigest != privateBodyDigest([]byte(req.Body)) {
				return ErrIdempotencyConflict
			}
			found = true
		}
		return nil
	})
	return found, e
}
func (h *ReeferMailHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.URL.RawQuery != "" || r.Header.Get("Origin") != "" || r.Header.Get("Cookie") != "" {
		http.Error(w, "invalid request", 400)
		return
	}
	decode := func(v any) bool {
		if r.Header.Get("Content-Type") != "application/json" {
			return false
		}
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
		return e == nil && rrMailDecode(b, v)
	}
	if r.URL.Path == reefermail.PreferencePath {
		if len(r.Header.Values("Authorization")) != 1 || !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+h.cfg.ProviderToken)) == 1 {
			http.Error(w, "unauthorized", 401)
			return
		}
		owner, e := h.auth(r)
		if e != nil || !reefermail.ValidIdentity(owner) || owner == h.cfg.Sender {
			http.Error(w, "unauthorized", 401)
			return
		}
		if h.service.Identities.ResolveIdentity(r.Context(), owner) != nil {
			http.Error(w, "identity unavailable", 503)
			return
		}
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.lock == nil || h.failed || r.Context().Err() != nil {
			http.Error(w, "unavailable", 503)
			return
		}
		fresh, e := h.auth(r)
		if e != nil || fresh != owner {
			http.Error(w, "unauthorized", 401)
			return
		}
		p := h.disk.Preferences[owner]
		if r.Method == "GET" {
			writeJSON(w, 200, p)
			return
		}
		var q reefermail.PreferenceUpdate
		if r.Method != "PUT" || !decode(&q) || q.Muted && !q.Enabled {
			http.Error(w, "invalid preference", 400)
			return
		}
		if q.ExpectedRevision != p.Revision || p.Revision == ^uint64(0) {
			http.Error(w, "revision conflict", 409)
			return
		}
		if p.Enabled == q.Enabled && p.Muted == q.Muted {
			writeJSON(w, 200, p)
			return
		}
		if p.Revision == 0 && len(h.disk.Preferences) >= rrMailLimit {
			http.Error(w, "capacity", 503)
			return
		}
		p = reefermail.Preference{Revision: p.Revision + 1, Enabled: q.Enabled, Muted: q.Muted, ConsentAt: time.Now().UTC()}
		h.disk.Preferences[owner] = p
		if !h.persist() {
			http.Error(w, "unavailable", 503)
			return
		}
		writeJSON(w, 200, p)
		return
	}
	if len(r.Header.Values("Authorization")) != 1 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+h.cfg.ProviderToken)) != 1 {
		http.Error(w, "unauthorized", 401)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.lock == nil || h.failed {
		http.Error(w, "unavailable", 503)
		return
	}
	if h.service.Identities.ResolveIdentity(r.Context(), h.cfg.Sender) != nil {
		http.Error(w, "sender unavailable", 503)
		return
	}
	if r.Method == "GET" && r.URL.Path == reefermail.ProviderPath+"health" {
		writeJSON(w, 200, map[string]any{"service_id": ServiceID, "protocol": reefermail.Protocol, "chain_id": h.cfg.Chain, "network": h.cfg.Network, "ready": true, "sender": h.cfg.Sender})
		return
	}
	var event reefermail.Event
	if r.Method != "POST" || r.URL.Path != reefermail.ProviderPath+"publish" || !decode(&event) || !event.Valid(h.cfg.ArticleBase, h.cfg.Network, h.cfg.Sender, h.cfg.Chain) {
		http.Error(w, "invalid event", 400)
		return
	}
	rec, exists := h.disk.Events[event.Key]
	if exists && rec.Event.Digest() != event.Digest() {
		http.Error(w, "event conflict", 409)
		return
	}
	if exists && rec.Receipt != nil {
		writeJSON(w, 200, *rec.Receipt)
		return
	}
	if !exists {
		if len(h.disk.Events) >= rrMailLimit {
			http.Error(w, "capacity", 503)
			return
		}
		ok, e := h.approve(r.Context(), event)
		if e != nil {
			http.Error(w, "source unavailable", 503)
			return
		}
		rec = rrMailRecord{Event: event, Audience: map[string]rrMailAudience{}}
		if ok {
			for owner, p := range h.disk.Preferences {
				if p.Enabled && !p.Muted && !p.ConsentAt.After(event.Publication.PublishedAt) {
					rec.Audience[owner] = rrMailAudience{p.Revision, "pending"}
				}
			}
		}
		h.disk.Events[event.Key] = rec
		if !h.persist() {
			http.Error(w, "unavailable", 503)
			return
		}
	}
	owners := []string{}
	for owner := range rec.Audience {
		owners = append(owners, owner)
	}
	sort.Strings(owners)
	retry := false
	for _, owner := range owners {
		a := rec.Audience[owner]
		if a.State != "pending" {
			continue
		}
		if r.Context().Err() != nil {
			retry = true
			break
		}
		// Reconcile canonical mailbox commit before deciding whether a new send
		// remains permitted. This preserves a lost receipt without re-delivery.
		delivered, e := h.delivered(r.Context(), event, owner)
		if e != nil {
			retry = true
			continue
		}
		if delivered {
			a.State = "delivered"
		} else {
			p := h.disk.Preferences[owner]
			if !p.Enabled || p.Muted || p.Revision != a.Revision {
				a.State = "suppressed"
			} else {
				ok, e := h.approve(r.Context(), event)
				if e != nil {
					retry = true
					continue
				}
				if !ok {
					a.State = "suppressed"
				} else {
					req := SendRequest{Sender: h.cfg.Sender, Recipient: owner, Subject: "New ReeferReview publication", Body: rrMailBody(event), Source: ServiceID, IdempotencyKey: event.RecipientKey(owner)}
					m, e := h.service.Send(r.Context(), h.cfg.Sender, req)
					if errors.Is(e, ErrUnauthorized) {
						a.State = "suppressed"
					} else if e != nil || m.ID != deterministicMessageID(req.Sender, req.Recipient, req.IdempotencyKey) || m.Sender != req.Sender || m.Recipient != req.Recipient || m.Source != ServiceID || m.Status != "DELIVERED" || m.Visibility != "PRIVATE" || m.BodyDigest != privateBodyDigest([]byte(req.Body)) {
						retry = true
						continue
					} else {
						a.State = "delivered"
					}
				}
			}
		}
		rec.Audience[owner] = a
		h.disk.Events[event.Key] = rec
		if !h.persist() {
			http.Error(w, "unavailable", 503)
			return
		}
	}
	if retry {
		http.Error(w, "delivery pending", 503)
		return
	}
	delivered := false
	for _, a := range rec.Audience {
		if a.State == "pending" {
			http.Error(w, "delivery pending", 503)
			return
		}
		delivered = delivered || a.State == "delivered"
	}
	receipt := reefermail.NewReceipt(event, delivered, time.Now())
	rec.Receipt = &receipt
	h.disk.Events[event.Key] = rec
	if !h.persist() {
		http.Error(w, "unavailable", 503)
		return
	}
	writeJSON(w, 200, receipt)
}
