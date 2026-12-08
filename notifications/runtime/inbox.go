package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"

	appregistry "github.com/420integrated/420-integrated/appstore/registry"
	appwallet "github.com/420integrated/420-integrated/appstore/wallet"
	"github.com/420integrated/420-integrated/indexer/decoder"
	"github.com/420integrated/420-integrated/indexer/model"
)

const notificationServiceDescriptor = "420/service/notifications/v1"

var notificationServiceID = decoder.ProtocolRegistryServiceID(notificationServiceDescriptor)

type snapshotSource interface {
	Snapshot(context.Context) (appregistry.Snapshot, error)
	VerifyPersistedCheckpoint(context.Context, model.RegistryCheckpoint) error
	VerifyPublication(context.Context, model.RegistryCheckpoint, appregistry.VersionRecord) (InboxProvenance, error)
}

type Inbox struct {
	store  *InboxStore
	source snapshotSource
	pin    model.RegistryCheckpoint
	owners map[[32]byte]string
	wallet *appwallet.LaunchPolicy
}

func OpenInbox(store *InboxStore, source snapshotSource, pin model.RegistryCheckpoint, credentials string, policy *appwallet.LaunchPolicy) (*Inbox, error) {
	if store == nil || source == nil || !pin.Valid() || store.state.Release != pin {
		return nil, errors.New("inbox requires a store, finalized source and pin")
	}
	info, err := os.Lstat(credentials)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 65536 {
		return nil, errors.New("owner credentials must be a private regular file")
	}
	f, err := os.Open(credentials)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var inputs map[string]string
	if err := decodeStrict(f, &inputs); err != nil {
		return nil, errors.New("invalid owner credentials")
	}
	if len(inputs) == 0 || len(inputs) > 256 {
		return nil, errors.New("owner credential count is out of bounds")
	}
	owners := make(map[[32]byte]string, len(inputs))
	for name, raw := range inputs {
		digest, err := hex.DecodeString(raw)
		if !deliveryToken.MatchString(name) || err != nil || len(digest) != 32 {
			return nil, errors.New("invalid owner credential hash")
		}
		key := [32]byte(digest)
		if _, exists := owners[key]; exists {
			return nil, errors.New("duplicate owner credential")
		}
		owners[key] = name
	}
	return &Inbox{store: store, source: source, pin: pin, owners: owners, wallet: policy}, nil
}

func (in *Inbox) Poll(ctx context.Context) error {
	prior, err := in.store.checkpoint()
	if err != nil {
		return err
	}
	if err := in.source.VerifyPersistedCheckpoint(ctx, in.pin); err != nil {
		return fmt.Errorf("release checkpoint: %w", err)
	}
	if prior != in.pin {
		if err := in.source.VerifyPersistedCheckpoint(ctx, prior); err != nil {
			return fmt.Errorf("durable checkpoint: %w", err)
		}
	}
	snapshot, err := in.source.Snapshot(ctx)
	if err != nil {
		return err
	}
	cp := snapshot.Checkpoint
	if !cp.Valid() || cp.RegistryBinding != in.pin.RegistryBinding || cp.FinalizedBlock < prior.FinalizedBlock ||
		(cp.FinalizedBlock == prior.FinalizedBlock && cp.FinalizedHash != prior.FinalizedHash) {
		return errors.New("Indexer checkpoint regressed or conflicts with durable finality")
	}
	var active, latest uint32
	items := make([]InboxItem, 0)
	for _, v := range snapshot.Versions {
		if v.ServiceID != notificationServiceID {
			continue
		}
		if v.Version > latest {
			latest = v.Version
			active = 0
			if v.Active && v.ComponentType == 2 {
				active = v.Version
			}
		}
		if v.BlockNumber <= prior.FinalizedBlock || v.ComponentType != 2 {
			continue
		}
		provenance, err := in.source.VerifyPublication(ctx, cp, v)
		if err != nil {
			return err
		}
		id := fmt.Sprintf("%s:%d", v.ServiceID, v.Version)
		items = append(items, InboxItem{
			ID: id, Title: "420Notifications release registered", Body: fmt.Sprintf("ProtocolRegistry published version %d.", v.Version),
			Source: "420Registry", Severity: "info", Canonicality: "finalized", ServiceID: v.ServiceID, Version: v.Version,
			Provenance: provenance,
		})
	}
	if cp == prior {
		return nil
	}
	sort.Slice(items, func(a, b int) bool { return items[a].Version > items[b].Version })
	return in.store.update(func(d *inboxState) error {
		if d.Checkpoint != prior {
			return errors.New("inbox checkpoint concurrently changed")
		}
		for owner, view := range d.Owners {
			if view.Enabled {
				view.Items = append(append([]InboxItem(nil), items...), view.Items...)
				view.Items = view.Items[:min(128, len(view.Items))]
			}
			for i := range view.Items {
				if view.Items[i].Version < latest {
					view.Items[i].Canonicality = "superseded"
				}
			}
			d.Owners[owner] = view
		}
		d.Checkpoint = cp
		d.ActiveVersion = active
		return nil
	})
}

