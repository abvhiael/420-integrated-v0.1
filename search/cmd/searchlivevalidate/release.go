package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/420integrated/420-integrated/search/architecture"
	"github.com/420integrated/420-integrated/search/pagination"
	"github.com/420integrated/420-integrated/search/qualification"
	"github.com/420integrated/420-integrated/search/query"
	"github.com/420integrated/420-integrated/search/result"
)

const manifestSchema = "420-search-release-qualification-v1"

type deployment struct {
	Schema      string              `json:"schema"`
	ReleaseSHA  string              `json:"releaseSha"`
	SearchURL   string              `json:"searchUrl"`
	IndexerURL  string              `json:"indexerUrl"`
	ChainID     uint64              `json:"chainId"`
	GenesisHash string              `json:"genesisHash"`
	Checkpoint  pagination.Snapshot `json:"checkpoint"`
	Seeds       []seed              `json:"seeds"`
}

type seed struct {
	Domain    architecture.ResultDomain   `json:"domain"`
	Query     string                      `json:"query"`
	SourceKey string                      `json:"sourceKey"`
	Source    architecture.SourceBoundary `json:"source"`
	Authority string                      `json:"authority"`
}

type seedEvidence struct {
	Domain     architecture.ResultDomain `json:"domain"`
	ResultID   string                    `json:"resultId"`
	SourceKey  string                    `json:"sourceKey"`
	Provenance result.Provenance         `json:"provenance"`
	Checkpoint pagination.Snapshot       `json:"checkpoint"`
}

// This is the deployed public domain inventory in the Search testnet manifest.
var approvedSources = map[architecture.ResultDomain]architecture.SourceBoundary{
	architecture.DomainBlock:          architecture.SourceIndexer,
	architecture.DomainTransaction:    architecture.SourceIndexer,
	architecture.DomainAddress:        architecture.SourceIndexer,
	architecture.DomainContract:       architecture.SourceIndexer,
	architecture.DomainService:        architecture.SourceRegistry,
	architecture.DomainName:           architecture.SourceNames,
	architecture.DomainPublicIdentity: architecture.SourceIdentity,
	architecture.DomainAsset:          architecture.SourceIndexer,
	architecture.DomainValidator:      architecture.SourceIndexer,
	architecture.DomainMarketListing:  architecture.SourceMarket,
	architecture.DomainRightsRecord:   architecture.SourceRights,
	architecture.DomainPublicCommons:  architecture.SourceCommons,
	architecture.DomainPublicPulse:    architecture.SourcePulse,
}

func readDeployment(r io.Reader) (*deployment, error) {
	var d deployment
	if err := readJSON(r, &d, true); err != nil {
		return nil, fmt.Errorf("invalid release manifest: %w", err)
	}
	if d.Schema != manifestSchema || !qualification.IsDigest(d.ReleaseSHA, 20) ||
		!strings.HasPrefix(d.GenesisHash, "0x") || !qualification.IsDigest(strings.TrimPrefix(d.GenesisHash, "0x"), 32) {
		return nil, errors.New("release manifest requires its schema, full release SHA and genesis hash")
	}
	if !validEndpoint(d.SearchURL) || !validEndpoint(d.IndexerURL) || d.SearchURL == d.IndexerURL {
		return nil, errors.New("release manifest requires distinct Search and Indexer endpoint URLs")
	}
	if err := d.Checkpoint.Validate(); err != nil {
		return nil, fmt.Errorf("release checkpoint: %w", err)
	}
	if d.ChainID != d.Checkpoint.ChainID {
		return nil, errors.New("release chain ID does not match recorded checkpoint")
	}

	seen := make(map[architecture.ResultDomain]bool, len(approvedSources))
	for _, seed := range d.Seeds {
		if seen[seed.Domain] {
			return nil, fmt.Errorf("duplicate seed for %s", seed.Domain)
		}
		seen[seed.Domain] = true
		source, approved := approvedSources[seed.Domain]
		plan, err := query.Parse(seed.Query)
		if !approved || err != nil || plan.Kind != query.KindTypedExact || plan.TargetDomain != seed.Domain ||
			seed.Source != source || strings.TrimSpace(seed.SourceKey) == "" ||
			strings.TrimSpace(seed.Authority) == "" {
			return nil, fmt.Errorf("invalid exact seed or canonical source for %s", seed.Domain)
		}
	}
	if len(seen) != len(approvedSources) {
		return nil, errors.New("release manifest requires one seed per approved domain, including contract")
	}
	return &d, nil
}

func validateRows(rows []result.Result) error {
	if rows == nil {
		return errors.New("missing Search results array")
	}
	for _, row := range rows {
		expected, approved := approvedSources[row.Domain]
		if !approved || row.Provenance.Source != expected || strings.TrimSpace(row.Provenance.Authority) == "" {
			return fmt.Errorf("unapproved Search domain or source for %s", row.Domain)
		}
	}
	return nil
}

func (v *validator) verifySeed(seed seed) (*seedEvidence, error) {
	body, err := v.search(seed.Query)
	if err != nil {
		return nil, err
	}
	if err := v.validateSnapshot(body.Snapshot); err != nil {
		return nil, err
	}
	if len(body.Results) != 1 || body.NextCursor != nil {
		return nil, errors.New("seed must yield exactly one unambiguous result")
	}
	row := body.Results[0]
	if err := row.Validate(); err != nil {
		return nil, err
	}
	prov := row.Provenance
	stableID, err := result.StableID(seed.Domain, seed.Source, seed.SourceKey)
	if err != nil {
		return nil, err
	}
	if row.ID != stableID || row.Domain != seed.Domain || row.SourceKey != seed.SourceKey ||
		prov.Source != seed.Source || prov.Authority != seed.Authority {
		return nil, errors.New("seed result does not match expected object, domain and authority")
	}
	if prov.ChainID != v.deployment.ChainID || prov.IndexedHeight == nil || *prov.IndexedHeight != body.Snapshot.IndexedHeight {
		return nil, errors.New("seed provenance is missing the recorded chain or indexed height")
	}
	if prov.BlockNumber != nil {
		block := *prov.BlockNumber
		if block > body.Snapshot.IndexedHeight || (block == body.Snapshot.IndexedHeight &&
			!strings.EqualFold(prov.BlockHash, body.Snapshot.IndexedBlockHash)) {
			return nil, errors.New("seed block conflicts with the recorded checkpoint")
		}
	}
	return &seedEvidence{Domain: row.Domain, ResultID: row.ID, SourceKey: row.SourceKey,
		Provenance: prov, Checkpoint: body.Snapshot}, nil
}
