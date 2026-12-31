package reeferreview

import (
	"github.com/420integrated/420-integrated/internal/ecosystemshare"
	"net/http"
)

// Only a currently published PUBLIC original with a valid body and rights
// assertion can be referenced. Unlisted is deliberately not public sharing.
func (h HTTP) ecosystemShare(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	id := ecosystemshare.ReadID(r, "/v1/ecosystem-shares/")
	if id == "" {
		http.NotFound(w, r)
		return
	}
	p, _, e := h.Service.GetForActor(r.Context(), "", id)
	if e != nil || p.ID != id || p.Visibility != VisibilityPublic || p.Status != StatusPublished || p.RightsClaim == "" {
		http.NotFound(w, r)
		return
	}
	active, e := h.Service.Identity.Active(r.Context(), p.Author)
	if e != nil || !active {
		http.NotFound(w, r)
		return
	}
	ecosystemshare.Write(w, ecosystemshare.Projection{App: "reefer-review", ID: id, Kind: "publication", Title: p.Title, Summary: p.Summary, Path: "/#article/" + id, Public: true, Shareable: true})
}
