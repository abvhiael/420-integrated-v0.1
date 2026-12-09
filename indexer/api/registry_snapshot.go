package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/420integrated/420-integrated/indexer/decoder"
	"github.com/420integrated/420-integrated/indexer/model"
)

type registrySnapshotVerifier interface {
	VerifyRegistryCheckpoint(context.Context, model.RegistryCheckpoint) error
}

type registrySnapshotStore interface {
	RegistrySnapshot(model.RegistryBinding) (model.RegistrySnapshot, error)
	SaveRegistryCheckpoint(model.RegistryCheckpoint) error
}

type registrySnapshotSource struct {
	binding  model.RegistryBinding
	store    registrySnapshotStore
	verifier registrySnapshotVerifier
}

func (b *StoreBackend) ConfigureRegistrySnapshot(binding model.RegistryBinding, verifier registrySnapshotVerifier) error {
	store, ok := b.store.(registrySnapshotStore)
	if !ok || verifier == nil || !binding.Valid() || !strings.EqualFold(binding.RegistryAddress, decoder.ProtocolRegistryCanonicalAddress420) {
		return fmt.Errorf("invalid finalized Registry snapshot configuration")
	}
	b.registrySnapshot = &registrySnapshotSource{binding: binding, store: store, verifier: verifier}
	return nil
}

func (b *StoreBackend) FinalizedRegistrySnapshot(ctx context.Context) (model.RegistrySnapshot, error) {
	source := b.registrySnapshot
	if source == nil {
		return model.RegistrySnapshot{}, ErrSnapshotUnavailable
	}
	if issue, _ := b.runtimeHealth.snapshot(); issue != "" {
		return model.RegistrySnapshot{}, ErrSnapshotUnavailable
	}
	snapshot, err := source.store.RegistrySnapshot(source.binding)
	if err != nil {
		return model.RegistrySnapshot{}, err
	}
	if err := source.verifier.VerifyRegistryCheckpoint(ctx, snapshot.RegistryCheckpoint); err != nil {
		return model.RegistrySnapshot{}, err
	}
	if err := source.store.SaveRegistryCheckpoint(snapshot.RegistryCheckpoint); err != nil {
		return model.RegistrySnapshot{}, err
	}
	return snapshot, nil
}

func (s *Server) registryFinalizedSnapshot(w http.ResponseWriter, r *http.Request) {
	backend, ok := s.backend.(interface {
		FinalizedRegistrySnapshot(context.Context) (model.RegistrySnapshot, error)
	})
	if !ok {
		writeError(w, http.StatusServiceUnavailable, ErrSnapshotUnavailable)
		return
	}
	snapshot, err := backend.FinalizedRegistrySnapshot(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, ErrSnapshotUnavailable)
		return
	}
	writeJSON(w, http.StatusOK, ReadResponse[model.RegistrySnapshot]{Data: snapshot})
}
