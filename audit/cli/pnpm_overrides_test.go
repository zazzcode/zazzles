package cli

import (
	"encoding/json"
	"html"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// A plain pnpm `name: range` override is the selector for its package, as an npm one is. Any
// other key pins the package it names: its copies are held and the rest of the project is assessed. Any key shape pnpm does not define
// still holds the project.
func TestPNPMOverridesHoldOnlyThePackagesTheyPin(t *testing.T) {
	for _, tc := range []struct {
		name, workspace, lock string
		package_json          string
		names                 []string
		plain                 map[string]string
		reasons               []string
		// match: the workspace file's overrides are the lock's (none when the file is absent).
		match bool
	}{
		{name: "parent edge", workspace: "overrides:\n  parent>child: 1.0.0\n  '@scope/pkg@^2': 2.1.0\n  plain: ^3\n", names: []string{"@scope/pkg", "child"},
			plain: map[string]string{"plain": "^3"}},
		{name: "range keys", workspace: "overrides:\n  zz-a@>=1.0.0 <1.6.0: '>=1.6.0'\n  '@zz-scope/a@>1 <2 || >3': 3.1.0\n  zz-p@>=1 <2>zz-q@>=1.0.0 <1.6.0: 1.6.0\n  plain: ^3\n",
			names: []string{"@zz-scope/a", "zz-a", "zz-q"}, plain: map[string]string{"plain": "^3"}},
		{name: "lock", lock: "overrides:\n  a@1>b@2: 3.0.0\n  plain: ~1.2.0\n", names: []string{"b"}, plain: map[string]string{"plain": "~1.2.0"}},
		{name: "manifest", package_json: `{"pnpm":{"overrides":{"x>y":"1.0.0","qs":"^6.16.0"}}}`, names: []string{"y"}, plain: map[string]string{"qs": "^6.16.0"},
			match: true},
		{name: "same value in two files", workspace: "overrides:\n  qs: ^6.16.0\n", lock: "overrides:\n  qs: ^6.16.0\n", plain: map[string]string{"qs": "^6.16.0"},
			match: true},
		{name: "same map in another order", workspace: "# kept\noverrides:\n  zz: 1.0.0\n  '@zz-scope/pkg': ^2.0.0\n",
			lock: "overrides:\n  '@zz-scope/pkg': ^2.0.0\n  zz: 1.0.0\n", plain: map[string]string{"zz": "1.0.0", "@zz-scope/pkg": "^2.0.0"}, match: true},
		{name: "a file entry the lock does not record yet", workspace: "overrides:\n  qs: ^6.16.0\n  zz: 1.0.0\n", lock: "overrides:\n  qs: ^6.16.0\n",
			plain: map[string]string{"qs": "^6.16.0", "zz": "1.0.0"}},
		{name: "a reference the lock records as a version", workspace: "overrides:\n  zz-child: $zz-child\n", lock: "overrides:\n  zz-child: 1.0.0\n",
			names: []string{"zz-child"}},
		{name: "two values", workspace: "overrides:\n  qs: ^6.16.0\n", lock: "overrides:\n  qs: ^6.15.0\n", names: []string{"qs"}},
		{name: "scoped key hides the plain one", workspace: "overrides:\n  qs: ^6.16.0\n  a>qs: 6.15.0\n", names: []string{"qs"}},
		{name: "not a version range", workspace: "overrides:\n  qs: '-'\n  zz: $zz\n", names: []string{"qs", "zz"}},
		{name: "text after an alternative that matches", workspace: "overrides:\n  qs: '* || zz;zz'\n", names: []string{"qs"}},
		{name: "none", workspace: "overrides: {}\n", match: true},
		{name: "no file and no overrides", match: true},
		{name: "unknown shape", workspace: "overrides:\n  'not a package': 1.0.0\n", reasons: []string{"overrides_incompletely_captured"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			manifest := tc.package_json
			if manifest == "" {
				manifest = "{}"
			}
			for name, data := range map[string]string{"package.json": manifest, "pnpm-workspace.yaml": tc.workspace} {
				if data != "" {
					if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
						t.Fatal(err)
					}
				}
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			lock := tc.lock
			if lock == "" {
				lock = "lockfileVersion: '9.0'\n"
			}
			var declarations copyDeclarations
			declarations.readPNPMOverrides(root, model.Project{Dir: ".", Ecosystem: "pnpm"}, []byte(lock))
			if !slices.Equal(declarations.UncapturedOverrides, tc.names) || !slices.Equal(declarations.Reasons, tc.reasons) ||
				!maps.Equal(declarations.Overrides, tc.plain) || declarations.PNPMWorkspaceOverridesMatchLock != tc.match {
				t.Fatalf("names %v reasons %v plain %v match %v, want %v %v %v %v", declarations.UncapturedOverrides, declarations.Reasons,
					declarations.Overrides, declarations.PNPMWorkspaceOverridesMatchLock, tc.names, tc.reasons, tc.plain, tc.match)
			}
		})
	}
}

// The digest's pnpm override command rewrites pnpm-workspace.yaml's whole overrides map from the
// lock's, so the digest input carries the lock's overrides only when the capture found the file's
// map equal to them; otherwise the command is refused (template_unverified).
func TestPNPMDigestOverridesNeedTheWorkspaceFileToMatchTheLock(t *testing.T) {
	lock := []byte("lockfileVersion: '9.0'\n\noverrides:\n  zz-child: 1.0.0\n")
	project := model.Project{Dir: ".", Ecosystem: "pnpm"}
	for _, tc := range []struct {
		name         string
		declarations *copyDeclarations
		want         map[string]string
	}{
		{"the file matches the lock", &copyDeclarations{PNPMOverridesChecked: true, PNPMWorkspaceOverridesMatchLock: true}, map[string]string{"zz-child": "1.0.0"}},
		{"the file differs from the lock", &copyDeclarations{PNPMOverridesChecked: true}, nil},
		{"no saved declarations", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := bundle{Raw: map[string][]byte{}, Manifest: manifest{Projects: []projectRun{{Project: project}}}}
			b.Manifest.Projects[0].Lock = b.addRaw(0, "pnpm-lock.yaml", "lock", lock)
			if tc.declarations != nil {
				data, err := json.Marshal(tc.declarations)
				if err != nil {
					t.Fatal(err)
				}
				b.Manifest.Projects[0].CopyDeclarations = b.addRaw(0, copySource, copyRole, data)
			}
			if got := b.pnpmOverrides(0, project); !maps.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
				t.Fatalf("digest overrides %v, want %v", got, tc.want)
			}
		})
	}
}

