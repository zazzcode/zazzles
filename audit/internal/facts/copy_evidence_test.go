package facts

import (
	"encoding/json"
	"strings"
	"testing"
)

// A copy that was not assessed has no advisories. Its saved entry says so with an empty list, because the readers of the
// saved results refuse a null there, and the whole plan is lost.
func TestCopyEvidenceHasLists(t *testing.T) {
	saved, err := json.Marshal((&coordinatedSearch{}).copyEvidence(Copy{Name: "zz-x", Reason: "scope_conflict"}, nil, "", "scope_conflict"))
	if err != nil || strings.Contains(string(saved), "null") {
		t.Errorf("%s, %v", saved, err)
	}
}
