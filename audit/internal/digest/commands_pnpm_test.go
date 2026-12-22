package digest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// pnpmContext is a pnpm project's command context on the recorded table.
func pnpmContext(version string, workspace bool, overrides map[string]string) commandContext {
	return commandContext{tool: "pnpm", version: version, workspace: workspace, confirmations: confirmed,
		declared: map[string]bool{"zz-declared": true}, overrides: overrides}
}

const pnpmInstallLock = "pnpm install --lockfile-only"

func pnpmSet(json string) []string {
	return []string{"pnpm config set --location=project --json overrides '" + json + "'", pnpmInstallLock}
}

// TestPnpmCommands covers specification 25: the pnpm templates on the recorded majors, the
// refresh refusal for a declared name, and the override map merged with the lock's overrides.
func TestPnpmCommands(t *testing.T) {
	none := map[string]string{}
	for _, version := range []string{"11.25.0", "12.23.0"} {
		cc := pnpmContext(version, false, none)
		s := &subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}
		if got, reason := cc.installCommand(s, "1.2.0", "."); !slices.Equal(got, []string{"pnpm add zz-a@1.2.0"}) {
			t.Errorf("%s install %v %q", version, got, reason)
		}
		if got, reason := cc.removeCommand(s, "."); !slices.Equal(got, []string{"pnpm remove zz-a"}) {
			t.Errorf("%s remove %v %q", version, got, reason)
		}
		if got, reason := cc.refreshCommand([]string{"zz-b", "@zz-scope/c", "zz-b"}); !slices.Equal(got, []string{"pnpm update @zz-scope/c zz-b"}) {
			t.Errorf("%s refresh %v %q", version, got, reason)
		}
		if got, reason := pnpmContext(version, true, none).refreshCommand([]string{"zz-b"}); !slices.Equal(got, []string{"pnpm update -r zz-b"}) {
			t.Errorf("%s workspace refresh %v %q", version, got, reason)
		}
		if got, reason := cc.overrideCommands([][2]string{{"zz-a.js", "1.0.1"}, {"@zz-scope/c", "2.0.0"}, {"bad name!", "1.0.0"}}); !slices.Equal(got, pnpmSet(`{"@zz-scope/c":"2.0.0","zz-a.js":"1.0.1"}`)) {
			t.Errorf("%s override %v %q", version, got, reason)
		}
		// The version-scoped key reaches every dependent whose range admits the version, so it
		// is not confirmed for pnpm.
		if got, reason := cc.scopedOverrideCommands([]OverrideMove{{Name: "zz-a", From: "1.0.0", To: "2.0.0"}}); got != nil || reason != commandUnverified {
			t.Errorf("%s scoped override %v %q", version, got, reason)
		}
	}
	for _, version := range []string{"10.20.0", "13.0.0", ""} {
		cc := pnpmContext(version, false, none)
		s := &subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}
		_, install := cc.installCommand(s, "1.2.0", ".")
		_, remove := cc.removeCommand(s, ".")
		_, refresh := cc.refreshCommand([]string{"zz-b"})
		_, override := cc.overrideCommands([][2]string{{"zz-b", "1.0.1"}})
		if install != commandUnverified || remove != commandUnverified || refresh != commandUnverified || override != commandUnverified {
			t.Errorf("pnpm %q: %q %q %q %q", version, install, remove, refresh, override)
		}
	}

	pnpm11 := pnpmContext("11.25.0", false, none)
	for _, tc := range []struct {
		name  string
		names []string
		ctx   commandContext
	}{
		{"a declared name among them", []string{"zz-b", "zz-declared"}, pnpm11},
		{"declared names not known", []string{"zz-b"}, commandContext{tool: "pnpm", version: "11.25.0", confirmations: confirmed}},
		{"no valid name", []string{"bad name!"}, pnpm11},
	} {
		if got, reason := tc.ctx.refreshCommand(tc.names); got != nil || reason != commandUnverified {
			t.Errorf("refresh, %s: %v %q", tc.name, got, reason)
		}
	}

	scoped := Confirmations{"pnpm": {TemplateOverrideScoped: {11}}}
	for _, tc := range []struct {
		name     string
		existing map[string]string
		moves    [][2]string
		scoped   []OverrideMove
		want     []string
	}{
		{"existing overrides are kept, keys and values", map[string]string{"zz-old": "1.2.3", "zz-p>zz-q": ">=2.0.0 <3", "@zz-scope/d@1.0.0": "1.0.4"},
			[][2]string{{"zz-a", "1.0.1"}}, nil, pnpmSet(`{"@zz-scope/d@1.0.0":"1.0.4","zz-a":"1.0.1","zz-old":"1.2.3","zz-p>zz-q":">=2.0.0 <3"}`)},
		{"the same key with the same value", map[string]string{"zz-a": "1.0.1"}, [][2]string{{"zz-a", "1.0.1"}}, nil, pnpmSet(`{"zz-a":"1.0.1"}`)},
		{"the same key with another value", map[string]string{"zz-a": "1.0.0"}, [][2]string{{"zz-a", "1.0.1"}}, nil, nil},
		{"a version-scoped key for the name", map[string]string{"zz-a@1.0.0": "1.0.1"}, [][2]string{{"zz-a", "2.0.0"}}, nil, nil},
		{"a parent>name key for the name", map[string]string{"zz-p>zz-a": "1.0.1"}, [][2]string{{"zz-a", "2.0.0"}}, nil, nil},
		{"a scoped name keeps its own key", map[string]string{"@zz-scope/a": "1.0.0"}, [][2]string{{"zz-a", "2.0.0"}}, nil, pnpmSet(`{"@zz-scope/a":"1.0.0","zz-a":"2.0.0"}`)},
		{"a link value", map[string]string{"zz-o": "link:../zz-o"}, [][2]string{{"zz-a", "1.0.1"}}, nil, nil},
		{"an alias value", map[string]string{"zz-o": "npm:zz-p@1.0.0"}, [][2]string{{"zz-a", "1.0.1"}}, nil, nil},
		{"a removal value", map[string]string{"zz-o": "-"}, [][2]string{{"zz-a", "1.0.1"}}, nil, nil},
		{"a value that is not a scalar", map[string]string{"zz-o": ""}, [][2]string{{"zz-a", "1.0.1"}}, nil, nil},
		{"the lock's overrides not known", nil, [][2]string{{"zz-a", "1.0.1"}}, nil, nil},
		{"the version-scoped form where confirmed", map[string]string{"zz-o": "1.0.0"}, nil,
			[]OverrideMove{{Name: "zz-a", From: "1.0.0", To: "2.0.0"}, {Name: "zz-a", From: "1.1.0", To: "2.0.0"}}, pnpmSet(`{"zz-a@1.0.0":"2.0.0","zz-a@1.1.0":"2.0.0","zz-o":"1.0.0"}`)},
		{"a version-scoped existing key for another version", map[string]string{"zz-a@0.9.0": "0.9.5"}, nil,
			[]OverrideMove{{Name: "zz-a", From: "1.0.0", To: "2.0.0"}}, nil},
	} {
		cc := pnpmContext("11.25.0", false, tc.existing)
		var got []string
		var reason string
		if tc.scoped != nil {
			cc.confirmations = scoped
			got, reason = cc.scopedOverrideCommands(tc.scoped)
		} else {
			got, reason = cc.overrideCommands(tc.moves)
		}
		if !slices.Equal(got, tc.want) || (tc.want == nil) != (reason == commandUnverified) {
			t.Errorf("override, %s: %v %q, want %v", tc.name, got, reason, tc.want)
		}
	}

	line, ok := mergePnpmOverrides([]string{pnpmSet(`{"zz-a":"1.0.1","zz-o":"1.0.0"}`)[0], pnpmSet(`{"zz-b":"2.0.0","zz-o":"1.0.0"}`)[0]})
	if !ok || line != pnpmSet(`{"zz-a":"1.0.1","zz-b":"2.0.0","zz-o":"1.0.0"}`)[0] {
		t.Errorf("merge %q %v", line, ok)
	}
	if _, ok := mergePnpmOverrides([]string{pnpmSet(`{"zz-a":"1.0.1"}`)[0], pnpmSet(`{"zz-a":"1.0.2"}`)[0]}); ok {
		t.Error("two values for one key merged")
	}
	if _, ok := mergePnpmOverrides([]string{"npm pkg set 'overrides[zz-a]=1.0.1'"}); ok {
		t.Error("another template's line merged")
	}
}

