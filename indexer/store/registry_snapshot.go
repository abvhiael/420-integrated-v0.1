package store

import (
	"errors"
	"strings"

	"github.com/420integrated/420-integrated/indexer/model"
)

// SaveRegistryCheckpoint records an RPC-verified publication against finalized
// history. It uses the same durable transaction as all other store mutations.
func (s *FileStore) SaveRegistryCheckpoint(anchor model.RegistryCheckpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failed != nil {
		return s.failed
	}
	if !s.registryCheckpointMatchesLocked(anchor) {
		return ErrFinalizedMutation
	}
	if previous := s.data.RegistryCheckpoint; previous != nil {
		if previous.RegistryBinding != anchor.RegistryBinding || anchor.FinalizedBlock < previous.FinalizedBlock {
			return errors.New("Registry checkpoint binding changed or regressed")
		}
		if *previous == anchor {
			return nil
		}
	}
	s.data.RegistryCheckpoint = &anchor
	return s.persistLocked()
}

func (s *FileStore) registryCheckpointMatchesLocked(anchor model.RegistryCheckpoint) bool {
	cp := s.data.Checkpoint
	genesis, genesisOK := s.data.Blocks[0]
	block, blockOK := s.data.Blocks[anchor.FinalizedBlock]
	return anchor.Valid() && cp != nil && cp.ChainID == anchor.ChainID &&
		cp.FinalizedHeight >= anchor.FinalizedBlock &&
		genesisOK && genesis.ChainID == anchor.ChainID && strings.EqualFold(genesis.Hash, anchor.GenesisHash) &&
		blockOK && block.ChainID == anchor.ChainID && block.Finality == model.FinalityFinalized &&
		strings.EqualFold(block.Hash, anchor.FinalizedHash)
}
