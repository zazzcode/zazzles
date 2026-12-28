package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.test/resolver/inventory"
	"example.test/resolver/maven"
)

// The probe with its saved documents, and a second project whose module is in a directory that the
// walk passes over.
func TestRun(t *testing.T) {
	probe := filepath.Join("..", "..", "maven", "testdata", "probe")
	saved, err := os.Open(filepath.Join(probe, "documents.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer saved.Close()
	registry, err := maven.ReadSavedRegistry(saved)
	if err != nil {
		t.Fatal(err)
	}
	dir, out := t.TempDir(), t.TempDir()
	if err := os.CopyFS(filepath.Join(dir, "probe"), os.DirFS(filepath.Join(probe, "project"))); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{
		"z/pom.xml":           `<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>z</artifactId><version>1</version><packaging>pom</packaging><modules><module>build/gen</module></modules></project>`,
		"z/build/gen/pom.xml": `<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>gen</artifactId><version>1</version></project>`,
		"z/build/pom.xml":     `<project><modelVersion>4.0.0</modelVersion><groupId>g</groupId><artifactId>skipped</artifactId><version>1</version></project>`,
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout bytes.Buffer
	if err := run(context.Background(), dir, out, registry, &stdout); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"project 1: probe/pom.xml\n  outcome: resolved\n  documents read: 83 new", "app (probe/app/pom.xml): 30 packages",
		"limits: 5 kinds", "project 2: z/pom.xml", "build/gen (z/build/gen/pom.xml): 0 packages"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("no %q in\n%s", want, stdout.String())
		}
	}
	data, err := os.ReadFile(filepath.Join(out, "1", "inventory.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := inventory.Decode(data); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(out, "2", "bom.cdx.json")); err != nil {
		t.Error(err)
	}
	if err := run(context.Background(), dir, filepath.Join(dir, "out"), registry, &stdout); err == nil {
		t.Error("the output went into the project")
	}
}
