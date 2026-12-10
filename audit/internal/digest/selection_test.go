package digest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

func TestMemberSelectionRows(t *testing.T) {
	f := jointFixture(t, true)
	f.runtime("20.0.0", "24.x")
	f.project.Workspaces = []string{".", "apps/a", "apps/b"}
	f.copies.MemberClosures = []facts.MemberClosure{
		{Dir: ".", Closure: []string{"."}},
		{Dir: "apps/a", Closure: []string{"apps/a"}},
		{Dir: "apps/b", Closure: []string{"apps/b"}},
	}
	f.packages["zz-host"] = PackageFacts{Releases: map[string]ReleaseFacts{
		"2.0.0": {Engines: map[string]string{"node": ">=24"}},
	}}
	f.plan.Remaining[0].NextSteps = nil // zz-sp is the selected copy that stays left.
	manifest := func(name string) string {
		if name == "zz-host" {
			return "apps/b/package.json"
		}
		return "apps/a/package.json"
	}
	f.graph.WorkspaceMembers = f.project.Workspaces
	for i := range f.graph.Edges {
		e := &f.graph.Edges[i]
		if e.From == "" {
			e.Manifest = manifest(e.Name)
		}
	}
	for i := range f.copies.Copies {
		c := &f.copies.Copies[i]
		for j := range c.Paths {
			p := &c.Paths[j]
			p.Manifest = manifest(p.Name)
			member := strings.TrimSuffix(p.Manifest, "/package.json")
			c.Members = append(c.Members, facts.MemberReach{Dir: member, Scope: p.Scope})
		}
		slices.SortFunc(c.Members, func(a, b facts.MemberReach) int { return strings.Compare(a.Dir, b.Dir) })
	}
	for i := range f.recs {
		r := &f.recs[i]
		r.Controller.Manifest = manifest(r.Controller.Name)
	}
	for i := range f.cand.Joint[0].Controllers {
		c := &f.cand.Joint[0].Controllers[i]
		c.Manifest = manifest(c.Name)
	}

	in := f.input()
	whole := built(t, in)
	in.Selection = &Selection{Projects: []ProjectSelection{{Dir: ".", Ecosystem: "npm", Members: []string{"apps/a"}}}}
	view := built(t, in)
	records := byID(view.Records)
	runtime, early, last := records["rt:.:node"], records["dep:apps/b/package.json:zz-host"], records["dep:apps/a/package.json:zz-kit"]
	if len(records) != 4 || early.Order == nil || last.Order == nil || runtime.Order == nil {
		t.Fatalf("selection lost the prerequisite, joint members or remaining copy: %v", records)
	}
	wholeRows := byID(whole.Records)
	for _, row := range []Record{runtime, early, last} {
		if *row.Order != *wholeRows[row.ID].Order {
			t.Errorf("%s moved from row %d to %d", row.ID, *wholeRows[row.ID].Order, *row.Order)
		}
	}
	if !slices.Equal(early.Action.With, []string{last.ID}) || !slices.Equal(last.Action.With, []string{early.ID}) ||
		!slices.Equal(early.Action.Requires, []string{runtime.ID}) || !slices.Contains(early.OtherMembers, "apps/b") {
		t.Fatal("selection lost the joint, prerequisite or outside-member evidence")
	}
	if early.Clears.Copies != 0 || *early.StandaloneClears != 0 || runtime.Clears.Copies != 0 ||
		last.Clears.Copies != 2 || *last.StandaloneClears != 1 || *last.OpenAfter != 1 ||
		last.JointClears == nil || last.JointClears.Copies != 1 {
		t.Fatal("selected alone, clears, joint clears or open counts differ")
	}
	golden(t, "workspace-members-whole-plan", whole)
	golden(t, "workspace-members-selected-plan", view)
}

func TestMemberSelectionKeepsEarlierRemoval(t *testing.T) {
	f := removeUnused(t)
	f.copies.MemberClosures = []facts.MemberClosure{{Dir: "apps/a", Closure: []string{"apps/a"}}, {Dir: "apps/b", Closure: []string{"apps/b"}}}
	for i := range f.copies.Copies {
		c := &f.copies.Copies[i]
		c.Members = []facts.MemberReach{{Dir: "apps/b", Scope: c.Scope}}
		if c.Name == "zz-both" {
			c.Members = append([]facts.MemberReach{{Dir: "apps/a", Scope: c.Scope}}, c.Members...)
		}
	}
	in := f.input()
	whole := byID(built(t, in).Records)
	in.Selection = &Selection{Projects: []ProjectSelection{{Dir: ".", Ecosystem: "npm", Members: []string{"apps/a"}}}}
	selected := byID(built(t, in).Records)
	first, last := "dep:package.json:zz-gone", "dep:package.json:zz-gone-too"
	a, b := selected[first], selected[last]
	if a.Order == nil || *a.Order != *whole[first].Order || a.Clears.Copies != 0 ||
		b.Order == nil || *b.Order != *whole[last].Order || b.Clears.Copies != 1 || *b.OpenAfter != 0 {
		t.Fatalf("selection must keep both removals in whole-plan order: %+v / %+v", a, b)
	}
	if !slices.Contains(b.Action.Requires, first) {
		t.Fatalf("the credited removal must name %s as a prerequisite: %v", first, b.Action.Requires)
	}
}

func TestMemberRecordBudget(t *testing.T) {
	f := newFixture(t)
	f.noCand = true
	f.declare("zz-service", "^1.0.0", "prod", "1.0.0")
	copy := f.affected(loc("zz-service"), "zz-service", "1.0.0", "prod", "high", "zz-service")
	var want []string
	for i := range 125 {
		dir := fmt.Sprintf("services/customer-%03d/service-deployment-api", i)
		want = append(want, dir)
		copy.Members = append(copy.Members, facts.MemberReach{Dir: dir, Scope: "prod"})
	}
	result := built(t, f.input())
	data, err := Encode(result.Records)
	if err != nil || len(data) <= RecordLimit {
		t.Fatalf("fixture must produce an extended member record: %d bytes, %v", len(data), err)
	}
	records, err := Decode(data)
	if err != nil || len(records) != 1 || !slices.Equal(records[0].Leaves.Members, want) {
		t.Fatalf("members lost from JSONL: %v", err)
	}
	if issues := schema.RecordProblems(schema.RecordLines(data)); len(issues) != 0 {
		t.Fatalf("validator rejected the full member list: %v", issues)
	}
}
