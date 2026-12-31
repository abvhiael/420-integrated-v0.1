package runtime

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	"github.com/420integrated/420-integrated/notifications/subscriptions"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

const rrNoticeMax = 8 << 20
const rrNoticeMaxEvents = 4096
const rrNoticeMaxOwners = 4096

var rrNoticeID = regexp.MustCompile("^[a-f0-9]{64}$")

type ReeferNoticeConfig struct {
	Root, Network, SourceOrigin, ArticleBase, SourceToken, ProviderToken string
	Chain                                                                uint64
}
type ReeferPreference struct {
	Revision       uint64
	Enabled, Muted bool
	ConsentAt      time.Time
}

func (p ReeferPreference) allows() bool {
	s := subscriptions.Subscription{ID: "reefer-publications", Active: p.Enabled, Muted: p.Muted, OperationalConsent: p.Enabled, Filters: subscriptions.Filters{Sources: []string{reefernotice.SourceService}}, Channels: []subscriptions.Channel{subscriptions.ChannelInApp}, MinimumSeverity: subscriptions.SeverityInfo}
	return s.AllowsOperational() && s.Validate() == nil
}

type reeferNoticeRecord struct {
	Event    reefernotice.Event
	Receipt  reefernotice.Receipt
	Audience map[string]uint64
}
type reeferNoticeDisk struct {
	Chain       uint64
	Network     string
	Preferences map[string]ReeferPreference
	Events      map[string]reeferNoticeRecord
}
type ReeferNotices struct {
	mu     sync.Mutex
	cfg    ReeferNoticeConfig
	chain  uint64
	lock   *os.File
	state  reeferNoticeDisk
	failed bool
	client *http.Client
}

