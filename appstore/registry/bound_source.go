package registry

import (
	"context"
	"fmt"
	"strings"
	"time"

	indexerapi "github.com/420integrated/420-integrated/indexer/api"
	"github.com/420integrated/420-integrated/indexer/decoder"
	"github.com/420integrated/420-integrated/indexer/model"
)

type RegistryVerifier interface {
	VerifyRegistryCheckpoint(context.Context, model.RegistryCheckpoint) error
	VerifyRegistryBlock(context.Context, uint64, uint64, string) error
}

// BoundIndexerSource consumes the finalized snapshot API used by the AppStore service.
type BoundIndexerSource struct {
	client   *IndexerSource
	binding  model.RegistryBinding
	verifier RegistryVerifier
}

func NewBoundIndexerSource(url string, binding model.RegistryBinding, verifier RegistryVerifier, timeout time.Duration) (*BoundIndexerSource, error) {
	if !binding.Valid() || verifier == nil {
		return nil, ErrInvalidCanonicalRecord
	}
	client, err := NewIndexerSource(url, binding.ChainID, binding.RegistryAddress, timeout)
	if err != nil {
		return nil, err
	}
	return &BoundIndexerSource{client: client, binding: binding, verifier: verifier}, nil
}

func (s *BoundIndexerSource) Snapshot(ctx context.Context) (Snapshot, error) {
	var response indexerapi.ReadResponse[model.RegistrySnapshot]
	if err := s.client.get(ctx, "/v1/registry/finalized-snapshot", &response); err != nil {
		return Snapshot{}, err
	}
	if response.CanonicalAuthority {
		return Snapshot{}, ErrIndexerAuthorityClaim
	}
	data := response.Data
	if !data.RegistryCheckpoint.Valid() || data.RegistryBinding != s.binding {
		return Snapshot{}, ErrInvalidCanonicalRecord
	}

	hashes := map[uint64]string{data.FinalizedBlock: data.FinalizedHash}
	for _, log := range data.Logs {
		if log.ChainID != data.ChainID || !strings.EqualFold(log.Address, data.RegistryAddress) ||
			log.BlockNumber == 0 || log.BlockNumber > data.FinalizedBlock || !validHash(log.BlockHash) {
			return Snapshot{}, ErrInvalidCanonicalRecord
		}
		if hash, ok := hashes[log.BlockNumber]; ok && !strings.EqualFold(hash, log.BlockHash) {
			return Snapshot{}, ErrConflictingCanonical
		}
		hashes[log.BlockNumber] = log.BlockHash
	}
	for height, hash := range hashes {
		if height == data.FinalizedBlock {
			continue
		}
		if err := s.verifier.VerifyRegistryBlock(ctx, data.ChainID, height, hash); err != nil {
			return Snapshot{}, err
		}
	}
	if err := s.verifier.VerifyRegistryCheckpoint(ctx, data.RegistryCheckpoint); err != nil {
		return Snapshot{}, err
	}
	catalogue, err := decoder.DecodeRegistrySnapshot(data.Logs)
	if err != nil {
		return Snapshot{}, fmt.Errorf("decode finalized Registry history: %w", err)
	}
	out := Snapshot{
		ChainID: data.ChainID, RegistryAddress: data.RegistryAddress,
		FinalizedBlock: data.FinalizedBlock, Checkpoint: data.RegistryCheckpoint,
	}
	for _, service := range catalogue.Services() {
		for _, v := range service.Versions {
			out.Versions = append(out.Versions, VersionRecord{
				ServiceID: v.ServiceID, Version: v.Version, Implementation: v.Implementation,
				CodeHash: v.CodeHash, MetadataHash: v.MetadataHash, ComponentType: v.ComponentType,
				ManifestHash: v.ManifestHash, DependencyRoot: v.DependencyRoot, InterfaceHash: v.InterfaceHash,
				Active: v.Active, BlockNumber: v.ActivatedBlock, BlockHash: v.ActivatedHash,
			})
		}
	}
	return out, nil
}

func (s *BoundIndexerSource) VerifyPersistedCheckpoint(ctx context.Context, checkpoint model.RegistryCheckpoint) error {
	if checkpoint.RegistryBinding != s.binding {
		return ErrInvalidCanonicalRecord
	}
	return s.verifier.VerifyRegistryBlock(ctx, checkpoint.ChainID, checkpoint.FinalizedBlock, checkpoint.FinalizedHash)
}
