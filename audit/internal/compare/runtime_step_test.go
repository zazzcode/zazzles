package compare

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// chainOf computes the whole stack of three sides with its two steps.
func chainOf(t *testing.T, before, parent, after *Side) *Delta {
	t.Helper()
	delta := func(b, a *Side) *Delta {
		pair, err := Bind(b, a, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		d, err := Compare(pair)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	first, second := delta(before, parent), delta(parent, after)
	pair, err := Bind(before, after, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	d, err := CompareChain(pair, first, second)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// decided is each advisory row's outcome and basis for a package, and its reasons.
func decided(d *Delta, subject string) (rows []string, reasons []string) {
	for _, r := range d.Rows {
		if r.Kind == KindAdvisory && r.Subject == subject {
			rows = append(rows, r.Outcome+" "+r.MatchBasis)
			reasons = append(reasons, r.Reasons...)
		}
	}
	return rows, reasons
}

// TestCompareChainRuntimeStep: a first step that changes only the runtime lets the whole stack
// take the clear of the second step; every other difference in it leaves the row undecided.
func TestCompareChainRuntimeStep(t *testing.T) {
	const undecided = "inconclusive replacement"
	old, current := &model.PythonMarkers{Version: "3.8", Platform: "linux", Machine: "x86_64"}, &model.PythonMarkers{Version: "3.13", Platform: "linux", Machine: "x86_64"}
	const pins, fixed = "requests==2.32.3\nflask==3.1.3\n", "requests==2.32.4\nflask==3.1.3\n"
	vulnerable := func(pins string, m *model.PythonMarkers) Project {
		return pythonProject(pins, m, rec("requests", "2.32.3", reqAdvisory()))
	}
	other := Advisory{IDs: []string{"PYSEC-2026-9"}, FixVersions: []string{"9.0"}, Source: "pip-audit"}
	type sides struct{ before, parent, after *Side }
	for _, tc := range []struct {
		name   string
		edit   func(*sides)
		want   string
		reason string
	}{
		{"runtime only, then the fix", func(*sides) {}, "cleared replacement+runtime_steps+before_predicate", ReasonSuccessorOutsideBeforePredicate},
		{"one frozen feed", func(s *sides) { freeze(s.before, s.parent, s.after) }, "cleared replacement+runtime_steps+frozen_source", ""},
		{"the middle state is live and the others frozen", func(s *sides) { freeze(s.before, s.after) },
			"cleared replacement+runtime_steps+before_predicate", ReasonSuccessorOutsideBeforePredicate},
		{"no capture at all", func(s *sides) { s.before.Capture, s.parent.Capture, s.after.Capture = nil, nil, nil }, undecided, ReasonFirstStepIncomplete},
		{"inputs changed during the first two captures", func(s *sides) {
			s.before.Capture.Observed.InputsStable, s.parent.Capture.Observed.InputsStable = false, false
		}, undecided, ReasonFirstStepIncomplete},
		{"inputs changed during the last capture", func(s *sides) { s.after.Capture.Observed.InputsStable = false }, undecided, ReasonSecondStepNotCleared},
		{"another version of the package in the middle", func(s *sides) {
			s.parent.Projects[0] = pythonProject("requests==2.32.2\nflask==3.1.3\n", current, rec("requests", "2.32.2", reqAdvisory()))
		}, undecided, ReasonFirstStepPackages},
		{"another version of another package in the middle", func(s *sides) {
			s.parent.Projects[0] = vulnerable("requests==2.32.3\nflask==3.1.2\n", current)
		}, undecided, ReasonFirstStepPackages},
		{"the advisory is missing in the middle", func(s *sides) { s.parent.Projects[0] = pythonProject(pins, current) }, undecided, ReasonFirstStepAdvisories},
		{"another advisory instead of this one in the middle", func(s *sides) {
			s.parent.Projects[0] = pythonProject(pins, current, rec("requests", "2.32.3", other))
		}, undecided, ReasonFirstStepAdvisories},
		{"another advisory in the middle", func(s *sides) {
			s.parent.Projects[0].Records = append(s.parent.Projects[0].Records, rec("flask", "3.1.3", other))
		}, undecided, ReasonFirstStepAdvisories},
		{"another dependency scope in the middle", func(s *sides) {
			s.parent.Projects[0] = pythonProject(pins, current, Record{Name: "requests", Version: "2.32.3", Scope: "dev", Advisories: []Advisory{reqAdvisory()}})
		}, undecided, ReasonFirstStepScope},
		{"another audit scope in the middle", func(s *sides) { s.parent.Scope = "prod" }, undecided, ReasonFirstStepScope},
		{"another detector version in the middle", func(s *sides) { s.parent.Projects[0].ToolVersion = "2.9.1" }, undecided, ReasonFirstStepDetector},
		{"another detector in the middle", func(s *sides) { s.parent.Projects[0].Tool = "osv-scanner" }, undecided, ReasonFirstStepDetector},
		{"another pass in the middle", func(s *sides) {
			s.parent.Projects[0].Passes = append(s.parent.Projects[0].Passes, Pass{Scope: "dev:requirements-dev.txt"})
		}, undecided, ReasonFirstStepScope},
		{"another scope of another package in the middle", func(s *sides) {
			for location, n := range s.parent.Projects[0].Graph.Nodes {
				if n.Name == "flask" {
					n.Scope = "dev"
					s.parent.Projects[0].Graph.Nodes[location] = n
				}
			}
		}, undecided, ReasonFirstStepScope},
		{"the new runtime excludes a locked package", func(s *sides) {
			for location, n := range s.parent.Projects[0].Graph.Nodes {
				if n.Name == "flask" {
					n.ExcludedBy = "captured-python-marker"
					s.parent.Projects[0].Graph.Nodes[location] = n
				}
			}
		}, undecided, ReasonFirstStepScope},
		{"the new runtime drops a pin", func(s *sides) {
			const marked = pins + "tomli==2.0.1; python_version < '3.11'\n"
			exact := func(version string) *model.PythonMarkers {
				return &model.PythonMarkers{Version: version, Platform: "linux", Machine: "x86_64"}
			}
			s.before.Projects[0], s.parent.Projects[0] = vulnerable(marked, exact("3.8.20")), vulnerable(marked, exact("3.13.1"))
			s.after.Projects[0] = pythonProject(fixed, exact("3.13.1"))
		}, undecided, ReasonFirstStepPackages},
		{"a pin the baseline cannot place", func(s *sides) {
			s.before.Projects[0] = vulnerable(pins+"uvicorn[standard]==0.30.0\n", old)
		}, undecided, ReasonFirstStepIncomplete},
		{"a pin the middle state cannot place", func(s *sides) {
			s.parent.Projects[0] = vulnerable(pins+"uvicorn[standard]==0.30.0\n", current)
		}, undecided, ReasonFirstStepIncomplete},
		{"no runtime in the middle", func(s *sides) { s.parent.Projects[0].Runtime = "" }, undecided, ReasonFirstStepIncomplete},
		{"an unknown Python version in the baseline", func(s *sides) {
			s.before.Projects[0] = vulnerable(pins, &model.PythonMarkers{Version: "unknown", Platform: "linux", Machine: "x86_64"})
		}, undecided, ReasonFirstStepIncomplete},
		{"an unknown Python version from the middle on", func(s *sides) {
			unknown := &model.PythonMarkers{Version: "unknown", Platform: "linux", Machine: "x86_64"}
			s.parent.Projects[0], s.after.Projects[0] = vulnerable(pins, unknown), pythonProject(fixed, unknown)
		}, undecided, ReasonFirstStepIncomplete},
		{"a failed pass in the middle", func(s *sides) { s.parent.Projects[0].Passes[0].Reason = "timeout" }, undecided, ReasonFirstStepIncomplete},
		{"no capture in the middle", func(s *sides) { s.parent.Capture = nil }, undecided, ReasonFirstStepIncomplete},
		{"another lineage in the middle", func(s *sides) { s.parent.Capture.Declared.Lineage = "other" }, undecided, ReasonFirstStepIncomplete},
		{"no runtime in the baseline", func(s *sides) { s.before.Projects[0].Runtime = "" }, undecided, ReasonFirstStepIncomplete},
		{"the project is missing in the middle", func(s *sides) {
			s.parent.Projects, s.parent.Capture.Declared.ProjectRoots = nil, nil
		}, undecided, ReasonFirstStepIncomplete},
		{"the second step changes the runtime too", func(s *sides) {
			s.after.Projects[0] = pythonProject(fixed, &model.PythonMarkers{Version: "3.14", Platform: "linux", Machine: "x86_64"})
		}, undecided, ReasonSecondStepNotCleared},
		{"the new version is below the fix", func(s *sides) {
			s.after.Projects[0] = pythonProject("requests==2.32.3.1\nflask==3.1.3\n", current)
		}, undecided, ReasonSecondStepNotCleared},
		{"the baseline's range holds the new version", func(s *sides) {
			later := reqAdvisory()
			later.FixVersions = []string{"2.33.0"}
			s.before.Projects[0] = pythonProject(pins, old, rec("requests", "2.32.3", later))
		}, undecided, ReasonPredicateContradictsDetector},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := sides{sideOf("a", vulnerable(pins, old)), sideOf("b", vulnerable(pins, current)), sideOf("c", pythonProject(fixed, current))}
			bound(s.before, s.parent)
			bound(s.parent, s.after)
			tc.edit(&s)
			rows, reasons := decided(chainOf(t, s.before, s.parent, s.after), "requests")
			if !slices.Equal(rows, []string{tc.want}) || tc.reason != "" && !slices.Contains(reasons, tc.reason) {
				t.Errorf("rows %v %v, want %s with %s", rows, reasons, tc.want, tc.reason)
			}
			if tc.want == undecided && tc.reason != ReasonPredicateContradictsDetector && !slices.Contains(reasons, ReasonEnvironmentChanged) {
				t.Errorf("reasons %v do not name the changed runtime", reasons)
			}
		})
	}
}

// TestCompareChainRuntimeStepProjects: each project is decided on its own first and second step.
func TestCompareChainRuntimeStepProjects(t *testing.T) {
	old, current := &model.PythonMarkers{Version: "3.8", Platform: "linux", Machine: "x86_64"}, &model.PythonMarkers{Version: "3.13", Platform: "linux", Machine: "x86_64"}
	in := func(dir string, p Project) Project {
		p.Dir = dir
		return p
	}
	vulnerable := func(other string, m *model.PythonMarkers, a Advisory) Project {
		return pythonProject("requests==2.32.3\nflask=="+other+"\n", m, rec("requests", "2.32.3", a))
	}
	later := reqAdvisory()
	later.FixVersions = []string{"2.33.0"}
	for _, tc := range []struct {
		name   string
		b      Project
		reason string
	}{
		{"packages changed in one project's first step", vulnerable("3.1.2", current, reqAdvisory()), ReasonFirstStepPackages},
		{"one project's second step does not clear", vulnerable("3.1.3", current, later), ReasonSecondStepNotCleared},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixed := pythonProject("requests==2.32.4\nflask==3.1.3\n", current)
			before := sideOf("a", in("a", vulnerable("3.1.3", old, reqAdvisory())), in("b", vulnerable("3.1.3", old, reqAdvisory())))
			parent := sideOf("b", in("a", vulnerable("3.1.3", current, reqAdvisory())), in("b", tc.b))
			after := sideOf("c", in("a", fixed), in("b", fixed))
			bound(before, parent)
			bound(parent, after)
			for _, s := range []*Side{before, parent, after} {
				s.Capture.Declared.ProjectRoots = []string{"a", "b"}
			}
			got := map[string]string{}
			for _, r := range chainOf(t, before, parent, after).Rows {
				if r.Kind == KindAdvisory {
					got[r.Project.Dir] = r.Outcome
					if r.Project.Dir == "b" && !slices.Contains(r.Reasons, tc.reason) {
						t.Errorf("reasons %v, want %s", r.Reasons, tc.reason)
					}
				}
			}
			if got["a"] != OutcomeCleared || got["b"] != OutcomeInconclusive {
				t.Errorf("outcomes %v, want a cleared and b inconclusive", got)
			}
		})
	}
}

