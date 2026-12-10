package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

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
	for _, name := range []string{"digest.md", "summary.md", "report.html"} {
		body := string(get(t, filepath.Join(out, name)))
		if !strings.Contains(body, "package-manager lockfile document present") ||
			!strings.Contains(body, "1 advisories, not attributed to the project") {
			t.Errorf("%s lacks the boot document condition", name)
		}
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
	for _, filename := range []string{log, filepath.Join(member, "pnpm-lock.yaml"), filepath.Join(member, "package-lock.json")} {
		if _, err := os.Stat(filename); !os.IsNotExist(err) {
			t.Errorf("unexpected output at %s: %v", filename, err)
		}
	}
}

func TestReleaseAgeExcludeGrammar(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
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
