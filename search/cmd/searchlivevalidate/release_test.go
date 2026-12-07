package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/search/architecture"
	"github.com/420integrated/420-integrated/search/httpapi"
	"github.com/420integrated/420-integrated/search/pagination"
	"github.com/420integrated/420-integrated/search/privacy"
	"github.com/420integrated/420-integrated/search/qualification"
	"github.com/420integrated/420-integrated/search/result"
)

func fixtureDeployment() deployment {
	d := deployment{
		Schema: manifestSchema, ReleaseSHA: strings.Repeat("a", 40),
		SearchURL: "http://search.example", IndexerURL: "http://indexer.example",
		ChainID: 420, GenesisHash: "0x" + strings.Repeat("b", 64),
		Checkpoint: pagination.Snapshot{ChainID: 420, IndexedHeight: 10,
			IndexedBlockHash: "0x" + strings.Repeat("c", 64), FinalityMode: "finalized", SafeHeight: 10, FinalizedHeight: 10},
	}
	for domain, prefix := range map[architecture.ResultDomain]string{
		"block": "block", "transaction": "tx", "address": "address", "contract": "contract", "service": "service",
		"name": "name", "public_identity": "identity", "asset": "asset", "validator": "validator",
		"market_listing": "market", "rights_record": "rights", "public_commons": "commons", "public_pulse": "pulse",
	} {
		source, _ := privacy.GenesisSource(domain)
		d.Seeds = append(d.Seeds, seed{Domain: domain, Query: prefix + ":seed", SourceKey: string(domain) + "-key",
			Source: source, Authority: "expected authority"})
	}
	return d
}

func parseFixture(t *testing.T, d deployment) (*deployment, error) {
	t.Helper()
	data, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return readDeployment(bytes.NewReader(data))
}

