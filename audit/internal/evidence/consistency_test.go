package evidence

import (
	"os"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

func npmPolicy(string) facts.VersionPolicy {
	return facts.VersionPolicy{NPM: true, Match: npm.MatchRange, Valid: model.IsVersion, Stable: model.IsStableVersion,
		Compare: model.CompareVersions, ChangeSize: model.VersionChange}
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../testdata/evidence/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestEvidenceGraphConsistency(t *testing.T) {
	locks := [][]byte{readFixture(t, "graph/npm/package-lock.json"), readFixture(t, "graph/pnpm/pnpm-lock.yaml")}
	graphs := make([]facts.Graph, 2)
	var err error
	if graphs[0], err = npm.CopyGraph(locks[0], []string{"."}); err != nil {
		t.Fatal(err)
	}
	if graphs[1], err = pnpm.CopyGraph(locks[1], []string{"."}); err != nil {
		t.Fatal(err)
	}
	pnpmProject := npmProject("audited", "")
	pnpmProject.Dir, pnpmProject.Ecosystem, pnpmProject.Tool = "p", "pnpm", model.Tool{Name: "pnpm", Version: "11.25.0"}
	in := runInput([]model.Project{npmProject("audited", ""), pnpmProject})
	in.Graph = func(i int) *facts.Graph { return &graphs[i] }
	in.RawLock = func(i int) ([]byte, error) { return locks[i], nil }
	in.Overrides = func(i int) ([]string, bool) { return [][]string{{"ov"}, nil}[i], true }
	in.Policy = npmPolicy
	e, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	var inconsistent []string
	for _, edge := range e.Graph.InconsistentEdges {
		inconsistent = append(inconsistent, strings.Join([]string{edge.Project, edge.From, edge.Name, edge.Range, deref(edge.ResolvedVersion), edge.Reason}, " "))
	}
	want := []string{
		". package.json low ^2.0.0 1.0.0 range_unsatisfied",
		". package.json missing ^1.0.0 <nil> declared_not_locked",
		"p package.json plow ^2.0.0 1.0.0 range_unsatisfied",
		"p package.json pmiss ^1.0.0 <nil> declared_not_locked",
	}
	if strings.Join(inconsistent, "\n") != strings.Join(want, "\n") {
		t.Errorf("inconsistent edges:\n%s\nwant:\n%s", strings.Join(inconsistent, "\n"), strings.Join(want, "\n"))
	}
	for _, tc := range []struct {
		class string
		count int
	}{
		{"override", 2}, {"alias_spec", 1}, {"local_spec", 2}, {"vcs_or_tarball_spec", 1}, {"bundled", 1}, {"excluded", 1}, {"unparseable_range", 1},
	} {
		if got := e.Graph.UncheckedEdges[tc.class]; got != tc.count {
			t.Errorf("unchecked %s = %d, want %d", tc.class, got, tc.count)
		}
	}
	if len(e.Graph.UncheckedEdges) != 7 {
		t.Errorf("unchecked classes %v, want the closed seven", e.Graph.UncheckedEdges)
	}
	gaps := map[string]int{"unresolved_dependency": 2, "unavailable_range": 1, "missing_snapshot": 1}
	if len(e.Graph.Gaps) != len(gaps) {
		t.Errorf("gaps %v, want %v", e.Graph.Gaps, gaps)
	}
	for reason, n := range gaps {
		if e.Graph.Gaps[reason] != n {
			t.Errorf("gaps %v, want %v", e.Graph.Gaps, gaps)
		}
	}
	checkNeeds(t, e, false)
	if strings.Contains(strings.Join(e.Limits, " "), "legacy_bundle") {
		t.Errorf("limits %v", e.Limits)
	}

	// npm keys an override on the package an alias names: an override of real covers the alias
	// al: npm:real@^1.0.0 (unchanged by Audit 06's Yarn rule, which keys on the declared name).
	t.Run("override of an alias target", func(t *testing.T) {
		in := in
		in.Overrides = func(i int) ([]string, bool) { return [][]string{{"ov", "real"}, nil}[i], true }
		e, err := Build(in)
		if err != nil {
			t.Fatal(err)
		}
		if e.Graph.UncheckedEdges["alias_spec"] != 0 || e.Graph.UncheckedEdges["override"] != 3 {
			t.Errorf("unchecked %v", e.Graph.UncheckedEdges)
		}
	})
	t.Run("uncaptured declarations", func(t *testing.T) {
		in := in
		in.Overrides = func(int) ([]string, bool) { return nil, false }
		e, err := Build(in)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(e.Limits, " "), "legacy_bundle:copy_declarations") {
			t.Errorf("limits %v lack legacy_bundle:copy_declarations", e.Limits)
		}
		// The pnpm lock still names its own override.
		if e.Graph.UncheckedEdges["override"] != 1 {
			t.Errorf("unchecked %v", e.Graph.UncheckedEdges)
		}
	})

	t.Run("an excluded lock adds the deployment context need", func(t *testing.T) {
		e.Exposure.ExcludedLocks = []ExcludedLock{{Owner: ".", Member: "m"}}
		e.Needs = needs(e.Exposure.ExcludedLocks)
		checkNeeds(t, e, true)
	})
}

func checkNeeds(t *testing.T, e Evidence, deployment bool) {
	t.Helper()
	want := []string{"graph_validation", "hosted_checks", "installation", "installed_inventory", "tests"}
	if deployment {
		want = append([]string{"deployment_context"}, want...)
	}
	var got []string
	for _, n := range e.Needs {
		got = append(got, n.Need)
		if n.Status != "not_observed_by_audit" || n.Owner != "framework" || n.Reason == "" {
			t.Errorf("need %+v", n)
		}
		if n.Need == "graph_validation" && !strings.Contains(n.Reason, "lock_only") {
			t.Errorf("graph_validation reason %q does not name the lock-only counts", n.Reason)
		}
	}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("needs %v, want %v", got, want)
	}
}

