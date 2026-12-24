package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/420integrated/420-integrated/appstore/catalog"
	"github.com/420integrated/420-integrated/appstore/curation"
	"github.com/420integrated/420-integrated/appstore/hardening"
	appregistry "github.com/420integrated/420-integrated/appstore/registry"
	"github.com/420integrated/420-integrated/appstore/security"
	"github.com/420integrated/420-integrated/appstore/wallet"
 "github.com/420integrated/420-integrated/indexer/decoder"
)

const CompositionInputsSchemaVersion = 1

// ProtocolRegistry.ComponentType.APPLICATION in the canonical Solidity ABI.
const registryApplication = 2

var (
	ErrInvalidCompositionInputs = errors.New("invalid appstore ApplicationView composition inputs")
	ErrUnknownCompositionApp    = errors.New("ApplicationView input does not match canonical Registry service")
)

type WalletInput struct {
	AppURL               string                   `json:"appUrl,omitempty"`
	Action               string                   `json:"action,omitempty"`
	Permissions          []wallet.Permission      `json:"permissions,omitempty"`
	Capabilities         []wallet.CapabilityScope `json:"capabilities,omitempty"`
	RequiresConfirmation bool                     `json:"requiresConfirmation,omitempty"`
}

type ViewInput struct {
	ServiceID string              `json:"serviceId"`
	Curation  curation.Metadata   `json:"curation,omitempty"`
	Evidence  []security.Evidence `json:"evidence,omitempty"`
	Wallet    WalletInput         `json:"wallet,omitempty"`
	Links     Links               `json:"links,omitempty"`
}

type CompositionInputs struct {
	LaunchPolicy  *wallet.LaunchPolicy `json:"-"`
	SchemaVersion int                  `json:"schemaVersion"`
	Applications  []ViewInput          `json:"applications,omitempty"`
}

type ViewSet struct {
	mu    sync.RWMutex
	views []ApplicationView
}

func NewViewSet() *ViewSet { return &ViewSet{} }

func (s *ViewSet) Rebuild(doc catalog.Document, chainID uint64, inputs CompositionInputs) error {
	if s == nil {
		return ErrInvalidCompositionInputs
	}
	views, err := ComposeApplications(doc, chainID, inputs)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.views = cloneApplicationViews(views)
	return nil
}

func (s *ViewSet) Snapshot() []ApplicationView {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneApplicationViews(s.views)
}

