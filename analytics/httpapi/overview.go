package httpapi

import (
	"net/http"

	"github.com/420integrated/420-integrated/analytics/metrics"
	"github.com/420integrated/420-integrated/analytics/model"
)

const HistoryLimit = 256
const LaunchScope = "network-overview"

type Overview struct {
	Status    Status           `json:"status"`
	Ready     bool             `json:"ready"`
	Metrics   []model.Metric   `json:"metrics,omitempty"`
	Snapshot  model.Snapshot   `json:"snapshot,omitempty"`
	Snapshots []model.Snapshot `json:"-"`
}

type overviewCatalog interface {
	View() Overview
	ProjectionStatus() (Status, bool)
}

func (s *Server) launchOverview(w http.ResponseWriter, r *http.Request) {
	if err := validateQuery(r); err != nil {
		badRequest(w, err)
		return
	}
	view := s.catalog.(overviewCatalog).View()
	if !view.Ready {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ready": false, "status": view.Status, "error": "projection_unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) launchMethodologies(w http.ResponseWriter, r *http.Request) {
	if err := validateQuery(r, "limit"); err != nil {
		badRequest(w, err)
		return
	}
	limit, err := boundedLimit(r)
	if err != nil {
		badRequest(w, err)
		return
	}
	type entry struct {
		MetricID    string            `json:"metricId"`
		Methodology model.Methodology `json:"methodology"`
	}
	items := make([]entry, 0, len(metrics.OverviewMetricIDs))
	for _, id := range metrics.OverviewMetricIDs {
		m, err := metrics.OverviewMethodology(id)
		if err != nil {
			resourceUnavailable(w, err)
			return
		}
		items = append(items, entry{id, m})
	}
	items = items[:min(limit, len(items))]
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) launchData(w http.ResponseWriter, r *http.Request, snapshots bool) {
	keys := []string{"limit"}
	if !snapshots {
		keys = append(keys, "metricId")
	}
	if err := validateQuery(r, keys...); err != nil {
		badRequest(w, err)
		return
	}
	limit, err := boundedLimit(r)
	if err != nil {
		badRequest(w, err)
		return
	}
	view := s.catalog.(overviewCatalog).View()
	if !view.Ready {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "projection_unavailable", "status": view.Status})
		return
	}
	if snapshots {
		items := make([]model.Snapshot, 0, min(limit, len(view.Snapshots)))
		for i := len(view.Snapshots) - 1; i >= 0 && len(items) < limit; i-- {
			items = append(items, view.Snapshots[i])
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items), "status": view.Status})
		return
	}
	filter, err := boundedMetricID(r)
	if err != nil {
		badRequest(w, err)
		return
	}
	items := make([]model.Metric, 0, len(view.Metrics))
	for _, item := range view.Metrics {
		if filter == "" || filter == item.ID {
			items = append(items, item)
		}
	}
	items = items[:min(limit, len(items))]
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items), "status": view.Status})
}
