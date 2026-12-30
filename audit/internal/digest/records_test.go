package digest

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/schema"
)

func loadDependencySchema(t *testing.T) map[string]any {
	t.Helper()
	data, err := schema.Raw(schema.Dependency)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func jsonNames(t reflect.Type) []string {
	var names []string
	for i := range t.NumField() {
		tag := t.Field(i).Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name != "" && name != "-" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func TestRecordTypesMatchSchema(t *testing.T) {
	doc := loadDependencySchema(t)
	defs := doc["$defs"].(map[string]any)
	props := func(def string) []string {
		d, ok := defs[def].(map[string]any)
		if !ok {
			t.Fatalf("schema lacks $defs/%s", def)
		}
		p, _ := d["properties"].(map[string]any)
		return slices.Sorted(maps.Keys(p))
	}
	for typ, def := range map[reflect.Type]string{
		reflect.TypeFor[ProjectRef](): "ProjectRef", reflect.TypeFor[Opaque](): "Opaque", reflect.TypeFor[Usage](): "Usage",
		reflect.TypeFor[Surface](): "Surface", reflect.TypeFor[Counts](): "Counts", reflect.TypeFor[AdvisoryRefs](): "AdvisoryRefs",
		reflect.TypeFor[Action](): "Action", reflect.TypeFor[Target](): "Target", reflect.TypeFor[CodeChange](): "CodeChange",
		reflect.TypeFor[Pointer](): "Pointer", reflect.TypeFor[Cleared](): "Cleared", reflect.TypeFor[Doubt](): "Doubt", reflect.TypeFor[Left](): "Left",
		reflect.TypeFor[Alternative](): "Alternative", reflect.TypeFor[ResidualCause](): "ResidualCause",
		reflect.TypeFor[PackageCount](): "PackageCount", reflect.TypeFor[OwnerRef](): "OwnerRef", reflect.TypeFor[RuntimeMove](): "RuntimeMove",
		reflect.TypeFor[SetInfo](): "SetInfo", reflect.TypeFor[PackageMove](): "PackageMove", reflect.TypeFor[GroupInfo](): "GroupInfo",
		reflect.TypeFor[Route](): "Route",
	} {
		if got, want := jsonNames(typ), props(def); !slices.Equal(got, want) {
			t.Errorf("%s fields %v, schema %v", typ.Name(), got, want)
		}
	}
	// Record is the union of the five kind branches; each branch is a subset.
	union := map[string]bool{}
	recordFields := jsonNames(reflect.TypeFor[Record]())
	for _, def := range []string{"DependencyRecord", "RuntimeRecord", "SetRecord", "PackageRecord", "ResidualGroupRecord"} {
		for _, name := range props(def) {
			union[name] = true
			if !slices.Contains(recordFields, name) {
				t.Errorf("%s property %s is not a Record field", def, name)
			}
		}
	}
	if got := slices.Sorted(maps.Keys(union)); !slices.Equal(got, recordFields) {
		t.Errorf("Record fields %v, union of kinds %v", recordFields, got)
	}
	// The kind table: which common fields each kind carries.
	for def, absent := range map[string][]string{
		"PackageRecord":       {"order", "standalone_clears", "leaves", "open_after"},
		"ResidualGroupRecord": {"order", "action", "clears", "leaves", "standalone_clears", "open_after", "basis"},
	} {
		for _, name := range absent {
			if slices.Contains(props(def), name) {
				t.Errorf("%s carries %s", def, name)
			}
		}
	}
}

func TestDependencyRecordsValidate(t *testing.T) {
	res := built(t, twoControllers(t).input())
	if len(res.Records) == 0 {
		t.Fatal("no records")
	}
	records := byID(res.Records)
	mutate := func(id string, change func(map[string]any)) []byte {
		line, err := EncodeRecord(records[id])
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(line, &doc); err != nil {
			t.Fatal(err)
		}
		change(doc)
		data, _ := json.Marshal(doc)
		return data
	}
	dep, rt, pkg := "dep:package.json:zz-ctl-b", "rt:.:node", "pkg:.:refresh:zz-shared"
	for _, tc := range []struct {
		name     string
		document []byte
	}{
		{"note outside the closed list", mutate(dep, func(d map[string]any) { d["notes"] = []any{"free text"} })},
		{"alternative status outside the closed list", mutate(dep, func(d map[string]any) {
			d["alternatives"] = []any{map[string]any{"kind": "minimum", "target": "2.1.0", "change": "minor", "clears": 1, "status": "maybe"}}
		})},
		{"command reason outside the closed list", mutate(dep, func(d map[string]any) { d["action"].(map[string]any)["command_reason"] = "because" })},
		{"runtime status outside the closed list", mutate(rt, func(d map[string]any) { d["runtime"].(map[string]any)["current_status"] = "fine" })},
		{"reason code with package text", mutate(dep, func(d map[string]any) { d["residual"].([]any)[0].(map[string]any)["reason"] = "admits zz 1.0" })},
		{"package record with order", mutate(pkg, func(d map[string]any) { d["order"] = 3 })},
		{"package record with leaves", mutate(pkg, func(d map[string]any) {
			d["leaves"] = map[string]any{"copies": 0, "by_band": map[string]any{}, "by_reason": map[string]any{}}
		})},
		{"package record without set_id", mutate(pkg, func(d map[string]any) { delete(d["package"].(map[string]any), "set_id") })},
		{"unknown kind", mutate(pkg, func(d map[string]any) { d["kind"] = "other" })},
	} {
		if err := schema.Validate(schema.Dependency, tc.document, schema.Current); err == nil {
			t.Errorf("%s: validated", tc.name)
		}
	}
	group := groupRecord("res:.:shared:zz-x", ClassReplace, "high")
	line, _ := EncodeRecord(group)
	if err := schema.Validate(schema.Dependency, line, schema.Current); err != nil {
		t.Fatalf("residual group: %v", err)
	}
	group.Action = &Action{Class: ClassNone}
	group.Basis = basisPlan
	line, _ = EncodeRecord(group)
	if err := schema.Validate(schema.Dependency, line, schema.Current); err == nil {
		t.Fatal("a residual group with action and basis validated")
	}
}

func TestDependencyRecordCaps(t *testing.T) {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-big", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-owner", "^1.0.0", "dev", "1.0.0")
	var covered []string
	f.rec("rec-big", "zz-big", "candidate-found")
	// Realistic long scoped names, for a refresh set and an override set of 120 members each.
	for i := range 120 {
		name := fmt.Sprintf("@zz-scope-name/zz-package-name-%03d", i)
		location := loc("zz-big/node_modules/" + name)
		f.affected(location, name, "1.0.0", "prod", "high", "zz-big")
		f.action("child-refresh", name, location, "1.0.0", "1.0.1", "patch", "rec-big")
		covered = append(covered, location)
	}
	f.declare("zz-forced", "^1.0.0", "prod", "1.0.0")
	f.rec("rec-forced", "zz-forced", "unknown")
	for i := range 120 {
		name := fmt.Sprintf("@zz-scope-name/zz-forced-name-%03d", i)
		location := loc("zz-forced/node_modules/" + name)
		f.affected(location, name, "1.0.0", "prod", "high", "zz-forced")
		f.remain(location, "range_excludes", step("override", name, location, "1.0.0", "1.0.1", "patch"))
	}
	f.recs[0].Covered = nil
	for _, location := range covered {
		f.recs[0].Covered = append(f.recs[0].Covered, facts.RecommendationCopy{Location: location})
	}
	f.cover(covered...)
	yes := true
	f.rec("rec-owner", "zz-owner", "unknown")
	for i := range 60 {
		name := fmt.Sprintf("zz-vendored-%02d", i)
		location := loc("zz-owner/node_modules/" + name)
		c := f.affected(location, name, "1.0.0", "dev", "critical", "zz-owner")
		c.Bundled, c.BundleOwner = &yes, loc("zz-owner")
		f.remain(location, "bundle_unverified")
	}
	res := built(t, f.input())
	records := byID(res.Records)
	set, group := records["set:.:refresh"], records["res:.:vendored:zz-owner"]
	if len(set.Set.Members) != 50 || set.Set.MembersMore != 70 || len(set.Clears.Refs) != 20 || set.Clears.More != 100 {
		t.Fatalf("set caps: members %d+%d refs %d+%d", len(set.Set.Members), set.Set.MembersMore, len(set.Clears.Refs), set.Clears.More)
	}
	// The refresh command is split into six commands of 20 names, the override set has 120
	// pkg set commands and the closing install; both are cut from the end to fit.
	for id, total := range map[string]int{"set:.:refresh": 6, "set:.:override": 121} {
		s := records[id]
		if s.Action.CommandsMore == 0 || len(s.Action.Commands)+s.Action.CommandsMore != total {
			t.Errorf("%s: commands %d, commands_more %d, want %d in all", id, len(s.Action.Commands), s.Action.CommandsMore, total)
		}
		t.Logf("%s: %d commands kept, %d cut", id, len(s.Action.Commands), s.Action.CommandsMore)
	}
	if o := records["set:.:override"].Action.Commands; o[len(o)-1] != "npm install --package-lock-only" {
		t.Errorf("override set does not end with the lockfile command: %v", o[len(o)-1])
	}
	for _, c := range records["set:.:refresh"].Action.Commands {
		if n := len(strings.Fields(c)) - 2; n > 20 {
			t.Errorf("refresh command names %d packages", n)
		}
	}
	if len(group.Group.Packages) != 20 || group.Group.PackagesMore != 40 || len(group.Group.Refs) != 20 || group.Group.More != 40 {
		t.Fatalf("group caps: packages %d+%d refs %d+%d", len(group.Group.Packages), group.Group.PackagesMore, len(group.Group.Refs), group.Group.More)
	}
	if owner := records["dep:package.json:zz-owner"]; len(owner.Leaves.Refs) != 20 || owner.Leaves.More != 40 || len(owner.Advisories.IDs) != 20 || owner.Advisories.More != 40 {
		t.Fatalf("leaves and advisory caps: %+v %+v", owner.Leaves, owner.Advisories)
	}
	// Usage on six surfaces (filled by specification 04) and three alternatives on one row.
	big := records["dep:package.json:zz-big"]
	big.Usage = &Usage{Status: "referenced", Confidence: "hint", Surfaces: map[string]Surface{}}
	for i, surface := range []string{"code", "scripts", "ci", "config", "markup", "other"} {
		where := []string{"src/zz-module-with-a-long-name/index.js:12"}
		if i == 0 {
			where = []string{"src/zz-a/very/long/path/to/file-one.js:10", "src/zz-b/very/long/path/to/file-two.js:20", "src/zz-c/very/long/path/to/file-three.js:30"}
		}
		big.Usage.Surfaces[surface] = Surface{Count: 40, Files: 12, Where: where, Categories: []string{"import", "require"}}
	}
	for _, target := range []string{"1.1.0", "2.0.0", "3.0.0"} {
		big.Alternatives = append(big.Alternatives, Alternative{Kind: alternativeFull, Target: target, Change: "major", Clears: 100, Leaves: intp(20), LeavesWorst: "critical", Status: "partial", Reason: "range_excludes"})
	}
	all := append(slices.Clone(res.Records), big)
	for _, r := range all {
		line, err := EncodeRecord(r)
		if err != nil {
			t.Fatal(err)
		}
		if len(line) > RecordLimit {
			t.Errorf("%s is %d bytes", r.ID, len(line))
		}
		if err := schema.Validate(schema.Dependency, line, schema.Current); err != nil {
			t.Errorf("%s: %v", r.ID, err)
		}
	}
}

// longSetFixture has a refresh set and an override set of 120 members with long scoped names.
func longSetFixture(t *testing.T) *fixture {
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-big", "^1.0.0", "prod", "1.0.0")
	f.declare("zz-forced", "^1.0.0", "prod", "1.0.0")
	f.rec("rec-big", "zz-big", "candidate-found")
	f.rec("rec-forced", "zz-forced", "unknown")
	for i := range 120 {
		name := fmt.Sprintf("@zz-scope-name/zz-package-name-%03d", i)
		location := loc("zz-big/node_modules/" + name)
		f.affected(location, name, "1.0.0", "prod", "high", "zz-big")
		f.action("child-refresh", name, location, "1.0.0", "1.0.1", "patch", "rec-big")
		f.cover(location)
		forced := fmt.Sprintf("@zz-scope-name/zz-forced-name-%03d", i)
		at := loc("zz-forced/node_modules/" + forced)
		f.affected(at, forced, "1.0.0", "prod", "high", "zz-forced")
		f.remain(at, "range_excludes", step("override", forced, at, "1.0.0", "1.0.1", "patch"))
	}
	return f
}

// TestSetCommandsRenderWhole checks that a set whose commands were cut to fit its record
// prints its whole command in digest.md, the same from stored records as from a fresh build.
func TestSetCommandsRenderWhole(t *testing.T) {
	res := built(t, longSetFixture(t).input())
	fresh, _ := Render(res.Header, res.Records)
	data, err := Encode(res.Records)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := Render(res.Header, stored)
	if string(fresh) != string(again) {
		t.Fatal("digest.md differs when rendered from stored records")
	}
	records := byID(res.Records)
	refresh, override := records["set:.:refresh"], records["set:.:override"]
	if refresh.Action.CommandsMore == 0 || override.Action.CommandsMore == 0 {
		t.Fatal("fixture commands were not cut")
	}
	var names []string
	for i := range 120 {
		names = append(names, fmt.Sprintf("@zz-scope-name/zz-package-name-%03d", i))
	}
	want := "`npm update " + strings.Join(names, " ") + "`."
	if !strings.Contains(entryLine(string(fresh), refresh.ID), want) {
		t.Fatal("the refresh set's whole command is not printed")
	}
	entry := entryLine(string(fresh), override.ID)
	if strings.Count(entry, "npm pkg set") != 120 || !strings.Contains(entry, "then `npm install --package-lock-only`. ") {
		t.Fatalf("the override set's whole command is not printed: %d pkg set", strings.Count(entry, "npm pkg set"))
	}
}

func TestDigestCommands(t *testing.T) {
	cc := func(tool, version string, workspace bool, table Confirmations) commandContext {
		return commandContext{tool: tool, version: version, workspace: workspace, confirmations: table}
	}
	npm12, pnpm12 := cc("npm", "12.2.0", false, allConfirmed), cc("pnpm", "12.23.0", false, allConfirmed)
	for _, tc := range []struct {
		name   string
		ctx    commandContext
		s      subject
		target string
		want   []string
		reason string
	}{
		{"npm production", npm12, subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}, "1.2.0", []string{"npm install zz-a@1.2.0"}, ""},
		{"npm development", npm12, subject{name: "zz-a", section: "devDependencies", declared: "^1.0.0", manifest: "package.json"}, "1.2.0", []string{"npm install --save-dev zz-a@1.2.0"}, ""},
		{"npm optional", npm12, subject{name: "zz-a", section: "optionalDependencies", declared: "^1.0.0", manifest: "package.json"}, "1.2.0", []string{"npm install --save-optional zz-a@1.2.0"}, ""},
		{"npm exact pin, scoped", npm12, subject{name: "@zz-scope/a", section: "dependencies", declared: "1.0.0", manifest: "package.json"}, "1.2.0", []string{"npm install --save-exact @zz-scope/a@1.2.0"}, ""},
		{"pnpm development", pnpm12, subject{name: "zz-a", section: "devDependencies", declared: "^1.0.0", manifest: "package.json"}, "1.2.0", []string{"pnpm add --ignore-scripts -D zz-a@1.2.0"}, ""},
		{"pnpm workspace member", pnpm12, subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "packages/web/package.json"}, "1.2.0", []string{"pnpm add --ignore-scripts --filter ./packages/web zz-a@1.2.0"}, ""},
		{"pnpm workspace root", cc("pnpm", "12.23.0", true, allConfirmed), subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}, "1.2.0", []string{"pnpm add --ignore-scripts -w zz-a@1.2.0"}, ""},
		// An install of the declared name would replace the alias by the package of that name.
		{"npm alias", npm12, subject{name: "zz-alias", section: "dependencies", declared: "npm:zz-a@1.0.0", manifest: "package.json"}, "1.2.0", nil, commandUnverified},
		{"pnpm alias", pnpm12, subject{name: "zz-alias", section: "dependencies", declared: "npm:zz-a@1.0.0", manifest: "package.json"}, "1.2.0", nil, commandUnverified},
		{"name outside the grammar", npm12, subject{name: "ZZ A; rm", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}, "1.2.0", nil, commandUnverified},
		{"version outside the grammar", npm12, subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}, "1.2.0 && x", nil, commandUnverified},
		{"no confirmation recorded", cc("npm", "12.2.0", false, Confirmations{}), subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}, "1.2.0", nil, commandUnverified},
		// No pnpm template is confirmed: the check with the real pnpm found none to be right.
		{"pnpm 12 is not confirmed", cc("pnpm", "12.23.0", false, confirmed), subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}, "1.2.0", nil, commandUnverified},
		{"pnpm 11 is not confirmed", cc("pnpm", "11.25.0", false, confirmed), subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}, "1.2.0", nil, commandUnverified},
		{"another major", cc("npm", "13.0.0", false, confirmed), subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}, "1.2.0", nil, commandUnverified},
		{"opaque declaration", npm12, subject{name: "zz-a", section: "dependencies", manifest: "package.json", opaque: &Opaque{Source: "git"}}, "1.2.0", nil, commandOpaque},
		{"other ecosystem tool", cc("composer", "2.8.0", false, allConfirmed), subject{name: "zz/a", section: "require", declared: "^1.0", manifest: "composer.json"}, "1.2.0", nil, commandNotImpl},
	} {
		got, reason := tc.ctx.installCommand(&tc.s, tc.target, ".")
		if !slices.Equal(got, tc.want) || reason != tc.reason {
			t.Errorf("%s: %v %q, want %v %q", tc.name, got, reason, tc.want, tc.reason)
		}
	}
	for _, version := range []string{"11.25.0", "12.23.0"} {
		s := subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}
		if got, reason := cc("pnpm", version, false, confirmed).removeCommand(&s, "."); got != nil || reason != commandUnverified {
			t.Errorf("pnpm %s remove: %v %q, want no command", version, got, reason)
		}
	}
	if got, _ := npm12.refreshCommand([]string{"zz-b", "zz-a.js", "zz-b", "@zz-scope/c"}); !slices.Equal(got, []string{"npm update @zz-scope/c zz-a.js zz-b"}) {
		t.Errorf("refresh %v", got)
	}
	// The release-age limit goes to every npm command that chooses versions.
	aged := npm12
	aged.before = publishLimit(time.Date(2026, 12, 8, 10, 0, 0, 5e6, time.UTC), 1440)
	const limit = " --before=2026-12-07T10:00:00.005Z"
	zzA := subject{name: "zz-a", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}
	install, _ := aged.installCommand(&zzA, "1.2.0", ".")
	refresh, _ := aged.refreshCommand([]string{"zz-b"})
	override, _ := aged.overrideCommands([][2]string{{"zz-b", "2.0.0"}})
	scoped, _ := aged.scopedOverrideCommands([]OverrideMove{{Name: "zz-b", From: "1.0.0", To: "2.0.0"}})
	if len(scoped) < 2 || !strings.HasSuffix(scoped[len(scoped)-1], limit) || strings.Contains(strings.Join(scoped[:len(scoped)-1], ""), "--before") {
		t.Errorf("scoped override with a limit: %q", scoped)
	}
	remove, _ := aged.removeCommand(&zzA, ".")
	if len(install) != 1 || !strings.Contains(install[0], limit) || len(refresh) != 1 || !strings.Contains(refresh[0], limit) ||
		len(override) != 2 || strings.Contains(override[0], "--before") || !strings.HasSuffix(override[1], limit) || strings.Contains(strings.Join(remove, ""), "--before") {
		t.Errorf("commands with a limit: %q %q %q %q", install, refresh, override, remove)
	}
	if got := publishLimit(time.Time{}, 1440) + publishLimit(time.Now(), 0); got != "" {
		t.Errorf("a limit without a saved time or minimum: %q", got)
	}
	if got, _ := cc("pnpm", "12.23.0", true, allConfirmed).refreshCommand([]string{"zz-b"}); !slices.Equal(got, []string{"pnpm update -r zz-b"}) {
		t.Errorf("pnpm workspace refresh %v", got)
	}
	got, _ := npm12.overrideCommands([][2]string{{"zz-a.js", "1.0.1"}, {"@zz-scope/c", "2.0.0"}, {"bad name!", "1.0.0"}})
	if want := []string{"npm pkg set 'overrides[zz-a.js]=1.0.1'", "npm pkg set 'overrides[@zz-scope/c]=2.0.0'", "npm install --package-lock-only"}; !slices.Equal(got, want) {
		t.Errorf("override %v", got)
	}
	got, _ = pnpm12.overrideCommands([][2]string{{"zz-a.js", "1.0.1"}})
	if want := []string{"pnpm pkg set 'pnpm.overrides[zz-a.js]=1.0.1'", "pnpm install --lockfile-only"}; !slices.Equal(got, want) {
		t.Errorf("pnpm override %v", got)
	}
	// The recorded table: the npm 12 templates are confirmed, and no pnpm template is.
	pnpmRecorded := cc("pnpm", "12.23.0", false, confirmed)
	if _, reason := pnpmRecorded.refreshCommand([]string{"zz-a"}); reason != commandUnverified {
		t.Errorf("pnpm refresh reason %q", reason)
	}
	if _, reason := pnpmRecorded.overrideCommands([][2]string{{"zz-a", "1.0.0"}}); reason != commandUnverified {
		t.Errorf("pnpm override reason %q", reason)
	}
	// manifest_edit follows the table through the builder.
	f := newFixture(t)
	f.confirm = &allConfirmed
	f.declare("zz-d", "^1.0.0", "prod", "1.0.0")
	child := loc("zz-d/node_modules/zz-c")
	f.affected(child, "zz-c", "1.0.0", "prod", "high", "zz-d")
	f.rec("rec-d", "zz-d", "candidate-found", child)
	f.action("parent-upgrade", "zz-d", loc("zz-d"), "1.0.0", "1.1.0", "minor", "rec-d")
	f.action("child-refresh", "zz-c", child, "1.0.0", "1.0.1", "patch", "rec-d")
	f.cover(child)
	records := byID(built(t, f.input()).Records)
	if d, s := records["dep:package.json:zz-d"], records["set:.:refresh"]; !d.Action.ManifestEdit || s.Action.ManifestEdit {
		t.Errorf("manifest_edit: dependency %v, refresh set %v", d.Action.ManifestEdit, s.Action.ManifestEdit)
	}
}

