package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/420integrated/420-integrated/analytics/httpapi"
	"github.com/420integrated/420-integrated/analytics/indexerclient"
	"github.com/420integrated/420-integrated/analytics/metrics"
	"github.com/420integrated/420-integrated/analytics/model"
)

const releaseSchema = "420-analytics-release-v1"
const officialNetwork = "developer-hub/manifests/testnet.json"

var releaseRE = regexp.MustCompile(`^[a-f0-9]{40}$`)
var digestRE = regexp.MustCompile(`^[a-f0-9]{64}$`)
var drillNames = []string{"restart-rebuild-determinism", "nonfinalized-reorg-reconciliation",
	"finality-regression-fail-closed", "outage-recovery", "dashboard-load"}
var probeNames = []string{"indexer.before", "health", "readiness", "capabilities", "overview", "methodologies", "scope", "indexer.after"}

type identity struct {
	ReleaseSHA    string           `json:"releaseSha"`
	AnalyticsURL  string           `json:"analyticsUrl"`
	IndexerURL    string           `json:"indexerUrl"`
	ChainID       uint64           `json:"chainId"`
	GenesisHash   string           `json:"genesisHash"`
	Checkpoint    model.Provenance `json:"checkpoint"`
	NetworkSHA256 string           `json:"networkSha256"`
}
type drill struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
}
type releaseManifest struct {
	Schema     string   `json:"schema"`
	Deployment identity `json:"deployment"`
	Drills     []drill  `json:"drills"`
}
type releaseReport struct {
	Schema      string            `json:"schema"`
	Mode        string            `json:"mode"`
	Deployment  identity          `json:"deployment"`
	StartedAt   time.Time         `json:"startedAt"`
	CompletedAt time.Time         `json:"completedAt"`
	Qualified   bool              `json:"qualified"`
	Checks      []check           `json:"checks"`
	Overview    *httpapi.Overview `json:"overview,omitempty"`
	Drills      []drill           `json:"drills"`
}
type receipt struct {
	Name         string   `json:"name"`
	Deployment   identity `json:"deployment"`
	Passed       bool     `json:"passed"`
	Observations []string `json:"observations"`
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func readJSON(path string, out any) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return raw, decodeJSON(bytes.NewReader(raw), out, true)
}

func decodeJSON(r io.Reader, out any, strict bool) error {
	d := json.NewDecoder(r)
	if strict {
		d.DisallowUnknownFields()
	}
	if err := d.Decode(out); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return errors.New("expected exactly one JSON value")
	}
	return nil
}

func publicHTTPS(input string) bool {
	u, err := url.Parse(input)
	return err == nil && u.Scheme == "https" && strings.Contains(u.Hostname(), ".") && u.User == nil &&
		u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && !strings.HasSuffix(input, "/")
}

func loadRelease(path, networkPath string) (releaseManifest, error) {
	var manifest releaseManifest
	if _, err := readJSON(path, &manifest); err != nil {
		return manifest, err
	}
	d := manifest.Deployment
	if manifest.Schema != releaseSchema || !releaseRE.MatchString(d.ReleaseSHA) || strings.Trim(d.ReleaseSHA, "0") == "" ||
		!publicHTTPS(d.AnalyticsURL) || !publicHTTPS(d.IndexerURL) || d.AnalyticsURL == d.IndexerURL || d.ChainID == 0 ||
		!indexerclient.ValidHash(d.GenesisHash) || d.GenesisHash != strings.ToLower(d.GenesisHash) ||
		d.Checkpoint.ChainID != d.ChainID || d.Checkpoint.Source != "420Indexer" || !indexerclient.ValidHash(d.Checkpoint.IndexedHeadHash) ||
		!validFinality(d.Checkpoint) {
		return manifest, errors.New("invalid release, endpoint, genesis or checkpoint identity")
	}
	var network struct {
		SchemaVersion string `json:"schemaVersion"`
		Network       struct {
			Environment string `json:"environment"`
			ChainID     string `json:"chainId"`
		} `json:"network"`
		Services struct {
			Indexer string `json:"indexer"`
		} `json:"services"`
	}
	raw, err := os.ReadFile(networkPath)
	if err != nil {
		return manifest, err
	}
	if err := decodeJSON(bytes.NewReader(raw), &network, false); err != nil {
		return manifest, err
	}
	if !digestRE.MatchString(d.NetworkSHA256) || digest(raw) != d.NetworkSHA256 || network.SchemaVersion != "1.0.0" ||
		network.Network.Environment != "testnet" || network.Network.ChainID != strconv.FormatUint(d.ChainID, 10) ||
		network.Services.Indexer != d.IndexerURL {
		return manifest, errors.New("deployment does not match published testnet manifest")
	}
	if err := verifyDrills(path, manifest); err != nil {
		return manifest, err
	}
	return manifest, nil
}

