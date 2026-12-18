package analysis

import (
	"slices"
	"strings"
	"testing"
)

// TestApplicationsAndSelection assigns entries to the deepest application
// root, and narrows rosters and group members to a selection: a group left
// with fewer than two members keeps its kind and loses its list.
func TestApplicationsAndSelection(t *testing.T) {
	entry := func(id, file string) EntryPoint {
		return EntryPoint{ID: id, Location: Evidence{Span: Span{File: file, StartLine: 1, EndLine: 1}}}
	}
	r := &AnalysisReport{Entries: []EntryPoint{entry("e1", "src/A.php"), entry("e2", "blog/src/B.php"), entry("e3", "blog/src/C.php"), entry("e4", "blogs/D.php")}}
	root, blog := r.AddApplication("."), r.AddApplication("blog")
	if r.AddApplication("blog") != blog || len(r.Applications) != 2 || ApplicationID("blog") != blog || blog[:7] != "app:v1:" {
		t.Fatal("application rows are not one per root")
	}
	r.AssignApplications()
	members := map[string][]string{}
	for _, a := range r.Applications {
		members[a.ID] = a.EntryIDs
	}
	if !slices.Equal(members[root], []string{"e1", "e4"}) || !slices.Equal(members[blog], []string{"e2", "e3"}) {
		t.Fatalf("members %v", members)
	}
	if !slices.IsSortedFunc(r.Applications, func(a, b Application) int { return strings.Compare(a.ID, b.ID) }) {
		t.Fatal("rows not sorted by ID")
	}
	r.Uses = []CandidateUse{{ID: "u1", EntryID: "e2", SettingScope: &SettingScope{Kind: SettingGroup, Qualifier: "/admin", EntryIDs: []string{"e2", "e3"}}}}
	r.selectApplications(map[string]bool{"e2": true})
	if s := r.Uses[0].SettingScope; s.Kind != SettingGroup || s.Qualifier != "/admin" || s.EntryIDs != nil {
		t.Fatalf("group after selection: %+v", s)
	}
	for _, a := range r.Applications {
		if a.ID == blog && !slices.Equal(a.EntryIDs, []string{"e2"}) || a.ID == root && len(a.EntryIDs) != 0 || a.EntryIDs == nil {
			t.Fatalf("roster after selection: %+v", a)
		}
	}
	for _, bad := range []string{"", "/abs", "../up", "a/../b", "a/", "a\nb"} {
		if ValidApplicationRoot(bad) {
			t.Fatalf("root %q accepted", bad)
		}
	}
}
