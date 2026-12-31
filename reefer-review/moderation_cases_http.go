package reeferreview

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

func decodeEditorialRequest(w http.ResponseWriter, r *http.Request, out any, optional bool) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		if optional && errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return ErrInvalidInput
	}
	return nil
}
func (h HTTP) publicationCases(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method == http.MethodGet {
		h.listModerationCases(w, r, id)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}
	var req SubmitModerationCaseRequest
	if err := decodeEditorialRequest(w, r, &req, false); err != nil {
		writeJSON(w, 400, map[string]string{"error": "BAD_JSON"})
		return
	}
	c, err := h.Service.SubmitModerationCase(r.Context(), actorFromContext(r.Context()), id, req)
	h.respond(w, c, nil, err)
}
func (h HTTP) moderationCases(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(405)
		return
	}
	h.listModerationCases(w, r, "")
}
func (h HTTP) listModerationCases(w http.ResponseWriter, r *http.Request, id string) {
	offset, limit, err := parsePage(r)
	if err != nil {
		h.respond(w, nil, nil, err)
		return
	}
	rows, total, err := h.Service.ListModerationCases(r.Context(), actorFromContext(r.Context()), id, offset, limit)
	if err != nil {
		h.respond(w, nil, nil, err)
		return
	}
	writeJSON(w, 200, ModerationCasePage{Items: rows, NextCursor: pageCursor(offset, len(rows), total)})
}
func (h HTTP) resolveModerationCase(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/v1/moderation/cases/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	var req ResolveModerationCaseRequest
	if err := decodeEditorialRequest(w, r, &req, false); err != nil {
		writeJSON(w, 400, map[string]string{"error": "BAD_JSON"})
		return
	}
	c, err := h.Service.ResolveModerationCase(r.Context(), actorFromContext(r.Context()), id, req)
	h.respond(w, c, nil, err)
}
