package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func (g rrStorageGateway) checkIntentDir() error {
	root := g.config.IntentDir
	if !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return errRRStorage
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil || resolved != root {
		return errRRStorage
	}
	st, err := os.Lstat(root)
	if err != nil || !st.IsDir() || st.Mode().Perm() != 0700 {
		return errRRStorage
	}
	return nil
}

func (g rrStorageGateway) intentPath(b rrStorageBinding) string {
	id := rrStorageDigest([]byte("420/reefer-storage/intent/v1\x00" + b.Owner + "\x00" + b.Placement.Object.ShardRoot))
	return filepath.Join(g.config.IntentDir, id+".json")
}

func (g rrStorageGateway) readIntent(b rrStorageBinding) error {
	if err := g.checkIntentDir(); err != nil {
		return err
	}
	var saved rrStorageBinding
	if err := rrStorageReadJSON(g.intentPath(b), &saved); err != nil || saved != b {
		return errRRStorage
	}
	return nil
}

func (g rrStorageGateway) syncIntentDir() error {
	f, err := os.Open(g.config.IntentDir)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

// Pin the exact canonical placement durably before any provider mutation.
// Link publishes a complete fsynced file without replacing an existing pin.
// Concurrent identical retries converge; a changed catalog cannot silently
// allocate a second commitment after an interrupted write.
func (g rrStorageGateway) pinIntent(b rrStorageBinding) error {
	if err := g.checkIntentDir(); err != nil {
		return err
	}
	final := g.intentPath(b)
	if _, err := os.Lstat(final); err == nil {
		if err := g.readIntent(b); err != nil {
			return err
		}
		return g.syncIntentDir()
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(g.config.IntentDir, ".intent-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err := f.Write(raw); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Link(f.Name(), final); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	if err := g.readIntent(b); err != nil {
		return err
	}
	return g.syncIntentDir()
}
