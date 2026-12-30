package intake

import "testing"

// An action that Audit judged on a line of the runtime, without knowing today's version, names no upgrade.
// It is dependent, and the plan stays readable. A projected action without a reason does not.
func TestLayerOfAnActionWithoutAnUpgrade(t *testing.T) {
	for _, tc := range []struct {
		name   string
		action recommendedAction
		layer  string
		valid  bool
	}{
		{"judged on a line", recommendedAction{Action: "direct-upgrade", Basis: "runtime", PrerequisiteReason: "current_runtime_unknown"}, layerDependent, true},
		{"projected on a line", recommendedAction{Action: "range-refresh", Basis: "projected", PrerequisiteReason: "current_runtime_unknown"}, layerDependent, true},
		{"enough on every line", recommendedAction{Action: "direct-upgrade", Basis: "runtime"}, layerIndependent, true},
		{"projected without a reason", recommendedAction{Action: "range-refresh", Basis: "projected"}, layerDependent, false},
	} {
		plan, valid := layered(&recommendedPlan{Actions: []recommendedAction{tc.action}})
		if got := plan.Actions[0].Layer; got != tc.layer || valid != tc.valid {
			t.Errorf("%s: layer %q, valid %v", tc.name, got, valid)
		}
	}
}
