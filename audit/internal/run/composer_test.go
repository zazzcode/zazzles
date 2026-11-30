package run

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestDetectComposer(t *testing.T) {
	target := t.TempDir()
	fixtures := "../../testdata/composer"
	for _, p := range []struct{ dir, src, file string }{
		{"vulnerabilities/api", "dvwa/vulnerabilities/api", "composer.json"},
		{"vulnerabilities/api", "dvwa/vulnerabilities/api", "composer.lock"},
		{"drupal", "vuln-drupal", "composer.json"},
		{"vendor/hidden", "vuln-symfony", "composer.lock"},
		{".git/hidden", "vuln-symfony", "composer.lock"},
	} {
		dir := filepath.Join(target, p.dir)
		data, err := os.ReadFile(filepath.Join(fixtures, p.src, p.file))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p.file), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	d := Detect(target, "")
	if len(d.Projects) != 2 {
		t.Fatalf("projects: %+v", d.Projects)
	}
	noLock, nested := d.Projects[0], d.Projects[1]
	if noLock.Dir != "drupal" || noLock.Status != "no_lockfile" || noLock.Tool.Name != Composer ||
		nested.Dir != "vulnerabilities/api" || nested.Ecosystem != "php" || nested.Status != "" ||
		nested.Tool.Name != Composer || nested.Lockfile == nil || nested.Lockfile.Path != "vulnerabilities/api/composer.lock" {
		t.Fatalf("projects: %+v", d.Projects)
	}
	s, err := SnapshotComposer(target, nested.Dir)
	if err != nil {
		t.Fatal(err)
	}
	lock, err := os.ReadFile(filepath.Join(fixtures, "dvwa/vulnerabilities/api/composer.lock"))
	if err != nil || !bytes.Equal(s.Lock(), lock) {
		t.Fatal("nested snapshot changed lockfile bytes")
	}
}

func TestComposerSnapshotRejectsEscapes(t *testing.T) {
	target, outside := t.TempDir(), t.TempDir()
	data := []byte(`{"packages":[],"packages-dev":[]}`)
	if err := os.WriteFile(filepath.Join(target, "composer.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "composer.lock"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "composer.lock"), filepath.Join(target, "composer.lock")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(target, "escape")); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{".", "escape"} {
		if _, err := SnapshotComposer(target, dir); err == nil {
			t.Fatalf("accepted symlink at %s", dir)
		}
	}
}
