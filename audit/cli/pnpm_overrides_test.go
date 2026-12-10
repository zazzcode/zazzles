package cli

import (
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
	}{
		{name: "parent edge", workspace: "overrides:\n  parent>child: 1.0.0\n  '@scope/pkg@^2': 2.1.0\n  plain: ^3\n", names: []string{"@scope/pkg", "child"},
			plain: map[string]string{"plain": "^3"}},
		{name: "lock", lock: "overrides:\n  a@1>b@2: 3.0.0\n  plain: ~1.2.0\n", names: []string{"b"}, plain: map[string]string{"plain": "~1.2.0"}},
		{name: "manifest", package_json: `{"pnpm":{"overrides":{"x>y":"1.0.0","qs":"^6.16.0"}}}`, names: []string{"y"}, plain: map[string]string{"qs": "^6.16.0"}},
		{name: "same value in two files", workspace: "overrides:\n  qs: ^6.16.0\n", lock: "overrides:\n  qs: ^6.16.0\n", plain: map[string]string{"qs": "^6.16.0"}},
		{name: "two values", workspace: "overrides:\n  qs: ^6.16.0\n", lock: "overrides:\n  qs: ^6.15.0\n", names: []string{"qs"}},
		{name: "scoped key hides the plain one", workspace: "overrides:\n  qs: ^6.16.0\n  a>qs: 6.15.0\n", names: []string{"qs"}},
		{name: "not a version range", workspace: "overrides:\n  qs: '-'\n  zz: $zz\n", names: []string{"qs", "zz"}},
		{name: "none", workspace: "overrides: {}\n"},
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
				!maps.Equal(declarations.Overrides, tc.plain) {
				t.Fatalf("names %v reasons %v plain %v, want %v %v %v", declarations.UncapturedOverrides, declarations.Reasons,
					declarations.Overrides, tc.names, tc.reasons, tc.plain)
			}
		})
	}
}
