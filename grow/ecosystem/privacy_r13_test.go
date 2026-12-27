package ecosystem_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/genesis/svc2/httpapi"
	"github.com/420integrated/420-integrated/genesis/svc2/sdk"
	"github.com/420integrated/420-integrated/grow/assistance"
	"github.com/420integrated/420-integrated/grow/service"
	"github.com/420integrated/420-integrated/location/model"
	"github.com/420integrated/420-integrated/search/architecture"
	"github.com/420integrated/420-integrated/search/privacy"
)

type placeSource struct {
	mu     sync.RWMutex
	places []model.Place
}

func (s *placeSource) ListAll() []model.Place {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.Place(nil), s.places...)
}

func (s *placeSource) replace(places ...model.Place) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.places = places
}

func TestR13PublicLocationProjectionAndNonInterference(t *testing.T) {
	const canary = "R13_PRIVATE_GROW_CANARY"
	now := time.Now().UTC()
	lat, lon := 37.12345, -110.12345
	public := model.Place{
		ID: "public-farm", Name: "Public farm", Category: model.CategoryFarm,
		Visibility: model.VisibilityPublic, Precision: model.PrecisionApproximate,
		Owner:  model.SubjectRef{Type: "account", ID: canary + "-owner"},
		Source: "420Location", RegistryRecordID: "registry-reference", Region: "SK",
		Latitude: &lat, Longitude: &lon, Address: canary + "-address",
		ContactRef: canary + "-contact", MetadataURI: canary + "-metadata",
		Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	hidden := public
	hidden.ID, hidden.Name = canary+"-private", canary+"-name"
	hidden.Visibility, hidden.Precision = model.VisibilityPrivate, model.PrecisionPrivate
	unlisted := hidden
	unlisted.ID, unlisted.Visibility = canary+"-unlisted", model.VisibilityUnlisted
	source := &placeSource{places: []model.Place{public, hidden, unlisted}}
	upstream := httpapi.Server{Places: source}.Handler()
	owner := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Error("private credentials forwarded to public Location")
			http.Error(w, "credential boundary", http.StatusBadRequest)
			return
		}
		upstream.ServeHTTP(w, r)
	}))
	defer owner.Close()
	grow := service.New(sdk.Client{BaseURL: owner.URL, HTTP: owner.Client()})
	read := func(path string, code int) string {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		r.AddCookie(&http.Cookie{Name: "__Host-grow_session", Value: canary})
		r.Header.Set("Authorization", "Bearer "+canary)
		w := httptest.NewRecorder()
		grow.ServeHTTP(w, r)
		if w.Code != code || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		for _, forbidden := range []string{canary, "37.12345", "-110.12345", "tenantId", "subjectId", "verified", "owner", "address", "contactRef", "metadataURI"} {
			if strings.Contains(w.Body.String(), forbidden) {
				t.Fatalf("public response contains %q", forbidden)
			}
		}
		return w.Body.String()
	}
	path := "/v1/grow/places?category=FARM&limit=10"
	before := read(path, 200)
	var result struct {
		Version string `json:"version"`
		Data    struct {
			Total    int    `json:"total"`
			Revision string `json:"revision"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(before), &result); err != nil || result.Version != "v1" || result.Data.Total != 1 || len(result.Data.Revision) != 64 || !strings.Contains(before, "registry-reference") {
		t.Fatalf("invalid public contract: %s", before)
	}
	source.replace(public, hidden, unlisted, hidden)
	// Private mutations and counts must not affect the public response or revision.
	if after := read(path+"&revision="+result.Data.Revision, 200); after != before {
		t.Fatal("private mutation affected public projection")
	}
	if data := read("/v1/grow/places?query="+canary, 200); !strings.Contains(data, `"total":0`) {
		t.Fatal("private record became searchable")
	}
	read("/v1/private/dashboard/plants", 404)
	read("/v1/grow/places?tenantId="+canary, 400)
	// Withdrawal changes the public revision; the old snapshot may not persist.
	source.replace(hidden, unlisted)
	read(path+"&revision="+result.Data.Revision, 409)
	if data := read(path, 200); !strings.Contains(data, `"total":0`) {
		t.Fatal("withdrawn place retained")
	}
	// An invalid publicly marked private-precision record is rejected whole.
	public.Precision = model.PrecisionPrivate
	source.replace(public)
	read(path, 503)
}

func TestR13SearchAdmissionRejectsGrowPrivateAndForgedPublic(t *testing.T) {
	for _, domain := range architecture.GenesisDomains {
		for _, source := range []architecture.SourceBoundary{"420Grow", "420Grow:private", "420Grow:public"} {
			for _, class := range []privacy.Classification{"private_grow", privacy.ClassPublicOnChain, privacy.ClassPublicApplication} {
				candidate := privacy.Candidate{Source: source, Domain: domain, Classification: class, Public: true}
				if privacy.Admit(candidate) == nil || privacy.AdmitGenesis(candidate) == nil {
					t.Fatalf("Grow data admitted: %+v", candidate)
				}
			}
		}
		canonical, ok := privacy.GenesisSource(domain)
		if !ok {
			t.Fatalf("missing canonical source for %s", domain)
		}
		for _, public := range []bool{false, true} {
			if privacy.AdmitGenesis(privacy.Candidate{Source: canonical, Domain: domain, Classification: "private_grow", Public: public}) == nil {
				t.Fatalf("private Grow classification admitted under %s", canonical)
			}
		}
	}
}

func TestR13DeferredExternalActivation(t *testing.T) {
	state := assistance.ExternalFeatures()
	if state.AI != assistance.Deferred || state.Compute != assistance.Deferred || state.PrivateMedia != assistance.Deferred || state.Storage != assistance.Deferred {
		t.Fatal("unapproved external feature advertised")
	}
	for _, key := range []string{"GROW_AI_MODE", "GROW_COMPUTE_MODE", "GROW_PRIVATE_MEDIA_MODE", "GROW_STORAGE_MODE"} {
		for _, value := range []string{"enabled", "live", "public"} {
			if assistance.ValidateExternalModes(func(k string) string {
				if k == key {
					return value
				}
				return "deferred"
			}) == nil {
				t.Fatalf("unapproved mode accepted: %s", key)
			}
		}
	}
}