func TestDependencyIDNormalization(t *testing.T) {
	for _, tc := range []struct{ ecosystem, manifest, name, want string }{
		{"npm", "package.json", "@Zz-Scope/zz-a", "dep:package.json:@Zz-Scope/zz-a"},
		{"pnpm", "packages/web/package.json", "zz-a.js", "dep:packages/web/package.json:zz-a.js"},
		{"python", "requirements.txt", "Zz.Lib__Name", "dep:requirements.txt:zz-lib-name"},
		{"python", "requirements-dev.txt", "Zz.Lib__Name", "dep:requirements-dev.txt:zz-lib-name"},
		{"composer", "composer.json", "Zz-Vendor/Zz-Name", "dep:composer.json:zz-vendor/zz-name"},
	} {
		if got := DependencyID(tc.ecosystem, tc.manifest, tc.name); got != tc.want {
			t.Errorf("%s %s %s: %s, want %s", tc.ecosystem, tc.manifest, tc.name, got, tc.want)
		}
	}
	if DependencyID("python", "requirements.txt", "zz") == DependencyID("python", "requirements-dev.txt", "zz") {
		t.Fatal("two requirement files in one directory share an ID")
	}
	if ManifestPath("npm", "services/api", "package.json") != "services/api/package.json" || ManifestPath("npm", ".", "package.json") != "package.json" {
		t.Fatal("manifest path is not joined with the project directory")
	}
}

