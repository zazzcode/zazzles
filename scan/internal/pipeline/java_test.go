package pipeline

import (
	"bytes"
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaInventory(t *testing.T) {
	root := writeFixture(t, map[string]string{
		"Main.java":  "class Main { Runnable build() { return () -> {}; } }",
		"Other.java": "class Other { void run() {} }",
		"main.js":    "const x = 1;", "typed.ts": "const y: number = 2;",
		"main.py": "x = 1", "page.php": "<?php $x = 1;",
	})
	for _, entry := range []string{"./Main.java", ""} {
		t.Run(entry, func(t *testing.T) {
			var first []byte
			for _, workers := range []int{1, 2, 0} {
				inputs := analysis.NewInputRecorder(root)
				r, err := AnalyzeWithOptions(root, entry, nil, Options{Inputs: inputs, Workers: workers})
				if err != nil {
					t.Fatal(err)
				}
				want := map[string]int{"Main.java/java_method": 1, "Main.java/java_returned_lambda": 1}
				if entry == "" {
					want["Other.java/java_method"] = 1
				}
				got := map[string]int{}
				for _, c := range r.Callables {
					if c.Language == "java" {
						got[c.Definition.Span.File+"/"+c.Definition.Kind]++
					}
				}
				if !maps.Equal(got, want) || !strings.Contains(strings.Join(r.Limitations, " "), "Java") {
					t.Fatalf("callables %v want %v, limitations %q", got, want, r.Limitations)
				}
				if entry != "" && len(r.Entries)+len(r.Uses)+len(r.InvocationContexts)+len(r.DispatchBindings)+len(r.Findings) != 0 {
					t.Fatal("inventory created analysis evidence")
				}
				data, err := json.Marshal([]any{r, inputs.Snapshot()})
				if err != nil {
					t.Fatal(err)
				}
				if first != nil && !bytes.Equal(first, data) {
					t.Fatalf("workers %d changed report or input scope", workers)
				}
				first = data
			}
		})
	}
	if r, err := Analyze(root, "Missing.java"); err == nil || r != nil || !strings.Contains(err.Error(), "Java") {
		t.Fatalf("missing Java entry returned report %p and error %v", r, err)
	}
}
