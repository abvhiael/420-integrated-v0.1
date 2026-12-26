// grow-inventory derives conservative Go import closures from an exact Git tree.
// Usage: go run ./scripts/grow-inventory -ref <commit> > inventory.json
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path"
	"sort"
	"strconv"
	"strings"
)

type entry struct{ Mode, SHA, Path string }
type source struct {
	Path    string   `json:"path"`
	Blob    string   `json:"blob"`
	Package string   `json:"package"`
	Test    bool     `json:"test"`
	Imports []string `json:"imports"`
}
type inventory struct {
	Commit       string              `json:"commit"`
	Modules      map[string]string   `json:"modules"`
	Files        []source            `json:"files"`
	Excluded     []string            `json:"excluded_go_files"`
	Production   map[string][]string `json:"production_imports"`
	Tests        map[string][]string `json:"test_imports"`
	GrowPackages []string            `json:"grow_packages"`
	Forward      []string            `json:"forward_production_import_closure"`
	Reverse      []string            `json:"reverse_production_import_closure"`
	TestReverse  []string            `json:"reverse_production_and_test_import_closure"`
}

func git(repo string, args ...string) ([]byte, error) {
	c := exec.Command("git", args...)
	c.Dir = repo
	b, e := c.Output()
	if e != nil {
		return nil, fmt.Errorf("git %v: %w", args, e)
	}
	return b, nil
}
func tree(repo, sha string) ([]entry, error) {
	b, e := git(repo, "ls-tree", "-r", "-z", "--full-tree", sha)
	if e != nil {
		return nil, e
	}
	var out []entry
	for _, r := range bytes.Split(b, []byte{0}) {
		if len(r) == 0 {
			continue
		}
		p := bytes.SplitN(r, []byte{'\t'}, 2)
		if len(p) != 2 {
			return nil, fmt.Errorf("invalid tree record")
		}
		f := strings.Fields(string(p[0]))
		if len(f) != 3 {
			return nil, fmt.Errorf("invalid tree metadata")
		}
		if f[1] == "blob" {
			out = append(out, entry{f[0], f[2], string(p[1])})
		}
	}
	return out, nil
}
func moduleName(b []byte) (string, error) {
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(strings.SplitN(line, "//", 2)[0])
		if len(f) == 2 && f[0] == "module" {
			m := f[1]
			if strings.HasPrefix(m, "\"") {
				v, e := strconv.Unquote(m)
				if e != nil {
					return "", e
				}
				m = v
			}
			if m != "" {
				return m, nil
			}
		}
	}
	return "", fmt.Errorf("module directive missing")
}
func ignored(p string) bool {
	for _, s := range strings.Split(path.Dir(p), "/") {
		if s == "." {
			continue
		}
		if s == "testdata" || s == "vendor" || strings.HasPrefix(s, ".") || strings.HasPrefix(s, "_") {
			return true
		}
	}
	b := path.Base(p)
	return strings.HasPrefix(b, ".") || strings.HasPrefix(b, "_")
}
func pkgName(p string, mods map[string]string) (string, error) {
	d := path.Dir(p)
	for a := d; ; a = path.Dir(a) {
		if m, ok := mods[a]; ok {
			if a == d {
				return m, nil
			}
			if a == "." {
				return m + "/" + d, nil
			}
			return m + "/" + strings.TrimPrefix(d, a+"/"), nil
		}
		if a == "." {
			break
		}
	}
	return "", fmt.Errorf("no module for %s", p)
}
func add(m map[string]map[string]bool, k, v string) {
	if m[k] == nil {
		m[k] = map[string]bool{}
	}
	m[k][v] = true
}
func sorted(m map[string]bool) []string {
	r := make([]string, 0, len(m))
	for k := range m {
		r = append(r, k)
	}
	sort.Strings(r)
	return r
}
func flatten(m map[string]map[string]bool) map[string][]string {
	r := map[string][]string{}
	for k, v := range m {
		r[k] = sorted(v)
	}
	return r
}
func closure(roots map[string]bool, g map[string]map[string]bool) []string {
	seen := map[string]bool{}
	q := sorted(roots)
	for len(q) > 0 {
		k := q[0]
		q = q[1:]
		if seen[k] {
			continue
		}
		seen[k] = true
		for v := range g[k] {
			if !seen[v] {
				q = append(q, v)
			}
		}
	}
	return sorted(seen)
}
func reverse(graphs ...map[string]map[string]bool) map[string]map[string]bool {
	r := map[string]map[string]bool{}
	for _, g := range graphs {
		for k, vs := range g {
			for v := range vs {
				add(r, v, k)
			}
		}
	}
	return r
}

