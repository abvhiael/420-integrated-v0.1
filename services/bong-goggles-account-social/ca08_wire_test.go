package social

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCA08CanonicalWireBoundary(t *testing.T) {
	id := "12345678-1234-4234-8234-123456789abc"
	valid := `{"requestId":"` + id + `","expectedRevision":1,"command":{"type":"draw","seat":0,"version":0}}`
	decode := func(raw string) error {
		r := httptest.NewRequest("POST", "/v1/canasta-matches/action", strings.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		_, e := decodeCanastaAction(r)
		return e
	}
	if e := decode(valid); e != nil {
		t.Fatal("canonical envelope rejected", e)
	}
	for _, raw := range []string{
		strings.Replace(valid, "requestId", "RequestID", 1),
		strings.Replace(valid, `"expectedRevision":1`, `"expectedRevision":null`, 1),
		strings.Replace(valid, `"expectedRevision":1`, `"expectedRevision":1,"ExpectedRevision":1`, 1),
		strings.Replace(valid, `"seat":0,`, "", 1),
		strings.Replace(valid, `"version":0`, `"version":0,"wallet":"injected"`, 1),
		strings.Replace(valid, `"version":0`, `"version":0,"score":5000`, 1),
		strings.Replace(valid, `"version":0`, `"version":0,"bonus":500`, 1),
		strings.Replace(valid, `"version":0`, `"version":0,"wager":100`, 1),
		valid + "{}",
		valid + strings.Repeat(" ", 4096),
	} {
		if e := decode(raw); e == nil {
			t.Fatal("accepted noncanonical or oversized envelope")
		}
	}
	for _, raw := range []string{
		`{"type":"discard","seat":0,"version":1,"card":"forged"}`,
		`{"type":"meld","seat":0,"version":1,"melds":[{"rank":"k","cards":["0:clubs:k","0:clubs:k","0:hearts:k"]}]}`,
		`{"type":"out","seat":0,"version":1,"melds":[{"rank":"k","cards":["0:clubs:k"]}],"discard":"0:clubs:k"}`,
		`{"type":"capture","seat":0,"version":1,"melds":[{"rank":null,"cards":[]}]}`,
		`{"type":"capture","seat":0,"version":1,"melds":[{"rank":"k","cards":null}]}`,
		`{"type":"meld","seat":0,"version":1,"melds":[{"rank":"k","cards":[null]}]}`,
		`{"type":"meld","seat":0,"version":1,"melds":[{"rank":"k","Rank":"k","cards":[]}]}`,
	} {
		if _, e := canastaCommand([]byte(raw)); e == nil {
			t.Fatal("accepted malformed card reference", raw)
		}
	}
	for _, raw := range []string{
		`{"type":"capture","seat":0,"version":1,"melds":[]}`,
		`{"type":"meld","seat":0,"version":1,"melds":[{"rank":"k","cards":["0:clubs:k","1:clubs:k","0:joker:0"]}]}`,
		`{"type":"out","seat":0,"version":1,"melds":[],"discard":""}`,
	} {
		if !json.Valid([]byte(raw)) {
			t.Fatal("invalid fixture", raw)
		}
		if _, e := canastaCommand([]byte(raw)); e != nil {
			t.Fatal("valid wire command rejected", raw, e)
		}
	}
	t.Log("CA08 CANONICAL WIRE BOUNDARY PASS")
}
