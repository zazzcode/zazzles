package digest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// R1a: a package's targets are kept per installed version and location.
func TestPackageTargetsPerLocation(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-a", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-b", "^1.0.0", "prod", "1.0.0")
	one, two := loc("zz-a/node_modules/zz-debug"), loc("zz-b/node_modules/zz-debug")
	f.affected(one, "zz-debug", "2.2.0", "prod", "high", "zz-a")
	f.affected(two, "zz-debug", "3.2.6", "prod", "high", "zz-b")
	f.rec("rec-a", "zz-a", "candidate-found", one)
	f.rec("rec-b", "zz-b", "candidate-found", two)
	f.action("child-refresh", "zz-debug", one, "2.2.0", "3.1.0", "major", "rec-a")
	f.action("child-refresh", "zz-debug", two, "3.2.6", "3.2.7", "patch", "rec-b")
	f.cover(one, two)
	res := built(t, f.input())
	p := byID(res.Records)["pkg:.:refresh:zz-debug"]
	if p.Package.To != "" || p.Action.Target != "" || len(p.Package.Moves) != 2 ||
		p.Package.Moves[0] != (Move{From: "2.2.0", To: "3.1.0", Locations: 1}) || p.Package.Moves[1] != (Move{From: "3.2.6", To: "3.2.7", Locations: 1}) {
		t.Fatalf("package %+v action %+v", p.Package, p.Action)
	}
	md, _ := Render(res.Header, res.Records)
	for _, want := range []string{"- `zz-debug` `2.2.0` to `3.1.0`, 1 location", "- `zz-debug` `3.2.6` to `3.2.7`, 1 location"} {
		if !strings.Contains(string(md), want) {
			t.Fatalf("set section lacks %q", want)
		}
	}
}

// overrideFixture forces zz-x at two installed versions; an extra copy of zz-x at 1.0.0 that
// no member covers is added when stray is set.
func overrideFixture(t *testing.T, stray bool, table Confirmations) Result {
	f := newFixture(t)
	f.confirm = &table
	f.declare("zz-h", "^1.0.0", "prod", "1.0.0")
	one, two := loc("zz-h/node_modules/zz-x"), loc("zz-h/node_modules/zz-m/node_modules/zz-x")
	f.affected(one, "zz-x", "1.0.0", "prod", "high", "zz-h")
	f.affected(two, "zz-x", "1.1.0", "prod", "high", "zz-h")
	if stray {
		f.node(loc("zz-h"), loc("zz-h/node_modules/zz-k/node_modules/zz-x"), "zz-x", "1.0.0", "1.0.0")
	}
	f.rec("rec-h", "zz-h", "unknown")
	f.remain(one, "range_excludes", step("override", "zz-x", one, "1.0.0", "2.0.1", "major"))
	f.remain(two, "range_excludes", step("override", "zz-x", two, "1.1.0", "2.0.1", "major"))
	return built(t, f.input())
}

// R1b: an override command touches only the copies the record covers: the flat key is written
// when every installed copy is a member copy, and withheld when another one is installed.
func TestOverrideCommandsFlatKey(t *testing.T) {
	if p := byID(overrideFixture(t, false, confirmed).Records)["pkg:.:override:zz-x"]; !slices.Equal(p.Action.Commands, []string{"npm pkg set 'overrides[zz-x]=2.0.1'", "npm install --package-lock-only"}) {
		t.Fatalf("safe flat key %v", p.Action.Commands)
	}
	if p := byID(overrideFixture(t, true, confirmed).Records)["pkg:.:override:zz-x"]; len(p.Action.Commands) != 0 || p.Action.CommandReason != commandUnverified {
		t.Fatalf("unsafe flat key %v %s", p.Action.Commands, p.Action.CommandReason)
	}
}

// No tool confirms a version-scoped override key (`<name>@<from>`): npm, pnpm and Yarn match it
// against the range a dependent asks for, so it can move a copy the record does not cover. The
// table holds only the four templates the checks run.
func TestNoVersionScopedOverrideTemplate(t *testing.T) {
	known := []Template{TemplateInstall, TemplateRemove, TemplateRefresh, TemplateOverride}
	for tool, templates := range confirmed {
		for template := range templates {
			if !slices.Contains(known, template) {
				t.Errorf("%s confirms the template %q; a version-scoped override key is matched against a dependent's range, not the installed version", tool, template)
			}
		}
	}
}

