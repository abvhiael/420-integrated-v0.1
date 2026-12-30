package runtime

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/420integrated/420-integrated/search/architecture"
	"github.com/420integrated/420-integrated/search/discovery"
	"github.com/420integrated/420-integrated/search/httpapi"
	"github.com/420integrated/420-integrated/search/indexerclient"
	"github.com/420integrated/420-integrated/search/pagination"
	"github.com/420integrated/420-integrated/search/privacy"
	"github.com/420integrated/420-integrated/search/query"
	"github.com/420integrated/420-integrated/search/ranking"
	searchresult "github.com/420integrated/420-integrated/search/result"
)

const RuntimeVersion = "420-search-runtime-v1"

type Reader interface {
	Qualified(context.Context) error
	Health(context.Context) (indexerclient.Health, error)
	Readiness(context.Context) (indexerclient.Readiness, error)
	Status(context.Context) (indexerclient.Status, error)
	Search(context.Context, string, uint32) ([]indexerclient.SearchResult, error)
	Block(context.Context, string) (indexerclient.Block, error)
	Transaction(context.Context, string) (indexerclient.Transaction, error)
	Address(context.Context, string) (indexerclient.Address, error)
	Services(context.Context) ([]indexerclient.ServiceSummary, error)
	Service(context.Context, string) (indexerclient.ServiceSummary, error)
	ServiceVersion(context.Context, string, uint32) (indexerclient.ServiceVersion, error)
	ProtocolState(context.Context, string, string) (indexerclient.ProtocolState, error)
	ProtocolEvents(context.Context, string, string, uint32) (indexerclient.ProtocolEventPage, error)
	AssetTransfers(context.Context, string, uint32) (indexerclient.AssetTransferPage, error)
}

type Service struct {
	reader           Reader
	chain            *discovery.ChainDiscovery
	registry         *discovery.RegistryDiscovery
	namesIdentity    *discovery.NamesIdentityDiscovery
	assetsValidators *discovery.AssetValidatorDiscovery
	publicEcosystem  *discovery.PublicEcosystemDiscovery
 mediaVisibility *MediaVisibility
}

func New(reader Reader, publicCommonsVisibility []string) (*Service, error) {
	if reader == nil {
		return nil, errors.New("search runtime reader required")
	}
	chain, err := discovery.NewChainDiscovery(reader)
	if err != nil {
		return nil, err
	}
	registry, err := discovery.NewRegistryDiscovery(reader)
	if err != nil {
		return nil, err
	}
	namesIdentity, err := discovery.NewNamesIdentityDiscovery(reader)
	if err != nil {
		return nil, err
	}
	assetsValidators, err := discovery.NewAssetValidatorDiscovery(reader)
	if err != nil {
		return nil, err
	}
	publicEcosystem, err := discovery.NewPublicEcosystemDiscovery(reader, publicCommonsVisibility)
	if err != nil {
		return nil, err
	}
	return &Service{reader: reader, chain: chain, registry: registry, namesIdentity: namesIdentity, assetsValidators: assetsValidators, publicEcosystem: publicEcosystem}, nil
}

// ConfigureMediaVisibility is startup-only and never grants publication authority.
func(s *Service) ConfigureMediaVisibility(v *MediaVisibility)error{if v==nil||s.mediaVisibility!=nil{return errors.New("invalid Media visibility configuration")};s.mediaVisibility=v;return nil}

func (s *Service) Search(ctx context.Context, req httpapi.SearchRequest) (httpapi.SearchResponse, error) {
	ranked, snapshot, err := s.rankedPublicResults(ctx, req.Plan)
	if err != nil {
		return httpapi.SearchResponse{}, err
	}
	page, err := pagination.Paginate(req.Plan, ranked, snapshot, req.Limit, req.Cursor)
	if err != nil {
		return httpapi.SearchResponse{}, &httpapi.StatusError{Status: 409, Code: "snapshot_changed", Err: err}
	}
	return httpapi.SearchResponse{Results: page.Items, Snapshot: page.Snapshot, NextCursor: page.NextCursor}, nil
}

