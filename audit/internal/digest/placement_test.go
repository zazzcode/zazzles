package digest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

var allConfirmed = Confirmations{
	"npm":  {TemplateInstall: {12}, TemplateRefresh: {12}, TemplateOverride: {12}, TemplateOverrideScoped: {12}, TemplateRemove: {12}},
	"pnpm": {TemplateInstall: {12}, TemplateRefresh: {12}, TemplateOverride: {12}, TemplateOverrideScoped: {12}, TemplateRemove: {12}},
}

func TestDigestMergesRefreshes(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	var covered []string
	for i := range 8 {
		host := fmt.Sprintf("zz-host-%d", i)
		f.declare(host, "^1.0.0", "prod", "1.0.0")
		location := loc(host + "/node_modules/zz-kind")
		f.affected(location, "zz-kind", "6.0.2", "prod", "high", host)
		covered = append(covered, location)
	}
	f.rec("rec-1", "zz-host-0", "candidate-found", covered...)
	for _, location := range covered {
		f.action("child-refresh", "zz-kind", location, "6.0.2", "6.0.3", "patch", "rec-1")
	}
	f.cover(covered...)
	res := built(t, f.input())
	records := byID(res.Records)
	pkg := records["pkg:.:refresh:zz-kind"]
	if pkg.Package == nil || pkg.Package.Locations != 8 || !slices.Equal(pkg.Package.From, []string{"6.0.2"}) || pkg.Package.To != "6.0.3" {
		t.Fatalf("package record: %+v", pkg.Package)
	}
	set := records["set:.:refresh"]
	if set.Action == nil || !slices.Equal(set.Action.Commands, []string{"npm update zz-kind"}) || set.Clears.Copies != 8 {
		t.Fatalf("set row: %+v clears %+v", set.Action, set.Clears)
	}
	if n := strings.Count(set.Action.Commands[0], "zz-kind"); n != 1 {
		t.Fatalf("the set command names the package %d times", n)
	}
}

func TestDigestPromotesVerifiedRefreshSteps(t *testing.T) {
	for _, tc := range []struct {
		status string
		joins  bool
	}{{"clears", true}, {"affected", false}, {"unknown", false}} {
		t.Run(tc.status, func(t *testing.T) {
			f := newFixture(t)
			f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
			location := loc("zz-host/node_modules/zz-leaf")
			f.affected(location, "zz-leaf", "1.0.0", "prod", "high", "zz-host")
			f.rec("rec-1", "zz-host", "unknown")
			s := step("refresh", "zz-leaf", location, "1.0.0", "1.0.1", "patch")
			s.ResolvesStatus = tc.status
			f.remain(location, "child_routes_unverified", s)
			res := built(t, f.input())
			records := byID(res.Records)
			set, joined := records["set:.:refresh"]
			if joined != tc.joins {
				t.Fatalf("refresh set present %v, want %v", joined, tc.joins)
			}
			if tc.joins {
				if set.Basis != basisStep || records["pkg:.:refresh:zz-leaf"].Basis != basisStep || !slices.Contains(Flags(set, nil), "step") {
					t.Fatalf("promoted step basis: set %s", set.Basis)
				}
				if records["dep:package.json:zz-host"].Clears.Via != "set:.:refresh" {
					t.Fatal("dependency row does not name the set")
				}
				return
			}
			host := records["dep:package.json:zz-host"]
			if host.Leaves.Copies != 1 || host.Leaves.ByReason["child_routes_unverified"] != 1 {
				t.Fatalf("left copy: %+v", host.Leaves)
			}
		})
	}
}

// guardFixture declares zz-p with a plan action to 2.0.0 and a copy beneath it left with the
// given steps.
func guardFixture(t *testing.T, steps ...facts.RecommendationStep) *fixture {
	f := newFixture(t)
	f.declare("zz-p", "^1.0.0", "prod", "1.0.0")
	f.affected(loc("zz-p"), "zz-p", "1.0.0", "prod", "high", "zz-p")
	left := loc("zz-p/node_modules/zz-c")
	f.affected(left, "zz-c", "1.0.0", "prod", "moderate", "zz-p")
	f.rec("rec-p", "zz-p", "candidate-found", loc("zz-p"))
	f.action("direct-upgrade", "zz-p", loc("zz-p"), "1.0.0", "2.0.0", "major", "rec-p")
	f.cover(loc("zz-p"))
	f.remain(left, "range_excludes", steps...)
	return f
}

