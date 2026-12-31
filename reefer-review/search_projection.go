package reeferreview

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"sort"
	"time"

	"github.com/420integrated/420-integrated/search/reeferprojection"
)

// SearchProjectionHandler serves only current public metadata, never body,
// storage references, sessions, wallet, moderation reasons or private drafts.
func SearchProjectionHandler(s Service, articleBase, token, network string, chain uint64) http.Handler {
	slots := make(chan struct{}, 2)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if !reeferprojection.Authorized(r, token) {
			http.Error(w, "unauthorized", 401)
			return
		}
		if r.Method != http.MethodGet || r.URL.Path != reeferprojection.SourcePath || r.URL.RawQuery != "" {
			http.Error(w, "invalid request", 400)
			return
		}
		if _, ok := s.Rights.(RevisionRightsProvider); !ok || s.Store == nil {
			http.Error(w, "projection unavailable", 503)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "projection busy", 503)
			return
		}
		ctx := r.Context()
		all, err := s.Store.ListAll(ctx)
		if err != nil {
			http.Error(w, "projection unavailable", 503)
			return
		}
		items := make([]reeferprojection.Item, 0)
		genesis := ""
		adapter := Search420Adapter{Writer: discardSearchWriter{}, ArticleBaseURL: articleBase}
		for _, p := range all {
			if p.Status != StatusPublished || p.Visibility != VisibilityPublic {
				continue
			}
			if err = s.VerifyPublicationRights(ctx, p); err != nil {
				if errors.Is(err, ErrRightsInvalidated) {
					continue
				}
				http.Error(w, "projection unavailable", 503)
				return
			}
			if p.RightsProvenance.ChainID != chain || p.RightsProvenance.Network != network || len(items) >= reeferprojection.MaxItems {
				http.Error(w, "projection unavailable", 503)
				return
			}
			if genesis == "" {
				genesis = p.RightsProvenance.GenesisHash
			} else if genesis != p.RightsProvenance.GenesisHash {
				http.Error(w, "projection unavailable", 503)
				return
			}
			result, e := adapter.buildResult(p)
			if e != nil {
				http.Error(w, "projection unavailable", 503)
				return
			}
			items = append(items, reeferprojection.Item{Revision: p.Revision, Result: result})
		}
		current, e := s.Store.ListAll(ctx)
		sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
		sort.Slice(current, func(i, j int) bool { return current[i].ID < current[j].ID })
		if e != nil || !reflect.DeepEqual(all, current) {
			http.Error(w, "publication state changed", 503)
			return
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Result.ID < items[j].Result.ID })
		raw, e := json.Marshal(reeferprojection.Snapshot{Service: ServiceID, Protocol: reeferprojection.Protocol, Chain: chain, Network: network, GenesisHash: genesis, Items: items})
		if e != nil || len(raw) > reeferprojection.MaxBytes {
			http.Error(w, "projection unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	})
}

// Canonical Rights evidence is revision-bound and finalized. Use the immutable
// publication update timestamp, not a request timestamp, for snapshot equality.
func searchProjectionTime(p Publication, fallback time.Time) time.Time {
	if p.RightsProvenance != nil && ValidateRevisionRights(RightsRequestFromEvidence(*p.RightsProvenance), *p.RightsProvenance) == nil && !p.UpdatedAt.IsZero() {
		return p.UpdatedAt.UTC()
	}
	return fallback
}
