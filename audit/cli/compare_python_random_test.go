package cli

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/compare"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// This file checks the comparison of Python projects against an oracle that computes on its own
// what each Python installs. The oracle knows the states; the comparison only sees saved bundles.

type testPython struct{ minor, patch int }

func (p testPython) String() string { return fmt.Sprintf("3.%d.%d", p.minor, p.patch) }

// testMarker is a marker and its meaning on Linux.
type testMarker struct {
	text  string
	holds func(testPython) bool
}

type testPin struct {
	version        string
	marker         testMarker
	spaces, extras bool
}

func (p testPin) line() string {
	name, equals := "requests", "=="
	if p.extras {
		name += "[socks]"
	}
	if p.spaces {
		equals = " == "
	}
	if p.marker.text == "" {
		return name + equals + p.version + "\n"
	}
	return name + equals + p.version + "; " + p.marker.text + "\n"
}

// testState is one audited state: its requirements files, the Python of pip-audit and of the
// application, and whether runtime evidence measured the latter.
type testState struct {
	files             [][]testPin
	tool, application testPython
	lineOnly          bool // pip-audit's Python is known as 3.11 only
	measured          bool
	silent            bool // the report names no advisory
}

func (s testState) String() string {
	out := fmt.Sprintf("tool=%s lineOnly=%v application=%s measured=%v silent=%v", s.tool, s.lineOnly, s.application, s.measured, s.silent)
	for _, file := range s.files {
		out += " |"
		for _, pin := range file {
			out += " " + strings.TrimSpace(pin.line()) + " //"
		}
	}
	return out
}

func installedOn(python testPython, files ...[]testPin) map[string]bool {
	out := map[string]bool{}
	for _, file := range files {
		for _, pin := range file {
			if pin.marker.holds(python) {
				out[pin.version] = true
			}
		}
	}
	return out
}

func isAffected(version string) bool { return version == "2.32.2" || version == "2.32.3" }

// installable reports whether pip accepts each file on both Pythons.
func (s testState) installable() bool {
	return !slices.ContainsFunc(s.files, func(file []testPin) bool {
		return len(installedOn(s.tool, file)) > 1 || len(installedOn(s.application, file)) > 1
	})
}

func (s testState) side(t *testing.T, name string) *compare.Side {
	markers := &model.PythonMarkers{Version: s.tool.String(), Platform: "linux", Machine: "x86_64"}
	if s.lineOnly {
		markers.Version = fmt.Sprintf("3.%d", s.tool.minor)
	}
	if s.measured {
		markers.Measured = s.application.String()
	}
	b, sum := bundle{Raw: map[string][]byte{}}, strings.Repeat("b", 64)
	run := projectRun{Project: model.Project{Dir: ".", Ecosystem: "python", Status: "audited", Workspaces: []string{"."}, Markers: markers,
		Tool: model.Tool{Name: "pip-audit", Version: "2.9.0"}}}
	for i, file := range s.files {
		text, exit, dependencies := "", 0, []any{}
		for _, pin := range file {
			text += pin.line()
		}
		for version := range installedOn(s.tool, file) {
			found := []any{}
			if isAffected(version) && !s.silent {
				exit = 1
				found = append(found, map[string]any{"id": "PYSEC-2026-1872", "fix_versions": []string{"2.32.4"}, "aliases": []string{"CVE-2024-47081"}})
			}
			dependencies = append(dependencies, map[string]any{"name": "requests", "version": version, "vulns": found})
		}
		report, err := json.Marshal(map[string]any{"dependencies": dependencies, "fixes": []string{}})
		if err != nil {
			t.Fatal(err)
		}
		source := []string{"requirements.txt", "extra.txt"}[i]
		b.Raw[source], b.Raw[source+".json"] = []byte(text), report
		run.Python = append(run.Python, pythonRun{Source: source, Scope: "prod", Snapshot: &model.Input{Path: source},
			Pass: &passRun{Exit: exit, Input: model.Input{Path: source + ".json", SHA256: sum}}})
	}
	b.Manifest.Scope, b.Manifest.Projects = "all", []projectRun{run}
	libraries, _, _, _, err := b.pythonLibraries(run)
	if err != nil {
		t.Fatal(err)
	}
	p := run.Project
	p.Libraries = libraries
	project := sideProject(p, compare.Evidence{Path: "findings.json", SHA256: sum}, &run)
	readGraph(b, 0, p, "all", &project)
	side := &compare.Side{Provenance: compare.ProvenanceManifest, Scope: "all", Evaluator: 13, RunSHA256: compare.Sum([]byte(name)),
		Projects: []compare.Project{project}, Evidence: []compare.Evidence{{Path: "x", SHA256: compare.Sum([]byte(name))}},
		Capture: &compare.Capture{Schema: compare.ContextSchema, Kind: "capture", Observed: compare.Observed{InputsStable: true},
			Declared: compare.Context{Lineage: "l", BaselineRevision: "r", ProjectRoots: []string{"."}}}}
	side.ID = compare.SideID(side.Provenance, side.RunSHA256, side.Evidence)
	return side
}

