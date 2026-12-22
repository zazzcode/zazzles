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

	"gopkg.in/yaml.v3"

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
// that the tree the override template produces passes the configuration gate. It also
// logs what a version-scoped override key moves, the evidence for having no such template. It
// sets every configuration, cache and store path to the temporary directory, needs no
// credentials, contacts no public registry, and never prints configuration or environment
// values. The stub and the isolated environment are in registry_stub_test.go, shared with the Yarn harness.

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
			if err := os.MkdirAll(reach, 0o755); err != nil {
				t.Fatal(err)
			}
			reachManifest := `{"name":"zz-reach","version":"1.0.0","private":true,"dependencies":{` + declared + `}}` + "\n"
			if err := os.WriteFile(filepath.Join(reach, "package.json"), []byte(reachManifest), 0o644); err != nil {
				t.Fatal(err)
			}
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
			// fresh copies a base project's manifest and lockfile, not its installed packages, to a
			// new directory.
			fresh := func(t *testing.T, from string) string {
				dir := setup(t)
				for _, name := range []string{"package.json", lockName} {
					if err := os.WriteFile(filepath.Join(dir, name), read(t, filepath.Join(from, name)), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				return dir
			}
			// failures collects, per template, every way it did not do what the table promises.
			failures := map[Template][]string{TemplateInstall: nil, TemplateRefresh: nil, TemplateOverride: nil,
				TemplateRemove: nil}
			fail := func(template Template, format string, args ...any) {
				failures[template] = append(failures[template], fmt.Sprintf(format, args...))
			}
			// check runs a template's commands on a fresh copy of a base project.
			check := func(template Template, name, from string, commands []string, reason string, wantManifestEdit bool, lockWants []string,
				manifestWants [][]string) string {
				if reason != "" {
					fail(template, "%s produced no command: %s", name, reason)
					return ""
				}
				dir := fresh(t, from)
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
			check(TemplateRefresh, "refresh", base, commands, reason, false, refreshWant, nil)
			s := &subject{name: "zz-parent", section: "dependencies", declared: "^1.0.0", manifest: "package.json"}
			commands, reason = cc.installCommand(s, "1.1.0", ".")
			check(TemplateInstall, "install", base, commands, reason, true, []string{"1.1.0"}, [][]string{{`"zz-parent": "^1.1.0"`, `"zz-parent": "1.1.0"`}})
			s = &subject{name: "@zz-scope/direct", section: "dependencies", declared: "1.0.0", manifest: "package.json"}
			commands, reason = cc.installCommand(s, "1.0.1", ".")
			check(TemplateInstall, "install-exact-scoped", base, commands, reason, true, []string{"1.0.1"}, [][]string{{`"@zz-scope/direct": "1.0.1"`}})
			s = &subject{name: "zz-tool", section: "devDependencies", declared: "^1.0.0", manifest: "package.json"}
			commands, reason = cc.installCommand(s, "1.1.0", ".")
			check(TemplateInstall, "install-dev", base, commands, reason, true, []string{"1.1.0"}, [][]string{{`"zz-tool": "^1.1.0"`, `"zz-tool": "1.1.0"`}})
			commands, reason = cc.overrideCommands([][2]string{{"zz-child", "2.0.0"}, {"zz-dot.js", "1.0.1"}, {"@zz-scope/pkg", "1.0.1"}})
			if dir := check(TemplateOverride, "override", base, commands, reason, true, []string{"2.0.0"},
				[][]string{{`"zz-dot.js": "1.0.1"`}, {`"@zz-scope/pkg": "1.0.1"`}, {`"zz-child": "2.0.0"`}}); dir != "" {
				t.Setenv("HOME", home)
				t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
				if !run.ReadOnlyConfigAccepted(tool, dir) {
					fail(TemplateOverride, "override: the tree does not pass the configuration gate")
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
				"pnpm": {`pnpm config set --location=project --json overrides '{"zz-child@1.0.0":"2.0.0"}'`, "pnpm install --lockfile-only"},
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
			if dir := check(TemplateRemove, "remove", base, commands, reason, true, nil, [][]string{{`"zz-parent"`}}); dir != "" {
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
