package dashboard

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type Session struct {
	TenantID   string
	SubjectID  string
	Sections   []string
	Actions    []string
	ExpiresAt  time.Time
	Role       string
	FacilityID string
	ZoneID     string
}

type Measurement struct {
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
	At    string  `json:"at"`
}

type Item struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Summary     string       `json:"summary"`
	State       string       `json:"state,omitempty"`
	TenantID    string       `json:"tenantId"`
	Detail      string       `json:"detail,omitempty"`
	Measurement *Measurement `json:"measurement,omitempty"`
}

type Authenticator interface {
	Verify(*http.Request) (Session, error)
}

type Reader interface {
	List(*http.Request, Session, string) ([]Item, error)
}

type Handler struct {
	Auth   Authenticator
	Reader Reader
}

var known = map[string]bool{
	"overview": true, "facilities": true, "plants": true,
	"environment": true, "equipment": true, "cultivation": true,
	"harvests": true, "inventory": true, "advice": true,
	"notifications": true, "administration": true, "genetics": true, "lineage": true, "plant_history": true,
}

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store, private")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if h.Auth == nil || h.Reader == nil {
		http.Error(w, "private dashboard unavailable", http.StatusServiceUnavailable)
		return
	}
	session, err := h.Auth.Verify(r)
	if err != nil || session.TenantID == "" || session.SubjectID == "" || !session.ExpiresAt.After(time.Now()) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	path := r.URL.Path
	if path == "/v1/private/session" {
		sections := make([]string, 0, len(session.Sections))
		used := map[string]bool{}
		for _, section := range session.Sections {
			if !known[section] || used[section] {
				http.Error(w, "invalid session", http.StatusForbidden)
				return
			}
			used[section] = true
			sections = append(sections, section)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(struct {
			Version       string   `json:"version"`
			Authenticated bool     `json:"authenticated"`
			TenantID      string   `json:"tenantId"`
			SubjectID     string   `json:"subjectId"`
			Sections      []string `json:"sections"`
			ExpiresAt     string   `json:"expiresAt"`
		}{"grow-private-v1", true, session.TenantID, session.SubjectID, sections, session.ExpiresAt.UTC().Format(time.RFC3339Nano)})
		return
	}
	const prefix = "/v1/private/dashboard/"
	if !strings.HasPrefix(path, prefix) {
		http.NotFound(w, r)
		return
	}
	section := strings.TrimPrefix(path, prefix)
	if !known[section] {
		http.NotFound(w, r)
		return
	}
	authorized := false
	for _, s := range session.Sections {
		if s == section {
			authorized = true
			break
		}
	}
	if !authorized {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var records []Item
	var page *PageInfo
	if r.URL.Query().Has("pageSize") || r.URL.Query().Has("after") || r.URL.Query().Has("search") || r.URL.Query().Has("state") {
		reader, ok := h.Reader.(PageReader)
		if !ok {
			http.Error(w, "private pagination unavailable", http.StatusServiceUnavailable)
			return
		}
		var info PageInfo
		records, info, err = reader.Page(r, session, section)
		page = &info
	} else {
		records, err = h.Reader.List(r, session, section)
	}
	if errors.Is(err, ErrPageQuery) {
		http.Error(w, "invalid private page query", http.StatusBadRequest)
		return
	}
	if errors.Is(err, ErrPageScope) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if err != nil {
		http.Error(w, "private data unavailable", http.StatusServiceUnavailable)
		return
	}
	if len(records) > 500 || page != nil && (page.Size < 1 || page.Size > 100 || len(records) > page.Size || len(page.Next) > 2048 || page.Next != "" && len(records) != page.Size) {
		http.Error(w, "private result too large", http.StatusServiceUnavailable)
		return
	}
	summaryLimit, detailLimit := 1000, 2000
	if section == "advice" {
		summaryLimit, detailLimit = 3500, 8000
	}
	found := map[string]bool{}
	for _, item := range records {
		if item.TenantID != session.TenantID || item.ID == "" || found[item.ID] || len(item.Title) > 160 || len(item.Summary) > summaryLimit || len(item.Detail) > detailLimit {
			http.Error(w, "private projection rejected", http.StatusServiceUnavailable)
			return
		}
		found[item.ID] = true
	}
	if records == nil {
		records = []Item{}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(struct {
		Version  string    `json:"version"`
		TenantID string    `json:"tenantId"`
		Section  string    `json:"section"`
		Items    []Item    `json:"items"`
		Page     *PageInfo `json:"page,omitempty"`
	}{"grow-private-v1", session.TenantID, section, records, page})
}
