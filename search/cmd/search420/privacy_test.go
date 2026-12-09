package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/search/discovery"
	"github.com/420integrated/420-integrated/search/indexerclient"
)

const (
	publicAddress   = "0x0123456789abcdef0123456789abcdef01234567"
	publicCommons   = "public-search-marker"
	privateCommons  = "restricted-search-marker"
	privateUpstream = "private-suggestion-marker"
	privateBody     = "private-payload-marker"
	privateError    = "private-upstream-error-marker"
)

type capturedLogs struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *capturedLogs) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}
func (l *capturedLogs) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func privacyFixture(t *testing.T) (*httptest.Server, *capturedLogs) {
	t.Helper()
	indexer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data any
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "apiVersion": "v1"})
			return
		case "/ready":
			data = map[string]any{"ready": true, "databaseReady": true, "chainId": "420", "indexedHead": "100"}
		case "/v1/status":
			data = map[string]any{"chainId": "420", "indexedHead": "100", "indexedHeadHash": "0x" + strings.Repeat("c", 64), "indexedHeadTimestamp": strconv.FormatInt(time.Now().Unix(), 10),
				"finality": map[string]any{"mode": "confirmations", "confirmations": "10", "safeHead": "90"}}
		case "/v1/search":
			if r.URL.Query().Get("q") == "upstream error" {
				w.WriteHeader(http.StatusBadGateway)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": privateError}})
				return
			}
			data = []indexerclient.SearchResult{
				{Type: "address", Key: publicAddress, Value: privateUpstream},
				{Type: "private_messenger", Key: privateBody, Value: privateBody},
				{Type: "private_identity", Key: privateBody, Value: privateBody},
			}
		case "/v1/addresses/" + publicAddress:
			data = indexerclient.Address{ChainID: "420", Address: publicAddress}
		case "/v1/services":
			data = []indexerclient.ServiceSummary{}
		case "/v1/protocols/events":
			key := r.URL.Query().Get("objectKey")
			created := indexerclient.ProtocolEvent{ChainID: "420", BlockNumber: "80", BlockHash: "0x" + strings.Repeat("a", 64),
				TransactionHash: "0x" + strings.Repeat("b", 64), Protocol: "420Commons", EventName: "SpaceCreated", ObjectKey: &key,
				Fields: map[string]any{"visibility": discovery.PublicCommonsVisibilityID, "active": true}}
			items := []indexerclient.ProtocolEvent{created}
			if key == privateCommons {
				// A once-public object became DISCOVERABLE_PRIVATE in the latest canonical event.
				updated := created
				updated.EventName = "SpaceUpdated"
				updated.BlockNumber = "81"
				updated.Fields = map[string]any{"visibility": "0xf73683c116c23669bcd0749137417b660abd65dc38f039a9d5f65cb0dd5c4d93",
					"active": true, "privateText": privateBody}
				items = append(items, updated)
			}
			data = indexerclient.ProtocolEventPage{Items: items}
		default:
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"apiVersion": "v1", "data": data})
	}))
	t.Cleanup(indexer.Close)
	cfg, err := loadConfig(env(map[string]string{"SEARCH_INDEXER_URL": indexer.URL}))
	if err != nil {
		t.Fatal(err)
	}
	server, err := newHTTPServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	logs := &capturedLogs{}
	app := httptest.NewUnstartedServer(server.Handler)
	app.Config.ErrorLog = log.New(logs, "", 0)
	app.Start()
	t.Cleanup(app.Close)
	return app, logs
}

func checkPrivateMarkers(t *testing.T, surface, content string) {
	t.Helper()
	for _, marker := range []string{privateCommons, privateUpstream, privateBody, privateError} {
		if strings.Contains(content, marker) {
			t.Fatalf("private marker leaked into %s", surface)
		}
	}
}

func TestPublicAdmissionAcrossSearchSuggestResolve(t *testing.T) {
	app, logs := privacyFixture(t)
	for _, check := range []struct {
		route, query, public string
		status               int
	}{
		{"search", "mixed records", publicAddress, 200},
		{"suggest", "mixed records", publicAddress, 200},
		{"resolve", publicAddress, publicAddress, 200},
		{"search", "commons:" + publicCommons, publicCommons, 200},
		{"suggest", "commons:" + publicCommons, publicCommons, 200},
		{"resolve", "commons:" + publicCommons, publicCommons, 200},
		{"search", "commons:" + privateCommons, `"results":[]`, 200},
		{"suggest", "commons:" + privateCommons, `"suggestions":[]`, 200},
		{"resolve", "commons:" + privateCommons, `"code":"not_found"`, 404},
		{"search", "upstream error", "backend_unavailable", 503},
		{"suggest", "upstream error", "backend_unavailable", 503},
	} {
		resp, err := app.Client().Get(app.URL + "/v1/" + check.route + "?q=" + url.QueryEscape(check.query))
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		checkPrivateMarkers(t, check.route, string(body))
		if resp.StatusCode != check.status || !strings.Contains(string(body), check.public) {
			t.Errorf("%s status=%d body=%s", check.route, resp.StatusCode, body)
		}
	}
	checkPrivateMarkers(t, "server logs", logs.String())
}

func TestBrowserPublicAdmission(t *testing.T) {
	if os.Getenv("SEARCH_BROWSER_TEST") != "1" {
		t.Skip("Chromium qualification is run separately")
	}
	app, logs := privacyFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "../../web/test/public-admission.mjs", app.URL,
		"commons:"+publicCommons, "commons:"+privateCommons, publicCommons, privateCommons, privateUpstream, privateBody, privateError)
	output, err := cmd.CombinedOutput()
	checkPrivateMarkers(t, "browser output", string(output))
	if err != nil {
		t.Fatalf("Search Chromium qualification: %v\n%s", err, output)
	}
	t.Log(string(output))
	checkPrivateMarkers(t, "server logs", logs.String())
}

func TestLoadConfigRejectsNonPublicCommonsVisibility(t *testing.T) {
	for _, value := range []string{
		"private", "restricted", "discoverable", "public, invite_only", "hidden",
		"0xf73683c116c23669bcd0749137417b660abd65dc38f039a9d5f65cb0dd5c4d93",
		"0x59c40c8e2aaf31929c237a4f5f535a0c0992a38955b16c476f7f888beb44a4be",
		"0xcad8edfdfecf9d93a77bbdc90af43485c32e7a4de564491a0b6eccfc0598fce1",
	} {
		if _, err := loadConfig(env(map[string]string{"SEARCH_INDEXER_URL": "http://indexer:8420",
			"SEARCH_PUBLIC_COMMONS_VISIBILITY": value})); err == nil {
			t.Fatal("non-public visibility accepted")
		}
	}
}

func TestTownDiscoveryDeferredAcrossAPI(t *testing.T) {
	app, _ := privacyFixture(t)
	for _, surface := range []string{"search", "suggest", "resolve"} {
		for _, q := range []string{"domain:public_town probe", "domain:blocks,town probe", "420Town:probe", "town:probe", "public_town:probe"} {
			resp, err := app.Client().Get(app.URL + "/v1/" + surface + "?q=" + url.QueryEscape(q))
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil || resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(body), `"code":"domain_deferred"`) {
				t.Fatalf("%s rejected %q incorrectly: %d %s (%v)", surface, q, resp.StatusCode, body, err)
			}
		}
	}
}
