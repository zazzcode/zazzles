package codescan

import (
	"slices"
	"strings"
	"testing"
)

func TestCoverageEmptyJavaScriptBaseRunner(t *testing.T) {
	tests := []struct {
		name, language, directory string
		edit                      func(full, scoped *capture)
		changed                   bool
		evaluatorDrift            bool
	}{
		{name: "Python registration selection", language: "python"},
		{name: "PHP registration selection", language: "php"},
		{name: "Python registration under JS-named directory", language: "python", directory: "assets.js"},
		{name: "PHP registration under JS-named directory", language: "php", directory: "assets.js"},
		{name: "JS-named missing probe", edit: func(full, scoped *capture) {
			for _, c := range []*capture{full, scoped} {
				t := c.manifest.Target
				t.Inputs = append(t.Inputs, inputObservation{Path: "assets.js", State: "missing", Reason: nonempty("input_missing")})
			}
		}},
		{name: "JS read in full run", changed: true, edit: func(full, _ *capture) {
			addCoverageRunnerInput(full, "assets.js")
		}},
		{name: "missing probe does not prove listed file bytes", changed: true, edit: func(full, _ *capture) {
			t := full.manifest.Target
			t.RootChildren = append(t.RootChildren, directoryChild{"assets.js", "file"})
			t.Inputs = append(t.Inputs, inputObservation{Path: "assets.js", State: "missing", Reason: nonempty("input_missing")})
		}},
		{name: "TS read in scoped run", changed: true, edit: func(_, scoped *capture) {
			addCoverageRunnerInput(scoped, "browser.TSX")
		}},
		{name: "fully read but runner-excluded JS", changed: true, edit: func(_, scoped *capture) {
			addCoverageRunnerInput(scoped, "browser.vue")
			m := scoped.manifest
			i := m.Target.Inputs[len(m.Target.Inputs)-1]
			m.Target.Inputs = slices.Insert(m.Target.Inputs, len(m.Target.Inputs)-1, inputObservation{
				Path: i.Path, State: "excluded", Reason: nonempty("runner_not_selected"), Roles: []string{"runner"},
			})
			m.Scope.Applied.Exclusions = []Exclusion{{Path: &i.Path, Stage: "runner", Reason: "runner_not_selected"}}
		}},
		{name: "listed JS without bytes", changed: true, edit: func(full, _ *capture) {
			full.manifest.Target.RootChildren = append(full.manifest.Target.RootChildren, directoryChild{"browser.mjs", "file"})
		}},
		{name: "browser entry without JS path", changed: true, edit: func(full, _ *capture) {
			full.report.Entries[0].Kind = "browser"
		}},
		{name: "unsupported coverage", changed: true, edit: func(full, _ *capture) {
			full.manifest.Coverage.Events = append(full.manifest.Coverage.Events, coverageEvent{Surface: "go", State: "unsupported"})
		}},
		{name: "non-clean target", changed: true, edit: func(full, _ *capture) {
			full.manifest.Target.Worktree = "unknown"
		}},
		{name: "unavailable root listing", changed: true, edit: func(_, scoped *capture) {
			scoped.manifest.Target.RootChildren = nil
		}},
		{name: "unavailable Git pin", changed: true, edit: func(full, _ *capture) {
			full.manifest.Target.Tree = nil
		}},
		{name: "unobserved selected file", changed: true, edit: func(_, scoped *capture) {
			scoped.manifest.Target.Inputs = nil
		}},
		{name: "redacted value", changed: true, edit: func(_, scoped *capture) {
			scoped.manifest.Limits = append(scoped.manifest.Limits, "scope_value_redacted")
		}},
		{name: "no registration selection", changed: true, edit: func(_, scoped *capture) {
			scoped.manifest.Scope.Applied.Entry = nil
		}},
		{name: "unmatched registration selection", changed: true, edit: func(_, scoped *capture) {
			scoped.report.SelectedScope.File = "other.py"
		}},
		{name: "another runner changed", changed: true, edit: func(full, _ *capture) {
			full.manifest.Scope.Applied.Runners = []string{"javascript", "php", "python"}
		}},
		{name: "other language read", changed: true, edit: func(full, _ *capture) {
			addCoverageRunnerInput(full, "unselected.php")
		}},
		{name: "narrower full side", changed: true, edit: func(full, _ *capture) {
			full.manifest.Scope.Applied.Route = nonempty("/two")
		}},
		{name: "scanner changed", changed: true, evaluatorDrift: true, edit: func(full, _ *capture) {
			full.manifest.Producer.Binary = nonempty(strings.Repeat("b", 64))
		}},
		{name: "independent judge policy changed", evaluatorDrift: true, edit: func(full, _ *capture) {
			full.manifest.Judgment.Model = nonempty("other-model")
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			language := tc.language
			if language == "" {
				language = "python"
			}
			full, scoped := coverageRunnerFixture(language, false, tc.directory), coverageRunnerFixture(language, true, tc.directory)
			if tc.edit != nil {
				tc.edit(&full, &scoped)
			}
			for _, pair := range [][2]capture{{full, scoped}, {scoped, full}} {
				c := coverageComparison{
					before: comparisonCoverageSide{capture: pair[0]}, after: comparisonCoverageSide{capture: pair[1]},
				}
				c.comparePolicies()
				if c.policy.runners != tc.changed || slices.Contains(c.holds, Hold{Subject: "runners", Reason: "runner_scope_changed"}) != tc.changed {
					t.Errorf("runners %v to %v: want change %t, holds %v", pair[0].manifest.Scope.Applied.Runners, pair[1].manifest.Scope.Applied.Runners, tc.changed, c.holds)
				}
				if c.evaluatorChanged != tc.evaluatorDrift || !slices.Contains(c.holds, Hold{Subject: "scope", Reason: "scope_targeted"}) {
					t.Errorf("evaluator change %t, holds %v", c.evaluatorChanged, c.holds)
				}
			}
		})
	}
}

