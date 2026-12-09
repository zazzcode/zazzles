package digest

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/usage"
)

const jointID = "j-0123456789ab"

// jointFixture is a host and its companion kit moved together by a picked joint
// recommendation: the shared copy zz-core only the combination clears; each member also
// clears a private copy alone, the host through the joint's own action, the kit through its
// own single recommendation merged with the joint; zz-solo is a third dependency whose copy an
// override step clears. With joint false the same actions are single recommendations and
// zz-core is left with the override step a planner would otherwise take.
func jointFixture(t *testing.T, joint bool) *fixture {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-kit", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-solo", "^1.0.0", "dev", "1.0.0")
	f.node(loc("zz-host"), loc("zz-core"), "zz-core", "1.0.0", "1.0.0")
	f.node(loc("zz-kit"), loc("zz-core"), "zz-core", "1.0.0", "1.0.0")
	f.node(loc("zz-host"), loc("zz-host/node_modules/zz-hp"), "zz-hp", "1.0.0", "1.0.0")
	f.node(loc("zz-kit"), loc("zz-kit/node_modules/zz-kp"), "zz-kp", "1.0.0", "1.0.0")
	f.node(loc("zz-solo"), loc("zz-solo/node_modules/zz-sp"), "zz-sp", "1.0.0", "1.0.0")
	f.affected(loc("zz-core"), "zz-core", "1.0.0", "prod", "critical", "zz-host", "zz-kit")
	f.affected(loc("zz-host/node_modules/zz-hp"), "zz-hp", "1.0.0", "prod", "high", "zz-host")
	f.affected(loc("zz-kit/node_modules/zz-kp"), "zz-kp", "1.0.0", "prod", "moderate", "zz-kit")
	f.affected(loc("zz-solo/node_modules/zz-sp"), "zz-sp", "1.0.0", "dev", "low", "zz-solo")
	f.rec("rec-kit", "zz-kit", "candidate-found", loc("zz-kit/node_modules/zz-kp"))
	f.rec("rec-solo", "zz-solo", "none-available")
	f.action("parent-upgrade", "zz-kit", loc("zz-kit"), "1.0.0", "2.0.0", "major", "rec-kit")
	f.cover(loc("zz-kit/node_modules/zz-kp"), loc("zz-host/node_modules/zz-hp"))
	f.remain(loc("zz-solo/node_modules/zz-sp"), "range_excludes", step("override", "zz-sp", loc("zz-solo/node_modules/zz-sp"), "1.0.0", "1.0.1", "patch"))
	if !joint {
		f.rec("rec-host", "zz-host", "candidate-found", loc("zz-host/node_modules/zz-hp"))
		f.action("parent-upgrade", "zz-host", loc("zz-host"), "1.0.0", "2.0.0", "major", "rec-host")
		f.remain(loc("zz-core"), "range_excludes", step("override", "zz-core", loc("zz-core"), "1.0.0", "1.1.0", "minor"))
		return f
	}
	f.rec("rec-host", "zz-host", "none-available")
	f.action("parent-upgrade", "zz-host", loc("zz-host"), "1.0.0", "2.0.0", "major", jointID)
	f.plan.Recommendations = []string{"rec-kit"}
	for i := range f.plan.Actions {
		f.plan.Actions[i].Joint = jointID
		if f.plan.Actions[i].Package == "zz-kit" {
			f.plan.Actions[i].Recommendations = []string{"rec-kit", jointID}
		}
	}
	f.cover(loc("zz-core"))
	f.plan.Joint = []string{jointID}
	f.cand.Joint = []facts.JointRecommendation{{ID: jointID, Origin: "shared_residual", Status: "candidate-found", Added: 1, Trials: 1,
		Controllers: []facts.JointController{
			{Manifest: "package.json", Name: "zz-host", Location: loc("zz-host"), Current: "1.0.0", Target: "2.0.0"},
			{Manifest: "package.json", Name: "zz-kit", Location: loc("zz-kit"), Current: "1.0.0", Target: "2.0.0"}},
		Covered: []facts.RecommendationCopy{{Location: loc("zz-core"), Name: "zz-core", Version: "1.0.0", Reason: "removed_by_target"}}}}
	return f
}

// dependencyOrder lists the dependency records' IDs in row order.
func dependencyOrder(records []Record) []string {
	var out []string
	for _, r := range records {
		if r.Kind == KindDependency {
			out = append(out, r.ID)
		}
	}
	return out
}

