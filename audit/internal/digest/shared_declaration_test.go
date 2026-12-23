package digest

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/usage"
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
		// pnpm has no confirmed template, so the row has no command and still names both manifests.
		{"plan action, pnpm", sharedPlanFixture, pnpm, sharedWeb, sharedAPI, nil, commandUnverified},
		// npm has no confirmed member template, so no command at all rather than one that edits
		// only some of the declarations.
		{"plan action, npm", sharedPlanFixture, plain, sharedWeb, sharedAPI, nil, commandUnverified},
		{"manifest-edit step, Yarn 4", sharedStepFixture, yarn(4), sharedAPI, sharedWeb, []string{
			"yarn --cwd packages/api add --mode=update-lockfile -D -E 'zz-shared@1.0.3'",
			"yarn --cwd packages/web add --mode=update-lockfile -E 'zz-shared@1.0.3'"}, ""},
		{"manifest-edit step, pnpm", sharedStepFixture, pnpm, sharedAPI, sharedWeb, nil, commandUnverified},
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
			// Invariant: every declaration in these fixtures pins the affected version, so each
			// member a row's clears count needs an edit, and a row with commands edits them all.
			// Where a member's range admits the target, its member needs no command
			// (TestSharedStepSkipsAnAdmittingDeclaration).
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

// A declaration whose copies another dependency row clears, not a set, names that row: a
// declared dependency that shares the child of a declared parent the plan moves, and needs no
// edit of its own.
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

