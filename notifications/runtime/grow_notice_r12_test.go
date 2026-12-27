package runtime

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestR12GrowNoticeRouteFailClosed(t *testing.T) {
	s := &Service{}
	calls := 0
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(204)
	})
	request := func(want int) {
		t.Helper()
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest("POST", "/v1/grow/notifications", nil))
		if w.Code != want {
			t.Fatalf("want %d got %d", want, w.Code)
		}
	}
	request(404)
	if err := s.ConfigureGrowNotice(h); err != nil {
		t.Fatal(err)
	}
	request(503)
	if calls != 0 {
		t.Fatal("unready service dispatched")
	}
	s.ready.Store(true)
	request(204)
	if calls != 1 || s.ConfigureGrowNotice(h) == nil {
		t.Fatal("route configuration mismatch")
	}
}