func rrNoticeDecode(raw []byte, out any) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(out) == nil && d.Decode(new(any)) == io.EOF
}
func OpenReeferNotices(c ReeferNoticeConfig, client *http.Client) (*ReeferNotices, error) {
	if !filepath.IsAbs(c.Root) || filepath.Clean(c.Root) != c.Root || c.Chain == 0 || c.Network == "" || !reefernotice.HTTPS(c.SourceOrigin, true) || !reefernotice.HTTPS(c.ArticleBase, false) || !reefernotice.ValidSecret(c.SourceToken) || !reefernotice.ValidSecret(c.ProviderToken) || c.SourceToken == c.ProviderToken {
		return nil, reefernotice.ErrUnavailable
	}
	st, e := os.Lstat(c.Root)
	resolved, re := filepath.EvalSymlinks(c.Root)
	if e != nil || re != nil || resolved != c.Root || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return nil, reefernotice.ErrUnavailable
	}
	lock, e := os.OpenFile(filepath.Join(c.Root, ".reefer-notices.lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return nil, e
	}
	ls, e := lock.Stat()
	if e != nil || !ls.Mode().IsRegular() || ls.Mode().Perm()&0077 != 0 || syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		lock.Close()
		return nil, reefernotice.ErrUnavailable
	}
	hc := http.Client{}
	if client != nil {
		hc = *client
	}
	hc.Timeout = 4 * time.Second
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	s := &ReeferNotices{cfg: c, chain: c.Chain, lock: lock, client: &hc, state: reeferNoticeDisk{c.Chain, c.Network, map[string]ReeferPreference{}, map[string]reeferNoticeRecord{}}}
	path := filepath.Join(c.Root, "reefer-notices.json")
	if st, e = os.Lstat(path); e == nil {
		if !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > rrNoticeMax {
			s.Close()
			return nil, reefernotice.ErrUnavailable
		}
		raw, e := os.ReadFile(path)
		if e != nil || !rrNoticeDecode(raw, &s.state) || !s.valid(s.state) {
			s.Close()
			return nil, reefernotice.ErrUnavailable
		}
	} else if !os.IsNotExist(e) {
		s.Close()
		return nil, e
	} else if e = s.save(s.state); e != nil {
		s.Close()
		return nil, e
	}
	return s, nil
}
func (s *ReeferNotices) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lock == nil {
		return nil
	}
	e := s.lock.Close()
	s.lock = nil
	return e
}
func (s *ReeferNotices) valid(d reeferNoticeDisk) bool {
	if d.Chain != s.chain || d.Network != s.cfg.Network || d.Preferences == nil || d.Events == nil || len(d.Preferences) > rrNoticeMaxOwners || len(d.Events) > rrNoticeMaxEvents {
		return false
	}
	for id, p := range d.Preferences {
		if !rrNoticeID.MatchString(id) || p.Revision == 0 || p.ConsentAt.IsZero() || p.Muted && !p.Enabled {
			return false
		}
	}
	for k, v := range d.Events {
		if k != v.Event.IdempotencyKey || !v.Event.Valid(s.cfg.ArticleBase, s.cfg.Network, s.chain) || !v.Receipt.Valid(v.Event) || v.Audience == nil || v.Receipt.Accepted != (len(v.Audience) > 0) {
			return false
		}
		for id, rev := range v.Audience {
			p, ok := d.Preferences[id]
			if !ok || rev == 0 || rev > p.Revision {
				return false
			}
		}
	}
	return true
}
func (s *ReeferNotices) save(d reeferNoticeDisk) error {
	raw, e := json.Marshal(d)
	if e != nil || len(raw) > rrNoticeMax {
		return reefernotice.ErrUnavailable
	}
	f, e := os.CreateTemp(s.cfg.Root, ".reefer-notices-")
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
	if e = os.Rename(f.Name(), filepath.Join(s.cfg.Root, "reefer-notices.json")); e != nil {
		return e
	}
	dir, e := os.Open(s.cfg.Root)
	if e != nil {
		return e
	}
	defer dir.Close()
	return dir.Sync()
}
func (s *ReeferNotices) commit(d reeferNoticeDisk) bool {
	if !s.valid(d) || s.save(d) != nil {
		s.failed = true
		return false
	}
	s.state = d
	return true
}
func (s *ReeferNotices) copy() reeferNoticeDisk {
	d := reeferNoticeDisk{s.chain, s.cfg.Network, map[string]ReeferPreference{}, map[string]reeferNoticeRecord{}}
	for k, v := range s.state.Preferences {
		d.Preferences[k] = v
	}
	for k, v := range s.state.Events {
		d.Events[k] = v
	}
	return d
}
func (s *ReeferNotices) source(ctx context.Context, op string, in, out any) int {
	raw, e := json.Marshal(in)
	if e != nil {
		return 503
	}
	req, e := http.NewRequestWithContext(ctx, "POST", s.cfg.SourceOrigin+reefernotice.SourcePath+op, bytes.NewReader(raw))
	if e != nil {
		return 503
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.SourceToken)
	req.Header.Set("Content-Type", "application/json")
	resp, e := s.client.Do(req)
	if e != nil {
		return 503
	}
	defer resp.Body.Close()
	if resp.TLS == nil {
		return 503
	}
	if resp.StatusCode != 200 {
		if resp.StatusCode == 401 && op == "session" {
			return 401
		}
		return 503
	}
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		return 503
	}
	raw, e = io.ReadAll(io.LimitReader(resp.Body, 8193))
	if e != nil || len(raw) > 8192 || !rrNoticeDecode(raw, out) {
		return 503
	}
	return 200
}
func (s *ReeferNotices) approve(ctx context.Context, event reefernotice.Event) (bool, int) {
	var a reefernotice.Approval
	status := s.source(ctx, "publication", event, &a)
	if status != 200 || a.EventDigest != event.Digest() {
		return false, 503
	}
	return a.Eligible, 200
}
func (s *ReeferNotices) actor(r *http.Request) (reefernotice.Principal, int) {
	var p reefernotice.Principal
	h := r.Header.Get("Authorization")
	if len(r.Header.Values("Authorization")) != 1 || !strings.HasPrefix(h, "Bearer ") || len(h) > 4103 {
		return p, 401
	}
	status := s.source(r.Context(), "session", reefernotice.SessionRequest{Token: strings.TrimPrefix(h, "Bearer ")}, &p)
	if status == 200 && !p.Valid() {
		status = 503
	}
	return p, status
}
func rrNoticeRequest(w http.ResponseWriter, r *http.Request, v any) bool {
	if r.Header.Get("Content-Type") != "application/json" {
		return false
	}
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
	return e == nil && rrNoticeDecode(b, v)
}

type ReeferNoticeItem struct {
	ID            string
	PublicationID string
	Revision      int
	CanonicalURL  string
	Message       string
	AvailableAt   time.Time
	Status        string
}

