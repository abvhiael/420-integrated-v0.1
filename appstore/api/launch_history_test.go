package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/420integrated/420-integrated/appstore/catalog"
	"github.com/420integrated/420-integrated/appstore/registry"
	"github.com/420integrated/420-integrated/indexer/model"
)

func TestBoundDiscoveryAndReadOnlyHistory(t *testing.T) {
	digest := "0x" + strings.Repeat("a", 64)
	inactiveID := "0x" + strings.Repeat("b", 64)
	addr := "0x" + strings.Repeat("a", 40)
	version := registry.VersionRecord{
		ServiceID: digest, Version: 1, Implementation: addr, CodeHash: digest, MetadataHash: digest,
		ComponentType: 2, ManifestHash: digest, DependencyRoot: digest, InterfaceHash: digest,
		Active: true, BlockNumber: 2, BlockHash: digest,
	}
	current, inactive := version, version
	current.Version = 2
	inactive.ServiceID, inactive.Active = inactiveID, false
	checkpoint := model.RegistryCheckpoint{
		RegistryBinding: model.RegistryBinding{ChainID: 420, GenesisHash: digest, RegistryAddress: addr, RegistryRuntimeHash: digest, FinalityMode: model.RPCFinalized},
		FinalizedBlock:  3, FinalizedHash: digest,
	}
	doc := catalog.Document{SchemaVersion: catalog.SchemaVersion, ChainID: 420, RegistryAddress: addr,
		FinalizedBlock: 3, Checkpoint: checkpoint, Versions: []registry.VersionRecord{version, current, inactive}}
	inputs := CompositionInputs{SchemaVersion: CompositionInputsSchemaVersion, Applications: []ViewInput{
		{ServiceID: digest, Links: Links{Direct: "https://curation.example.org/unsafe"}, Wallet: WalletInput{Action: "sign"}},
	}}
	views, err := ComposeApplications(doc, 420, inputs)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := New(views)
	if err != nil {
		t.Fatal(err)
	}
	handler := svc.Handler()
	get := func(path string, into any) {
		t.Helper()
		result := httptest.NewRecorder()
		handler.ServeHTTP(result, httptest.NewRequest(http.MethodGet, path, nil))
		if result.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, result.Code, result.Body.String())
		}
		if err := json.Unmarshal(result.Body.Bytes(), into); err != nil {
			t.Fatal(err)
		}
	}
	var list ListResponse
	get("/v1/apps", &list)
	if list.Total != 1 || list.Items[0].Version != 2 || list.Items[0].Links.Direct != "" {
		t.Fatalf("active listing: %+v", list)
	}
	var detail DetailResponse
	get("/v1/apps/"+digest, &detail)
	if detail.Application.Wallet.URI != "" || detail.Application.Links.Direct != "" {
		t.Fatal("curation independently enabled launch")
	}
	var old HistoricalVersion
	get("/v1/app-history/"+digest+"?version=1", &old)
	if old.State != "superseded" || old.Record.Version != 1 {
		t.Fatalf("history: %+v", old)
	}
	get("/v1/app-history/"+inactiveID+"?version=1", &old)
	if old.State != "inactive" {
		t.Fatalf("inactive history: %+v", old)
	}
}
