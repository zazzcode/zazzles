package digest

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// row builds a table-row record for the decision-set rule.
func rowRecord(order int, kind, class string, change func(*Record)) Record {
	r := Record{Schema: Schema, Kind: kind, ID: fmt.Sprintf("dep:package.json:zz-r%02d", order), Order: intp(order),
		Project: ProjectRef{Dir: ".", Ecosystem: "npm"}, Name: fmt.Sprintf("zz-r%02d", order), Scope: "prod",
		Affected: Counts{ByBand: map[string]int{}}, Action: &Action{Class: class, CommandReason: commandUnverified},
		StandaloneClears: intp(0), Clears: &Cleared{ByBand: map[string]int{}}, Leaves: emptyLeft(), OpenAfter: intp(0), Basis: basisPlan}
	if kind == KindRuntime {
		r.ID, r.Name = "rt:.:node", ""
		r.Runtime = &RuntimeMove{Name: "node", CurrentStatus: "unknown"}
	}
	if change != nil {
		change(&r)
	}
	return r
}

func groupRecord(id, class, worst string) Record {
	return Record{Schema: Schema, Kind: KindResidual, ID: id, Project: ProjectRef{Dir: ".", Ecosystem: "npm"}, Scope: "dev",
		Affected: Counts{Copies: 1, ByBand: map[string]int{worst: 1}},
		Group: &GroupInfo{By: groupShared, Controllers: []string{}, Packages: []PackageCount{}, ByReason: map[string]int{"range_excludes": 1},
			WorstBand: worst, Route: Route{Class: class, Package: "zz-x"}}}
}