func TestDigestSingleVersionEcosystems(t *testing.T) {
	for _, file := range []string{"vuln-symfony.findings.json", "threatbyte.findings.json", "monorepo.findings.json"} {
		t.Run(file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "golden", file))
			if err != nil {
				t.Fatal(err)
			}
			var f model.Findings
			if err := json.Unmarshal(data, &f); err != nil {
				t.Fatal(err)
			}
			in := Input{Findings: f}
			f.Remediation = &model.Remediation{}
			for _, p := range f.Projects {
				status := "computed"
				var reasons []string
				if p.Ecosystem != "npm" && p.Ecosystem != "pnpm" {
					status, reasons = "unsupported", []string{"ecosystem"}
				}
				in.Copies = append(in.Copies, facts.ProjectCopies{Dir: p.Dir, Ecosystem: p.Ecosystem, Status: status, Reasons: reasons})
				f.Remediation.Projects = append(f.Remediation.Projects, model.RemediationProject{Dir: p.Dir, Ecosystem: p.Ecosystem, Copies: status, Reasons: reasons})
			}
			in.Findings = f
			res := Build(in)
			checkAccounting(t, in, res)
			md, _ := Render(res.Header, res.Records)
			found := false
			for _, p := range res.Header.Projects {
				if p.Ecosystem == "npm" || p.Ecosystem == "pnpm" {
					continue
				}
				found = true
				for _, r := range res.Records {
					if r.Project.Dir == p.Dir && r.Project.Ecosystem == p.Ecosystem {
						t.Errorf("records for a %s project", p.Ecosystem)
					}
				}
				if p.State != stateNoCopies || p.Reason != "unsupported: ecosystem" {
					t.Errorf("%s: state %d reason %q", p.Dir, p.State, p.Reason)
				}
				total, known := libraryCopies(f.Projects[p.index])
				if p.Affected != total || p.AffectedKnown != known {
					t.Errorf("%s: affected %d/%v, want %d/%v", p.Dir, p.Affected, p.AffectedKnown, total, known)
				}
				if strings.Contains(string(md), "## Actions in order: `"+p.Dir+"` ("+p.Ecosystem) {
					t.Errorf("%s has an action table", p.Dir)
				}
			}
			if !found || !strings.Contains(string(md), "; copies not computed (unsupported: ecosystem).") {
				t.Fatalf("digest lacks the run condition:\n%s", md)
			}
		})
	}
}