// AC8: member rows keep their canonical positions, carry with and joint:#n, and the copies only
// the combination clears are counted on the member last in canonical order.
func TestDigestJointRows(t *testing.T) {
	plain := built(t, jointFixture(t, false).input())
	res := built(t, jointFixture(t, true).input())
	golden(t, "joint", res)
	if got, want := dependencyOrder(res.Records), dependencyOrder(plain.Records); !slices.Equal(got, want) {
		t.Fatalf("member rows moved: %v, without the joint pick %v", got, want)
	}
	records := byID(res.Records)
	host, kit := records["dep:package.json:zz-host"], records["dep:package.json:zz-kit"]
	first, last := host, kit
	if *kit.Order < *host.Order {
		first, last = kit, host
	}
	coreID := ""
	for _, c := range res.Copies {
		if c.Location == loc("zz-core") {
			coreID = c.ID
		}
	}
	if !slices.Equal(first.Action.With, []string{last.ID}) || !slices.Equal(last.Action.With, []string{first.ID}) {
		t.Fatalf("with: first %v, last %v", first.Action.With, last.Action.With)
	}
	orders := map[string]int{first.ID: *first.Order, last.ID: *last.Order}
	if !slices.Contains(Flags(first, orders), "joint:#"+strconv.Itoa(*last.Order)) || !slices.Contains(Flags(last, orders), "joint:#"+strconv.Itoa(*first.Order)) {
		t.Fatalf("flags: first %v, last %v", Flags(first, orders), Flags(last, orders))
	}
	for _, r := range []Record{first, last} {
		for _, flag := range Flags(r, orders) {
			if strings.HasPrefix(flag, "needs:") {
				t.Errorf("%s carries %s", r.ID, flag)
			}
		}
		if r.Leaves != nil && slices.Contains(r.Leaves.Refs, coreID) {
			t.Errorf("%s leaves the copy the combination clears", r.ID)
		}
	}
	if last.JointClears == nil || last.JointClears.Copies != 1 || !slices.Equal(last.JointClears.Refs, []string{coreID}) ||
		!slices.Contains(last.Clears.Refs, coreID) || first.JointClears != nil || slices.Contains(first.Clears.Refs, coreID) {
		t.Fatalf("joint clears: first %+v %+v, last %+v %+v", first.Clears, first.JointClears, last.Clears, last.JointClears)
	}
	if *last.StandaloneClears != 1 || *first.StandaloneClears != 1 {
		t.Fatalf("standalone_clears count the combination's copy: first %d, last %d", *first.StandaloneClears, *last.StandaloneClears)
	}
	if !slices.Contains(last.Notes, NoteJointClearsHere) || !slices.Contains(first.Notes, NoteJointClearsAtLast) {
		t.Fatalf("notes: first %v, last %v", first.Notes, last.Notes)
	}
	// The override row for the copy the joint pick removes is absent.
	if _, ok := records["pkg:.:override:zz-core"]; ok {
		t.Fatal("override row for a copy the joint pick removes")
	}
	if _, ok := byID(plain.Records)["pkg:.:override:zz-core"]; !ok {
		t.Fatal("fixture: without the joint pick zz-core has its override row")
	}
}

// AC8: a joint recommendation with a not-found member is not shown as joint; the removal row
// claims what removal clears and the other member keeps its single route.
func TestDigestJointNotFoundMember(t *testing.T) {
	f := jointFixture(t, true)
	f.usage = &usage.Result{Schema: usage.Schema, Confidence: usage.Confidence, Complete: true, Files: 3, Categories: usage.Categories,
		Dependencies: map[string]usage.DependencyResult{
			"zz-kit":  {Status: usage.StatusNotFound},
			"zz-host": {Status: usage.StatusReferenced, Surfaces: map[string]usage.Surface{"code": {Count: 1, Files: 1, Where: []string{"a.js:1"}}}},
		}}
	res := built(t, f.input())
	records := byID(res.Records)
	for _, r := range res.Records {
		if r.Action != nil && len(r.Action.With) > 0 || r.JointClears != nil ||
			slices.Contains(r.Notes, NoteJointClearsHere) || slices.Contains(r.Notes, NoteJointClearsAtLast) {
			t.Fatalf("%s is shown as joint: %+v", r.ID, r)
		}
	}
	kit, host := records["dep:package.json:zz-kit"], records["dep:package.json:zz-host"]
	if kit.Action.Class != ClassRemove || kit.Clears.Copies != 1 {
		t.Fatalf("kit removal: %+v %+v", kit.Action, kit.Clears)
	}
	if host.Action.Target != "2.0.0" || host.Clears.Copies != 2 || host.Leaves.Copies != 0 {
		t.Fatalf("host single route: %+v %+v %+v", host.Action, host.Clears, host.Leaves)
	}
}