func (s *Service) Suggest(ctx context.Context, req httpapi.SuggestRequest) ([]httpapi.Suggestion, error) {
	if req.Limit < 1 || req.Limit > httpapi.MaxSuggestSize {
		return nil, &httpapi.StatusError{Status: 400, Code: "invalid_limit", Err: errors.New("invalid suggest limit")}
	}
	plan, err := query.Parse(req.Query)
	if err != nil {
		return nil, &httpapi.StatusError{Status: 400, Code: "invalid_query", Err: errors.New("invalid suggest query")}
	}
	ranked, _, err := s.rankedPublicResults(ctx, plan)
	if err != nil {
		return nil, err
	}
	out := make([]httpapi.Suggestion, 0, min(req.Limit, len(ranked)))
	seen := map[string]struct{}{}
	for _, candidate := range ranked {
		if len(out) >= req.Limit {
			break
		}
		key := string(candidate.Domain) + ":" + strings.ToLower(candidate.SourceKey)
		if _, duplicate := seen[key]; duplicate {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, httpapi.Suggestion{Text: candidate.SourceKey, Domain: candidate.Domain})
	}
	return out, nil
}

func (s *Service) Resolve(ctx context.Context, req httpapi.ResolveRequest) (httpapi.ResolveResponse, error) {
	ranked, _, err := s.rankedPublicResults(ctx, req.Plan)
	if err != nil {
		return httpapi.ResolveResponse{}, err
	}
	if len(ranked) == 0 {
		return httpapi.ResolveResponse{}, nil
	}
	return httpapi.ResolveResponse{Result: &ranked[0]}, nil
}

func (s *Service) rankedPublicResults(ctx context.Context, plan query.Plan) ([]searchresult.Result, pagination.Snapshot, error) {
	status, err := s.reader.Status(ctx)
	if err != nil {
		return nil, pagination.Snapshot{}, publicBackendError(err)
	}
	snapshot, err := SnapshotFromStatus(status)
	if err != nil {
		return nil, pagination.Snapshot{}, publicBackendError(err)
	}
	ctx = indexerclient.WithCheckpoint(ctx, status)
	candidates, err := s.candidates(ctx, plan)
	if err != nil {
		return nil, pagination.Snapshot{}, publicBackendError(err)
	}
	after, err := s.reader.Status(ctx)
	if err == nil {
		err = after.CheckCheckpoint(ctx)
	}
	if err != nil {
		return nil, pagination.Snapshot{}, publicBackendError(err)
	}
	for i := range candidates {
		candidate := &candidates[i]
		if err := bindProvenance(&candidate.Provenance, snapshot); err != nil {
			return nil, pagination.Snapshot{}, publicBackendError(err)
		}
		if err := privacy.AdmitGenesis(privacy.Candidate{Source: candidate.Provenance.Source,
			Domain: candidate.Domain, Classification: privacy.ClassPublicOnChain, Public: true}); err != nil {
			return nil, pagination.Snapshot{}, publicBackendError(err)
		}
	}
	candidates=filterMediaResults(ctx,s.mediaVisibility,snapshot.ChainID,candidates)
 ranked, err := ranking.Rank(plan, candidates)
	if err != nil {
		return nil, pagination.Snapshot{}, publicBackendError(err)
	}
	return ranked, snapshot, nil
}

func bindProvenance(p *searchresult.Provenance, snapshot pagination.Snapshot) error {
	if p.IndexedHeight != nil && *p.IndexedHeight != snapshot.IndexedHeight {
		return indexerclient.ErrCheckpointChanged
	}
	p.SafeHeight, p.FinalizedHeight = nil, nil
	if snapshot.SafeHeight != 0 {
		p.SafeHeight = &snapshot.SafeHeight
	}
	if snapshot.FinalizedHeight != 0 {
		p.FinalizedHeight = &snapshot.FinalizedHeight
	}
	p.Finality = searchresult.FinalityUnknown
	if p.BlockNumber == nil {
		return nil
	}
	block := *p.BlockNumber
	if block > snapshot.IndexedHeight || (block == snapshot.IndexedHeight && p.BlockHash != "" &&
		!strings.EqualFold(p.BlockHash, snapshot.IndexedBlockHash)) {
		return indexerclient.ErrCheckpointChanged
	}
	switch {
	case snapshot.FinalizedHeight != 0 && block <= snapshot.FinalizedHeight:
		p.Finality = searchresult.FinalityFinalized
	case snapshot.SafeHeight != 0 && block <= snapshot.SafeHeight:
		p.Finality = searchresult.FinalitySafe
	default:
		p.Finality = searchresult.FinalityHead
	}
	return nil
}