func TestDigestContradictionGuard(t *testing.T) {
	t.Run("step at or below the selected target", func(t *testing.T) {
		res := built(t, guardFixture(t, step("parent-upgrade", "zz-p", loc("zz-p"), "2.0.0", "2.0.0", "major")).input())
		// The plan already moves zz-p there at least as far, so the copy joins that move.
		p := byID(res.Records)["dep:package.json:zz-p"]
		if res.Header.Projects[0].Dropped != 0 || p.Leaves.Copies != 0 || p.Clears.Copies != 2 {
			t.Fatalf("dropped %d, leaves %+v, clears %+v", res.Header.Projects[0].Dropped, p.Leaves, p.Clears)
		}
	})
	t.Run("stale current", func(t *testing.T) {
		res := built(t, guardFixture(t, step("override", "zz-c", loc("zz-p/node_modules/zz-c"), "0.9.0", "1.0.5", "patch")).input())
		p := byID(res.Records)["dep:package.json:zz-p"]
		if res.Header.Projects[0].Dropped != 1 || p.Leaves.ByReason[ReasonContradicts] != 1 || !slices.Contains(res.Records[0].Notes, NoteStepsDropped) {
			t.Fatalf("dropped %d, leaves %+v, notes %v", res.Header.Projects[0].Dropped, p.Leaves, res.Records[0].Notes)
		}
	})
	t.Run("step for a removed copy", func(t *testing.T) {
		f := guardFixture(t)
		f.plan.Remaining = nil
		f.remain(loc("zz-p"), "range_excludes", step("override", "zz-p", loc("zz-p"), "1.0.0", "1.0.5", "patch"))
		f.remain(loc("zz-p/node_modules/zz-c"), "range_excludes")
		res := built(t, f.input())
		if res.Header.Projects[0].Dropped != 1 {
			t.Fatalf("dropped %d", res.Header.Projects[0].Dropped)
		}
	})
	t.Run("higher step for a dependency with an own action", func(t *testing.T) {
		res := built(t, guardFixture(t, step("parent-upgrade", "zz-p", loc("zz-p"), "2.0.0", "3.0.0", "major")).input())
		p := byID(res.Records)["dep:package.json:zz-p"]
		if p.Leaves.ByReason[ReasonHigherStep] != 1 || !slices.ContainsFunc(p.Alternatives, func(a Alternative) bool {
			return a.Kind == alternativeFull && a.Target == "3.0.0"
		}) {
			t.Fatalf("leaves %+v alternatives %+v", p.Leaves, p.Alternatives)
		}
	})
	t.Run("file order does not decide", func(t *testing.T) {
		build := func(firstTarget, secondTarget string) Record {
			f := newFixture(t)
			f.declare("zz-q", "^1.0.0", "prod", "1.0.0")
			a, b := loc("zz-q/node_modules/zz-a"), loc("zz-q/node_modules/zz-b")
			f.affected(a, "zz-a", "1.0.0", "prod", "high", "zz-q")
			f.affected(b, "zz-b", "1.0.0", "prod", "high", "zz-q")
			f.rec("rec-q", "zz-q", "unknown")
			first, second := step("parent-upgrade", "zz-q", loc("zz-q"), "1.0.0", firstTarget, "minor"), step("parent-upgrade", "zz-q", loc("zz-q"), "1.0.0", secondTarget, "minor")
			f.remain(a, "range_excludes", first)
			f.remain(b, "range_excludes", second)
			return byID(built(t, f.input()).Records)["dep:package.json:zz-q"]
		}
		higherFirst, lowerFirst := build("1.2.0", "1.1.0"), build("1.1.0", "1.2.0")
		x, _ := EncodeRecord(higherFirst)
		y, _ := EncodeRecord(lowerFirst)
		if string(x) != string(y) || higherFirst.Action.Target != "1.2.0" || higherFirst.Clears.Copies != 2 || higherFirst.Leaves.Copies != 0 {
			t.Fatalf("the outcome depends on file order:\n%s\n%s", x, y)
		}
	})
	t.Run("audit 11 fixture drops nothing", func(t *testing.T) {
		data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "recommendations", "bundle", "remediation.json"))
		if err != nil {
			t.Fatal(err)
		}
		var companion struct {
			Projects   []facts.ProjectCopies     `json:"projects"`
			Candidates []facts.ProjectCandidates `json:"candidates"`
		}
		if err := json.Unmarshal(data, &companion); err != nil {
			t.Fatal(err)
		}
		f := newFixture(t)
		in := f.input()
		in.Copies, in.Candidates, in.Projects = companion.Projects, companion.Candidates, []ProjectInput{{Policy: in.Projects[0].Policy}}
		res := Build(in)
		if res.Unbalanced != "" || res.Header.Projects[0].Dropped != 0 {
			t.Fatalf("unbalanced %q, dropped %d", res.Unbalanced, res.Header.Projects[0].Dropped)
		}
		if _, joins := guardCounts(t, in); joins != 0 {
			t.Fatalf("the plan half of the guard joined %d copies", joins)
		}
	})
}

