package main

import (
	"path/filepath"
	"testing"
)

func TestRRR04PublicationRuntimeLease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	first, err := acquirePublicationRuntimeLease(path)
	if err != nil {
		t.Fatal(err)
	}
	if other, err := acquirePublicationRuntimeLease(path); err == nil {
		_ = other.Close()
		_ = first.Close()
		t.Fatal("second serving runtime accepted")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := acquirePublicationRuntimeLease(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = reopened.Close()
}