func (s *Service) Health(ctx context.Context) (httpapi.OperationalStatus, error) {
	if _, err := s.reader.Health(ctx); err != nil {
		return degraded("indexer health unavailable"), nil
	}
	return s.operational(ctx)
}

func (s *Service) Readiness(ctx context.Context) (httpapi.OperationalStatus, error) {
	if _, err := s.reader.Readiness(ctx); err != nil {
		return degraded(classifyReason(err)), nil
	}
	return s.operational(ctx)
}

func (s *Service) Status(ctx context.Context) (httpapi.OperationalStatus, error) {
	return s.operational(ctx)
}

func (s *Service) operational(ctx context.Context) (httpapi.OperationalStatus, error) {
	status, err := s.reader.Status(ctx)
	if err != nil {
		return degraded(classifyReason(err)), nil
	}
	snapshot, err := SnapshotFromStatus(status)
	if err != nil {
		return degraded("invalid indexed checkpoint"), nil
	}
	return httpapi.OperationalStatus{OK: true, State: "ready", Snapshot: snapshot}, nil
}

// SnapshotFromStatus translates the Indexer policy into Search checkpoint semantics.
func SnapshotFromStatus(status indexerclient.Status) (pagination.Snapshot, error) {
	chainID, err := strconv.ParseUint(status.ChainID, 10, 64)
	if err != nil {
		return pagination.Snapshot{}, err
	}
	indexed, err := parseHeight(status.IndexedHead)
	if err != nil {
		return pagination.Snapshot{}, err
	}
	safe, err := parseHeight(status.Finality.SafeHead)
	if err != nil || safe > indexed {
		return pagination.Snapshot{}, errors.New("invalid checkpoint safe height")
	}
	confirmations, err := parseHeight(status.Finality.Confirmations)
	if err != nil {
		return pagination.Snapshot{}, err
	}
	snapshot := pagination.Snapshot{
		ChainID: chainID, IndexedHeight: indexed, IndexedBlockHash: strings.ToLower(status.IndexedHeadHash),
		FinalityMode: status.Finality.Mode, Confirmations: confirmations,
	}
	// Indexer safeHead is its policy target. Head mode carries no safety claim.
	switch snapshot.FinalityMode {
	case "confirmations":
		snapshot.SafeHeight = safe
	case "finalized":
		snapshot.SafeHeight, snapshot.FinalizedHeight = safe, safe
	}
	return snapshot, snapshot.Validate()
}

func (s *Service) candidates(ctx context.Context, plan query.Plan) ([]searchresult.Result, error) {
	if plan.Schema != query.SchemaVersion {
		return nil, errors.New("unsupported query schema")
	}
	switch plan.Kind {
	case query.KindText:
		chain, err := s.chain.Resolve(ctx, plan.Normalized)
		if err != nil {
			return nil, err
		}
		registry, err := s.registry.Discover(ctx, plan.Normalized)
		if err != nil {
			return nil, err
		}
		return append(chain, registry...), nil
	case query.KindBlockNumber, query.KindHash, query.KindAddress:
		return s.chain.Resolve(ctx, plan.ExactValue)
	case query.KindTypedExact:
		return s.typedExact(ctx, plan.TargetDomain, plan.ExactValue)
	case query.KindProtocolObject:
		return s.protocolObject(ctx, plan.Protocol, plan.ObjectKey)
	default:
		return nil, errors.New("unsupported query kind")
	}
}