// LoadCompositionInputs reads optional operator-controlled, non-canonical view
// inputs. An empty path means no enrichments are configured. JSON decoding is
// strict so authority-bearing or misspelled fields cannot be silently ignored.
func LoadCompositionInputs(path string) (CompositionInputs, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return CompositionInputs{SchemaVersion: CompositionInputsSchemaVersion}, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return CompositionInputs{}, fmt.Errorf("read ApplicationView inputs: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var inputs CompositionInputs
	if err := dec.Decode(&inputs); err != nil {
		return CompositionInputs{}, fmt.Errorf("%w: %v", ErrInvalidCompositionInputs, err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return CompositionInputs{}, ErrInvalidCompositionInputs
	}
	if inputs.SchemaVersion != CompositionInputsSchemaVersion {
		return CompositionInputs{}, ErrInvalidCompositionInputs
	}
	return inputs, nil
}

// ComposeApplications builds one ApplicationView per canonical service using
// the highest Registry version present in the finalized APPSTORE-3 catalogue.
// Presentation sources can enrich a canonical record but cannot select,
// rewrite or manufacture canonical identity/version/implementation fields.
func ComposeApplications(doc catalog.Document, chainID uint64, inputs CompositionInputs) ([]ApplicationView, error) {
	if doc.SchemaVersion != catalog.SchemaVersion || doc.ChainID == 0 || doc.ChainID != chainID {
		return nil, ErrInvalidCompositionInputs
	}
	if inputs.SchemaVersion != CompositionInputsSchemaVersion {
		return nil, ErrInvalidCompositionInputs
	}
	if _, err := catalog.RestoreProjection(doc); err != nil {
		return nil, fmt.Errorf("%w: canonical catalogue validation failed: %v", ErrInvalidCompositionInputs, err)
	}

	bound := doc.Checkpoint.Valid()
	latest := make(map[string]catalogVersion)
	applicationHistory := make(map[string][]appregistry.VersionRecord)
	for _, record := range doc.Versions {
		id := strings.ToLower(strings.TrimSpace(record.ServiceID))
		if id == "" {
			return nil, ErrInvalidCompositionInputs
		}
		if bound && record.ComponentType == registryApplication {
			applicationHistory[id] = append(applicationHistory[id], record)
		}
		current, ok := latest[id]
		if !ok || record.Version > current.record.Version {
			latest[id] = catalogVersion{record: record}
		}
	}

	byID := make(map[string]ViewInput, len(inputs.Applications))
	for _, input := range inputs.Applications {
		id := strings.ToLower(strings.TrimSpace(input.ServiceID))
		if id == "" {
			return nil, ErrInvalidCompositionInputs
		}
		if _, ok := latest[id]; !ok {
			return nil, ErrUnknownCompositionApp
		}
		if _, duplicate := byID[id]; duplicate {
			return nil, ErrInvalidCompositionInputs
		}
		byID[id] = input
	}

	ids := make([]string, 0, len(latest))
	for id := range latest {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	views := make([]ApplicationView, 0, len(ids))
	for _, id := range ids {
		record := latest[id].record
		input := byID[id]
		state := ""
		var historical []HistoricalVersion
		if bound {
			records := applicationHistory[id]
			if len(records) == 0 {
				continue
			}
			sort.Slice(records, func(i, j int) bool { return records[i].Version > records[j].Version })
			latestVersion := record.Version
			record = records[0]
			state = versionState(record, latestVersion)
			for _, entry := range records {
				if status := versionState(entry, latestVersion); status != "active" {
					historical = append(historical, HistoricalVersion{Record: entry, State: status})
				}
			}
		}

		metadata := input.Curation
        // SmokeSignals is an extension, not a frozen Genesis catalogue item.
        // Enrich only an existing Registry-backed APPLICATION record.
        if bound && id == "0xbaa55560f546f2fb83b8d92bd9df630a75fce2fe341168e37035fe2cf9846005" && record.ComponentType == registryApplication {
            if metadata.Description == "" { metadata.Description = "SmokeSignals — community conversations, public discovery and creator tools. Wallet authorization is independent." }
            if len(metadata.Categories)==0 { metadata.Categories=[]string{"social","community"} }
        }
        if bound && id == decoder.ProtocolRegistryServiceID("420/service/shutterbud/v1") && record.ComponentType == registryApplication {
            if metadata.Description == "" { metadata.Description = "ShutterBud — public photography, creator communities and independent Wallet authorization." }
            if len(metadata.Categories)==0 { metadata.Categories=[]string{"social","photography","creators"} }
        }
		if strings.TrimSpace(metadata.ServiceID) == "" {
			metadata.ServiceID = id
		} else if !strings.EqualFold(strings.TrimSpace(metadata.ServiceID), id) {
			return nil, ErrInvalidCompositionInputs
		}
		listing, err := curation.Compose(record, metadata)
		if err != nil {
			return nil, fmt.Errorf("compose curation for %s: %w", id, err)
		}
		if err := hardening.ValidateMetadata(hardening.Metadata{
			Description:  listing.Curation.Description,
			Screenshots:  listing.Curation.Screenshots,
			Presentation: listing.Curation.Presentation,
		}); err != nil {
			return nil, fmt.Errorf("validate curation for %s: %w", id, err)
		}

		sec, err := security.Build(id, record.Version, input.Evidence)
		if err != nil {
			return nil, fmt.Errorf("compose security evidence for %s: %w", id, err)
		}

		links := input.Links
		var walletView wallet.Presentation
		if bound {
			links.Direct = ""
			if state == "active" {
				walletView = wallet.Presentation{
					URI:                   inputs.LaunchPolicy.URI(doc.Checkpoint, id, record.Version),
					Permissions:           input.Wallet.Permissions,
					Capabilities:          input.Wallet.Capabilities,
					AuthorizationBoundary: "420Wallet/Smart Accounts",
				}
			}
		} else {
			appURL := strings.TrimSpace(input.Wallet.AppURL)
			directURL := strings.TrimSpace(links.Direct)
			if appURL == "" {
				appURL = directURL
			}
			if directURL == "" {
				links.Direct = appURL
				directURL = appURL
			}
			if appURL != "" && directURL != "" && appURL != directURL {
				return nil, fmt.Errorf("%w: wallet/direct URL mismatch for %s", ErrInvalidCompositionInputs, id)
			}

			if appURL != "" {
				walletView, err = wallet.Build(wallet.Request{
					ChainID:              chainID,
					ServiceID:            id,
					AppURL:               appURL,
					Action:               input.Wallet.Action,
					Permissions:          input.Wallet.Permissions,
					Capabilities:         input.Wallet.Capabilities,
					RequiresConfirmation: input.Wallet.RequiresConfirmation,
				})
				if err != nil {
					return nil, fmt.Errorf("compose wallet handoff for %s: %w", id, err)
				}
			} else if strings.TrimSpace(input.Wallet.Action) != "" || len(input.Wallet.Permissions) != 0 || len(input.Wallet.Capabilities) != 0 || input.Wallet.RequiresConfirmation {
				return nil, fmt.Errorf("%w: wallet metadata requires app URL for %s", ErrInvalidCompositionInputs, id)
			}

		}

		view := ApplicationView{
			Listing:  listing,
			State:    state,
			History:  historical,
			Security: sec,
			Wallet:   walletView,
			Links:    links,
		}
		if err := validateComposedApplicationView(view); err != nil {
			return nil, fmt.Errorf("validate ApplicationView for %s: %w", id, err)
		}
		views = append(views, view)
	}
	return views, nil
}

type catalogVersion struct {
	record appregistry.VersionRecord
}

func validateComposedApplicationView(view ApplicationView) error {
	_, err := New([]ApplicationView{view})
	return err
}

func cloneApplicationViews(in []ApplicationView) []ApplicationView {
	out := make([]ApplicationView, len(in))
	for i, view := range in {
		out[i] = view
		out[i].History = append([]HistoricalVersion(nil), view.History...)
		out[i].Listing.Curation.Categories = append([]string(nil), view.Listing.Curation.Categories...)
		out[i].Listing.Curation.Screenshots = append([]string(nil), view.Listing.Curation.Screenshots...)
		if view.Listing.Curation.Presentation != nil {
			out[i].Listing.Curation.Presentation = make(map[string]string, len(view.Listing.Curation.Presentation))
			for k, v := range view.Listing.Curation.Presentation {
				out[i].Listing.Curation.Presentation[k] = v
			}
		}
		out[i].Security.Evidence = append([]security.Evidence(nil), view.Security.Evidence...)
		out[i].Security.Warnings = append([]security.Evidence(nil), view.Security.Warnings...)
		out[i].Wallet.Permissions = append([]wallet.Permission(nil), view.Wallet.Permissions...)
		out[i].Wallet.Capabilities = append([]wallet.CapabilityScope(nil), view.Wallet.Capabilities...)
		out[i].Wallet.HighRiskActions = append([]string(nil), view.Wallet.HighRiskActions...)
	}
	return out
}

func versionState(record appregistry.VersionRecord, latest uint32) string {
	if record.Version != latest {
		return "superseded"
	}
	if !record.Active {
		return "inactive"
	}
	return "active"
}