// A Yarn project is a Node project of another manager: its lock is checked from the copy graph's
// own ranges, a resolution is an override, its gaps are counted, and the affected-copy unit names
// Yarn only when the bundle has a Yarn project.
func TestEvidenceYarn(t *testing.T) {
	lock := readFixture(t, "../yarn/berry-protocols/yarn.lock")
	declarations := yarnlock.Declarations{Members: []yarnlock.Member{{Dir: ".", Name: "berry-protocols",
		Dependencies: map[string]string{"debug": "4.3.4", "minimist": yarnlock.RangeDigest("minimist", "patch:minimist@npm%3A1.2.5#./patches/minimist.patch"),
			"my-ms": "npm:ms@2.0.0"}}}, Resolutions: map[string]string{"ms": "2.1.3"}, RegistryPublic: true}
	encoded, err := declarations.Encode()
	if err != nil {
		t.Fatal(err)
	}
	graph, err := yarn.CopyGraph(lock, encoded)
	if err != nil {
		t.Fatal(err)
	}
	p := npmProject("audited", "")
	p.Ecosystem, p.Tool = model.EcosystemYarn, model.Tool{Name: "osv-scanner", Version: "2.7.1"}
	in := runInput([]model.Project{p})
	in.Graph = func(int) *facts.Graph { return &graph }
	in.RawLock = func(int) ([]byte, error) { return lock, nil }
	in.Overrides = func(int) ([]string, bool) { return []string{"ms"}, true }
	in.Policy = npmPolicy
	e, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	// debug's ms edge is bound by the resolution; the alias my-ms: npm:ms@2.0.0 is not, because
	// Yarn matches a resolution by the declared name.
	if len(e.Graph.InconsistentEdges) != 0 || e.Graph.UncheckedEdges["override"] != 1 || e.Graph.UncheckedEdges["alias_spec"] != 1 {
		t.Errorf("graph %+v", e.Graph)
	}
	if e.Graph.Gaps["missing_snapshot"] != 0 {
		t.Errorf("gaps %v", e.Graph.Gaps)
	}
	if e.Exposure.Units[0].Unit != unitCopies || !strings.HasSuffix(e.Exposure.Units[0].Definition, "(npm, pnpm, yarn)") {
		t.Errorf("units %+v", e.Exposure.Units)
	}
	if u := units([]model.Project{npmProject("audited", "")}); u[0].Definition != copiesDefinition || !strings.HasSuffix(u[0].Definition, "(npm, pnpm)") {
		t.Errorf("an npm bundle's unit changed: %+v", u)
	}
}