// AC12: a dependency record over the byte limit with full joint_clears.refs and clears.refs
// lists has joint_clears.refs cut first, counted in joint_clears.more, and then fits.
func TestDigestJointClearsCap(t *testing.T) {
	refs := func(prefix string) []string {
		var out []string
		for i := range capRefs {
			out = append(out, prefix+strconv.Itoa(1000000000+i))
		}
		return out
	}
	rec := Record{Schema: Schema, Kind: KindDependency, ID: "dep:package.json:zz-host", Order: intp(1), Name: "zz-host", Scope: "prod",
		Affected: Counts{Copies: 40, ByBand: map[string]int{"high": 40}}, Action: &Action{Class: ClassMajor, Target: "2.0.0"},
		StandaloneClears: intp(20), Clears: &Cleared{Copies: 40, ByBand: map[string]int{"high": 40}, Refs: refs("c-")},
		JointClears: &JointCleared{Copies: 20, ByBand: map[string]int{"high": 20}, Refs: refs("c-")}, Leaves: emptyLeft(), OpenAfter: intp(0),
		EcosystemDetail: map[string]any{"padding": strings.Repeat("x", RecordLimit-900)}}
	line, err := EncodeRecord(rec)
	if err != nil || len(line) <= RecordLimit {
		t.Fatalf("fixture record is %d bytes: %v", len(line), err)
	}
	if !fitRecord(&rec) {
		t.Fatal("record does not fit")
	}
	cut := capRefs - len(rec.JointClears.Refs)
	if cut == 0 || rec.JointClears.More != cut || len(rec.Clears.Refs) != capRefs || rec.Clears.More != 0 {
		t.Fatalf("joint_clears %d refs more %d, clears %d refs more %d", len(rec.JointClears.Refs), rec.JointClears.More,
			len(rec.Clears.Refs), rec.Clears.More)
	}
}

// A joint copy no remaining member reaches is not counted on a member row when the joint is not
// shown: it is left, since the combination that cleared it no longer applies.
func TestDigestJointSuppressedUnreached(t *testing.T) {
	f := jointFixture(t, true)
	f.node(loc("zz-solo"), loc("zz-far"), "zz-far", "1.0.0", "1.0.0")
	f.affected(loc("zz-far"), "zz-far", "1.0.0", "dev", "high", "zz-solo")
	f.cover(loc("zz-far"))
	f.cand.Joint[0].Covered = append(f.cand.Joint[0].Covered, facts.RecommendationCopy{Location: loc("zz-far"), Name: "zz-far", Version: "1.0.0"})
	f.usage = &usage.Result{Schema: usage.Schema, Confidence: usage.Confidence, Complete: true, Files: 3, Categories: usage.Categories,
		Dependencies: map[string]usage.DependencyResult{"zz-kit": {Status: usage.StatusNotFound}}}
	res := built(t, f.input())
	far := ""
	for _, c := range res.Copies {
		if c.Location == loc("zz-far") {
			far = c.ID
		}
	}
	for _, r := range res.Records {
		if r.Clears != nil && slices.Contains(r.Clears.Refs, far) {
			t.Fatalf("%s counts a copy it does not reach: %+v", r.ID, r.Clears)
		}
	}
	solo := byID(res.Records)["dep:package.json:zz-solo"]
	if solo.Leaves == nil || !slices.Contains(solo.Leaves.Refs, far) {
		t.Fatalf("zz-far is not left: %+v", solo.Leaves)
	}
}

// A picked joint recommendation none of whose controllers has a plan row is not shown and
// leaves its copies to the ordinary placement.
func TestDigestJointWithoutMemberRows(t *testing.T) {
	f := jointFixture(t, true)
	for i := range f.plan.Actions {
		f.plan.Actions[i].Joint = ""
	}
	f.recs[0].Covered = append(f.recs[0].Covered, facts.RecommendationCopy{Location: loc("zz-core"), Name: "zz-core"},
		facts.RecommendationCopy{Location: loc("zz-host/node_modules/zz-hp"), Name: "zz-hp"})
	res := built(t, f.input())
	for _, r := range res.Records {
		if r.JointClears != nil || r.Action != nil && len(r.Action.With) > 0 {
			t.Fatalf("%s shown as joint without member rows", r.ID)
		}
	}
}