func TestDigestRoutePreference(t *testing.T) {
	leaf := loc("zz-host/node_modules/zz-leaf")
	setup := func(t *testing.T, bundled bool, steps ...facts.RecommendationStep) Result {
		f := newFixture(t)
		f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
		c := f.affected(leaf, "zz-leaf", "1.0.0", "prod", "high", "zz-host")
		if bundled {
			yes := true
			c.Bundled, c.BundleOwner = &yes, loc("zz-host")
		}
		f.node(loc("zz-host"), loc("zz-mid"), "zz-mid", "1.0.0", "^1.0.0")
		f.rec("rec-h", "zz-host", "unknown")
		f.remain(leaf, "range_excludes", steps...)
		return built(t, f.input())
	}
	refresh := step("refresh", "zz-leaf", leaf, "1.0.0", "1.0.1", "patch")
	override := step("override", "zz-leaf", leaf, "1.0.0", "1.0.2", "patch")
	overrideMajor := step("override", "zz-leaf", leaf, "1.0.0", "2.0.0", "major")
	parent := step("parent-upgrade", "zz-host", loc("zz-host"), "1.0.0", "1.1.0", "minor")
	parentMajor := step("parent-upgrade", "zz-host", loc("zz-host"), "1.0.0", "2.0.0", "major")
	nonDeclared := step("parent-upgrade", "zz-mid", loc("zz-mid"), "1.0.0", "1.1.0", "minor")
	for _, tc := range []struct {
		name    string
		bundled bool
		steps   []facts.RecommendationStep
		cleared string // the record ID that clears the copy, or "" when left
		route   string // the printed route when left
	}{
		{"refresh before override", false, []facts.RecommendationStep{override, refresh}, "set:.:refresh", ""},
		{"parent before override", false, []facts.RecommendationStep{override, parent}, "dep:package.json:zz-host", ""},
		{"override before a breaking parent", false, []facts.RecommendationStep{parentMajor, override}, "set:.:override", ""},
		{"breaking parent before a breaking override", false, []facts.RecommendationStep{overrideMajor, parentMajor}, "dep:package.json:zz-host", ""},
		{"never an override into a vendored copy", true, []facts.RecommendationStep{override}, "", "override `zz-leaf`"},
		{"a non-declared parent is not chosen", false, []facts.RecommendationStep{nonDeclared, override}, "set:.:override", ""},
		{"a non-declared parent alone leaves the copy", false, []facts.RecommendationStep{nonDeclared}, "", "parent-led `zz-mid`"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := setup(t, tc.bundled, tc.steps...)
			records := byID(res.Records)
			host := records["dep:package.json:zz-host"]
			if tc.cleared == "" {
				if host.Leaves.Copies != 1 {
					t.Fatalf("copy not left: %+v", host.Leaves)
				}
				md, _ := Render(res.Header, res.Records)
				if !strings.Contains(string(md), "| "+tc.route+" |") {
					t.Fatalf("route %q not printed:\n%s", tc.route, md)
				}
				return
			}
			r := records[tc.cleared]
			if r.Clears == nil || r.Clears.Copies != 1 {
				t.Fatalf("%s does not clear the copy: %+v", tc.cleared, r.Clears)
			}
		})
	}
	t.Run("parent-upgrade plan actions on a non-declared package", func(t *testing.T) {
		for _, excluded := range []bool{false, true} {
			f := newFixture(t)
			f.confirm = &allConfirmed
			f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
			selector := "^1.0.0"
			if excluded {
				selector = "1.0.0"
			}
			f.node(loc("zz-host"), loc("zz-mid"), "zz-mid", "1.0.0", selector)
			location := loc("zz-mid/node_modules/zz-leaf")
			f.affected(location, "zz-leaf", "1.0.0", "prod", "high", "zz-host")
			f.rec("rec-h", "zz-host", "candidate-found", location)
			f.action("parent-upgrade", "zz-mid", loc("zz-mid"), "1.0.0", "1.1.0", "minor", "rec-h")
			f.cover(location)
			res := built(t, f.input())
			records := byID(res.Records)
			id, set := "pkg:.:parent:zz-mid", "set:.:parent"
			if excluded {
				id, set = "pkg:.:override:zz-mid", "set:.:override"
			}
			pkg, row := records[id], records[set]
			if pkg.Package == nil || row.Clears == nil || row.Clears.Copies != 1 {
				t.Fatalf("excluded %v: package %+v set %+v", excluded, pkg.Package, row.Clears)
			}
			if excluded && (pkg.Basis != basisStep || !slices.Equal(row.Action.Commands, []string{"npm pkg set 'overrides[zz-mid@1.0.0]=1.1.0'", "npm install --package-lock-only"})) {
				t.Fatalf("override member: basis %s commands %v", pkg.Basis, row.Action.Commands)
			}
			if !excluded && !slices.Equal(row.Action.Commands, []string{"npm update zz-mid"}) {
				t.Fatalf("parent set commands %v", row.Action.Commands)
			}
		}
	})
	t.Run("a transitive copy sharing a declared name is not the declaration", func(t *testing.T) {
		f := newFixture(t)
		f.declare("zz-dup", "^1.0.0", "prod", "1.0.0")
		f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
		nested := loc("zz-host/node_modules/zz-dup")
		f.affected(nested, "zz-dup", "0.9.0", "prod", "high", "zz-host")
		f.rec("rec-h", "zz-host", "candidate-found", nested)
		f.action("child-refresh", "zz-dup", nested, "0.9.0", "0.9.5", "patch", "rec-h")
		f.cover(nested)
		res := built(t, f.input())
		records := byID(res.Records)
		if _, ok := records["pkg:.:refresh:zz-dup"]; !ok {
			t.Fatal("the nested copy's refresh did not become a refresh-set member")
		}
		if dup, ok := records["dep:package.json:zz-dup"]; ok && dup.Action.Target != "" {
			t.Fatalf("the declared zz-dup took the nested copy's action: %+v", dup.Action)
		}
	})
	t.Run("route objects and reason codes", func(t *testing.T) {
		f := newFixture(t)
		f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
		reasons := []string{"runtime_unbound:ext-xml", "admits_zz-other 1.2.0"}
		for i := range 9 {
			reasons = append(reasons, fmt.Sprintf("reason_%d", i))
		}
		f.rec("rec-h", "zz-host", "unknown")
		for i, reason := range reasons {
			location := loc(fmt.Sprintf("zz-host/node_modules/zz-l%02d", i))
			band := "low"
			if i == 0 {
				band = "high"
			}
			f.affected(location, fmt.Sprintf("zz-l%02d", i), "1.0.0", "prod", band, "zz-host")
			action := "replace"
			if i == 1 {
				action = "upgrade-blocked"
			}
			f.remain(location, "range_excludes", facts.RecommendationStep{Action: action, Package: fmt.Sprintf("zz-l%02d", i), Location: location, Reason: reason})
		}
		res := built(t, f.input())
		host := byID(res.Records)["dep:package.json:zz-host"]
		got := map[string]bool{}
		for _, c := range host.Residual {
			got[c.Reason] = true
			if !reasonCode.MatchString(c.Reason) || c.Route.Class == "" || c.Route.Change == "" {
				t.Errorf("entry %+v", c)
			}
		}
		if len(host.Residual) != 9 || !got["runtime_unbound"] || !got[reasonAdmitsLower] || !got[ReasonOther] {
			t.Fatalf("residual reasons %v (%d entries)", got, len(host.Residual))
		}
		if host.Residual[8].Reason != ReasonOther || host.Residual[8].Copies != 3 {
			t.Fatalf("other entry %+v", host.Residual[8])
		}
		md, _ := Render(res.Header, res.Records)
		if !strings.Contains(string(md), "replace `zz-l00`") {
			t.Fatal("route not printed as <class> <package>")
		}
	})
}

