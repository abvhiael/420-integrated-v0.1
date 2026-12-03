package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"sync"
	"time"
)

var (
	ErrInvalidShard       = errors.New("invalid shard")
	ErrShardNotFound      = errors.New("shard not found")
	ErrCommitmentMismatch = errors.New("commitment mismatch")
	ErrCapacityExceeded   = errors.New("storage capacity exceeded")
	ErrInactiveAssignment = errors.New("inactive storage assignment")
)

type Assignment struct {
	AgreementID  string
	CommitmentID string
	NodeID       string
	ShardRoot    string
	SizeBytes    uint64
	StartTime    time.Time
	EndTime      time.Time
	Active       bool
}

type Challenge struct {
	AgreementID  string
	CommitmentID string
	ChallengeID  string
	Epoch        time.Time
}

type Proof struct {
	CommitmentID string
	ChallengeID  string
	Epoch        time.Time
	Digest       string
	Payload      []byte
}

type Capacity struct {
	TotalBytes uint64
	UsedBytes  uint64
}

func (c Capacity) AvailableBytes() uint64 {
	if c.UsedBytes >= c.TotalBytes {
		return 0
	}
	return c.TotalBytes - c.UsedBytes
}

type ShardRecord struct {
	AgreementID  string    `json:"agreement_id"`
	CommitmentID string    `json:"commitment_id"`
	ShardRoot    string    `json:"shard_root"`
	SizeBytes    uint64    `json:"size_bytes"`
	StoredAt     time.Time `json:"stored_at"`
}

type Store interface {
	Put(ctx context.Context, rec ShardRecord, src io.Reader) error
	Open(ctx context.Context, commitmentID string) (io.ReadCloser, ShardRecord, error)
	Delete(ctx context.Context, commitmentID string) error
	List(ctx context.Context) ([]ShardRecord, error)
}

type ChainSource interface {
	Assignment(ctx context.Context, commitmentID string) (Assignment, error)
}

type ProofSubmitter interface {
	SubmitProof(ctx context.Context, proof Proof) error
}

type commitmentLock struct {
	mu   sync.Mutex
	refs int
}

type Runtime struct {
	mutationMu sync.RWMutex
	mu            sync.RWMutex
	nodeID        string
	store         Store
	chain         ChainSource
	submitter     ProofSubmitter
	capacity      Capacity
	reservedBytes uint64
	locksMu       sync.Mutex
	locks         map[string]*commitmentLock
}

func NewRuntime(nodeID string, totalBytes uint64, store Store, chain ChainSource, submitter ProofSubmitter) (*Runtime, error) {
	if nodeID == "" || totalBytes == 0 || store == nil || chain == nil {
		return nil, ErrInvalidShard
	}
	r := &Runtime{nodeID: nodeID, store: store, chain: chain, submitter: submitter, capacity: Capacity{TotalBytes: totalBytes}, locks: make(map[string]*commitmentLock)}
	records, err := store.List(context.Background())
	if err != nil {
		return nil, err
	}
	for _, rec := range records {
		if ^uint64(0)-r.capacity.UsedBytes < rec.SizeBytes {
			return nil, ErrCapacityExceeded
		}
		r.capacity.UsedBytes += rec.SizeBytes
	}
	if r.capacity.UsedBytes > totalBytes {
		return nil, ErrCapacityExceeded
	}
	return r, nil
}

func (r *Runtime) Capacity() Capacity {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.capacity
}

func (r *Runtime) reserve(size uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.capacity.UsedBytes > r.capacity.TotalBytes || r.reservedBytes > r.capacity.TotalBytes-r.capacity.UsedBytes {
		return ErrCapacityExceeded
	}
	available := r.capacity.TotalBytes - r.capacity.UsedBytes - r.reservedBytes
	if size > available {
		return ErrCapacityExceeded
	}
	r.reservedBytes += size
	return nil
}

func (r *Runtime) releaseReservation(size uint64, committed bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if size <= r.reservedBytes {
		r.reservedBytes -= size
	} else {
		r.reservedBytes = 0
	}
	if committed {
		r.capacity.UsedBytes += size
	}
}