func verifyDrills(path string, m releaseManifest) error {
	expected := map[string]bool{}
	for _, name := range drillNames {
		expected[name] = true
	}
	for _, d := range m.Drills {
		if !expected[d.Name] || !digestRE.MatchString(d.SHA256) {
			return fmt.Errorf("missing, duplicate or invalid drill %q", d.Name)
		}
		delete(expected, d.Name)
		var r receipt
		raw, err := readJSON(filepath.Join(filepath.Dir(path), "receipts", d.Name+".json"), &r)
		if err != nil {
			return err
		}
		if digest(raw) != d.SHA256 || !r.Passed || r.Deployment != m.Deployment || r.Name != d.Name || len(r.Observations) == 0 {
			return fmt.Errorf("unverified operational receipt %q", d.Name)
		}
		for _, observation := range r.Observations {
			if strings.TrimSpace(observation) == "" {
				return fmt.Errorf("empty drill observation %q", d.Name)
			}
		}
	}
	if len(expected) > 0 {
		return errors.New("operational receipts are incomplete")
	}
	return nil
}

func validFinality(p model.Provenance) bool {
	if p.IndexedHeight == 0 || p.IndexedAt.IsZero() || p.FinalizedHeight > p.SafeHeight || p.SafeHeight > p.IndexedHeight {
		return false
	}
	switch p.FinalityMode {
	case "head":
		return p.SafeHeight == 0 && p.FinalizedHeight == 0 && p.Confirmations == 0
	case "confirmations":
		return p.SafeHeight > 0 && p.FinalizedHeight == 0 && p.Confirmations > 0
	case "finalized":
		return p.FinalizedHeight > 0 && p.SafeHeight == p.FinalizedHeight && p.Confirmations == 0
	}
	return false
}

func validateOverview(o httpapi.Overview, d identity, at time.Time) error {
	p := d.Checkpoint
	s := o.Status
	if !o.Ready || s.Stale || s.Canonical || s.ChainID != d.ChainID || s.GenesisHash != d.GenesisHash ||
		s.IndexedHeight != p.IndexedHeight || s.IndexedHeadHash != p.IndexedHeadHash || s.SafeHeight != p.SafeHeight ||
		s.FinalizedHeight != p.FinalizedHeight || s.FinalityMode != p.FinalityMode || s.Confirmations != p.Confirmations ||
		!s.IndexedAt.Equal(p.IndexedAt) || !s.FreshUntil.After(at) || at.Sub(p.IndexedAt) < 0 || at.Sub(p.IndexedAt) > 2*time.Minute {
		return errors.New("overview does not match the fresh approved checkpoint")
	}
	if o.Snapshot.SchemaVersion != model.SnapshotSchemaVersion {
		return errors.New("release requires a content-bound snapshot")
	}
	if err := model.ValidateSnapshot(o.Snapshot); err != nil {
		return err
	}
	if o.Snapshot.Provenance != p || s.SnapshotID != o.Snapshot.ID || !reflect.DeepEqual(o.Metrics, o.Snapshot.Metrics) {
		return errors.New("overview and snapshot contents disagree")
	}
	lag := ""
	for _, m := range o.Metrics {
		if m.ID == metrics.MetricProjectionLag {
			lag = m.Value
			if lag == "" {
				return errors.New("empty projection lag")
			}
		}
	}
	expected, err := metrics.BuildOverview(p, lag)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(expected, o.Metrics) {
		return errors.New("metric values, provenance or methodology disagree with checkpoint")
	}
	return nil
}