func compareStates(t *testing.T, before, after *compare.Side) *compare.Delta {
	pair, err := compare.Bind(before, after, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	delta, err := compare.Compare(pair)
	if err != nil {
		t.Fatal(err)
	}
	return delta
}

// wrongClaim says why a cleared or new row is wrong for these two states, or "".
func wrongClaim(before, after testState, row *compare.Row, chain bool) string {
	wasApplication, wasTool := installedOn(before.application, before.files...), installedOn(before.tool, before.files...)
	isApplication, isTool := installedOn(after.application, after.files...), installedOn(after.tool, after.files...)
	if row.Outcome == compare.OutcomeNew {
		for version := range wasApplication {
			if isAffected(version) && !wasTool[version] {
				return "new, but the baseline installed an affected version that was not audited"
			}
		}
		return ""
	}
	if row.Outcome != compare.OutcomeCleared {
		return ""
	}
	text := func(files [][]testPin) string { return testState{files: files}.String() }
	if text(before.files) == text(after.files) {
		return "cleared, but no file changed"
	}
	for version := range isApplication {
		if isAffected(version) {
			return "cleared, but the application installs an affected version"
		}
		if !isTool[version] {
			return "cleared, but the installed version was not audited"
		}
	}
	for version := range isTool {
		if isAffected(version) {
			return "cleared, but pip-audit's Python installs an affected version"
		}
	}
	for _, pin := range slices.Concat(after.files...) {
		if !chain && isAffected(pin.version) && pin.marker.holds(before.application) && !pin.marker.holds(after.application) {
			return "cleared, but only a marker drops an affected pin"
		}
	}
	return ""
}

func randomMarker(r *rand.Rand) testMarker {
	holds := func(operator string, difference int) bool {
		switch operator {
		case "<":
			return difference < 0
		case "<=":
			return difference <= 0
		case ">":
			return difference > 0
		case ">=":
			return difference >= 0
		case "==":
			return difference == 0
		}
		return difference != 0
	}
	atom := func() testMarker {
		operator := []string{"<", "<=", ">", ">=", "==", "!="}[r.Intn(6)]
		minor, patch := 9+r.Intn(6), r.Intn(5)
		switch r.Intn(10) {
		case 0:
			return testMarker{"sys_platform == 'win32'", func(testPython) bool { return false }}
		case 1:
			return testMarker{"sys_platform != 'win32'", func(testPython) bool { return true }}
		case 2:
			return testMarker{"platform_system == 'Windows'", func(testPython) bool { return false }} // not known to Audit
		case 3, 4:
			return testMarker{fmt.Sprintf("python_full_version %s '3.%d.%d'", operator, minor, patch), func(p testPython) bool {
				if p.minor != minor {
					return holds(operator, p.minor-minor)
				}
				return holds(operator, p.patch-patch)
			}}
		}
		return testMarker{fmt.Sprintf("python_version %s '3.%d'", operator, minor), func(p testPython) bool { return holds(operator, p.minor-minor) }}
	}
	switch r.Intn(5) {
	case 0, 1:
		return testMarker{"", func(testPython) bool { return true }}
	case 2:
		a, b := atom(), atom()
		if r.Intn(2) == 0 {
			return testMarker{a.text + " and " + b.text, func(p testPython) bool { return a.holds(p) && b.holds(p) }}
		}
		return testMarker{a.text + " or " + b.text, func(p testPython) bool { return a.holds(p) || b.holds(p) }}
	}
	return atom()
}

// TestComparePythonForms holds the pairs that once gave a false clear and that need two files or
// two versions. None may clear, alone or without the evidence.
func TestComparePythonForms(t *testing.T) {
	parallel(t)
	always := testMarker{"", func(testPython) bool { return true }}
	below := func(minor int) testMarker {
		return testMarker{fmt.Sprintf("python_version < '3.%d'", minor), func(p testPython) bool { return p.minor < minor }}
	}
	from12 := testMarker{"python_version >= '3.12'", func(p testPython) bool { return p.minor >= 12 }}
	windowsOrOld := testMarker{"platform_system == 'Windows' or python_version < '3.10'", func(p testPython) bool { return p.minor < 10 }}
	only12 := testMarker{"python_version == '3.12'", func(p testPython) bool { return p.minor == 12 }}
	py9, py11, py12, py13 := testPython{9, 2}, testPython{11, 4}, testPython{12, 1}, testPython{13, 1}
	pin := func(version string, marker testMarker) testPin { return testPin{version: version, marker: marker} }
	written := func(p testPin, spaces, extras bool) testPin { p.spaces, p.extras = spaces, extras; return p }
	for _, tc := range []struct {
		name          string
		before, after testState
	}{
		{"extras, one version per Python", testState{files: [][]testPin{{written(pin("2.32.3", always), false, true)}}, tool: py11, application: py13, measured: true},
			testState{files: [][]testPin{{written(pin("2.32.4", below(12)), false, true), written(pin("2.32.3", from12), false, true)}}, tool: py11, application: py13, measured: true}},
		{"spaces, one version per Python", testState{files: [][]testPin{{written(pin("2.32.3", always), true, false)}}, tool: py11, application: py13, measured: true},
			testState{files: [][]testPin{{written(pin("2.32.4", below(12)), true, false), written(pin("2.32.3", from12), true, false)}}, tool: py11, application: py13, measured: true}},
		{"a second file with a marker that Audit cannot read", testState{files: [][]testPin{{pin("2.32.5", always)}, {pin("2.32.2", windowsOrOld)}}, tool: py9, application: py13, measured: true},
			testState{files: [][]testPin{{pin("2.32.5", always)}, {pin("2.32.3", windowsOrOld)}}, tool: py9, application: py13, measured: true}},
		{"a second file only for the audit tool", testState{files: [][]testPin{{pin("2.32.5", always)}, {pin("2.32.2", below(12))}}, tool: py11, application: py13, measured: true},
			testState{files: [][]testPin{{pin("2.32.5", always)}, {pin("2.32.3", below(12))}}, tool: py11, application: py13, measured: true}},
		{"extras in a second file, without evidence", testState{files: [][]testPin{{pin("2.32.5", always)}, {written(pin("2.32.2", always), false, true)}}, tool: py13, application: py13},
			testState{files: [][]testPin{{pin("2.32.5", always)}, {written(pin("2.32.3", always), false, true)}}, tool: py13, application: py13}},
		{"a Python known by its line only, without evidence", testState{files: [][]testPin{{pin("2.32.5", always)}, {pin("2.32.2", always)}}, tool: py12, application: py12, lineOnly: true},
			testState{files: [][]testPin{{pin("2.32.5", always)}, {pin("2.32.2", only12)}}, tool: py12, application: py12, lineOnly: true, silent: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := compareStates(t, tc.before.side(t, "before"), tc.after.side(t, "after")).Rows
			rows = slices.DeleteFunc(slices.Clone(rows), func(r *compare.Row) bool { return r.Kind != compare.KindAdvisory })
			if len(rows) == 0 || slices.ContainsFunc(rows, func(r *compare.Row) bool { return r.Outcome == compare.OutcomeCleared }) {
				t.Errorf("rows %+v", rows)
			}
		})
	}
}

// TestCompareRandomPython compares random pairs of states, each alone and through an intermediate
// state with the new Pythons and the old files. No row may claim more than the states allow, and a
// plain pin that moves to a fixed version under one pip-audit stays cleared. A longer run:
// ZAZZLES_RANDOM_PAIRS=300000 ZAZZLES_RANDOM_SEED=7.
func TestCompareRandomPython(t *testing.T) {
	parallel(t)
	number := func(name string, otherwise int) int {
		if n, err := strconv.Atoi(os.Getenv(name)); err == nil {
			return n
		}
		return otherwise
	}
	r := rand.New(rand.NewSource(int64(number("ZAZZLES_RANDOM_SEED", 1))))
	python := func() testPython { return testPython{9 + r.Intn(6), r.Intn(5)} }
	version := func() string { return []string{"2.32.2", "2.32.3", "2.32.4", "2.32.5"}[r.Intn(4)] }
	count, plain, wrong := map[string]int{}, 0, 0
	for pairs := number("ZAZZLES_RANDOM_PAIRS", 6000); pairs > 0; {
		before := testState{tool: python(), application: python(), lineOnly: r.Intn(4) == 0, measured: r.Intn(4) != 0}
		for range 1 + r.Intn(2) {
			var file []testPin
			for range r.Intn(3) {
				file = append(file, testPin{version(), randomMarker(r), r.Intn(6) == 0, r.Intn(8) == 0})
			}
			before.files = append(before.files, file)
		}
		after := before
		after.silent = r.Intn(8) == 0
		if r.Intn(3) != 0 {
			after.files = nil
			for _, file := range before.files {
				var changed []testPin
				for _, pin := range file {
					switch r.Intn(6) {
					case 0:
						pin.version = version()
					case 1:
						pin.marker = randomMarker(r)
					case 2:
						pin.version, pin.marker = version(), randomMarker(r)
					case 3:
						if r.Intn(3) == 0 {
							continue
						}
					}
					changed = append(changed, pin)
				}
				after.files = append(after.files, changed)
			}
		}
		if r.Intn(20) == 0 {
			always := testMarker{"", func(testPython) bool { return true }}
			before.files = [][]testPin{{{"2.32.3", always, false, false}}}
			after.files = [][]testPin{{{"2.32.4", always, false, false}}}
		}
		if r.Intn(2) == 0 {
			after.application = python()
		}
		if r.Intn(2) == 0 {
			after.tool = python()
		}
		after.measured = before.measured != (r.Intn(5) == 0)
		for _, s := range []*testState{&before, &after} {
			if !s.measured {
				s.application = s.tool
			}
		}
		if !before.installable() || !after.installable() {
			continue
		}
		pairs--
		b, a := before.side(t, "before"), after.side(t, "after")
		pair := compareStates(t, b, a)
		deltas := []*compare.Delta{pair}
		middle := after
		middle.files, middle.silent = before.files, false
		if middle.installable() {
			m := middle.side(t, "middle")
			whole, err := compare.Bind(b, a, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			chain, err := compare.CompareChain(whole, compareStates(t, b, m), compareStates(t, m, a))
			if err != nil {
				t.Fatal(err)
			}
			deltas = append(deltas, chain)
		}
		outcomes := ""
		for i, delta := range deltas {
			for _, row := range delta.Rows {
				if row.Kind != compare.KindAdvisory {
					continue
				}
				count[row.Outcome]++
				if i == 0 {
					outcomes += row.Outcome
				}
				if why := wrongClaim(before, after, row, i == 1); why != "" {
					if wrong++; wrong <= 5 {
						t.Errorf("%s (chain %v)\n  before %s\n  after  %s\n  %s %v", why, i == 1, before, after, row.MatchBasis, row.Reasons)
					}
				}
			}
		}
		if len(before.files) == 1 && len(before.files[0]) == 1 && len(after.files[0]) == 1 && before.tool == after.tool && !after.silent {
			from, to := before.files[0][0], after.files[0][0]
			isPlain := func(p testPin) bool { return p.marker.text == "" && !p.spaces && !p.extras }
			if isPlain(from) && isPlain(to) && isAffected(from.version) && !isAffected(to.version) {
				if plain++; outcomes != compare.OutcomeCleared {
					t.Errorf("a plain pin to a fixed version is %q\n  before %s\n  after  %s", outcomes, before, after)
				}
			}
		}
	}
	t.Logf("rows %v, plain fixes %d, wrong %d", count, plain, wrong)
	if count[compare.OutcomeCleared] < 100 || plain < 10 {
		t.Errorf("the states cover too little: %v, plain fixes %d", count, plain)
	}
}