// TestCompareChainRuntimeStepUnits: a clear of another version, advisory or successor in the second
// step decides nothing.
func TestCompareChainRuntimeStepUnits(t *testing.T) {
	old, current := &model.PythonMarkers{Version: "3.8", Platform: "linux", Machine: "x86_64"}, &model.PythonMarkers{Version: "3.13", Platform: "linux", Machine: "x86_64"}
	const two = "requests==2.31.0\nrequests==2.32.3\n"
	chain := func(t *testing.T, pins, fixed string, baseline, middle []Record) (rows, reasons []string) {
		before, parent, after := sideOf("a", pythonProject(pins, old, baseline...)), sideOf("b", pythonProject(pins, current, middle...)), sideOf("c", pythonProject(fixed, current))
		bound(before, parent)
		bound(parent, after)
		return decided(chainOf(t, before, parent, after), "requests")
	}
	t.Run("another version", func(t *testing.T) {
		wide, lines := reqAdvisory(), reqAdvisory()
		wide.FixVersions, wide.Affected = nil, "<2.31.5"
		lines.FixVersions = []string{"2.31.5", "2.32.4"}
		both := func(a Advisory) []Record { return []Record{rec("requests", "2.31.0", a), rec("requests", "2.32.3", a)} }
		rows, reasons := chain(t, two, "requests==2.31.5\n", both(wide), both(lines))
		slices.Sort(rows)
		if want := []string{"cleared replacement+runtime_steps+before_predicate", "inconclusive replacement"}; !slices.Equal(rows, want) || !slices.Contains(reasons, ReasonSecondStepNotCleared) {
			t.Errorf("rows %v %v, want %v", rows, reasons, want)
		}
	})
	t.Run("another advisory", func(t *testing.T) {
		other, later := reqAdvisory(), reqAdvisory()
		other.IDs, other.FixVersions = []string{"GHSA-2222-2222-2222"}, []string{"2.32.4"}
		later.FixVersions = []string{"2.33.0"}
		rows, reasons := chain(t, "requests==2.32.3\n", "requests==2.32.4\n",
			[]Record{rec("requests", "2.32.3", reqAdvisory(), other)}, []Record{rec("requests", "2.32.3", later, other)})
		slices.Sort(rows)
		if want := []string{"cleared replacement+runtime_steps+before_predicate", "inconclusive replacement"}; !slices.Equal(rows, want) || !slices.Contains(reasons, ReasonSecondStepNotCleared) {
			t.Errorf("rows %v %v, want %v", rows, reasons, want)
		}
	})
	t.Run("an advisory without one identity", func(t *testing.T) {
		merged := reqAdvisory()
		merged.IDs = []string{"GHSA-9999-9999-9999", "GHSA-1111-1111-1111"}
		records := []Record{rec("requests", "2.32.3", merged)}
		if rows, _ := chain(t, "requests==2.32.3\n", "requests==2.32.4\n", records, records); !slices.Equal(rows, []string{"inconclusive replacement"}) {
			t.Errorf("rows %v, want undecided", rows)
		}
	})
	t.Run("another successor", func(t *testing.T) {
		vulnerable := func(m *model.PythonMarkers) *Side {
			return sideOf(m.Version, pythonProject("requests==2.32.3\n", m, rec("requests", "2.32.3", reqAdvisory())))
		}
		before, parent := vulnerable(old), vulnerable(current)
		after, other := sideOf("c", pythonProject("requests==2.32.5\n", current)), sideOf("d", pythonProject("requests==2.32.4\n", current))
		bound(before, parent)
		bound(after, other)
		delta := func(b, a *Side) *Delta {
			pair, err := Bind(b, a, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			d, err := Compare(pair)
			if err != nil {
				t.Fatal(err)
			}
			return d
		}
		pair, err := Bind(before, after, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		d, err := CompareChain(pair, delta(before, parent), delta(parent, other))
		if err != nil {
			t.Fatal(err)
		}
		if rows, _ := decided(d, "requests"); !slices.Equal(rows, []string{"inconclusive replacement"}) {
			t.Errorf("rows %v, want undecided", rows)
		}
	})
}

// TestCompareChainRuntimeStepStrength: the clear is never stronger than the second step's. Here the
// changed state still reports the advisory on another record, so the live second step clears on the
// range both sides evidence, while the first and last states share a frozen feed.
func TestCompareChainRuntimeStepStrength(t *testing.T) {
	const pins = "requests==2.32.3\n"
	current := &model.PythonMarkers{Version: "3.13", Platform: "linux", Machine: "x86_64"}
	before := sideOf("a", pythonProject(pins, &model.PythonMarkers{Version: "3.8", Platform: "linux", Machine: "x86_64"}, rec("requests", "2.32.3", reqAdvisory())))
	parent := sideOf("b", pythonProject(pins, current, rec("requests", "2.32.3", reqAdvisory())))
	after := sideOf("c", pythonProject("requests==2.32.4\n", current, rec("requests", "2.31.0", reqAdvisory())))
	bound(before, parent)
	bound(parent, after)
	freeze(before, after)
	if rows, _ := decided(chainOf(t, before, parent, after), "requests"); !slices.Contains(rows, "cleared replacement+runtime_steps+common_predicate") {
		t.Errorf("rows %v, want the two-sided basis of the second step", rows)
	}
}

// TestCompareChainRuntimeStepComposer: a real composer.lock has requirements its graph cannot
// resolve, such as composer-runtime-api. They hide no package, so they do not stop the clear.
func TestCompareChainRuntimeStepComposer(t *testing.T) {
	advisory := Advisory{IDs: []string{"PKSA-aaaa-bbbb-cccc"}, Affected: ">=1.0.0,<1.2.0", Source: "composer"}
	project := func(php, version, other string, records ...Record) Project {
		p := composerProject(t, `{"require":{"php":">=8.1","acme/lib":"^1.0","acme/other":"^2.0"}}`,
			`{"packages":[{"name":"acme/lib","version":"`+version+`","require":{"composer-runtime-api":"^2.0"}},`+
				`{"name":"acme/other","version":"`+other+`"}],"packages-dev":[]}`, records...)
		p.Runtime = "php " + php
		return p
	}
	withoutGraph := func(p Project) Project {
		p.Graph, p.GraphReason = nil, "lockfile_graph_unavailable"
		return p
	}
	for _, tc := range []struct {
		name          string
		parent        Project
		want, because string
	}{
		{"runtime only, then the fix", project("8.4.0", "1.1.0", "2.0.0", rec("acme/lib", "1.1.0", advisory)),
			"cleared replacement+runtime_steps+before_predicate", ReasonSuccessorOutsideBeforePredicate},
		{"another version in the middle", project("8.4.0", "1.1.1", "2.0.0", rec("acme/lib", "1.1.1", advisory)),
			"inconclusive replacement", ReasonFirstStepPackages},
		{"another package in the middle", project("8.4.0", "1.1.0", "2.0.1", rec("acme/lib", "1.1.0", advisory)),
			"inconclusive replacement", ReasonFirstStepPackages},
		{"PHP disabled in the middle", project("disabled", "1.1.0", "2.0.0", rec("acme/lib", "1.1.0", advisory)),
			"inconclusive replacement", ReasonFirstStepIncomplete},
		{"no lock graph in the middle", withoutGraph(project("8.4.0", "1.1.0", "2.0.0", rec("acme/lib", "1.1.0", advisory))),
			"inconclusive replacement", ReasonFirstStepIncomplete},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := sideOf("a", project("8.1.0", "1.1.0", "2.0.0", rec("acme/lib", "1.1.0", advisory)))
			parent, after := sideOf("b", tc.parent), sideOf("c", project("8.4.0", "1.2.0", "2.0.0"))
			if first := newState(before, "before", &before.Projects[0], nil); first.complete {
				t.Fatal("the graph has no gap, so this test proves nothing")
			}
			bound(before, parent)
			bound(parent, after)
			rows, reasons := decided(chainOf(t, before, parent, after), "acme/lib")
			if !slices.Equal(rows, []string{tc.want}) || !slices.Contains(reasons, tc.because) {
				t.Errorf("rows %v %v, want %s with %s", rows, reasons, tc.want, tc.because)
			}
		})
	}
}

