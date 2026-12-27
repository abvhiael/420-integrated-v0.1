package sdk

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/420integrated/420-integrated/location/uikit"
)

func TestGrowR10RejectMalformedPublicPages(t *testing.T) {
	revision := strings.Repeat("a", 64)
	item := `{"id":"farm","name":"Farm","category":"FARM","source":"source","kind":"area","region":"SK"}`
	body := func(record string) string {
		return fmt.Sprintf(`{"version":"v1","data":{"items":[%s],"empty":false,"total":1,"revision":"%s"}}`, record, revision)
	}
	q := uikit.PlaceQuery{Category: "FARM,BUSINESS", Limit: 50}
	for name, raw := range map[string]string{
		"private field":    body(strings.Replace(item, `"region":"SK"`, `"region":"SK","owner":"private"`, 1)),
		"private coords":   body(strings.Replace(item, `"region":"SK"`, `"region":"SK","latitude":52,"longitude":-108`, 1)),
		"null coordinates": body(strings.Replace(item, `"region":"SK"`, `"region":"SK","latitude":null`, 1)),
		"duplicate key":    body(strings.Replace(item, `"id":"farm"`, `"id":"farm","id":"other"`, 1)),
		"case alias":       body(strings.Replace(item, `"id":"farm"`, `"ID":"farm"`, 1)),
		"bad category":     body(strings.Replace(item, "FARM", "PRIVATE", 1)),
		"wrong version":    strings.Replace(body(item), `"v1"`, `"v2"`, 1),
		"missing total":    strings.Replace(body(item), `"total":1,`, "", 1),
		"trailing":         body(item) + " {}",
		"large":            body(item) + strings.Repeat(" ", maxResponseBytes),
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(raw))
			}))
			defer server.Close()
			p, err := (Client{BaseURL: server.URL}).PlacesPage(context.Background(), q)
			if err == nil || len(p.Items) != 0 {
				t.Fatal("invalid source accepted")
			}
		})
	}
	t.Run("no redirect or credentials", func(t *testing.T) {
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Error("redirect followed")
		}))
		defer target.Close()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || r.Header.Get("Cache-Control") != "no-store" {
				t.Error("unsafe upstream request")
			}
			http.Redirect(w, r, target.URL, http.StatusFound)
		}))
		defer server.Close()
		if _, err := (Client{BaseURL: server.URL}).PlacesPage(context.Background(), q); err == nil {
			t.Fatal("redirect accepted")
		}
	})
}
