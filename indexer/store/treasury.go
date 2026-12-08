package store

import (
	"errors"
	"strings"

	"github.com/420integrated/420-integrated/indexer/model"
)

// TreasurySnapshot copies a coherent checkpoint-bounded event history while
// holding the same lock as ingestion/reorg persistence. Never serve an
// uncheckpointed bundle or mix records across fork transitions.
func (s *FileStore) TreasurySnapshot(chain uint64, genesisHash string, addresses []string) ([]model.LogRecord, error) {
	_, logs, err := s.boundEventSnapshot(chain, genesisHash, addresses, false)
	return logs, err
}

// TokenSnapshot shares the checkpoint/receipt/transaction validation and lock
// used for historical Treasury projections, returning the exact snapshot anchor.
func (s *FileStore) TokenSnapshot(chain uint64, genesisHash string, addresses []string) (model.ChainCheckpoint, []model.LogRecord, error) {
	return s.boundEventSnapshot(chain, genesisHash, addresses, false)
}
func (s *FileStore) boundEventSnapshot(chain uint64, genesisHash string, addresses []string, finalized bool) (model.ChainCheckpoint, []model.LogRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failed != nil {
		return model.ChainCheckpoint{}, nil, s.failed
	}
	cp := s.data.Checkpoint
	if cp == nil || cp.ChainID != chain {
		return model.ChainCheckpoint{}, nil, errors.New("Treasury checkpoint unavailable or wrong chain")
	}
	genesis, gok := s.data.Blocks[0]
	tip, tok := s.data.Blocks[cp.IndexedHeight]
	if !gok || !tok || genesis.ChainID != chain || genesis.Number != 0 || !strings.EqualFold(genesis.Hash, genesisHash) || tip.ChainID != chain || tip.Number != cp.IndexedHeight || !strings.EqualFold(tip.Hash, cp.IndexedHash) {
		return model.ChainCheckpoint{}, nil, errors.New("Treasury checkpoint/genesis mismatch")
	}
	height := cp.IndexedHeight
	if finalized {
		height = cp.FinalizedHeight
		b, ok := s.data.Blocks[height]
		if !ok || b.ChainID != chain || b.Finality != model.FinalityFinalized || cp.FinalizedHash == "" || !strings.EqualFold(b.Hash, cp.FinalizedHash) {
			return model.ChainCheckpoint{}, nil, errors.New("Registry finalized checkpoint mismatch")
		}
	}
	allowed := map[string]bool{}
	for _, a := range addresses {
		allowed[strings.ToLower(a)] = true
	}
	var logs []model.LogRecord
	for _, l := range s.data.Logs {
		if !allowed[strings.ToLower(l.Address)] || l.BlockNumber > height {
			continue
		}
		b, bok := s.data.Blocks[l.BlockNumber]
		tx, xok := s.data.Transactions[strings.ToLower(l.TransactionHash)]
		receipt, rok := s.data.Receipts[strings.ToLower(l.TransactionHash)]
		if l.ChainID != chain || !bok || b.ChainID != chain || b.Number != l.BlockNumber || !strings.EqualFold(b.Hash, l.BlockHash) ||
			!xok || tx.ChainID != chain || tx.BlockNumber != l.BlockNumber || !strings.EqualFold(tx.BlockHash, l.BlockHash) || !strings.EqualFold(tx.Hash, l.TransactionHash) || tx.Index != l.TransactionIndex ||
			!rok || receipt.Status != 1 || receipt.ChainID != chain || receipt.BlockNumber != l.BlockNumber || !strings.EqualFold(receipt.BlockHash, l.BlockHash) || !strings.EqualFold(receipt.TransactionHash, l.TransactionHash) || receipt.TransactionIndex != l.TransactionIndex {
			return model.ChainCheckpoint{}, nil, errors.New("Treasury event provenance mismatch")
		}
		l.Topics = append([]string(nil), l.Topics...)
		logs = append(logs, l)
	}
	return *cp, logs, nil
}

// RegistrySnapshot copies only finalized history under the ingestion lock.
func (s *FileStore) RegistrySnapshot(binding model.RegistryBinding) (model.RegistrySnapshot, error) {
	cp, logs, err := s.boundEventSnapshot(binding.ChainID, binding.GenesisHash, []string{binding.RegistryAddress}, true)
	if err != nil {
		return model.RegistrySnapshot{}, err
	}
	anchor := model.RegistryCheckpoint{RegistryBinding: binding, FinalizedBlock: cp.FinalizedHeight, FinalizedHash: cp.FinalizedHash}
	if !anchor.Valid() {
		return model.RegistrySnapshot{}, errors.New("invalid Registry checkpoint")
	}
	return model.RegistrySnapshot{RegistryCheckpoint: anchor, Logs: logs}, nil
}
