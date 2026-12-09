package digest

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/audit/internal/usage"
)

// vendor adds an affected copy vendored inside owner, reachable from each named root.
func (f *fixture) vendor(owner, name, version, scope, band string, roots ...string) string {
	location := owner + "/node_modules/" + name
	f.node(owner, location, name, version, version)
	c := f.affected(location, name, version, scope, band, roots...)
	yes := true
	c.Bundled, c.BundleOwner = &yes, owner
	return location
}

func vendoredGroup(owner, name, version string, copies []string, outcome string, route facts.VendoredRoute, controllers ...facts.VendoredController) facts.VendoredGroup {
	return facts.VendoredGroup{Owner: facts.VendoredOwner{Name: name, Version: version, Location: owner}, Copies: len(copies),
		CopyIDs: copies, WorstBand: "high", Controllers: controllers, Outcome: outcome, Route: route}
}

func controller(name, outcome string, chain ...string) facts.VendoredController {
	return facts.VendoredController{Manifest: "package.json", Name: name, Chain: append([]string{name}, chain...), Outcome: outcome}
}

// vendoredFixture is AC6's project: a task plugin whose owner an override-set member moves; a
// runner with no later release; a binding two controllers reach, one keeping it; a tool whose
// next major updates its owner unverified, beside its own bump; a library whose bump clears its
// own copy while its release keeps an owner; an unused plugin whose vendored copies its
// removal clears.
func vendoredFixture(t *testing.T) *fixture {
	f := newFixture(t)
	f.confirm = &allConfirmed
	for _, d := range []struct{ name, declared, kind, version string }{
		{"zz-plugin", "^0.3.0", "dev", "0.3.1"}, {"zz-runner", "^1.0.0", "prod", "1.0.0"}, {"zz-keep", "^2.0.0", "prod", "2.0.0"},
		{"zz-watch", "^1.19.1", "dev", "1.19.1"}, {"zz-tool", "^2.0.0", "prod", "2.0.0"}, {"zz-lib", "^1.0.0", "prod", "1.0.0"},
		{"zz-old", "^1.0.0", "dev", "1.0.0"}, {"zz-p", "^1.0.0", "prod", "1.0.0"}, {"zz-q", "^1.0.0", "prod", "1.0.0"},
	} {
		f.declare(d.name, d.declared, d.kind, d.version)
	}
	f.node(loc("zz-plugin"), loc("zz-pm"), "zz-pm", "3.10.10", "^3.7.2")
	f.node(loc("zz-runner"), loc("zz-cov"), "zz-cov", "7.1.0", "^7.0.0")
	f.node(loc("zz-keep"), loc("zz-bind"), "zz-bind", "1.2.9", "^1.2.7")
	f.node(loc("zz-watch"), loc("zz-bind"), "zz-bind", "1.2.9", "^1.2.7")
	f.node(loc("zz-tool"), loc("zz-up"), "zz-up", "2.0.0", "^2.0.0")
	f.node(loc("zz-lib"), loc("zz-arc"), "zz-arc", "1.0.0", "^1.0.0")
	f.node(loc("zz-old"), loc("zz-dead"), "zz-dead", "1.0.0", "^1.0.0")
	f.node(loc("zz-p"), loc("zz-own"), "zz-own", "2.0.0", "^2.0.0")
	f.graph.Edges = append(f.graph.Edges, facts.Edge{From: loc("zz-p"), To: loc("zz-q"), Name: "zz-q", Range: "^1.0.0", Kind: "prod"})
	pm := f.affected(loc("zz-pm"), "zz-pm", "3.10.10", "dev", "high", "zz-plugin")
	v1 := f.vendor(loc("zz-pm"), "zz-v1", "1.0.0", "dev", "critical", "zz-plugin")
	v2 := f.vendor(loc("zz-pm"), "zz-v2", "1.0.0", "dev", "high", "zz-plugin")
	v3 := f.vendor(loc("zz-cov"), "zz-v3", "1.0.0", "prod", "critical", "zz-runner")
	v4 := f.vendor(loc("zz-bind"), "zz-v4", "1.0.0", "prod", "moderate", "zz-keep", "zz-watch")
	f.affected(loc("zz-tool"), "zz-tool", "2.0.0", "prod", "moderate", "zz-tool")
	v5 := f.vendor(loc("zz-up"), "zz-v5", "1.0.0", "prod", "low", "zz-tool")
	f.affected(loc("zz-lib"), "zz-lib", "1.0.0", "prod", "high", "zz-lib")
	v6 := f.vendor(loc("zz-arc"), "zz-v6", "1.0.0", "prod", "moderate", "zz-lib")
	v7 := f.vendor(loc("zz-dead"), "zz-v7", "1.0.0", "dev", "high", "zz-old")
	f.affected(loc("zz-q"), "zz-q", "1.0.0", "prod", "high", "zz-q", "zz-p")
	v8 := f.vendor(loc("zz-own"), "zz-v8", "1.0.0", "prod", "high", "zz-p")
	_ = pm
	f.rec("rec-tool", "zz-tool", "candidate-found", loc("zz-tool"))
	f.rec("rec-lib", "zz-lib", "candidate-found", loc("zz-lib"))
	f.rec("rec-q", "zz-q", "candidate-found", loc("zz-q"))
	f.action("direct-upgrade", "zz-q", loc("zz-q"), "1.0.0", "1.0.1", "patch", "rec-q")
	f.cover(loc("zz-q"))
	f.action("direct-upgrade", "zz-tool", loc("zz-tool"), "2.0.0", "2.1.0", "minor", "rec-tool")
	f.action("direct-upgrade", "zz-lib", loc("zz-lib"), "1.0.0", "1.0.1", "patch", "rec-lib")
	f.cover(loc("zz-tool"), loc("zz-lib"))
	f.remain(loc("zz-pm"), "range_excludes", step("override", "zz-pm", loc("zz-pm"), "3.10.10", "6.14.18", "major"))
	override := step("owner-override", "zz-pm", loc("zz-pm"), "3.10.10", "6.14.18", "major")
	override.Verify, override.Reason = "inspect-artifacts", "vendored_owner_override_unverified"
	f.remain(v1, "vendored_owner_override_unverified", override)
	f.remain(v2, "vendored_owner_override_unverified", override)
	f.remain(v3, "vendored_no_route")
	f.remain(v4, "vendored_owner_kept")
	upgrade := step("owner-upgrade", "zz-tool", loc("zz-tool"), "2.1.0", "3.0.0", "major")
	upgrade.Owner, upgrade.Verify, upgrade.Reason = &facts.StepOwner{Name: "zz-up", Version: "3.0.0"}, "inspect-artifacts", "vendored_owner_update_unverified"
	f.remain(v5, "vendored_owner_update_unverified", upgrade)
	f.remain(v6, "vendored_owner_kept")
	f.remain(v7, "vendored_no_route")
	f.remain(v8, "vendored_no_route")
	id := func(location string) string { return f.copyID(location) }
	f.cand.Vendored = []facts.VendoredGroup{
		vendoredGroup(loc("zz-arc"), "zz-arc", "1.0.0", []string{id(v6)}, "owner_kept",
			facts.VendoredRoute{Kind: "replace-controller", Controller: "zz-lib", Reason: "vendored_owner_kept"}, controller("zz-lib", "owner_kept", "zz-arc")),
		vendoredGroup(loc("zz-bind"), "zz-bind", "1.2.9", []string{id(v4)}, "owner_kept",
			facts.VendoredRoute{Kind: "replace-controller", Controller: "zz-keep", Reason: "vendored_owner_kept"},
			controller("zz-keep", "owner_kept", "zz-bind"), controller("zz-watch", "shared_owner", "zz-bind")),
		vendoredGroup(loc("zz-cov"), "zz-cov", "7.1.0", []string{id(v3)}, "no_later_release",
			facts.VendoredRoute{Kind: "replace-controller", Controller: "zz-runner", Reason: "vendored_no_route"}, controller("zz-runner", "no_later_release", "zz-cov")),
		vendoredGroup(loc("zz-dead"), "zz-dead", "1.0.0", []string{id(v7)}, "no_later_release",
			facts.VendoredRoute{Kind: "replace-controller", Controller: "zz-old", Reason: "vendored_no_route"}, controller("zz-old", "no_later_release", "zz-dead")),
		vendoredGroup(loc("zz-own"), "zz-own", "2.0.0", []string{id(v8)}, "no_later_release",
			facts.VendoredRoute{Kind: "replace-controller", Controller: "zz-p", Reason: "vendored_no_route"}, controller("zz-p", "no_later_release", "zz-own")),
		vendoredGroup(loc("zz-pm"), "zz-pm", "3.10.10", []string{id(v1), id(v2)}, "owner_overridden",
			facts.VendoredRoute{Kind: "owner-override", Package: "zz-pm", Target: "6.14.18", Reason: "vendored_owner_override_unverified"},
			controller("zz-plugin", "no_later_release", "zz-pm")),
		vendoredGroup(loc("zz-up"), "zz-up", "2.0.0", []string{id(v5)}, "owner_updated_unverified",
			facts.VendoredRoute{Kind: "controller-upgrade", Controller: "zz-tool", Target: "3.0.0", Outcome: "owner_updated_unverified",
				Reason: "vendored_owner_update_unverified"}, controller("zz-tool", "owner_updated_unverified", "zz-up")),
	}
	referenced := usage.DependencyResult{Status: usage.StatusReferenced, Surfaces: map[string]usage.Surface{
		"config": {Count: 1, Files: 1, Where: []string{"Gruntfile.js:111"}, Categories: []string{"loader"}}}}
	f.usage = &usage.Result{Schema: usage.Schema, Confidence: usage.Confidence, Complete: true, Files: 9, Categories: usage.Categories,
		Dependencies: map[string]usage.DependencyResult{
			"zz-p": referenced, "zz-q": referenced, "zz-plugin": referenced, "zz-runner": referenced, "zz-keep": referenced, "zz-tool": referenced, "zz-lib": referenced,
			"zz-watch": {Status: usage.StatusInconclusive, Guards: []string{usage.GuardMentionOnly}, Mentions: []string{"README.md:1"}},
			"zz-old":   {Status: usage.StatusNotFound},
		}}
	return f
}

