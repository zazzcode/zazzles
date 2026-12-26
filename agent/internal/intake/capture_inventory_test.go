package intake

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCopierTakesInventory: intake copies the inventory of a Maven project with the other raw files.
// The manifest paths inside the inventory name files of the target, so none of them is copied.
func TestCopierTakesInventory(t *testing.T) {
	const inventory = "raw/projects/1/inventory.json"
	bundle := filepath.Join("..", "..", "..", "audit", "testdata", "maven", "inventory-bundle")
	root, err := os.OpenRoot(bundle)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	out := t.TempDir()
	run := fixtureFile(t, filepath.Join(bundle, filepath.FromSlash(manifestPath)))
	report := fixtureFile(t, filepath.Join(bundle, findingsPath))
	if err := copyEvidence(root, out, run, report); err != nil {
		t.Fatal(err)
	}
	want := digest(fixtureFile(t, filepath.Join(bundle, filepath.FromSlash(inventory))))
	if got := digest(fixtureFile(t, filepath.Join(out, filepath.FromSlash(inventory)))); got != want {
		t.Errorf("the copied inventory has the digest %s, want %s", got, want)
	}
	for _, name := range []string{"pom.xml", "app", "lib"} {
		if _, err := os.Lstat(filepath.Join(out, name)); !os.IsNotExist(err) {
			t.Errorf("%s was taken for a file of the run: %v", name, err)
		}
	}
}