func TestDigestStepBecomesAction(t *testing.T) {
	for _, kind := range []string{"parent-upgrade", "manifest-edit"} {
		t.Run(kind, func(t *testing.T) {
			f := newFixture(t)
			f.declare("zz-d", "^1.0.0", "prod", "1.0.0")
			a, b := loc("zz-d/node_modules/zz-a"), loc("zz-d/node_modules/zz-b")
			f.affected(a, "zz-a", "1.0.0", "prod", "high", "zz-d")
			f.affected(b, "zz-b", "1.0.0", "prod", "high", "zz-d")
			f.rec("rec-d", "zz-d", "unknown")
			f.remain(a, "range_excludes", step(kind, "zz-d", loc("zz-d"), "1.0.0", "1.2.0", "minor"))
			f.remain(b, "range_excludes", step(kind, "zz-d", loc("zz-d"), "1.0.0", "1.5.0", "minor"))
			res := built(t, f.input())
			d := byID(res.Records)["dep:package.json:zz-d"]
			if d.Action.Target != "1.5.0" || d.Basis != basisStep || !slices.Contains(Flags(d, nil), "step") {
				t.Fatalf("action %+v basis %s", d.Action, d.Basis)
			}
			if !slices.ContainsFunc(d.Alternatives, func(alt Alternative) bool { return alt.Kind == alternativeMinimum && alt.Target == "1.2.0" }) {
				t.Fatalf("alternatives %+v", d.Alternatives)
			}
		})
	}
}

