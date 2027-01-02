package intake

import (
	"encoding/json"
	"testing"
)

// Audit's plan has one source, `audit query plan`. A second list of steps in the output of inspect and coverage would
// let the Agent work in another order than the owner's page shows.
func TestNoPlanInTheOutput(t *testing.T) {
	for _, fixture := range []string{"python-eol-plan", "node-ordering"} {
		saved, id := agentIntakeBundle(t, "agent-intake", fixture)
		evidence := saved.recommendations(id, true)
		if evidence.Plan == nil || len(evidence.Plan.Actions) == 0 {
			t.Fatalf("%s: intake reads no plan, so this case shows nothing", fixture)
		}
		data, err := json.Marshal(evidence)
		if err != nil {
			t.Fatal(err)
		}
		var printed map[string]json.RawMessage
		if err := json.Unmarshal(data, &printed); err != nil {
			t.Fatal(err)
		}
		if plan, ok := printed["plan"]; ok {
			t.Errorf("%s: the output has a plan of its own: %.80s", fixture, plan)
		}
		for _, field := range []string{"status", "recovery", "runtime", "recommendations", "lifecycle"} {
			if _, ok := printed[field]; !ok {
				t.Errorf("%s: the output lost %q", fixture, field)
			}
		}
	}
}
