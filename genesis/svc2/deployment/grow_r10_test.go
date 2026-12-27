package deployment

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	eventrepo "github.com/420integrated/420-integrated/events/repository"
	"github.com/420integrated/420-integrated/genesis/svc2/sdk"
	grow "github.com/420integrated/420-integrated/grow/service"
	"github.com/420integrated/420-integrated/location/model"
	"github.com/420integrated/420-integrated/location/repository"
	"github.com/420integrated/420-integrated/location/uikit"
)

func TestGrowR10PublicSourceLifecycle(t *testing.T) {
	dir := t.TempDir()
	pp, ep := filepath.Join(dir, "places.json"), filepath.Join(dir, "events.json")
	if _, err := eventrepo.OpenFileStore(ep); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	lat, lon := 52.123456, -108.654321
	makePlace := func(id string, visibility model.Visibility, precision model.PlacePrecision, category model.Category) model.Place {
		return model.Place{ID: id, Name: "Example " + id, Category: category, Visibility: visibility, Precision: precision, Source: "canonical-source", Owner: model.SubjectRef{Type: "ORGANIZATION", ID: "secret-owner"}, RegistryRecordID: "registry-" + id, Address: "SECRET-STREET", PostalRegion: "SECRET-POSTAL", Region: "SK", Country: "CA", Latitude: &lat, Longitude: &lon, Version: 1, CreatedAt: now, UpdatedAt: now}
	}
	public := make([]model.Place, 0, 640)
	for i := 0; i < 640; i++ {
		category := model.CategoryFarm
		if i%2 == 0 {
			category = model.CategoryBusiness
		}
		public = append(public, makePlace(fmt.Sprintf("place-%04d", i), model.VisibilityPublic, model.PrecisionApproximate, category))
	}
	public[0].Precision = model.PrecisionExactPublic
	all := append(append([]model.Place{}, public...), makePlace("private-facility-secret", model.VisibilityPrivate, model.PrecisionPrivate, model.CategoryFarm), makePlace("unlisted-secret", model.VisibilityUnlisted, model.PrecisionApproximate, model.CategoryBusiness), makePlace("other-venue", model.VisibilityPublic, model.PrecisionApproximate, model.CategoryVenue))
	write := func(rows []model.Place) {
		t.Helper()
		raw, err := json.Marshal(struct {
			Schema string        `json:"schema"`
			Places []model.Place `json:"places"`
		}{"420-location-place-store-v1", rows})
		if err != nil {
			t.Fatal(err)
		}
		tmp := pp + ".tmp"
		if err := os.WriteFile(tmp, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(tmp, pp); err != nil {
			t.Fatal(err)
		}
	}
	write(all)
	policy := &r10PolicyFixture{}
	h, err := NewHandler(Config{PlacesPath: pp, EventsPath: ep, SourceID: "test-publisher", ComplianceTenant: "fixture", CompliancePolicy: policy})
	if err != nil {
		t.Fatal(err)
	}
	source := httptest.NewServer(h)
	defer source.Close()
	client := sdk.Client{BaseURL: source.URL, HTTP: source.Client()}
	consumer := grow.New(client)
	read := func(path string, status int) string {
		t.Helper()
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Cookie", "private-session=secret")
		req.Header.Set("Authorization", "Bearer private-token")
		w := httptest.NewRecorder()
		consumer.ServeHTTP(w, req)
		raw := w.Body.String()
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("status %d want %d: %.200s", w.Code, status, raw)
		}
		for _, secret := range []string{"SECRET-STREET", "SECRET-POSTAL", "secret-owner", "private-facility-secret", "unlisted-secret", "private-token", "private-session", "other-venue"} {
			if strings.Contains(raw, secret) {
				t.Fatal("private or excluded record exposed", secret)
			}
		}
		return raw
	}
	q := uikit.PlaceQuery{Category: "FARM,BUSINESS", Limit: 100}
	seen := map[string]bool{}
	revision := ""
	for {
		page, err := client.PlacesPage(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != 640 || len(page.Items) > 100 {
			t.Fatalf("unexpected total/page: %d/%d", page.Total, len(page.Items))
		}
		if revision == "" {
			revision = page.Revision
		}
		if page.Revision != revision {
			t.Fatal("stable source revision changed")
		}
		for _, item := range page.Items {
			if seen[item.ID] || item.Source != "canonical-source" || item.RegistryRecordID != "registry-"+item.ID {
				t.Fatal("duplicate or wrong provenance", item.ID)
			}
			seen[item.ID] = true
			if item.ID == "place-0000" {
				if item.Kind != uikit.KindPin || item.Latitude == nil || *item.Latitude != lat {
					t.Fatal("exact public pin changed")
				}
			} else if item.Kind != uikit.KindArea || item.Latitude != nil || item.Longitude != nil {
				t.Fatal("approximate coordinates exposed")
			}
		}
		if page.NextOffset == nil {
			break
		}
		q.Offset, q.Revision = *page.NextOffset, revision
	}
	if len(seen) != 640 {
		t.Fatal("pagination incomplete", len(seen))
	}
	raw := read("/v1/grow/places?limit=100", 200)
	if !strings.Contains(raw, "registry-place-0000") || strings.Contains(raw, "verified") {
		t.Fatal("provenance not preserved")
	}
	read("/v1/grow/places?limit=100&offset=100&revision="+revision, 200)
	read("/v1/grow/places?offset=100", 400)
	read("/v1/grow/places?private=true", 400)
	read("/v1/private/dashboard/plants", 404)
	all[640].Name = "modified private facility"
	write(all)
	read("/v1/grow/places?limit=100&offset=100&revision="+revision, 200)
	store, err := repository.OpenExistingFileStore(pp)
	if err != nil {
		t.Fatal(err)
	}
	item, err := store.Get("place-0000")
	if err != nil {
		t.Fatal(err)
	}
	item.Visibility, item.Precision, item.Version, item.UpdatedAt = model.VisibilityPrivate, model.PrecisionPrivate, 2, now.Add(time.Second)
	if _, err := store.Update(item, 1); err != nil {
		t.Fatal(err)
	}
	read("/v1/grow/places?limit=100&offset=100&revision="+revision, 409)
	if raw = read("/v1/grow/places?limit=100", 200); strings.Contains(raw, "place-0000") || strings.Contains(raw, "52.123456") {
		t.Fatal("withdrawn pin remained visible")
	}
	all = store.ListAll()
	for i, item := range all {
		if item.ID == "place-0001" {
			all = append(all[:i], all[i+1:]...)
			break
		}
	}
	write(all)
	if raw = read("/v1/grow/places?query=place-0001", 200); !strings.Contains(raw, `"total":0`) {
		t.Fatal("removed listing remained")
	}
	policy.withdrawn = true
	if raw = read("/v1/grow/places", 200); !strings.Contains(raw, `"total":0`) {
		t.Fatal("policy withdrawal ignored")
	}
	policy.offline = true
	read("/v1/grow/places", 503)
	policy.offline, policy.withdrawn = false, false
	if err := os.Remove(pp); err != nil {
		t.Fatal(err)
	}
	read("/v1/grow/places", 503)
	if _, err := os.Stat(pp); !os.IsNotExist(err) {
		t.Fatal("missing snapshot recreated by public reader")
	}
	write(all)
	read("/v1/grow/places", 200)
	if err := os.WriteFile(pp, []byte("malformed publisher SECRET-STREET"), 0600); err != nil {
		t.Fatal(err)
	}
	read("/v1/grow/places", 503)
	t.Log("640 public listings traversed; private/unlisted excluded, provenance preserved, revision invalidated, removal/policy/outage recovery passed")
}
