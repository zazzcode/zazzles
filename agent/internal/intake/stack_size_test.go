package intake

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// sizeRepo builds commits in a throwaway repository. Each commit starts from
// an exact parent, adds files, and optionally deletes the base's old.txt.
type sizeRepo struct {
	t   *testing.T
	dir string
}

func newSizeRepo(t *testing.T) (*sizeRepo, string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := &sizeRepo{t, dir}
	r.git("init", "-q", "-b", "main")
	r.write("README.md", "app")
	r.write("old.txt", "remove me")
	r.write("package.json", "{}")
	r.git("add", "-A")
	r.git("commit", "-q", "-m", "base")
	return r, r.git("rev-parse", "HEAD")
}

func (r *sizeRepo) git(args ...string) string {
	r.t.Helper()
	cmd := exec.Command("/usr/bin/git", args...)
	cmd.Dir = r.dir
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + r.dir, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (r *sizeRepo) write(name, body string) {
	r.t.Helper()
	path := filepath.Join(r.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		r.t.Fatal(err)
	}
}

// commit creates a child of parent with n new files under prefix plus extra paths.
func (r *sizeRepo) commit(parent, prefix string, n int, deleteOld bool, extra ...string) string {
	r.t.Helper()
	r.git("checkout", "-q", "--detach", parent)
	for i := range n {
		r.write(fmt.Sprintf("%s/f%03d.txt", prefix, i), prefix)
	}
	for _, name := range extra {
		r.write(name, prefix)
	}
	if deleteOld {
		r.git("rm", "-q", "old.txt")
	}
	r.git("add", "-A")
	r.git("commit", "-q", "-m", prefix)
	return r.git("rev-parse", "HEAD")
}

func unit(base, baseSHA, branch, head string) PlanLayer {
	return PlanLayer{Layer: Layer{Base: base, BaseSHA: baseSHA, Branch: branch, Head: head}}
}

func TestSizeSignalBoundaries(t *testing.T) {
	for n, want := range map[int]string{0: "small", 30: "small", 31: "normal", 49: "normal", 50: "warn", 69: "warn", 99: "warn", 100: "exceeds", 250: "exceeds"} {
		if got := sizeSignal(n); got != want {
			t.Errorf("sizeSignal(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestLockfilesAreDetectedByName(t *testing.T) {
	for _, name := range []string{"package-lock.json", "web/pnpm-lock.yaml", "web/yarn.lock", "uv.lock", "poetry.lock",
		"Pipfile.lock", "pdm.lock", "pylock.toml", "composer.lock"} {
		if !isLockfile(name) {
			t.Errorf("%s is not detected as a lockfile", name)
		}
	}
	// Unsupported ecosystems stay ordinary counted files.
	for _, name := range []string{"package.json", "go.mod", "docs/yarn.lock.md", "lock", "bun.lock", "symfony.lock", "go.sum", "Gemfile.lock"} {
		if isLockfile(name) {
			t.Errorf("%s is detected as a lockfile", name)
		}
	}
}

func TestStackReportsAdvisorySizeAndDepth(t *testing.T) {
	r, base := newSizeRepo(t)
	c49 := r.commit(base, "c49", 49, false)
	c50 := r.commit(base, "c50", 50, false)
	c99 := r.commit(base, "c99", 99, false)
	// 98 new files, one deletion and one lockfile: deletions and lockfiles count.
	c100 := r.commit(base, "c100", 98, true, "package-lock.json")
	// 49 ordinary files and one declared snapshot stay below the warning.
	gen := r.commit(base, "gen", 49, false, "snap/out.json")
	d1 := r.commit(base, "d1", 1, false)
	d2 := r.commit(d1, "d2", 1, false)
	d3 := r.commit(d2, "d3", 1, false)
	d4 := r.commit(d3, "d4", 1, false, "web/pnpm-lock.yaml")
	sib := r.commit(base, "sib", 1, false)

	plan := func(layers ...PlanLayer) StackPlan {
		return StackPlan{Repository: "owner/app", Base: "main", BaseSHA: base, Layers: layers}
	}
	check := func(p StackPlan) StackReport {
		t.Helper()
		report, err := CheckStack(r.dir, p)
		if err != nil {
			t.Fatal(err)
		}
		if report.State != "local" {
			t.Fatalf("state %q", report.State)
		}
		return report
	}

	t.Run("file limits", func(t *testing.T) {
		snapshot := unit("main", base, "gen", gen)
		snapshot.Generated = []Generated{{Path: "snap/out.json", Command: "npm run snapshots", Check: "rerun shows no diff"}}
		report := check(plan(unit("main", base, "c49", c49), unit("main", base, "c50", c50),
			unit("main", base, "c99", c99), unit("main", base, "c100", c100), snapshot))
		for branch, want := range map[string]struct {
			counted int
			signal  string
		}{"c49": {49, "normal"}, "c50": {50, "warn"}, "c99": {99, "warn"}, "c100": {100, "exceeds"}, "gen": {49, "normal"}} {
			got := report.Sizes[branch]
			if got.Counted != want.counted || got.Signal != want.signal || got.Depth != 1 {
				t.Errorf("%s: %+v, want %+v at depth 1", branch, got, want)
			}
		}
		if got := report.Sizes["c100"].Lockfiles; !reflect.DeepEqual(got, []string{"package-lock.json"}) {
			t.Errorf("lockfiles %v", got)
		}
		if got := report.Sizes["gen"].Generated; !reflect.DeepEqual(got, []string{"snap/out.json"}) {
			t.Errorf("generated %v", got)
		}
		want := []Advisory{
			{Branch: "c50", Kind: "size_warn", Value: 50, Limit: 50},
			{Branch: "c99", Kind: "size_warn", Value: 99, Limit: 50},
			{Branch: "c100", Kind: "size_exceeds", Value: 100, Limit: 100},
		}
		if !reflect.DeepEqual(report.Advisories, want) {
			t.Errorf("advisories %+v", report.Advisories)
		}
	})

	t.Run("depth and exceptions", func(t *testing.T) {
		top := unit("d3", d3, "d4", d4)
		layers := []PlanLayer{unit("main", base, "d1", d1), unit("d1", d1, "d2", d2), unit("d2", d2, "d3", d3), top, unit("main", base, "sib", sib)}
		report := check(plan(layers...))
		for branch, depth := range map[string]int{"d1": 1, "d2": 2, "d3": 3, "d4": 4, "sib": 1} {
			if got := report.Sizes[branch].Depth; got != depth {
				t.Errorf("%s depth %d, want %d", branch, got, depth)
			}
		}
		if got := report.Sizes["d4"]; got.Counted != 2 || !reflect.DeepEqual(got.Lockfiles, []string{"web/pnpm-lock.yaml"}) {
			t.Errorf("d4 %+v", got)
		}
		depthAdvisory := Advisory{Branch: "d4", Kind: "depth_exceeds", Value: 4, Limit: 3}
		if !reflect.DeepEqual(report.Advisories, []Advisory{depthAdvisory}) {
			t.Errorf("advisories %+v", report.Advisories)
		}
		for class, excepted := range map[string]bool{"depth": true, "atomic": false} {
			layers[3].Exception = &Exception{Class: class, Reason: "runtime pin and caller move must land together",
				Verification: "clean install and caller tests on each head"}
			report := check(plan(layers...))
			depthAdvisory.Excepted = excepted
			if !reflect.DeepEqual(report.Advisories, []Advisory{depthAdvisory}) {
				t.Errorf("%s exception: advisories %+v", class, report.Advisories)
			}
			if report.Sizes["d4"].Exception == nil {
				t.Errorf("%s exception not reported", class)
			}
		}
	})

	t.Run("size exception", func(t *testing.T) {
		big := unit("main", base, "c100", c100)
		big.Exception = &Exception{Class: "atomic", Reason: "lock and manifest", Verification: "clean install"}
		report := check(plan(big))
		want := []Advisory{{Branch: "c100", Kind: "size_exceeds", Value: 100, Limit: 100, Excepted: true}}
		if !reflect.DeepEqual(report.Advisories, want) {
			t.Errorf("advisories %+v", report.Advisories)
		}
	})

	// Declarations never reach readback: only the four edge fields match, and
	// an exception cannot qualify a missing or changed remote draft.
	t.Run("readback ignores declarations", func(t *testing.T) {
		big, snapshot := unit("main", base, "c100", c100), unit("main", base, "gen", gen)
		big.Exception = &Exception{Class: "atomic", Reason: "lock and manifest", Verification: "clean install"}
		snapshot.Generated = []Generated{{Path: "snap/out.json", Command: "npm run snapshots", Check: "rerun shows no diff"}}
		draft := func(n int, l PlanLayer) Draft {
			return Draft{Layer: l.Layer, Repository: "owner/app", HeadRepository: "owner/app", Number: n, State: "open", Draft: true}
		}
		p := plan(big, snapshot)
		local := check(p)
		p.Observed = []Draft{draft(1, big), draft(2, snapshot)}
		matched, err := CheckStack(r.dir, p)
		if err != nil || matched.State != "matched_readback" {
			t.Fatalf("state %q: %v", matched.State, err)
		}
		if !reflect.DeepEqual(matched.Sizes, local.Sizes) || !reflect.DeepEqual(matched.Advisories, local.Advisories) {
			t.Errorf("readback changed the summary: %+v %+v", matched.Sizes, matched.Advisories)
		}
		stale := draft(1, big)
		stale.Head = c99
		for name, observed := range map[string][]Draft{"missing draft": {draft(2, snapshot)}, "changed head": {stale, draft(2, snapshot)}} {
			p.Observed = observed
			if _, err := CheckStack(r.dir, p); err == nil {
				t.Errorf("%s: excepted layer qualified an unmatched readback", name)
			}
		}
	})

	t.Run("no advisories is an empty list", func(t *testing.T) {
		report := check(plan(unit("main", base, "c49", c49)))
		if report.Advisories == nil || len(report.Advisories) != 0 {
			t.Errorf("advisories %#v", report.Advisories)
		}
	})
}

func TestStackRejectsInvalidSizeDeclarations(t *testing.T) {
	r, base := newSizeRepo(t)
	head := r.commit(base, "x", 2, true, "snap/out.json", "pnpm-lock.yaml", "composer.lock")
	good := Generated{Path: "snap/out.json", Command: "make snapshots", Check: "parity test"}
	exception := Exception{Class: "mechanical", Reason: "codemod", Verification: "rerun codemod"}
	cases := map[string]func(*PlanLayer){
		"generated outside diff":   func(l *PlanLayer) { l.Generated = []Generated{{Path: "README.md", Command: "c", Check: "k"}} },
		"generated unknown path":   func(l *PlanLayer) { l.Generated = []Generated{{Path: "missing.json", Command: "c", Check: "k"}} },
		"duplicate generated":      func(l *PlanLayer) { l.Generated = []Generated{good, good} },
		"generated lockfile":       func(l *PlanLayer) { l.Generated = []Generated{{Path: "pnpm-lock.yaml", Command: "c", Check: "k"}} },
		"generated composer lock":  func(l *PlanLayer) { l.Generated = []Generated{{Path: "composer.lock", Command: "c", Check: "k"}} },
		"empty command":            func(l *PlanLayer) { l.Generated = []Generated{{Path: good.Path, Command: " ", Check: "k"}} },
		"empty check":              func(l *PlanLayer) { l.Generated = []Generated{{Path: good.Path, Command: "c"}} },
		"unknown exception class":  func(l *PlanLayer) { e := exception; e.Class = "large"; l.Exception = &e },
		"empty exception reason":   func(l *PlanLayer) { e := exception; e.Reason = ""; l.Exception = &e },
		"empty exception evidence": func(l *PlanLayer) { e := exception; e.Verification = "\t"; l.Exception = &e },
	}
	valid := unit("main", base, "x", head)
	valid.Generated, valid.Exception = []Generated{good}, &exception
	if _, err := CheckStack(r.dir, StackPlan{Repository: "owner/app", Base: "main", BaseSHA: base, Layers: []PlanLayer{valid}}); err != nil {
		t.Fatalf("valid declarations rejected: %v", err)
	}
	// A deleted output is part of the diff and may be declared.
	deleted := unit("main", base, "x", head)
	deleted.Generated = []Generated{{Path: "old.txt", Command: "make snapshots", Check: "parity test"}}
	report, err := CheckStack(r.dir, StackPlan{Repository: "owner/app", Base: "main", BaseSHA: base, Layers: []PlanLayer{deleted}})
	if err != nil || report.Sizes["x"].Counted != 5 || !reflect.DeepEqual(report.Sizes["x"].Generated, []string{"old.txt"}) {
		t.Fatalf("deleted generated path: %+v %v", report.Sizes["x"], err)
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			l := unit("main", base, "x", head)
			mutate(&l)
			if _, err := CheckStack(r.dir, StackPlan{Repository: "owner/app", Base: "main", BaseSHA: base, Layers: []PlanLayer{l}}); err == nil {
				t.Fatal("accepted invalid declaration")
			}
		})
	}
}
