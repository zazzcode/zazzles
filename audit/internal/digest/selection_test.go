package digest

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

func TestMemberSelectionRows(t *testing.T) {
	project := model.Project{Dir: ".", Ecosystem: "pnpm"}
	members := []facts.MemberClosure{{Dir: "a", Closure: []string{"a"}}, {Dir: "b", Closure: []string{"b"}}}
	p := &facts.ProjectCopies{MemberClosures: members}
	candidates := &facts.ProjectCandidates{Runtime: &facts.RuntimeBaseline{Runtime: "node", Current: "20.0.0", Recommended: "24.x", Evaluated: "24.x"}}
	in := Input{Projects: []ProjectInput{{Policy: facts.VersionPolicy{Match: npm.MatchRange}}}, Packages: map[string]PackageFacts{
		"one": {Releases: map[string]ReleaseFacts{"2.0.0": {Engines: map[string]string{"node": ">=24"}}}},
	}}
	b := newProjectBuilder(in, 0, project, p, candidates, true)
	b.runtime = newRow(KindRuntime, "rt", "node")
	b.runtime.position = 1
	discard := newRow(KindDependency, "dep:outside", "outside")
	discard.position = 2
	early := newRow(KindDependency, "dep:one", "one")
	early.position = 3
	early.subject = &subject{manifest: "b/package.json", location: "one", name: "one"}
	early.own = &ownAction{target: "2.0.0"}
	last := newRow(KindDependency, "dep:two", "two")
	last.position = 4
	last.subject = &subject{manifest: "a/package.json", location: "two", name: "two"}
	group := &jointGroup{members: []*row{early, last}, last: last}
	early.joint, last.joint = group, group
	makeCopy := func(name, dir string, cleared *row) *copyInfo {
		return &copyInfo{id: name, c: facts.Copy{Location: name, Name: name, Version: "1.0.0", Members: []facts.MemberReach{{Dir: dir, Scope: "prod"}}}, scope: "prod", band: "high", cleared: cleared}
	}
	joint := makeCopy("joint", "a", last)
	left := makeCopy("left", "a", nil)
	left.subjects = []string{discard.id}
	left.reason = ReasonNotEvaluated
	outside := makeCopy("outside", "b", discard)
	discard.claimed = []*copyInfo{outside}
	last.claimed = []*copyInfo{joint}
	early.clearSet[outside.c.Location] = true
	b.affected = map[string]*copyInfo{"joint": joint, "left": left, "outside": outside}
	b.ordered = []*copyInfo{joint, left, outside}
	b.rows = []*row{b.runtime, discard, early, last}
	b.deps[discard.id] = discard
	if status := b.targetFacts(early).RuntimeStatus; status != runtimeNeeds {
		t.Fatalf("fixture lost runtime prerequisite: %s", status)
	}
	selected := &ProjectSelection{Members: []string{"a"}, Closure: []string{"a"}}
	b.selectMembers(selected)
	if !slices.Equal(b.rows, []*row{b.runtime, early, last}) || early.position != 3 || last.position != 4 {
		t.Fatal("selection moved rows or dropped a required member or prerequisite")
	}
	if early.standalone != 0 || len(early.claimed) != 0 || len(b.runtime.claimed) != 0 || last.openAfter != 1 || len(last.claimed) != 1 {
		t.Fatal("selected alone, clears or open counts differ")
	}
	if !slices.Equal(early.outsideMembers, []string{"b"}) || len(b.groups) != 1 || !slices.Equal(b.groups[left.group].copies, []*copyInfo{left}) {
		t.Fatal("selection lost outside members or the remaining copy")
	}
	if selected.Counts.Prod["high"] != 2 || selected.Outside != 1 {
		t.Fatalf("unexpected selection counts: %+v", selected)
	}
}
