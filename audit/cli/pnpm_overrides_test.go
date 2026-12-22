package cli

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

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