func (s *Service) typedExact(ctx context.Context, domain architecture.ResultDomain, value string) ([]searchresult.Result, error) {
	switch domain {
	case architecture.DomainBlock, architecture.DomainTransaction, architecture.DomainAddress, architecture.DomainContract:
		results, err := s.chain.Resolve(ctx, value)
		if err != nil {
			return nil, err
		}
		return onlyDomain(results, domain), nil
	case architecture.DomainService:
		r, err := s.registry.ResolveService(ctx, value)
		if err != nil {
			return nil, err
		}
		return []searchresult.Result{r}, nil
	case architecture.DomainName:
		r, ok, err := s.namesIdentity.ResolveName(ctx, value)
		if err != nil || !ok {
			return nil, err
		}
		return []searchresult.Result{r}, nil
	case architecture.DomainPublicIdentity:
		r, ok, err := s.namesIdentity.ResolvePublicIdentity(ctx, value)
		if err != nil || !ok {
			return nil, err
		}
		return []searchresult.Result{r}, nil
	case architecture.DomainAsset:
		return s.assetsValidators.ResolveAsset(ctx, value)
	case architecture.DomainValidator:
		return s.assetsValidators.ResolveValidator(ctx, value)
	case architecture.DomainMarketListing:
		return s.publicEcosystem.ResolveMarketListing(ctx, value)
	case architecture.DomainRightsRecord:
		return s.publicEcosystem.ResolveRightsRecord(ctx, value)
	case architecture.DomainPublicCommons:
		return s.publicEcosystem.ResolvePublicCommons(ctx, value)
	case architecture.DomainPublicPulse:
		return s.publicEcosystem.ResolvePublicPulse(ctx, value)
	default:
		return nil, errors.New("unsupported exact result domain")
	}
}

func (s *Service) protocolObject(ctx context.Context, protocol, objectKey string) ([]searchresult.Result, error) {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "420names":
		return s.typedExact(ctx, architecture.DomainName, objectKey)
	case "420identity":
		return s.typedExact(ctx, architecture.DomainPublicIdentity, objectKey)
	case "420stake":
		return s.typedExact(ctx, architecture.DomainValidator, objectKey)
	case "420token":
		return s.assetsValidators.ResolveToken(ctx, objectKey)
	case "420market":
		return s.typedExact(ctx, architecture.DomainMarketListing, objectKey)
	case "420rights":
		return s.typedExact(ctx, architecture.DomainRightsRecord, objectKey)
	case "420commons":
		return s.typedExact(ctx, architecture.DomainPublicCommons, objectKey)
	case "420pulse":
		return s.typedExact(ctx, architecture.DomainPublicPulse, objectKey)
	default:
		return s.chain.Resolve(ctx, protocol+":"+objectKey)
	}
}

func onlyDomain(in []searchresult.Result, domain architecture.ResultDomain) []searchresult.Result {
	out := make([]searchresult.Result, 0, len(in))
	for _, item := range in {
		if item.Domain == domain {
			out = append(out, item)
		}
	}
	return out
}

func parseHeight(value string) (uint64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	return strconv.ParseUint(value, 10, 64)
}

func degraded(reason string) httpapi.OperationalStatus {
	return httpapi.OperationalStatus{OK: false, State: "degraded", Reason: reason}
}

func classifyReason(err error) string {
	switch {
	case errors.Is(err, indexerclient.ErrWrongChain):
		return "wrong chain"
	case errors.Is(err, indexerclient.ErrIndexerNotReady):
		return "indexer not ready"
	case errors.Is(err, indexerclient.ErrIndexerStale):
		return "indexer stale"
	case errors.Is(err, indexerclient.ErrIndexerAuthoritative):
		return "indexer authority contract invalid"
	default:
		return "indexer unavailable"
	}
}

func publicBackendError(err error) error {
	if err == nil {
		return nil
	}
	code := "backend_unavailable"
	status := 503
	switch {
	case errors.Is(err, indexerclient.ErrCheckpointChanged):
		status, code = 409, "snapshot_changed"
	case errors.Is(err, indexerclient.ErrWrongChain):
		code = "wrong_chain"
	case errors.Is(err, indexerclient.ErrIndexerStale):
		code = "indexer_stale"
	case errors.Is(err, indexerclient.ErrIndexerNotReady):
		code = "indexer_not_ready"
	case errors.Is(err, indexerclient.ErrIndexerAuthoritative):
		code = "invalid_authority"
	}
	return &httpapi.StatusError{Status: status, Code: code, Err: fmt.Errorf("%s", code)}
}
