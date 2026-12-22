package digest

import (
	"fmt"
	"maps"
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
	}
	// A member directory stands unquoted in the command, so only a plain one is named.
	for member, plain := range map[string]bool{"packages/zz-m": true, "packages/@zz_scope/m.1": true,
		"packages/zz m": false, "packages/zz;touch zz-x": false, "packages/$(zz)": false, "packages/`zz`": false,
		"packages/zz'm": false, "-zz": false, "packages/zz...": false, "packages/....": false,
		"packages/zz...m": true, "packages/zz^": false, "!packages/zz": false, "packages/{zz}": false, "packages/zz[zz]": false} {
		cc := pnpmContext("11.25.0", true, none)
		s := &subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: member + "/package.json"}
		install, installReason := cc.installCommand(s, "1.2.0", ".")
		remove, removeReason := cc.removeCommand(s, ".")
		if plain {
			if !slices.Equal(install, []string{"pnpm add --filter ./" + member + " zz-a@1.2.0"}) || !slices.Equal(remove, []string{"pnpm remove --filter ./" + member + " zz-a"}) {
				t.Errorf("member %q: %v %v", member, install, remove)
			}
		} else if install != nil || remove != nil || installReason != commandUnverified || removeReason != commandUnverified {
			t.Errorf("member %q: %v %q, %v %q", member, install, installReason, remove, removeReason)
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

	for _, tc := range []struct {
		name     string
		existing map[string]string
		moves    [][2]string
		want     []string
	}{
		{"existing overrides are kept, keys and values", map[string]string{"zz-old": "1.2.3", "zz-p>zz-q": ">=2.0.0 <3", "@zz-scope/d@1.0.0": "1.0.4"},
			[][2]string{{"zz-a", "1.0.1"}}, pnpmSet(`{"@zz-scope/d@1.0.0":"1.0.4","zz-a":"1.0.1","zz-old":"1.2.3","zz-p>zz-q":">=2.0.0 <3"}`)},
		{"the same key with the same value", map[string]string{"zz-a": "1.0.1"}, [][2]string{{"zz-a", "1.0.1"}}, pnpmSet(`{"zz-a":"1.0.1"}`)},
		{"the same key with another value", map[string]string{"zz-a": "1.0.0"}, [][2]string{{"zz-a", "1.0.1"}}, nil},
		{"a version-scoped key for the name", map[string]string{"zz-a@1.0.0": "1.0.1"}, [][2]string{{"zz-a", "2.0.0"}}, nil},
		{"a parent>name key for the name", map[string]string{"zz-p>zz-a": "1.0.1"}, [][2]string{{"zz-a", "2.0.0"}}, nil},
		{"a range key for the name", map[string]string{"zz-a@>=1.0.0 <1.6.0": ">=1.6.0"}, [][2]string{{"zz-a", "2.0.0"}}, nil},
		{"a range key with alternatives for the name", map[string]string{"zz-a@<1 || >2 <3": "3.0.0"}, [][2]string{{"zz-a", "3.0.0"}}, nil},
		{"a parent>name key with ranges for the name", map[string]string{"zz-p@>1>@zz-scope/a@>=1.0.0 <1.6.0": "1.6.0"}, [][2]string{{"@zz-scope/a", "2.0.0"}}, nil},
		{"range keys for other names are kept", map[string]string{"zz-o@>=1.0.0 <1.6.0": ">=1.6.0", "zz-a@>=1 <2>zz-q": "1.0.0"},
			[][2]string{{"zz-a", "1.0.1"}}, pnpmSet(`{"zz-a":"1.0.1","zz-a@>=1 <2>zz-q":"1.0.0","zz-o@>=1.0.0 <1.6.0":">=1.6.0"}`)},
		{"a scoped name keeps its own key", map[string]string{"@zz-scope/a": "1.0.0"}, [][2]string{{"zz-a", "2.0.0"}}, pnpmSet(`{"@zz-scope/a":"1.0.0","zz-a":"2.0.0"}`)},
		{"a link value", map[string]string{"zz-o": "link:../zz-o"}, [][2]string{{"zz-a", "1.0.1"}}, nil},
		{"an alias value", map[string]string{"zz-o": "npm:zz-p@1.0.0"}, [][2]string{{"zz-a", "1.0.1"}}, nil},
		{"a removal value", map[string]string{"zz-o": "-"}, [][2]string{{"zz-a", "1.0.1"}}, nil},
		{"a value that is not a scalar", map[string]string{"zz-o": ""}, [][2]string{{"zz-a", "1.0.1"}}, nil},
		{"every character a range needs", map[string]string{"@zz-scope/o@^1.0.0-rc.1+b.2 || ~2": ">=1.0.0 <2 || 1.0 - 1.2 || =3.*"},
			[][2]string{{"zz-a", "1.0.1"}}, pnpmSet(`{"@zz-scope/o@^1.0.0-rc.1+b.2 || ~2":">=1.0.0 <2 || 1.0 - 1.2 || =3.*","zz-a":"1.0.1"}`)},
		{"a backtick after an alternative that matches", map[string]string{"zz-o": "* || `; zz; `"}, [][2]string{{"zz-a", "1.0.1"}}, nil},
		{"the same in a name@range key", map[string]string{"zz-o@* || `; zz; `": "1.0.0"}, [][2]string{{"zz-a", "1.0.1"}}, nil},
		{"a command substitution", map[string]string{"zz-o": "* || $(zz)"}, [][2]string{{"zz-a", "1.0.1"}}, nil},
		{"a separator", map[string]string{"zz-o": "* || zz;zz"}, [][2]string{{"zz-a", "1.0.1"}}, nil},
		{"a line separator", map[string]string{"zz-o": "1.0.0\u2028<2"}, [][2]string{{"zz-a", "1.0.1"}}, nil},
		{"the lock's overrides not known", nil, [][2]string{{"zz-a", "1.0.1"}}, nil},
	} {
		cc := pnpmContext("11.25.0", false, tc.existing)
		got, reason := cc.overrideCommands(tc.moves)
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

// TestPnpmOverrideLineBound: a project's existing overrides are copied into every member's
// command, so a large map gives the member and its set no command instead of a package record
// too large for the digest. A line at the bound still fits its record.
func TestPnpmOverrideLineBound(t *testing.T) {
	line := func(overrides map[string]string) int {
		merged := maps.Clone(overrides)
		merged["zz-x"] = "2.0.1"
		text, _ := pnpmOverrideLine(merged)
		return len(text)
	}
	large := map[string]string{}
	for i := range 100 {
		large[fmt.Sprintf("@zz-scope/zz-kept-%03d", i)] = "1.2.3"
	}
	// Short names have the most quotes per byte, each of them escaped in the record.
	atBound := map[string]string{}
	for i := 0; line(atBound) < maxPnpmOverrideLine-30; i++ {
		atBound[fmt.Sprintf("z%d", i)] = "1"
	}
	atBound["zz-pad"] = "1"
	atBound["zz-pad"] += strings.Repeat("0", maxPnpmOverrideLine-line(atBound))
	over := maps.Clone(atBound)
	over["zz-pad"] += "0"
	for _, tc := range []struct {
		name      string
		overrides map[string]string
		command   bool
	}{{"100 scoped entries", large, false}, {"at the bound", atBound, true}, {"one byte over", over, false}} {
		f := newFixture(t)
		f.declare("zz-h", "^1.0.0", "prod", "1.0.0")
		x := loc("zz-h/node_modules/zz-x")
		f.affected(x, "zz-x", "1.0.0", "prod", "high", "zz-h")
		f.rec("rec-h", "zz-h", "unknown")
		f.remain(x, "range_excludes", step("override", "zz-x", x, "1.0.0", "2.0.1", "major"))
		records := byID(built(t, pnpmFixture(f, tc.overrides)).Records)
		for _, id := range []string{"set:.:override", "pkg:.:override:zz-x"} {
			a := records[id].Action
			// A set's own line may be cut from its record; digest.md rebuilds it.
			has := len(a.Commands) > 0 || a.CommandsMore > 0
			if has != tc.command || !has && a.CommandReason != commandUnverified {
				t.Errorf("%s, %s (%d bytes): %d commands, reason %q", tc.name, id, line(tc.overrides), len(a.Commands), a.CommandReason)
			}
		}
	}
}

// TestHostileFieldsReachNoCommand puts a backtick, which digest.md prints as a single quote, in
// every field of the project that reaches a command, for each tool, and builds and renders the
// digest: no command holds the text, and every printed command equals its record.
func TestHostileFieldsReachNoCommand(t *testing.T) {
	const hostile = "`; zz-run; `"
	for _, tool := range []string{"npm", "pnpm", "yarn"} {
		for field, text := range map[string][4]string{
			// name of the installed row, its target, its member directory, an existing override value
			"none":     {"zz-a", "1.2.0", "packages/zz-m", "* || 2"},
			"name":     {"zz-a" + hostile, "1.2.0", "packages/zz-m", "2"},
			"target":   {"zz-a", "1.2.0-" + hostile, "packages/zz-m", "2"},
			"member":   {"zz-a", "1.2.0", "packages/" + hostile, "2"},
			"override": {"zz-a", "1.2.0", "packages/zz-m", "* || " + hostile},
		} {
			t.Run(tool+" "+field, func(t *testing.T) {
				f := newFixture(t)
				f.confirm = &confirmed
				f.project.Tool = model.Tool{Name: tool, Version: map[string]string{"npm": "12.2.0", "pnpm": "11.25.0", "yarn": "4.19.0"}[tool]}
				name, target := text[0], text[1]
				f.declare("zz-h", "^1.0.0", "prod", "1.0.0")
				f.declareIn(text[2]+"/package.json", name, "^1.0.0", "prod", "1.0.0", loc(name))
				f.affected(loc(name), name, "1.0.0", "prod", "high", name)
				f.rec("rec-a", name, "candidate-found", loc(name))
				f.action("controller-upgrade", name, loc(name), "1.0.0", target, "minor", "rec-a")
				f.cover(loc(name))
				// An override member and a refresh member of the same name and target.
				forced, refreshed := loc("zz-h/node_modules/x"+name), loc("zz-h/node_modules/y"+name)
				f.affected(forced, "x"+name, "1.0.0", "prod", "high", "zz-h")
				f.affected(refreshed, "y"+name, "1.0.0", "prod", "high", "zz-h")
				f.rec("rec-h", "zz-h", "candidate-found", refreshed)
				f.action("child-refresh", "y"+name, refreshed, "1.0.0", target, "minor", "rec-h")
				f.cover(refreshed)
				f.remain(forced, "range_excludes", step("override", "x"+name, forced, "1.0.0", target, "minor"))
				in := f.input()
				in.Projects[0].PNPMOverrides = map[string]string{"zz-o": text[3], "zz-p@" + text[3]: "1.0.0"}
				in.Projects[0].YarnLock, in.Projects[0].YarnLine = tool == "yarn", 4
				res := built(t, in)
				md, _ := Render(res.Header, res.Records)
				commands := 0
				for _, r := range res.Records {
					for _, a := range []*Action{r.Action, r.Fallback} {
						if a == nil {
							continue
						}
						for _, command := range a.Commands {
							commands++
							if strings.Contains(command, "zz-run") {
								t.Errorf("%s has the command %q", r.ID, command)
							}
							if r.Kind != KindPackage && !strings.Contains(string(md), "`"+command+"`") {
								t.Errorf("%s: digest.md does not print %q", r.ID, command)
							}
						}
					}
				}
				if field == "none" && commands == 0 {
					t.Error("the plain project has no command")
				}
			})
		}
	}
}

// TestSettleCommands is the last check on records whose templates did not refuse the text: every
// place a record holds commands, the set of a withheld member, and a record that fits only
// without its commands.
func TestSettleCommands(t *testing.T) {
	for _, text := range []string{"zz `x`", "zz \\| x", "zz\nx", "zz\x00x", "zz\u00a0x", "zz\u200bx", "zz\u2028x", "zz\xffx"} {
		records := []Record{
			{Kind: KindDependency, ID: "dep", Action: &Action{Commands: []string{"zz ok", text}}, Fallback: &Action{Commands: []string{text}}},
			{Kind: KindDependency, ID: "fine", Action: &Action{Commands: []string{"zz 'a|b' <2 $x"}}, Fallback: &Action{Commands: []string{"zz ok"}}},
			{Kind: KindSet, ID: "set", Action: &Action{Commands: []string{"zz ok"}, CommandsMore: 2}},
			{Kind: KindSet, ID: "other", Action: &Action{Commands: []string{"zz ok"}}},
			{Kind: KindPackage, ID: "pkg", Action: &Action{Commands: []string{text}}, Package: &PackageMove{SetID: "set"}},
			{Kind: KindPackage, ID: "pkg2", Action: &Action{Commands: []string{"zz ok"}}, Package: &PackageMove{SetID: "other"}},
		}
		if failure := settleCommands(records); failure != "" {
			t.Fatal(failure)
		}
		withheld := func(a *Action) bool {
			return a.Commands == nil && a.CommandsMore == 0 && a.CommandReason == commandUnverified
		}
		if !withheld(records[0].Action) || !withheld(records[0].Fallback) || !withheld(records[2].Action) || !withheld(records[4].Action) {
			t.Errorf("%q kept a command: %+v", text, records)
		}
		for _, a := range []*Action{records[1].Action, records[1].Fallback, records[3].Action, records[5].Action} {
			if len(a.Commands) != 1 || a.CommandReason != "" {
				t.Errorf("%q withheld another record's command: %+v", text, a)
			}
		}
	}
	long := strings.Repeat("z", RecordLimit)
	records := []Record{
		{Kind: KindPackage, ID: "pkg", Action: &Action{Commands: []string{long}}, Package: &PackageMove{SetID: "set"}},
		{Kind: KindSet, ID: "set", Action: &Action{Commands: []string{"zz ok"}}},
	}
	if failure := settleCommands(records); failure != "" || records[0].Action.CommandReason != commandUnverified || records[1].Action.CommandReason != commandUnverified {
		t.Errorf("a record that fits without its command: %q %+v", failure, records)
	}
	if failure := settleCommands([]Record{{Kind: KindPackage, ID: "pkg" + long, Action: &Action{Commands: []string{"zz ok"}}}}); failure == "" {
		t.Error("a record that never fits did not fail")
	}
}

// TestWithheldSetNamesItsMember: when one member's record does not fit with its command, the set
// has no command, and its entry names that member instead of reading as if every member failed.
func TestWithheldSetNamesItsMember(t *testing.T) {
	long := "zz-" + strings.Repeat("l", 37)
	for _, tc := range []struct {
		name  string
		stray bool
		want  string
	}{
		{"one member", false, "No command for the set, because the command of `" + long + "` was withheld (`template_unverified`). " +
			"Its other packages keep their own commands in their records. " +
			"Do not run those one after another: each replaces the whole overrides map, so only the last one's key stays."},
		{"another member had none before", true, "No command for the set, because the command of at least one of `" + long + "`, `zz-stray` was withheld (`template_unverified`). "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			dir := strings.Repeat("d", map[bool]int{false: 480, true: 420}[tc.stray])
			f.declareIn(dir+"/package.json", "zz-h", "^1.0.0", "prod", "1.0.0", loc("zz-h"))
			for _, name := range []string{"zz-a", long} {
				at := loc("zz-h/node_modules/" + name)
				f.affected(at, name, "1.0.0", "prod", "high", "zz-h")
				f.remain(at, "range_excludes", step("override", name, at, "1.0.0", "2.0.0", "major"))
			}
			if tc.stray {
				at := loc("zz-h/node_modules/zz-stray")
				f.affected(at, "zz-stray", "1.0.0", "prod", "high", "zz-h")
				f.remain(at, "range_excludes", step("override", "zz-stray", at, "1.0.0", "2.0.0", "major"))
				f.node(loc("zz-h"), loc("zz-h/node_modules/zz-k/node_modules/zz-stray"), "zz-stray", "1.5.0", "1.5.0")
			}
			var res Result
			// The size at which the longer name no longer fits and the shorter one does.
			for entries := 20; entries < 120; entries++ {
				overrides := map[string]string{}
				for i := range entries {
					overrides[fmt.Sprintf("zz-kept-%03d", i)] = "1.2.3"
				}
				in := pnpmFixture(f, overrides)
				in.Findings.Projects[0].Dir, in.Findings.Remediation.Projects[0].Dir = dir, dir
				in.Copies[0].Dir, in.Candidates[0].Dir = dir, dir
				res = Build(in)
				if res.Unbalanced != "" {
					t.Fatal(res.Unbalanced)
				}
				if len(byID(res.Records)["pkg:"+dir+":override:"+long].Action.Commands) == 0 {
					break
				}
			}
			records := byID(res.Records)
			set, short := records["set:"+dir+":override"], records["pkg:"+dir+":override:zz-a"]
			if len(set.Action.Commands) != 0 || len(short.Action.Commands) != 2 {
				t.Fatalf("set %v, other member %v", set.Action.Commands, short.Action.Commands)

			}
			md, _ := Render(res.Header, res.Records)
			if entry := entryLine(string(md), set.ID); !strings.Contains(entry, tc.want) || !strings.Contains(entry, "Packages: ") {
				t.Errorf("entry %s", entry)
			}
			if gap := SetCommandGap(set, res.Records); gap == nil || !strings.Contains(gap.String(), strings.ReplaceAll(tc.want, "`", "")) {
				t.Errorf("gap %v", gap)
			}
		})
	}
}

// TestSettleKeepsListsAndFallbacks: the size rule withholds the fallback's commands too, and a
// record whose commands are withheld keeps every list that fits without them.
func TestSettleKeepsListsAndFallbacks(t *testing.T) {
	long := strings.Repeat("z", RecordLimit)
	refs := func() *Cleared { return &Cleared{Copies: 2, Refs: []string{"c-1", "c-2"}} }
	records := []Record{
		{Kind: KindDependency, ID: "fallback", Clears: refs(), Action: &Action{Commands: []string{"zz ok"}}, Fallback: &Action{Commands: []string{long}}},
		{Kind: KindDependency, ID: "only-fallback", Clears: refs(), Action: &Action{CommandReason: commandNoClass}, Fallback: &Action{Commands: []string{long}}},
		{Kind: KindPackage, ID: "pkg", Clears: refs(), Action: &Action{Commands: []string{long}}, Package: &PackageMove{SetID: "set", Controllers: []string{"zz-c"}, Moves: []Move{{}}},
			EcosystemDetail: map[string]any{"locations": []string{"node_modules/zz-a"}}},
	}
	if failure := settleCommands(records); failure != "" {
		t.Fatal(failure)
	}
	for _, r := range records {
		if len(r.Clears.Refs) != 2 || r.Clears.More != 0 {
			t.Errorf("%s lost its refs: %+v", r.ID, r.Clears)
		}
		for _, a := range []*Action{r.Action, r.Fallback} {
			if a != nil && len(a.Commands) != 0 {
				t.Errorf("%s keeps a command", r.ID)
			}
		}
	}
	if reason := records[1].Action.CommandReason; reason != commandNoClass || records[1].Fallback.CommandReason != commandUnverified {
		t.Errorf("reasons %q %q", reason, records[1].Fallback.CommandReason)
	}
	if p := records[2]; len(p.EcosystemDetail["locations"].([]string)) != 1 || len(p.Package.Controllers) != 1 || len(p.Package.Moves) != 1 {
		t.Errorf("the package record lost a list: %+v", p)
	}
	// A record that fits with its command once its lists are cut keeps the command.
	many := make([]string, 400)
	for i := range many {
		many[i] = "c-0123456789"
	}
	kept := []Record{{Kind: KindDependency, ID: "dep", Clears: &Cleared{Refs: many}, Action: &Action{Commands: []string{"zz ok"}}}}
	if failure := settleCommands(kept); failure != "" || len(kept[0].Action.Commands) != 1 || kept[0].Clears.More == 0 {
		t.Errorf("a trimmed record: %q %+v", failure, kept[0].Action)
	}
}
