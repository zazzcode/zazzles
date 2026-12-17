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
