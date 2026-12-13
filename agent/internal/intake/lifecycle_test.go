package intake

import (
	"path/filepath"
	"slices"
	"testing"
)

// pythonEOLPlan loads the python-eol-plan bundle, which the Audit module writes from its own
// run, and returns the capture and its one project ID.
func pythonEOLPlan(t *testing.T) (*capture, string) {
	t.Helper()
	bundle, err := diagnosticBundle(filepath.Join("..", "..", "..", "audit", "testdata", "agent-intake", "python-eol-plan"))
	if err != nil {
		t.Fatal(err)
	}
	saved, err := loadCapture(bundle)
	if err != nil {
		t.Fatal(err)
	}
	for id := range saved.reports {
		return saved, id
	}
	t.Fatal("no project")
	return nil, ""
}

// TestIntakePythonProjectionLayers: intake keeps the plan's basis and prerequisite, puts the
// runtime-upgrade action first in the runtime layer, a current action in the independent layer
// and a projected action in the dependent layer, and leaves a fix the projection blocks out of
// the plan. A plan whose basis or
// prerequisite it cannot read holds every non-runtime action as dependent.
func TestIntakePythonProjectionLayers(t *testing.T) {
	saved, id := pythonEOLPlan(t)
	evidence := saved.recommendations(id, true)
	if evidence.Plan == nil || len(evidence.Plan.Actions) == 0 {
		t.Fatalf("no plan: %+v", evidence)
	}
	actions := evidence.Plan.Actions
	if first := actions[0]; first.Action != "runtime-upgrade" || first.Package != "python" || first.Target != "3.12.x" || first.Layer != "runtime" {
		t.Errorf("runtime action %+v", first)
	}
	web := slices.IndexFunc(actions, func(a recommendedAction) bool { return a.Package == "zz-web" })
	if web < 0 {
		t.Fatalf("zz-web not planned: %+v", actions)
	}
	if a := actions[web]; a.Target != "2.0.0" || a.Basis != "projected" || a.Prerequisite != "runtime-upgrade" || a.Layer != "dependent" {
		t.Errorf("zz-web action %+v", a)
	}
	// The fix eligible on the current environment stays independent between the runtime action
	// and the projected one: it is planned on the base revision, never stacked on the runtime.
	easy := slices.IndexFunc(actions, func(a recommendedAction) bool { return a.Package == "zz-easy" })
	if easy != 1 || web != 2 {
		t.Fatalf("plan order: runtime-upgrade, zz-easy, zz-web; got %+v", actions)
	}
	if a := actions[easy]; a.Target != "1.0.1" || a.Basis != "" || a.Prerequisite != "" || a.Layer != "independent" {
		t.Errorf("current action %+v", a)
	}
	if slices.ContainsFunc(actions, func(a recommendedAction) bool { return a.Package == "zz-tool" }) {
		t.Errorf("blocked zz-tool planned: %+v", actions)
	}
	if len(evidence.Plan.Excluded) == 0 || slices.Contains(evidence.Reasons, "plan_prerequisite_invalid") {
		t.Errorf("plan excluded %s, reasons %v", evidence.Plan.Excluded, evidence.Reasons)
	}

	for name, change := range map[string]func(*recommendedAction){
		"unknown basis":          func(a *recommendedAction) { a.Basis = "guessed" },
		"prerequisite no action": func(a *recommendedAction) { a.Prerequisite = "platform-upgrade" },
		"projected alone":        func(a *recommendedAction) { a.Prerequisite = "" },
	} {
		t.Run(name, func(t *testing.T) {
			saved, id := pythonEOLPlan(t)
			c := saved.assessments[id]
			plan := *c.Plan
			plan.Actions = slices.Clone(plan.Actions)
			independent := plan.Actions[web]
			independent.Basis, independent.Prerequisite = "", ""
			independent.Package = "zz-other"
			plan.Actions = append(plan.Actions, independent)
			change(&plan.Actions[web])
			c.Plan = &plan
			saved.assessments[id] = c
			evidence := saved.recommendations(id, true)
			if evidence.Status != "partial" || !slices.Contains(evidence.Reasons, "plan_prerequisite_invalid") {
				t.Errorf("status %s reasons %v", evidence.Status, evidence.Reasons)
			}
			for _, a := range evidence.Plan.Actions {
				want := "dependent"
				if a.Action == "runtime-upgrade" {
					want = "runtime"
				}
				if a.Layer != want {
					t.Errorf("%s %s: layer %q, want %q", a.Action, a.Package, a.Layer, want)
				}
			}
		})
	}
}
