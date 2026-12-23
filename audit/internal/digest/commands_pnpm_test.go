package digest

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// pnpmBuilderInput is a one-project pnpm 12 input from a fixture, with the project's saved peers.
func pnpmBuilderInput(f *fixture, peers *PnpmDeclarations) Input {
	f.project.Ecosystem, f.project.Tool = model.EcosystemPNPM, model.Tool{Name: "pnpm", Version: "12.23.0"}
	f.copies.Ecosystem, f.cand.Ecosystem = model.EcosystemPNPM, model.EcosystemPNPM
	in := f.input()
	in.Findings.Ecosystems = []string{model.EcosystemPNPM}
	in.Findings.Remediation.Projects[0].Ecosystem = model.EcosystemPNPM
	in.Projects[0].Pnpm = peers
	return in
}

// A declaration whose command would do something other than its row says gets no command.
func TestCommandsWithheldForDeclarationShapes(t *testing.T) {
	cc := func(tool, version string, peers *PnpmDeclarations) commandContext {
		return commandContext{tool: tool, version: version, workspace: true, confirmations: confirmed, pnpm: peers}
	}
	peers := &PnpmDeclarations{Members: map[string]map[string]bool{"": {"zz-a": true}, "apps/one": {"zz-a": true, "zz-both": false}}}
	incomplete := &PnpmDeclarations{Incomplete: true}
	subj := func(name, declared, manifest string) *subject {
		return &subject{name: name, section: "dependencies", declared: declared, manifest: manifest}
	}
	const root, one = "package.json", "apps/one/package.json"
	for _, tc := range []struct {
		name            string
		tool, version   string
		peers           *PnpmDeclarations
		s               *subject
		install, remove bool // whether a command is printed
	}{
		{"npm alias, npm", "npm", "12.2.0", nil, subj("zz-a", "npm:zz-real@^1.0.0", root), false, true},
		{"npm alias, pnpm", "pnpm", "11.25.0", nil, subj("zz-a", "npm:zz-real@^1.0.0", root), false, true},
		{"plain member", "pnpm", "11.25.0", peers, subj("zz-b", "^1.0.0", one), true, true},
		{"scoped-looking member", "pnpm", "11.25.0", nil, subj("zz-b", "^1.0.0", "packages/@zz/a+b/package.json"), true, true},
		{"space", "pnpm", "11.25.0", nil, subj("zz-b", "^1.0.0", "apps/my app/package.json"), false, false},
		{"brackets", "pnpm", "11.25.0", nil, subj("zz-b", "^1.0.0", "apps/[id]/package.json"), false, false},
		{"parentheses", "pnpm", "11.25.0", nil, subj("zz-b", "^1.0.0", "apps/(web)/package.json"), false, false},
		{"command substitution", "pnpm", "11.25.0", nil, subj("zz-b", "^1.0.0", "apps/$(id)/package.json"), false, false},
		{"command separator", "pnpm", "12.23.0", nil, subj("zz-b", "^1.0.0", "apps/a;id/package.json"), false, false},
		{"peer only, root", "pnpm", "12.23.0", peers, subj("zz-a", "^1.0.0", root), false, false},
		{"peer only, member", "pnpm", "11.25.0", peers, subj("zz-a", "^1.0.0", one), false, false},
		{"peer beside another section", "pnpm", "11.25.0", peers, subj("zz-both", "^1.0.0", one), true, false},
		{"unreadable manifest", "pnpm", "11.25.0", incomplete, subj("zz-b", "^1.0.0", root), false, false},
	} {
		ctx := cc(tc.tool, tc.version, tc.peers)
		for verb, want := range map[string]bool{"install": tc.install, "remove": tc.remove} {
			got, reason := ctx.removeCommand(tc.s, ".")
			if verb == "install" {
				got, reason = ctx.installCommand(tc.s, "1.2.0", ".")
			}
			if (len(got) > 0) != want || !want && reason != commandUnverified {
				t.Errorf("%s: %s %q %q, want a command: %v", tc.name, verb, got, reason, want)
			}
		}
	}
}

// pnpm keeps the copy of a member whose manifest is not edited, so the row that clears the copy
// edits a declaration that admits the target too.
func TestPnpmRowEditsEveryDeclaration(t *testing.T) {
	fix := func(t *testing.T) *fixture {
		f := newFixture(t)
		f.project.Workspaces = []string{".", "packages/api", "packages/web"}
		location := loc("zz-shared")
		f.declareIn("packages/api/package.json", "zz-shared", "1.0.0", "prod", "1.0.0", location)
		f.declareIn("packages/web/package.json", "zz-shared", "^1.0.0", "prod", "1.0.0", location)
		f.affected(location, "zz-shared", "1.0.0", "prod", "high")
		s := step("manifest-edit", "zz-shared", location, "1.0.0", "1.0.3", "patch")
		s.Selectors = []facts.Edge{f.declared["packages/api/package.json|zz-shared|prod"]}
		f.remain(location, "range_excludes", s)
		return f
	}
	row := byID(built(t, pnpmBuilderInput(fix(t), nil)).Records)[sharedAPI]
	if want := []string{"pnpm add --filter ./packages/api zz-shared@1.0.3", "pnpm add --filter ./packages/web zz-shared@1.0.3"}; row.Action == nil ||
		!slices.Equal(row.Action.Commands, want) || !slices.Equal(row.Action.Edits, []string{sharedWeb}) || row.Clears.Copies != 1 {
		t.Fatalf("row %+v clears %+v", row.Action, row.Clears)
	}
	// One declaration without a command leaves the row without one.
	peers := &PnpmDeclarations{Members: map[string]map[string]bool{"packages/web": {"zz-shared": true}}}
	row = byID(built(t, pnpmBuilderInput(fix(t), peers)).Records)[sharedAPI]
	if len(row.Action.Commands) != 0 || row.Action.CommandReason != commandUnverified {
		t.Fatalf("row with a peer-only declaration: %+v", row.Action)
	}
}

