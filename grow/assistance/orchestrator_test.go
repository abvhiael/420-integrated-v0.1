package assistance

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/grow/security"
)

type projectionFake struct {
	fakeStore
	item  WorkItem
	reads int
}

func (f *projectionFake) Resolve(_ context.Context, _, _, _, _ string) (WorkItem, error) {
	f.reads++
	return f.item, nil
}

type adviceFake struct {
	verifiedProvider
	output    Recommendation
	called    bool
	authErr   error
	proofErr  error
	badDigest bool
	request   AdvisoryRequest
}

func (f *adviceFake) Authenticate(context.Context) error { return f.authErr }

func (f *adviceFake) VerifyExchange(_ context.Context, _ AdvisoryRequest, _ AdvisoryResponse) error {
	return f.proofErr
}

func (f *adviceFake) Analyze(_ context.Context, request AdvisoryRequest) (AdvisoryResponse, error) {
	input := request.Data
	f.request = request
	if input.Kind != "OBSERVATION" || input.Metric != "temperature" || input.Unit != "C" {
		return AdvisoryResponse{}, ErrInvalid
	}
	f.called = true
	digest := request.Digest()
	if f.badDigest {
		digest = "wrong"
	}
	return AdvisoryResponse{RequestDigest: digest, Output: f.output}, nil
}

func TestMinimalAdvisoryGenerationNeverControlsEquipment(t *testing.T) {
	now := time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)
	ctx := context.Background()
	item := WorkItem{
		RequestedBy: "operator",
		Input: Input{TenantID: "a", FacilityID: "f", ZoneID: "z", JobID: "j",
			Purpose: "CULTIVATION_ADVICE", ConsentID: "consent", SourceKind: "OBSERVATION",
			SourceID: "reading", RequestedAt: now.Add(-time.Minute)},
		Observation: MinimalInput{Kind: "OBSERVATION", Metric: "temperature", Unit: "C",
			Value: 24.5, ObservedAt: now.Add(-time.Minute)},
	}
	f := &projectionFake{item: item}
	out := Recommendation{TenantID: "a", FacilityID: "f", ZoneID: "z", JobID: "j", ID: "r",
		Provider: "internal", Model: "advisory-v1", Text: "Investigate temperature trend",
		Explanation: "One sensor reading is insufficient to establish a trend",
		Limitations: "Verify sensor calibration and inspect environment manually",
		Confidence:  "LOW", CreatedAt: now}
	provider := &adviceFake{output: out}
	s := NewWithProvider(f, provider)
	got, err := s.Generate(ctx, scope("a", security.Owner), "f", "z", "j", now)
	if err != nil || !provider.called || got.ID != "r" || len(f.outputs) != 1 {
		t.Fatalf("advisory-only generation: %+v %v", got, err)
	}
	f.item.Input.TenantID = "b"
	provider.called = false
	if _, err := s.Generate(ctx, scope("a", security.Owner), "f", "z", "j", now); !errors.Is(err, ErrDenied) || provider.called {
		t.Fatalf("cross tenant projection reached provider: %v", err)
	}
	f.item.Input.TenantID = "a"
	f.item.Observation.Value = math.NaN()
	if _, err := s.Generate(ctx, scope("a", security.Owner), "f", "z", "j", now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("nonfinite observation reached provider: %v", err)
	}
}

func TestProviderNeedsExplicitWorkerConfiguration(t *testing.T) {
	now := time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)
	f := &projectionFake{item: WorkItem{Input: Input{TenantID: "a", FacilityID: "f",
		ZoneID: "z", JobID: "j", Purpose: "CULTIVATION_ADVICE", ConsentID: "consent"},
		Observation: MinimalInput{Kind: "PLANT", State: "FLOWERING", ObservedAt: now}}}
	s := New(f)
	if _, err := s.Generate(context.Background(), scope("a", security.Owner), "f", "z", "j", now); !errors.Is(err, ErrDenied) {
		t.Fatalf("unverified worker accepted: %v", err)
	}
	if _, err := NewWithProvider(f, &adviceFake{}).Generate(context.Background(), scope("a", security.Reviewer), "f", "z", "j", now); !errors.Is(err, ErrDenied) {
		t.Fatalf("read-only user initiated AI inference: %v", err)
	}
}
