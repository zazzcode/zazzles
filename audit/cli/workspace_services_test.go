package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

const workspaceServices = "pnpm/workspace-services"

func TestWorkspaceServicesDetect(t *testing.T) {
	target := filepath.Join("../testdata", workspaceServices)
	d := run.Detect(target, "")
	if d.Partial || len(d.Projects) != 1 || layout(d.Projects) != "workspace" ||
		!slices.Equal(d.Projects[0].Workspaces, []string{".", "apps/a", "apps/b", "libs/common"}) {
		t.Fatalf("unexpected workspace discovery: %+v", d)
	}
}

func runWorkspaceServices(t *testing.T, env Env, target string, flags ...string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "bundle")
	args := append([]string{"run", "--target", target, "--out", out}, flags...)
	expect(t, 0, env, args...)
	return out
}

func TestWorkspaceServicesGolden(t *testing.T) {
	parallel(t)
	fakeTools(t, "pnpm")
	target := cloneFixture(t, t.TempDir(), workspaceServices)
	out := runWorkspaceServices(t, testEnv(), target)
	f := findings(t, out)
	p := f.Projects[0]
	if p.Status != "audited" || p.Lockfile == nil || p.Lockfile.SHA256 != digest(get(t, filepath.Join(target, "pnpm-lock.yaml"))) {
		t.Fatalf("unexpected project coverage or lockfile digest: %+v", p)
	}
	if len(p.Libraries) != 3 || slices.ContainsFunc(p.Libraries, func(library model.Library) bool { return library.Name == "zz-boot" }) {
		t.Fatalf("unexpected project libraries: %+v", p.Libraries)
	}
	if n := model.ManagerAdvisories(f.Limits); n != 1 {
		t.Fatalf("read %d advisories in pnpm's own packages from the limits, want 1: %q", n, f.Limits)
	}
	for _, name := range []string{"digest.md", "summary.md", "report.html"} {
		body := string(get(t, filepath.Join(out, name)))
		if !strings.Contains(body, "package-manager lockfile document present") ||
			!strings.Contains(body, "1 advisories, not attributed to the project") {
			t.Errorf("%s lacks the boot document condition", name)
		}
	}
	for _, file := range []string{"digest.md", "dependencies.jsonl"} {
		checkGolden(t, "workspace-services", file, out)
	}
}

func workspaceCopies(t *testing.T, out string) facts.ProjectCopies {
	t.Helper()
	var c copyCompanion
	if err := json.Unmarshal(get(t, filepath.Join(out, "remediation.json")), &c); err != nil {
		t.Fatal(err)
	}
	return c.Projects[0]
}

func TestMemberTable(t *testing.T) {
	parallel(t)
	fakeTools(t, "pnpm")
	out := runWorkspaceServices(t, testEnv(), cloneFixture(t, t.TempDir(), workspaceServices))
	p := workspaceCopies(t, out)
	want := map[string][]facts.MemberReach{
		"zz-private": {{Dir: ".", Scope: "prod"}, {Dir: "apps/a", Scope: "prod"}},
		"zz-shared":  {{Dir: "apps/a", Scope: "dev"}, {Dir: "apps/b", Scope: "prod"}, {Dir: "libs/common", Scope: "prod"}},
		"zz-dev":     {{Dir: "libs/common", Scope: "dev"}},
	}
	for _, c := range p.Copies {
		if !slices.Equal(c.Members, want[c.Name]) {
			t.Errorf("%s reaches %+v, want %+v", c.Name, c.Members, want[c.Name])
		}
		delete(want, c.Name)
	}
	if len(want) > 0 {
		t.Fatalf("missing copies: %v", want)
	}
	for _, name := range []string{"digest.md", "summary.md"} {
		body := string(get(t, filepath.Join(out, name)))
		if !strings.Contains(body, "| `apps/a` | 0/1/0/0/0 | 0/0/1/0/0 | 1 |") {
			t.Errorf("%s has no expected apps/a table row", name)
		}
	}
	if body := string(get(t, filepath.Join(out, "report.html"))); !strings.Contains(body, "<td><code>apps/a</code></td><td>0/1/0/0/0</td><td>0/0/1/0/0</td><td>1</td>") {
		t.Error("HTML report has no expected apps/a table row")
	}
}