func TestExampleReleaseManifest(t *testing.T) {
	file, err := os.Open("../../deploy/testnet-validation-manifest.example.json")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := readDeployment(file); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseManifestRejectsIncompleteAndDuplicateSeeds(t *testing.T) {
	for name, alter := range map[string]func(*deployment){
		"missing contract": func(d *deployment) {
			for i, seed := range d.Seeds {
				if seed.Domain == architecture.DomainContract {
					d.Seeds = append(d.Seeds[:i], d.Seeds[i+1:]...)
					return
				}
			}
		},
		"duplicate domain":   func(d *deployment) { d.Seeds = append(d.Seeds, d.Seeds[0]) },
		"empty key":          func(d *deployment) { d.Seeds[0].SourceKey = "" },
		"wrong exact domain": func(d *deployment) { d.Seeds[0].Query = "a text search" },
		"wrong source":       func(d *deployment) { d.Seeds[0].Source = "private" },
		"wrong chain":        func(d *deployment) { d.ChainID++ },
		"short commit":       func(d *deployment) { d.ReleaseSHA = "3792615" },
		"missing genesis":    func(d *deployment) { d.GenesisHash = "" },
	} {
		t.Run(name, func(t *testing.T) {
			d := fixtureDeployment()
			alter(&d)
			if _, err := parseFixture(t, d); err == nil {
				t.Fatal("accepted invalid release manifest")
			}
		})
	}
}

func TestLiveReleaseQualification(t *testing.T) {
	for _, scenario := range []string{
		"pass", "empty contract", "duplicate contract", "wrong object", "wrong domain", "wrong source",
		"wrong authority", "Town advertised", "Town accepted", "wrong provenance chain", "wrong result checkpoint", "missing Search SHA",
		"wrong Search SHA", "wrong Indexer identity", "duplicate identity header", "wrong genesis", "wrong Indexer checkpoint",
		"diagnostic",
	} {
		t.Run(scenario, func(t *testing.T) {
			r := runFixture(t, scenario)
			if r.Qualified != (scenario == "pass") || r.Passed != (scenario == "pass" || scenario == "diagnostic") {
				t.Fatalf("unexpected report for %s: %+v", scenario, r.Checks)
			}
			names := map[string]bool{}
			seeds := 0
			for _, check := range r.Checks {
				if names[check.Name] {
					t.Fatalf("duplicate evidence record %s", check.Name)
				}
				names[check.Name] = true
				if strings.HasPrefix(check.Name, "seed.") {
					seeds++
					if r.Qualified && (check.Seed == nil || check.Seed.Checkpoint != r.Deployment.Checkpoint) {
						t.Fatalf("missing checkpoint-bound seed evidence: %+v", check)
					}
				}
			}
			if scenario != "diagnostic" && (seeds != len(architecture.GenesisDomains) || !names["seed.contract"]) {
				t.Fatalf("incomplete seed checks: %v", names)
			}
		})
	}
}

func runFixture(t *testing.T, scenario string) report {
	t.Helper()
	d := fixtureDeployment()
	indexer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data any
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "apiVersion": "v1"})
			return
		case "/ready":
			data = map[string]any{"ready": true, "databaseReady": true, "chainId": "420", "indexedHead": "10"}
		case "/v1/blocks/0":
			genesis := d.GenesisHash
			if scenario == "wrong genesis" {
				genesis = d.Checkpoint.IndexedBlockHash
			}
			data = map[string]string{"chainId": "420", "number": "0", "hash": genesis}
		case "/v1/status":
			hash := d.Checkpoint.IndexedBlockHash
			if scenario == "wrong Indexer checkpoint" {
				hash = d.GenesisHash
			}
			data = map[string]any{"chainId": "420", "indexedHead": "10", "indexedHeadHash": hash,
				"indexedHeadTimestamp": strconv.FormatInt(time.Now().Unix(), 10), "finality": map[string]string{"mode": "finalized", "safeHead": "10"}}
		default:
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"apiVersion": "v1", "data": data})
	}))
	defer indexer.Close()
	d.IndexerURL = indexer.URL
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		release := d.ReleaseSHA
		if scenario == "wrong Search SHA" {
			release = strings.Repeat("e", 40)
		}
		if scenario != "missing Search SHA" {
			w.Header().Set(qualification.ReleaseHeader, release)
		}
		if scenario == "duplicate identity header" {
			w.Header().Add(qualification.ReleaseHeader, release)
		}
		endpoint := d.IndexerURL
		if scenario == "wrong Indexer identity" {
			endpoint = "http://different-indexer.example"
		}
		w.Header().Set(qualification.IndexerHeader, qualification.IndexerIdentity(endpoint))
		q := r.URL.Query().Get("q")
		if q == "domain:public_town probe" || q == "420town:probe" {
			if scenario != "Town accepted" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": "domain_deferred"}})
			}
			return
		}
		switch r.URL.Path {
		case "/v1/health", "/v1/readiness", "/v1/status":
			_ = json.NewEncoder(w).Encode(httpapi.OperationalStatus{OK: true, State: "ready", Snapshot: d.Checkpoint})
		case "/v1/capabilities":
			domains := architecture.GenesisProfile().Domains
			if scenario == "Town advertised" {
				domains = append(domains, architecture.DomainPublicTown)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"api": "420-search-http-v1", "cursorSchema": pagination.CursorSchema,
				"domains": domains, "deferredDomains": architecture.GenesisDeferredDomains(),
			})
		case "/v1/search":
			if strings.HasPrefix(q, "domain:") {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			page := httpapi.SearchResponse{Results: []result.Result{}, Snapshot: d.Checkpoint}
			for _, seed := range d.Seeds {
				if seed.Query == q {
					fillSeedResult(t, &page, d.ChainID, seed, scenario)
				}
			}
			_ = json.NewEncoder(w).Encode(page)
		default:
			http.NotFound(w, r)
		}
	}))
	defer app.Close()
	d.SearchURL = app.URL
	expected, err := parseFixture(t, d)
	if err != nil {
		t.Fatal(err)
	}
	if scenario == "diagnostic" {
		expected = nil
	}
	return newValidator(app.URL, app.Client(), "420", expected).run()
}

func fillSeedResult(t *testing.T, page *httpapi.SearchResponse, chain uint64, seed seed, scenario string) {
	t.Helper()
	indexed := page.Snapshot.IndexedHeight
	if seed.Domain == architecture.DomainContract {
		switch scenario {
		case "empty contract":
			return
		case "wrong object":
			seed.SourceKey = "different-contract"
		case "wrong domain":
			seed.Domain = architecture.DomainAddress
		case "wrong source":
			seed.Source = architecture.SourceRegistry
		case "wrong authority":
			seed.Authority = "wrong"
		case "wrong provenance chain":
			chain++
		case "wrong result checkpoint":
			page.Snapshot.IndexedBlockHash = "0x" + strings.Repeat("f", 64)
		}
	}
	row, err := result.New(seed.Domain, seed.SourceKey, architecture.SearchModeResolver, result.Provenance{
		Source: seed.Source, Authority: seed.Authority, ChainID: chain, IndexedHeight: &indexed, IndexedAt: time.Now(),
	}, result.Presentation{Title: "Seed", CanonicalURL: "/seed"})
	if err != nil {
		t.Error(err)
		return
	}
	page.Results = append(page.Results, row)
	if seed.Domain == architecture.DomainContract && scenario == "duplicate contract" {
		page.Results = append(page.Results, row)
	}
}