type releaseProbe struct {
	deployment identity
	client     *http.Client
}

func (p releaseProbe) get(path string, want int, out any) error {
	req, err := http.NewRequest(http.MethodGet, p.deployment.AnalyticsURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != want {
		return fmt.Errorf("%s returned %d, expected %d", path, resp.StatusCode, want)
	}
	release := resp.Header.Values("X-420Analytics-Release")
	indexer := resp.Header.Values("X-420Analytics-Indexer")
	if len(release) != 1 || release[0] != p.deployment.ReleaseSHA || len(indexer) != 1 || indexer[0] != digest([]byte(p.deployment.IndexerURL)) {
		return errors.New("deployed Analytics or Indexer identity did not match")
	}
	return decodeJSON(io.LimitReader(resp.Body, httpapi.MaxResponseBytes), out, false)
}
func (p releaseProbe) indexer() (string, error) {
	d := p.deployment
	c, err := indexerclient.NewWithHTTPClient(d.IndexerURL, d.ChainID, 2*time.Minute, p.client)
	if err != nil {
		return "", err
	}
	ctx := context.Background()
	if _, err = c.Health(ctx); err != nil {
		return "", err
	}
	if _, err = c.Readiness(ctx); err != nil {
		return "", err
	}
	genesis, err := c.Genesis(ctx)
	if err != nil {
		return "", err
	}
	if genesis != d.GenesisHash {
		return "", errors.New("Indexer genesis mismatch")
	}
	status, err := c.Status(ctx)
	if err != nil {
		return "", err
	}
	checkpoint, err := status.Checkpoint()
	if err != nil {
		return "", err
	}
	if model.ProvenanceFromIndexer(checkpoint) != d.Checkpoint {
		return "", errors.New("Indexer checkpoint mismatch")
	}
	return status.Lag, nil
}
func qualifyRelease(m releaseManifest, timeout time.Duration) releaseReport {
	d := m.Deployment
	r := releaseReport{Schema: releaseSchema, Mode: "release", Deployment: d, StartedAt: time.Now().UTC(), Qualified: true, Drills: m.Drills}
	p := releaseProbe{deployment: d, client: &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	record := func(name string, err error) {
		c := check{Name: name, Passed: err == nil}
		if err != nil {
			c.Detail = err.Error()
			r.Qualified = false
		}
		r.Checks = append(r.Checks, c)
	}
	lag, err := p.indexer()
	record("indexer.before", err)
	var health struct {
		Service    string
		Status     string
		APIVersion string
	}
	err = p.get("/health", 200, &health)
	if err == nil && (health.Service != "420Analytics" || health.Status != "ok" || health.APIVersion != "v1") {
		err = errors.New("wrong Analytics health identity")
	}
	record("health", err)
	var ready struct{ Ready bool }
	err = p.get("/ready", 200, &ready)
	if err == nil && !ready.Ready {
		err = errors.New("Analytics unready")
	}
	record("readiness", err)
	var caps struct {
		Scope       string
		Canonical   bool
		Rebuildable bool
		RateLimited bool
		Resources   []string
		MetricIDs   []string
	}
	err = p.get("/v1/capabilities", 200, &caps)
	if err == nil && (caps.Scope != httpapi.LaunchScope || caps.Canonical || !caps.Rebuildable || !caps.RateLimited ||
		!reflect.DeepEqual(caps.Resources, []string{"overview", "metrics", "snapshots", "methodologies"}) ||
		!reflect.DeepEqual(caps.MetricIDs, metrics.OverviewMetricIDs)) {
		err = errors.New("capabilities drift from approved launch scope")
	}
	record("capabilities", err)
	var overview httpapi.Overview
	err = p.get("/v1/overview", 200, &overview)
	if err == nil {
		err = validateOverview(overview, d, time.Now().UTC())
	}
	if err == nil {
		expected, buildErr := metrics.BuildOverview(d.Checkpoint, lag)
		if buildErr != nil || !reflect.DeepEqual(expected, overview.Metrics) {
			err = errors.New("published data differs from direct Indexer observation")
		}
	}
	if err == nil {
		r.Overview = &overview
	}
	record("overview", err)
	var methods struct {
		Items []struct {
			MetricID    string
			Methodology model.Methodology
		}
	}
	err = p.get("/v1/methodologies", 200, &methods)
	if err == nil {
		seen := map[string]bool{}
		for _, id := range metrics.OverviewMetricIDs {
			seen[id] = true
		}
		for _, row := range methods.Items {
			want, lookup := metrics.OverviewMethodology(row.MetricID)
			if lookup != nil || !seen[row.MetricID] || want != row.Methodology {
				err = errors.New("invalid or duplicate methodology")
				break
			}
			delete(seen, row.MetricID)
		}
		if err == nil && len(seen) > 0 {
			err = errors.New("incomplete methodology catalog")
		}
	}
	record("methodologies", err)
	for _, surface := range []string{"series", "forecasts", "anomalies", "cohorts", "rankings"} {
		var body struct{ Error string }
		err = p.get("/v1/"+surface, 404, &body)
		if err == nil && body.Error != "feature_deferred" {
			err = errors.New("deferred surface was not explicitly rejected")
		}
		if err != nil {
			break
		}
	}
	record("scope", err)
	after, err := p.indexer()
	if err == nil && lag != after {
		err = errors.New("Indexer lag changed during qualification")
	}
	record("indexer.after", err)
	r.CompletedAt = time.Now().UTC()
	if r.Qualified {
		if err := verifyRetained(m, r); err != nil {
			record("release-integrity", err)
		}
	}
	return r
}
func verifyRetained(m releaseManifest, r releaseReport) error {
	if !r.Qualified || r.Schema != releaseSchema || r.Mode != "release" || r.Deployment != m.Deployment ||
		r.StartedAt.IsZero() || r.CompletedAt.Before(r.StartedAt) || r.Overview == nil ||
		!reflect.DeepEqual(r.Drills, m.Drills) {
		return errors.New("retained PASS lacks approved release identity or operational evidence")
	}
	var names []string
	for _, c := range r.Checks {
		if !c.Passed {
			return fmt.Errorf("retained check failed: %s", c.Name)
		}
		names = append(names, c.Name)
	}
	sort.Strings(names)
	expected := append([]string(nil), probeNames...)
	sort.Strings(expected)
	if !reflect.DeepEqual(names, expected) {
		return errors.New("retained checks are missing or duplicate")
	}
	return validateOverview(*r.Overview, m.Deployment, r.CompletedAt)
}

func releaseMain() {
	path := os.Getenv("ANALYTICS_RELEASE_MANIFEST")
	if path == "" {
		fatal(errors.New("release qualification requires ANALYTICS_RELEASE_MANIFEST"))
	}
	network := os.Getenv("ANALYTICS_NETWORK_MANIFEST")
	if network == "" {
		network = officialNetwork
	}
	m, err := loadRelease(path, network)
	if err != nil {
		fatal(err)
	}
	if path := os.Getenv("ANALYTICS_RETAINED_REPORT"); path != "" {
		var r releaseReport
		if _, err := readJSON(path, &r); err != nil {
			fatal(err)
		}
		if err := verifyRetained(m, r); err != nil {
			fatal(err)
		}
		fmt.Println("verified retained Analytics release evidence")
		return
	}
	timeout := 15 * time.Second
	if raw := os.Getenv("ANALYTICS_LIVE_TIMEOUT"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			fatal(errors.New("ANALYTICS_LIVE_TIMEOUT must be a positive duration"))
		}
		timeout = d
	}
	report := qualifyRelease(m, timeout)
	if err := json.NewEncoder(os.Stdout).Encode(report); err != nil {
		fatal(err)
	}
	if !report.Qualified {
		os.Exit(1)
	}
}