// copyID is the ID the fixture gave the copy at location.
func (f *fixture) copyID(location string) string {
	for _, c := range f.copies.Copies {
		if c.Location == location {
			return c.ID
		}
	}
	f.t.Fatalf("no copy at %s", location)
	return ""
}

func detailOwners(t *testing.T, r Record) []string {
	t.Helper()
	data, err := json.Marshal(r.EcosystemDetail["vendored_owners"])
	if err != nil {
		t.Fatal(err)
	}
	var owners []VendoredOwnerCount
	if err := json.Unmarshal(data, &owners); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, o := range owners {
		out = append(out, o.Owner+" "+o.Version+" "+strings.Repeat("*", o.Copies))
	}
	return out
}

// AC6: the digest of vendored groups: the controller classes, the group routes and IDs, the
// note codes and vendored_owners, and the balance.
func TestDigestVendoredRoutes(t *testing.T) {
	res := built(t, vendoredFixture(t).input())
	golden(t, "vendored", res)
	records := byID(res.Records)
	classes := map[string]string{}
	for _, r := range res.Records {
		if r.Kind == KindDependency {
			classes[r.Name] = r.Action.Class
		}
	}
	want := map[string]string{"zz-plugin": ClassOverride, "zz-runner": ClassReplace, "zz-keep": ClassNone, "zz-watch": ClassNone,
		"zz-tool": ClassBump, "zz-lib": ClassBump, "zz-old": ClassRemove, "zz-p": ClassReplace, "zz-q": ClassBump}
	for name, class := range want {
		if classes[name] != class {
			t.Errorf("%s class %s, want %s", name, classes[name], class)
		}
	}
	notes := func(name string) []string { return records["dep:package.json:"+name].Notes }
	for name, note := range map[string]string{"zz-plugin": NotePartialReplace, "zz-lib": NotePartialReplace,
		"zz-runner": NoteVendoredNoLater, "zz-keep": NoteVendoredKept, "zz-p": NoteVendoredNoLater} {
		if !slices.Contains(notes(name), note) {
			t.Errorf("%s notes %v lack %s", name, notes(name), note)
		}
	}
	if slices.Contains(notes("zz-runner"), NotePartialReplace) || slices.Contains(notes("zz-tool"), NotePartialReplace) ||
		slices.Contains(notes("zz-p"), NotePartialReplace) {
		t.Errorf("partial_replace on a row with no cleared copy or no replace route: %v %v", notes("zz-runner"), notes("zz-tool"))
	}
	tool := records["dep:package.json:zz-tool"]
	if tool.Basis != basisPlan || tool.Action.Target != "2.1.0" {
		t.Errorf("an unverified owner upgrade changed the controller row: %+v", tool.Action)
	}
	routes := map[string]Route{
		"res:.:vendored:zz-pm":   {Class: ClassOverride, Package: "zz-pm", Target: "6.14.18", Change: "major"},
		"res:.:vendored:zz-cov":  {Class: ClassReplace, Package: "zz-runner", Change: changeNone},
		"res:.:vendored:zz-bind": {Class: ClassReplace, Package: "zz-keep", Change: changeNone},
		"res:.:vendored:zz-up":   {Class: ClassMajor, Package: "zz-tool", Target: "3.0.0", Change: "major"},
		"res:.:vendored:zz-arc":  {Class: ClassReplace, Package: "zz-lib", Change: changeNone},
	}
	for id, route := range routes {
		g, ok := records[id]
		if !ok || g.Group == nil || g.Group.By != groupVendored || g.Group.Route != route || g.Group.Owner == nil {
			t.Errorf("%s: %+v, want route %+v", id, g.Group, route)
		}
		if strings.ContainsAny(strings.TrimPrefix(id, "res:.:vendored:"), "0123456789") {
			t.Errorf("group ID %s holds a version", id)
		}
	}
	if g := records["res:.:vendored:zz-bind"]; !slices.Equal(g.Group.Controllers, []string{"dep:package.json:zz-keep", "dep:package.json:zz-watch"}) {
		t.Errorf("two-controller group: %v", g.Group.Controllers)
	}
	if _, open := records["res:.:vendored:zz-dead"]; open {
		t.Error("the removed plugin's vendored group stays open")
	}
	old := records["dep:package.json:zz-old"]
	if old.Clears == nil || old.Clears.Copies != 1 {
		t.Errorf("removal does not clear its vendored copy: %+v", old.Clears)
	}
	if got := detailOwners(t, records["dep:package.json:zz-plugin"]); !slices.Equal(got, []string{"zz-pm 3.10.10 **"}) {
		t.Errorf("vendored_owners: %v", got)
	}
	for _, name := range []string{"zz-keep", "zz-watch"} {
		if r := records["dep:package.json:"+name]; r.Leaves == nil || !slices.Contains(r.Leaves.Groups, "res:.:vendored:zz-bind") {
			t.Errorf("%s leaves do not hold the open group: %+v", name, r.Leaves)
		}
	}
	markdown, _ := Render(res.Header, res.Records)
	for _, line := range []string{"override `zz-pm`", "replace `zz-runner`", "major `zz-tool`", "2 copies vendored in `zz-pm` `3.10.10`"} {
		if !strings.Contains(string(markdown), line) {
			t.Errorf("Left open lacks %q:\n%s", line, markdown)
		}
	}
	// Both vendored note codes validate against every record kind's notes enum.
	for _, r := range res.Records {
		r.Notes = []string{NoteVendoredNoLater, NoteVendoredKept}
		line, err := EncodeRecord(r)
		if err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(schema.Dependency, line, schema.Current); err != nil {
			t.Errorf("%s with the vendored notes: %v", r.ID, err)
		}
	}
}

