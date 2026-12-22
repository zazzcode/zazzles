package digest

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	sharedAPI = "dep:packages/api/package.json:zz-shared"
	sharedWeb = "dep:packages/web/package.json:zz-shared"
)

// sharedDeclarationFixture is one installed copy of zz-shared 1.0.0 that two workspace members
// declare with exact pins, packages/api in devDependencies and packages/web in dependencies.
// It returns the two declarations, api first.
func sharedDeclarationFixture(t *testing.T) (*fixture, []facts.Edge) {
	f := newFixture(t)
	f.project.Workspaces = []string{".", "packages/api", "packages/web"}
	location := loc("zz-shared")
	f.declareIn("packages/api/package.json", "zz-shared", "1.0.0", "dev", "1.0.0", location)
	f.declareIn("packages/web/package.json", "zz-shared", "1.0.0", "prod", "1.0.0", location)
	edges := []facts.Edge{f.declared["packages/api/package.json|zz-shared|dev"], f.declared["packages/web/package.json|zz-shared|prod"]}
	c := f.affected(location, "zz-shared", "1.0.0", "prod", "high")
	for _, e := range edges {
		scope := "prod"
		if e.Kind == "dev" {
			scope = "dev"
		}
		c.Paths = append(c.Paths, facts.Route{Manifest: e.Manifest, Name: e.Name, Range: e.Range, Kind: e.Kind, Scope: scope, Locations: []string{location}})
		c.Members = append(c.Members, facts.MemberReach{Dir: strings.TrimSuffix(e.Manifest, "/package.json"), Scope: scope})
	}
	return f, edges
}

// sharedPlanFixture moves the shared copy with one plan action that edits both manifests; the
// recommendations name web's declaration first.
func sharedPlanFixture(t *testing.T) *fixture {
	f, edges := sharedDeclarationFixture(t)
	location := loc("zz-shared")
	for _, e := range []facts.Edge{edges[1], edges[0]} {
		f.recs = append(f.recs, facts.Recommendation{ID: "rec-" + strings.Split(e.Manifest, "/")[1], Controller: e,
			Status: "candidate-found", Coverage: "complete", Eligibility: "eligible"})
	}
	f.action("direct-upgrade", "zz-shared", location, "1.0.0", "1.0.3", "patch", "rec-web", "rec-api")
	f.plan.Actions[len(f.plan.Actions)-1].ManifestEdits = edges
	f.plan.Actions[len(f.plan.Actions)-1].Selectors = edges
	f.cover(location)
	return f
}

// sharedStepFixture leaves the shared copy with a manifest-edit step that lists both
// declarations for editing.
func sharedStepFixture(t *testing.T) *fixture {
	f, edges := sharedDeclarationFixture(t)
	location := loc("zz-shared")
	s := step("manifest-edit", "zz-shared", location, "1.0.0", "1.0.3", "patch")
	s.Selectors = edges
	f.remain(location, "range_excludes", s)
	return f
}

// editedMembers is the workspace members a row's commands change, from the --cwd or --filter
// argument of each command; "." for a command at the project root.
func editedMembers(commands []string) []string {
	var out []string
	for _, command := range commands {
		member := "."
		fields := strings.Fields(command)
		for i, field := range fields {
			if (field == "--cwd" || field == "--filter") && i+1 < len(fields) {
				member = strings.TrimPrefix(fields[i+1], "./")
			}
		}
		out = appendUnique(out, member)
	}
	slices.Sort(out)
	return out
}