// TestCompareMeasuredPython: a row is cleared only when every pin of the package can be placed and
// holds alike on the audit tool's Python and the measured one. Otherwise the reason names why.
func TestCompareMeasuredPython(t *testing.T) {
	on := func(tool, measured string) *model.PythonMarkers {
		return &model.PythonMarkers{Version: tool, Platform: "linux", Machine: "x86_64", Measured: measured}
	}
	const legacy, modern = "; python_version < '3.10'", "; python_version >= '3.10'"
	const perPython = "requests==2.32.3" + legacy + "\nrequests==2.32.4" + modern + "\n"
	const vulnerable, fixed = "requests==2.32.3\n", "requests==2.32.4\n"
	old, current := on("3.14.0", "3.9.2"), on("3.14.0", "3.13.1")
	matched, older := on("3.13.1", "3.13.1"), on("3.9.2", "")
	for _, tc := range []struct {
		name, before, after string
		from, to            *model.PythonMarkers
		reasons             []string
	}{
		{"its own version clears", vulnerable, fixed, old, current, nil},
		{"the audit tool on 3.11, the application on 3.13", vulnerable, fixed, on("3.11.4", "3.13.1"), on("3.11.4", "3.13.1"), nil},
		{"a marker true on both", "requests==2.32.3; python_version >= '3.8'\n", "requests==2.32.4; python_version >= '3.8'\n", old, current, nil},
		{"measured in the changed state only", vulnerable, fixed, on("3.14.0", ""), current, nil},
		{"really removed", "requests==2.32.3\nflask==3.1.3\n", "flask==3.1.3\n", old, current, nil},
		{"a pin for one Python really removed", "requests==2.32.3" + legacy + "\n", "flask==3.1.3\n", old, current, nil},
		{"a new marker that no Python here satisfies", vulnerable, "requests==2.32.3; sys_platform == 'win32'\n", old, current, nil},
		{"both Pythons are the same", "requests==2.32.3" + modern + "\n", "requests==2.32.4" + modern + "\n", matched, matched, nil},

		{"the tool ran on another Python", vulnerable, fixed, on("3.9", "3.9.2"), current, []string{ReasonEnvironmentChanged}},
		{"one version per Python, no file changed", perPython, perPython, old, current, []string{ReasonEnvironmentChanged, ReasonAuditPythonDiffers}},
		{"the new pin is for the new Python only", vulnerable, "requests==2.32.4" + modern + "\n", old, current, []string{ReasonEnvironmentChanged}},
		{"the old pin was for the old Python only", "requests==2.32.3" + legacy + "\n", fixed, old, current, []string{ReasonEnvironmentChanged, ReasonAuditPythonDiffers}},

		{"only the marker drops it", "requests==2.32.3" + legacy + "\n", "requests==2.32.3" + legacy + "\n", old, current, []string{ReasonPinDroppedByMarker}},
		{"only the marker drops it, written with a space", "requests==2.32.3" + legacy + "\n", "requests == 2.32.3" + legacy + "\n", old, current, []string{ReasonPinDroppedByMarker}},
		{"only the marker drops it, without a measured Python", "requests==2.32.3" + legacy + "\n", "requests==2.32.3" + legacy + "\n", older, on("3.13.1", ""), []string{ReasonPinDroppedByMarker}},
		{"only the audit tool moved, no file changed", "requests==2.32.3" + legacy + "\n", "requests==2.32.3" + legacy + "\n", on("3.9.2", "3.13.1"), matched, []string{ReasonPinDroppedByMarker}},
		{"the audit tool moved, and a new marker drops it", vulnerable, "requests==2.32.3" + legacy + "\n", on("3.9.2", "3.13.1"), matched, []string{ReasonPinDroppedByMarker}},

		{"the audit tool left the new version out", vulnerable, "requests==2.32.4" + modern + "\n", on("3.9.2", "3.13.1"), on("3.9.2", "3.13.1"), []string{ReasonAuditPythonDiffers}},
		{"only the audit tool installs it", "requests==2.32.3" + legacy + "\n", "requests==2.32.4" + legacy + "\n", on("3.9.2", "3.13.1"), on("3.9.2", "3.13.1"), []string{ReasonAuditPythonDiffers}},
		{"another file pins a fixed version", "requests==2.32.5\nrequests==2.32.3" + legacy + "\n", "requests==2.32.5\nrequests==2.32.2" + legacy + "\n", on("3.9.2", "3.13.1"), on("3.9.2", "3.13.1"), []string{ReasonAuditPythonDiffers}},
		{"a marker that Audit cannot read", "requests==2.32.3; platform_system == 'Linux'\nrequests==2.32.5\n", "requests==2.32.4; platform_system == 'Linux'\nrequests==2.32.5\n", matched, matched, []string{ReasonAfterGraphIncomplete}},
		{"a second pin with extras", vulnerable, "requests==2.32.4\nrequests[socks]==2.32.3\n", matched, matched, []string{ReasonAfterGraphIncomplete}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := sideOf("measured-before", pythonProject(tc.before, tc.from, rec("requests", "2.32.3", reqAdvisory())))
			after := sideOf("measured-after", pythonProject(tc.after, tc.to))
			bound(before, after)
			res, want := run(t, before, after, nil), OutcomeCleared
			if tc.reasons != nil {
				want = OutcomeInconclusive
			}
			rows := rowsWith(res, KindAdvisory, "")
			if len(rows) != 1 || rows[0].Outcome != want || tc.reasons != nil && !slices.Equal(rows[0].Reasons, sortedUnique(tc.reasons)) {
				t.Fatalf("rows %v, want %s %s", advisoryRows(res, "requests"), want, tc.reasons)
			}
		})
	}
}