// TestHostileOverridesReachNoCommand follows an existing overrides map from a saved capture
// through the builder to digest.md and report.html. A plain map is in the printed command, which
// equals the record. A map with shell text after a range alternative that matches, read by the
// capture itself and equal in the file and the lock, gives no override command anywhere.
func TestHostileOverridesReachNoCommand(t *testing.T) {
	parallel(t)
	fakeTools(t, "pnpm")
	dir := t.TempDir()
	target, saved := filepath.Join(dir, "target"), filepath.Join(dir, "saved")
	manifestText, _ := nodeRecommendationLock(false)
	plain := "overrides:\n  zz-kept: '>=1.0.0 <2 || ^3.1.0'\n"
	put(t, filepath.Join(target, "package.json"), []byte(manifestText))
	put(t, filepath.Join(target, "index.js"), []byte("require('"+recommendationParent+"');\nrequire('"+recommendationDirect+"');\n"))
	put(t, filepath.Join(target, "pnpm-workspace.yaml"), []byte("minimumReleaseAge: 0\n"+plain))
	put(t, filepath.Join(target, "pnpm-lock.yaml"), []byte(pnpmRecommendationLock(false)+plain))
	for _, name := range []string{"all.json", "prod.json"} {
		put(t, filepath.Join(target, name), []byte(nodeRecommendationNative(true)))
	}
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	// The parent has no later release, so its pinned children need an override.
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		if strings.TrimPrefix(req.URL.Path, "/") != recommendationParent {
			return npmRecommendationResponse(req)
		}
		data, _ := json.Marshal(map[string]any{"name": recommendationParent, "versions": map[string]any{"1.0.0": map[string]any{
			"name": recommendationParent, "version": "1.0.0", "dependencies": map[string]string{recommendationChild: "1.0.0", recommendationSecond: "1.0.0"},
			"dist": map[string]string{"tarball": "https://registry.npmjs.org/" + recommendationParent + "/-/" + recommendationParent + "-1.0.0.tgz"}}}})
		return releaseReply(data)
	})
	recommendationRun(t, env, target, saved)

	const set = "set:.:override"
	printed := func(out string) (depdigest.Record, string, string) {
		for _, r := range digestRecords(t, out) {
			if r.ID == set {
				return r, string(get(t, filepath.Join(out, digestName))), html.UnescapeString(string(get(t, filepath.Join(out, "report.html"))))
			}
		}
		t.Fatalf("no override set: %s", get(t, filepath.Join(out, digestName)))
		return depdigest.Record{}, "", ""
	}
	record, md, page := printed(saved)
	if len(record.Action.Commands) != 2 || !strings.Contains(record.Action.Commands[0], `"zz-kept":">=1.0.0 <2 || ^3.1.0"`) {
		t.Fatalf("plain overrides: %+v", record.Action)
	}
	for _, command := range record.Action.Commands {
		if !strings.Contains(md, "`"+command+"`") || !strings.Contains(page, "<code>"+command+"</code>") || !strings.Contains(page, "<pre>"+command+"</pre>") {
			t.Errorf("%q is not printed as recorded", command)
		}
	}

	env.packageTransport, env.advisoryTransport = failingTransport(t), failingTransport(t)
	for name, entry := range map[string]string{
		"value":           "zz-kept: '* || `; zz-run; `'",
		"name@range key":  "'zz-kept@* || `; zz-run; `': 1.0.0",
		"name@>range key": "'zz-kept@>=1.0.0 <1.6.0 || `; zz-run; `': 1.0.0",
		"parent's range":  "'zz-parent@>=1.0.0 `; zz-run; `>@zz-scope/kept@>=1.0.0 <1.6.0': 1.0.0",
		"child's range":   "'zz-parent@>=1.0.0 <2>@zz-scope/kept@>=1.0.0 `; zz-run; `': 1.0.0",
		"two-line key":    "? 'zz-kept@>=1.0.0 <1.6.0 || `; zz-run; `'\n  : 1.0.0",
		"two-line value":  "? zz-kept@>=1.0.0 <1.6.0\n  : '* || `; zz-run; `'",
	} {
		t.Run(name, func(t *testing.T) {
			hostile, tree := filepath.Join(t.TempDir(), "hostile"), t.TempDir()
			copyTree(t, saved, hostile)
			lock := []byte(pnpmRecommendationLock(false) + "overrides:\n  " + entry + "\n")
			put(t, filepath.Join(tree, "package.json"), []byte(manifestText))
			put(t, filepath.Join(tree, "pnpm-workspace.yaml"), []byte("overrides:\n  "+entry+"\n"))
			root, err := os.OpenRoot(tree)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			m := runManifest(t, hostile)
			p := m.Projects[0]
			declarations, valid := loadCopyDeclarations(get(t, filepath.Join(hostile, p.CopyDeclarations.Path)))
			if !valid {
				t.Fatal("saved declarations do not load")
			}
			// Keep the capture's project-wide reasons out, so the plan still has its override rows.
			var read copyDeclarations
			read.readPNPMOverrides(root, p.Project, lock)
			if !read.PNPMWorkspaceOverridesMatchLock {
				t.Fatal("the capture did not find the two maps equal")
			}
			declarations.PNPMWorkspaceOverridesMatchLock, declarations.Overrides, declarations.UncapturedOverrides = true, read.Overrides, read.UncapturedOverrides
			data, err := json.Marshal(declarations)
			if err != nil {
				t.Fatal(err)
			}
			// Each file's digest is in the files after it.
			replaced := []string{}
			for _, file := range []struct {
				path string
				data []byte
			}{{p.CopyDeclarations.Path, data}, {p.Lock.Path, lock}, {companionName, nil}, {"findings.json", nil}, {"raw/run.json", nil}} {
				path := filepath.Join(hostile, file.path)
				before := get(t, path)
				if file.data == nil {
					file.data = []byte(strings.NewReplacer(replaced...).Replace(string(before)))
				}
				put(t, path, file.data)
				replaced = append(replaced, digest(before), digest(file.data))
			}
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 0, env, "ingest", "--raw", hostile, "--out", out)
			record, md, page := printed(out)
			if len(record.Action.Commands) != 0 || record.Action.CommandReason != "template_unverified" {
				t.Errorf("hostile overrides gave the command %q, reason %q", record.Action.Commands, record.Action.CommandReason)
			}
			for file, text := range map[string]string{"digest.md": md, "report.html": page} {
				if strings.Contains(text, "pnpm config set") || strings.Contains(text, "zz-run") {
					t.Errorf("%s prints the override command", file)
				}
			}
		})
	}
}
