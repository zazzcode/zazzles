package analysispacks

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A dangerous call in a function that the project does not call is judged in every family.
func TestFunctionEntryFamilies(t *testing.T) {
	for _, f := range Families() {
		if len(f.Entries) > 0 && !contains(f.entryIDs(), "entry.function") {
			t.Errorf("%s does not read function entries", f.Name)
		}
	}
	for name, use := range map[string]analysis.CandidateUse{"sql": selectionUse(), "nosql": nosqlSelectionUse()} {
		use.EntryKind, use.EntryFacts, use.InputFacts = analysis.FunctionEntryKind, nil, nil
		s, err := Select(use)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		found := false
		for _, c := range s.Components {
			found = found || c.ID == "entry.function"
		}
		if !found {
			t.Errorf("%s: the selection does not name the kind of entry", name)
		}
	}
}

// Each family says whether an answer that nobody outside sets the values can close its
// records, and no row names a family that does not exist.
func TestEveryFamilyHasAnOriginRow(t *testing.T) {
	names := map[string]bool{}
	for _, f := range Families() {
		names[f.Name] = true
		if _, ok := harmNeedsOutsideValues[f.Name]; !ok {
			t.Errorf("%s has no row in harmNeedsOutsideValues", f.Name)
		}
	}
	for name := range harmNeedsOutsideValues {
		if !names[name] {
			t.Errorf("harmNeedsOutsideValues names %s, which is no family", name)
		}
	}
	for kind, want := range map[string]bool{
		"sql_query_candidate": true, "command_execution_candidate": true, "xss_candidate": true, analysis.PollutionKind: true,
		analysis.ExposureKind: false, analysis.AuthorizationKind: false, analysis.PasswordHashKind: false, analysis.RecoveryDeliveryKind: false,
		analysis.AccountEnumerationKind: false, analysis.ConfigurationKind: false, "log_sink_candidate": false, "no_such_kind": false,
	} {
		if HarmNeedsOutsideValues(kind) != want {
			t.Errorf("%s: %v, want %v", kind, !want, want)
		}
	}
}