// A set whose commands leave members out names each of them with its reason, so the row does not
// read as cleared by its commands.
func TestSetNamesMembersWithoutCommand(t *testing.T) {
	f := newFixture(t)
	f.confirm = &confirmed
	f.declare("zz-h", "^1.0.0", "prod", "1.0.0")
	for _, name := range []string{"zz-ok", "zz-stray", "zz-also", "zz-moved"} {
		location := loc("zz-h/node_modules/" + name)
		f.affected(location, name, "1.0.0", "prod", "high", "zz-h")
		if name != "zz-moved" {
			f.remain(location, "range_excludes", step("override", name, location, "1.0.0", "2.0.0", "major"))
		}
	}
	f.node(loc("zz-h"), loc("zz-h/node_modules/zz-k/node_modules/zz-stray"), "zz-stray", "1.5.0", "1.5.0")
	f.node(loc("zz-h"), loc("zz-h/node_modules/zz-k/node_modules/zz-also"), "zz-also", "1.5.0", "1.5.0")
	refreshed, forced := loc("zz-h/node_modules/zz-moved"), loc("zz-h/node_modules/zz-k/node_modules/zz-moved")
	f.affected(forced, "zz-moved", "1.0.0", "prod", "high", "zz-h")
	f.rec("rec-h", "zz-h", "candidate-found", refreshed)
	f.action("child-refresh", "zz-moved", refreshed, "1.0.0", "1.1.0", "minor", "rec-h")
	f.cover(refreshed)
	f.remain(forced, "range_excludes", step("override", "zz-moved", forced, "1.0.0", "2.0.0", "major"))
	res := built(t, f.input())
	records := byID(res.Records)
	want := "Partial: these commands do not clear the whole row. No command for 3 of its 4 packages: " +
		"zz-moved (command_conflicts_earlier_row); zz-also, zz-stray (template_unverified)."
	if gap := SetCommandGap(records["set:.:override"], res.Records); gap == nil || gap.String() != want {
		t.Fatalf("gap %v, want %s", gap, want)
	}
	md, _ := Render(res.Header, res.Records)
	entry := entryLine(string(md), "set:.:override")
	line := "`npm pkg set 'overrides[zz-ok]=2.0.0'`, then `npm install --package-lock-only`. Partial: these commands do not clear the whole row. " +
		"No command for 3 of its 4 packages: `zz-moved` (`command_conflicts_earlier_row`); `zz-also`, `zz-stray` (`template_unverified`)."
	if !strings.Contains(entry, line) {
		t.Fatalf("entry %s", entry)
	}
	// A command list cut to nothing keeps the note: digest.md still prints the whole command.
	cut := records["set:.:override"]
	action := *cut.Action
	action.Commands, action.CommandsMore = nil, 2
	cut.Action = &action
	if gap := SetCommandGap(cut, res.Records); gap == nil || gap.String() != want {
		t.Fatalf("gap of a cut set %v", gap)
	}
	if gap := SetCommandGap(records["set:.:refresh"], res.Records); gap != nil {
		t.Fatalf("a set with every command has the gap %s", gap)
	}
}

// A set with no command at all names its packages by reason when the reasons differ, and keeps
// its one reason when they do not.
func TestSetWithoutCommandGroupsReasons(t *testing.T) {
	entry := func(conflict bool) (string, *CommandGap) {
		f := newFixture(t)
		f.confirm = &confirmed
		f.declare("zz-h", "^1.0.0", "prod", "1.0.0")
		stray := loc("zz-h/node_modules/zz-stray")
		f.affected(stray, "zz-stray", "1.0.0", "prod", "high", "zz-h")
		f.remain(stray, "range_excludes", step("override", "zz-stray", stray, "1.0.0", "2.0.0", "major"))
		f.node(loc("zz-h"), loc("zz-h/node_modules/zz-k/node_modules/zz-stray"), "zz-stray", "1.5.0", "1.5.0")
		if conflict {
			refreshed, forced := loc("zz-h/node_modules/zz-moved"), loc("zz-h/node_modules/zz-k/node_modules/zz-moved")
			f.affected(refreshed, "zz-moved", "1.0.0", "prod", "high", "zz-h")
			f.affected(forced, "zz-moved", "1.0.0", "prod", "high", "zz-h")
			f.rec("rec-h", "zz-h", "candidate-found", refreshed)
			f.action("child-refresh", "zz-moved", refreshed, "1.0.0", "1.1.0", "minor", "rec-h")
			f.cover(refreshed)
			f.remain(forced, "range_excludes", step("override", "zz-moved", forced, "1.0.0", "2.0.0", "major"))
		}
		res := built(t, f.input())
		md, _ := Render(res.Header, res.Records)
		return entryLine(string(md), "set:.:override"), SetCommandGap(byID(res.Records)["set:.:override"], res.Records)
	}
	mixed, gap := entry(true)
	if want := "No command for any of its 2 packages: `zz-moved` (`command_conflicts_earlier_row`); `zz-stray` (`template_unverified`)."; !strings.Contains(mixed, want) ||
		strings.Contains(mixed, "Packages:") || gap == nil || gap.String() != strings.ReplaceAll(want, "`", "") {
		t.Errorf("mixed reasons: %s, gap %v", mixed, gap)
	}
	if one, gap := entry(false); !strings.Contains(one, "No command (`template_unverified`). Packages: `zz-stray`.") || gap != nil {
		t.Errorf("one reason: %s, gap %v", one, gap)
	}
}

