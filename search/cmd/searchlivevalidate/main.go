package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/420integrated/420-integrated/search/architecture"
	"github.com/420integrated/420-integrated/search/httpapi"
	"github.com/420integrated/420-integrated/search/indexerclient"
	"github.com/420integrated/420-integrated/search/pagination"
	"github.com/420integrated/420-integrated/search/qualification"
	searchruntime "github.com/420integrated/420-integrated/search/runtime"
)

type check struct {
	Name   string        `json:"name"`
	Passed bool          `json:"passed"`
	Detail string        `json:"detail,omitempty"`
	Seed   *seedEvidence `json:"seed,omitempty"`
}

type report struct {
	Phase       string      `json:"phase"`
	Mode        string      `json:"mode"`
	SearchURL   string      `json:"searchUrl"`
	StartedAt   time.Time   `json:"startedAt"`
	CompletedAt time.Time   `json:"completedAt"`
	Passed      bool        `json:"passed"`
	Qualified   bool        `json:"qualified"`
	Deployment  *deployment `json:"deployment,omitempty"`
	Checks      []check     `json:"checks"`
}

type validator struct {
	http       *http.Client
	query      string
	deployment *deployment
	report     report
}

func main() {
	mode := os.Getenv("SEARCH_LIVE_MODE")
	switch mode {
	case "", "release":
		mode = "release"
	case "diagnostic":
	default:
		fatal(errors.New("SEARCH_LIVE_MODE must be release or diagnostic"))
	}

	var expected *deployment
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("SEARCH_LIVE_URL")), "/")
	if mode == "release" {
		file, err := os.Open(os.Getenv("SEARCH_LIVE_MANIFEST"))
		if err != nil {
			fatal(fmt.Errorf("release qualification requires SEARCH_LIVE_MANIFEST: %w", err))
		}
		expected, err = readDeployment(file)
		file.Close()
		if err != nil {
			fatal(err)
		}
		if baseURL != "" && baseURL != expected.SearchURL {
			fatal(errors.New("SEARCH_LIVE_URL differs from release manifest"))
		}
		baseURL = expected.SearchURL
	} else if !validEndpoint(baseURL) || os.Getenv("SEARCH_LIVE_MANIFEST") != "" {
		fatal(errors.New("diagnostic mode requires SEARCH_LIVE_URL and no release manifest"))
	}
	timeout := 15 * time.Second
	if raw := strings.TrimSpace(os.Getenv("SEARCH_LIVE_TIMEOUT")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			fatal(errors.New("SEARCH_LIVE_TIMEOUT must be a positive duration"))
		}
		timeout = d
	}
	query := strings.TrimSpace(os.Getenv("SEARCH_LIVE_QUERY"))
	if query == "" {
		query = "420"
	}

	client := &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	result := newValidator(baseURL, client, query, expected).run()
	encoded, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(encoded))
	if !result.Passed {
		os.Exit(1)
	}
}

func newValidator(baseURL string, client *http.Client, query string, expected *deployment) *validator {
	mode := "diagnostic"
	if expected != nil {
		mode = "release"
	}
	return &validator{http: client, query: query, deployment: expected, report: report{
		Phase: "SEARCH-9", Mode: mode, SearchURL: baseURL, StartedAt: time.Now().UTC(), Passed: true, Deployment: expected,
	}}
}

func (v *validator) run() report {
	for _, path := range []string{"health", "readiness", "status"} {
		var status httpapi.OperationalStatus
		err := v.get("/v1/"+path, http.StatusOK, &status)
		if err == nil && (!status.OK || status.State != "ready") {
			err = errors.New("Search is not ready")
		}
		if err == nil {
			err = v.validateSnapshot(status.Snapshot)
		}
		v.record("search."+path, err, nil)
	}
	var caps struct {
		API             string                      `json:"api"`
		CursorSchema    string                      `json:"cursorSchema"`
		Domains         []architecture.ResultDomain `json:"domains"`
		DeferredDomains []architecture.ResultDomain `json:"deferredDomains"`
	}
	err := v.get("/v1/capabilities", http.StatusOK, &caps)
	if err == nil && (caps.API != "420-search-http-v1" || caps.CursorSchema != pagination.CursorSchema) {
		err = errors.New("unexpected Search API or cursor schema")
	}
	if err == nil && (!slices.Equal(caps.Domains, architecture.GenesisDomains) ||
		!slices.Equal(caps.DeferredDomains, architecture.GenesisDeferredDomains())) {
		err = errors.New("Search capabilities do not match the Genesis domain scope")
	}
	v.record("search.capabilities", err, nil)
	for _, surface := range []string{"search", "suggest", "resolve"} {
		for _, probe := range []struct{ name, query string }{
			{"filter", "domain:public_town probe"}, {"object", "420town:probe"},
		} {
			var rejected struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			err := v.get("/v1/"+surface+"?q="+url.QueryEscape(probe.query), http.StatusBadRequest, &rejected)
			if err == nil && rejected.Error.Code != "domain_deferred" {
				err = errors.New("Town query did not return domain_deferred")
			}
			v.record("scope.town."+surface+"."+probe.name, err, nil)
		}
	}

	body, err := v.search(v.query)
	if err == nil {
		err = v.validateSnapshot(body.Snapshot)
	}
	if err == nil {
		err = validateRows(body.Results)
	}
	v.record("search.public-query", err, nil)
	for _, domain := range []string{"messenger", "private_identity", "raw_attention_telemetry"} {
		err := v.get("/v1/search?q="+url.QueryEscape("domain:"+domain+" probe"), http.StatusBadRequest, nil)
		v.record("privacy."+domain, err, nil)
	}

	if v.deployment != nil {
		v.record("indexer.before-seeds", v.verifyIndexer(true), nil)
		for _, seed := range v.deployment.Seeds {
			evidence, err := v.verifySeed(seed)
			v.record("seed."+string(seed.Domain), err, evidence)
		}
		v.record("indexer.after-seeds", v.verifyIndexer(false), nil)
		v.record("search.after-seeds", v.verifySearchStatus(), nil)
	}
	v.report.CompletedAt = time.Now().UTC()
	v.report.Qualified = v.deployment != nil && v.report.Passed
	return v.report
}