// Batch reads exact blob objects rather than working-tree files. All build-tag
// variants are included, making this a conservative source dependency graph.
func scan(repo, ref string) (inv inventory, err error) {
	b, e := git(repo, "rev-parse", "--verify", ref+"^{commit}")
	if e != nil {
		return inv, e
	}
	sha := strings.TrimSpace(string(b))
	es, e := tree(repo, sha)
	if e != nil {
		return inv, e
	}
	inv = inventory{Commit: sha, Modules: map[string]string{}, Files: []source{}, Excluded: []string{}}
	cmd := exec.Command("git", "cat-file", "--batch")
	cmd.Dir = repo
	in, e := cmd.StdinPipe()
	if e != nil {
		return inv, e
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		return inv, e
	}
	if e = cmd.Start(); e != nil {
		return inv, e
	}
	defer func() {
		in.Close()
		if x := cmd.Wait(); err == nil && x != nil {
			err = x
		}
	}()
	reader := bufio.NewReader(out)
	read := func(f entry) ([]byte, error) {
		if _, e := fmt.Fprintln(in, f.SHA); e != nil {
			return nil, e
		}
		line, e := reader.ReadString('\n')
		if e != nil {
			return nil, e
		}
		fields := strings.Fields(line)
		if len(fields) != 3 || fields[0] != f.SHA || fields[1] != "blob" {
			return nil, fmt.Errorf("invalid blob response for %s", f.Path)
		}
		n, e := strconv.Atoi(fields[2])
		if e != nil || n < 0 {
			return nil, fmt.Errorf("invalid blob size for %s", f.Path)
		}
		buf := make([]byte, n)
		if _, e = io.ReadFull(reader, buf); e != nil {
			return nil, e
		}
		end, e := reader.ReadByte()
		if e != nil || end != '\n' {
			return nil, fmt.Errorf("invalid blob delimiter for %s", f.Path)
		}
		return buf, nil
	}
	for _, f := range es {
		if path.Base(f.Path) != "go.mod" || ignored(f.Path) || f.Mode == "120000" {
			continue
		}
		b, e := read(f)
		if e != nil {
			return inv, e
		}
		m, e := moduleName(b)
		if e != nil {
			return inv, fmt.Errorf("%s: %w", f.Path, e)
		}
		inv.Modules[path.Dir(f.Path)] = m
	}
	prod, tests, roots := map[string]map[string]bool{}, map[string]map[string]bool{}, map[string]bool{}
	for _, f := range es {
		if !strings.HasSuffix(f.Path, ".go") {
			continue
		}
		if ignored(f.Path) || f.Mode == "120000" {
			inv.Excluded = append(inv.Excluded, f.Path)
			continue
		}
		pkg, e := pkgName(f.Path, inv.Modules)
		if e != nil {
			return inv, e
		}
		b, e := read(f)
		if e != nil {
			return inv, e
		}
		ast, e := parser.ParseFile(token.NewFileSet(), f.Path, b, parser.ImportsOnly)
		if e != nil {
			return inv, e
		}
		test := strings.HasSuffix(f.Path, "_test.go")
		g := prod
		if test {
			g = tests
		}
		if g[pkg] == nil {
			g[pkg] = map[string]bool{}
		}
		imps := map[string]bool{}
		for _, i := range ast.Imports {
			v, e := strconv.Unquote(i.Path.Value)
			if e != nil {
				return inv, e
			}
			imps[v] = true
			add(g, pkg, v)
		}
		inv.Files = append(inv.Files, source{f.Path, f.SHA, pkg, test, sorted(imps)})
		if strings.HasPrefix(f.Path, "grow/") {
			roots[pkg] = true
		}
	}
	if len(roots) == 0 {
		return inv, fmt.Errorf("no Grow packages in %s", sha)
	}
	inv.Production = flatten(prod)
	inv.Tests = flatten(tests)
	inv.GrowPackages = sorted(roots)
	inv.Forward = closure(roots, prod)
	inv.Reverse = closure(roots, reverse(prod))
	inv.TestReverse = closure(roots, reverse(prod, tests))
	return inv, nil
}
func main() {
	repo := flag.String("repo", ".", "repository directory")
	ref := flag.String("ref", "HEAD", "exact commit or ref")
	flag.Parse()
	inv, e := scan(*repo, *ref)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if e = enc.Encode(inv); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
