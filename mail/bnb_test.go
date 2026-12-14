package mail

import (
	"github.com/420integrated/420-integrated/internal/bnbnotice"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBnBMailboxRetry(t *testing.T) {
	s, n := testService()
	h := HTTPHandler{Service: s}
	expiry := time.Now().Unix() + 60
	c := &bnbnotice.Call{ID: "event-bnb", Config: bnbnotice.Config{Sender: "alice.420", Expires: expiry, SigningSeed: make([]byte, 32)}, Route: bnbnotice.Route{Consent: true, Verified: true, Destination: "bob.420", Expires: expiry}}
	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		h.deliverBnB(w, httptest.NewRequest("POST", "/", nil), c)
		if !strings.Contains(w.Body.String(), `"status":"delivered"`) || strings.Contains(w.Body.String(), "bob.420") {
			t.Fatal(w.Body.String())
		}
	}
	if n.Count() != 1 {
		t.Fatal("duplicate mail")
	}
	c.Route.Consent = false
	w := httptest.NewRecorder()
	h.deliverBnB(w, httptest.NewRequest("POST", "/", nil), c)
	if !strings.Contains(w.Body.String(), "suppressed") || n.Count() != 1 {
		t.Fatal("consent")
	}
}