func TestQueryMember(t *testing.T) {
	parallel(t)
	fakeTools(t, "pnpm")
	out := runWorkspaceServices(t, testEnv(), cloneFixture(t, t.TempDir(), workspaceServices))
	env := testEnv()
	getQuery := func(sub string, extra ...string) string {
		t.Helper()
		args := append([]string{"query", sub, "--bundle", out, "--member", "apps/a"}, extra...)
		return expect(t, 0, env, args...).stdout
	}
	normalized := expect(t, 0, env, "query", "deps", "--bundle", out, "--member", "./apps/a/")
	if normalized.stdout != getQuery("deps") {
		t.Fatal("equivalent workspace paths select different records")
	}
	summary := getQuery("summary")
	for _, part := range []string{`"total":2`, `"prod":1`, `"dev":1`, `"exclusive":1`} {
		if !strings.Contains(summary, part) {
			t.Errorf("missing %q in %s", part, summary)
		}
	}
	var want []string
	for _, line := range bytes.Split(bytes.TrimSpace(get(t, filepath.Join(out, "dependencies.jsonl"))), []byte("\n")) {
		var r depdigest.Record
		if err := json.Unmarshal(line, &r); err != nil {
			t.Fatal(err)
		}
		if r.Kind == depdigest.KindDependency && (r.Clears != nil && slices.Contains(r.Clears.Members, "apps/a") ||
			r.Leaves != nil && slices.Contains(r.Leaves.Members, "apps/a")) {
			want = append(want, string(line))
		}
	}
	if got := strings.TrimSpace(getQuery("deps")); len(want) == 0 || got != strings.Join(want, "\n") {
		t.Fatalf("member dependency records: %s", got)
	}
	if got := getQuery("advisories"); strings.Contains(got, "zz-dev") || !strings.Contains(got, "zz-shared") {
		t.Fatalf("member advisories: %s", got)
	}
	if got := getQuery("why", "zz-private"); !strings.Contains(got, `"roots":1`) {
		t.Fatalf("member routes: %s", got)
	}
	expect(t, exitUsage, env, "query", "validate", "--bundle", out, "--member", "apps/a")
}

func TestMemberAttributionUnavailable(t *testing.T) {
	parallel(t)
	fakeTools(t, "pnpm")
	target := cloneFixture(t, t.TempDir(), workspaceServices)
	filename := filepath.Join(target, "pnpm-lock.yaml")
	lock := strings.Replace(string(get(t, filename)), "settings:\n", "settings:\n  excludeLinksFromLockfile: true\n", 1)
	put(t, filename, []byte(lock))
	out := runWorkspaceServices(t, testEnv(), target)
	copies := workspaceCopies(t, out)
	if len(copies.MemberClosures) > 0 || copies.MemberReason == "" || slices.ContainsFunc(copies.Copies, func(c facts.Copy) bool { return len(c.Members) != 0 }) {
		t.Fatalf("unexpected member evidence: %+v", copies)
	}
	body := string(get(t, filepath.Join(out, "digest.md")))
	if !strings.Contains(body, "excludeLinksFromLockfile: true") || strings.Contains(body, "Workspace members of") {
		t.Fatalf("unexpected digest member section: %s", body)
	}
	got := expect(t, exitUsage, testEnv(), "query", "summary", "--bundle", out, "--member", "apps/a")
	if !strings.Contains(got.stderr, "excludeLinksFromLockfile") {
		t.Fatal(got.stderr)
	}
}

