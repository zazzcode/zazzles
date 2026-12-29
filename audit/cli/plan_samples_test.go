package cli

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

const (
	// planFixtures has three saved bundles without a record, and the bytes of the record of each.
	planFixtures = "../testdata/remediation-plan"
	// planBundlesEnv names a folder with the full saved bundles, which are not in the repository.
	planBundlesEnv = "AUDIT_PLAN_BUNDLES"
)

// planFixtureNames are the bundles whose bytes guard the algorithm. No test writes them.
var planFixtureNames = []string{"DVWA", "ThreatByte", "node-ordering"}

// samplePlan is what the record of a real bundle says of one project: what a project has today, why it has no plan, and the lockfile that
// each of its steps changes.
type samplePlan struct {
	dir, reason string
	affected    int
	of, lock    string
}

// checkSample holds the record of a bundle against the facts, and that validate proves it.
func checkSample(t *testing.T, env Env, out string, want []samplePlan) remediationplan.Record {
	t.Helper()
	if got := validatedPlan(t, env, out, 0); got != "" {
		t.Errorf("validate says %s", got)
	}
	r := savedPlan(t, out)
	if len(r.Projects) != len(want) {
		t.Fatalf("%d projects, want %d", len(r.Projects), len(want))
	}
	for _, w := range want {
		p := planOf(t, r, w.dir)
		got := samplePlan{p.Dir, noPlanReason(p), *p.Affected.Value, p.Affected.Of, w.lock}
		if got != w {
			t.Errorf("the project is %+v, want %+v", got, w)
		}
		if w.reason != "" {
			if len(p.Steps) != 0 || p.Shape != remediationplan.ShapeNone || p.NoPlan == nil || p.NoPlan.Look == "" {
				t.Errorf("%s has no plan because of %q, but its shape is %s, with %d steps: %+v", p.Dir, w.reason, p.Shape, len(p.Steps), p.NoPlan)
			}
			continue
		}
		if len(p.Steps) == 0 || p.Shape == remediationplan.ShapeNone {
			t.Errorf("%s has the shape %s and %d steps", p.Dir, p.Shape, len(p.Steps))
		}
		for _, s := range p.Steps {
			open := slices.ContainsFunc(s.Open, func(o remediationplan.Open) bool { return o.About == "installed_after.digest" && o.Look != "" })
			if s.InstalledAfter != (remediationplan.InstalledAfter{Form: remediationplan.InstalledLockfile, File: w.lock}) || !open {
				t.Errorf("%s, step %s: installed after it %+v, digest open %v; want %s", p.Dir, s.ID, s.InstalledAfter, open, w.lock)
			}
		}
	}
	return r
}

// replaysPlan holds that a replay of the raw evidence gives the bytes of the record.
func replaysPlan(t *testing.T, env Env, out string) {
	t.Helper()
	replay := filepath.Join(t.TempDir(), "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(out, planName)), get(t, filepath.Join(replay, planName))) {
		t.Error("the replay gives another record")
	}
}

// Two bundles of real projects: PHP with plan actions, and Python pins without an order.
func TestPlanOnRealBundles(t *testing.T) {
	parallel(t)
	for name, want := range map[string]samplePlan{
		"DVWA":       {"vulnerabilities/api", "", 1, remediationplan.OfPackages, "vulnerabilities/api/composer.lock"},
		"ThreatByte": {".", remediationplan.NoPlanPinsWithoutOrder, 4, remediationplan.OfPackages, ""},
	} {
		t.Run(name, func(t *testing.T) {
			env := replayEnv(t, lifecycleTime)
			out := copyBundle(t, filepath.Join(planFixtures, name))
			expect(t, 0, env, "report", "--out", out)
			p := checkSample(t, env, out, []samplePlan{want}).Projects[0]
			if name == "ThreatByte" && p.NoPlan.Look != "remediation.json, the groups of project ." {
				t.Errorf("the place to look is %q", p.NoPlan.Look)
			}
			replaysPlan(t, env, out)
		})
	}
}

