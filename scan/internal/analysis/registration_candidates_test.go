package analysis

import (
	"slices"
	"testing"
)

// TestRegistrationCandidatesSelection is 06c.7: a selection keeps the candidates and only
// the entries of the selection on them, their own function entries included; a set left empty, or equal to a set before it, goes.
// The languages' candidates are joined in source order, and the functions asked are counted
// once for each definition.
func TestRegistrationCandidatesSelection(t *testing.T) {
	at := func(file string, start int) Location {
		return Location{Span: Span{File: file, StartLine: start, EndLine: start, StartByte: start * 10, EndByte: start*10 + 5}}
	}
	path := func(p string) *string { return &p }
	r := &AnalysisReport{}
	r.AddRegistered(&RegisteredFunctions{Candidates: []RegistrationCandidate{
		{SiteKind: RegistrationSiteValue, Site: at("b.py", 3), Definition: at("h.py", 1), SameObject: []string{"e1", "e2"}, FunctionEntries: []string{"f1", "e3"},
			Sets: []EntrySet{
				{By: EntrySetObject, Kind: "http", EntryIDs: []string{"e1", "e2"}},
				{By: EntrySetFolder, Path: path("b"), Kind: "function", EntryIDs: []string{"f1"}},
				{By: EntrySetFolder, Path: path("."), Kind: "http", EntryIDs: []string{"e1", "e2", "e3"}},
			}},
	}})
	r.AddRegistered(&RegisteredFunctions{Candidates: []RegistrationCandidate{
		{SiteKind: RegistrationSiteValue, Site: at("a.js", 7), Definition: at("h.js", 1)},
		{SiteKind: RegistrationSiteValue, Site: at("a.js", 9), Definition: at("h.js", 1)},
	}})
	g := r.Registered
	if got := []string{g.Candidates[0].Site.File, g.Candidates[1].Site.File, g.Candidates[2].Site.File}; !slices.Equal(got, []string{"a.js", "a.js", "b.py"}) {
		t.Fatalf("order %v", got)
	}
	if n := g.CandidateFunctions(); n != 2 {
		t.Errorf("%d functions, want 2", n)
	}
	g.selectRegistered(map[string]bool{"e1": true, "e3": true}, func(string) bool { return false })
	if len(g.Candidates) != 3 {
		t.Fatalf("%d candidates after the selection, want 3", len(g.Candidates))
	}
	c := g.Candidates[2]
	if !slices.Equal(c.SameObject, []string{"e1"}) {
		t.Errorf("same object %v", c.SameObject)
	}
	if !slices.Equal(c.FunctionEntries, []string{"e3"}) {
		t.Errorf("function entries %v, want the one of the selection", c.FunctionEntries)
	}
	if len(c.Sets) != 2 || !slices.Equal(c.Sets[0].EntryIDs, []string{"e1"}) || !slices.Equal(c.Sets[1].EntryIDs, []string{"e1", "e3"}) {
		t.Errorf("sets %+v", c.Sets)
	}
	g.selectRegistered(map[string]bool{"e1": true}, func(string) bool { return false })
	if c := g.Candidates[2]; len(c.Sets) != 1 || c.Sets[0].By != EntrySetObject {
		t.Errorf("an equal folder set stays: %+v", c.Sets)
	}
}
