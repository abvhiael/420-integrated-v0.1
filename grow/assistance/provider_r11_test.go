package assistance

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/grow/security"
)

func TestR11ExternalFeaturesFailClosed(t *testing.T) {
	want := ExternalFeaturePolicy{AI: Deferred, Compute: Deferred, PrivateMedia: Deferred, Storage: Deferred}
	if ExternalFeatures() != want {
		t.Fatal("unexpected enabled external capability")
	}
	for _, key := range []string{"GROW_AI_MODE", "GROW_COMPUTE_MODE", "GROW_PRIVATE_MEDIA_MODE", "GROW_STORAGE_MODE"} {
		for _, value := range []string{"", "deferred", "enabled", "live", "true", "fixture", "https://private.example/token"} {
			err := ValidateExternalModes(func(k string) string {
				if k == key {
					return value
				}
				return ""
			})
			if (err == nil) != (value == "" || value == "deferred") {
				t.Fatalf("incorrect activation disposition for %s", key)
			}
			if err != nil && strings.Contains(err.Error(), "private.example") {
				t.Fatal("configuration secret disclosed")
			}
		}
	}
}

func TestR11AuthenticatedProviderRequestResultBinding(t *testing.T) {
	now := time.Now().UTC()
	ctx := context.Background()
	item := WorkItem{RequestedBy: "operator", Input: Input{TenantID: "a", FacilityID: "f", ZoneID: "z", JobID: "j", Purpose: "CULTIVATION_ADVICE", SourceKind: "OBSERVATION", SourceID: "reading", ConsentID: "consent", RequestedAt: now.Add(-time.Minute)}, Observation: MinimalInput{Kind: "OBSERVATION", Metric: "temperature", Unit: "C", Value: 24, ObservedAt: now.Add(-time.Minute)}}
	output := Recommendation{TenantID: "a", FacilityID: "f", ZoneID: "z", JobID: "j", ID: "r", Provider: "internal", Model: "test-only", Text: "Inspect manually", Explanation: "One reading", Limitations: "No validated inference", Confidence: "LOW", CreatedAt: now}
	for _, tc := range []struct {
		name string
		edit func(*projectionFake, *adviceFake)
		read bool
		send bool
	}{
		{"authentication failure before private read", func(_ *projectionFake, p *adviceFake) { p.authErr = errors.New("secret provider credential") }, false, false},
		{"wrong requester", func(s *projectionFake, _ *adviceFake) { s.item.RequestedBy = "other" }, true, false},
		{"stale request", func(s *projectionFake, _ *adviceFake) { s.item.Input.RequestedAt = now.Add(-25 * time.Hour) }, true, false},
		{"wrong digest", func(_ *projectionFake, p *adviceFake) { p.badDigest = true }, true, true},
		{"invalid canonical proof", func(_ *projectionFake, p *adviceFake) { p.proofErr = errors.New("secret invalid receipt") }, true, true},
		{"wrong result scope", func(_ *projectionFake, p *adviceFake) { p.output.TenantID = "other" }, true, true},
		{"result predates request", func(_ *projectionFake, p *adviceFake) { p.output.CreatedAt = now.Add(-time.Hour) }, true, true},
		{"unapproved provider attribution", func(_ *projectionFake, p *adviceFake) { p.output.Provider = "unapproved" }, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, provider := &projectionFake{item: item}, &adviceFake{output: output}
			tc.edit(store, provider)
			got, err := NewWithProvider(store, provider).Generate(ctx, scope("a", security.Owner), "f", "z", "j", now)
			if !errors.Is(err, ErrDenied) || got.ID != "" || (store.reads > 0) != tc.read || provider.called != tc.send || len(store.outputs) != 0 {
				t.Fatalf("invalid execution boundary: reads=%d sent=%v stored=%d err=%v", store.reads, provider.called, len(store.outputs), err)
			}
		})
	}
	store := &projectionFake{item: item}
	if _, err := NewWithProvider(store, verifiedProvider{}).Generate(ctx, scope("a", security.Owner), "f", "z", "j", now); !errors.Is(err, ErrDenied) || store.reads != 0 {
		t.Fatal("result-only verifier used to send private data")
	}
	provider := &adviceFake{output: output}
	svc := NewWithProvider(store, provider)
	if _, err := svc.Generate(ctx, scope("a", security.Owner), "f", "z", "j", now); err != nil {
		t.Fatal(err)
	}
	first := provider.request
	if len(first.Nonce) != 64 || first.Digest() == "" || first.Data != item.Observation {
		t.Fatal("unbound minimal request")
	}
	if _, err := svc.Generate(ctx, scope("a", security.Owner), "f", "z", "j", now); !errors.Is(err, ErrConflict) || len(store.outputs) != 1 {
		t.Fatal("duplicate result admitted")
	}
	if first.Nonce == provider.request.Nonce || first.Digest() == provider.request.Digest() {
		t.Fatal("request challenge reused")
	}
	if err := NewWithProvider(store, &adviceFake{authErr: ErrDenied}).Record(ctx, scope("a", security.Owner), output, now); !errors.Is(err, ErrDenied) {
		t.Fatal("result admitted without authenticated provider")
	}
}