// A copy two members declare is cleared by one row whose commands edit every declaring
// manifest; the other declaration's row points at it. No row claims a member its commands do
// not change.
func TestSharedDeclarationCommands(t *testing.T) {
	yarn := func(line int) func(*fixture) Input {
		return func(f *fixture) Input { return yarnBuilderInput(f, true, line) }
	}
	plain := func(f *fixture) Input { return f.input() }
	pnpm := func(f *fixture) Input {
		f.project.Tool = model.Tool{Name: "pnpm", Version: "12.23.0"}
		return f.input()
	}
	for _, tc := range []struct {
		name    string
		fixture func(*testing.T) *fixture
		input   func(*fixture) Input
		owner   string
		other   string
		want    []string
		reason  string
	}{
		{"plan action, Yarn 4", sharedPlanFixture, yarn(4), sharedWeb, sharedAPI, []string{
			"yarn --cwd packages/web add --mode=update-lockfile -E 'zz-shared@1.0.3'",
			"yarn --cwd packages/api add --mode=update-lockfile -D -E 'zz-shared@1.0.3'"}, ""},
		{"plan action, Yarn 1", sharedPlanFixture, yarn(1), sharedWeb, sharedAPI, []string{
			"yarn --cwd packages/web add --ignore-scripts --exact 'zz-shared@1.0.3'",
			"yarn --cwd packages/api add --ignore-scripts --dev --exact 'zz-shared@1.0.3'"}, ""},
		{"plan action, pnpm", sharedPlanFixture, pnpm, sharedWeb, sharedAPI, []string{
			"pnpm add --filter ./packages/web zz-shared@1.0.3",
			"pnpm add -D --filter ./packages/api zz-shared@1.0.3"}, ""},
		// npm has no confirmed member template, so no command at all rather than one that edits
		// only some of the declarations.
		{"plan action, npm", sharedPlanFixture, plain, sharedWeb, sharedAPI, nil, commandUnverified},
		{"manifest-edit step, Yarn 4", sharedStepFixture, yarn(4), sharedAPI, sharedWeb, []string{
			"yarn --cwd packages/api add --mode=update-lockfile -D -E 'zz-shared@1.0.3'",
			"yarn --cwd packages/web add --mode=update-lockfile -E 'zz-shared@1.0.3'"}, ""},
		{"manifest-edit step, pnpm", sharedStepFixture, pnpm, sharedAPI, sharedWeb, []string{
			"pnpm add -D --filter ./packages/api zz-shared@1.0.3",
			"pnpm add --filter ./packages/web zz-shared@1.0.3"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.input(tc.fixture(t))
			res := built(t, in)
			records := byID(res.Records)
			owner, other := records[tc.owner], records[tc.other]
			if owner.Action == nil || owner.Action.Class != ClassBump || owner.Action.Target != "1.0.3" || owner.Clears.Copies != 1 {
				t.Fatalf("owner %s: %+v clears %+v", tc.owner, owner.Action, owner.Clears)
			}
			if !slices.Equal(owner.Action.Commands, tc.want) || owner.Action.CommandReason != tc.reason {
				t.Errorf("owner commands %q %q, want %q %q", owner.Action.Commands, owner.Action.CommandReason, tc.want, tc.reason)
			}
			for _, r := range res.Records {
				if r.Clears == nil || r.Clears.Copies == 0 || r.Action == nil || len(r.Action.Commands) == 0 {
					continue
				}
				if edited := editedMembers(r.Action.Commands); !slices.Equal(edited, r.Clears.Members) {
					t.Errorf("%s claims members %v, its commands edit %v", r.ID, r.Clears.Members, edited)
				}
			}
			if other.Action == nil || other.Action.Class != ClassNone || other.Clears.Copies != 0 || other.Clears.Via != tc.owner ||
				len(other.Action.Commands) != 0 {
				t.Fatalf("other %s: %+v clears %+v", tc.other, other.Action, other.Clears)
			}
			md, _ := Render(res.Header, res.Records)
			note := fmt.Sprintf("Its copies are cleared by row %d (`%s`).", *owner.Order, tc.owner)
			if !strings.Contains(string(md), fmt.Sprintf("%d. `%s`: No package-manager command.", *other.Order, tc.other)) ||
				!strings.Contains(string(md), note) {
				t.Errorf("digest.md lacks the pointer from row %d to row %d:\n%s", *other.Order, *owner.Order, md)
			}
		})
	}
}

// A declaration whose copies another dependency row clears, not a set, names that row: a link
// declaration that reaches a child of a declared parent the plan moves.
func TestNoneRowNamesTheDependencyRowThatClearsIt(t *testing.T) {
	f := newFixture(t)
	f.declare("zz-p", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-link", "^1.0.0", "prod", "1.0.0")
	child := loc("zz-p/node_modules/zz-c")
	f.affected(child, "zz-c", "1.0.0", "prod", "moderate", "zz-p", "zz-link")
	f.rec("rec-p", "zz-p", "candidate-found", child)
	f.action("parent-upgrade", "zz-p", loc("zz-p"), "1.0.0", "1.1.0", "minor", "rec-p")
	f.cover(child)
	res := built(t, f.input())
	records := byID(res.Records)
	parent, link := records["dep:package.json:zz-p"], records["dep:package.json:zz-link"]
	if parent.Action.Class != ClassParent || parent.Clears.Copies != 1 {
		t.Fatalf("parent: %+v clears %+v", parent.Action, parent.Clears)
	}
	if link.Action.Class != ClassNone || link.Clears.Copies != 0 || link.Clears.Via != parent.ID {
		t.Fatalf("link: %+v clears %+v", link.Action, link.Clears)
	}
	md, _ := Render(res.Header, res.Records)
	if want := fmt.Sprintf("Its copies are cleared by row %d (`%s`).", *parent.Order, parent.ID); !strings.Contains(string(md), want) {
		t.Errorf("digest.md lacks %q:\n%s", want, md)
	}
	if !strings.Contains(string(md), fmt.Sprintf("| in #%d |", *parent.Order)) {
		t.Errorf("the link row's Clears cell does not point at row %d:\n%s", *parent.Order, md)
	}
}

// A row whose copies two different rows clear names neither.
func TestNoneRowClearedByTwoRowsNamesNone(t *testing.T) {
	f := newFixture(t)
	f.declare("zz-p", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-q", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-link", "^1.0.0", "prod", "1.0.0")
	c1, c2 := loc("zz-p/node_modules/zz-c"), loc("zz-q/node_modules/zz-e")
	f.affected(c1, "zz-c", "1.0.0", "prod", "moderate", "zz-p", "zz-link")
	f.affected(c2, "zz-e", "1.0.0", "prod", "moderate", "zz-q", "zz-link")
	f.rec("rec-p", "zz-p", "candidate-found", c1)
	f.rec("rec-q", "zz-q", "candidate-found", c2)
	f.action("parent-upgrade", "zz-p", loc("zz-p"), "1.0.0", "1.1.0", "minor", "rec-p")
	f.action("parent-upgrade", "zz-q", loc("zz-q"), "1.0.0", "1.1.0", "minor", "rec-q")
	f.cover(c1, c2)
	res := built(t, f.input())
	link := byID(res.Records)["dep:package.json:zz-link"]
	if link.Action.Class != ClassNone || link.Clears.Via != "" {
		t.Fatalf("link: %+v clears %+v", link.Action, link.Clears)
	}
}