func TestLockDocuments(t *testing.T) {
	lock := get(t, filepath.Join("../testdata", workspaceServices, "pnpm-lock.yaml"))
	inventory, err := pnpm.Inventory(lock, []string{"."}, "all")
	if err != nil || len(inventory) != 1 || inventory[0].Name != "zz-private" {
		t.Fatalf("inventory %v, error %v", inventory, err)
	}
	engines, err := pnpm.LockEngines(lock)
	if err != nil || engines["zz-private@1.0.0"] == nil || engines["zz-boot@1.0.0"] != nil {
		t.Fatalf("engines %v, error %v", engines, err)
	}
	overrides, held := pnpmLockOverrideEntries(lock)
	if held || len(overrides) != 1 || overrides[0].key != "zz-private" {
		t.Fatalf("overrides %v, held %t", overrides, held)
	}

	project := "lockfileVersion: '9.0'\nimporters:\n  .: {}\n"
	boot := "lockfileVersion: '9.0'\nimporters:\n  .:\n    configDependencies: {}\n    packageManagerDependencies: {}\n"
	for _, tc := range []struct{ name, data string }{
		{"two projects", project + "---\n" + project},
		{"no project", boot},
		{"three documents", boot + "---\n" + project + "---\n" + project},
		{"config dependencies", strings.Replace(boot, "configDependencies: {}", "configDependencies: {plugin: 1.0.0}", 1) + "---\n" + project},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := t.TempDir()
			put(t, filepath.Join(target, "pnpm-lock.yaml"), []byte(tc.data))
			p := run.Detect(target, "").Projects[0]
			if p.Status != "failed" || !strings.Contains(p.Reason, "lockfile documents") {
				t.Fatalf("invalid lockfile accepted: %+v", p)
			}
		})
	}
	if docs, err := pnpm.SelectLockDocuments([]byte(project)); err != nil || docs.Project == nil || docs.Boot != nil {
		t.Fatalf("single document: %+v, %v", docs, err)
	}
}