// The full bundles of the samples, for who has them.
func TestPlanOnSavedBundles(t *testing.T) {
	root := os.Getenv(planBundlesEnv)
	if root == "" {
		t.Skip(planBundlesEnv + " is not set")
	}
	fakeTools(t)
	const copies, packages, pins = remediationplan.OfAffectedCopies, remediationplan.OfPackages, remediationplan.NoPlanPinsWithoutOrder
	for _, tc := range []struct {
		name string
		want []samplePlan
	}{
		{"juice-shop", []samplePlan{{".", "", 58, copies, "package-lock.json"}, {"frontend", "", 11, copies, "frontend/package-lock.json"}}},
		{"vuln-nextjs", []samplePlan{{".", "", 10, copies, "pnpm-lock.yaml"}}},
		{"capital", []samplePlan{{".", pins, 3, packages, ""}, {"frontend", "", 94, copies, "frontend/yarn.lock"}}},
		{"DVWA", []samplePlan{{"vulnerabilities/api", "", 1, packages, "vulnerabilities/api/composer.lock"}}},
		{"ThreatByte", []samplePlan{{".", pins, 4, packages, ""}}},
		{"Damn-Vulnerable-GraphQL-Application", []samplePlan{{".", pins, 13, packages, ""}}},
		{"vuln-symfony", []samplePlan{{".", "", 30, packages, "composer.lock"}}},
		{"vuln-yarn-berry", []samplePlan{{".", "", 7, copies, "yarn.lock"}}},
		{"vuln-yarn-classic", []samplePlan{{".", "", 6, copies, "yarn.lock"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := replayEnv(t, lifecycleTime)
			out := copyBundle(t, filepath.Join(root, tc.name))
			if got := expect(t, 0, env, "report", "--out", out); len(planLinesOf(got.stderr)) != 0 {
				t.Errorf("report says %q", got.stderr)
			}
			for _, p := range checkSample(t, env, out, tc.want).Projects {
				t.Logf("%s (%s): %d %s, shape %s, %d steps from %s, %d units, no plan because of %q", p.Dir, p.Ecosystem,
					*p.Affected.Value, p.Affected.Of, p.Shape, len(p.Steps), p.Source, len(p.Units), noPlanReason(p))
			}
			replaysPlan(t, env, out)
		})
	}
}

// One repository can count in two units: npm by installed copy, Python by package. The record
// has both projects and names the unit at every count.
func TestTwoUnitsInOneRecord(t *testing.T) {
	parallel(t)
	fakeTools(t)
	dir := t.TempDir()
	target, tools := filepath.Join(dir, "target"), filepath.Join(dir, "tools")
	manifest, lock := nodeRecommendationLock(true)
	put(t, filepath.Join(target, "web", "package.json"), []byte(manifest))
	put(t, filepath.Join(target, "web", "package-lock.json"), []byte(lock))
	native := filepath.Join(tools, "npm.json")
	put(t, native, []byte(nodeRecommendationNative(false)))
	copyTree(t, runtimeFixtureTarget(t, "python-eol-plan", nil), filepath.Join(target, "api"))
	osv := filepath.Join(tools, "osv.json")
	put(t, osv, get(t, filepath.Join(target, "api", "osv-python.json")))
	remove(t, target, "api/osv-python.json")

	env := lifecycleEnv()
	env.publicPyPIDefaults = func(string) bool { return true }
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	pypi := pythonFixtureRegistry(t, "python-eol-plan", nil)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "pypi.org" {
			return pypi(req)
		}
		return npmRecommendationResponse(req)
	})
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "ingest", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0",
		"--npm-all", "web="+native, "--npm-prod", "web="+native, "--osv-python", "api::uv.lock="+osv)
	r := savedPlan(t, out)
	if len(r.Projects) != 2 {
		t.Fatalf("%d projects", len(r.Projects))
	}
	locks := map[string]string{"web": "web/package-lock.json", "api": "api/uv.lock"}
	for dir, unit := range map[string]string{"web": remediationplan.OfAffectedCopies, "api": remediationplan.OfPackages} {
		p := planOf(t, r, dir)
		// Every path of the record starts at the root of the target, wherever the project stands.
		for _, s := range p.Steps {
			if s.InstalledAfter.File != locks[dir] {
				t.Errorf("%s, step %s names the lockfile %q, want %s", dir, s.ID, s.InstalledAfter.File, locks[dir])
			}
		}
		counts := []remediationplan.Count{p.Affected}
		for _, e := range p.Ends {
			counts = append(counts, e.Cleared)
		}
		for _, part := range p.Parts {
			counts = append(counts, part.Clears, part.ForcedClears)
		}
		for _, s := range p.Steps {
			counts = append(counts, s.Clears)
		}
		if len(p.Steps) == 0 || *p.Affected.Value == 0 {
			t.Errorf("%s has no plan, so its counts show nothing: %+v", dir, p.NoPlan)
		}
		for _, c := range counts {
			if c.Of != unit {
				t.Errorf("%s has a count of %q, want %s: %+v", dir, c.Of, unit, counts)
			}
		}
	}
	replaysPlan(t, env, out)
}

