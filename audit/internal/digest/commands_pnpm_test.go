package digest

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// pnpmBuilderInput is a one-project pnpm 12 input from a fixture, with the project's saved peers.
func pnpmBuilderInput(f *fixture, peers *PeerDeclarations) Input {
	f.project.Ecosystem, f.project.Tool = model.EcosystemPNPM, model.Tool{Name: "pnpm", Version: "12.23.0"}
	f.copies.Ecosystem, f.cand.Ecosystem = model.EcosystemPNPM, model.EcosystemPNPM
	in := f.input()
	in.Findings.Ecosystems = []string{model.EcosystemPNPM}
	in.Findings.Remediation.Projects[0].Ecosystem = model.EcosystemPNPM
	in.Projects[0].Peers = peers
	return in
}

// A declaration whose command would do something other than its row says gets no command.
func TestCommandsWithheldForDeclarationShapes(t *testing.T) {
	cc := func(tool, version string, peers *PeerDeclarations) commandContext {
		return commandContext{tool: tool, version: version, workspace: true, confirmations: confirmed, peers: peers}
	}
	peers := &PeerDeclarations{Members: map[string]map[string]bool{"": {"zz-a": true}, "apps/one": {"zz-a": true, "zz-both": false}}}
	incomplete := &PeerDeclarations{Incomplete: true}
	subj := func(name, declared, manifest string) *subject {
		return &subject{name: name, section: "dependencies", declared: declared, manifest: manifest}
	}
	const root, one = "package.json", "apps/one/package.json"
	for _, tc := range []struct {
		name            string
		tool, version   string
		peers           *PeerDeclarations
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
	peers := &PeerDeclarations{Members: map[string]map[string]bool{"packages/web": {"zz-shared": true}}}
	row = byID(built(t, pnpmBuilderInput(fix(t), peers)).Records)[sharedAPI]
	if len(row.Action.Commands) != 0 || row.Action.CommandReason != commandUnverified {
		t.Fatalf("row with a peer-only declaration: %+v", row.Action)
	}
}
