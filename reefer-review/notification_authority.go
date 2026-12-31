package reeferreview

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	"io"
	"net/http"
	"strings"
)

func NotificationAuthorityHandler(s Service, security SessionSecurity, base, credential string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if !reefernotice.ValidSecret(credential) || len(r.Header.Values("Authorization")) != 1 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+credential)) != 1 {
			http.Error(w, "unauthorized", 401)
			return
		}
		if r.Method != "POST" || r.URL.RawQuery != "" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Origin") != "" || r.Header.Get("Cookie") != "" {
			http.Error(w, "invalid request", 400)
			return
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		d.DisallowUnknownFields()
		decode := func(v any) bool { return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF }
		switch r.URL.Path {
		case reefernotice.SourcePath + "session":
			var q reefernotice.SessionRequest
			if !decode(&q) || q.Token == "" || len(q.Token) > 4096 {
				http.Error(w, "invalid request", 400)
				return
			}
			c, e := security.Verify(r.Context(), q.Token)
			if e != nil {
				if errors.Is(e, ErrSessionUnavailable) {
					http.Error(w, "unavailable", 503)
				} else {
					http.Error(w, "unauthorized", 401)
				}
				return
			}
			writeJSON(w, 200, reefernotice.Principal{ID: reefernotice.Hash([]any{"reefer-notice-owner-v1", c.ChainID, c.Network, strings.ToLower(c.Wallet)}), SessionBinding: reefernotice.Hash([]any{"reefer-notice-session-v1", c.SessionID, c.Subject, c.Wallet, c.ChainID, c.Network})})
		case reefernotice.SourcePath + "publication":
			var q reefernotice.Event
			if !decode(&q) || !q.Valid(base, security.ExpectedNetwork, security.ExpectedChainID) {
				http.Error(w, "invalid event", 400)
				return
			}
			if _, ok := s.Rights.(RevisionRightsProvider); !ok || s.Store == nil {
				http.Error(w, "unavailable", 503)
				return
			}
			approval := reefernotice.Approval{EventDigest: q.Digest()}
			p, e := s.Store.Get(r.Context(), q.PublicationID)
			if errors.Is(e, ErrNotFound) {
				writeJSON(w, 200, approval)
				return
			}
			if e != nil {
				http.Error(w, "unavailable", 503)
				return
			}
			if p.Status != StatusPublished || p.Visibility != VisibilityPublic || p.Revision != q.Revision {
				writeJSON(w, 200, approval)
				return
			}
			if e = s.VerifyPublicationRights(r.Context(), p); e != nil {
				if errors.Is(e, ErrRightsInvalidated) {
					writeJSON(w, 200, approval)
					return
				}
				http.Error(w, "unavailable", 503)
				return
			}
			rows, e := s.Store.ListRevisions(r.Context(), p.ID)
			if e != nil {
				http.Error(w, "unavailable", 503)
				return
			}
			// Only the original public publication event is eligible; edits cannot
			// synthesize a new publication event or revive an initially private one.
			first := 0
			public := false
			for _, rev := range rows {
				if rev.RightsProvenance != nil && (first == 0 || rev.Number < first) {
					first = rev.Number
					public = rev.Visibility == VisibilityPublic
				}
			}
			if first != q.Revision || !public {
				writeJSON(w, 200, approval)
				return
			}
			current, e := notificationEvent(p, base)
			if e != nil || current.Digest() != q.Digest() {
				http.Error(w, "event mismatch", 409)
				return
			}
			latest, e := s.Store.Get(r.Context(), p.ID)
			if e != nil || latest.Status != p.Status || latest.Visibility != p.Visibility || latest.Revision != p.Revision || !latest.UpdatedAt.Equal(p.UpdatedAt) {
				http.Error(w, "state changed", 503)
				return
			}
			approval.Eligible = true
			writeJSON(w, 200, approval)
		default:
			http.NotFound(w, r)
		}
	})
}
