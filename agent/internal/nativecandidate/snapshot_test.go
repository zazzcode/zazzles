package nativecandidate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCandidateIsolation(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input")
	if err := os.Mkdir(input, 0700); err != nil {
		t.Fatal(err)
	}
	original := []byte("{\"packages\":{}}")
	if err := os.WriteFile(filepath.Join(input, "package-lock.json"), original, 0600); err != nil {
		t.Fatal(err)
	}
	inventory := []Input{{"package-lock.json", "lock", digest(original)}}
	dest := filepath.Join(dir, "trial")
	if err := sealSnapshot(input, dest, inventory, 1<<20); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "package-lock.json"), []byte("trial"), 0600); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(input, "package-lock.json"))
	if err != nil || string(data) != string(original) {
		t.Fatal("trial changed baseline")
	}
	if err := os.Symlink(input, filepath.Join(dir, "linked")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".", filepath.Join(input, "alias")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, source, destination string
		inputs                    []Input
	}{
		{"linked root", filepath.Join(dir, "linked"), filepath.Join(dir, "bad1"), inventory},
		{"linked parent", input, filepath.Join(dir, "bad2"), []Input{{"alias/package-lock.json", "lock", digest(original)}}},
		{"overlap", input, filepath.Join(input, "bad3"), inventory},
		{"stale preimage", input, filepath.Join(dir, "bad4"), []Input{{"package-lock.json", "lock", digest(nil)}}},
		{"existing destination", input, dest, inventory},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := sealSnapshot(tc.source, tc.destination, tc.inputs, 1<<20); err == nil {
				t.Fatal("accepted unsafe snapshot")
			}
		})
	}
}