// R1c: a later override command never changes a copy an earlier row moves elsewhere.
func TestCrossSetCommandGuard(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-h", "^1.0.0", "prod", "1.0.0")
	refreshed, forced := loc("zz-h/node_modules/zz-x"), loc("zz-h/node_modules/zz-m/node_modules/zz-x")
	f.affected(refreshed, "zz-x", "1.0.0", "prod", "high", "zz-h")
	f.affected(forced, "zz-x", "1.0.0", "prod", "high", "zz-h")
	f.rec("rec-h", "zz-h", "candidate-found", refreshed)
	f.action("child-refresh", "zz-x", refreshed, "1.0.0", "1.1.0", "minor", "rec-h")
	f.cover(refreshed)
	f.remain(forced, "range_excludes", step("override", "zz-x", forced, "1.0.0", "2.0.0", "major"))
	res := built(t, f.input())
	records := byID(res.Records)
	if p := records["pkg:.:override:zz-x"]; len(p.Action.Commands) != 0 || p.Action.CommandReason != commandConflict {
		t.Fatalf("override member %v %s", p.Action.Commands, p.Action.CommandReason)
	}
	if r := records["pkg:.:refresh:zz-x"]; len(r.Action.Commands) == 0 {
		t.Fatal("the earlier refresh lost its command")
	}
	md, _ := Render(res.Header, res.Records)
	if !strings.Contains(string(md), "Commands withheld because they would change a copy an earlier row moves: 1.") {
		t.Fatal("run conditions do not count the withheld command")
	}
}

// R4: a set that moves a declared dependency's own copy at least as far replaces its action.
func TestSetMoveReplacesOwnAction(t *testing.T) {
	build := func(stepTarget, change string) map[string]Record {
		f := newFixture(t)
		f.confirm = &allConfirmed
		f.declare("zz-g", "^1.0.0", "prod", "1.0.3")
		f.affected(loc("zz-g"), "zz-g", "1.0.3", "prod", "high", "zz-g")
		child := loc("zz-g/node_modules/zz-o")
		f.affected(child, "zz-o", "1.0.0", "prod", "high", "zz-g")
		f.rec("rec-g", "zz-g", "unknown")
		f.remain(child, "range_excludes", step("parent-upgrade", "zz-g", loc("zz-g"), "1.0.3", stepTarget, change))
		f.remain(loc("zz-g"), "child_routes_unverified", step("refresh", "zz-g", loc("zz-g"), "1.0.3", "1.6.3", "minor"))
		return byID(built(t, f.input()).Records)
	}
	lower := build("1.5.3", "minor")
	if g := lower["dep:package.json:zz-g"]; g.Action.Target != "" || g.Action.Class != ClassRefresh || g.Clears.Via != "set:.:refresh" || lower["set:.:refresh"].Clears.Copies != 2 {
		t.Fatalf("lower own target kept: %+v clears %+v", g.Action, lower["set:.:refresh"].Clears)
	}
	higher := build("2.0.0", "major")
	if g := higher["dep:package.json:zz-g"]; g.Action.Target != "2.0.0" || g.Clears.Copies != 2 {
		t.Fatalf("higher own target: %+v %+v", g.Action, g.Clears)
	}
	if _, named := higher["pkg:.:refresh:zz-g"]; named {
		t.Fatal("the set still names the dependency")
	}
}

