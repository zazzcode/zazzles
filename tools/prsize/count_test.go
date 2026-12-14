package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// repo is a throwaway repository on an integration branch named stage.
type repo struct {
	t   *testing.T
	dir string
}

// testSettings mirrors the shape of the repository's settings file.
const testSettings = `# Each top-level key belongs to one tool.
other_tool:
  ignored: true
pull_request_size:
  max_files_per_pr: 75
  warn_files_per_pr: 50
  warn_fixtures_per_pr: 150
  fixture_dirs:
    - testdata
  excluded_files:
    - go.sum
  mirrors:
    - copies: docs/audit/schema/
      sources: audit/schema/
`

// newRepo commits a base that holds the given settings file, or none.
func newRepo(t *testing.T, settings ...string) (*repo, string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	r := &repo{t, t.TempDir()}
	r.git("init", "-q", "-b", "stage")
	r.git("config", "user.name", "prsize test")
	r.git("config", "user.email", "prsize@example.invalid")
	r.git("config", "commit.gpgsign", "false")
	r.write("README.md")
	if len(settings) == 0 {
		settings = []string{testSettings}
	}
	if settings[0] != "" {
		r.put(defaultSettings, settings[0])
	}
	return r, r.commit("base")
}

func (r *repo) put(name, text string) {
	r.t.Helper()
	file := filepath.Join(r.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *repo) git(args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// write gives each file content unique to its name and note, so only a real
// git mv is ever an exact rename.
func (r *repo) write(name string, note ...string) {
	r.t.Helper()
	file := filepath.Join(r.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(name+strings.Join(note, "")+"\n"), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *repo) files(prefix string, n int) {
	r.t.Helper()
	for i := range n {
		r.write(fmt.Sprintf("%s/f%03d.txt", prefix, i))
	}
}

func (r *repo) commit(message string) string {
	r.t.Helper()
	r.git("add", "--all")
	r.git("commit", "-q", "-m", message)
	return r.git("rev-parse", "HEAD")
}

func (r *repo) count(base, head string, declared declaration) Report {
	r.t.Helper()
	report, err := count(r.dir, base, head, defaultSettings, declared)
	if err != nil {
		r.t.Fatal(err)
	}
	return report
}

func TestSizeBands(t *testing.T) {
	limits := Settings{WarnFiles: 50, MaxFiles: 75}
	for n, want := range map[int]string{0: "normal", 49: "normal", 50: "warn", 74: "warn", 75: "exceeds", 435: "exceeds"} {
		if got := sizeBand(n, limits); got != want {
			t.Errorf("sizeBand(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestClassifyEachPathOnce(t *testing.T) {
	r, _ := newRepo(t)
	for _, name := range []string{"go.sum", "pkg/testdata/go.sum", "pkg/testdata/golden/out.json", "pkg/testdata/in/old.json",
		"pkg/testdata/gone.txt", "src/moved.go", "src/script.sh", "src/gone.go"} {
		r.write(name)
	}
	schema := func(name string, note ...string) {
		t.Helper()
		r.write("audit/schema/"+name, note...)
		copyFile(t, filepath.Join(r.dir, "audit/schema", name), filepath.Join(r.dir, "docs/audit/schema", name))
	}
	for _, name := range []string{"same.schema.json", "drift.schema.json", "removed.schema.json"} {
		schema(name)
	}
	base := r.commit("fixtures")

	r.write("go.sum", "v2")
	r.write("pkg/testdata/go.sum", "v2")
	r.write("pkg/testdata/golden/out.json", "v2")
	r.git("mv", "pkg/testdata/in/old.json", "pkg/testdata/in/new.json")
	r.git("rm", "-q", "pkg/testdata/gone.txt", "src/gone.go", "audit/schema/removed.schema.json", "docs/audit/schema/removed.schema.json")
	r.git("mv", "src/moved.go", "src/edited.go")
	r.write("src/edited.go", "v2")
	r.git("mv", "src/script.sh", "src/tool.sh")
	if err := os.Chmod(filepath.Join(r.dir, "src/tool.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("src/new.go")
	schema("same.schema.json", "v2")
	r.write("docs/audit/schema/drift.schema.json", "edited copy")
	head := r.commit("change")

	golden := Generated{Path: "pkg/testdata/golden/", Command: "go test ./pkg -update", Check: "TestGolden passes without -update"}
	got := r.count(base, head, declaration{Generated: []Generated{golden}})
	want := Paths{
		Counted: []string{"audit/schema/removed.schema.json", "audit/schema/same.schema.json", "docs/audit/schema/drift.schema.json",
			"src/edited.go", "src/gone.go", "src/moved.go", "src/new.go", "src/script.sh", "src/tool.sh"},
		Fixtures:  []string{"pkg/testdata/go.sum", "pkg/testdata/gone.txt"},
		Generated: []string{"pkg/testdata/golden/out.json"},
		Mirrors:   []string{"docs/audit/schema/removed.schema.json", "docs/audit/schema/same.schema.json"},
		Renames:   []Rename{{"pkg/testdata/in/old.json", "pkg/testdata/in/new.json"}},
		Excluded:  []string{"go.sum"},
	}
	if !reflect.DeepEqual(got.Paths, want) {
		t.Errorf("paths\n got %+v\nwant %+v", got.Paths, want)
	}
	if got.Counted != 9 || got.Fixtures != 2 || got.Size != "normal" || len(got.Signals) != 0 || got.OverCap {
		t.Errorf("summary %d counted, %d fixtures, %q, %v", got.Counted, got.Fixtures, got.Size, got.Signals)
	}
	// A rename holds two paths. Every path Git reports is in exactly one class.
	p := got.Paths
	classified := len(p.Counted) + len(p.Fixtures) + len(p.Generated) + len(p.Mirrors) + 2*len(p.Renames) + len(p.Excluded)
	if all := strings.Fields(r.git("diff", "--no-renames", "--name-only", base, head)); classified != len(all) {
		t.Errorf("classified %d of %d changed paths", classified, len(all))
	}

	// Without the declaration the golden is an ordinary fixture.
	if plain := r.count(base, head, declaration{}); len(plain.Paths.Generated) != 0 || plain.Fixtures != 3 {
		t.Errorf("undeclared golden: %+v", plain.Paths)
	}
}

// An exact rename is a pair, so it is taken before the single-path classes.
func TestExactRenameComesFirst(t *testing.T) {
	r, _ := newRepo(t)
	r.write("go.sum")
	base := r.commit("checksums")
	if err := os.Mkdir(filepath.Join(r.dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.git("mv", "go.sum", "sub/go.sum")
	head := r.commit("move")
	got := r.count(base, head, declaration{})
	if want := []Rename{{"go.sum", "sub/go.sum"}}; !reflect.DeepEqual(got.Paths.Renames, want) || len(got.Paths.Excluded) != 0 || got.Counted != 0 {
		t.Errorf("paths %+v", got.Paths)
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSignalsAndException(t *testing.T) {
	r, base := newRepo(t)
	heads := map[int]string{}
	for _, step := range []struct{ total, add int }{{49, 49}, {50, 1}, {74, 24}, {75, 1}} {
		r.files(fmt.Sprintf("src/to%d", step.total), step.add)
		heads[step.total] = r.commit("counted")
	}
	r.git("checkout", "-q", "-b", "fixtures", base)
	r.files("pkg/testdata/a", 149)
	fixtures149 := r.commit("fixtures")
	r.files("pkg/testdata/b", 1)
	fixtures150 := r.commit("one more fixture")

	exception := &Exception{Class: "mechanical", Reason: "import path codemod", Verification: "rerun the codemod and compare"}
	cases := []struct {
		name     string
		head     string
		declared declaration
		counted  int
		size     string
		over     bool
		want     []Signal
	}{
		{"49 counted", heads[49], declaration{}, 49, "normal", false, []Signal{}},
		{"50 counted", heads[50], declaration{}, 50, "warn", false, []Signal{{"size_warn", 50, 50, false}}},
		{"74 counted", heads[74], declaration{}, 74, "warn", false, []Signal{{"size_warn", 74, 50, false}}},
		{"75 counted is over the cap", heads[75], declaration{}, 75, "exceeds", true, []Signal{{"size_exceeds", 75, 75, false}}},
		{"75 counted with exception", heads[75], declaration{Exception: exception}, 75, "exceeds", false, []Signal{{"size_exceeds", 75, 75, true}}},
		{"149 fixtures", fixtures149, declaration{}, 0, "normal", false, []Signal{}},
		{"150 fixtures only warn", fixtures150, declaration{}, 0, "normal", false, []Signal{{"fixture_warn", 150, 150, false}}},
		{"150 fixtures with exception", fixtures150, declaration{Exception: exception}, 0, "normal", false, []Signal{{"fixture_warn", 150, 150, true}}},
		{"exception without a signal", heads[49], declaration{Exception: exception}, 49, "normal", false, []Signal{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := r.count(base, c.head, c.declared)
			if got.Counted != c.counted || got.Size != c.size || got.OverCap != c.over || !reflect.DeepEqual(got.Signals, c.want) {
				t.Errorf("%d counted, %q, over cap %t, %+v", got.Counted, got.Size, got.OverCap, got.Signals)
			}
			if got.Exception != c.declared.Exception {
				t.Errorf("exception %+v", got.Exception)
			}
		})
	}
}

func TestStackWalkthrough(t *testing.T) {
	r, base := newRepo(t)
	layer := func(branch, from, dir string, n int) string {
		t.Helper()
		r.git("checkout", "-q", "-b", branch, from)
		r.files(dir, n)
		return r.commit(branch)
	}
	l1 := layer("l1", base, "capture", 3)
	l2 := layer("l2", l1, "discovery", 2)
	l3 := layer("l3", l2, "report", 1)
	sibling := layer("sibling", base, "moved", 75)
	own := func(base, head, dir string, n int) {
		t.Helper()
		got := r.count(base, head, declaration{})
		if got.Counted != n {
			t.Errorf("%s: %d counted, want %d", dir, got.Counted, n)
		}
		for _, p := range got.Paths.Counted {
			if !strings.HasPrefix(p, dir+"/") {
				t.Errorf("%s: holds %s", dir, p)
			}
		}
	}

	t.Run("each layer against its own parent", func(t *testing.T) {
		own(base, l1, "capture", 3)
		own(l1, l2, "discovery", 2)
		own(l2, l3, "report", 1)
	})

	t.Run("sibling with a mechanical exception", func(t *testing.T) {
		move := declaration{Exception: &Exception{Class: "mechanical", Reason: "directory move", Verification: "git mv script in the PR body"}}
		got := r.count(base, sibling, move)
		if want := []Signal{{"size_exceeds", 75, 75, true}}; got.OverCap || !reflect.DeepEqual(got.Signals, want) {
			t.Errorf("over cap %t, signals %+v", got.OverCap, got.Signals)
		}
		if plain := r.count(base, sibling, declaration{}); !plain.OverCap {
			t.Error("a 75-file move without an exception does not fail the check")
		}
	})

	t.Run("child stays clean after a merge commit", func(t *testing.T) {
		r.git("checkout", "-q", "stage")
		r.git("merge", "-q", "--no-ff", "-m", "merge l1", "l1")
		if got := r.git("merge-base", "stage", "l2"); got != l1 {
			t.Fatalf("merge base %s, want the merged parent %s", got, l1)
		}
		own(r.git("merge-base", "stage", "l2"), l2, "discovery", 2)
		// CI counts the test merge of the child against the integration branch.
		r.git("checkout", "-q", "--detach", "stage")
		r.git("merge", "-q", "--no-ff", "-m", "test merge", "l2")
		own(r.git("rev-parse", "HEAD^1"), r.git("rev-parse", "HEAD"), "discovery", 2)
		r.git("checkout", "-q", "stage")
		r.git("reset", "-q", "--hard", base)
	})

	t.Run("squash merge puts the parent back in the child", func(t *testing.T) {
		r.git("merge", "-q", "--squash", "l1")
		r.commit("squash l1")
		mergeBase := r.git("merge-base", "stage", "l2")
		if got := r.count(mergeBase, l2, declaration{}); mergeBase != base || got.Counted != 5 {
			t.Errorf("merge base %s, %d counted, want the old base and 5", mergeBase, got.Counted)
		}
		r.git("reset", "-q", "--hard", base)
	})

	t.Run("moved parent is rejected until the child is brought up to date", func(t *testing.T) {
		r.git("checkout", "-q", "l1")
		r.write("capture/fix.txt")
		moved := r.commit("lower fix")
		if _, err := count(r.dir, moved, l2, defaultSettings, declaration{}); err == nil || !strings.Contains(err.Error(), "not an ancestor") {
			t.Fatalf("stale child accepted: %v", err)
		}
		r.git("checkout", "-q", "l2")
		r.git("merge", "-q", "--no-ff", "-m", "merge l1", "l1")
		own(moved, r.git("rev-parse", "l2"), "discovery", 2)
		// A rebase works as well as a merge: the next layer moves onto the updated one.
		r.git("rebase", "-q", "--onto", "l2", l2, "l3")
		own(r.git("rev-parse", "l2"), r.git("rev-parse", "l3"), "report", 1)
	})
}