func (s *ReeferNotices) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.URL.RawQuery != "" || r.Header.Get("Origin") != "" || r.Header.Get("Cookie") != "" {
		http.Error(w, "invalid request", 400)
		return
	}
	if strings.HasPrefix(r.URL.Path, reefernotice.ProviderPath) {
		if len(r.Header.Values("Authorization")) != 1 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.cfg.ProviderToken)) != 1 {
			http.Error(w, "unauthorized", 401)
			return
		}
		if r.Method == "GET" && r.URL.Path == reefernotice.ProviderPath+"health" {
			s.mu.Lock()
			ready := s.lock != nil && !s.failed
			s.mu.Unlock()
			if !ready {
				http.Error(w, "unavailable", 503)
				return
			}
			writeJSON(w, 200, map[string]any{"service_id": reefernotice.TargetService, "protocol": reefernotice.Protocol, "chain_id": s.chain, "network": s.cfg.Network, "ready": true})
			return
		}
		var event reefernotice.Event
		if r.Method != "POST" || r.URL.Path != reefernotice.ProviderPath+"publish" || !rrNoticeRequest(w, r, &event) || !event.Valid(s.cfg.ArticleBase, s.cfg.Network, s.chain) {
			http.Error(w, "invalid publication event", 400)
			return
		}
		eligible, status := s.approve(r.Context(), event)
		if status != 200 {
			http.Error(w, "source unavailable", 503)
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.lock == nil || s.failed || r.Context().Err() != nil {
			http.Error(w, "unavailable", 503)
			return
		}
		if prior, ok := s.state.Events[event.IdempotencyKey]; ok {
			if prior.Event.Digest() != event.Digest() {
				http.Error(w, "idempotency conflict", 409)
				return
			}
			writeJSON(w, 200, prior.Receipt)
			return
		}
		if len(s.state.Events) >= rrNoticeMaxEvents {
			http.Error(w, "capacity", 503)
			return
		}
		audience := map[string]uint64{}
		if eligible {
			for id, p := range s.state.Preferences {
				if p.allows() && !p.ConsentAt.After(event.PublishedAt) {
					audience[id] = p.Revision
				}
			}
		}
		rec := reeferNoticeRecord{event, reefernotice.NewReceipt(event, len(audience) > 0, time.Now()), audience}
		next := s.copy()
		next.Events[event.IdempotencyKey] = rec
		if !s.commit(next) {
			http.Error(w, "unavailable", 503)
			return
		}
		writeJSON(w, 200, rec.Receipt)
		return
	}
	if r.URL.Path != reefernotice.UserPath+"preferences" && r.URL.Path != reefernotice.UserPath+"feed" {
		http.NotFound(w, r)
		return
	}
	actor, status := s.actor(r)
	if status != 200 {
		http.Error(w, "session unavailable", status)
		return
	}
	if r.URL.Path == reefernotice.UserPath+"preferences" {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.lock == nil || s.failed {
			http.Error(w, "unavailable", 503)
			return
		}
		p := s.state.Preferences[actor.ID]
		if r.Method == "GET" {
			writeJSON(w, 200, p)
			return
		}
		var q struct {
			Enabled, Muted   bool
			ExpectedRevision uint64
		}
		if r.Method != "PUT" || !rrNoticeRequest(w, r, &q) || q.Muted && !q.Enabled {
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
		if p.Revision == 0 && len(s.state.Preferences) >= rrNoticeMaxOwners {
			http.Error(w, "capacity", 503)
			return
		}
		p = ReeferPreference{p.Revision + 1, q.Enabled, q.Muted, time.Now().UTC()}
		next := s.copy()
		next.Preferences[actor.ID] = p
		if !s.commit(next) {
			http.Error(w, "unavailable", 503)
			return
		}
		writeJSON(w, 200, p)
		return
	}
	if r.Method != "GET" {
		http.Error(w, "method not allowed", 405)
		return
	}
	s.mu.Lock()
	if s.lock == nil || s.failed {
		s.mu.Unlock()
		http.Error(w, "unavailable", 503)
		return
	}
	p := s.state.Preferences[actor.ID]
	records := []reeferNoticeRecord{}
	if p.allows() {
		for _, v := range s.state.Events {
			if v.Audience[actor.ID] == p.Revision {
				records = append(records, v)
			}
		}
	}
	s.mu.Unlock()
	sort.Slice(records, func(i, j int) bool {
		a, b := records[i].Receipt, records[j].Receipt
		if !a.AcceptedAt.Equal(b.AcceptedAt) {
			return a.AcceptedAt.After(b.AcceptedAt)
		}
		return a.DeliveryID < b.DeliveryID
	})
	items := []ReeferNoticeItem{}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	for _, v := range records {
		if len(items) >= 20 {
			break
		}
		ok, status := s.approve(ctx, v.Event)
		if status != 200 {
			http.Error(w, "source unavailable", 503)
			return
		}
		if ok {
			items = append(items, ReeferNoticeItem{v.Receipt.DeliveryID, v.Event.PublicationID, v.Event.Revision, v.Event.CanonicalURL, "New ReeferReview publication", v.Receipt.AcceptedAt, "available_in_app"})
		}
	}
	fresh, status := s.actor(r)
	s.mu.Lock()
	defer s.mu.Unlock()
	if status != 200 || fresh != actor || s.lock == nil || s.failed || s.state.Preferences[actor.ID] != p {
		http.Error(w, "consent or session changed", 409)
		return
	}
	writeJSON(w, 200, struct {
		Items         []ReeferNoticeItem
		Authoritative bool
	}{items, false})
}
