package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.test/resolver/inventory"
)

func TestSuppliedInventory(t *testing.T) {
	out := t.TempDir()
	var stdout bytes.Buffer
	if err := runSupplied(filepath.Join("..", "..", "cyclonedx", "testdata", "gradle.json"), out, &stdout); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"supplied inventory: gradle.json\n", "outcome: read, CycloneDX 1.6", "project: work unspecified",
		"components: 110, 0 merged into another one, 0 left out", "direct: 19\n  edges: 210", ". (): 110 packages"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("no %q in\n%s", want, stdout.String())
		}
	}
	data, err := os.ReadFile(filepath.Join(out, "1", "inventory.json"))
	if err != nil {
		t.Fatal(err)
	}
	if i, err := inventory.Decode(data); err != nil || i.Level != inventory.Built {
		t.Errorf("level %s, error %v", i.Level, err)
	}
	if data, err := os.ReadFile(filepath.Join(out, "1", "bom.cdx.json")); err != nil || bytes.Count(data, []byte(`"purl"`)) != 110 {
		t.Errorf("the scanner's input is wrong, error %v", err)
	}
}

func TestSuppliedInventoryRefused(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	file := filepath.Join(dir, "bom.json")
	if err := os.WriteFile(file, []byte("<bom/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	if err := runSupplied(file, out, &stdout); err != nil {
		t.Fatal(err)
	}
	if text := stdout.String(); !strings.Contains(text, "failed, no libraries: not JSON") || strings.Contains(text, dir) {
		t.Error(text)
	}
	if err := runSupplied(filepath.Join(dir, "none"), out, &stdout); err == nil {
		t.Error("a file that is not there was read")
	}
}
