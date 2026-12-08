package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/420integrated/420-integrated/indexer/model"
)

const inboxMaxBytes = 32 << 20

type InboxItem struct {
	ID           string          `json:"id"`
	Title        string          `json:"title"`
	Body         string          `json:"body"`
	Source       string          `json:"source"`
	Severity     string          `json:"severity"`
	Canonicality string          `json:"canonicality"`
	ServiceID    string          `json:"serviceId"`
	Version      uint32          `json:"version"`
	Provenance   InboxProvenance `json:"provenance"`
	Read         bool            `json:"read"`
	HandoffURL   string          `json:"handoffUrl,omitempty"`
}

type InboxProvenance struct {
	ChainID         uint64 `json:"chainID"`
	BlockNumber     uint64 `json:"blockNumber"`
	BlockHash       string `json:"blockHash"`
	RegistryAddress string `json:"registryAddress"`
	TransactionHash string `json:"transactionHash"`
	LogIndex        uint64 `json:"logIndex"`
}

type InboxOwner struct {
	Enabled bool        `json:"enabled"`
	Items   []InboxItem `json:"items"`
}

type inboxState struct {
	Schema        int                      `json:"schema"`
	Release       model.RegistryCheckpoint `json:"release"`
	Checkpoint    model.RegistryCheckpoint `json:"checkpoint"`
	Owners        map[string]InboxOwner    `json:"owners"`
	ActiveVersion uint32                   `json:"activeVersion"`
}

type InboxStore struct {
	mu    sync.Mutex
	path  string
	lock  *os.File
	state inboxState
}

func OpenInboxStore(path string, pin model.RegistryCheckpoint) (*InboxStore, error) {
	if !filepath.IsAbs(path) || !pin.Valid() {
		return nil, errors.New("absolute inbox store path and Registry pin are required")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("inbox directory must be private")
	}
	fd, err := syscall.Open(path+".lock", syscall.O_CREAT|syscall.O_RDWR|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0600)
	if err != nil {
		return nil, err
	}
	lock := os.NewFile(uintptr(fd), path+".lock")
	if err := syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		return nil, fmt.Errorf("inbox writer lock: %w", err)
	}
	s := &InboxStore{path: path, lock: lock, state: inboxState{Schema: 1, Release: pin, Checkpoint: pin, Owners: map[string]InboxOwner{}}}
	if err := s.load(); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func (s *InboxStore) load() error {
	fd, err := syscall.Open(s.path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), s.path)
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > inboxMaxBytes {
		return errors.New("unsafe or oversized inbox store")
	}
	var loaded inboxState
	if err := decodeStrict(io.LimitReader(f, inboxMaxBytes+1), &loaded); err != nil {
		return err
	}
	if loaded.Schema != 1 || loaded.Release != s.state.Release || !loaded.Checkpoint.Valid() ||
		loaded.Checkpoint.RegistryBinding != loaded.Release.RegistryBinding ||
		loaded.Checkpoint.FinalizedBlock < loaded.Release.FinalizedBlock || loaded.Owners == nil {
		return errors.New("inbox store release or checkpoint mismatch")
	}
	s.state = loaded
	return nil
}

func (s *InboxStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lock == nil {
		return nil
	}
	err := s.lock.Close()
	s.lock = nil
	return err
}

func (s *InboxStore) checkpoint() (model.RegistryCheckpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lock == nil {
		return model.RegistryCheckpoint{}, errors.New("inbox store is closed")
	}
	return s.state.Checkpoint, nil
}

func (s *InboxStore) snapshot(owner string) (InboxOwner, model.RegistryCheckpoint, uint32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.state.Owners[owner]
	v.Items = append([]InboxItem{}, v.Items...)
	return v, s.state.Checkpoint, s.state.ActiveVersion
}

// The checkpoint, subscription state and user-visible delivery share one
// atomic commit. A failed write is never followed by checkpoint advancement.
func (s *InboxStore) update(edit func(*inboxState) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lock == nil {
		return errors.New("inbox store is closed")
	}
	next := s.state
	next.Owners = make(map[string]InboxOwner, len(s.state.Owners))
	for id, owner := range s.state.Owners {
		owner.Items = append([]InboxItem(nil), owner.Items...)
		next.Owners[id] = owner
	}
	if err := edit(&next); err != nil {
		return err
	}
	data, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if len(data) > inboxMaxBytes {
		return errors.New("inbox store capacity exceeded")
	}
	if err := fileWriteAtomic(s.path, next); err != nil {
		// A rename followed by a sync error leaves durability uncertain.
		// Stop this writer until restart reopens the committed disk state.
		_ = s.lock.Close()
		s.lock = nil
		return err
	}
	s.state = next
	return nil
}

func decodeStrict(reader io.Reader, value any) error {
	dec := json.NewDecoder(reader)
	dec.DisallowUnknownFields()
	if err := dec.Decode(value); err != nil {
		return err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return errors.New("unexpected trailing JSON")
	}
	return nil
}
