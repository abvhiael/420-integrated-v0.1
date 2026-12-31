package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	canonical "github.com/420integrated/420-integrated/execution/storage"
)

func TestRRR05ConcurrentIntentPinsAndRecovery(t *testing.T) {
	root := filepath.Join(t.TempDir(), "intent")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	g := rrStorageGateway{config: rrStorageConfig{IntentDir: root}}
	b := rrStorageBinding{Owner: "owner.420", Placement: canonical.MediaPlacement{Object: canonical.DeveloperObjectRef{ObjectID: "object", ShardRoot: "digest"}}}
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := g.pinIntent(b); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	restarted := rrStorageGateway{config: g.config}
	if err := restarted.readIntent(b); err != nil {
		t.Fatal(err)
	}
	other := b
	other.Placement.Object.ObjectID = "replacement"
	if restarted.pinIntent(other) == nil {
		t.Fatal("replacement placement accepted")
	}
	if err := os.WriteFile(g.intentPath(b), []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if restarted.pinIntent(b) == nil || restarted.readIntent(b) == nil {
		t.Fatal("corrupt intent silently recreated")
	}
}