func coverageRunnerFixture(language string, scoped bool, directory string) capture {
	file := "app.py"
	if language == "php" {
		file = "app.php"
	}
	pin := nonempty(strings.Repeat("a", 40))
	state := targetState{Worktree: "clean", Revision: pin, Tree: pin, ObjectFormat: nonempty("sha1")}
	scope := &scanScope{Applied: AppliedScope{Runners: []string{"javascript", language}}}
	m := &manifest{
		Profile: "coverage", Target: &target{targetState: state, Before: state, After: state},
		Scope: scope, Coverage: &scanCoverage{Events: []coverageEvent{{Surface: "http", State: "context_observed"}}},
		Judgment: &scanJudgment{},
	}
	m.Judgment.Stop.State = "disabled"
	c := capture{manifest: m}
	addCoverageRunnerInput(&c, file)
	if directory != "" {
		t := m.Target
		t.Inputs = slices.Insert(t.Inputs, 0, inputObservation{Path: directory, State: "read", Children: t.RootChildren})
		t.RootChildren = []directoryChild{{directory, "directory"}}
		file = directory + "/" + file
		t.Inputs[1].Path = file
	}
	c.report.Entries = []entry{{Kind: "http", Location: evidence{Span: span{File: file}}}}
	if scoped {
		scope.Applied.Runners = []string{language}
		scope.Applied.Entry, scope.Requested.Entry = &file, &file
		scope.Applied.Route, scope.Requested.Route = nonempty("/one"), nonempty("/one")
		m.Limits = []string{"entry_inventory_unrecorded"}
		c.report.SelectedRoute = "/one"
		c.report.SelectedScope = &struct {
			File  string `json:"registration_file"`
			Route string `json:"route"`
			Kind  string `json:"kind"`
			ID    string `json:"id"`
		}{File: file, Route: "/one"}
	}
	return c
}

func addCoverageRunnerInput(c *capture, file string) {
	t := c.manifest.Target
	size := int64(10)
	digest := nonempty(strings.Repeat("c", 64))
	t.RootChildren = append(t.RootChildren, directoryChild{file, "file"})
	t.Inputs = append(t.Inputs, inputObservation{Path: file, State: "read", Digest: digest, Size: &size})
	slices.SortFunc(t.RootChildren, func(a, b directoryChild) int { return strings.Compare(a.Name, b.Name) })
}
