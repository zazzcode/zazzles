//go:build pmintegration

package digest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"gopkg.in/yaml.v3"
)

// The template integration check. Run by hand:
//
//	go test -tags pmintegration -run Integration -v ./audit/internal/digest/
//
// It builds a disposable project in a temporary directory, serves invented packages (one with
// a dot in its name, one scoped) from a local registry stub that is also the only proxy, runs
// each command template with the installed npm and pnpm, and asserts that the lockfile changes
// as the class promises, that the files the template edits change exactly as manifest_edit
// says (package.json, or pnpm-workspace.yaml for the pnpm override), and that the tree the
// override template produces passes the configuration gate and is the same project to
// discovery. For pnpm it also runs the refresh and override templates on a workspace whose
// pnpm-workspace.yaml has comments and an override, install and remove there on the root and
// on a member, and the override template on a single project that has no pnpm-workspace.yaml and on a
// workspace whose overrides already have range keys.
// It also logs what a version-scoped override key moves, the evidence for having no such
// template. Run it once per installed major, with that major's pnpm first on PATH. It sets every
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
		// The packages mapping only: the overrides mapping has keys of the same form.
		var lock struct {
			Packages map[string]any `yaml:"packages"`
		}
		if err := yaml.Unmarshal(data, &lock); err != nil {
			t.Fatal(err)
		}
		for key := range lock.Packages {
			if version, ok := strings.CutPrefix(key, name+"@"); ok {
				out = append(out, version)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// pnpmLockOverrides are the overrides a pnpm lockfile records, as the digest input reads them.
func pnpmLockOverrides(t *testing.T, lockfile string) map[string]string {
	d, err := pnpm.LockDeclarations(read(t, lockfile))
	if err != nil {
		t.Fatal(err)
	}
	return d.OverrideValues
}

// writeFiles writes a project's files, creating their directories.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// snapshot reads the named files of a directory; a missing file reads as nil.
func snapshot(dir string, names []string) map[string][]byte {
	out := map[string][]byte{}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err == nil {
			out[name] = data
		}
	}
	return out
}

// TestTemplatesIntegration runs each template with each installed package manager.
func TestTemplatesIntegration(t *testing.T) {
	majors := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	every := map[Template][]int{TemplateInstall: majors, TemplateRefresh: majors, TemplateOverride: majors,
		TemplateRemove: majors}
	all := Confirmations{"npm": every, "pnpm": every}
	for _, tool := range []string{"npm", "pnpm"} {
		t.Run(tool, func(t *testing.T) {
			r := newStubRegistry(t)
			home := t.TempDir()
			env := isolated(t, home, r)
			version := toolVersion(t, tool, env)
			t.Logf("%s %s", tool, version)
			lockName := "package-lock.json"
			install := "npm install --no-audit --no-fund"
			overrideFile := "package.json"
			if tool == "pnpm" {
				lockName, install, overrideFile = "pnpm-lock.yaml", "pnpm install", "pnpm-workspace.yaml"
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
			manifest := `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-parent":"^1.0.0","@zz-scope/direct":"1.0.0","zz-second":"1.0.0"},"devDependencies":{"zz-tool":"^1.0.0"}}` + "\n"
			// project builds one project in a new directory from its files and installs it.
			project := func(t *testing.T, files map[string]string) string {
				dir := filepath.Join(t.TempDir(), "zz-app")
				writeFiles(t, dir, files)
				if !runIn(t, dir, env, install) {
					t.Fatal("initial install failed")
				}
				return dir
			}
			base := project(t, map[string]string{"package.json": manifest})
			// The workspace: a root and one member, with a pnpm-workspace.yaml that has comments
			// and an override of its own.
			workspaceFiles := map[string]string{
				"package.json":                    `{"name":"zz-ws","version":"1.0.0","private":true,"dependencies":{"zz-parent":"^1.0.0"},"devDependencies":{"zz-tool":"^1.0.0"}}` + "\n",
				"packages/zz-member/package.json": `{"name":"zz-member","version":"1.0.0","private":true,"dependencies":{"zz-second":"1.0.0"}}` + "\n",
				"pnpm-workspace.yaml":             "# zz workspace settings\npackages:\n  - packages/*\n# forced versions\noverrides:\n  zz-dot.js: 1.0.0\n",
			}
			workspace := ""
			if tool == "pnpm" {
				workspace = project(t, workspaceFiles)
			}
			// Phase two: newer releases appear. The reach project is installed while zz-child 1.0.1
			// is the latest release: zz-loose asks for ^1.0.0, which installs 1.0.1, a range that
			// admits 1.0.0, and zz-exact pins 1.0.0.
			r.publish("zz-child", stubRelease{version: "1.0.1"})
			r.publish("zz-exact", stubRelease{version: "1.0.0", deps: map[string]string{"zz-child": "1.0.0"}})
			r.publish("zz-loose", stubRelease{version: "1.0.0", deps: map[string]string{"zz-child": "^1.0.0"}})
			// It installs with caches of its own, which hold no zz-child metadata from phase one.
			// pnpm installs both at once; npm, which would place one zz-child 1.0.0 for both,
			// installs zz-loose first and then adds zz-exact. The order matters: zz-exact first
			// would leave a 1.0.0 at the top that zz-loose reuses.
			reach := filepath.Join(t.TempDir(), "zz-reach")
			reachEnv := isolated(t, t.TempDir(), r)
			steps := []string{install}
			declared := `"zz-exact":"1.0.0","zz-loose":"1.0.0"`
			if tool == "npm" {
				steps, declared = []string{install, install + " --save-exact zz-exact@1.0.0"}, `"zz-loose":"1.0.0"`
			}
			writeFiles(t, reach, map[string]string{"package.json": `{"name":"zz-reach","version":"1.0.0","private":true,"dependencies":{` + declared + `}}` + "\n"})
			for _, line := range steps {
				if !runIn(t, reach, reachEnv, line) {
					t.Fatal("the reach project's install failed")
				}
			}
			r.publish("zz-child", stubRelease{version: "2.0.0"})
			r.publish("zz-dot.js", stubRelease{version: "1.0.1"})
			r.publish("zz-other.lib", stubRelease{version: "1.0.1"})
			r.publish("@zz-scope/pkg", stubRelease{version: "1.0.1"})
			r.publish("@zz-scope/direct", stubRelease{version: "1.0.1"})
			r.publish("zz-parent", stubRelease{version: "1.1.0", deps: parentDeps})
			r.publish("zz-tool", stubRelease{version: "1.1.0"})
			r.publish("zz-second", stubRelease{version: "1.0.1", deps: map[string]string{"zz-child": "0.9.0"}})
			// fresh copies a base project's files, not its installed packages, to a new directory.
			fresh := func(t *testing.T, from string) string {
				dir := filepath.Join(t.TempDir(), "zz-app")
				files := map[string]string{}
				for name, data := range snapshot(from, []string{"package.json", lockName, "pnpm-workspace.yaml", "packages/zz-member/package.json"}) {
					files[name] = string(data)
				}
				writeFiles(t, dir, files)
				return dir
			}
			// context is the command context the digest gives the project: its tool and version,
			// whether it is a workspace, the names its manifests declare and, for pnpm, the
			// overrides its lockfile records.
			context := func(from string, inWorkspace bool, declared ...string) commandContext {
				cc := commandContext{tool: tool, version: version, workspace: inWorkspace, confirmations: all, declared: map[string]bool{}}
				for _, name := range declared {
					cc.declared[name] = true
				}
				if tool == "pnpm" {
					cc.overrides = pnpmLockOverrides(t, filepath.Join(from, lockName))
				}
				return cc
			}
			cc := context(base, false, "zz-parent", "@zz-scope/direct", "zz-second", "zz-tool")
			// failures collects, per template, every way it did not do what the table promises.
			failures := map[Template][]string{TemplateInstall: nil, TemplateRefresh: nil, TemplateOverride: nil,
				TemplateRemove: nil}
			fail := func(template Template, format string, args ...any) {
				failures[template] = append(failures[template], fmt.Sprintf(format, args...))
			}
			watched := []string{"package.json", "pnpm-workspace.yaml", "packages/zz-member/package.json"}
			// check runs a template's commands on a fresh copy of a base project and asserts that
			// exactly the files in edits changed among the watched ones, that the lockfile changed
			// and holds each of lockWants, and that the manifest holds one of each manifestWants.
			check := func(template Template, name, from string, commands []string, reason string, edits []string, lockWants []string,
				manifestWants [][]string) string {
				if reason != "" {
					fail(template, "%s produced no command: %s", name, reason)
					return ""
				}
				dir := fresh(t, from)
				before, beforeLock := snapshot(dir, watched), read(t, filepath.Join(dir, lockName))
				for _, line := range commands {
					if !runIn(t, dir, env, line) {
						fail(template, "%s: a command failed", name)
						return ""
					}
				}
				after, afterLock := snapshot(dir, watched), read(t, filepath.Join(dir, lockName))
				var changed []string
				for _, file := range watched {
					if !bytes.Equal(before[file], after[file]) {
						changed = append(changed, file)
					}
				}
				afterManifest := after["package.json"]
				var decoded any
				if err := json.Unmarshal(afterManifest, &decoded); err == nil {
					afterManifest, _ = json.MarshalIndent(decoded, "", "  ")
				}
				t.Logf("%s %s: files changed %v (manifest_edit %v, edits %v); lockfile changed %v", tool, name, changed, len(edits) > 0, edits,
					!bytes.Equal(beforeLock, afterLock))
				if !slices.Equal(changed, edits) {
					fail(template, "%s: files changed %v, the template edits %v", name, changed, edits)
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
			// accepted asserts that the tree passes the configuration gate and that discovery
			// finds one project of the tool with the given members and no failure.
			accepted := func(template Template, name, dir string, members []string) {
				t.Setenv("HOME", home)
				t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
				if !run.ReadOnlyConfigAccepted(tool, dir) {
					fail(template, "%s: the tree does not pass the configuration gate", name)
				}
				found := run.Detect(dir, "").Projects
				if len(found) != 1 || found[0].Ecosystem != tool || found[0].Status != "" || !slices.Equal(found[0].Workspaces, members) {
					fail(template, "%s: discovery found %+v", name, found)
				}
			}
			// overridden asserts that pnpm recorded exactly the template's map in the lockfile.
			overridden := func(template Template, name, dir string, want map[string]string) {
				if tool != "pnpm" {
					return
				}
				if got := pnpmLockOverrides(t, filepath.Join(dir, lockName)); !maps.Equal(got, want) {
					fail(template, "%s: the lockfile records overrides %v, want %v", name, got, want)
				}
			}
			overrideEdits := []string{overrideFile}

			// Refresh. npm's set may name a declared dependency (zz-tool) beside transitive ones;
			// pnpm's may not, because pnpm update rewrites a declared range.
			if tool == "npm" {
				commands, reason := cc.refreshCommand([]string{"zz-other.lib", "zz-child", "zz-tool"})
				check(TemplateRefresh, "refresh", base, commands, reason, nil, []string{`"version": "1.0.1"`, `"version": "1.1.0"`}, nil)
			} else {
				commands, reason := cc.refreshCommand([]string{"zz-other.lib", "zz-child"})
				check(TemplateRefresh, "refresh", base, commands, reason, nil, []string{"zz-child@1.0.1", "zz-other.lib@1.0.1"}, nil)
				if commands, _ := cc.refreshCommand([]string{"zz-other.lib", "zz-tool"}); commands != nil {
					fail(TemplateRefresh, "refresh-declared: a declared name got a command %v", commands)
				}
				// The evidence for that rule, logged only: the plain command with a declared name.
				dir := fresh(t, base)
				before := read(t, filepath.Join(dir, "package.json"))
				if runIn(t, dir, env, "pnpm update zz-tool") {
					t.Logf("pnpm refresh-declared, not a template: pnpm update of a declared name rewrote package.json %v",
						!bytes.Equal(before, read(t, filepath.Join(dir, "package.json"))))
				}
				ws := context(workspace, true, "zz-parent", "zz-tool", "zz-second")
				commands, reason = ws.refreshCommand([]string{"zz-other.lib", "zz-child"})
				check(TemplateRefresh, "workspace-refresh", workspace, commands, reason, nil, []string{"zz-child@1.0.1", "zz-other.lib@1.0.1"}, nil)
			}

			// Install.
			s := &subject{name: "zz-parent", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}
			commands, reason := cc.installCommand(s, "1.1.0", ".")
			check(TemplateInstall, "install", base, commands, reason, []string{"package.json"}, []string{"1.1.0"}, [][]string{{`"zz-parent": "^1.1.0"`, `"zz-parent": "1.1.0"`}})
			s = &subject{name: "@zz-scope/direct", section: "dependencies", declared: "1.0.0", manifest: "package.json"}
			commands, reason = cc.installCommand(s, "1.0.1", ".")
			check(TemplateInstall, "install-exact-scoped", base, commands, reason, []string{"package.json"}, []string{"1.0.1"}, [][]string{{`"@zz-scope/direct": "1.0.1"`}})
			s = &subject{name: "zz-tool", section: "devDependencies", declared: "^1.0.0", manifest: "package.json"}
			commands, reason = cc.installCommand(s, "1.1.0", ".")
			check(TemplateInstall, "install-dev", base, commands, reason, []string{"package.json"}, []string{"1.1.0"}, [][]string{{`"zz-tool": "^1.1.0"`, `"zz-tool": "1.1.0"`}})

			// Override, flat keys. npm writes package.json; pnpm writes pnpm-workspace.yaml, which a
			// single project does not have until the command creates it.
			moves := [][2]string{{"zz-child", "2.0.0"}, {"zz-dot.js", "1.0.1"}, {"@zz-scope/pkg", "1.0.1"}}
			commands, reason = cc.overrideCommands(moves)
			var manifestWants [][]string
			if tool == "npm" {
				manifestWants = [][]string{{`"zz-dot.js": "1.0.1"`}, {`"@zz-scope/pkg": "1.0.1"`}, {`"zz-child": "2.0.0"`}}
			}
			if dir := check(TemplateOverride, "override", base, commands, reason, overrideEdits, []string{"2.0.0"}, manifestWants); dir != "" {
				accepted(TemplateOverride, "override", dir, []string{"."})
				overridden(TemplateOverride, "override", dir, map[string]string{"zz-child": "2.0.0", "zz-dot.js": "1.0.1", "@zz-scope/pkg": "1.0.1"})
				if tool == "pnpm" {
					// The single project's new pnpm-workspace.yaml holds only overrides, no packages
					// list; audit/internal/run's TestDetectPnpmOverridesOnlyWorkspaceFile keeps this
					// file as pnpm wrote it.
					settings := read(t, filepath.Join(dir, "pnpm-workspace.yaml"))
					var top map[string]any
					if err := yaml.Unmarshal(settings, &top); err != nil || len(top) != 1 || top["overrides"] == nil {
						fail(TemplateOverride, "override: pnpm-workspace.yaml holds %v, want overrides only", slices.Sorted(maps.Keys(top)))
					}
					t.Logf("%s override: the single project's pnpm-workspace.yaml is %q", tool, settings)
				}
			}
			if tool == "pnpm" {
				ws := context(workspace, true, "zz-parent", "zz-tool", "zz-second")
				commands, reason = ws.overrideCommands([][2]string{{"zz-child", "2.0.0"}, {"@zz-scope/pkg", "1.0.1"}})
				if dir := check(TemplateOverride, "workspace-override", workspace, commands, reason, overrideEdits, []string{"zz-child@2.0.0", "'@zz-scope/pkg@1.0.1'"}, nil); dir != "" {
					accepted(TemplateOverride, "workspace-override", dir, []string{".", "packages/zz-member"})
					overridden(TemplateOverride, "workspace-override", dir, map[string]string{"zz-child": "2.0.0", "@zz-scope/pkg": "1.0.1", "zz-dot.js": "1.0.0"})
					settings := read(t, filepath.Join(dir, "pnpm-workspace.yaml"))
					for _, kept := range []string{"# zz workspace settings", "packages:\n  - packages/*"} {
						if !bytes.Contains(settings, []byte(kept)) {
							fail(TemplateOverride, "workspace-override: pnpm-workspace.yaml lost %q", kept)
						}
					}
				}
			}

			// A workspace whose overrides hold the keys pnpm audit --fix writes, name@>=a <b, also
			// scoped and under a parent: pnpm forces the package the capture reads from each key,
			// the gate accepts the tree, and the template keeps the keys and refuses a new key for
			// one of their packages.
			if tool == "pnpm" {
				ranged := maps.Clone(workspaceFiles)
				// Long enough for pnpm 12 to write the key as "? key" and ": value".
				longKey := "zz-child@>=1.0.0 <1.6.0" + strings.Repeat(" || >=3.0.0 <3.4.5", 8)
				keys := map[string]string{longKey: "2.0.0", "@zz-scope/pkg@>=1.0.0 <1.0.1": ">=1.0.1", "zz-parent@>=1.0.0 <2.0.0>zz-other.lib@<1.0.1": "1.0.1"}
				ranged["pnpm-workspace.yaml"] = "packages:\n  - packages/*\noverrides:\n"
				for _, key := range slices.Sorted(maps.Keys(keys)) {
					ranged["pnpm-workspace.yaml"] += fmt.Sprintf("  '%s': '%s'\n", key, keys[key])
				}
				from := project(t, ranged)
				accepted(TemplateOverride, "range-keys", from, []string{".", "packages/zz-member"})
				overridden(TemplateOverride, "range-keys", from, keys)
				for name, want := range map[string][]string{"zz-child": {"0.9.0", "2.0.0"}, "@zz-scope/pkg": {"1.0.1"}, "zz-other.lib": {"1.0.1"}} {
					if got := installedVersions(t, tool, filepath.Join(from, lockName), name); !slices.Equal(got, want) {
						fail(TemplateOverride, "range-keys: %s is installed at %v, want %v", name, got, want)
					}
				}
				ws := context(from, true, "zz-parent", "zz-tool", "zz-second")
				for _, name := range []string{"zz-child", "@zz-scope/pkg", "zz-other.lib"} {
					if commands, _ := ws.overrideCommands([][2]string{{name, "9.0.0"}}); commands != nil {
						fail(TemplateOverride, "range-keys: a new key for %s got a command", name)
					}
				}
				commands, reason = ws.overrideCommands([][2]string{{"zz-dot.js", "1.0.1"}})
				if dir := check(TemplateOverride, "range-keys", from, commands, reason, overrideEdits, []string{"zz-dot.js@1.0.1"}, nil); dir != "" {
					accepted(TemplateOverride, "range-keys", dir, []string{".", "packages/zz-member"})
					want := maps.Clone(keys)
					want["zz-dot.js"] = "1.0.1"
					overridden(TemplateOverride, "range-keys", dir, want)
				}
			}

			// Install and remove in the workspace, on the root (pnpm add -w; pnpm remove with no
			// filter) and on a member (--filter ./<member>): only the manifest the row names may
			// change.
			if tool == "pnpm" {
				ws := context(workspace, true, "zz-parent", "zz-tool", "zz-second")
				member := "packages/zz-member/package.json"
				// memberHas reads the member manifest as check reads the root one, indented.
				memberHas := func(template Template, name, dir, want string, has bool) {
					data := read(t, filepath.Join(dir, filepath.FromSlash(member)))
					var decoded any
					if err := json.Unmarshal(data, &decoded); err == nil {
						data, _ = json.MarshalIndent(decoded, "", "  ")
					}
					if bytes.Contains(data, []byte(want)) != has {
						fail(template, "%s: the member manifest holds %s %v, want %v", name, want, !has, has)
					}
				}
				s := &subject{name: "zz-parent", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}
				commands, reason := ws.installCommand(s, "1.1.0", ".")
				check(TemplateInstall, "workspace-install-root", workspace, commands, reason, []string{"package.json"}, []string{"zz-parent@1.1.0"},
					[][]string{{`"zz-parent": "^1.1.0"`, `"zz-parent": "1.1.0"`}})
				s = &subject{name: "zz-tool", section: "devDependencies", declared: "^1.0.0", manifest: "package.json"}
				commands, reason = ws.installCommand(s, "1.1.0", ".")
				check(TemplateInstall, "workspace-install-root-dev", workspace, commands, reason, []string{"package.json"}, []string{"zz-tool@1.1.0"},
					[][]string{{`"zz-tool": "^1.1.0"`, `"zz-tool": "1.1.0"`}})
				s = &subject{name: "zz-second", section: "dependencies", declared: "1.0.0", manifest: member}
				commands, reason = ws.installCommand(s, "1.0.1", ".")
				if dir := check(TemplateInstall, "workspace-install-member", workspace, commands, reason, []string{member}, []string{"zz-second@1.0.1"}, nil); dir != "" {
					memberHas(TemplateInstall, "workspace-install-member", dir, `"zz-second": "1.0.1"`, true)
				}
				commands, reason = ws.removeCommand(s, ".")
				if dir := check(TemplateRemove, "workspace-remove-member", workspace, commands, reason, []string{member}, nil, nil); dir != "" {
					memberHas(TemplateRemove, "workspace-remove-member", dir, `"zz-second"`, false)
					if versions := installedVersions(t, tool, filepath.Join(dir, lockName), "zz-second"); len(versions) > 0 {
						fail(TemplateRemove, "workspace-remove-member: zz-second is still locked at %v", versions)
					}
				}
				s = &subject{name: "zz-tool", section: "devDependencies", declared: "^1.0.0", manifest: "package.json"}
				commands, reason = ws.removeCommand(s, ".")
				if dir := check(TemplateRemove, "workspace-remove-root", workspace, commands, reason, []string{"package.json"}, nil, [][]string{{`"zz-parent"`}}); dir != "" {
					if bytes.Contains(read(t, filepath.Join(dir, "package.json")), []byte(`"zz-tool"`)) ||
						len(installedVersions(t, tool, filepath.Join(dir, lockName), "zz-tool")) > 0 {
						fail(TemplateRemove, "workspace-remove-root: zz-tool is still declared or locked")
					}
					memberHas(TemplateRemove, "workspace-remove-root", dir, `"zz-second"`, true)
				}
			}

			// The evidence for having no version-scoped template, logged only: the key
			// zz-child@1.0.0 leaves alone a copy at another version that its dependent pins exactly
			// (the base project), and moves one whose dependent asks for a range that admits 1.0.0
			// (the reach project).
			if versions := installedVersions(t, tool, filepath.Join(reach, lockName), "zz-child"); !slices.Equal(versions, []string{"1.0.0", "1.0.1"}) {
				t.Fatalf("the reach project installs zz-child %v, want 1.0.0 and 1.0.1", versions)
			}
			scopedKey := map[string][]string{
				"npm":  {"npm pkg set 'overrides[zz-child@1.0.0]=2.0.0'", "npm install --package-lock-only"},
				"pnpm": {pnpmOverridePrefix + `'{"zz-child@1.0.0":"2.0.0"}'`, "pnpm install --lockfile-only"},
			}
			for _, c := range []struct{ name, from string }{{"scoped-key", base}, {"scoped-key-reach", reach}} {
				dir := fresh(t, c.from)
				if !slices.ContainsFunc(scopedKey[tool], func(line string) bool { return !runIn(t, dir, env, line) }) {
					t.Logf("%s %s, not a template: installed zz-child versions %v, before %v", tool, c.name,
						installedVersions(t, tool, filepath.Join(dir, lockName), "zz-child"), installedVersions(t, tool, filepath.Join(c.from, lockName), "zz-child"))
				}
			}

			// The remove template must drop the declaration and its locked copy, and nothing else.
			s = &subject{name: "zz-tool", section: "devDependencies", declared: "^1.0.0", manifest: "package.json"}
			commands, reason = cc.removeCommand(s, ".")
			if dir := check(TemplateRemove, "remove", base, commands, reason, []string{"package.json"}, nil, [][]string{{`"zz-parent"`}}); dir != "" {
				manifest, lockfile := read(t, filepath.Join(dir, "package.json")), read(t, filepath.Join(dir, lockName))
				if bytes.Contains(manifest, []byte(`"zz-tool"`)) || len(installedVersions(t, tool, filepath.Join(dir, lockName), "zz-tool")) > 0 {
					fail(TemplateRemove, "remove: zz-tool is still declared or locked")
				}
				if !bytes.Contains(lockfile, []byte("zz-parent")) {
					fail(TemplateRemove, "remove: another dependency left the lockfile")
				}
			}
			major, _ := toolMajor(version)
			for _, template := range []Template{TemplateInstall, TemplateRefresh, TemplateOverride, TemplateRemove} {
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
