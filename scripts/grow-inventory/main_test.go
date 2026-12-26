package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestExactTreeAndClosures(t *testing.T) {
	repo := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if _, e := git(repo, args...); e != nil {
			t.Fatal(e)
		}
	}
	put := func(name, body string) {
		t.Helper()
		p := filepath.Join(repo, name)
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(body), 0644); e != nil {
			t.Fatal(e)
		}
	}
	run("init", "-q")
	put("go.mod", "module example.org/root\n\ngo 1.23\n")
	put("grow/service/service.go", "package service\nimport \"example.org/root/shared\"\n")
	put("shared/x.go", "package shared\nimport \"fmt\"\n")
	put("consumer/x.go", "package consumer\nimport \"example.org/root/grow/service\"\n")
	put("nested/go.mod", "module example.org/nested\n")
	put("nested/test_test.go", "package nested\nimport \"example.org/root/consumer\"\n")
	put("grow/service/testdata/bad.go", "invalid syntax")
	run("add", ".")
	run("-c", "user.name=Fixture", "-c", "user.email=fixture@example.org", "commit", "-qm", "fixture")
	put("consumer/x.go", "this uncommitted content must not be parsed")
	inv, e := scan(repo, "HEAD")
	if e != nil {
		t.Fatal(e)
	}
	assert := func(got, want []string) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	assert(inv.GrowPackages, []string{"example.org/root/grow/service"})
	assert(inv.Forward, []string{"example.org/root/grow/service", "example.org/root/shared", "fmt"})
	assert(inv.Reverse, []string{"example.org/root/consumer", "example.org/root/grow/service"})
	assert(inv.TestReverse, []string{"example.org/nested", "example.org/root/consumer", "example.org/root/grow/service"})
	assert(inv.Excluded, []string{"grow/service/testdata/bad.go"})
	if len(inv.Files) != 4 {
		t.Fatalf("unexpected file count %d", len(inv.Files))
	}
	if len(inv.Commit) != 40 {
		t.Fatalf("unexpected commit %q", inv.Commit)
	}
}