// A refresh the package manager resolves above the lowest clearing release is shown at the
// release it selects, as a range-refresh already is: the command is `npm update`, not a pin.
func TestDigestShowsWhatAChildRefreshResolvesTo(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
	location := loc("zz-host/node_modules/zz-kind")
	f.affected(location, "zz-kind", "6.0.2", "prod", "high", "zz-host")
	f.rec("rec-1", "zz-host", "candidate-found", location)
	f.action("child-refresh", "zz-kind", location, "6.0.2", "6.0.3", "patch", "rec-1")
	f.plan.Actions[len(f.plan.Actions)-1].ResolvesTo = "6.1.4"
	f.cover(location)
	pkg := byID(built(t, f.input()).Records)["pkg:.:refresh:zz-kind"]
	if pkg.Package == nil || pkg.Package.To != "6.1.4" {
		t.Fatalf("package record: %+v", pkg.Package)
	}
}

// A child refresh whose selector comes from a release another plan action installs, and which
// the locked child does not satisfy, cannot run at the refresh set's position: the package
// manager selects the child when the controller moves. The controller's row clears the copy
// and no refresh-set member or parent-set row stands for it.
func TestDigestCreditsAChildOnlyTheControllerMoveSelects(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-host", "1.0.0", "prod", "1.0.0")
	mid := loc("zz-host/node_modules/zz-mid")
	kid := loc("zz-host/node_modules/zz-mid/node_modules/zz-kid")
	f.node(loc("zz-host"), mid, "zz-mid", "1.0.0", "1.0.0")
	f.node(mid, kid, "zz-kid", "1.0.0", "~1.0.0")
	f.affected(kid, "zz-kid", "1.0.0", "prod", "high", "zz-host")
	f.rec("rec-1", "zz-host", "candidate-found", kid)
	f.action("direct-upgrade", "zz-host", loc("zz-host"), "1.0.0", "2.0.0", "major", "rec-1")
	f.action("intermediate-refresh", "zz-mid", mid, "1.0.0", "2.0.0", "major", "rec-1")
	f.plan.Actions[len(f.plan.Actions)-1].Selectors = []facts.Edge{{From: loc("zz-host"), To: mid, Name: "zz-mid", Range: "2.0.0", Kind: "prod"}}
	f.action("child-refresh", "zz-kid", kid, "1.0.0", "1.1.0", "minor", "rec-1")
	f.plan.Actions[len(f.plan.Actions)-1].Selectors = []facts.Edge{{From: mid, To: kid, Name: "zz-kid", Range: "^1.1.0", Kind: "prod"}}
	f.cover(kid)
	res := built(t, f.input())
	records := byID(res.Records)
	if _, ok := records["set:.:refresh"]; ok {
		t.Fatal("the child joined the refresh set")
	}
	if _, ok := records["set:.:parent"]; ok {
		t.Fatal("the intermediate the controller installs got its own set row")
	}
	host := records["dep:package.json:zz-host"]
	if host.Clears == nil || host.Clears.Copies != 1 || host.StandaloneClears == nil || *host.StandaloneClears != 1 {
		t.Fatalf("controller row: clears %+v alone %v", host.Clears, host.StandaloneClears)
	}
}