func (r *Runtime) lockCommitment(id string) func() {
	r.locksMu.Lock()
	entry := r.locks[id]
	if entry == nil {
		entry = &commitmentLock{}
		r.locks[id] = entry
	}
	entry.refs++
	r.locksMu.Unlock()

	entry.mu.Lock()
	return func() {
		entry.mu.Unlock()
		r.locksMu.Lock()
		entry.refs--
		if entry.refs == 0 {
			delete(r.locks, id)
		}
		r.locksMu.Unlock()
	}
}

func (r *Runtime) StoreShard(ctx context.Context, commitmentID string, src io.Reader) (ShardRecord, error) {
	r.mutationMu.RLock()
	defer r.mutationMu.RUnlock()
	if commitmentID == "" || src == nil {
		return ShardRecord{}, ErrInvalidShard
	}
	unlock := r.lockCommitment(commitmentID)
	defer unlock()
	if err := ctx.Err(); err != nil {
		return ShardRecord{}, err
	}
	assignment, err := r.chain.Assignment(ctx, commitmentID)
	if err != nil {
		return ShardRecord{}, err
	}
	now := time.Now().UTC()
	if !assignment.Active || assignment.NodeID != r.nodeID || assignment.CommitmentID != commitmentID || now.Before(assignment.StartTime) || now.After(assignment.EndTime) {
		return ShardRecord{}, ErrInactiveAssignment
	}
	if assignment.SizeBytes == 0 || assignment.SizeBytes >= math.MaxInt64 {
		return ShardRecord{}, ErrInvalidShard
	}

	if rc, rec, err := r.store.Open(ctx, commitmentID); err == nil {
		_ = rc.Close()
		if rec.AgreementID == assignment.AgreementID && rec.CommitmentID == assignment.CommitmentID && rec.ShardRoot == assignment.ShardRoot && rec.SizeBytes == assignment.SizeBytes {
			return rec, nil
		}
		return ShardRecord{}, ErrCommitmentMismatch
	} else if !errors.Is(err, ErrShardNotFound) {
		return ShardRecord{}, err
	}

	if err := r.reserve(assignment.SizeBytes); err != nil {
		return ShardRecord{}, err
	}
	committed := false
	defer func() { r.releaseReservation(assignment.SizeBytes, committed) }()

	rec := ShardRecord{AgreementID: assignment.AgreementID, CommitmentID: commitmentID, ShardRoot: assignment.ShardRoot, SizeBytes: assignment.SizeBytes, StoredAt: now}
	if err := r.store.Put(ctx, rec, contextReader{ctx: ctx, r: src}); err != nil {
		return ShardRecord{}, err
	}
	committed = true
	return rec, nil
}

func (r *Runtime) RetrieveStream(ctx context.Context, commitmentID string, offset, length uint64) (io.ReadCloser, ShardRecord, uint64, error) {
	rc, rec, err := r.store.Open(ctx, commitmentID)
	if err != nil {
		return nil, ShardRecord{}, 0, err
	}
	h := sha256.New()
	n, verifyErr := io.Copy(h, contextReader{ctx: ctx, r: rc})
	if verifyErr != nil { _ = rc.Close(); return nil, ShardRecord{}, 0, verifyErr }
	if uint64(n) != rec.SizeBytes || hex.EncodeToString(h.Sum(nil)) != rec.ShardRoot { _ = rc.Close(); return nil, ShardRecord{}, 0, ErrCommitmentMismatch }
	if seeker, ok := rc.(io.Seeker); ok {
		if _, err := seeker.Seek(0, io.SeekStart); err != nil { _ = rc.Close(); return nil, ShardRecord{}, 0, err }
	} else {
		_ = rc.Close()
		return nil, ShardRecord{}, 0, ErrInvalidShard
	}
	if offset > rec.SizeBytes || offset > math.MaxInt64 {
		_ = rc.Close()
		return nil, ShardRecord{}, 0, ErrInvalidShard
	}
	if seeker, ok := rc.(io.Seeker); ok {
		if _, err := seeker.Seek(int64(offset), io.SeekStart); err != nil {
			_ = rc.Close()
			return nil, ShardRecord{}, 0, err
		}
	} else if offset > 0 {
		if _, err := io.CopyN(io.Discard, contextReader{ctx: ctx, r: rc}, int64(offset)); err != nil {
			_ = rc.Close()
			if errors.Is(err, io.EOF) { return nil, ShardRecord{}, 0, ErrInvalidShard }
			return nil, ShardRecord{}, 0, err
		}
	}
	remaining := rec.SizeBytes - offset
	if length == 0 || length > remaining {
		length = remaining
	}
	if length > math.MaxInt64 {
		_ = rc.Close()
		return nil, ShardRecord{}, 0, ErrInvalidShard
	}
	return &limitedReadCloser{Reader: io.LimitReader(contextReader{ctx: ctx, r: rc}, int64(length)), Closer: rc}, rec, length, nil
}