// savedEdits is a record action's saved edits, read from its JSON.
func savedEdits(t *testing.T, a *Action) []string {
	t.Helper()
	data, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var saved struct {
		Edits []string `json:"edits"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	return saved.Edits
}

// sharedPairFixture is one installed copy of zz-shared 1.0.0 that two manifests declare, moved by
// one plan action that edits both; the recommendations name the owner's declaration first.
func sharedPairFixture(t *testing.T, owner, ownerRange, other, otherRange string) *fixture {
	f := newFixture(t)
	f.project.Workspaces = []string{".", "packages/api", "packages/web"}
	location := loc("zz-shared")
	f.declareIn(owner, "zz-shared", ownerRange, "prod", "1.0.0", location)
	f.declareIn(other, "zz-shared", otherRange, "prod", "1.0.0", location)
	edges := []facts.Edge{f.declared[owner+"|zz-shared|prod"], f.declared[other+"|zz-shared|prod"]}
	c := f.affected(location, "zz-shared", "1.0.0", "prod", "high")
	for _, e := range edges {
		c.Paths = append(c.Paths, facts.Route{Manifest: e.Manifest, Name: e.Name, Range: e.Range, Kind: e.Kind, Scope: "prod", Locations: []string{location}})
		dir := strings.TrimSuffix(strings.TrimSuffix(e.Manifest, "package.json"), "/")
		if dir == "" {
			dir = "."
		}
		c.Members = append(c.Members, facts.MemberReach{Dir: dir, Scope: "prod"})
	}
	for i, e := range edges {
		f.recs = append(f.recs, facts.Recommendation{ID: fmt.Sprintf("rec-%d", i), Controller: e, Status: "candidate-found", Coverage: "complete",
			Eligibility: "eligible"})
	}
	f.action("direct-upgrade", "zz-shared", location, "1.0.0", "1.0.3", "patch", "rec-0", "rec-1")
	f.plan.Actions[len(f.plan.Actions)-1].ManifestEdits = edges
	f.cover(location)
	return f
}

// An owner whose own declaration has a command, and another declaration without one, prints no
// command: the reason of the declaration without one, and action.edits names it, so the digest
// says which manifests to change by hand.
func TestSharedDeclarationNeverPartial(t *testing.T) {
	const member = "packages/web/package.json"
	for _, tc := range []struct {
		name       string
		ownerRange string
		otherRange string
		input      func(*fixture) Input
		reason     string
	}{
		// npm has a command for the root declaration and none confirmed for a workspace member.
		{"npm root and member", "1.0.0", "1.0.0", func(f *fixture) Input { f.confirm = &allConfirmed; return f.input() }, commandUnverified},
		// Yarn has no confirmed template for an npm: alias declaration.
		{"Yarn 4 and an npm: alias", "1.0.0", "npm:zz-shared@1.0.0", func(f *fixture) Input { return yarnBuilderInput(f, true, 4) }, commandUnverified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := built(t, tc.input(sharedPairFixture(t, "package.json", tc.ownerRange, member, tc.otherRange)))
			records := byID(res.Records)
			owner, other := records["dep:package.json:zz-shared"], records["dep:"+member+":zz-shared"]
			if owner.Action == nil || owner.Action.Class != ClassBump || owner.Clears.Copies != 1 {
				t.Fatalf("owner: %+v clears %+v", owner.Action, owner.Clears)
			}
			if len(owner.Action.Commands) != 0 || owner.Action.CommandReason != tc.reason {
				t.Errorf("owner commands %q %q, want none with %q", owner.Action.Commands, owner.Action.CommandReason, tc.reason)
			}
			if edits := savedEdits(t, owner.Action); !slices.Equal(edits, []string{other.ID}) {
				t.Errorf("owner edits %v, want %v", edits, []string{other.ID})
			}
			if other.Action.Class != ClassNone || other.Clears.Via != owner.ID {
				t.Errorf("other: %+v clears %+v", other.Action, other.Clears)
			}
			md, _ := Render(res.Header, res.Records)
			want := fmt.Sprintf("%d. `%s`: No command (`%s`). Also edit `%s`.", *owner.Order, owner.ID, tc.reason, other.ID)
			if !strings.Contains(string(md), want) {
				t.Errorf("digest.md lacks %q:\n%s", want, md)
			}
		})
	}
}

// A step selector whose range admits the target needs no edit: the owner's commands change only
// its own manifest, and the admitting declaration's row still points at the owner, whose move
// clears its copy.
func TestSharedStepSkipsAnAdmittingDeclaration(t *testing.T) {
	f, edges := sharedDeclarationFixture(t)
	location := loc("zz-shared")
	edges[1].Range = "^1.0.0"
	s := step("manifest-edit", "zz-shared", location, "1.0.0", "1.0.3", "patch")
	s.Selectors = edges
	f.remain(location, "range_excludes", s)
	res := built(t, yarnBuilderInput(f, true, 4))
	records := byID(res.Records)
	owner, other := records[sharedAPI], records[sharedWeb]
	want := []string{"yarn --cwd packages/api add --mode=update-lockfile -D -E 'zz-shared@1.0.3'"}
	if owner.Action == nil || !slices.Equal(owner.Action.Commands, want) || len(savedEdits(t, owner.Action)) != 0 {
		t.Fatalf("owner: %+v", owner.Action)
	}
	if other.Action.Class != ClassNone || other.Clears.Via != owner.ID {
		t.Errorf("other: %+v clears %+v", other.Action, other.Clears)
	}
}

// A not-found dependency's fallback, the action it would take without rule 1, carries the
// commands and edits of every declaration its action edits.
func TestSharedDeclarationRemovalFallback(t *testing.T) {
	f := sharedPlanFixture(t)
	f.usage = &usage.Result{Schema: usage.Schema, Confidence: usage.Confidence, Complete: true, Files: 3, Categories: usage.Categories,
		Dependencies: map[string]usage.DependencyResult{"zz-shared": {Status: usage.StatusNotFound}}}
	res := built(t, yarnBuilderInput(f, true, 4))
	owner := byID(res.Records)[sharedWeb]
	if owner.Action == nil || owner.Action.Class != ClassRemove || owner.Fallback == nil {
		t.Fatalf("owner: %+v fallback %+v", owner.Action, owner.Fallback)
	}
	want := []string{
		"yarn --cwd packages/web add --mode=update-lockfile -E 'zz-shared@1.0.3'",
		"yarn --cwd packages/api add --mode=update-lockfile -D -E 'zz-shared@1.0.3'"}
	if !slices.Equal(owner.Fallback.Commands, want) || !slices.Equal(savedEdits(t, owner.Fallback), []string{sharedAPI}) {
		t.Errorf("fallback commands %q edits %v", owner.Fallback.Commands, savedEdits(t, owner.Fallback))
	}
}

// A grandparent step that also edits the parent's root declaration (to admit the parent release
// the grandparent installs) prints no command, because installing the grandparent's target does
// not change the parent's declaration; action.edits names it, and the parent's row points at the
// grandparent's row, whose recorded plan clears its copy.
func TestGrandparentStepEditingTheParentDeclaration(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-g", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-p", "1.0.0", "prod", "1.0.0")
	f.graph.Edges = append(f.graph.Edges, facts.Edge{From: loc("zz-g"), To: loc("zz-p"), Name: "zz-p", Range: "^1.0.0", Kind: "prod"})
	child := loc("zz-p/node_modules/zz-c")
	f.node(loc("zz-p"), child, "zz-c", "1.0.0", "1.0.0")
	f.affected(child, "zz-c", "1.0.0", "prod", "high", "zz-g", "zz-p")
	s := step("parent-upgrade", "zz-g", loc("zz-g"), "1.0.0", "1.1.0", "minor")
	s.Selectors, s.Reason = []facts.Edge{f.root("zz-p")}, "admits_zz-p 1.1.0"
	f.remain(child, "range_excludes", s)
	res := built(t, f.input())
	records := byID(res.Records)
	grand, parent := records["dep:package.json:zz-g"], records["dep:package.json:zz-p"]
	if grand.Action == nil || grand.Action.Class != ClassParent || grand.Clears.Copies != 1 {
		t.Fatalf("grandparent: %+v clears %+v", grand.Action, grand.Clears)
	}
	if len(grand.Action.Commands) != 0 || grand.Action.CommandReason != commandNotImpl ||
		!slices.Equal(savedEdits(t, grand.Action), []string{parent.ID}) {
		t.Errorf("grandparent commands %q %q edits %v", grand.Action.Commands, grand.Action.CommandReason, savedEdits(t, grand.Action))
	}
	if parent.Action.Class != ClassNone || parent.Clears.Via != grand.ID {
		t.Errorf("parent: %+v clears %+v", parent.Action, parent.Clears)
	}
	md, _ := Render(res.Header, res.Records)
	for _, want := range []string{
		fmt.Sprintf("%d. `%s`: No command (`%s`). Also edit `%s`.", *grand.Order, grand.ID, commandNotImpl, parent.ID),
		fmt.Sprintf("Its copies are cleared by row %d (`%s`).", *grand.Order, grand.ID),
	} {
		if !strings.Contains(string(md), want) {
			t.Errorf("digest.md lacks %q:\n%s", want, md)
		}
	}
}

// A none row whose copy only a joint combination clears names the member that holds the copy
// once order has run, the member last in canonical order, not the member the plan listed first.
func TestNoneRowNamesTheJointMemberThatHoldsTheCopy(t *testing.T) {
	f := jointFixture(t, true)
	f.declare("zz-third", "^1.0.0", "prod", "1.0.0")
	third := f.root("zz-third")
	for i := range f.copies.Copies {
		if c := &f.copies.Copies[i]; c.Location == loc("zz-core") {
			c.Paths = append(c.Paths, facts.Route{Manifest: third.Manifest, Name: third.Name, Range: third.Range, Kind: third.Kind, Scope: "prod",
				Locations: []string{third.To, c.Location}})
		}
	}
	// The host's action first, so the plan lists the host as the joint's first member.
	slices.SortFunc(f.plan.Actions, func(x, y facts.PlanAction) int { return strings.Compare(x.Package, y.Package) })
	res := built(t, f.input())
	records := byID(res.Records)
	host, kit, row := records["dep:package.json:zz-host"], records["dep:package.json:zz-kit"], records["dep:package.json:zz-third"]
	last := host
	if *kit.Order > *host.Order {
		last = kit
	}
	if last.JointClears == nil || last.JointClears.Copies != 1 {
		t.Fatalf("last member %s: joint clears %+v", last.ID, last.JointClears)
	}
	if row.Action.Class != ClassNone || row.Clears.Via != last.ID {
		t.Errorf("third: %+v clears %+v, want via %s", row.Action, row.Clears, last.ID)
	}
}

// planOwnAction and stepOwnAction merge the declarations an action edits: another action at the
// same target adds its edits, a higher one replaces them, a lower one leaves them.
func TestOwnActionEditsMerge(t *testing.T) {
	f, edges := sharedDeclarationFixture(t)
	f.project.Workspaces = append(f.project.Workspaces, "packages/docs")
	f.declareIn("packages/docs/package.json", "zz-shared", "1.0.0", "prod", "1.0.0", loc("zz-shared"))
	docs := f.declared["packages/docs/package.json|zz-shared|prod"]
	const docsID = "dep:packages/docs/package.json:zz-shared"
	api, web := edges[0], edges[1]
	in := f.input()
	p := in.Findings.Projects[0]
	copies, candidates := companionFor(in, p)
	b := newProjectBuilder(in, 0, p, copies, candidates, true)
	b.indexRecommendations()
	b.indexVendored()
	b.indexRoots()
	b.indexCopies()
	owner := b.subjectAt(loc("zz-shared"), nil)
	if owner == nil || owner.id != sharedAPI {
		t.Fatalf("owner subject %+v", owner)
	}
	plan := func(target string, edits ...facts.Edge) facts.PlanAction {
		return facts.PlanAction{RecommendationAction: facts.RecommendationAction{Action: "direct-upgrade", Package: "zz-shared",
			Location: loc("zz-shared"), Current: "1.0.0", Target: target, ManifestEdit: true, ManifestEdits: edits}}
	}
	planned := b.depRow(owner)
	for _, tc := range []struct {
		action facts.PlanAction
		target string
		edits  []string
	}{
		{plan("1.0.3", api, web), "1.0.3", []string{sharedWeb}},
		{plan("1.0.3", api, docs), "1.0.3", []string{docsID, sharedWeb}},
		{plan("1.0.1", api), "1.0.3", []string{docsID, sharedWeb}},
		{plan("1.0.5", api, docs), "1.0.5", []string{docsID}},
	} {
		b.planOwnAction(planned, tc.action)
		if planned.own.target != tc.target || !slices.Equal(planned.own.allEdits(), tc.edits) {
			t.Errorf("plan %s: target %s edits %v, want %s %v", tc.action.Target, planned.own.target, planned.own.allEdits(), tc.target, tc.edits)
		}
	}
	stepped := newRow(KindDependency, owner.id, owner.name)
	stepped.subject = owner
	manifest := func(target string, selectors ...facts.Edge) facts.RecommendationStep {
		s := step("manifest-edit", "zz-shared", loc("zz-shared"), "1.0.0", target, "patch")
		s.Selectors = selectors
		return s
	}
	for _, tc := range []struct {
		step   facts.RecommendationStep
		target string
		edits  []string
	}{
		{manifest("1.0.3", api, web), "1.0.3", []string{sharedWeb}},
		{manifest("1.0.3", api, docs), "1.0.3", []string{docsID, sharedWeb}},
		{manifest("1.0.1", api), "1.0.3", []string{docsID, sharedWeb}},
		{manifest("1.0.5", api, docs), "1.0.5", []string{docsID}},
	} {
		b.stepOwnAction(stepped, tc.step)
		if stepped.own.target != tc.target || !slices.Equal(stepped.own.allEdits(), tc.edits) {
			t.Errorf("step %s: target %s edits %v, want %s %v", tc.step.Target, stepped.own.target, stepped.own.allEdits(), tc.target, tc.edits)
		}
	}
}

// pnpmMembersFixture is a pnpm workspace in which one member pins zz-a at 1.0.0 and the other
// members declare ^1.0.0, a range that admits the target 1.0.1. The plan edits only the pin.
func pnpmMembersFixture(t *testing.T, ecosystem string, members int) Input {
	return pnpmMembersIn(t, ecosystem, members, "packages/member-number-")
}

// pnpmMembersIn is pnpmMembersFixture with the member folders under a prefix of any length.
func pnpmMembersIn(t *testing.T, ecosystem string, members int, prefix string) Input {
	f := newFixture(t)
	f.project.Ecosystem, f.copies.Ecosystem, f.cand.Ecosystem = ecosystem, ecosystem, ecosystem
	f.project.Tool = model.Tool{Name: ecosystem, Version: "12.23.0"}
	location := loc("zz-a")
	f.project.Workspaces = []string{"."}
	c := f.affected(location, "zz-a", "1.0.0", "prod", "high")
	for i := range members {
		dir := fmt.Sprintf("%s%04d", prefix, i)
		declared := "^1.0.0"
		if i == 0 {
			declared = "1.0.0"
		}
		f.project.Workspaces = append(f.project.Workspaces, dir)
		f.declareIn(dir+"/package.json", "zz-a", declared, "prod", "1.0.0", location)
		e := f.declared[dir+"/package.json|zz-a|prod"]
		c = &f.copies.Copies[len(f.copies.Copies)-1]
		c.Paths = append(c.Paths, facts.Route{Manifest: e.Manifest, Name: e.Name, Range: e.Range, Kind: e.Kind, Scope: "prod", Locations: []string{location}})
		c.Members = append(c.Members, facts.MemberReach{Dir: dir, Scope: "prod"})
	}
	pin := f.declared[prefix+"0000/package.json|zz-a|prod"]
	f.recs = append(f.recs, facts.Recommendation{ID: "rec-pin", Controller: pin, Status: "candidate-found", Coverage: "complete", Eligibility: "eligible"})
	f.action("direct-upgrade", "zz-a", location, "1.0.0", "1.0.1", "patch", "rec-pin")
	f.plan.Actions[len(f.plan.Actions)-1].ManifestEdits = []facts.Edge{pin}
	f.plan.Actions[len(f.plan.Actions)-1].Selectors = []facts.Edge{pin}
	f.cover(location)
	in := f.input()
	in.Findings.Ecosystems = []string{ecosystem}
	in.Findings.Remediation.Projects[0].Ecosystem = ecosystem
	return in
}

// pnpm keeps the locked copy of a manifest that is not edited, also when its range admits the
// target. So in a pnpm project the row lists every other manifest that declares the copy, and in
// an npm project only those the plan edits. The list is cut at 20 and the rest counted, so a
// workspace of a hundred members still gets its digest. With long folder names fewer than 20 fit
// the record, and the list is cut further.
func TestPNPMRowEditsEveryDeclaringManifest(t *testing.T) {
	const owner = "dep:packages/member-number-0000/package.json:zz-a"
	edits := func(ecosystem string, members int) (*Action, Result) {
		res := built(t, pnpmMembersFixture(t, ecosystem, members))
		rec := byID(res.Records)[owner]
		if rec.Action == nil || rec.Action.Target != "1.0.1" {
			t.Fatalf("%s, %d members: no bump on the pinning member: %+v", ecosystem, members, rec.Action)
		}
		return rec.Action, res
	}
	if a, _ := edits("pnpm", 3); !slices.Equal(a.Edits, []string{"dep:packages/member-number-0001/package.json:zz-a", "dep:packages/member-number-0002/package.json:zz-a"}) ||
		a.EditsMore != 0 || len(a.Commands) != 0 || a.CommandReason != commandUnverified {
		t.Errorf("pnpm: edits %v more %d commands %v %q", a.Edits, a.EditsMore, a.Commands, a.CommandReason)
	}
	if a, _ := edits("npm", 3); len(a.Edits) != 0 {
		t.Errorf("npm: edits %v, want none: the other ranges admit the target", a.Edits)
	}
	a, res := edits("pnpm", 100)
	if len(a.Edits) != capEdits || a.EditsMore != 99-capEdits {
		t.Errorf("100 members: %d edits and %d more, want %d and %d", len(a.Edits), a.EditsMore, capEdits, 99-capEdits)
	}
	// The declarations that are not listed are among the other records with the same name and
	// installed version.
	same := 0
	for _, rec := range res.Records {
		if rec.Kind == KindDependency && rec.ID != owner && rec.Name == "zz-a" && rec.Installed == "1.0.0" {
			same++
		}
	}
	if same != len(a.Edits)+a.EditsMore {
		t.Errorf("%d other records of zz-a 1.0.0, and the row counts %d edits", same, len(a.Edits)+a.EditsMore)
	}
	if markdown, _ := Render(res.Header, res.Records); !strings.Contains(string(markdown), "and 79 more") {
		t.Error("digest.md does not count the declarations it leaves out")
	}
	// Forty members in folders of about 120 characters: twenty IDs do not fit one record.
	long := "packages/" + strings.Repeat("a-long-folder-name-", 6)
	res = built(t, pnpmMembersIn(t, "pnpm", 40, long))
	rec := byID(res.Records)["dep:"+long+"0000/package.json:zz-a"]
	if rec.Action == nil || len(rec.Action.Edits) == 0 || len(rec.Action.Edits) >= capEdits || len(rec.Action.Edits)+rec.Action.EditsMore != 39 || !recordFits(rec) {
		t.Errorf("long folder names: %d edits and %d more of 39", len(rec.Action.Edits), rec.Action.EditsMore)
	}
}

// A grandparent step edits every member that declares the grandparent and, for the release it
// must admit, the declarations of the parent. The parent's come first in action.edits, so the
// cut takes declarations of the row's own copy, which its name and installed version find. Only
// when the parent's alone do not fit are some of them cut.
func TestEditsOfAnotherPackageAreCutLast(t *testing.T) {
	for _, tc := range []struct{ grandparents, parents, listed int }{
		{25, 1, 1},
		{2, 25, capEdits},
	} {
		f := newFixture(t)
		f.project.Ecosystem, f.copies.Ecosystem, f.cand.Ecosystem = model.EcosystemPNPM, model.EcosystemPNPM, model.EcosystemPNPM
		f.project.Tool = model.Tool{Name: "pnpm", Version: "12.23.0"}
		f.project.Workspaces = []string{"."}
		child := loc("zz-p/node_modules/zz-c")
		f.node(loc("zz-p"), child, "zz-c", "1.0.0", "1.0.0")
		c := f.affected(child, "zz-c", "1.0.0", "prod", "high")
		declare := func(dir, name, location string, route ...string) facts.Edge {
			manifest := dir + "/package.json"
			f.project.Workspaces = append(f.project.Workspaces, dir)
			f.declareIn(manifest, name, "1.0.0", "prod", "1.0.0", location)
			e := f.declared[manifest+"|"+name+"|prod"]
			c.Paths = append(c.Paths, facts.Route{Manifest: manifest, Name: name, Range: e.Range, Kind: e.Kind, Scope: "prod", Locations: route})
			c.Members = append(c.Members, facts.MemberReach{Dir: dir, Scope: "prod"})
			return e
		}
		// The parent's manifests sort after the grandparent's.
		for i := range tc.grandparents {
			declare(fmt.Sprintf("apps/m-%02d", i), "zz-g", loc("zz-g"), loc("zz-g"), loc("zz-p"), child)
		}
		s := step("parent-upgrade", "zz-g", loc("zz-g"), "1.0.0", "1.1.0", "minor")
		s.Reason = "admits_zz-p 1.1.0"
		for i := range tc.parents {
			s.Selectors = append(s.Selectors, declare(fmt.Sprintf("libs/m-%02d", i), "zz-p", loc("zz-p"), loc("zz-p"), child))
		}
		f.graph.Edges = append(f.graph.Edges, facts.Edge{From: loc("zz-g"), To: loc("zz-p"), Name: "zz-p", Range: "1.0.0", Kind: "prod"})
		f.remain(child, "range_excludes", s)
		a := byID(built(t, f.input()).Records)["dep:apps/m-00/package.json:zz-g"].Action
		if a == nil {
			t.Fatal("the grandparent has no action")
		}
		listed := 0
		for i, id := range a.Edits {
			if strings.HasSuffix(id, ":zz-p") {
				if listed++; listed != i+1 {
					t.Errorf("%+v: %s comes after a declaration of the row's own copy", tc, id)
				}
			}
		}
		if listed != tc.listed || len(a.Edits) != capEdits || len(a.Edits)+a.EditsMore != tc.grandparents-1+tc.parents {
			t.Errorf("%+v: %d declarations of zz-p in %d edits and %d more", tc, listed, len(a.Edits), a.EditsMore)
		}
	}
}
