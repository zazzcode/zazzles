package langjs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
)

// The fact-count baseline: every record built by operandRecord is compared
// with the number of facts it had when the baseline was stored. A change that
// drops a fact from any record fails the suite (owner gate, 2026-12-15: no
// record may lose its facts). Run with -update to store the current counts
// after a reviewed change that adds facts or records.

var operandFactBaselineFile = filepath.Join("testdata", "operand_fact_counts.json")

// operandFactChecks run on the fact texts of every record operandRecord builds.
var operandFactChecks []func(*testing.T, []string)

var (
	operandBaselineOnce sync.Once
	operandBaseline     map[string]int
	operandBaselineMu   sync.Mutex
	operandBaselineSeen = map[string]int{}
)

func checkFactBaseline(t *testing.T, count int) {
	t.Helper()
	operandBaselineOnce.Do(func() {
		operandBaseline = map[string]int{}
		if b, err := os.ReadFile(operandFactBaselineFile); err == nil {
			if err := json.Unmarshal(b, &operandBaseline); err != nil {
				t.Fatalf("%s: %v", operandFactBaselineFile, err)
			}
		}
	})
	operandBaselineMu.Lock()
	defer operandBaselineMu.Unlock()
	key := t.Name()
	operandBaselineSeen[key]++
	if n := operandBaselineSeen[key]; n > 1 {
		key += "#" + strconv.Itoa(n)
	}
	if *update {
		operandBaseline[key] = count
		b, err := json.MarshalIndent(operandBaseline, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(operandFactBaselineFile, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, ok := operandBaseline[key]
	if !ok {
		t.Errorf("record %q has no stored fact count; review it and run with -update", key)
		return
	}
	if count < want {
		t.Errorf("record %q lost facts: %d, stored %d", key, count, want)
	}
}
