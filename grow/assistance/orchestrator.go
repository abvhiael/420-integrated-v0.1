package assistance

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"time"

	"github.com/420integrated/420-integrated/grow/security"
)

// MinimalInput is an allowlisted data transfer object; it contains no tenant address,
// user name, media bytes, image metadata, public-location coordinates or credentials.
type MinimalInput struct {
	Kind       string
	Metric     string
	Unit       string
	Value      float64
	State      string
	ObservedAt time.Time
}

// WorkItem is server-resolved, never a client-authored LLM prompt.
type WorkItem struct {
	Input       Input
	Observation MinimalInput
	RequestedBy string
}

// ProjectionStore must recheck source ownership and current consent in its read transaction.
type ProjectionStore interface {
	Resolve(context.Context, string, string, string, string) (WorkItem, error)
}

// AdvisoryProvider receives only this bounded server-projected data.
// It has no methods to control equipment, modify plant history, or publish private data.
// The request nonce and digest bind a result to this exact invocation without
// exposing tenant, subject, job, consent or source identifiers to the provider.
// This is an in-process adapter contract, not a deployed provider protocol.
type AdvisoryRequest struct {
	Nonce string
	Data  MinimalInput
}

func (r AdvisoryRequest) Digest() string {
	raw, err := json.Marshal(r)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

type AdvisoryResponse struct {
	RequestDigest string
	Output        Recommendation
}

type AdvisoryProvider interface {
	ProviderVerifier
	Analyze(context.Context, AdvisoryRequest) (AdvisoryResponse, error)
	// VerifyExchange must verify the canonical receipt and its binding to the
	// precise request and result; an echoed digest alone is not authentication.
	VerifyExchange(context.Context, AdvisoryRequest, AdvisoryResponse) error
}

// validMinimalInput prevents free-form strings or mixed projections from being
// transmitted to an advisory provider, even if a storage adapter is defective.
func validMinimalInput(data MinimalInput) bool {
	switch data.Kind {
	case "PLANT":
		if data.Metric != "" || data.Unit != "" || data.Value != 0 {
			return false
		}
		switch data.State {
		case "SEED", "CLONE", "VEGETATIVE", "FLOWERING", "HARVESTED", "RETIRED":
			return true
		}
	case "OBSERVATION":
		if data.State != "" || math.IsNaN(data.Value) || math.IsInf(data.Value, 0) {
			return false
		}
		switch data.Metric {
		case "temperature":
			return data.Unit == "C"
		case "humidity":
			return data.Unit == "%"
		case "light":
			return data.Unit == "lux"
		case "ph":
			return data.Unit == "pH"
		case "conductivity":
			return data.Unit == "mS/cm"
		case "water_level":
			return data.Unit == "cm"
		}
	}
	return false
}

// Generate is fail-closed until a trusted provider and consent-verifying projection
// store are explicitly configured. A recommendation is never an executable command.
func (s Service) Generate(ctx context.Context, scope Scope, facility, zone, jobID string, now time.Time) (Recommendation, error) {
	if s.Store == nil || s.Provider == nil || jobID == "" ||
		!allowed(scope, facility, zone, security.PlantWrite) {
		return Recommendation{}, ErrDenied
	}
	provider, ok := s.Provider.(AdvisoryProvider)
	if !ok || provider.Authenticate(ctx) != nil {
		return Recommendation{}, ErrDenied
	}
	source, ok := s.Store.(ProjectionStore)
	if !ok {
		return Recommendation{}, ErrDenied
	}
	item, err := source.Resolve(ctx, scope.TenantID, facility, zone, jobID)
	if err != nil {
		return Recommendation{}, err
	}
	if item.Input.TenantID != scope.TenantID || item.Input.FacilityID != facility ||
		item.Input.ZoneID != zone || item.Input.JobID != jobID ||
		item.RequestedBy != scope.Principal.SubjectID ||
		item.Input.Purpose != "CULTIVATION_ADVICE" ||
		item.Input.Prompt != "" || item.Input.ConsentID == "" || item.Input.SourceID == "" ||
		item.Input.RequestedAt.IsZero() || item.Input.RequestedAt.After(now.Add(5*time.Minute)) ||
		item.Input.RequestedAt.Before(now.Add(-24*time.Hour)) {
		return Recommendation{}, ErrDenied
	}
	data := item.Observation
	if item.Input.SourceKind != data.Kind || !validMinimalInput(data) ||
		data.ObservedAt.IsZero() || data.ObservedAt.After(now.Add(5*time.Minute)) ||
		data.ObservedAt.Before(now.AddDate(-2, 0, 0)) {
		return Recommendation{}, ErrInvalid
	}
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return Recommendation{}, ErrDenied
	}
	request := AdvisoryRequest{Nonce: hex.EncodeToString(nonce[:]), Data: data}
	response, err := provider.Analyze(ctx, request)
	if err != nil || response.RequestDigest == "" || response.RequestDigest != request.Digest() ||
		provider.VerifyExchange(ctx, request, response) != nil {
		return Recommendation{}, ErrDenied
	}
	output := response.Output
	if output.TenantID != scope.TenantID || output.FacilityID != facility ||
		output.ZoneID != zone || output.JobID != jobID || output.CreatedAt.Before(item.Input.RequestedAt) {
		return Recommendation{}, ErrDenied
	}
	if err := s.Record(ctx, scope, output, now); err != nil {
		return Recommendation{}, err
	}
	return output, nil
}
