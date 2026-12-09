package cli

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// A pnpm override Audit does not model pins the package its key names, as an npm one does: its
// copies are held, the rest of the project is assessed. Any key shape pnpm does not define
// still holds the project.
func TestPNPMOverridesHoldOnlyThePackagesTheyPin(t *testing.T) {
	for _, tc := range []struct {
		name, workspace, lock string
		package_json          string
		names                 []string
		reasons               []string
	}{
		{name: "parent edge", workspace: "overrides:\n  parent>child: 1.0.0\n  '@scope/pkg@^2': 2.1.0\n  plain: ^3\n", names: []string{"@scope/pkg", "child", "plain"}},
		{name: "lock", lock: "overrides:\n  a@1>b@2: 3.0.0\n", names: []string{"b"}},
		{name: "manifest", package_json: `{"pnpm":{"overrides":{"x>y":"1.0.0"}}}`, names: []string{"y"}},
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
			var declarations copyDeclarations
			declarations.readPNPMOverrides(root, model.Project{Dir: ".", Ecosystem: "pnpm"}, []byte(tc.lock))
			if !slices.Equal(declarations.UncapturedOverrides, tc.names) || !slices.Equal(declarations.Reasons, tc.reasons) {
				t.Fatalf("names %v reasons %v, want %v %v", declarations.UncapturedOverrides, declarations.Reasons, tc.names, tc.reasons)
			}
		})
	}
}
