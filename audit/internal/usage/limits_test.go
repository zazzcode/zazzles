package usage_test

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/run"
	. "github.com/zazzcode/zazzles/audit/internal/usage"
)

// countingFS records every Open and the bytes read from each file.
type countingFS struct {
	fs.FS
	mu    sync.Mutex
	opens map[string]int
	bytes map[string]int
}

func counting(fsys fs.FS) *countingFS {
	return &countingFS{FS: fsys, opens: map[string]int{}, bytes: map[string]int{}}
}

func (c *countingFS) Open(name string) (fs.File, error) {
	f, err := c.FS.Open(name)
	if err != nil {
		return nil, err
	}
	if info, statErr := f.Stat(); statErr == nil && !info.IsDir() {
		c.mu.Lock()
		c.opens[name]++
		c.mu.Unlock()
	}
	return &countingFile{File: f, fs: c, name: name}, nil
}

func (c *countingFS) ReadDir(name string) ([]fs.DirEntry, error) { return fs.ReadDir(c.FS, name) }

type countingFile struct {
	fs.File
	fs   *countingFS
	name string
}

func (f *countingFile) Read(p []byte) (int, error) {
	n, err := f.File.Read(p)
	f.fs.mu.Lock()
	f.fs.bytes[f.name] += n
	f.fs.mu.Unlock()
	return n, err
}

func (f *countingFile) ReadDir(n int) ([]fs.DirEntry, error) {
	if d, ok := f.File.(fs.ReadDirFile); ok {
		return d.ReadDir(n)
	}
	return nil, io.EOF
}

func TestUsageLimitsAndBoundaries(t *testing.T) {
	five := map[string]string{"src/a.js": "1;\n", "src/b.js": "2;\n", "src/c.js": "3;\n", "src/d.js": "4;\n", "src/e.js": "5;\n"}
	for _, tc := range []struct {
		name   string
		files  map[string]string
		limits Limits
		limit  string
	}{
		{"file limit", five, Limits{Files: 3}, LimitFiles},
		{"byte limit", five, Limits{TotalBytes: 7}, LimitBytes},
		{"text file over the size limit", map[string]string{"src/a.js": strings.Repeat("x", 40)}, Limits{FileBytes: 16}, LimitFileSize},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := Scan(tree(tc.files), Request{Root: ".", SkipDir: run.SkippedDir, Dependencies: named("zz-dep"), Limits: tc.limits})
			r := res.Dependencies["zz-dep"]
			if res.Complete || res.Limit != tc.limit || r.Status == StatusNotFound || !slices.Contains(r.Guards, GuardScanIncomplete) {
				t.Fatalf("complete %v limit %q dependency %+v", res.Complete, res.Limit, r)
			}
		})
	}
	t.Run("binary file over the size limit", func(t *testing.T) {
		res := Scan(tree(map[string]string{"logo.png": strings.Repeat("x", 40), "src/a.js": "1;\n"}),
			Request{Root: ".", SkipDir: run.SkippedDir, Dependencies: named("zz-dep"), Limits: Limits{FileBytes: 16}})
		if !res.Complete || res.Dependencies["zz-dep"].Status != StatusNotFound {
			t.Fatalf("%+v", res)
		}
	})
	t.Run("symlinks leaving the repository are not followed", func(t *testing.T) {
		dir := t.TempDir()
		repo, outside := filepath.Join(dir, "repo"), filepath.Join(dir, "outside")
		for _, d := range []string{filepath.Join(repo, "src"), outside} {
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		write(t, filepath.Join(outside, "secret.js"), "require('zz-dep');\n")
		write(t, filepath.Join(repo, "src", "index.js"), "module.exports = 1;\n")
		if err := os.Symlink(filepath.Join(outside, "secret.js"), filepath.Join(repo, "src", "linked.js")); err != nil {
			t.Skip("symlinks unavailable:", err)
		}
		if err := os.Symlink(outside, filepath.Join(repo, "vendored")); err != nil {
			t.Fatal(err)
		}
		root, err := os.OpenRoot(repo)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		res := Scan(root.FS(), Request{Root: ".", SkipDir: run.SkippedDir, Dependencies: named("zz-dep")})
		if r := res.Dependencies["zz-dep"]; r.Status != StatusNotFound || res.Files != 1 {
			t.Fatalf("followed a link out of the repository: files %d, %+v", res.Files, r)
		}
	})
	t.Run("skipped directories, --out and .zazzles/ephemeral are never read", func(t *testing.T) {
		files := map[string]string{"src/index.js": "module.exports = 1;\n"}
		for _, dir := range []string{"node_modules/zz-dep", "dist", "build", ".git", "coverage", "audit-out", ".zazzles/ephemeral", "packages/a/node_modules/zz-dep"} {
			files[dir+"/index.js"] = "require('zz-dep');\n"
		}
		c := counting(tree(files))
		res := Scan(c, Request{Root: ".", SkipDir: run.SkippedDir, Exclude: []string{"audit-out"}, Dependencies: named("zz-dep")})
		if r := res.Dependencies["zz-dep"]; r.Status != StatusNotFound {
			t.Fatalf("%+v", r)
		}
		for name := range c.opens {
			if name != "src/index.js" {
				t.Errorf("read %s", name)
			}
		}
	})
	t.Run("scan root and repository-root ci files", func(t *testing.T) {
		files := map[string]string{
			"app/src/index.js":         "module.exports = 1;\n",
			"lib/other.js":             "require('zz-dep');\n",
			".github/workflows/ci.yml": "steps:\n  - run: echo ok\n",
			"Makefile":                 "test:\n\techo ok\n",
			"README.md":                "zz-dep\n",
		}
		c := counting(tree(files))
		Scan(c, Request{Root: "app", SkipDir: run.SkippedDir, Dependencies: named("zz-dep")})
		got := slices.Sorted(func(yield func(string) bool) {
			for name := range c.opens {
				if !yield(name) {
					return
				}
			}
		})
		if want := []string{".github/workflows/ci.yml", "Makefile", "app/src/index.js"}; !slices.Equal(got, want) {
			t.Fatalf("read %v, want %v", got, want)
		}
		c = counting(tree(files))
		Scan(c, Request{Root: ".", SkipDir: run.SkippedDir, Dependencies: named("zz-dep")})
		if len(c.opens) != len(files) {
			t.Fatalf("project at the root read %v", c.opens)
		}
	})
	t.Run("package.json read once, scripts as scripts lines, dependency sections never matched", func(t *testing.T) {
		files := map[string]string{"package.json": `{
  "scripts": {"lint": "zz-lint ."},
  "dependencies": {"zz-dep": "^1.0.0"},
  "devDependencies": {"zz-lint": "^1.0.0"},
  "overrides": {"zz-dep": "1.0.1"}
}`}
		c := counting(tree(files))
		res := Scan(c, Request{Root: ".", SkipDir: run.SkippedDir, Dependencies: named("zz-dep", "zz-lint")})
		if c.opens["package.json"] != 1 || c.bytes["package.json"] != len(files["package.json"]) {
			t.Fatalf("package.json opened %d times, %d bytes read", c.opens["package.json"], c.bytes["package.json"])
		}
		if r := res.Dependencies["zz-dep"]; r.Status != StatusNotFound {
			t.Fatalf("a dependency section matched: %+v", r)
		}
		if s := res.Dependencies["zz-lint"].Surfaces[SurfaceScripts]; !slices.Equal(s.Where, []string{"package.json:2"}) {
			t.Fatalf("scripts line: %+v", res.Dependencies["zz-lint"])
		}
	})
}

