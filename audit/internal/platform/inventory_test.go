package platform

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

func TestDriverCoverageByStack(t *testing.T) {
	const pyTOML = "name = 'pymongo'\nversion = '4.6.3'\n"
	const composerLock = `{
  "packages":[
    {"name":"mongodb/mongodb","version":"1.17.0","require":{"php":"^8.1","ext-mongodb":"^1.17"}},
    {"name":"doctrine/mongodb-odm","version":"2.7.0"},
    {"name":"doctrine/mongodb-odm-bundle","version":"5.0.0"}
  ],
  "packages-dev":[],
  "platform-overrides":{"php":"8.1.0","ext-mongodb":"1.17.0"}
}`
	cases := []struct {
		name, ecosystem, filename, contents, packageName, version, scope string
	}{
		{
			"JavaScript npm", "npm", "package-lock.json",
			`{"lockfileVersion":3,"packages":{"":{"dependencies":{"wrapper":"1.0.0"}},"node_modules/wrapper":{"version":"1.0.0","dependencies":{"mongodb":"6.5.0"}},"node_modules/mongodb":{"version":"6.5.0"}}}`,
			"mongodb", "6.5.0", "prod",
		},
		{
			"TypeScript pnpm", "pnpm", "pnpm-lock.yaml",
			"lockfileVersion: '9.0'\nimporters:\n  .:\n    devDependencies:\n      wrapper:\n        specifier: 1.0.0\n        version: 1.0.0\npackages:\n  wrapper@1.0.0: {}\n  mongodb@6.5.0: {}\nsnapshots:\n  wrapper@1.0.0:\n    dependencies:\n      mongodb: 6.5.0\n  mongodb@6.5.0: {}\n",
			"mongodb", "6.5.0", "dev",
		},
		{
			"Yarn v1", "yarn", "yarn.lock",
			"# yarn lockfile v1\n\n\nwrapper@1.0.0:\n  version \"1.0.0\"\n  resolved \"https://registry.yarnpkg.com/wrapper/-/wrapper-1.0.0.tgz\"\n  dependencies:\n    mongodb \"6.5.0\"\n\nmongodb@6.5.0:\n  version \"6.5.0\"\n  resolved \"https://registry.yarnpkg.com/mongodb/-/mongodb-6.5.0.tgz\"\n",
			"mongodb", "6.5.0", "dev",
		},
		{"uv", "python", "uv.lock", "[[package]]\n" + pyTOML, "pymongo", "4.6.3", "unknown"},
		{"Poetry", "python", "poetry.lock", "[[package]]\n" + pyTOML + "category = 'dev'\n", "pymongo", "4.6.3", "dev"},
		{"PDM", "python", "pdm.lock", "[[package]]\n" + pyTOML + "groups = ['default']\n", "pymongo", "4.6.3", "prod"},
		{"pylock", "python", "pylock.toml", "[[packages]]\n" + pyTOML, "pymongo", "4.6.3", "unknown"},
		{"Pipfile", "python", "Pipfile.lock", `{"default":{},"develop":{"PyMongo":{"version":"==4.6.3"}}}`, "pymongo", "4.6.3", "dev"},
		{"pin", "python", "requirements.txt", "PyMongo[srv]==4.6.3; python_version >= '3.9'\n", "pymongo", "4.6.3", "prod"},
		{"unpinned", "python", "requirements-dev.txt", "pymongo>=4.6.3\n", "pymongo", "", "dev"},
		{"PHP", "php", "composer.lock", composerLock, "mongodb/mongodb", "1.17.0", "prod"},
		{"Symfony", "php", "composer.lock", composerLock, "doctrine/mongodb-odm-bundle", "5.0.0", "prod"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeDriverFixture(t, dir, tc.filename, tc.contents)
			if tc.ecosystem == "npm" || tc.ecosystem == "pnpm" {
				writeDriverFixture(t, dir, "package.json", "{}")
			}
			// A Yarn project is read with its saved declarations: the wrapper is a development root.
			declarations, err := yarnlock.Declarations{RegistryPublic: true,
				Members: []yarnlock.Member{{Dir: ".", Development: map[string]string{"wrapper": "1.0.0"}}}}.Encode()
			if err != nil {
				t.Fatal(err)
			}
			yarn := map[string][]byte{".": declarations}
			rows, _ := Inventory(dir, []model.Project{{
				Dir: ".", Ecosystem: tc.ecosystem, Status: "failed", Reason: "tool unavailable", Workspaces: []string{"."},
			}}, yarn)
			i := slices.IndexFunc(rows, func(row model.PlatformDriver) bool { return row.Package == tc.packageName })
			if i < 0 {
				t.Fatalf("driver %q absent from %v", tc.packageName, rows)
			}
			d := rows[i]
			if d.Version != tc.version || d.Scope != tc.scope || d.Input != tc.filename || d.Product != "mongodb" {
				t.Fatalf("driver evidence = %+v, want %s %s from %s", d, tc.version, tc.scope, tc.filename)
			}
			if tc.version == "" && d.Reason == "" {
				t.Fatal("unknown pin without coverage reason")
			}
			if tc.name == "PHP" &&
				(d.RuntimeConstraint != "^8.1" || d.ExtensionConstraint != "^1.17" ||
					d.RuntimeOverride != "8.1.0" || d.ExtensionOverride != "1.17.0" || d.RuntimeVersion != "") {
				t.Fatalf("Composer requirements or overrides lost or mistaken for a runtime: %+v", d)
			}
			if tc.name == "Symfony" && d.Role != "wrapper" {
				t.Fatalf("Symfony wrapper classified as a concrete native driver: %+v", d)
			}
		})
	}
}