func TestDigestWithoutCompanion(t *testing.T) {
	t.Run("state 2: copies without candidates", func(t *testing.T) {
		for _, limited := range []bool{false, true} {
			f := twoControllers(t)
			f.noCand = true
			in := f.input()
			want := "Candidate evaluation: off."
			if limited {
				in.Findings.Remediation.Projects[0].Reasons = []string{"candidate_companion_limit"}
				want = "Candidate evaluation: limited: candidate_companion_limit."
			}
			res := built(t, in)
			md, _ := Render(res.Header, res.Records)
			if !strings.Contains(string(md), want) {
				t.Fatalf("lacks %q", want)
			}
			for _, r := range res.Records {
				if r.Kind != KindDependency {
					if r.Kind != KindResidual {
						t.Fatalf("state 2 wrote a %s record", r.Kind)
					}
					continue
				}
				if r.Action.Class != ClassNone || r.Basis != basisStep || r.Action.Target != "" || len(r.Action.Commands) != 0 ||
					r.Action.CommandReason != commandNoClass || *r.StandaloneClears != 0 || r.Clears.Copies != 0 || r.Leaves.Copies != r.Affected.Copies {
					t.Fatalf("state 2 row %s: %+v", r.ID, r)
				}
			}
		}
	})
	for _, tc := range []struct {
		name   string
		change func(*Input)
		reason string
	}{
		{"no companion", func(in *Input) { in.Copies, in.Candidates, in.Findings.Remediation = nil, nil, nil }, "no companion"},
		{"companion limit", func(in *Input) {
			in.Copies, in.Candidates = nil, nil
			in.Findings.Remediation.Projects[0].Copies, in.Findings.Remediation.Projects[0].Reasons = "partial", []string{"companion_limit"}
		}, "companion_limit"},
		{"unsupported lockfile", func(in *Input) { in.Copies[0].Status, in.Copies[0].Reasons = "unsupported", []string{"lockfile_v1"} }, "unsupported: lockfile_v1"},
		{"no lockfile", func(in *Input) {
			in.Copies[0].Status, in.Copies[0].Reasons = "partial", []string{"lockfile_unavailable"}
		}, "lockfile_unavailable"},
	} {
		t.Run("state 3: "+tc.name, func(t *testing.T) {
			f := twoControllers(t)
			in := f.input()
			n := 3
			for i := range in.Findings.Projects[0].Libraries {
				in.Findings.Projects[0].Libraries[i].AffectedCopies = &n
			}
			tc.change(&in)
			in.Findings.Totals = &model.Totals{Copies: intp(999)}
			res := Build(in)
			if res.Unbalanced != "" || len(res.Records) != 0 {
				t.Fatalf("records %d unbalanced %q", len(res.Records), res.Unbalanced)
			}
			md, _ := Render(res.Header, res.Records)
			text := string(md)
			want := "This report has no step-by-step plan for npm (copies not computed: `" + tc.reason + "`)."
			if strings.Count(text, want) != 2 || strings.Contains(text, "| Scope |") || strings.Contains(text, "0 affected copies") || !strings.Contains(text, "copies not computed ("+tc.reason+")") || strings.Contains(text, "999") {
				t.Fatalf("digest:\n%s", text)
			}
			if p := res.Header.Projects[0]; p.Affected != 12 || !p.AffectedKnown {
				t.Fatalf("state-3 count %d/%v, want the sum of affected_copies", p.Affected, p.AffectedKnown)
			}
		})
	}
}

