package langphp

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

func TestObservedPHPAuxiliaryInputs(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"composer.json":        `{"require":{"symfony/framework-bundle":"1.2.3"}}`,
		"config/services.yaml": "parameters: {}\n",
		"templates/view.twig":  "<p>fixture</p>",
		"vendor/data.txt":      "legacy branch consumes this",
		".git/sentinel.txt":    "excluded bytes must remain unread",
	}
	for name, body := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	inputs := analysis.NewInputRecorder(root)
	inputs.ObserveFailure("vendor", "walk", "excluded", "skipped_directory")
	inputs.ObserveFailure(".git", "walk", "excluded", "skipped_directory")
	s := &phpSet{root: root, acquisition: inputs}
	s.loadSymfonyProjects([]string{"composer.json", "config/services.yaml"})
	if len(s.symfony) != 1 || len(s.symfony[0].configs) != 1 {
		t.Fatal("fixture project and its configuration were not read")
	}
	s.twig = newTwigInventory([]string{"templates/view.twig"}, root, inputs)
	if _, ok := s.twig.text.Read("templates/view.twig"); !ok {
		t.Fatal("fixture template was not read")
	}
	if s.sqlFactHazard() {
		t.Fatal("fixture unexpectedly took the early conservative hazard branch")
	}
	snapshot := inputs.Snapshot()
	if !slices.Contains(snapshot.Limits, "directory_inventory_unrecorded") {
		t.Fatal("walk membership cut was not recorded")
	}
	wanted := map[string]string{"composer.json": "project_manifest", "config/services.yaml": "configuration",
		"templates/view.twig": "template", "vendor/data.txt": "php_sql_hazard"}
	for _, event := range snapshot.Inputs {
		if event.Path == ".git/sentinel.txt" {
			t.Fatal("unread exclusion was recorded as consumed")
		}
		role, want := wanted[event.Path]
		if !want || event.State != "read" {
			continue
		}
		if !slices.Contains(event.Roles, role) || event.SHA256 == nil ||
			*event.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(files[event.Path]))) {
			t.Fatalf("wrong roles or bytes on %q", event.Path)
		}
		delete(wanted, event.Path)
	}
	if len(wanted) != 0 {
		t.Fatalf("%d expected reads absent", len(wanted))
	}
}

func TestObservedPHPRegistrationCut(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"first.php", "second.php"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("<?php echo 'ok';"), 0600); err != nil {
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
	if _, err := Run(inv, "first.php", nil); err != nil {
		t.Fatal(err)
	}
	snapshot := inputs.Snapshot()
	if !slices.ContainsFunc(snapshot.Exclusions, func(c analysis.InputExclusion) bool {
		return c.Stage == "registration" && c.Path != nil && *c.Path == "second.php" && c.Reason == "entry_not_selected"
	}) {
		t.Error("observed second registration path lacks a cut")
	}
	if !slices.ContainsFunc(snapshot.Inputs, func(o analysis.InputObservation) bool {
		return o.Path == "second.php" && o.State == "read" && o.SHA256 != nil
	}) {
		t.Fatal("existing source read was discarded")
	}
}

func TestObservedPHPDirectoryTypeDoesNotMislabelDrift(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "bin")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	inputs := analysis.NewInputRecorder(root)
	if _, err := walk.Walk(root, walk.Options{Inputs: inputs}); err != nil {
		t.Fatal(err)
	}
	s := &phpSet{root: root, acquisition: inputs}
	if !s.isDir("bin") {
		t.Fatal("directory type check failed")
	}
	first := inputs.Snapshot()
	if !slices.Contains(first.Limits, "input_partial") || slices.Contains(first.Limits, "input_changed") {
		t.Error("compatible directory type-only observation lost its partial limit or falsely reported drift")
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir, []byte("new file"), 0600); err != nil {
		t.Fatal(err)
	}
	if s.isDir("bin") || !slices.Contains(inputs.Snapshot().Limits, "input_changed") {
		t.Fatal("real directory-to-file change did not raise input drift")
	}
}

func TestObservedFirstMetadataChangeFlagsDrift(t *testing.T) {
	inputs := analysis.NewInputRecorder(t.TempDir())
	inputs.ObserveFailure("bin", "directory", "changed", "directory_changed")
	if !slices.Contains(inputs.Snapshot().Limits, "input_changed") {
		t.Fatal("first observed change must also produce the aggregate input drift limit")
	}
}