// sameAsAlgorithm compares the bytes of a record with those that are saved under its algorithm.
// With write it saves them for a number that has none yet. It never writes over a file.
func sameAsAlgorithm(expected string, algorithm int, name string, data []byte, write bool) error {
	file := filepath.Join(expected, strconv.Itoa(algorithm), name+".json")
	saved, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) && write {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		return os.WriteFile(file, data, 0o644)
	}
	if err != nil || !bytes.Equal(saved, data) {
		return fmt.Errorf("%s: the bytes changed: raise `algorithm`", filepath.ToSlash(file))
	}
	return nil
}

// The same saved evidence gives the same bytes for as long as the algorithm keeps its number.
// The three bundles are written by no test, so a difference comes from the code. A green result covers
// only evidence like theirs: two steps in all, without a forced version, a step that needs another
// one, a fork, or steps in two places. Any other change of a record's bytes raises the number too.
func TestPlanBytesChangeOnlyWithAlgorithm(t *testing.T) {
	parallel(t)
	expected := filepath.Join(planFixtures, "expected")
	var data []byte
	for _, name := range planFixtureNames {
		env := builtFrom(replayEnv(t, lifecycleTime), strings.Repeat("0", 40))
		out := copyBundle(t, filepath.Join(planFixtures, name))
		expect(t, 0, env, "report", "--out", out)
		data = get(t, filepath.Join(out, planName))
		if err := sameAsAlgorithm(expected, remediationplan.Algorithm, name, data, *update); err != nil {
			t.Error(err)
		}
	}

	t.Run("the guard", func(t *testing.T) {
		dir := t.TempDir()
		changed := append(slices.Clone(data[:len(data)-2]), ' ', '\n')
		const text = "the bytes changed: raise `algorithm`"
		fails := func(name string, err error) {
			t.Helper()
			if err == nil || !strings.HasSuffix(err.Error(), text) {
				t.Errorf("%s: %v, want %q", name, err, text)
			}
		}
		fails("no file for the number", sameAsAlgorithm(dir, 1, "a", data, false))
		if err := sameAsAlgorithm(dir, 1, "a", data, true); err != nil {
			t.Error(err)
		}
		if err := sameAsAlgorithm(dir, 1, "a", data, false); err != nil {
			t.Error(err)
		}
		fails("one byte", sameAsAlgorithm(dir, 1, "a", changed, false))
		fails("one byte, with -update", sameAsAlgorithm(dir, 1, "a", changed, true))
		if !bytes.Equal(get(t, filepath.Join(dir, "1", "a.json")), data) {
			t.Error("-update wrote over a file")
		}
		if err := sameAsAlgorithm(dir, 2, "a", changed, true); err != nil || !bytes.Equal(get(t, filepath.Join(dir, "2", "a.json")), changed) {
			t.Errorf("-update did not save the bytes of a new number: %v", err)
		}
	})
}

// personPath is a folder of a person in a file: of macOS, of Linux or of Windows, whose separator
// is written twice in JSON.
var personPath = regexp.MustCompile(`(?i)/Users/|/home/|[a-z]:[\\/]+(?:Users|Documents and Settings)[\\/]`)

// namesPerson finds the folder of a person in the bytes of a file, unpacked when it is compressed.
func namesPerson(name string, data []byte, home string) (string, error) {
	if strings.HasSuffix(name, ".gz") {
		r, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return "", err
		}
		if data, err = io.ReadAll(r); err != nil {
			return "", err
		}
	}
	if len(home) > 1 && bytes.Contains(data, []byte(home)) {
		return "the home folder of who runs the test", nil
	}
	return string(personPath.Find(data)), nil
}

// The fixtures are public. None of their files has a path of a person's computer.
func TestPlanFixturesNameNobody(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	files, packed := 0, 0
	err = filepath.WalkDir(planFixtures, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		files++
		if strings.HasSuffix(name, ".gz") {
			packed++
		}
		found, err := namesPerson(name, get(t, name), home)
		if found != "" {
			t.Errorf("%s has %s", name, found)
		}
		return err
	})
	if err != nil || files < 40 || packed != len(planFixtureNames) {
		t.Fatalf("read %d files, %d of them compressed: %v", files, packed, err)
	}

	var zipped bytes.Buffer
	w := gzip.NewWriter(&zipped)
	if _, err := w.Write([]byte("see /Users/somebody/file")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	for text, name := range map[string]string{"see /Users/somebody/file": "a.json", "/home/somebody": "a", `"C:\\Users\\somebody"`: "b.json",
		`d:\users\x`: "c", "C:/Users/x": "d", "/srv/who/x": "e", zipped.String(): "f.gz"} {
		if found, err := namesPerson(name, []byte(text), "/srv/who"); found == "" || err != nil {
			t.Errorf("%s: the path in %q was not found: %v", name, text, err)
		}
	}
	if found, err := namesPerson("a", []byte("users/home in [local path]"), "/"); found != "" || err != nil {
		t.Errorf("found %q: %v", found, err)
	}
}