func TestDigestUnattributedCopies(t *testing.T) {
	f := twoControllers(t)
	f.affected(loc("zz-orphan"), "zz-orphan", "1.0.0", "prod", "high")
	res := built(t, f.input())
	records := byID(res.Records)
	group, ok := records["res:.:unattributed"]
	if !ok || group.Group.By != groupUnattributed || group.Affected.Copies != 1 || group.Group.ByReason[ReasonUnattributed] != 1 {
		t.Fatalf("unattributed group %+v", group.Group)
	}
	last := 0
	for _, r := range res.Records {
		if r.OpenAfter != nil {
			last = *r.OpenAfter
		}
	}
	if last != 2 {
		t.Fatalf("open_after of the last row %d, want the left total 2", last)
	}
}

func TestDigestPartialAndUnknownCopies(t *testing.T) {
	f := twoControllers(t)
	f.copies.Status, f.copies.Reasons, f.copies.Complete = "partial", []string{"route_limit"}, false
	// The cut copy keeps only the path recorded before the limit.
	cut := f.affected(loc("zz-ctl-a/node_modules/zz-cut"), "zz-cut", "1.0.0", "prod", "high", "zz-ctl-a")
	_ = cut
	f.affected(loc("zz-ctl-a/node_modules/zz-unknown-scope"), "zz-unknown-scope", "1.0.0", "unknown", "low", "zz-ctl-a")
	in := f.input()
	res := built(t, in)
	records := byID(res.Records)
	if _, unattributed := records["res:.:unattributed"]; unattributed {
		t.Fatal("a cut copy was counted as unattributed")
	}
	a := records["dep:package.json:zz-ctl-a"]
	if a.Affected.Unknown != 1 || a.Leaves.Copies != 2 {
		t.Fatalf("zz-ctl-a affected %+v leaves %+v", a.Affected, a.Leaves)
	}
	md, _ := Render(res.Header, res.Records)
	text := string(md)
	for _, want := range []string{"Copies: partial (route_limit).", "| unknown | 0 | 0 | 0 | 1 | 1 |", "1 of unknown scope"} {
		if !strings.Contains(text, want) {
			t.Fatalf("digest lacks %q:\n%s", want, text)
		}
	}
}