func TestDriverInventoryPreservesMarkerAlternatives(t *testing.T) {
	dir := t.TempDir()
	writeDriverFixture(t, dir, "poetry.lock", `
[[package]]
name = "pymongo"
version = "4.6.3"
groups = ["main", "test"]
markers = { main = "python_version >= '3.10'", test = "python_version < '3.10'" }
[[package]]
name = "pymongo"
version = "4.7.0"
groups = ["main"]
markers = "sys_platform == 'darwin'"
`)
	rows, limits := Inventory(dir, []model.Project{{Dir: ".", Ecosystem: "python"}}, nil)
	if len(limits) != 0 || len(rows) != 3 || rows[0].Marker == rows[1].Marker || rows[0].Scope == rows[1].Scope {
		t.Fatalf("multiple lock marker alternatives collapsed: %+v, %v", rows, limits)
	}
}

// A driver line without an exact pin stays visible next to the checked pins.
func TestDriverInventoryKeepsSkippedRequirement(t *testing.T) {
	dir := t.TempDir()
	writeDriverFixture(t, dir, "requirements.txt", "flask==2.2.5\npymongo>=4.6.3\n")
	rows, limits := Inventory(dir, []model.Project{{Dir: ".", Ecosystem: "python"}}, nil)
	if len(rows) != 1 || rows[0].Version != "" || rows[0].Reason != "requirements_not_fully_pinned" || len(limits) != 1 {
		t.Fatalf("skipped driver requirement: %+v, %v", rows, limits)
	}
	// A constraint alone installs no driver.
	writeDriverFixture(t, dir, "constraints.txt", "pymongo<5\n")
	writeDriverFixture(t, dir, "requirements.txt", "flask==2.2.5\n-c constraints.txt\n")
	if rows, _ := Inventory(dir, []model.Project{{Dir: ".", Ecosystem: "python"}}, nil); len(rows) != 0 {
		t.Fatalf("constraint listed as a driver: %+v", rows)
	}
}

func TestDriverInventoryOmitsUnverifiedMarkerLiteral(t *testing.T) {
	dir := t.TempDir()
	writeDriverFixture(t, dir, "requirements.txt", "pymongo==4.6.3; sys_platform == 'private-config-value'\n")
	rows, _ := Inventory(dir, []model.Project{{Dir: ".", Ecosystem: "python"}}, nil)
	if len(rows) != 1 || !strings.HasPrefix(rows[0].Marker, "marker-sha256-") ||
		strings.Contains(rows[0].Marker, "private-config-value") {
		t.Fatalf("unexpected requirement marker projection: %+v", rows)
	}
	for _, marker := range []string{"python_version == private-config-value", "python_version == 'private-config-value"} {
		if got := safeDriverMarker(marker); !strings.HasPrefix(got, "marker-sha256-") {
			t.Fatalf("unexpected unverified marker projection: %q", got)
		}
	}
}

func TestDriverInventoryRejectsChangedLock(t *testing.T) {
	dir := t.TempDir()
	writeDriverFixture(t, dir, "package-lock.json", `{"lockfileVersion":3,"packages":{"":{"dependencies":{"mongodb":"1.0.0"}},"node_modules/mongodb":{"version":"1.0.0"}}}`)
	project := model.Project{Dir: ".", Ecosystem: "npm"}
	if rows, _ := Inventory(dir, []model.Project{project}, nil); len(rows) != 1 {
		t.Fatalf("expected a locked driver fixture: %+v", rows)
	}
	project.Lockfile = &model.File{Path: "package-lock.json", SHA256: strings.Repeat("0", 64)}
	if rows, limits := Inventory(dir, []model.Project{project}, nil); len(rows) != 0 || len(limits) != 1 {
		t.Fatalf("changed lock yielded driver evidence: %+v, %v", rows, limits)
	}
}

func TestDriverInventoryRejectsSymlinkedInputs(t *testing.T) {
	dir := t.TempDir()
	writeDriverFixture(t, dir, "private/source.txt", "pymongo==4.6.3\n")
	if err := os.Symlink("private/source.txt", filepath.Join(dir, "requirements.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("private", filepath.Join(dir, "alias")); err != nil {
		t.Fatal(err)
	}
	rows, limits := Inventory(dir, []model.Project{
		{Dir: ".", Ecosystem: "python"},
		{Dir: "alias", Ecosystem: "python", PythonInputs: []model.PythonInput{{Source: "source.txt"}}},
		{Dir: "../elsewhere", Ecosystem: "python", PythonInputs: []model.PythonInput{{Source: "requirements.txt"}}},
	}, nil)
	if len(rows) != 0 || len(limits) == 0 || strings.Contains(strings.Join(limits, " "), "elsewhere") {
		t.Fatalf("unsafe inventory: %+v, %v", rows, limits)
	}
}

func writeDriverFixture(t *testing.T, dir, name, content string) {
	t.Helper()
	file := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
