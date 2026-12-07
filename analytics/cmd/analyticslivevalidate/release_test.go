package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/analytics/httpapi"
	"github.com/420integrated/420-integrated/analytics/metrics"
	"github.com/420integrated/420-integrated/analytics/model"
)

func retainedFixture(t *testing.T) (releaseManifest, releaseReport) {
	t.Helper()
	now := time.Now().UTC()
	hash := "0x" + strings.Repeat("a", 64)
	p := model.Provenance{Source: "420Indexer", ChainID: 420, IndexedHeight: 100, IndexedAt: now, IndexedHeadHash: hash, FinalityMode: "head"}
	d := identity{ReleaseSHA: strings.Repeat("b", 40), ChainID: 420, GenesisHash: hash, Checkpoint: p}
	list, err := metrics.BuildOverview(p, "2")
	if err != nil {
		t.Fatal(err)
	}
	s, err := model.NewSnapshot(now, p, list)
	if err != nil {
		t.Fatal(err)
	}
	overview := httpapi.Overview{Ready: true, Status: httpapi.Status{ChainID: 420, GenesisHash: hash, IndexedHeight: 100, IndexedAt: now, FreshUntil: now.Add(time.Minute),
		IndexedHeadHash: hash, FinalityMode: "head", SnapshotID: s.ID}, Metrics: list, Snapshot: s}
	var checks []check
	for _, name := range probeNames {
		checks = append(checks, check{Name: name, Passed: true})
	}
	return releaseManifest{Deployment: d}, releaseReport{Schema: releaseSchema, Mode: "release", Qualified: true, Deployment: d,
		StartedAt: now, CompletedAt: now, Checks: checks, Overview: &overview}
}

func TestRetainedReleaseRejectsUnsupportedPass(t *testing.T) {
	for name, alter := range map[string]func(*releaseReport){
		"duplicate":         func(r *releaseReport) { r.Checks = append(r.Checks, r.Checks[0]) },
		"missing":           func(r *releaseReport) { r.Checks = r.Checks[1:] },
		"identity":          func(r *releaseReport) { r.Deployment.ChainID++ },
		"checkpoint":        func(r *releaseReport) { r.Overview.Status.IndexedHeadHash = "different" },
		"missing value":     func(r *releaseReport) { r.Overview.Metrics[0].Value = "" },
		"stale":             func(r *releaseReport) { r.CompletedAt = r.CompletedAt.Add(3 * time.Minute) },
		"legacy diagnostic": func(r *releaseReport) { r.Mode = "diagnostic" },
	} {
		t.Run(name, func(t *testing.T) {
			m, r := retainedFixture(t)
			alter(&r)
			if err := verifyRetained(m, r); err == nil {
				t.Fatal("invalid report qualified")
			}
		})
	}
	m, r := retainedFixture(t)
	if err := verifyRetained(m, r); err != nil {
		t.Fatal(err)
	}
}

func TestOperationalReceiptsRejectTamperingAndDuplicates(t *testing.T) {
	m, _ := retainedFixture(t)
	dir := t.TempDir()
	manifest := filepath.Join(dir, "deployment.json")
	if err := os.Mkdir(filepath.Join(dir, "receipts"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range drillNames {
		data, err := json.Marshal(receipt{Name: name, Deployment: m.Deployment, Passed: true, Observations: []string{"fixture observation"}})
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, "receipts", name+".json"), data, 0600); err != nil {
			t.Fatal(err)
		}
		m.Drills = append(m.Drills, drill{Name: name, SHA256: digest(data)})
	}
	if err := verifyDrills(manifest, m); err != nil {
		t.Fatal(err)
	}
	duplicate := m
	duplicate.Drills = append(append([]drill(nil), m.Drills...), m.Drills[0])
	if err := verifyDrills(manifest, duplicate); err == nil {
		t.Fatal("duplicate operational check passed")
	}
	path := filepath.Join(dir, "receipts", drillNames[0]+".json")
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := verifyDrills(manifest, m); err == nil {
		t.Fatal("tampered operational receipt passed")
	}
}
