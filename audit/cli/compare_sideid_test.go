package cli

import (
	"fmt"
	"path/filepath"
	"regexp"
	"testing"
)

// sideIDPattern matches the values that hash a bundle's run manifest: side IDs, comparison IDs
// and the run and manifest digests.
var sideIDPattern = regexp.MustCompile(`[sx]-[0-9a-f]{64}|"(?:run|manifest)_sha256":"[0-9a-f]{64}"`)

// normalizeSideIDs replaces each distinct manifest-derived value with <id-N> in order of first
// appearance, so two comparison streams that differ only in the bundles' manifest bytes compare
// equal.
func normalizeSideIDs(stream string) string {
	ids := map[string]string{}
	return sideIDPattern.ReplaceAllStringFunc(stream, func(match string) string {
		key, prefix, suffix := match, "", ""
		if match[0] == '"' {
			key, prefix, suffix = match[len(match)-65:len(match)-1], match[:len(match)-65], `"`
		}
		id, seen := ids[key]
		if !seen {
			id = fmt.Sprintf("<id-%d>", len(ids)+1)
			ids[key] = id
		}
		return prefix + id + suffix
	})
}

// TestCompareGoldensModuloSideIDs holds the reviewer comparison goldens equal to their
// pre-Audit-19 copies except for the side IDs: a slice that changes run.json (the evaluator,
// runtime_schedules) moves the IDs and nothing else.
func TestCompareGoldensModuloSideIDs(t *testing.T) {
	for _, name := range []string{"node-exact-clear", "node-feed-omission", "composer-record-clear"} {
		got := normalizeSideIDs(string(get(t, filepath.Join("../testdata/compare/golden", name+".jsonl"))))
		if want := string(get(t, filepath.Join("../testdata/compare/golden/pre19", name+".normalized.jsonl"))); got != want {
			t.Errorf("%s differs from its pre-19 copy beyond the side IDs", name)
		}
	}
}

func TestNormalizeSideIDs(t *testing.T) {
	a, b := "s-"+fmt.Sprintf("%064x", 1), "x-"+fmt.Sprintf("%064x", 2)
	in := `{"before_id":"` + a + `","comparison_id":"` + b + `","run_sha256":"` + fmt.Sprintf("%064x", 3) + `","again":"` + a + `"}`
	if got, want := normalizeSideIDs(in), `{"before_id":"<id-1>","comparison_id":"<id-2>","run_sha256":"<id-3>","again":"<id-1>"}`; got != want {
		t.Fatalf("normalized %s, want %s", got, want)
	}
}