// AC4 in the digest: a verified owner override clears the group through the owner's override row.
func TestDigestVendoredVerifiedOverride(t *testing.T) {
	f := vendoredFixture(t)
	for i := range f.plan.Remaining {
		entry := &f.plan.Remaining[i]
		if len(entry.NextSteps) == 1 && entry.NextSteps[0].Action == "owner-override" {
			entry.Reason, entry.NextSteps[0].Verify = "verified_archive", ""
		}
	}
	records := byID(built(t, f.input()).Records)
	if _, open := records["res:.:vendored:zz-pm"]; open {
		t.Fatal("a verified owner override left its group open")
	}
	pm := records["pkg:.:override:zz-pm"]
	if pm.Clears == nil || pm.Clears.Copies != 3 {
		t.Fatalf("the owner's override row does not clear its vendored copies: %+v", pm.Clears)
	}
}

// AC10: a dependency record with 20 vendored owners whose scoped names are long fits the cap:
// vendored_owners is cut first, into vendored_owners_more, and every copy stays counted.
func TestDigestVendoredOwnersByteFit(t *testing.T) {
	res := built(t, vendoredFixture(t).input())
	r := byID(res.Records)["dep:package.json:zz-plugin"]
	long := "@zz-very-long-scope-name-for-vendored-owners/"
	var owners []VendoredOwnerCount
	for i := range 20 {
		owners = append(owners, VendoredOwnerCount{Owner: long + strings.Repeat("o", 60) + string(rune('a'+i)), Version: "10.20.30-beta.40", Copies: 3})
	}
	r.EcosystemDetail = map[string]any{"vendored_owners": owners}
	for i := range 2 {
		cause := ResidualCause{ID: r.ID + "#reason_" + strings.Repeat("x", i+1), Reason: "range_excludes", Copies: 2, Scope: "dev",
			WorstBand: "high", Route: Route{Class: ClassNone, Package: "zz-x", Change: changeNone}}
		for j := range 4 {
			cause.Packages = append(cause.Packages, PackageCount{Name: long + strings.Repeat("p", 30+j), Version: "1.0.0", Copies: 1})
		}
		r.Residual = append(r.Residual, cause)
	}
	before := r.Leaves.Copies
	if recordFits(r) {
		t.Fatal("the test record already fits; it does not exercise the byte fit")
	}
	if !fitRecord(&r) {
		t.Fatal("record does not fit after every cap")
	}
	kept, _ := r.EcosystemDetail["vendored_owners"].([]VendoredOwnerCount)
	more, _ := r.EcosystemDetail["vendored_owners_more"].(int)
	if len(kept)+more != 20 || more == 0 {
		t.Fatalf("vendored_owners %d kept, %d more", len(kept), more)
	}
	for _, cause := range r.Residual {
		if len(cause.Packages) != 4 || cause.PackagesMore != 0 {
			t.Fatalf("residual packages were cut before vendored_owners was exhausted: %+v", cause)
		}
	}
	line, err := EncodeRecord(r)
	if err != nil || len(line) > RecordLimit || r.Leaves.Copies != before {
		t.Fatalf("%d bytes, leaves %d (was %d), err %v", len(line), r.Leaves.Copies, before, err)
	}
	if err := schema.Validate(schema.Dependency, line, schema.Current); err != nil {
		t.Fatal(err)
	}
}