// A copy that becomes another locked copy once its controller moves is cleared by the row that
// clears that copy: it has no steps of its own, and the row after the controller's carries it in
// Clears (not in Alone, which the row reaches without the controller's move).
func TestDigestClearsACopyThatBecomesAClearedLockedCopy(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-other", "^1.0.0", "prod", "1.0.0")
	old := loc("zz-host/node_modules/zz-leaf")
	kept := loc("zz-other/node_modules/zz-leaf")
	f.affected(old, "zz-leaf", "1.0.0", "prod", "critical", "zz-host")
	f.affected(kept, "zz-leaf", "1.0.1", "prod", "high", "zz-other")
	f.rec("rec-1", "zz-host", "candidate-found")
	f.action("direct-upgrade", "zz-host", loc("zz-host"), "1.0.0", "2.0.0", "major", "rec-1")
	f.remain(old, "becomes_locked_copy")
	f.plan.Remaining[len(f.plan.Remaining)-1].Becomes = kept
	f.remain(kept, "range_excludes", step("override", "zz-leaf", kept, "1.0.1", "1.2.0", "minor"))
	res := built(t, f.input())
	records := byID(res.Records)
	set := records["set:.:override"]
	if set.Clears == nil || set.Clears.Copies != 2 || set.StandaloneClears == nil || *set.StandaloneClears != 1 {
		t.Fatalf("override set: clears %+v alone %v", set.Clears, set.StandaloneClears)
	}
	for _, r := range res.Records {
		if r.Kind == KindResidual {
			t.Fatalf("a left line remains: %+v", r)
		}
	}
}

// A refresh the ranges locked today already admit is a refresh-set member, whatever release the
// plan also installs above it.
func TestDigestKeepsARefreshTheLockedRangesAdmit(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-host", "1.0.0", "prod", "1.0.0")
	kid := loc("zz-host/node_modules/zz-kid")
	f.node(loc("zz-host"), kid, "zz-kid", "1.0.0", "^1.0.0")
	f.affected(kid, "zz-kid", "1.0.0", "prod", "high", "zz-host")
	f.rec("rec-1", "zz-host", "candidate-found", kid)
	f.action("direct-upgrade", "zz-host", loc("zz-host"), "1.0.0", "2.0.0", "major", "rec-1")
	f.action("child-refresh", "zz-kid", kid, "1.0.0", "1.1.0", "minor", "rec-1")
	f.plan.Actions[len(f.plan.Actions)-1].Selectors = []facts.Edge{{From: loc("zz-host"), To: kid, Name: "zz-kid", Range: "^1.1.0", Kind: "prod"}}
	f.cover(kid)
	if _, ok := byID(built(t, f.input()).Records)["set:.:refresh"]; !ok {
		t.Fatal("a refresh the locked ranges admit left the refresh set")
	}
}

// A direct move to a release the declared range already admits needs no manifest edit: it is a
// refresh, in the refresh set with the update command, not a bump that rewrites the range.
func TestDigestInRangeDirectMoveIsARefresh(t *testing.T) {
	for _, tc := range []struct {
		name         string
		manifestEdit bool
		class        string
	}{{"range admits the release", false, ClassRefresh}, {"range excludes it", true, ClassBump}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.confirm = &allConfirmed
			f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
			f.affected(loc("zz-host"), "zz-host", "1.0.0", "prod", "high", "zz-host")
			f.rec("rec-1", "zz-host", "candidate-found", loc("zz-host"))
			f.action("direct-upgrade", "zz-host", loc("zz-host"), "1.0.0", "1.0.1", "patch", "rec-1")
			f.plan.Actions[len(f.plan.Actions)-1].ManifestEdit = tc.manifestEdit
			f.cover(loc("zz-host"))
			res := built(t, f.input())
			var class string
			var commands []string
			for _, r := range res.Records {
				if r.Action != nil && (r.Kind == KindDependency || r.Kind == KindSet) && r.Action.Class != "" && r.Clears != nil && r.Clears.Copies == 1 {
					class, commands = r.Action.Class, r.Action.Commands
				}
			}
			if class != tc.class {
				t.Fatalf("class %q (commands %v), want %q", class, commands, tc.class)
			}
			if tc.manifestEdit && !slices.Equal(commands, []string{"npm install zz-host@1.0.1"}) {
				t.Fatalf("commands %v", commands)
			}
			if !tc.manifestEdit && !slices.Equal(commands, []string{"npm update zz-host"}) {
				t.Fatalf("commands %v", commands)
			}
		})
	}
}