// R5: with an unbound runtime, a requirement every scheduled line satisfies needs no move.
func TestUnboundRuntimeRequirement(t *testing.T) {
	for _, tc := range []struct{ engines, want string }{{">=0.8", runtimeMet}, {">= 0.10.0", runtimeNeeds}, {">=18", runtimeNeeds}} {
		f := newFixture(t)
		f.declare("zz-d", "^1.0.0", "prod", "1.0.0")
		f.affected(loc("zz-d"), "zz-d", "1.0.0", "prod", "high", "zz-d")
		f.runtime("", "24.x")
		r := f.rec("rec-d", "zz-d", "candidate-found", loc("zz-d"))
		r.ReleaseEvidence = []facts.RecommendationRelease{{Package: "zz-d", Version: "1.3.0", Engines: map[string]string{"node": tc.engines}}}
		f.action("direct-upgrade", "zz-d", loc("zz-d"), "1.0.0", "1.3.0", "minor", "rec-d")
		f.cover(loc("zz-d"))
		in := f.input()
		in.RuntimeLines = map[string][]string{"node": {"0.8", "0.10", "0.12", "4", "6", "18", "20", "22", "24"}}
		d := byID(built(t, in).Records)["dep:package.json:zz-d"]
		if d.Target.RuntimeStatus != tc.want {
			t.Errorf("%s: %s, want %s", tc.engines, d.Target.RuntimeStatus, tc.want)
		}
	}
}

// An unbound Python requirement is met only when it admits every release of every released
// line; on the recommended line, a requirement admitting all or some of it needs the move.
func TestUnboundPythonRuntimeLines(t *testing.T) {
	lines := []string{"2.7", "3.6", "3.7", "3.8", "3.9", "3.10", "3.11", "3.12", "3.13", "3.14"}
	for _, tc := range []struct{ requires, want string }{
		{">=2.0", runtimeMet}, {">=3.8", runtimeNeeds}, {">=3.12.4", runtimeNeeds}, {">=3.13", runtimeExceeds}, {"~=nonsense", runtimeUnknown},
	} {
		f := newFixture(t)
		f.declare("zz-d", "^1.0.0", "prod", "1.0.0")
		f.affected(loc("zz-d"), "zz-d", "1.0.0", "prod", "high", "zz-d")
		f.runtime("", "3.12.x")
		f.cand.Runtime.Runtime = "python"
		r := f.rec("rec-d", "zz-d", "candidate-found", loc("zz-d"))
		r.ReleaseEvidence = []facts.RecommendationRelease{{Package: "zz-d", Version: "1.3.0", Engines: map[string]string{"python": tc.requires}}}
		f.action("direct-upgrade", "zz-d", loc("zz-d"), "1.0.0", "1.3.0", "minor", "rec-d")
		f.cover(loc("zz-d"))
		in := f.input()
		in.RuntimeLines = map[string][]string{"python": lines}
		d := byID(built(t, in).Records)["dep:package.json:zz-d"]
		if d.Target.RuntimeStatus != tc.want {
			t.Errorf("%s: %s, want %s", tc.requires, d.Target.RuntimeStatus, tc.want)
		}
	}
}