func TestDigestDecisionSet(t *testing.T) {
	yes := true
	records := []Record{
		rowRecord(1, KindRuntime, ClassRuntime, nil),
		rowRecord(2, KindRuntime, ClassRuntime, func(r *Record) { r.ID = "rt:.:deno"; r.Runtime.Impact = []string{"zz-old"} }),
		rowRecord(3, KindDependency, ClassRefresh, nil),
		rowRecord(4, KindDependency, ClassBump, func(r *Record) { r.Action.Target = "1.1.0" }),
		rowRecord(5, KindDependency, ClassMajor, func(r *Record) { r.Action.Target = "2.0.0" }),
		rowRecord(6, KindDependency, ClassParent, func(r *Record) { r.Action.Target = "1.1.0" }),
		rowRecord(7, KindDependency, ClassOverride, nil),
		rowRecord(8, KindDependency, ClassReplace, nil),
		rowRecord(9, KindDependency, ClassNone, nil),
		rowRecord(10, KindDependency, ClassBump, func(r *Record) { r.CodeChange = &CodeChange{Hint: hintLikely, Reasons: []string{"x"}} }),
		rowRecord(11, KindDependency, ClassBump, func(r *Record) { r.Action.Target = "1.1.0"; r.Basis = basisStep }),
		rowRecord(12, KindDependency, ClassBump, func(r *Record) { r.Target = &Target{Version: "1.1.0", Compatibility: []string{"zz-p"}} }),
		rowRecord(13, KindDependency, ClassBump, func(r *Record) { r.Opaque = &Opaque{Source: "git"} }),
		rowRecord(14, KindDependency, ClassBump, func(r *Record) { r.Usage = &Usage{Status: "inconclusive"} }),
		rowRecord(15, KindDependency, ClassBump, func(r *Record) {
			r.Alternatives = []Alternative{{Kind: alternativeFull, Target: "3.0.0", Change: "major", Status: coverageUnknown}}
		}),
		rowRecord(16, KindDependency, ClassBump, func(r *Record) {
			r.Residual = []ResidualCause{{ID: r.ID + "#x", Reason: "x", Copies: 1, WorstBand: "low", Route: Route{Class: ClassNone}}}
		}),
		rowRecord(17, KindDependency, ClassBump, func(r *Record) {
			r.Residual = []ResidualCause{{ID: r.ID + "#x", Reason: "x", Copies: 1, WorstBand: "high", Route: Route{Class: ClassOverride}}}
		}),
		rowRecord(18, KindDependency, ClassBump, func(r *Record) { r.InstalledDeprecated = &yes }),
		groupRecord("res:.:shared:zz-replace", ClassReplace, "low"),
		groupRecord("res:.:shared:zz-critical", ClassOverride, "critical"),
		groupRecord("res:.:shared:zz-moderate", ClassOverride, "moderate"),
	}
	h := Header{Projects: []ProjectHeader{{Dir: ".", Ecosystem: "npm", State: stateCandidates, ByScope: map[string]int{}, Table: map[string]map[string]int{}}}}
	md, _ := Render(h, records)
	want := "Decision set: rows 2, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17; left-open groups `res:.:shared:zz-replace`, `res:.:shared:zz-critical`. Open their records; every other row is complete here."
	if !strings.Contains(string(md), want) {
		t.Fatalf("verdict lacks %q:\n%s", want, md)
	}
	none, _ := Render(h, []Record{records[0], records[2], records[3]})
	if !strings.Contains(string(none), "Decision set: none.") {
		t.Fatal("an empty decision set is not stated")
	}

	t.Run("built digest", func(t *testing.T) {
		f := newFixture(t)
		f.confirm = &allConfirmed
		f.declare("zz-named", "^1.0.0", "prod", "1.0.0")
		f.declare("zz-reach", "^1.0.0", "prod", "1.0.0")
		f.declare("zz-forced", "^1.0.0", "prod", "1.0.0")
		f.declare("zz-quiet", "^1.0.0", "prod", "1.0.0")
		f.affected(loc("zz-named"), "zz-named", "1.0.0", "prod", "low", "zz-named")
		f.affected(loc("zz-reach"), "zz-reach", "1.0.0", "prod", "low", "zz-reach")
		shared := loc("zz-shared")
		f.affected(shared, "zz-shared", "1.0.0", "prod", "low", "zz-named", "zz-reach")
		forced := loc("zz-forced/node_modules/zz-f")
		f.affected(forced, "zz-f", "1.0.0", "prod", "low", "zz-forced")
		quiet := loc("zz-quiet/node_modules/zz-q")
		f.affected(quiet, "zz-q", "1.0.0", "prod", "low", "zz-quiet")
		f.rec("rec-n", "zz-named", "candidate-found", loc("zz-named"))
		f.rec("rec-r", "zz-reach", "candidate-found", loc("zz-reach"))
		f.rec("rec-q", "zz-quiet", "candidate-found", quiet)
		f.rec("rec-f", "zz-forced", "unknown")
		f.action("direct-upgrade", "zz-named", loc("zz-named"), "1.0.0", "1.1.0", "minor", "rec-n")
		f.action("direct-upgrade", "zz-reach", loc("zz-reach"), "1.0.0", "1.0.1", "patch", "rec-r")
		f.action("child-refresh", "zz-q", quiet, "1.0.0", "1.0.1", "patch", "rec-q")
		f.cover(loc("zz-named"), loc("zz-reach"), quiet)
		f.remain(forced, "range_excludes", step("override", "zz-f", forced, "1.0.0", "1.0.3", "patch"))
		f.remain(shared, "range_excludes", step("parent-upgrade", "zz-named", loc("zz-named"), "1.1.0", "1.5.0", "minor"))
		res := built(t, f.input())
		recordsByID := byID(res.Records)
		runtimeOrder := map[string]int{}
		in := func(id string) bool { return InDecisionSet(recordsByID[id], runtimeOrder, nil) }
		if !in("dep:package.json:zz-forced") || recordsByID["dep:package.json:zz-forced"].Action.Class != ClassOverride {
			t.Error("an override dependency row without a command is not selected")
		}
		if slices.Contains(Flags(recordsByID["dep:package.json:zz-forced"], nil), "step") {
			t.Error("a row cleared through a step-based set inherited the step flag")
		}
		if !in("dep:package.json:zz-named") || in("dep:package.json:zz-reach") {
			t.Errorf("named %v, reaching %v", in("dep:package.json:zz-named"), in("dep:package.json:zz-reach"))
		}
		md, _ := Render(res.Header, res.Records)
		text := string(md)
		for _, r := range res.Records {
			if r.Order == nil || InDecisionSet(r, runtimeOrder, nil) {
				continue
			}
			row := tableRow(text, r.ID)
			entry := entryLine(text, r.ID)
			for _, value := range []string{r.Action.Class, strconv.Itoa(*r.StandaloneClears), strconv.Itoa(r.Leaves.Copies), strconv.Itoa(*r.OpenAfter)} {
				if !strings.Contains(row, value) {
					t.Errorf("%s: row lacks %s: %s", r.ID, value, row)
				}
			}
			if r.Action.Target != "" && !strings.Contains(row, "`"+r.Action.Target+"`") {
				t.Errorf("%s: row lacks the target", r.ID)
			}
			for _, command := range r.Action.Commands {
				if !strings.Contains(entry, "`"+command+"`") {
					t.Errorf("%s: entry lacks %s", r.ID, command)
				}
			}
		}
		if set := recordsByID["set:.:refresh"]; InDecisionSet(set, runtimeOrder, nil) || !strings.Contains(entryLine(text, set.ID), "`npm update zz-q`") {
			t.Error("a set row outside the set does not print its whole command")
		}
	})
	_ = facts.RecommendationStep{}
}

func tableRow(md, id string) string {
	for _, line := range strings.Split(md, "\n") {
		if strings.HasPrefix(line, "| ") && strings.Contains(line, "| `"+id+"` |") {
			return line
		}
	}
	return ""
}

func entryLine(md, id string) string {
	for _, line := range strings.Split(md, "\n") {
		if strings.Contains(line, ". `"+id+"`: ") {
			return line
		}
	}
	return ""
}