func TestMemberTarget(t *testing.T) {
	parallel(t)
	log := fakeTools(t, "pnpm", "npm")
	target := cloneFixture(t, t.TempDir(), workspaceServices)
	if err := os.Mkdir(filepath.Join(target, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	member := filepath.Join(target, "apps", "a")
	for _, terminal := range []bool{false, true} {
		env := testEnv()
		env.IsTerminal = func() bool { return terminal }
		result := expect(t, exitUsage, env, "run", "--target", member, "--out", filepath.Join(t.TempDir(), "out"))
		if !strings.Contains(result.stderr, "workspace lockfile at") || !strings.Contains(result.stderr, filepath.Base(target)) {
			t.Fatal(result.stderr)
		}
	}
	// A member that keeps Bun's binary bun.lockb has a lockfile of its own: it is reported as a
	// Bun project, not sent to the workspace lockfile.
	put(t, filepath.Join(member, "bun.lockb"), []byte("\x00invented-binary-lockfile\xff"))
	out := filepath.Join(t.TempDir(), "out")
	result := expect(t, 3, testEnv(), "run", "--target", member, "--out", out)
	if p := findings(t, out).Projects[0]; strings.Contains(result.stderr, "workspace lockfile at") ||
		p.Ecosystem != "bun" || p.Status != "unsupported" || p.Reason != "Bun is not supported yet" {
		t.Fatalf("project %+v, stderr %s", p, result.stderr)
	}
	for _, filename := range []string{log, filepath.Join(member, "pnpm-lock.yaml"), filepath.Join(member, "package-lock.json")} {
		if _, err := os.Stat(filename); !os.IsNotExist(err) {
			t.Errorf("unexpected output at %s: %v", filename, err)
		}
	}
}

func TestReleaseAgeExcludeGrammar(t *testing.T) {
	parallel(t)
	setenv(t, "HOME", t.TempDir())
	setenv(t, "XDG_CONFIG_HOME", t.TempDir())
	for _, tc := range []struct{ item, want string }{
		{"left-pad", "left-pad"}, {"@scope/*", "@scope/*"}, {"left-pad@1.3.0", "left-pad@1.3.0"},
		{"@scope/pkg@1.0.0 || 1.0.1", "@scope/pkg@1.0.0||1.0.1"},
		{"left-pad@file:../x", ""}, {"left-pad@latest", ""}, {"@scope/pkg@1.0.0 ||", ""},
	} {
		t.Run(tc.item, func(t *testing.T) {
			config := "minimumReleaseAgeExclude:\n  - '" + tc.item + "'\n"
			dir := t.TempDir()
			put(t, filepath.Join(dir, "pnpm-workspace.yaml"), []byte(config))
			d := readAgeFixture(t, "pnpm", "11.25.0", map[string]string{"pnpm-workspace.yaml": config})
			if accepted := run.ReadOnlyConfigAccepted("pnpm", dir); accepted != (tc.want != "") {
				t.Fatalf("gate accepted %t: %+v", accepted, d)
			}
			if tc.want == "" && d.Source != "unknown" || tc.want != "" && !slices.Equal(d.Exclude, []string{tc.want}) {
				t.Fatalf("unexpected declaration: %+v", d)
			}
		})
	}
}

func TestMemberSelection(t *testing.T) {
	parallel(t)
	log := fakeTools(t, "pnpm", "npm")
	env := testEnv()
	target := cloneFixture(t, t.TempDir(), workspaceServices)
	whole := filepath.Join(t.TempDir(), "whole")
	selected := filepath.Join(t.TempDir(), "selected")
	args := []string{"run", "--target", target, "--fail-on", "high"}
	bad := expect(t, exitUsage, env, append(slices.Clone(args), "--out", selected, "--member", "apps/absent")...)
	if !strings.Contains(bad.stderr, "apps/a") || !strings.Contains(bad.stderr, "libs/common") {
		t.Fatal(bad.stderr)
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatalf("invalid selection invoked the package manager: %v", err)
	}
	expect(t, 1, env, append(slices.Clone(args), "--out", whole)...)
	expect(t, 1, env, append(slices.Clone(args), "--out", selected, "--member", "apps/a")...)
	for _, file := range []string{"findings.json", "remediation.json"} {
		if !bytes.Equal(get(t, filepath.Join(whole, file)), get(t, filepath.Join(selected, file))) {
			t.Errorf("%s changed under selection", file)
		}
	}
	m := runManifest(t, selected)
	p := m.Selection.For(".", "pnpm")
	if p == nil || p.Counts == nil || p.Counts.Prod["high"] != 1 || p.Counts.Dev["moderate"] != 1 ||
		p.Counts.Exclusive != 1 || p.Outside != 1 || !slices.Equal(p.Closure, []string{"apps/a", "libs/common"}) {
		t.Fatalf("selection: %+v", p)
	}
	digest := get(t, filepath.Join(selected, "digest.md"))
	for _, item := range []string{"2 affected copies", "Whole project: **3 affected copies**", "| exclusive |", "| shared |", "apps/b"} {
		if !bytes.Contains(digest, []byte(item)) {
			t.Errorf("selected digest lacks %q", item)
		}
	}
	html := string(get(t, filepath.Join(selected, "report.html")))
	if !strings.Contains(html, "Selected copies") || strings.Contains(html, "zz-dev advisory") {
		t.Error("HTML report does not apply the saved selection")
	}
	expect(t, 0, env, "query", "validate", "--bundle", selected)
	summary := expect(t, 0, env, "query", "summary", "--bundle", selected)
	if !strings.Contains(summary.stdout, `"total":2`) || !strings.Contains(summary.stdout, `"affected_outside":1`) {
		t.Fatal(summary.stdout)
	}
	otherMember := filepath.Join(t.TempDir(), "other-member")
	expect(t, 1, env, append(slices.Clone(args), "--out", otherMember, "--member", "apps/b")...)
	threshold := string(get(t, filepath.Join(otherMember, "summary.md")))
	if !strings.Contains(threshold, "Threshold `high`: reached (exit code 1)") ||
		!strings.Contains(threshold, "Whole-project affected copies at or above it: 1 production, 0 development") {
		t.Fatal("summary threshold did not use the whole-project evidence")
	}
	advisories := expect(t, 0, env, "query", "advisories", "--bundle", selected)
	if strings.Contains(advisories.stdout, "zz-dev") || !strings.Contains(advisories.stdout, "zz-shared") {
		t.Fatal(advisories.stdout)
	}
	expect(t, 1, env, "report", "--out", selected)
	if !bytes.Equal(digest, get(t, filepath.Join(selected, "digest.md"))) {
		t.Fatal("report did not reproduce the selected digest")
	}
	for _, file := range []string{"digest.md", "dependencies.jsonl"} {
		checkGolden(t, "workspace-services-selected", file, selected)
	}

	t.Run("other project", func(t *testing.T) {
		ml := filepath.Join(target, "separate")
		for _, name := range []string{"package.json", "package-lock.json", "all.json", "prod.json"} {
			put(t, filepath.Join(ml, name), get(t, filepath.Join("../testdata/npm/mixed", name)))
		}
		whole := runWorkspaceServices(t, env, target)
		selected := runWorkspaceServices(t, env, target, "--member", "apps/a")
		getRecords := func(out string) string {
			t.Helper()
			return expect(t, 0, env, "query", "deps", "--bundle", out, "--project", "separate",
				"--kind", "dependency,runtime,set,package,residual-group").stdout
		}
		if before, after := getRecords(whole), getRecords(selected); before == "" || before != after {
			t.Fatal("different decision records for the other project")
		}
	})
}

func TestMemberSelectionReportRetainsAliasAndMemberScope(t *testing.T) {
	parallel(t)
	fakeTools(t, "pnpm")
	target := cloneFixture(t, t.TempDir(), workspaceServices)
	lock := filepath.Join(target, "pnpm-lock.yaml")
	data := get(t, lock)
	data = bytes.Replace(data, []byte("zz-shared: {specifier: 1.0.0, version: 1.0.0}"),
		[]byte("zz-alias: {specifier: 'npm:zz-shared@1.0.0', version: 'zz-shared@1.0.0'}"), 1)
	put(t, lock, data)
	for _, name := range []string{"all.json", "prod.json"} {
		file := filepath.Join(target, name)
		put(t, file, bytes.ReplaceAll(get(t, file), []byte("zz-shared"), []byte("zz-alias")))
	}
	manifest := filepath.Join(target, "libs", "common", "package.json")
	put(t, manifest, bytes.ReplaceAll(get(t, manifest), []byte(`"zz-shared": "1.0.0"`), []byte(`"zz-alias": "npm:zz-shared@1.0.0"`)))
	for _, tc := range []struct{ scope string }{{"all"}, {"prod"}} {
		t.Run(tc.scope, func(t *testing.T) {
			out := runWorkspaceServices(t, testEnv(), target, "--scope", tc.scope, "--member", "apps/a")
			body := string(get(t, filepath.Join(out, "report.html")))
			for _, text := range []string{"zz-alias advisory", `data-name="zz-alias"`, "Development and test dependencies"} {
				if !strings.Contains(body, text) {
					t.Errorf("selected HTML under --scope %s does not show %s", tc.scope, text)
				}
			}
		})
	}
}

func TestLargeWorkspaceMemberRecordsRemainQueryable(t *testing.T) {
	parallel(t)
	fakeTools(t, "pnpm")
	target := cloneFixture(t, t.TempDir(), workspaceServices)
	const memberCount = 120
	var importers strings.Builder
	var last string
	for i := range memberCount {
		last = fmt.Sprintf("apps/independently-deployable-shared-service-%03d", i)
		fmt.Fprintf(&importers, "  %s:\n    dependencies:\n      common: {specifier: workspace:*, version: link:../../libs/common}\n", last)
		put(t, filepath.Join(target, last, "package.json"), []byte(`{"name":"service"}`))
	}
	lock := filepath.Join(target, "pnpm-lock.yaml")
	data := strings.Replace(string(get(t, lock)), "  libs/common:", importers.String()+"  libs/common:", 1)
	put(t, lock, []byte(data))
	out := runWorkspaceServices(t, testEnv(), target)
	get(t, filepath.Join(out, "digest.md"))
	expect(t, 0, testEnv(), "query", "validate", "--bundle", out)
	got := expect(t, 0, testEnv(), "query", "deps", "--bundle", out, "--kind", "residual-group", "--member", last)
	if !strings.Contains(got.stdout, last) || !strings.Contains(got.stdout, "zz-shared") || strings.Contains(got.stdout, "zz-private") {
		t.Fatalf("large member query lost exact membership: %s", got.stdout)
	}
}

// TestWorkspaceMembersNameUnrequestedScope checks that each report says what the development
// column of the member table counts when only production was requested.
func TestWorkspaceMembersNameUnrequestedScope(t *testing.T) {
	parallel(t)
	fakeTools(t, "pnpm")
	target := cloneFixture(t, t.TempDir(), workspaceServices)
	const note = "The Dev column counts only production packages that the member needs for development. Development packages were not requested."
	for scope, want := range map[string]bool{"prod": true, "all": false} {
		out := runWorkspaceServices(t, testEnv(), target, "--scope", scope, "--remediation-facts")
		for _, name := range []string{"digest.md", "summary.md", "report.html"} {
			body := string(get(t, filepath.Join(out, name)))
			if !strings.Contains(body, "Workspace members of") {
				t.Fatalf("scope %s: %s has no member table", scope, name)
			}
			if strings.Contains(body, note) != want {
				t.Errorf("scope %s: %s has the note: %v", scope, name, !want)
			}
		}
	}
}
