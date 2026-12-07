package metrics

import (
	"errors"
	"strconv"

	"github.com/420integrated/420-integrated/analytics/architecture"
	"github.com/420integrated/420-integrated/analytics/model"
)

const (
	MetricObservedHead    = "network.observed_head"
	MetricFinalizedHeight = "network.finalized_height"
)

var OverviewMetricIDs = []string{MetricIndexedHeight, MetricObservedHead, MetricSafeHeight, MetricFinalizedHeight, MetricProjectionLag}

// BuildOverview uses the published checkpoint and optional Indexer-reported lag.
func BuildOverview(p model.Provenance, lag string) ([]model.Metric, error) {
	values := map[string]uint64{MetricIndexedHeight: p.IndexedHeight}
	if p.SafeHeight > 0 {
		values[MetricSafeHeight] = p.SafeHeight
	}
	if p.FinalizedHeight > 0 {
		values[MetricFinalizedHeight] = p.FinalizedHeight
	}
	if lag != "" {
		n, err := strconv.ParseUint(lag, 10, 64)
		if err != nil || n > ^uint64(0)-p.IndexedHeight {
			return nil, errors.New("invalid Indexer lag")
		}
		values[MetricProjectionLag] = n
		values[MetricObservedHead] = p.IndexedHeight + n
	}
	labels := map[string]string{MetricIndexedHeight: "Indexed height", MetricObservedHead: "Observed head", MetricSafeHeight: "Safe height",
		MetricFinalizedHeight: "Finalized height", MetricProjectionLag: "Projection lag"}
	out := make([]model.Metric, 0, len(values))
	for _, id := range OverviewMetricIDs {
		value, ok := values[id]
		if !ok {
			continue
		}
		method, err := OverviewMethodology(id)
		if err != nil {
			return nil, err
		}
		m, err := model.NewMetric(id, architecture.MetricNetwork, labels[id], strconv.FormatUint(value, 10), "blocks", method, model.Window{Kind: model.WindowPoint}, p)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

func OverviewMethodology(id string) (model.Methodology, error) {
	m, err := registeredMethodology(id)
	if id == MetricProjectionLag && err == nil {
		m.Version = "v2"
		m.Description = "420Indexer-reported distance from indexed height to observed source head; absent when unknown"
	}
	return m, err
}
