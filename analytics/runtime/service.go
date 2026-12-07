package runtime

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/420integrated/420-integrated/analytics/finality"
	"github.com/420integrated/420-integrated/analytics/httpapi"
	"github.com/420integrated/420-integrated/analytics/indexerclient"
	"github.com/420integrated/420-integrated/analytics/metrics"
	"github.com/420integrated/420-integrated/analytics/model"
)

type Service struct {
	mu          sync.Mutex
	genesisHash string
	client      *indexerclient.Client
	catalog     *Catalog
	staleAfter  time.Duration
	now         func() time.Time
}

func New(client *indexerclient.Client, catalog *Catalog, staleAfter time.Duration) (*Service, error) {
	if client == nil {
		return nil, errors.New("analytics runtime requires 420Indexer client")
	}
	if catalog == nil {
		return nil, errors.New("analytics runtime requires catalog")
	}
	if staleAfter <= 0 {
		return nil, errors.New("analytics runtime stale threshold must be positive")
	}
	catalog.staleAfter = staleAfter
	return &Service{client: client, catalog: catalog, staleAfter: staleAfter, now: time.Now}, nil
}

func (s *Service) Catalog() *Catalog { return s.catalog }

func (s *Service) BindGenesis(hash string) {
	s.genesisHash = hash
}

func (s *Service) Refresh(ctx context.Context) (err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer func() {
		if err != nil {
			s.catalog.Fail()
		}
	}()
	if _, err = s.client.Health(ctx); err != nil {
		return err
	}
	if _, err = s.client.Readiness(ctx); err != nil {
		return err
	}
	if s.genesisHash != "" {
		hash, err := s.client.Genesis(ctx)
		if err != nil {
			return err
		}
		if hash != s.genesisHash {
			return errors.New("Indexer genesis does not match deployment")
		}
	}
	status, err := s.client.Status(ctx)
	if err != nil {
		return err
	}
	p, err := status.Checkpoint()
	if err != nil {
		return err
	}
	provenance := model.ProvenanceFromIndexer(p)
	derived, err := metrics.BuildOverview(provenance, status.Lag)
	if err != nil {
		return err
	}
	snapshot, err := model.NewSnapshot(p.IndexedAt, provenance, derived)
	if err != nil {
		return err
	}
	current := s.catalog.View()
	if prior := current.Status; prior.IndexedHeight > 0 {
		if p.FinalityMode != prior.FinalityMode || p.FinalizedHeight < prior.FinalizedHeight || p.SafeHeight < prior.SafeHeight {
			return errors.New("Indexer finality context regressed or changed policy")
		}
		if prior.FinalizedHeight > 0 && p.IndexedHeight == prior.FinalizedHeight &&
			prior.IndexedHeight == prior.FinalizedHeight && p.IndexedHeadHash != prior.IndexedHeadHash {
			return finality.ErrFinalizedRewrite
		}
	}
	history := make([]model.Snapshot, 0, len(current.Snapshots))
	// A status response proves the current hash, but carries no ancestry proof
	// for older replaceable observations. Retain only finalized history and
	// the same-height observation needed to reconcile the current checkpoint.
	for _, previous := range current.Snapshots {
		if finality.IsFinalized(previous) || previous.Provenance.IndexedHeight == p.IndexedHeight {
			history = append(history, previous)
		}
	}
	snapshots, _, err := finality.Reconcile(history, snapshot)
	if err != nil {
		return err
	}
	if len(snapshots) > httpapi.HistoryLimit {
		snapshots = snapshots[len(snapshots)-httpapi.HistoryLimit:]
	}
	st := httpapi.Status{ChainID: p.ChainID, IndexedHeight: p.IndexedHeight, SafeHeight: p.SafeHeight,
		FinalizedHeight: p.FinalizedHeight, FinalityMode: p.FinalityMode, Confirmations: p.Confirmations,
		IndexedHeadHash: p.IndexedHeadHash, IndexedAt: p.IndexedAt, FreshUntil: p.IndexedAt.Add(s.staleAfter), GenesisHash: s.genesisHash,
		Stale: stale(p.IndexedAt, s.now(), s.staleAfter), SnapshotID: snapshot.ID}
	s.catalog.Publish(st, !st.Stale, derived, snapshots, snapshot)
	return nil
}

func (s *Service) RunRefreshLoop(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 15 * time.Second
	}
	_ = s.Refresh(ctx)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = s.Refresh(ctx)
		}
	}
}