func (r *Runtime) Retrieve(ctx context.Context, commitmentID string, offset, length uint64) ([]byte, ShardRecord, error) {
	rc, rec, _, err := r.RetrieveStream(ctx, commitmentID, offset, length)
	if err != nil {
		return nil, ShardRecord{}, err
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	return data, rec, err
}

func (r *Runtime) BuildProof(ctx context.Context, ch Challenge) (Proof, error) {
	if ch.CommitmentID == "" || ch.ChallengeID == "" {
		return Proof{}, ErrInvalidShard
	}
	rc, rec, err := r.store.Open(ctx, ch.CommitmentID)
	if err != nil {
		return Proof{}, err
	}
	defer rc.Close()
	seed := sha256.New()
	seed.Write([]byte(ch.CommitmentID))
	seed.Write([]byte(ch.ChallengeID))
	seed.Write([]byte(ch.Epoch.UTC().Format(time.RFC3339Nano)))
	if _, err := io.Copy(seed, contextReader{ctx: ctx, r: rc}); err != nil {
		return Proof{}, err
	}
	digest := hex.EncodeToString(seed.Sum(nil))
	payload := []byte(digest)
	return Proof{CommitmentID: rec.CommitmentID, ChallengeID: ch.ChallengeID, Epoch: ch.Epoch.UTC(), Digest: digest, Payload: payload}, nil
}

func (r *Runtime) Prove(ctx context.Context, ch Challenge) (Proof, error) {
	proof, err := r.BuildProof(ctx, ch)
	if err != nil {
		return Proof{}, err
	}
	if r.submitter == nil {
		return proof, nil
	}
	if err := r.submitter.SubmitProof(ctx, proof); err != nil {
		return Proof{}, err
	}
	return proof, nil
}

func (r *Runtime) Delete(ctx context.Context, commitmentID string) error {
	r.mutationMu.RLock()
	defer r.mutationMu.RUnlock()
	unlock := r.lockCommitment(commitmentID)
	defer unlock()
	rc, rec, err := r.store.Open(ctx, commitmentID)
	if err != nil {
		return err
	}
	if err := rc.Close(); err != nil { return err }
	if err := r.store.Delete(ctx, commitmentID); err != nil {
		return err
	}
	r.mu.Lock()
	if rec.SizeBytes <= r.capacity.UsedBytes {
		r.capacity.UsedBytes -= rec.SizeBytes
	} else {
		r.capacity.UsedBytes = 0
	}
	r.mu.Unlock()
	return nil
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.r.Read(p)
	if err == nil {
		if ctxErr := r.ctx.Err(); ctxErr != nil {
			return n, ctxErr
		}
	}
	return n, err
}

type limitedReadCloser struct {
	io.Reader
	io.Closer
}

func bytesReader(b []byte) io.Reader { return &sliceReader{b: b} }

type sliceReader struct{ b []byte }

func (r *sliceReader) Read(p []byte) (int, error) {
	if len(r.b) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.b)
	r.b = r.b[n:]
	return n, nil
}
