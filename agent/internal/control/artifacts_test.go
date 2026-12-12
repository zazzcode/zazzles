package control

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestMissingAndChangedEvidence(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	trial := proposal("b").Plan.Trials[0]
	if err := checkTrial(dir, trial); err == nil {
		t.Fatal("unobserved trial")
	}
	keep := func(v any) string {
		id, err := Retain(dir, bytes.NewReader(wire(v)))
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	trial.Runtime = keep("runtime")
	trial.Resolver = keep("resolver")
	log := keep("successful resolution")
	record := map[string]any{"Base": trial.Base, "Commit": trial.Commit, "Runtime": trial.Runtime, "Version": trial.Version, "Resolver": trial.Resolver, "Option": trial.Option, "Outcome": "pass", "Log": log, "Exit": 1}
	trial.Evidence = keep(record)
	if checkTrial(dir, trial) == nil {
		t.Fatal("masked failure")
	}
	record["Exit"] = 0
	trial.Evidence = keep(record)
	if err := checkTrial(dir, trial); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, log), []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if checkTrial(dir, trial) == nil {
		t.Fatal("changed log")
	}
}
