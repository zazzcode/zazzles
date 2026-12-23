//go:build pmintegration

package digest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/run"
)

// The template integration check. Run by hand:
//
//	go test -tags pmintegration -run Integration -v ./audit/internal/digest/
//
// It builds a disposable project in a temporary directory, serves invented packages (one with
// a dot in its name, one scoped) from a local registry stub that is also the only proxy, runs
// each command template with the installed npm and pnpm, and asserts that the lockfile changes
// as the class promises, that the manifest changes exactly when manifest_edit is true, and
// that the tree the override template produces passes the configuration gate. It sets every
// configuration, cache and store path to the temporary directory, needs no credentials,
// contacts no public registry, and never prints configuration or environment values. The stub
// and the isolated environment are in registry_stub_test.go, shared with the Yarn harness.

var errorCode = regexp.MustCompile(`(?m)\b(E[A-Z0-9]{3,}|ERR_PNPM_[A-Z_]+)\b`)

// runIn runs one command line through the shell, as a planner would paste it. On failure it
// reports only the exit status and the error codes the tool printed.
func runIn(t *testing.T, dir string, env []string, line string) bool {
	t.Helper()
	cmd := exec.Command("sh", "-c", line)
	cmd.Dir, cmd.Env = dir, env
	output, err := cmd.CombinedOutput()
	if err != nil {
		codes := slices.Compact(errorCode.FindAllString(string(output), -1))
		t.Logf("%q failed (%v); error codes %v", strings.Fields(line)[:2], err, codes)
		return false
	}
	return true
}

func toolVersion(t *testing.T, tool string, env []string) string {
	cmd := exec.Command(tool, "--version")
	cmd.Env = env
	output, err := cmd.Output()
	if err != nil {
		t.Skipf("%s is not installed", tool)
	}
	return strings.TrimSpace(string(output))
}

