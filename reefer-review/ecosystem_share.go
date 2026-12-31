package reeferreview

import (
	"github.com/420integrated/420-integrated/internal/ecosystemshare"
	"net/http"
	"reflect"
)

// Public shares are pointers to the current canonical publication, never
// an independent copy. A requesting reader cannot have the author's
// Wallet session; canonical revision-bound Rights and verified Storage
// are the public admission authority in integrated mode.
func (h HTTP) ecosystemShare(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	id := ecosystemshare.ReadID(r, "/v1/ecosystem-shares/")
	s := h.Service
	ctx := r.Context()
	if id == "" || s.validate() != nil {
		http.NotFound(w, r)
		return
	}
	p, e := s.Store.Get(ctx, id)
	if e != nil || p.ID != id || p.Visibility != VisibilityPublic || p.Status != StatusPublished || p.RightsClaim == "" {
		http.NotFound(w, r)
		return
	}
	if _, e = s.getBody(ctx, p); e != nil {
		http.NotFound(w, r)
		return
	}
	_, strict := s.Rights.(RevisionRightsProvider)
	_, sessionBound := s.Identity.(SessionIdentity)
	if !strict || !sessionBound {
		active, e := s.Identity.Active(ctx, p.Author)
		if e != nil || !active {
			http.NotFound(w, r)
			return
		}
	}
	current, e := s.Store.Get(ctx, id)
	if e != nil || !reflect.DeepEqual(p, current) {
		http.NotFound(w, r)
		return
	}
	ecosystemshare.Write(w, ecosystemshare.Projection{App: "reefer-review", ID: id, Kind: "publication", Title: p.Title, Summary: p.Summary, Path: "/#article/" + id, Public: true, Shareable: true})
}
