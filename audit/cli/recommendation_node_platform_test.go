package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadNodeTargetBindsEnginesFloor(t *testing.T) {
	for _, tc := range []struct {
		name, nvmrc, engines string
		single               bool
		want                 string
	}{
		{"engines floor in a workspace project", "", ">=24.0.0", false, "24.0.0"},
		{"caret floor", "", "^22.11.0", true, "22.11.0"},
		{"exact pin wins", "22.12.0", ">=20", true, "22.12.0"},
		{"no lower bound", "", "*", true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"engines":{"node":"`+tc.engines+`"}}`), 0o600); err != nil {
				t.Fatal(err)
			}
			if tc.nvmrc != "" {
				if err := os.WriteFile(filepath.Join(dir, ".nvmrc"), []byte(tc.nvmrc+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			var d copyDeclarations
			d.readNodeTarget(root, ".", tc.single)
			if got := d.Environment["node"]; got != tc.want {
				t.Fatalf("node bound to %q, want %q", got, tc.want)
			}
		})
	}
}
