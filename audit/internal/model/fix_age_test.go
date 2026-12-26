package model

import (
	"strings"
	"testing"
)

// The target leaves seven of the advisories open that the young release clears. The text names five.
func TestTooNewRowsAreBounded(t *testing.T) {
	ids := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
	l := Library{Name: "g:a", Fix: Fix{Target: "1.1", Change: "patch", Unresolved: append([]string{"X"}, ids[1:]...), TooNew: []TooNew{{Target: "1.2`", Change: "minor", Published: "P", InstallableAt: "I", Clears: ids}}}}
	for _, id := range append(ids, "X") {
		l.Advisories = append(l.Advisories, Advisory{IDs: []string{id}})
	}
	const want = "`g:a 1.2'` was published `P` and can be installed from `I` (minor; clears 8 of 9 advisories; of these, the fix target `1.1` (patch) leaves open `B`, `C`, `D`, `E`, `F`, 2 more)"
	if got := TooNewRows(l); len(got) != 1 || got[0] != want {
		t.Errorf("got  %q\nwant %s", got, want)
	}
	l.Fix.AgeReason = ReleaseAgeUnknown
	if text := FixAgeText(l); !strings.HasPrefix(text, "Too new to install: ") || !strings.HasSuffix(text, unknownAge) {
		t.Error(text)
	}
	if l.Fix = (Fix{AgeReason: ReleaseAgeUnknown}); FixAgeText(l) != unknownWithoutTarget {
		t.Error(FixAgeText(l))
	}
	if l.Fix = (Fix{Target: "1.1"}); TooNewRows(l) != nil || FixAgeText(l) != "" {
		t.Error("a text about a target that is old enough")
	}
}