// pnpm update moves every locked copy of a name, so one range that admits, or may admit, a later
// major withholds the command.
func TestPnpmRefreshWithheld(t *testing.T) {
	child, other := loc("zz-kind"), loc("zz-host/node_modules/zz-kind")
	peer := &PnpmDeclarations{Members: map[string]map[string]bool{"": {"zz-kind": true}}}
	for _, tc := range []struct {
		name string
		edit func(*fixture)
		host string // the range zz-host's release asks of zz-kind
		pnpm *PnpmDeclarations
		want bool
	}{
		{"every range on one major", func(f *fixture) { f.declareIn("package.json", "zz-kind", "^1.0.0", "prod", "1.0.0", child) }, "^1.0.0", nil, true},
		{"a declared range admits a later major", func(f *fixture) { f.declareIn("package.json", "zz-kind", ">=0.9.0", "prod", "1.0.0", child) }, "^1.0.0", nil, false},
		{"a dependent's own range admits it", func(*fixture) {}, ">=1.0.0", nil, false},
		{"a dependent's range is not known", func(*fixture) {}, "", nil, false},
		{"another locked copy crosses its major", func(f *fixture) { f.declareIn("apps/o/package.json", "zz-kind", ">=1.5.0", "prod", "1.5.0", other) }, "^1.0.0", nil, false},
		{"another locked copy stays on its major", func(f *fixture) { f.declareIn("apps/o/package.json", "zz-kind", "^2.0.0", "prod", "2.0.0", other) }, "^1.0.0", nil, true},
		{"a catalog range is not known", func(f *fixture) { f.declareIn("apps/o/package.json", "zz-kind", "", "prod", "1.0.0", child) }, "^1.0.0", nil, false},
		{"a wide peer range beside a provider", func(f *fixture) { f.peerOn(child, ">=1.0.0") }, "^1.0.0", nil, true},
		{"a wide peer range that provides the copy", func(f *fixture) {
			f.graph.Edges = slices.DeleteFunc(f.graph.Edges, func(e facts.Edge) bool { return e.To == child })
			f.peerOn(child, ">=1.0.0")
		}, "^1.0.0", nil, false},
		{"an override admits a later major", func(*fixture) {}, "^1.0.0", &PnpmDeclarations{Overrides: map[string]string{"zz-kind": ">=1.0.0"}}, false},
		{"an override stays on the major", func(*fixture) {}, ">=1.0.0", &PnpmDeclarations{Overrides: map[string]string{"zz-kind": "^1.0.0"}}, true},
		{"an override that is not modelled", func(*fixture) {}, "^1.0.0", &PnpmDeclarations{Overrides: map[string]string{"zz-kind": ""}}, false},
		{"the plan already names the later major", func(f *fixture) { f.resolves = "2.1.0" }, ">=1.0.0", nil, false},
		{"a peer-only declaration", func(f *fixture) { f.declareIn("package.json", "zz-kind", "^1.0.0", "prod", "1.0.0", child) }, "^1.0.0", peer, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.project.Workspaces = []string{".", "apps/o"}
			f.declare("zz-host", "^1.0.0", "prod", "1.0.0")
			f.declare("zz-ok", "^1.0.0", "prod", "1.0.0")
			f.node(loc("zz-host"), child, "zz-kind", "1.0.0", "") // a pnpm lockfile records no range here
			tc.edit(f)
			f.affected(child, "zz-kind", "1.0.0", "prod", "high", "zz-host")
			f.affected(loc("zz-ok"), "zz-ok", "1.0.0", "prod", "high", "zz-ok")
			f.rec("rec-1", "zz-host", "candidate-found", child, loc("zz-ok"))
			f.action("child-refresh", "zz-kind", child, "1.0.0", "1.0.1", "patch", "rec-1")
			f.plan.Actions[len(f.plan.Actions)-1].ResolvesTo = f.resolves
			f.action("child-refresh", "zz-ok", loc("zz-ok"), "1.0.0", "1.0.1", "patch", "rec-1")
			f.cover(child, loc("zz-ok"))
			in := pnpmBuilderInput(f, tc.pnpm)
			host := ReleaseFacts{}
			if tc.host != "" {
				host.Dependencies = map[string]string{"zz-kind": tc.host}
			}
			in.Packages = map[string]PackageFacts{
				"zz-host": {Releases: map[string]ReleaseFacts{"1.0.0": host}},
				"zz-kind": {Releases: map[string]ReleaseFacts{"1.0.0": {}, "1.0.1": {}, "1.5.0": {}, "2.0.0": {}, "2.1.0": {}}},
				"zz-ok":   {Releases: map[string]ReleaseFacts{"1.0.0": {}, "1.0.1": {}}},
			}
			res := built(t, in)
			set := byID(res.Records)["set:.:refresh"]
			if set.Action == nil || set.Clears.Copies != 2 {
				t.Fatalf("set %+v clears %+v", set.Action, set.Clears)
			}
			// A set counts every member as cleared, so one withheld member leaves it no command.
			if tc.want && !slices.Equal(set.Action.Commands, []string{"pnpm update -r --no-save zz-kind zz-ok"}) ||
				!tc.want && (len(set.Action.Commands) != 0 || set.Action.CommandReason != commandUnverified) {
				t.Errorf("commands %q reason %q, want a command: %v", set.Action.Commands, set.Action.CommandReason, tc.want)
			}
		})
	}
}