// idCopies assesses a lockfile fixture of audit/testdata/ids with every copy of the flagged
// packages affected, as 02's copy ID test does.
func idCopies(t *testing.T, ecosystem, stage string) (facts.ProjectCopies, model.Project, *facts.Graph) {
	t.Helper()
	name, read := "package-lock.json", npm.CopyGraph
	if ecosystem == "pnpm" {
		name, read = "pnpm-lock.yaml", pnpm.CopyGraph
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "ids", stage, ecosystem, name))
	if err != nil {
		t.Fatal(err)
	}
	graph, err := read(data, []string{"."})
	if err != nil {
		t.Fatal(err)
	}
	project := model.Project{Dir: ".", Ecosystem: ecosystem, Status: "audited", Workspaces: []string{"."}, Tool: model.Tool{Name: ecosystem, Version: "12.0.0"}}
	seen := map[string]bool{}
	for _, node := range graph.Nodes {
		key := node.Name + "@" + node.Version
		if slices.Contains([]string{"qs", "debug", "orphan"}, node.Name) && !seen[key] {
			seen[key] = true
			project.Libraries = append(project.Libraries, model.Library{Name: node.Name, Version: node.Version, Scope: "prod",
				Advisories: []model.Advisory{{IDs: []string{"GHSA-" + node.Name}, Severity: "high", Affected: "<99.0.0", Source: "npm"}}})
		}
	}
	model.SortLibraries(project.Libraries)
	return facts.Assess(graph, project, "all", nil, npm.MatchRange), project, &graph
}