// AC5: no override-set or refresh-set member is written for a vendored copy, even from steps an
// older companion carries; the owner's own copy may be overridden.
func TestVendoredNeverOverridden(t *testing.T) {
	f := vendoredFixture(t)
	for i := range f.plan.Remaining {
		entry := &f.plan.Remaining[i]
		if strings.Contains(entry.Location, "/node_modules/zz-v") {
			entry.NextSteps = append(entry.NextSteps, step("override", entry.Name, entry.Location, "1.0.0", "1.1.0", "minor"),
				step("refresh", entry.Name, entry.Location, "1.0.0", "1.0.1", "patch"))
		}
	}
	res := built(t, f.input())
	ownerOverridden := false
	for _, r := range res.Records {
		if r.Kind != KindPackage {
			continue
		}
		if strings.HasPrefix(r.Package.Name, "zz-v") {
			t.Errorf("set member %s for a vendored copy", r.ID)
		}
		ownerOverridden = ownerOverridden || r.Package.Name == "zz-pm" && r.Package.SetID == "set:.:override"
	}
	if !ownerOverridden {
		t.Fatal("the owner's own override is missing")
	}
}

// Review P4: two locked copies of one owner name at different locations make one residual record
// whose copies are counted once, whose worst band and versions cover both, whose route follows
// the combining order over both groups, and which vendored_owners does not count twice.
func TestDigestVendoredOwnerTwoLocations(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-a", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-b", "^1.0.0", "prod", "1.0.0")
	first, second := loc("zz-dup"), loc("zz-b/node_modules/zz-dup")
	f.node(loc("zz-a"), first, "zz-dup", "1.0.0", "^1.0.0")
	f.node(loc("zz-b"), second, "zz-dup", "2.0.0", "^2.0.0")
	v1 := f.vendor(first, "zz-w1", "1.0.0", "prod", "moderate", "zz-a")
	v2 := f.vendor(second, "zz-w2", "1.0.0", "prod", "critical", "zz-b")
	f.remain(v1, "vendored_no_route")
	f.remain(v2, "vendored_owner_kept")
	f.cand.Vendored = []facts.VendoredGroup{
		vendoredGroup(first, "zz-dup", "1.0.0", []string{f.copyID(v1)}, "no_later_release",
			facts.VendoredRoute{Kind: "replace-controller", Controller: "zz-a", Reason: "vendored_no_route"}, controller("zz-a", "no_later_release", "zz-dup")),
		vendoredGroup(second, "zz-dup", "2.0.0", []string{f.copyID(v2)}, "owner_kept",
			facts.VendoredRoute{Kind: "replace-controller", Controller: "zz-b", Reason: "vendored_owner_kept"}, controller("zz-b", "owner_kept", "zz-b", "zz-dup")),
	}
	records := byID(built(t, f.input()).Records)
	g := records["res:.:vendored:zz-dup"]
	if g.Group == nil || g.Affected.Copies != 2 || g.Group.WorstBand != "critical" || g.Group.Owner == nil || g.Group.Owner.Version != "1.0.0, 2.0.0" {
		t.Fatalf("merged group: %+v %+v", g.Affected, g.Group)
	}
	if g.Group.Route != (Route{Class: ClassReplace, Package: "zz-b", Change: changeNone}) {
		t.Fatalf("merged route %+v, want replace zz-b by the combining order", g.Group.Route)
	}
	for name, want := range map[string]string{"zz-a": "zz-dup 1.0.0 *", "zz-b": "zz-dup 2.0.0 *"} {
		if got := detailOwners(t, records["dep:package.json:"+name]); !slices.Equal(got, []string{want}) {
			t.Errorf("%s vendored_owners %v, want %s", name, got, want)
		}
	}
}