func write(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// syntheticTree is 2,000 files and 30 declared dependencies: 20 imported from code, 5 used
// from scripts, 5 never referenced.
func syntheticTree() (fstest.MapFS, []Dependency) {
	var deps []Dependency
	for i := range 30 {
		deps = append(deps, Dependency{Name: fmt.Sprintf("zz-synthetic-%02d", i), BinsKnown: true})
	}
	files := map[string]string{"package.json": `{"name":"zz-synthetic","scripts":{"a":"zz-synthetic-20 x","b":"zz-synthetic-21 y","c":"zz-synthetic-22","d":"zz-synthetic-23","e":"zz-synthetic-24"}}`}
	for i := range 1999 {
		var b strings.Builder
		fmt.Fprintf(&b, "// module %d of the synthetic tree\n", i)
		fmt.Fprintf(&b, "const a = require('zz-synthetic-%02d');\n", i%20)
		fmt.Fprintf(&b, "import b from 'zz-synthetic-%02d/sub';\n", (i*7)%20)
		b.WriteString("function work(x) { return x * 2; }\nmodule.exports = { a, b, work };\n")
		files[fmt.Sprintf("src/m%02d/file%04d.js", i%40, i)] = b.String()
	}
	return tree(files), deps
}

func TestUsageScanReadsEachFileOnce(t *testing.T) {
	fsys, deps := syntheticTree()
	c := counting(fsys)
	started := time.Now()
	res := Scan(c, Request{Root: ".", SkipDir: run.SkippedDir, Dependencies: deps})
	elapsed := time.Since(started)
	if len(fsys) != 2000 || res.Files != 2000 || len(c.opens) != 2000 {
		t.Fatalf("tree %d files, scanned %d, opened %d", len(fsys), res.Files, len(c.opens))
	}
	for name, n := range c.opens {
		if n != 1 || c.bytes[name] != len(fsys[name].Data) {
			t.Fatalf("%s opened %d times, %d of %d bytes read", name, n, c.bytes[name], len(fsys[name].Data))
		}
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > 20*1024 {
		t.Fatalf("usage.json is %d bytes", len(data))
	}
	for i, d := range deps {
		want := StatusReferenced
		if i >= 25 {
			want = StatusNotFound
		}
		if got := res.Dependencies[d.Name].Status; got != want {
			t.Errorf("%s: %s, want %s", d.Name, got, want)
		}
	}
	t.Logf("synthetic tree: 2000 files, 30 dependencies, scan %s, usage.json %d bytes", elapsed.Round(time.Millisecond), len(data))
}