func TestRecordIDsPersistAcrossFix(t *testing.T) {
	ids := func(in Input) map[string]Record {
		res := Build(in)
		if res.Unbalanced != "" {
			t.Fatal(res.Unbalanced)
		}
		return byID(res.Records)
	}
	for _, ecosystem := range []string{"npm", "pnpm"} {
		t.Run(ecosystem, func(t *testing.T) {
			stage := func(name string) map[string]Record {
				copies, project, graph := idCopies(t, ecosystem, name)
				f := model.Findings{GeneratedAt: "2026-12-08T00:00:00Z", Scope: "all", Projects: []model.Project{project},
					Remediation: &model.Remediation{Projects: []model.RemediationProject{{Dir: ".", Ecosystem: ecosystem, Copies: copies.Status}}}}
				return ids(Input{Findings: f, Copies: []facts.ProjectCopies{copies}, Projects: []ProjectInput{{Graph: graph}}})
			}
			before, after := stage("before"), stage("after")
			for id, r := range before {
				if strings.ContainsAny(strings.TrimPrefix(id, "dep:package.json:"), "0123456789") && !strings.HasPrefix(id, "res:") {
					t.Errorf("ID %s may carry a version", id)
				}
				if _, kept := after[id]; !kept && r.Kind != KindDependency {
					t.Errorf("%s %s did not survive the fix", r.Kind, id)
				}
			}
			for _, id := range []string{"dep:package.json:express", "dep:package.json:debug"} {
				if _, ok := before[id]; !ok {
					t.Errorf("before lacks %s", id)
				} else if _, ok := after[id]; !ok {
					t.Errorf("%s changed across the fix", id)
				}
			}
		})
	}
	t.Run("shared-package group keeps its ID when its controllers change", func(t *testing.T) {
		build := func(controllers ...string) map[string]Record {
			f := newFixture(t)
			for _, name := range controllers {
				f.declare(name, "^1.0.0", "prod", "1.0.0")
			}
			f.affected(loc("zz-shared"), "zz-shared", "1.0.0", "prod", "high", controllers...)
			f.noCand = true
			return ids(f.input())
		}
		before, after := build("zz-a", "zz-b"), build("zz-a", "zz-c")
		g1, g2 := before["res:.:shared:zz-shared"], after["res:.:shared:zz-shared"]
		if g1.Group == nil || g2.Group == nil || slices.Equal(g1.Group.Controllers, g2.Group.Controllers) {
			t.Fatalf("groups %+v %+v", g1.Group, g2.Group)
		}
	})
}