// installedVersions lists the versions of a package a lockfile installs.
func installedVersions(t *testing.T, tool, lockfile, name string) []string {
	data := read(t, lockfile)
	var out []string
	if tool == "npm" {
		var lock struct {
			Packages map[string]struct{ Version string } `json:"packages"`
		}
		if err := json.Unmarshal(data, &lock); err != nil {
			t.Fatal(err)
		}
		for location, entry := range lock.Packages {
			if strings.HasSuffix(location, "node_modules/"+name) {
				out = append(out, entry.Version)
			}
		}
	} else {
		for _, match := range regexp.MustCompile(`(?m)^  `+regexp.QuoteMeta(name)+`@([0-9][^:(]*)`).FindAllStringSubmatch(string(data), -1) {
			out = append(out, match[1])
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// TestTemplatesIntegration runs each template with each installed package manager.
func TestTemplatesIntegration(t *testing.T) {
	majors := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	every := map[Template][]int{TemplateInstall: majors, TemplateRefresh: majors, TemplateOverride: majors, TemplateOverrideScoped: majors,
		TemplateRemove: majors}
	all := Confirmations{"npm": every, "pnpm": every}
	for _, tool := range []string{"npm", "pnpm"} {
		t.Run(tool, func(t *testing.T) {
			r := newStubRegistry(t)
			home := t.TempDir()
			env := isolated(t, home, r)
			version := toolVersion(t, tool, env)
			t.Logf("%s %s", tool, version)
			cc := commandContext{tool: tool, version: version, confirmations: all}
			lockName := "package-lock.json"
			install := "npm install --no-audit --no-fund"
			if tool == "pnpm" {
				lockName, install = "pnpm-lock.yaml", "pnpm install"
			}
			// Phase one: the old releases only, so the lockfile pins them. zz-parent installs a
			// child in range, a dotted and a scoped package pinned exactly, and a dotted one in range.
			parentDeps := map[string]string{"zz-child": "^1.0.0", "zz-dot.js": "1.0.0", "@zz-scope/pkg": "1.0.0", "zz-other.lib": "^1.0.0"}
			r.publish("zz-child", stubRelease{version: "1.0.0"})
			r.publish("zz-dot.js", stubRelease{version: "1.0.0"})
			r.publish("zz-other.lib", stubRelease{version: "1.0.0"})
			r.publish("@zz-scope/pkg", stubRelease{version: "1.0.0"})
			r.publish("@zz-scope/direct", stubRelease{version: "1.0.0"})
			r.publish("zz-parent", stubRelease{version: "1.0.0", deps: parentDeps})
			r.publish("zz-tool", stubRelease{version: "1.0.0"})
			// A second consumer pins another version of zz-child, so two versions are installed.
			r.publish("zz-child", stubRelease{version: "0.9.0"})
			r.publish("zz-second", stubRelease{version: "1.0.0", deps: map[string]string{"zz-child": "0.9.0"}})
			setup := func(t *testing.T) string {
				dir := filepath.Join(t.TempDir(), "zz-app")
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				manifest := `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-parent":"^1.0.0","@zz-scope/direct":"1.0.0","zz-second":"1.0.0"},"devDependencies":{"zz-tool":"^1.0.0"}}`
				if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				return dir
			}
			base := setup(t)
			if !runIn(t, base, env, install) {
				t.Fatal("initial install failed")
			}
			// Phase two: newer releases appear.
			r.publish("zz-child", stubRelease{version: "1.0.1"}, stubRelease{version: "2.0.0"})
			r.publish("zz-dot.js", stubRelease{version: "1.0.1"})
			r.publish("zz-other.lib", stubRelease{version: "1.0.1"})
			r.publish("@zz-scope/pkg", stubRelease{version: "1.0.1"})
			r.publish("@zz-scope/direct", stubRelease{version: "1.0.1"})
			r.publish("zz-parent", stubRelease{version: "1.1.0", deps: parentDeps})
			r.publish("zz-tool", stubRelease{version: "1.1.0"})
			fresh := func(t *testing.T) string {
				dir := setup(t)
				for _, name := range []string{"package.json", lockName} {
					if err := os.WriteFile(filepath.Join(dir, name), read(t, filepath.Join(base, name)), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				return dir
			}
			// failures collects, per template, every way it did not do what the table promises.
			failures := map[Template][]string{TemplateInstall: nil, TemplateRefresh: nil, TemplateOverride: nil, TemplateOverrideScoped: nil,
				TemplateRemove: nil}
			fail := func(template Template, format string, args ...any) {
				failures[template] = append(failures[template], fmt.Sprintf(format, args...))
			}
			check := func(template Template, name string, commands []string, reason string, wantManifestEdit bool, lockWants []string,
				manifestWants [][]string) string {
				if reason != "" {
					fail(template, "%s produced no command: %s", name, reason)
					return ""
				}
				dir := fresh(t)
				beforeManifest, beforeLock := read(t, filepath.Join(dir, "package.json")), read(t, filepath.Join(dir, lockName))
				for _, line := range commands {
					if !runIn(t, dir, env, line) {
						fail(template, "%s: a command failed", name)
						return ""
					}
				}
				afterManifest, afterLock := read(t, filepath.Join(dir, "package.json")), read(t, filepath.Join(dir, lockName))
				changed := !bytes.Equal(beforeManifest, afterManifest)
				var decoded any
				if err := json.Unmarshal(afterManifest, &decoded); err == nil {
					afterManifest, _ = json.MarshalIndent(decoded, "", "  ")
				}
				t.Logf("%s %s: manifest rewritten %v (manifest_edit %v); lockfile changed %v", tool, name, changed, wantManifestEdit, !bytes.Equal(beforeLock, afterLock))
				if changed != wantManifestEdit {
					fail(template, "%s: manifest rewritten %v, the table says manifest_edit %v", name, changed, wantManifestEdit)
				}
				if bytes.Equal(beforeLock, afterLock) {
					fail(template, "%s: lockfile unchanged", name)
				}
				for _, want := range lockWants {
					if !bytes.Contains(afterLock, []byte(want)) {
						fail(template, "%s: lockfile lacks %s", name, want)
					}
				}
				for _, choices := range manifestWants {
					if !slices.ContainsFunc(choices, func(want string) bool { return bytes.Contains(afterManifest, []byte(want)) }) {
						fail(template, "%s: manifest lacks %v", name, choices)
					}
				}
				if len(r.foreign) > 0 {
					t.Fatalf("%d requests reached an address other than the stub", len(r.foreign))
				}
				return dir
			}
			refreshWant := []string{"zz-child@1.0.1", "zz-other.lib@1.0.1", "zz-tool@1.1.0"}
			if tool == "npm" {
				refreshWant = []string{`"version": "1.0.1"`, `"version": "1.1.0"`}
			}
			// The refresh set may name a declared dependency (zz-tool) beside transitive ones; a
			// rewritten declared range would make the template unconfirmed.
			commands, reason := cc.refreshCommand([]string{"zz-other.lib", "zz-child", "zz-tool"})
			check(TemplateRefresh, "refresh", commands, reason, false, refreshWant, nil)
			s := &subject{name: "zz-parent", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}
			commands, reason = cc.installCommand(s, "1.1.0", ".")
			check(TemplateInstall, "install", commands, reason, true, []string{"1.1.0"}, [][]string{{`"zz-parent": "^1.1.0"`, `"zz-parent": "1.1.0"`}})
			s = &subject{name: "@zz-scope/direct", section: "dependencies", declared: "1.0.0", manifest: "package.json"}
			commands, reason = cc.installCommand(s, "1.0.1", ".")
			check(TemplateInstall, "install-exact-scoped", commands, reason, true, []string{"1.0.1"}, [][]string{{`"@zz-scope/direct": "1.0.1"`}})
			s = &subject{name: "zz-tool", section: "devDependencies", declared: "^1.0.0", manifest: "package.json"}
			commands, reason = cc.installCommand(s, "1.1.0", ".")
			check(TemplateInstall, "install-dev", commands, reason, true, []string{"1.1.0"}, [][]string{{`"zz-tool": "^1.1.0"`, `"zz-tool": "1.1.0"`}})
			commands, reason = cc.overrideCommands([][2]string{{"zz-child", "2.0.0"}, {"zz-dot.js", "1.0.1"}, {"@zz-scope/pkg", "1.0.1"}})
			if dir := check(TemplateOverride, "override", commands, reason, true, []string{"2.0.0"},
				[][]string{{`"zz-dot.js": "1.0.1"`}, {`"@zz-scope/pkg": "1.0.1"`}, {`"zz-child": "2.0.0"`}}); dir != "" {
				t.Setenv("HOME", home)
				t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
				if !run.ReadOnlyConfigAccepted(tool, dir) {
					fail(TemplateOverride, "override: the tree does not pass the configuration gate")
				}
			}
			// The version-scoped key must force only the copies at that version.
			commands, reason = cc.scopedOverrideCommands([]OverrideMove{{Name: "zz-child", From: "1.0.0", To: "2.0.0"}})
			if dir := check(TemplateOverrideScoped, "override-scoped", commands, reason, true, []string{"2.0.0"}, [][]string{{`"zz-child@1.0.0": "2.0.0"`}}); dir != "" {
				versions := installedVersions(t, tool, filepath.Join(dir, lockName), "zz-child")
				if !slices.Contains(versions, "2.0.0") || !slices.Contains(versions, "0.9.0") || slices.Contains(versions, "1.0.0") {
					fail(TemplateOverrideScoped, "override-scoped: installed zz-child versions %v, want 2.0.0 and 0.9.0 only", versions)
				}
				t.Logf("%s override-scoped: installed zz-child versions %v", tool, versions)
				if !run.ReadOnlyConfigAccepted(tool, dir) {
					fail(TemplateOverrideScoped, "override-scoped: the tree does not pass the configuration gate")
				}
			}
			// The remove template must drop the declaration and its locked copy, and nothing else.
			s = &subject{name: "zz-tool", section: "devDependencies", declared: "^1.0.0", manifest: "package.json"}
			commands, reason = cc.removeCommand(s, ".")
			if dir := check(TemplateRemove, "remove", commands, reason, true, nil, [][]string{{`"zz-parent"`}}); dir != "" {
				manifest, lockfile := read(t, filepath.Join(dir, "package.json")), read(t, filepath.Join(dir, lockName))
				if bytes.Contains(manifest, []byte(`"zz-tool"`)) || len(installedVersions(t, tool, filepath.Join(dir, lockName), "zz-tool")) > 0 {
					fail(TemplateRemove, "remove: zz-tool is still declared or locked")
				}
				if !bytes.Contains(lockfile, []byte("zz-parent")) {
					fail(TemplateRemove, "remove: another dependency left the lockfile")
				}
			}
			major, _ := toolMajor(version)
			for _, template := range []Template{TemplateInstall, TemplateRefresh, TemplateOverride, TemplateOverrideScoped, TemplateRemove} {
				problems := failures[template]
				switch {
				case len(problems) == 0:
					t.Logf("%s %s template: passed on major %d", tool, template, major)
				case confirmed.allows(tool, version, template):
					t.Errorf("%s %s template is confirmed for major %d but fails: %v", tool, template, major, problems)
				default:
					t.Logf("%s %s template: template_unverified: %v", tool, template, problems)
				}
			}
		})
	}
}

// TestPnpmWorkspaceTemplatesIntegration runs the pnpm templates in a workspace: each command
// changes only the manifest of the declaration it names, a refresh changes none and moves only
// the packages it names, and the lockfile still agrees with every manifest.
func TestPnpmWorkspaceTemplatesIntegration(t *testing.T) {
	r := newStubRegistry(t)
	env := isolated(t, t.TempDir(), r)
	version := toolVersion(t, "pnpm", env)
	t.Logf("pnpm %s", version)
	cc := commandContext{tool: "pnpm", version: version, workspace: true, confirmations: confirmed}
	for _, name := range []string{"zz-child", "zz-lib", "zz-mix", "zz-tool", "zz-still"} {
		r.publish(name, stubRelease{version: "1.0.0"})
	}
	r.publish("zz-parent", stubRelease{version: "1.0.0", deps: map[string]string{"zz-child": "^1.0.0", "zz-still": "^1.0.0"}})
	files := map[string]string{
		"pnpm-workspace.yaml":     "packages:\n  - apps/*\n",
		"package.json":            `{"name":"zz-root","version":"1.0.0","private":true,"dependencies":{"zz-lib":"^1.0.0","zz-mix":"1.0.0"},"devDependencies":{"zz-tool":"1.0.0"}}` + "\n",
		"apps/one/package.json":   `{"name":"zz-one","version":"1.0.0","private":true,"dependencies":{"zz-lib":"^1.0.0","zz-mix":"^1.0.0","zz-parent":"1.0.0"},"devDependencies":{"zz-tool":"1.0.0"}}` + "\n",
		"apps/other/package.json": `{"name":"zz-other","version":"1.0.0","private":true,"dependencies":{"zz-lib":"^1.0.0","zz-parent":"1.0.0"}}` + "\n",
	}
	base := filepath.Join(t.TempDir(), "zz-app")
	write := func(dir, name string, body []byte) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range files {
		write(base, name, []byte(body))
	}
	if !runIn(t, base, env, "pnpm install") {
		t.Fatal("initial install failed")
	}
	for _, name := range []string{"zz-child", "zz-lib", "zz-mix", "zz-tool", "zz-still"} {
		r.publish(name, stubRelease{version: "1.0.1"})
	}
	const root, one = "package.json", "apps/one/package.json"
	command := func(lines []string, reason string) []string {
		t.Helper()
		if reason != "" {
			t.Errorf("no command on pnpm %s: %s", version, reason)
		}
		return lines
	}
	lib := func(manifest string) *subject {
		return &subject{name: "zz-lib", section: "dependencies", declared: "^1.0.0", manifest: manifest}
	}
	tool := func(manifest string) *subject {
		return &subject{name: "zz-tool", section: "devDependencies", declared: "1.0.0", manifest: manifest}
	}
	mix := func(manifest, declared string) *subject {
		return &subject{name: "zz-mix", section: "dependencies", declared: declared, manifest: manifest}
	}
	for _, tc := range []struct {
		name     string
		commands []string
		edited   string // the manifests that may change, separated by a space, or "" for none
		has, not string // text of that manifest afterwards
		versions map[string][]string
	}{
		{"install at the root", command(cc.installCommand(lib(root), "1.0.1", ".")), root, `"zz-lib":"1.0.1"`, "", map[string][]string{"zz-lib": {"1.0.0", "1.0.1"}, "zz-still": {"1.0.0"}}},
		{"install in a member", command(cc.installCommand(lib(one), "1.0.1", ".")), one, `"zz-lib":"1.0.1"`, "", map[string][]string{"zz-lib": {"1.0.0", "1.0.1"}, "zz-still": {"1.0.0"}}},
		{"install dev in a member", command(cc.installCommand(tool(one), "1.0.1", ".")), one, `"zz-tool":"1.0.1"`, "", map[string][]string{"zz-tool": {"1.0.0", "1.0.1"}, "zz-still": {"1.0.0"}}},
		{"remove at the root", command(cc.removeCommand(tool(root), ".")), root, `"zz-lib"`, `"zz-tool"`, map[string][]string{"zz-tool": {"1.0.0"}}},
		{"remove in a member", command(cc.removeCommand(tool(one), ".")), one, `"zz-parent"`, `"zz-tool"`, map[string][]string{"zz-tool": {"1.0.0"}}},
		// One add leaves the copy that the other manifest declares, so a row edits both.
		{"install one of two ranges", command(cc.installCommand(mix(root, "1.0.0"), "1.0.1", ".")), root, `"zz-mix":"1.0.1"`, "", map[string][]string{"zz-mix": {"1.0.0", "1.0.1"}}},
		{"install both ranges", slices.Concat(command(cc.installCommand(mix(root, "1.0.0"), "1.0.1", ".")), command(cc.installCommand(mix(one, "^1.0.0"), "1.0.1", "."))),
			root + " " + one, `"zz-mix":"1.0.1"`, "", map[string][]string{"zz-mix": {"1.0.1"}, "zz-still": {"1.0.0"}}},
		{"refresh", command(cc.refreshCommand([]string{"zz-child", "zz-lib"})), "", "", "", map[string][]string{"zz-child": {"1.0.1"}, "zz-lib": {"1.0.1"}, "zz-tool": {"1.0.0"}, "zz-still": {"1.0.0"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "zz-app")
			for name := range files {
				write(dir, name, read(t, filepath.Join(base, name)))
			}
			write(dir, "pnpm-lock.yaml", read(t, filepath.Join(base, "pnpm-lock.yaml")))
			for _, line := range tc.commands {
				if !runIn(t, dir, env, line) {
					t.Fatalf("command failed: %s", line)
				}
			}
			for name := range files {
				after := read(t, filepath.Join(dir, name))
				// pnpm 11 keeps a caret range, pnpm 12 writes the exact target.
				text := bytes.ReplaceAll(after, []byte(`"^1.0.1"`), []byte(`"1.0.1"`))
				if changed := !bytes.Equal(after, read(t, filepath.Join(base, name))); changed != slices.Contains(strings.Fields(tc.edited), name) {
					t.Errorf("%s changed = %v after %v", name, changed, tc.commands)
				}
				if slices.Contains(strings.Fields(tc.edited), name) && (!bytes.Contains(text, []byte(tc.has)) || tc.not != "" && bytes.Contains(after, []byte(tc.not))) {
					t.Errorf("%s after %v:\n%s", name, tc.commands, after)
				}
			}
			for name, want := range tc.versions {
				if got := installedVersions(t, "pnpm", filepath.Join(dir, "pnpm-lock.yaml"), name); !slices.Equal(got, want) {
					t.Errorf("installed %s %v, want %v", name, got, want)
				}
			}
			if !runIn(t, dir, env, "pnpm install --frozen-lockfile") {
				t.Error("the lockfile does not agree with the manifests")
			}
			if len(r.foreign) > 0 {
				t.Fatalf("%d requests reached an address other than the stub", len(r.foreign))
			}
		})
	}
}
