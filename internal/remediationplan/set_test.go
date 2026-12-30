package remediationplan

import (
	"slices"
	"strings"
	"testing"
)

// What the record says of a set of versions has to agree with the plan beside which it stands.
func TestASetAgreesWithItsPlan(t *testing.T) {
	reason := &Note{Code: "c", Text: "t"}
	planned := Project{Steps: []Step{{ID: "a"}, {ID: "b"}}}
	without := Project{NoPlan: &Open{}}
	moves := []SetMove{{Step: "b"}, {Step: "a"}}
	for name, tc := range map[string]struct {
		p    Project
		set  *VersionSet
		want string
	}{
		"no search":                {planned, nil, ""},
		"found":                    {planned, &VersionSet{Line: "9", Moves: moves}, ""},
		"none":                     {without, &VersionSet{None: true, Reason: reason}, ""},
		"not known":                {without, &VersionSet{Reason: reason}, ""},
		"found without an order":   {without, &VersionSet{Line: "9"}, "one was found: true"},
		"a reason beside an order": {planned, &VersionSet{Line: "9", Moves: moves, Reason: reason}, "one was found: false"},
		"none without a reason":    {planned, &VersionSet{Line: "9", Moves: moves, None: true}, "no reason is named"},
		"for no runtime":           {planned, &VersionSet{Moves: moves}, "does not name the runtime"},
		"a step without a move":    {planned, &VersionSet{Line: "9", Moves: moves[:1]}, "it moves"},
		"a move without a step":    {planned, &VersionSet{Line: "9", Moves: append(slices.Clone(moves), SetMove{Step: "c"})}, "it moves"},
		"one move twice":           {planned, &VersionSet{Line: "9", Moves: []SetMove{{Step: "a"}, {Step: "a"}}}, "it moves"},
	} {
		if got := tc.p.setProblem(tc.set); (got == "") != (tc.want == "") || !strings.Contains(got, tc.want) {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}
