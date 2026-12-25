package pipeline

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func TestRecordedRunnerNames(t *testing.T) {
	mixed := writeFixture(t, map[string]string{
		"main.js":    "const x = 1;",
		"typed.ts":   "const x: number = 1;",
		"main.py":    "x = 1",
		"index.php":  "<?php $x = 1;",
		"view.PHTML": "<?php $x = 1;",
		"Main.java":  "class Main {}",
		"main.go":    "package fixture",
	})
	php := writeFixture(t, map[string]string{"index.php": "<?php $x = 1;"})
	for _, tc := range []struct {
		name, root, entry string
		slots             []int
		names             []string
		wantError         string
	}{
		{"javascript", mixed, "main.js", []int{javascriptRunner}, []string{"javascript"}, ""},
		{"typescript", mixed, "typed.ts", []int{javascriptRunner}, []string{"javascript"}, ""},
		{"python", mixed, "main.py", []int{pythonRunner}, []string{"python"}, ""},
		{"php", mixed, "index.php", []int{phpRunner}, []string{"php"}, ""},
		{"phtml", mixed, "view.PHTML", []int{phpRunner}, []string{"php"}, ""},
		{"mixed", mixed, "", []int{javascriptRunner, pythonRunner, phpRunner, javaRunner}, []string{"java", "javascript", "php", "python"}, ""},
		{"php only", php, "", []int{javascriptRunner, phpRunner}, []string{"javascript", "php"}, ""},
		{"java", mixed, "Main.java", []int{javaRunner}, []string{"java"}, ""},
		{"go fallback", mixed, "main.go", []int{javascriptRunner}, []string{"javascript"},
			"entry must be a selected JS/TS file relative to target root: main.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inputs := analysis.NewInputRecorder(tc.root)
			st := productionStages()
			walk := st.walkObserved
			walks := 0
			st.walkObserved = func(root string, recorder *analysis.InputRecorder) (parse.Inventory, error) {
				walks++
				return walk(root, recorder)
			}
			var called []int
			for slot, run := range st.runners {
				st.runners[slot] = func(inv parse.Inventory, entry string, checks []analysis.Check, opts parse.Options) (*analysis.AnalysisReport, error) {
					called = append(called, slot)
					return run(inv, entry, checks, opts)
				}
			}
			// Serial execution exposes slot order. The recorder sorts names for the manifest.
			report, err := st.analyze(tc.root, tc.entry, nil, Options{Inputs: inputs, Workers: 1})
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || err.Error() != tc.wantError || report != nil {
				t.Fatalf("expected %q and no report, got %v (report present: %t)", tc.wantError, err, report != nil)
			}
			saved := inputs.Snapshot()
			if walks != 1 || !slices.Equal(called, tc.slots) || !slices.Equal(saved.Runners, tc.names) {
				t.Fatalf("observed walks %d, called slots %v, saved names %q, want 1, %v, %q", walks, called, saved.Runners, tc.slots, tc.names)
			}
			if tc.entry == "view.PHTML" {
				cuts := map[string]string{}
				for _, cut := range saved.Exclusions {
					if cut.Stage == "runner" && cut.Path != nil {
						cuts[*cut.Path] = cut.Reason
					}
				}
				want := map[string]string{
					"Main.java": "runner_not_selected",
					"main.go":   "runner_unsupported",
					"main.js":   "runner_not_selected",
					"typed.ts":  "runner_not_selected",
					"main.py":   "runner_not_selected",
				}
				if !maps.Equal(cuts, want) {
					t.Errorf("runner exclusions %v, want %v", cuts, want)
				}
			}
		})
	}
}

func TestPHPRegistrationName(t *testing.T) {
	root := writeFixture(t, map[string]string{"index.php": "<?php $x = 1;"})
	t.Setenv(registrationSwitch, "1")
	var listed bytes.Buffer
	saved := registrationListing
	registrationListing = &listed
	defer func() { registrationListing = saved }()
	if _, err := Analyze(root, "index.php"); err != nil {
		t.Fatal(err)
	}
	text, ok := strings.CutPrefix(listed.String(), "registration ")
	var line parse.RegistrationListing
	if !ok || json.Unmarshal([]byte(text), &line) != nil || line.Scan == nil || line.Language != "php" {
		t.Fatalf("expected PHP registration counts, got %q", listed.String())
	}
}
