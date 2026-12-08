package runtime

import (
	"context"
	"errors"
	"fmt"

	appregistry "github.com/420integrated/420-integrated/appstore/registry"
	"github.com/420integrated/420-integrated/indexer/decoder"
	"github.com/420integrated/420-integrated/indexer/model"
	indexerrpc "github.com/420integrated/420-integrated/indexer/rpc"
	"github.com/420integrated/420-integrated/indexer/version"
)

type FinalizedSource struct {
	*appregistry.BoundIndexerSource
	client *indexerrpc.Client
}

func BindFinalizedSource(source *appregistry.BoundIndexerSource, client *indexerrpc.Client) (*FinalizedSource, error) {
	if source == nil || client == nil {
		return nil, errors.New("finalized Indexer and execution RPC required")
	}
	return &FinalizedSource{BoundIndexerSource: source, client: client}, nil
}

func (s *FinalizedSource) Snapshot(ctx context.Context) (appregistry.Snapshot, error) {
	snapshot, err := s.BoundIndexerSource.Snapshot(ctx)
	if err != nil {
		return appregistry.Snapshot{}, err
	}
	tip, err := s.client.FinalizedBlock(ctx, snapshot.ChainID, version.Schema)
	if err != nil {
		return appregistry.Snapshot{}, err
	}
	if snapshot.FinalizedBlock > tip.Number || tip.Number-snapshot.FinalizedBlock > 64 {
		return appregistry.Snapshot{}, errors.New("Indexer finalized snapshot is stale")
	}
	return snapshot, nil
}

func (s *FinalizedSource) VerifyPublication(ctx context.Context, cp model.RegistryCheckpoint, record appregistry.VersionRecord) (InboxProvenance, error) {
	bundle, err := s.client.BundleByNumber(ctx, cp.ChainID, record.BlockNumber, model.FinalityFinalized, version.Schema)
	if err != nil {
		return InboxProvenance{}, err
	}
	if bundle.Block.Hash != record.BlockHash {
		return InboxProvenance{}, errors.New("Registry event block was replaced")
	}
	abi := decoder.NewRegistryABIDecoder(decoder.ProtocolRegistryTopics420())
	topics := decoder.ProtocolRegistryTopics420()
	successful := make(map[string]bool, len(bundle.Receipts))
	for _, receipt := range bundle.Receipts {
		successful[receipt.TransactionHash] = receipt.Status == 1
	}
	for _, published := range bundle.Logs {
		if !successful[published.TransactionHash] || published.Address != cp.RegistryAddress || len(published.Topics) == 0 || published.Topics[0] != topics.VersionPublished {
			continue
		}
		ev, err := abi.Decode(published)
		if err != nil {
			return InboxProvenance{}, err
		}
		if ev.ServiceID != record.ServiceID || ev.Version != record.Version ||
			ev.Implementation != record.Implementation || ev.CodeHash != record.CodeHash ||
			ev.MetadataHash != record.MetadataHash {
			continue
		}
		for _, profile := range bundle.Logs {
			if profile.Address != cp.RegistryAddress || profile.TransactionHash != published.TransactionHash ||
				len(profile.Topics) == 0 || profile.Topics[0] != topics.ProfilePublished {
				continue
			}
			p, err := abi.Decode(profile)
			if err != nil {
				return InboxProvenance{}, err
			}
			if p.ServiceID == record.ServiceID && p.Version == record.Version && p.ComponentType == record.ComponentType &&
				p.ManifestHash == record.ManifestHash && p.DependencyRoot == record.DependencyRoot && p.InterfaceHash == record.InterfaceHash {
				return InboxProvenance{ChainID: cp.ChainID, BlockNumber: record.BlockNumber, BlockHash: record.BlockHash,
					RegistryAddress: cp.RegistryAddress, TransactionHash: published.TransactionHash, LogIndex: published.LogIndex}, nil
			}
		}
	}
	return InboxProvenance{}, fmt.Errorf("Registry service publication missing from canonical receipt for version %d", record.Version)
}