// R6: each residual entry carries the scope of its own left copies, and Left open prints it.
func TestResidualEntryScope(t *testing.T) {
	f := newFixture(t)
	f.declare("zz-p", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-d", "^1.0.0", "dev", "1.0.0")
	shared := loc("zz-shared")
	f.affected(shared, "zz-shared", "1.0.0", "prod", "low", "zz-p", "zz-d")
	left := loc("zz-d/node_modules/zz-left")
	f.affected(left, "zz-left", "1.0.0", "dev", "high", "zz-d")
	f.noCand = true
	res := built(t, f.input())
	d := byID(res.Records)["dep:package.json:zz-d"]
	if d.Scope != "prod" || len(d.Residual) != 1 || d.Residual[0].Scope != "dev" {
		t.Fatalf("row scope %s, entries %+v", d.Scope, d.Residual)
	}
	md, _ := Render(res.Header, res.Records)
	if !strings.Contains(string(md), "| `dep:package.json:zz-d#not_evaluated` | `zz-left` `1.0.0` | `zz-d` | 1 | high | dev |") {
		t.Fatalf("Left open does not print the entry scope:\n%s", md)
	}
}

// monorepoFixture has deep monorepo locations and long scoped names in every record kind:
// 20 declarations of apps/web-application, a refresh member at 20 locations reached by all
// of them, a vendored owner holding 20 left packages reached by all of them, and a runtime
// move with 20 long impact names.
func monorepoFixture(t *testing.T) *fixture {
	f := newFixture(t)
	f.confirm = &allConfirmed
	var controllers []string
	for i := range 20 {
		name := fmt.Sprintf("@acme-corporation/web-application-feature-%02d", i)
		f.declareIn("apps/web-application/package.json", name, "^1.0.0", "prod", "1.0.0", "apps/web-application/node_modules/"+name)
		controllers = append(controllers, name)
	}
	f.rec("rec-0", controllers[0], "candidate-found")
	var impact []string
	yes := true
	for i := range 20 {
		location := fmt.Sprintf("apps/web-application/node_modules/%s/node_modules/@acme-corporation/shared-utility-library", controllers[i])
		f.affected(location, "@acme-corporation/shared-utility-library", "1.0.0", "prod", "high", controllers...)
		f.action("child-refresh", "@acme-corporation/shared-utility-library", location, "1.0.0", "1.0.1", "patch", "rec-0")
		f.recs[0].Covered = append(f.recs[0].Covered, facts.RecommendationCopy{Location: location})
		f.cover(location)
		impact = append(impact, fmt.Sprintf("@acme-corporation/legacy-runtime-dependency-%02d", i))
		vendored := fmt.Sprintf("apps/web-application/node_modules/%s/node_modules/@acme-corporation/vendored-helper-library-%02d", controllers[0], i)
		c := f.affected(vendored, fmt.Sprintf("@acme-corporation/vendored-helper-library-%02d", i), "1.0.0", "prod", "critical", controllers...)
		c.Bundled, c.BundleOwner = &yes, "apps/web-application/node_modules/"+controllers[0]
		f.remain(vendored, "bundle_unverified")
	}
	f.runtime("", "24.x", impact...)
	return f
}

// R2: every record kind fits with deep monorepo paths and long scoped controllers; a record
// that cannot fit is reported with its own limit code.
func TestMonorepoLongPathsFit(t *testing.T) {
	res := built(t, monorepoFixture(t).input())
	kinds := map[string]bool{}
	for _, r := range res.Records {
		line, _ := EncodeRecord(r)
		kinds[r.Kind] = true
		if r.Kind == KindPackage {
			t.Logf("package record %d bytes; locations_more %v, controllers_more %d", len(line), r.EcosystemDetail["locations_more"], r.Package.ControllersMore)
			if r.EcosystemDetail["locations_more"] == nil {
				t.Error("the package record needed no byte fit")
			}
		}
	}
	if len(kinds) != 5 {
		t.Fatalf("kinds %v", kinds)
	}
	r := rowRecord(1, KindRuntime, ClassRuntime, func(r *Record) { r.Notes = make([]string, 3000) })
	if fitRecord(&r) {
		t.Fatal("an uncuttable record fits")
	}
}

// Review P1 of 09: through the placement, two copies of one package cleared by the set's two
// moves each carry the target of their own move, not one target for the package or the
// declared dependency's.
func TestCopyTargetPerMove(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-a", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-b", "^1.0.0", "prod", "1.0.0")
	one, two := loc("zz-a/node_modules/zz-debug"), loc("zz-b/node_modules/zz-debug")
	f.affected(one, "zz-debug", "2.2.0", "prod", "high", "zz-a")
	f.affected(two, "zz-debug", "3.2.6", "prod", "high", "zz-b")
	f.rec("rec-a", "zz-a", "candidate-found", one)
	f.rec("rec-b", "zz-b", "candidate-found", two)
	f.action("child-refresh", "zz-debug", one, "2.2.0", "3.1.0", "major", "rec-a")
	f.action("child-refresh", "zz-debug", two, "3.2.6", "3.2.7", "patch", "rec-b")
	f.cover(one, two)
	res := built(t, f.input())
	targets := map[string]string{}
	for _, c := range res.Copies {
		targets[c.Location] = c.ClearedBy + " " + c.Target
	}
	if targets[one] != "set:.:refresh 3.1.0" || targets[two] != "set:.:refresh 3.2.7" {
		t.Fatalf("copy targets %v", targets)
	}
}
