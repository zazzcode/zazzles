package langpy

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

func TestObservedPythonPackageDirectory(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "sub")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	const pin = "PyYAML==6.0.1\n"
	for name, data := range map[string]string{"requirements.txt": pin, "notes.txt": "only a directory child"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(cwd, dir)
	if err != nil {
		t.Fatal(err)
	}
	inputs := analysis.NewInputRecorder(root)
	if version, found := pythonPackageVersion(rel, inputs); !found || version != "6.0.1" {
		t.Fatalf("package version = %q, found = %v", version, found)
	}
	snapshot := inputs.Snapshot()
	if len(snapshot.Inputs) != 2 {
		t.Fatalf("input observations = %d, want directory and consumed manifest", len(snapshot.Inputs))
	}
	list, read := snapshot.Inputs[0], snapshot.Inputs[1]
	children := []analysis.InputDirectoryEntry{{Name: "notes.txt", Type: "file"}, {Name: "requirements.txt", Type: "file"}}
	if list.Path != "sub" || !slices.Equal(list.Children, children) {
		t.Fatal("directory membership did not preserve the observed names and kinds")
	}
	if read.Path != "sub/requirements.txt" || !slices.Contains(read.Roles, "package_manifest") ||
		read.State != "read" || read.SHA256 == nil || *read.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(pin))) {
		t.Fatal("consumed manifest did not retain its exact digest and role")
	}
}

func TestObservedPythonPackageDirectoryAliasKeepsEvidence(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "real", "sub")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real", filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	const pin = "PyYAML==6.0.1\n"
	if err := os.WriteFile(filepath.Join(dir, "requirements.txt"), []byte(pin), 0600); err != nil {
		t.Fatal(err)
	}
	inputs := analysis.NewInputRecorder(root)
	if version, found := pythonPackageVersion(filepath.Join(root, "alias", "sub"), inputs); !found || version != "6.0.1" {
		t.Fatal("directory alias lost its existing package resolution")
	}
	snapshot := inputs.Snapshot()
	if len(snapshot.Inputs) != 2 || !slices.Contains(snapshot.Limits, "input_path_alias_unverified") {
		t.Fatal("directory alias lost its listing, read or qualification limit")
	}
	if snapshot.Inputs[0].Path != "alias/sub" || snapshot.Inputs[1].Path != "alias/sub/requirements.txt" ||
		snapshot.Inputs[1].SHA256 == nil || *snapshot.Inputs[1].SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(pin))) {
		t.Fatal("directory alias lost its logical paths or consumed digest")
	}
}

func TestObservedPythonRegistrationCut(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"first.py", "second.py"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("from flask import Flask\napp = Flask(__name__)\n@app.get('/')\ndef index():\n    return 'ok'\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	inputs := analysis.NewInputRecorder(root)
	result, err := walk.Walk(root, walk.Options{Inputs: inputs})
	if err != nil {
		t.Fatal(err)
	}
	inv := parse.WalkInventory(result)
	inv.Inputs = inputs
	if _, err := Run(inv, "first.py", nil); err != nil {
		t.Fatal(err)
	}
	snapshot := inputs.Snapshot()
	if !slices.ContainsFunc(snapshot.Exclusions, func(c analysis.InputExclusion) bool {
		return c.Stage == "registration" && c.Path != nil && *c.Path == "second.py" && c.Reason == "entry_not_selected"
	}) {
		t.Error("observed second registration path lacks a cut")
	}
	if !slices.ContainsFunc(snapshot.Inputs, func(o analysis.InputObservation) bool {
		return o.Path == "second.py" && o.State == "read" && o.SHA256 != nil
	}) {
		t.Fatal("existing source read was discarded")
	}
}
