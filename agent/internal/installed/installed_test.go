package installed

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

// A checkout is a commit with files, and then what an install adds. A value that starts with
// "->" is a link.
type checkout struct {
	dir, revision, project string
}

func commit(t *testing.T, project string, files map[string]string) checkout {
	t.Helper()
	c := checkout{dir: t.TempDir(), project: project}
	c.write(t, files)
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("/usr/bin/git", append([]string{"-C", c.dir, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	git("add", "-f", ".")
	git("commit", "-qm", "fixture")
	c.revision = git("rev-parse", "HEAD")
	return c
}

func (c checkout) write(t *testing.T, files map[string]string) {
	t.Helper()
	for name, data := range files {
		file := filepath.Join(c.dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		var err error
		if target, link := strings.CutPrefix(data, "->"); link {
			err = os.Symlink(target, file)
		} else {
			err = os.WriteFile(file, []byte(data), 0600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

func (c checkout) read() (List, error) {
	return Read(c.dir, c.revision, c.dir, Statement{Project: c.project, Platform: "linux/arm64", Runtime: "node 26", Command: "ci", Scripts: "off"})
}

func (c checkout) list(t *testing.T) List {
	t.Helper()
	l, err := c.read()
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func pkg(name, version string) string { return fmt.Sprintf(`{"name":%q,"version":%q}`, name, version) }

func (l List) has(t *testing.T, name, version, path, position string) {
	t.Helper()
	if !slices.Contains(l.Packages, Package{name, version, path, position}) {
		t.Errorf("%s@%s at %s (%s) not in %+v", name, version, path, position, l.Packages)
	}
}

// npmCommit and npmInstall follow a real install with npm 11.21.3.
func npmCommit(t *testing.T) checkout {
	return commit(t, "npm:.", map[string]string{
		"package.json":            `{"name":"app","private":true,"workspaces":["packages/*"],"dependencies":{"other":"file:./local","nested":"1.0.0","undeclared":"1.0.0","vendored":"1.0.0","uses":"1.0.0","old":"npm:leaf@2.0.0"},"devDependencies":{"stale":"1.1.0"}}`,
		"packages/x/package.json": `{"name":"x","dependencies":{"leaf":"2.1.0"}}`,
		"local/package.json":      pkg("leaf", "1.0.0"),
		"package-lock.json": `{"name":"app","lockfileVersion":3,"packages":{
			"":{"name":"app","workspaces":["packages/*"],"dependencies":{"other":"file:./local","nested":"1.0.0","undeclared":"1.0.0","vendored":"1.0.0","uses":"1.0.0","old":"npm:leaf@2.0.0"},"devDependencies":{"stale":"1.1.0"}},
			"local":{"name":"leaf","version":"1.0.0"},
			"node_modules/other":{"resolved":"local","link":true},
			"node_modules/x":{"resolved":"packages/x","link":true},
			"packages/x":{"dependencies":{"leaf":"2.1.0"}},
			"packages/x/node_modules/leaf":{"version":"2.1.0"},
			"node_modules/old":{"name":"leaf","version":"2.0.0"},
			"node_modules/nested":{"version":"1.0.0","bundleDependencies":["mid"]},
			"node_modules/undeclared":{"version":"1.0.0"},
			"node_modules/vendored":{"version":"1.0.0"},
			"node_modules/uses":{"version":"1.0.0"},
			"node_modules/maconly":{"version":"1.0.0","optional":true,"bundleDependencies":["ws"]},
			"node_modules/stale":{"version":"1.1.0","dev":true,"bundleDependencies":["leaf"]},
			"node_modules/stale/node_modules/leaf":{"version":"2.1.0","dev":true,"inBundle":true}}}`,
	})
}

func npmInstall() map[string]string {
	return map[string]string{
		"node_modules/other": "->../local", "node_modules/x": "->../packages/x",
		"packages/x/node_modules/leaf/package.json":            pkg("leaf", "2.1.0"),
		"node_modules/old/package.json":                        pkg("leaf", "2.0.0"),
		"node_modules/nested/package.json":                     pkg("nested", "1.0.0"),
		"node_modules/nested/node_modules/mid/package.json":    pkg("mid", "1.0.0"),
		"node_modules/nested/node_modules/leaf/package.json":   pkg("leaf", "1.5.0"),
		"node_modules/undeclared/package.json":                 pkg("undeclared", "1.0.0"),
		"node_modules/undeclared/node_modules/leaf/index.js":   "",
		"node_modules/vendored/package.json":                   pkg("vendored", "1.0.0"),
		"node_modules/vendored/esm/package.json":               `{"type":"module"}`,
		"node_modules/vendored/dist/vendor/leaf/package.json":  "\ufeff" + pkg("leaf", "1.5.0"),
		"node_modules/vendored/dist/compiled/ws/package.json":  `{"name":"ws"}`,
		"node_modules/vendored/dist/broken/@s/p/package.json":  `{`,
		"node_modules/uses/package.json":                       pkg("uses", "1.0.0"),
		"node_modules/stale/package.json":                      pkg("stale", "1.1.0"),
		"node_modules/stale/node_modules/leaf/package.json":    pkg("leaf", "1.5.0"),
		"node_modules/.bin/uses":                               "->../uses/cli.js",
		"node_modules/uses/node_modules/loop/package.json":     pkg("loop", "1.0.0"),
		"node_modules/uses/node_modules/loop/node_modules/up":  "->../../..",
		"node_modules/uses/node_modules/loop/node_modules/bad": "->bad",
	}
}

func TestNPMInstall(t *testing.T) {
	c := npmCommit(t)
	install := npmInstall()
	delete(install, "node_modules/uses/node_modules/loop/node_modules/bad")
	install["node_modules/app"] = "->.."
	c.write(t, install)
	if err := os.MkdirAll(filepath.Join(c.dir, "node_modules/.cache/empty"), 0700); err != nil {
		t.Fatal(err)
	}
	l := c.list(t)
	if !l.Complete || len(l.Reasons) != 0 {
		t.Fatalf("incomplete: %v", l.Reasons)
	}
	for _, p := range [][4]string{
		{"leaf", "1.0.0", "local", Own},
		{"x", "", "packages/x", Own},
		{"leaf", "2.1.0", "packages/x/node_modules/leaf", Own},
		{"leaf", "2.0.0", "node_modules/old", Own},
		{"leaf", "1.5.0", "node_modules/nested/node_modules/leaf", Own},
		{"leaf", "", "node_modules/undeclared/node_modules/leaf", Own},
		{"leaf", "1.5.0", "node_modules/vendored/dist/vendor/leaf", Inside},
		{"ws", "", "node_modules/vendored/dist/compiled/ws", Inside},
		{"@s/p", "", "node_modules/vendored/dist/broken/@s/p", Inside},
		{"leaf", "1.5.0", "node_modules/stale/node_modules/leaf", Own},
	} {
		l.has(t, p[0], p[1], p[2], p[3])
	}
	if slices.ContainsFunc(l.Packages, func(p Package) bool { return strings.HasSuffix(p.Path, "/esm") }) {
		t.Error("a manifest without a name became a package")
	}
	if len(l.NotInstalled) != 1 || l.NotInstalled[0].Name != "maconly" || !slices.Equal(l.NotInstalled[0].Bundles, []string{"ws"}) ||
		!strings.Contains(strings.Join(l.NotCovered, "\n"), "maconly@1.0.0") {
		t.Errorf("not installed %+v, not covered %v", l.NotInstalled, l.NotCovered)
	}
	if want := []Difference{{"node_modules/stale/node_modules/leaf", "leaf@2.1.0", "leaf@1.5.0"}}; !slices.Equal(l.LockDiffers, want) {
		t.Errorf("differences %+v", l.LockDiffers)
	}
	if l.Revision != c.revision || l.Project != "npm:." || len(l.LockSHA256) != 64 || l.Declared.Platform != "linux/arm64" {
		t.Errorf("binding %+v", l)
	}
}

// pnpmCommit and pnpmInstall follow a real install with pnpm 11.25.0.
func pnpmCommit(t *testing.T) checkout { return commit(t, "pnpm:.", pnpmFiles()) }

func pnpmFiles() map[string]string {
	return map[string]string{
		"package.json":            `{"name":"app","dependencies":{"other":"file:./local","nested":"1.0.0"},"devDependencies":{"carrier":"1.0.0"}}`,
		"packages/x/package.json": `{"name":"x","dependencies":{"leaf":"2.1.0"}}`,
		"pnpm-workspace.yaml":     "packages:\n  - packages/*\n",
		"local/package.json":      pkg("other", "1.0.0"),
		"pnpm-lock.yaml": `lockfileVersion: '9.0'

importers:

  .:
    dependencies:
      nested:
        specifier: 1.0.0
        version: 1.0.0
      other:
        specifier: file:./local
        version: file:local
    devDependencies:
      carrier:
        specifier: 1.0.0
        version: 1.0.0

  packages/x:
    dependencies:
      leaf:
        specifier: 2.1.0
        version: 2.1.0

packages:

  '@s/maconly@1.0.0':
    resolution: {integrity: sha512-x}
    bundledDependencies: true

  carrier@1.0.0:
    resolution: {integrity: sha512-x}

  leaf@2.1.0:
    resolution: {integrity: sha512-x}

  nested@1.0.0:
    resolution: {integrity: sha512-x}
    bundledDependencies:
      - mid

  other@file:local:
    resolution: {directory: local, type: directory}

snapshots:

  '@s/maconly@1.0.0':
    optional: true

  carrier@1.0.0: {}

  leaf@2.1.0: {}

  nested@1.0.0(leaf@2.1.0):
    optionalDependencies:
      '@s/maconly': 1.0.0

  other@file:local: {}
`,
	}
}

func pnpmInstall() map[string]string {
	const store = "node_modules/.pnpm/"
	return map[string]string{
		"node_modules/nested":                                                         "->.pnpm/nested@1.0.0/node_modules/nested",
		"node_modules/other":                                                          "->.pnpm/other@file+local/node_modules/other",
		"node_modules/carrier":                                                        "->.pnpm/carrier@1.0.0/node_modules/carrier",
		"packages/x/node_modules/leaf":                                                "->../../../node_modules/.pnpm/leaf@2.1.0/node_modules/leaf",
		store + "node_modules/x":                                                      "->../../../packages/x",
		store + "carrier@1.0.0/node_modules/carrier/package.json":                     pkg("carrier", "1.0.0"),
		store + "leaf@2.1.0/node_modules/leaf/package.json":                           pkg("leaf", "2.1.0"),
		store + "nested@1.0.0/node_modules/nested/package.json":                       pkg("nested", "1.0.0"),
		store + "nested@1.0.0/node_modules/nested/node_modules/mid/package.json":      pkg("mid", "1.0.0"),
		store + "nested@1.0.0/node_modules/nested/node_modules/leaf/package.json":     pkg("leaf", "1.5.0"),
		store + "nested@1.0.0/node_modules/nested/node_modules/carrier/package.json":  pkg("carrier", "1.0.0"),
		store + "other@file+local/node_modules/other/package.json":                    pkg("other", "1.0.0"),
		store + "other@file+local/node_modules/other/dist/vendor/leaf/package.json":   pkg("leaf", "1.4.0"),
		store + "other@file+local/node_modules/other/dist/vendor/leaf/lib/index.json": "{}",
	}
}

func TestPNPMInstall(t *testing.T) {
	c := pnpmCommit(t)
	c.write(t, pnpmInstall())
	l := c.list(t)
	if !l.Complete {
		t.Fatalf("incomplete: %v", l.Reasons)
	}
	l.has(t, "leaf", "1.5.0", "node_modules/.pnpm/nested@1.0.0/node_modules/nested/node_modules/leaf", Own)
	l.has(t, "leaf", "2.1.0", "node_modules/.pnpm/leaf@2.1.0/node_modules/leaf", Own)
	l.has(t, "leaf", "1.4.0", "node_modules/.pnpm/other@file+local/node_modules/other/dist/vendor/leaf", Inside)
	if len(l.NotInstalled) != 1 || l.NotInstalled[0].Name != "@s/maconly" || !slices.Equal(l.NotInstalled[0].Bundles, []string{"*"}) {
		t.Errorf("not installed %+v", l.NotInstalled)
	}

	// The bundled copy of carrier does not stand in for the package itself.
	for _, gone := range []string{"node_modules/carrier", "node_modules/.pnpm/carrier@1.0.0"} {
		if err := os.RemoveAll(filepath.Join(c.dir, gone)); err != nil {
			t.Fatal(err)
		}
	}
	if l := c.list(t); l.Complete || !strings.Contains(strings.Join(l.Reasons, "\n"), "carrier@1.0.0 is in the lockfile") {
		t.Fatalf("a bundled copy stood in: %v", l.Reasons)
	}
}

func TestIncompleteInstall(t *testing.T) {
	outside := t.TempDir()
	for name, tc := range map[string]struct {
		change map[string]string
		remove string
		reason string
	}{
		"development package left out": {remove: "node_modules/stale", reason: "stale@1.1.0 is in the lockfile, is not optional and is not installed"},
		"old install":                  {change: map[string]string{"node_modules/uses/package.json": pkg("uses", "0.9.0")}, reason: "node_modules/uses holds uses@0.9.0, but the lockfile says uses@1.0.0"},
		"archive with another name":    {change: map[string]string{"node_modules/uses/package.json": pkg("fork", "1.0.0")}, reason: "holds fork@1.0.0"},
		"link out of the checkout":     {change: map[string]string{"node_modules/away": "->" + outside}, reason: "node_modules/away: link leaves the checkout"},
		"link that climbs out":         {change: map[string]string{"node_modules/away": "->../../elsewhere"}, reason: "node_modules/away: link leaves the checkout"},
		"link to itself":               {change: map[string]string{"node_modules/loop": "->loop"}, reason: "node_modules/loop: too many links"},
	} {
		t.Run(name, func(t *testing.T) {
			c := npmCommit(t)
			install := npmInstall()
			delete(install, "node_modules/uses/node_modules/loop/node_modules/bad")
			for file, data := range tc.change {
				install[file] = data
			}
			c.write(t, install)
			if tc.remove != "" {
				if err := os.RemoveAll(filepath.Join(c.dir, tc.remove)); err != nil {
					t.Fatal(err)
				}
			}
			if l := c.list(t); l.Complete || !strings.Contains(strings.Join(l.Reasons, "\n"), tc.reason) {
				t.Fatalf("complete %t, reasons %v", l.Complete, l.Reasons)
			}
		})
	}
}

func TestLinkAboveTheProject(t *testing.T) {
	c := commit(t, "npm:web", map[string]string{"web/package.json": `{"name":"web"}`, "web/package-lock.json": `{"name":"web","lockfileVersion":3,"packages":{"":{"name":"web"}}}`})
	c.write(t, map[string]string{"web/node_modules/up": "->../.."})
	if l := c.list(t); l.Complete || !strings.Contains(strings.Join(l.Reasons, "\n"), "web/node_modules/up links to a folder that holds the project") {
		t.Fatalf("complete %t, reasons %v", l.Complete, l.Reasons)
	}
}

func TestRefusedCheckout(t *testing.T) {
	for name, tc := range map[string]struct {
		change map[string]string
		want   string
	}{
		"lockfile":          {map[string]string{"package-lock.json": `{}`}, "package-lock.json in the checkout is not the committed one"},
		"member manifest":   {map[string]string{"packages/x/package.json": `{}`}, "packages/x/package.json in the checkout"},
		"added settings":    {map[string]string{".npmrc": "omit=dev"}, ".npmrc in the checkout"},
		"local folder":      {map[string]string{"local/package.json": pkg("leaf", "9.0.0")}, "local/package.json in the checkout"},
		"nothing installed": {nil, ""},
	} {
		t.Run(name, func(t *testing.T) {
			c := npmCommit(t)
			if tc.change != nil {
				c.write(t, map[string]string{"node_modules/other": "->../local"})
			} else {
				tc.want = "no node_modules folder"
			}
			c.write(t, tc.change)
			if l, err := c.read(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("list %+v, error %v", l, err)
			}
		})
	}
	c := npmCommit(t)
	c.revision = strings.Repeat("0", 40)
	if _, err := c.read(); err == nil {
		t.Fatal("accepted an unknown commit")
	}
	yarn := commit(t, "yarn:.", map[string]string{"package.json": `{"name":"app"}`, "yarn.lock": "# yarn lockfile v1\n\n\n"})
	if _, err := yarn.read(); err == nil || !strings.Contains(err.Error(), "npm and pnpm can") {
		t.Fatalf("Yarn: %v", err)
	}
}

func TestHostileManifests(t *testing.T) {
	c := npmCommit(t)
	install := npmInstall()
	delete(install, "node_modules/uses/node_modules/loop/node_modules/bad")
	const at = "node_modules/uses/node_modules/"
	install[at+"escape/package.json"] = `{"name":"x\u001b[31m","version":"1.0.0"}`
	install[at+"badversion/package.json"] = `{"name":"badversion","version":"1.0.0\u001b[31m"}`
	install[at+"twice/package.json"] = `{"name":"first","NAME":"other","name":"twice","version":" v1.0.0 "}`
	install[at+"linked/package.json"] = "->../twice/package.json"
	install[at+"con\x1btrol/index.js"] = ""
	c.write(t, install)
	pipe := filepath.Join(c.dir, at, "pipe")
	if err := os.Mkdir(pipe, 0700); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("mkfifo", filepath.Join(pipe, "package.json")).CombinedOutput(); err != nil {
		t.Fatalf("mkfifo: %v %s", err, out)
	}
	l := c.list(t)
	for _, name := range []string{"escape", "badversion", "linked", "pipe"} {
		l.has(t, name, "", at+name, Own)
	}
	l.has(t, "twice", "1.0.0", at+"twice", Own)
	data, err := json.Marshal(l)
	if err != nil || strings.Contains(string(data), `\u001b`) {
		t.Fatalf("control characters in the list: %v", err)
	}
}

// A small npm project: files are committed, install is what is on disk after it.
func npmList(t *testing.T, packages string, files, install map[string]string) List {
	t.Helper()
	c := commit(t, "npm:.", merge(map[string]string{
		"package.json":      `{"name":"app","workspaces":["packages/*"]}`,
		"package-lock.json": `{"name":"app","lockfileVersion":3,"packages":{"":{"name":"app"},` + packages + `}}`,
	}, files))
	c.write(t, merge(map[string]string{"node_modules/.package-lock.json": "{}"}, install))
	return c.list(t)
}

func merge(all ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, m := range all {
		maps.Copy(out, m)
	}
	return out
}

// npm marks what the project itself bundles as inBundle too, and installs it from the lockfile.
func TestBundledByTheProjectIsCompared(t *testing.T) {
	l := npmList(t, `"node_modules/leaf":{"version":"2.0.0","inBundle":true},
		"node_modules/x":{"resolved":"packages/x","link":true},
		"packages/x":{"version":"1.0.0","bundleDependencies":["leaf"]},
		"packages/x/node_modules/leaf":{"version":"2.1.0","inBundle":true}`,
		map[string]string{"packages/x/package.json": pkg("x", "1.0.0")},
		map[string]string{"node_modules/x": "->../packages/x", "node_modules/leaf/package.json": pkg("leaf", "1.5.0")})
	reasons := strings.Join(l.Reasons, "\n")
	if l.Complete || !strings.Contains(reasons, "node_modules/leaf holds leaf@1.5.0") || !strings.Contains(reasons, "leaf@2.1.0 is in the lockfile") {
		t.Fatalf("complete %t, reasons %v", l.Complete, l.Reasons)
	}
}

// npm ci accepts a lockfile with the old version of a member or local folder, as after a version
// bump. The folder is the committed one, so this says nothing against the install.
func TestOldVersionOfALocalFolderInTheLockfile(t *testing.T) {
	const lock = `"node_modules/x":{"resolved":"packages/x","link":true},"packages/x":{"version":"1.0.0"},
		"node_modules/a":{"resolved":"local","link":true},"local":{"name":"a","version":"1.0.0"}`
	files := map[string]string{"packages/x/package.json": pkg("x", "1.1.0"), "local/package.json": pkg("a", "1.1.0"), "other/package.json": pkg("a", "1.1.0")}
	l := npmList(t, lock, files, map[string]string{"node_modules/x": "->../packages/x", "node_modules/a": "->../local"})
	if want := []Difference{{"local", "a@1.0.0", "a@1.1.0"}, {"packages/x", "x@1.0.0", "x@1.1.0"}}; !l.Complete || !slices.Equal(l.LockDiffers, want) {
		t.Errorf("complete %t, reasons %v, differences %+v", l.Complete, l.Reasons, l.LockDiffers)
	}
	l.has(t, "x", "1.1.0", "packages/x", Own)
	// Another folder than the lockfile names, or one that the commit does not have, is compared.
	for at, install := range map[string]map[string]string{
		"other":          {"node_modules/a": "->../other"},
		"node_modules/a": {"node_modules/a/package.json": pkg("a", "1.1.0")},
	} {
		l := npmList(t, lock, files, merge(map[string]string{"node_modules/x": "->../packages/x"}, install))
		if want := []string{at + " holds a@1.1.0, but the lockfile says a@1.0.0"}; l.Complete || !slices.Equal(l.Reasons, want) {
			t.Errorf("%s: complete %t, reasons %v", at, l.Complete, l.Reasons)
		}
	}
	delete(files, "local/package.json")
	l = npmList(t, lock, files, map[string]string{"node_modules/x": "->../packages/x", "node_modules/a": "->../local", "local/package.json": pkg("a", "1.1.0")})
	if want := []string{"local holds a@1.1.0, but the lockfile says a@1.0.0"}; l.Complete || !slices.Equal(l.Reasons, want) {
		t.Errorf("not committed: complete %t, reasons %v", l.Complete, l.Reasons)
	}
}

// The registry drops build metadata from a version, so a lockfile does not have it. The manifest
// in the archive keeps it.
func TestBuildMetadataIsNotCompared(t *testing.T) {
	l := npmList(t, `"node_modules/leaf":{"version":"1.2.3"}`, nil, map[string]string{"node_modules/leaf/package.json": pkg("leaf", "1.2.3+build.5")})
	if !l.Complete || len(l.LockDiffers) != 0 {
		t.Errorf("npm: reasons %v, differences %+v", l.Reasons, l.LockDiffers)
	}
	l.has(t, "leaf", "1.2.3+build.5", "node_modules/leaf", Own)
	c := pnpmCommit(t)
	c.write(t, merge(pnpmInstall(), map[string]string{"node_modules/.pnpm/carrier@1.0.0/node_modules/carrier/package.json": pkg("carrier", "1.0.0+build.5")}))
	if l := c.list(t); !l.Complete {
		t.Errorf("pnpm: reasons %v", l.Reasons)
	}
}

// A manifest that is too large can hold another name than its folder.
func TestTooLargeManifest(t *testing.T) {
	c := npmCommit(t)
	c.write(t, map[string]string{"node_modules/uses/package.json": pkg("leaf", "1.5.0") + strings.Repeat(" ", manifestLimit)})
	if l, err := c.read(); err == nil || !strings.Contains(err.Error(), "node_modules/uses/package.json is larger than") {
		t.Fatalf("complete %t, error %v", l.Complete, err)
	}
}

// npm marks a package that a development and an optional package need as devOptional.
func TestDevOptionalIsRequired(t *testing.T) {
	l := npmList(t, `"node_modules/opt":{"version":"1.0.0","optional":true},"node_modules/y":{"version":"1.0.0","devOptional":true}`, nil, nil)
	if want := []string{"y@1.0.0 is in the lockfile, is not optional and is not installed"}; l.Complete || !slices.Equal(l.Reasons, want) {
		t.Fatalf("complete %t, reasons %v", l.Complete, l.Reasons)
	}
}

func TestCopiesOfAMissingBundlerAreNotInstalled(t *testing.T) {
	l := npmList(t, `"node_modules/mac":{"version":"1.0.0","optional":true,"bundleDependencies":["mid"]},
		"node_modules/mac/node_modules/mid":{"version":"1.0.0","optional":true,"inBundle":true},
		"node_modules/mac/node_modules/leaf":{"version":"1.5.0","optional":true,"inBundle":true},
		"node_modules/here":{"version":"1.0.0","bundleDependencies":["gone"]},
		"node_modules/here/node_modules/gone":{"version":"1.0.0","inBundle":true}`,
		nil, map[string]string{"node_modules/here/package.json": pkg("here", "1.0.0")})
	var names []string
	for _, m := range l.NotInstalled {
		names = append(names, m.Name+"@"+m.Version)
	}
	if !l.Complete || !slices.Equal(names, []string{"mac@1.0.0", "leaf@1.5.0", "mid@1.0.0"}) {
		t.Errorf("complete %t, not installed %v", l.Complete, names)
	}
	if want := []Difference{{"node_modules/here/node_modules/gone", "gone@1.0.0", ""}}; !slices.Equal(l.LockDiffers, want) {
		t.Errorf("differences %+v", l.LockDiffers)
	}
}

func TestLockTextIsCleaned(t *testing.T) {
	l := npmList(t, `"node_modules/a":{"name":"a\u001b\u202e","version":"1\u001b","optional":true,"bundleDependencies":["b\u001b"]}`, nil,
		map[string]string{"node_modules/file": "", "node_modules/l\x1bk": "->file/sub"})
	data, err := json.Marshal(l)
	if err != nil || strings.Contains(string(data), `\u001b`) || strings.Contains(string(data), "\u202e") {
		t.Fatalf("control characters in the list: %s %v", data, err)
	}
}

func TestLinkToANamelessFolder(t *testing.T) {
	l := npmList(t, `"node_modules/leaf":{"resolved":"forks/one","link":true},"forks/one":{}`,
		map[string]string{"forks/one/package.json": `{"main":"a.js"}`},
		map[string]string{
			"node_modules/leaf":              "->../forks/one",
			"node_modules/uses/lib/main.js":  "",
			"node_modules/inner":             "->uses/lib",
			"node_modules/uses/package.json": pkg("uses", "1.0.0"),
		})
	if !l.Complete {
		t.Errorf("incomplete: %v", l.Reasons)
	}
	l.has(t, "leaf", "", "node_modules/leaf", Own)
	l.has(t, "one", "", "forks/one", Own)
	l.has(t, "inner", "", "node_modules/inner", Own)
}

func TestLinkedNodeModules(t *testing.T) {
	l := npmList(t, `"node_modules/uses":{"version":"1.0.0"}`, nil, map[string]string{
		"node_modules/uses/package.json":  pkg("uses", "1.0.0"),
		"node_modules/uses/lib/leaf/a.js": "",
		"node_modules/uses/node_modules":  "->lib",
		"node_modules/@s":                 "->uses/lib",
	})
	for _, name := range []string{"node_modules/uses/node_modules", "node_modules/@s"} {
		if l.Complete || !slices.Contains(l.Reasons, name+" links to a folder that is no node_modules") {
			t.Errorf("complete %t, reasons %v", l.Complete, l.Reasons)
		}
	}
}

// A link to a workspace member follows the same rules as one to any other folder.
func TestLinkToAMember(t *testing.T) {
	l := npmList(t, `"packages/x":{}`, map[string]string{"packages/x/package.json": `{"private":true}`, "packages/x/leaf/a.js": ""},
		map[string]string{"node_modules/alias": "->../packages/x", "node_modules/@s": "->../packages/x"})
	l.has(t, "alias", "", "node_modules/alias", Own)
	if want := []string{"node_modules/@s links to a folder that is no node_modules"}; !slices.Equal(l.Reasons, want) {
		t.Errorf("reasons %v", l.Reasons)
	}
}

// Whichever way leads there first, a linked folder inside another one is an installed folder.
func TestLinkIntoALinkedFolder(t *testing.T) {
	l := npmList(t, `"node_modules/a":{"resolved":"local","link":true},"local":{"name":"a","version":"1.0.0"},
		"packages/x":{},"packages/z":{},"packages/x/node_modules/b":{"resolved":"local/sub","link":true},"local/sub":{"name":"b","version":"1.0.0"}`,
		map[string]string{"local/package.json": pkg("a", "1.0.0"), "local/sub/package.json": pkg("b", "1.0.0"), "packages/x/package.json": `{"name":"x"}`, "packages/z/package.json": `{"name":"z"}`},
		map[string]string{"node_modules/a": "->../local", "packages/x/node_modules/b": "->../../../local/sub", "packages/z/node_modules/a": "->../../../local"})
	if !l.Complete {
		t.Errorf("incomplete: %v", l.Reasons)
	}
	l.has(t, "b", "1.0.0", "local/sub", Own)
}

func TestErrorIsCleaned(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can read every folder")
	}
	c := npmCommit(t)
	c.write(t, map[string]string{"node_modules/a\x1b/index.js": ""})
	closed := filepath.Join(c.dir, "node_modules/a\x1b")
	if err := os.Chmod(closed, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(closed, 0700) })
	if _, err := c.read(); err == nil || strings.Contains(err.Error(), "\x1b") {
		t.Fatalf("error %q", err)
	}
}

// A package is optional only when the lockfile says so for each of its peer variants.
func TestPNPMOptional(t *testing.T) {
	entries, err := readPNPM([]byte("lockfileVersion: '9.0'\npackages:\n  a@1.0.0: {}\n  b@1.0.0: {}\n  c@1.0.0: {}\n" +
		"snapshots:\n  a@1.0.0(p@1.0.0): {optional: true}\n  a@1.0.0(p@2.0.0): {}\n  a@1.0.0(p@3.0.0): {optional: true}\n  b@1.0.0(p@1.0.0): {optional: true}\n"))
	if err != nil || len(entries) != 3 || entries[0].optional || !entries[1].optional || entries[2].optional {
		t.Fatalf("entries %+v, error %v", entries, err)
	}
}

// Nothing else stands in for a missing package of pnpm.
func TestPNPMStandIns(t *testing.T) {
	const store = "node_modules/.pnpm/"
	for name, tc := range map[string]struct {
		files, install map[string]string
		gone, reason   string
	}{
		"a virtual store inside a package": {
			install: map[string]string{store + "nested@1.0.0/node_modules/nested/.pnpm/carrier@1.0.0/node_modules/carrier/package.json": pkg("carrier", "1.0.0")},
			gone:    "carrier@1.0.0", reason: "carrier@1.0.0 is in the lockfile",
		},
		"a linked local folder": {
			files:   map[string]string{"fork/package.json": pkg("carrier", "1.0.0")},
			install: map[string]string{"packages/x/node_modules/carrier": "->../../../fork"},
			gone:    "carrier@1.0.0", reason: "carrier@1.0.0 is in the lockfile",
		},
		"a member": {
			files: map[string]string{"packages/x/package.json": `{"name":"carrier","version":"1.0.0","dependencies":{"leaf":"2.1.0"}}`},
			gone:  "carrier@1.0.0", reason: "carrier@1.0.0 is in the lockfile",
		},
		"another version, for a local folder": {
			files: map[string]string{"local/package.json": pkg("leaf", "1.0.0")},
			gone:  "other@file+local", reason: "leaf@ is in the lockfile",
		},
	} {
		t.Run(name, func(t *testing.T) {
			lock := pnpmFiles()["pnpm-lock.yaml"]
			if strings.HasPrefix(tc.gone, "other") {
				lock = strings.ReplaceAll(lock, "other@file:local", "leaf@file:local")
			}
			c := commit(t, "pnpm:.", merge(pnpmFiles(), tc.files, map[string]string{"pnpm-lock.yaml": lock}))
			install := merge(pnpmInstall(), tc.install)
			maps.DeleteFunc(install, func(file, _ string) bool { return strings.HasPrefix(file, store+tc.gone+"/") })
			c.write(t, install)
			if l := c.list(t); l.Complete || !strings.Contains(strings.Join(l.Reasons, "\n"), tc.reason) {
				t.Fatalf("complete %t, reasons %v", l.Complete, l.Reasons)
			}
		})
	}
}

// pnpm copies a file: folder, and npm does with install-links.
func TestChangedFolderThatWasCopied(t *testing.T) {
	c := pnpmCommit(t)
	c.write(t, pnpmInstall())
	c.write(t, map[string]string{"local/package.json": pkg("other", "2.0.0")})
	if l, err := c.read(); err == nil || !strings.Contains(err.Error(), "local/package.json in the checkout is not the committed one") {
		t.Errorf("pnpm: complete %t, error %v", l.Complete, err)
	}
	c = commit(t, "npm:.", map[string]string{
		"package.json": `{"name":"app"}`, "local/package.json": pkg("other", "1.0.0"),
		"package-lock.json": `{"lockfileVersion":3,"packages":{"":{},"node_modules/other":{"version":"1.0.0","resolved":"file:local"}}}`,
	})
	c.write(t, map[string]string{"node_modules/other/package.json": pkg("other", "1.0.0")})
	if l := c.list(t); !l.Complete {
		t.Errorf("npm: %v", l.Reasons)
	}
	c.write(t, map[string]string{"local/package.json": pkg("other", "2.0.0")})
	if l, err := c.read(); err == nil {
		t.Errorf("npm: accepted, complete %t", l.Complete)
	}
}

// Of a workspace member only the manifest is bound: a build may write its source folder.
func TestMemberSourceIsNotBound(t *testing.T) {
	l := npmList(t, `"node_modules/x":{"resolved":"packages/x","link":true},"packages/x":{}`,
		map[string]string{"packages/x/package.json": `{"name":"x"}`, "packages/x/built.js": "old"},
		map[string]string{"packages/x/built.js": "new", "node_modules/x": "->../packages/x"})
	if !l.Complete {
		t.Fatalf("reasons %v", l.Reasons)
	}
}

// A folder can become a named pipe after it was listed.
func TestPipeInPlaceOfAFolder(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("mkfifo", filepath.Join(dir, "pipe")).CombinedOutput(); err != nil {
		t.Fatalf("mkfifo: %v %s", err, out)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	done := make(chan error, 1)
	go func() { done <- newTree(root, intake.Committed{}).folder("pipe") }()
	select {
	case err := <-done:
		if err == nil {
			t.Error("a pipe was read as a folder")
		}
	case <-time.After(5 * time.Second):
		t.Error("the read waits for ever")
	}
}