type inboxPreferences struct {
	Enabled bool `json:"enabled"`
}

func (in *Inbox) handler(ready func() bool) http.Handler {
	mux := http.NewServeMux()
	withOwner := func(f func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || len(token) < 32 || len(token) > 256 {
				apiReply(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
				return
			}
			owner, ok := in.owners[sha256.Sum256([]byte(token))]
			if !ok {
				apiReply(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
				return
			}
			f(w, r, owner)
		}
	}
	mux.HandleFunc("GET /v1/notifications", withOwner(func(w http.ResponseWriter, r *http.Request, owner string) {
		state, cp, active := in.store.snapshot(owner)
		cursor := 0
		raw := r.URL.Query().Get("cursor")
		if raw != "" {
			for i, v := range state.Items {
				if v.ID == raw {
					cursor = i + 1
					break
				}
			}
			if cursor == 0 {
				apiReply(w, 400, map[string]string{"error": "invalid_cursor"})
				return
			}
		}
		limit := 50
		if raw := r.URL.Query().Get("limit"); raw != "" {
			v, err := strconv.Atoi(raw)
			if err != nil || v < 1 || v > 100 {
				apiReply(w, 400, map[string]string{"error": "invalid_limit"})
				return
			}
			limit = v
		}
		end := min(cursor+limit, len(state.Items))
		items := state.Items[cursor:end]
		if ready() {
			for i := range items {
				if items[i].Version == active {
					items[i].HandoffURL = in.wallet.URI(cp, items[i].ServiceID, items[i].Version)
				}
			}
		}
		next := ""
		if end < len(state.Items) {
			next = items[len(items)-1].ID
		}
		apiReply(w, 200, map[string]any{"items": items, "nextCursor": next, "authoritative": false, "ingestReady": ready()})
	}))
	mux.HandleFunc("POST /v1/notifications/{id}/read", withOwner(func(w http.ResponseWriter, r *http.Request, owner string) {
		var body struct {
			Read *bool `json:"read"`
		}
		if err := decodeStrict(http.MaxBytesReader(w, r.Body, 1024), &body); err != nil || body.Read == nil {
			apiReply(w, 400, map[string]string{"error": "invalid_read_state"})
			return
		}
		var item InboxItem
		errMissing := errors.New("item not found")
		err := in.store.update(func(d *inboxState) error {
			view := d.Owners[owner]
			for i := range view.Items {
				if view.Items[i].ID == r.PathValue("id") {
					view.Items[i].Read = *body.Read
					item = view.Items[i]
					d.Owners[owner] = view
					return nil
				}
			}
			return errMissing
		})
		if err != nil {
			status := http.StatusServiceUnavailable
			if errors.Is(err, errMissing) {
				status = http.StatusNotFound
			}
			apiReply(w, status, map[string]string{"error": "notification_unavailable"})
			return
		}
		apiReply(w, 200, item)
	}))
	getPreferences := withOwner(func(w http.ResponseWriter, _ *http.Request, owner string) {
		state, _, _ := in.store.snapshot(owner)
		apiReply(w, 200, inboxPreferences{Enabled: state.Enabled})
	})
	putPreferences := withOwner(func(w http.ResponseWriter, r *http.Request, owner string) {
		var input struct {
			Enabled *bool `json:"enabled"`
		}
		if err := decodeStrict(http.MaxBytesReader(w, r.Body, 1024), &input); err != nil || input.Enabled == nil {
			apiReply(w, 400, map[string]string{"error": "invalid_preferences"})
			return
		}
		err := in.store.update(func(d *inboxState) error {
			record := d.Owners[owner]
			record.Enabled = *input.Enabled
			d.Owners[owner] = record
			return nil
		})
		if err != nil {
			apiReply(w, 503, map[string]string{"error": "inbox_unavailable"})
			return
		}
		apiReply(w, 200, inboxPreferences{Enabled: *input.Enabled})
	})
	for _, route := range []string{"/v1/notification-preferences", "/v1/notification-subscriptions/registry"} {
		mux.HandleFunc("GET "+route, getPreferences)
		mux.HandleFunc("PUT "+route, putPreferences)
	}
	return mux
}