func (v *validator) verifySearchStatus() error {
	var status httpapi.OperationalStatus
	if err := v.get("/v1/status", http.StatusOK, &status); err != nil {
		return err
	}
	if !status.OK || status.State != "ready" {
		return errors.New("Search is not ready after seed checks")
	}
	return v.validateSnapshot(status.Snapshot)
}

func (v *validator) validateSnapshot(snapshot pagination.Snapshot) error {
	if err := snapshot.Validate(); err != nil {
		return err
	}
	if v.deployment != nil && snapshot != v.deployment.Checkpoint {
		return errors.New("response does not match the recorded deployment checkpoint")
	}
	return nil
}

func (v *validator) get(path string, expectedStatus int, out any) error {
	req, err := http.NewRequest(http.MethodGet, v.report.SearchURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := v.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != expectedStatus {
		return fmt.Errorf("HTTP %d, expected %d", resp.StatusCode, expectedStatus)
	}
	if d := v.deployment; d != nil {
		release := resp.Header.Values(qualification.ReleaseHeader)
		indexer := resp.Header.Values(qualification.IndexerHeader)
		if len(release) != 1 || release[0] != d.ReleaseSHA ||
			len(indexer) != 1 || indexer[0] != qualification.IndexerIdentity(d.IndexerURL) {
			return errors.New("Search release or configured Indexer identity does not match manifest")
		}
	}
	if out == nil {
		return nil
	}
	return readJSON(io.LimitReader(resp.Body, 16<<20), out, false)
}

func (v *validator) verifyIndexer(genesis bool) error {
	d := v.deployment
	client, err := indexerclient.NewWithHTTPClient(d.IndexerURL, d.ChainID, 0, v.http)
	if err != nil {
		return err
	}
	ctx := context.Background()
	if genesis {
		if err := client.Qualified(ctx); err != nil {
			return err
		}
		block, err := client.Block(ctx, "0")
		if err != nil {
			return fmt.Errorf("read Indexer genesis: %w", err)
		}
		if block.Number != "0" || !strings.EqualFold(block.Hash, d.GenesisHash) {
			return errors.New("Indexer genesis does not match manifest")
		}
	}
	status, err := client.Status(ctx)
	if err != nil {
		return err
	}
	snapshot, err := searchruntime.SnapshotFromStatus(status)
	if err != nil {
		return err
	}
	return v.validateSnapshot(snapshot)
}

func (v *validator) search(query string) (httpapi.SearchResponse, error) {
	var body httpapi.SearchResponse
	err := v.get("/v1/search?q="+url.QueryEscape(query)+"&limit=25", http.StatusOK, &body)
	return body, err
}

func (v *validator) record(name string, err error, evidence *seedEvidence) {
	row := check{Name: name, Passed: err == nil, Seed: evidence}
	if err != nil {
		row.Detail = err.Error()
		v.report.Passed = false
	}
	v.report.Checks = append(v.report.Checks, row)
}

func validEndpoint(value string) bool {
	u, err := url.Parse(value)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" &&
		u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" &&
		strings.TrimSpace(value) == value && !strings.HasSuffix(value, "/")
}

func readJSON(r io.Reader, out any, strict bool) error {
	decoder := json.NewDecoder(r)
	if strict {
		decoder.DisallowUnknownFields()
	}
	if err := decoder.Decode(out); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return errors.New("expected exactly one JSON value")
	}
	return nil
}

func fatal(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(2) }