// pnpmFixture makes a fixture a pnpm project on the recorded table whose lock records the
// given overrides.
func pnpmFixture(f *fixture, overrides map[string]string) Input {
	f.project.Tool = model.Tool{Name: "pnpm", Version: "11.25.0"}
	f.confirm = &confirmed
	in := f.input()
	in.Projects[0].PNPMOverrides = overrides
	return in
}

// TestPnpmOverrideSet checks the builder: an override set gets one config set line for all its
// members with the lock's overrides kept, a refresh set names no declared package, and a set
// whose line was cut to fit its record prints its whole command in digest.md.
func TestPnpmOverrideSet(t *testing.T) {
	f := newFixture(t)
	f.declare("zz-h", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-r", "^1.0.0", "prod", "1.0.0")
	x, y := loc("zz-h/node_modules/zz-x"), loc("zz-h/node_modules/zz-y")
	f.affected(x, "zz-x", "1.0.0", "prod", "high", "zz-h")
	f.affected(y, "zz-y", "1.1.0", "prod", "high", "zz-h")
	f.rec("rec-h", "zz-h", "unknown")
	f.remain(x, "range_excludes", step("override", "zz-x", x, "1.0.0", "2.0.1", "major"))
	f.remain(y, "range_excludes", step("override", "zz-y", y, "1.1.0", "1.1.4", "patch"))
	f.affected(loc("zz-r"), "zz-r", "1.0.0", "prod", "high", "zz-r")
	child := loc("zz-r/node_modules/zz-c")
	f.affected(child, "zz-c", "1.0.0", "prod", "high", "zz-r")
	f.rec("rec-r", "zz-r", "candidate-found", loc("zz-r"), child)
	f.action("child-refresh", "zz-r", loc("zz-r"), "1.0.0", "1.0.2", "patch", "rec-r")
	f.action("child-refresh", "zz-c", child, "1.0.0", "1.0.3", "patch", "rec-r")
	f.cover(loc("zz-r"), child)
	records := byID(built(t, pnpmFixture(f, map[string]string{"zz-kept": "3.0.0"})).Records)
	set := records["set:.:override"]
	if want := pnpmSet(`{"zz-kept":"3.0.0","zz-x":"2.0.1","zz-y":"1.1.4"}`); !slices.Equal(set.Action.Commands, want) || !set.Action.ManifestEdit {
		t.Errorf("override set %v, manifest_edit %v", set.Action.Commands, set.Action.ManifestEdit)
	}
	if p := records["pkg:.:override:zz-x"]; !slices.Equal(p.Action.Commands, pnpmSet(`{"zz-kept":"3.0.0","zz-x":"2.0.1"}`)) {
		t.Errorf("override member %v", p.Action.Commands)
	}
	refresh := records["set:.:refresh"]
	if !slices.Equal(refresh.Action.Commands, []string{"pnpm update zz-c"}) {
		t.Errorf("refresh set %v %q", refresh.Action.Commands, refresh.Action.CommandReason)
	}
	if p := records["pkg:.:refresh:zz-r"]; p.Action == nil || len(p.Action.Commands) != 0 || p.Action.CommandReason != commandUnverified {
		t.Errorf("declared refresh member %+v", p.Action)
	}
	collide := newFixture(t)
	collide.declare("zz-h", "^1.0.0", "prod", "1.0.0")
	collide.affected(x, "zz-x", "1.0.0", "prod", "high", "zz-h")
	collide.rec("rec-h", "zz-h", "unknown")
	collide.remain(x, "range_excludes", step("override", "zz-x", x, "1.0.0", "2.0.1", "major"))
	if set := byID(built(t, pnpmFixture(collide, map[string]string{"zz-x": "1.0.0"})).Records)["set:.:override"]; len(set.Action.Commands) != 0 || set.Action.CommandReason != commandUnverified {
		t.Errorf("colliding override set %v %q", set.Action.Commands, set.Action.CommandReason)
	}

	res := built(t, pnpmFixture(longSetFixture(t), map[string]string{}))
	override := byID(res.Records)["set:.:override"]
	if override.Action.CommandsMore == 0 {
		t.Fatal("fixture commands were not cut")
	}
	md, _ := Render(res.Header, res.Records)
	entry := entryLine(string(md), override.ID)
	if strings.Count(entry, "pnpm config set") != 1 || !strings.HasSuffix(entry, "`"+pnpmInstallLock+"`.") {
		t.Fatalf("the override set's whole command is not one config set: %.300s", entry)
	}
	for i := range 120 {
		if !strings.Contains(entry, fmt.Sprintf(`"@zz-scope-name/zz-forced-name-%03d":"1.0.1"`, i)) {
			t.Fatalf("the whole command lacks member %d", i)
		}
	}
}

// TestPnpmRefreshDeclaredNames checks the declared names of a pnpm refresh set through the
// builder. A name that only the lockfile graph shows declared (a member manifest's declaration
// with no installed copy, an edge from a workspace member) keeps template_unverified and is left
// out of the set's command; without the graph no names are known and nothing gets a command.
func TestPnpmRefreshDeclaredNames(t *testing.T) {
	refresh := func() *fixture {
		f := newFixture(t)
		f.declare("zz-r", "^1.0.0", "prod", "1.0.0")
		var children []string
		for _, name := range []string{"zz-c", "zz-d", "zz-e"} {
			child := loc("zz-r/node_modules/" + name)
			f.affected(child, name, "1.0.0", "prod", "high", "zz-r")
			children = append(children, child)
		}
		f.rec("rec-r", "zz-r", "candidate-found", children...)
		for i, name := range []string{"zz-c", "zz-d", "zz-e"} {
			f.action("child-refresh", name, children[i], "1.0.0", "1.0.3", "patch", "rec-r")
		}
		f.cover(children...)
		return f
	}
	f := refresh()
	f.graph.Nodes["packages/zz-m"] = facts.Node{Location: "packages/zz-m", Name: "zz-m", Version: "1.0.0", Member: "packages/zz-m"}
	f.graph.Edges = append(f.graph.Edges,
		facts.Edge{Manifest: "packages/zz-m/package.json", Name: "zz-c", Range: "^1.0.0", Kind: "prod"},
		facts.Edge{From: "packages/zz-m", Name: "zz-d", Range: "^1.0.0", Kind: "prod"})
	records := byID(built(t, pnpmFixture(f, map[string]string{})).Records)
	if set := records["set:.:refresh"]; set.Action == nil || !slices.Equal(set.Action.Commands, []string{"pnpm update zz-e"}) {
		t.Errorf("refresh set %+v", set.Action)
	}
	for name, want := range map[string][]string{"zz-c": nil, "zz-d": nil, "zz-e": {"pnpm update zz-e"}} {
		p := records["pkg:.:refresh:"+name]
		if p.Action == nil || !slices.Equal(p.Action.Commands, want) || (want == nil) != (p.Action.CommandReason == commandUnverified) {
			t.Errorf("refresh member %s %+v", name, p.Action)
		}
	}

	in := pnpmFixture(refresh(), map[string]string{})
	in.Projects[0].Graph = nil
	records = byID(built(t, in).Records)
	if set := records["set:.:refresh"]; set.Action == nil || len(set.Action.Commands) != 0 || set.Action.CommandReason != commandUnverified {
		t.Errorf("refresh set without the lockfile graph %+v", set.Action)
	}
	for _, name := range []string{"zz-c", "zz-d", "zz-e"} {
		if p := records["pkg:.:refresh:"+name]; p.Action == nil || len(p.Action.Commands) != 0 || p.Action.CommandReason != commandUnverified {
			t.Errorf("refresh member %s without the lockfile graph %+v", name, p.Action)
		}
	}
}
