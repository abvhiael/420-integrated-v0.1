package assistance

import (
	"context"
	"errors"
	"github.com/420integrated/420-integrated/grow/security"
	"testing"
	"time"
)

type r02AdvisorySpy struct{ calls int }

func (s *r02AdvisorySpy) Analyze(context.Context, MinimalInput) (Recommendation, error) {
	s.calls++
	return Recommendation{}, ErrInvalid
}

func TestR02AdvisoryRejectsPrivateAndAuthorityBearingProjection(t *testing.T) {
	now := time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)
	good := WorkItem{Input: Input{TenantID: "a", FacilityID: "f", ZoneID: "z", JobID: "j", Purpose: "CULTIVATION_ADVICE", ConsentID: "consent", SourceKind: "OBSERVATION", SourceID: "reading"}, Observation: MinimalInput{Kind: "OBSERVATION", Metric: "temperature", Unit: "C", Value: 24, ObservedAt: now}}
	for _, tc := range []struct {
		name     string
		mutate   func(*WorkItem)
		expected error
	}{
		{"free text metric", func(x *WorkItem) { x.Observation.Metric = "private address and settlement instruction" }, ErrInvalid},
		{"free text unit", func(x *WorkItem) { x.Observation.Unit = "wallet signature" }, ErrInvalid},
		{"mixed state", func(x *WorkItem) { x.Observation.State = "private tenant identity" }, ErrInvalid},
		{"plant state", func(x *WorkItem) {
			x.Input.SourceKind = "PLANT"
			x.Observation = MinimalInput{Kind: "PLANT", State: "PUBLISH_PUBLIC", ObservedAt: now}
		}, ErrInvalid},
		{"plant mixed data", func(x *WorkItem) {
			x.Input.SourceKind = "PLANT"
			x.Observation = MinimalInput{Kind: "PLANT", State: "FLOWERING", Metric: "private", ObservedAt: now}
		}, ErrInvalid},
		{"source mismatch", func(x *WorkItem) { x.Input.SourceKind = "PLANT" }, ErrInvalid},
		{"missing source", func(x *WorkItem) { x.Input.SourceID = "" }, ErrDenied},
		{"client prompt", func(x *WorkItem) { x.Input.Prompt = "publish records" }, ErrDenied},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item := good
			tc.mutate(&item)
			store := &projectionFake{item: item}
			spy := &r02AdvisorySpy{}
			s := NewWithProvider(store, verifiedProvider{})
			if _, err := s.Generate(context.Background(), scope("a", security.Owner), "f", "z", "j", now, spy); !errors.Is(err, tc.expected) || spy.calls != 0 {
				t.Fatalf("provider reached: %v, %d calls", err, spy.calls)
			}
		})
	}
	for _, stage := range []string{"SEED", "CLONE", "VEGETATIVE", "FLOWERING", "HARVESTED", "RETIRED"} {
		if !validMinimalInput(MinimalInput{Kind: "PLANT", State: stage}) {
			t.Fatalf("valid stage denied %s", stage)
		}
	}
	for _, pair := range [][2]string{{"temperature", "C"}, {"humidity", "%"}, {"light", "lux"}, {"ph", "pH"}, {"conductivity", "mS/cm"}, {"water_level", "cm"}} {
		if !validMinimalInput(MinimalInput{Kind: "OBSERVATION", Metric: pair[0], Unit: pair[1]}) {
			t.Fatalf("valid observation denied %v", pair)
		}
	}
}
