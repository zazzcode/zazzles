package cli

import (
	"fmt"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/report"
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

// findingsDigestPattern matches the digests that hash findings.json, which Audit 19 extends with
// runtimes: each row's findings.json ref and the summary's detail_sha256 over those rows.
var findingsDigestPattern = regexp.MustCompile(`"(?:file":"findings\.json","sha256|detail_sha256)":"[0-9a-f]{64}"`)

// normalizeFindingsDigests replaces each distinct findings-derived digest with <digest-N> in
// order of first appearance.
func normalizeFindingsDigests(stream string) string {
	ids := map[string]string{}
	return findingsDigestPattern.ReplaceAllStringFunc(stream, func(match string) string {
		key, prefix := match[len(match)-65:len(match)-1], match[:len(match)-65]
		id, seen := ids[key]
		if !seen {
			id = fmt.Sprintf("<digest-%d>", len(ids)+1)
			ids[key] = id
		}
		return prefix + id + `"`
	})
}

var findingsRefPattern = regexp.MustCompile(`"side":"(before|after)","file":"findings\.json","sha256":"([0-9a-f]{64})"`)

// findingsRefs maps each side to the findings.json digest a comparison stream cites.
func findingsRefs(t *testing.T, stream string) map[string]string {
	t.Helper()
	refs := map[string]string{}
	for _, m := range findingsRefPattern.FindAllStringSubmatch(stream, -1) {
		if refs[m[1]] != "" && refs[m[1]] != m[2] {
			t.Fatalf("two findings.json digests for side %s", m[1])
		}
		refs[m[1]] = m[2]
	}
	return refs
}

// TestCompareGoldensModuloSideIDs holds the reviewer comparison goldens equal to their
// pre-Audit-19 copies except for identities: side and comparison IDs, run and manifest digests,
// and the digests of findings.json, which gains runtimes and support dates. It also proves that
// each side's findings.json, without both, has the exact bytes the pre-19 copy cites.
func TestCompareGoldensModuloSideIDs(t *testing.T) {
	fakeTools(t, "npm", "pnpm")
	base := auditFixture(t, "npm/base", "npm")
	sides := map[string][2]string{
		"node-exact-clear":      {base, auditFixture(t, "npm/fix-one", "npm")},
		"node-feed-omission":    {base, auditFixture(t, "npm/feed-drop", "npm")},
		"composer-record-clear": {composerBundle(t, "before", 1, 1, false), composerBundle(t, "after", 1, 0, false)},
	}
	for _, name := range []string{"node-exact-clear", "node-feed-omission", "composer-record-clear"} {
		current := string(get(t, filepath.Join("../testdata/compare/golden", name+".jsonl")))
		pre19 := string(get(t, filepath.Join("../testdata/compare/golden/pre19", name+".normalized.jsonl")))
		if normalizeFindingsDigests(normalizeSideIDs(current)) != normalizeFindingsDigests(pre19) {
			t.Errorf("%s differs from its pre-19 copy beyond identities", name)
		}
		now, before := findingsRefs(t, current), findingsRefs(t, pre19)
		if len(before) == 0 || len(now) != len(before) {
			t.Fatalf("%s: findings refs %v, pre-19 %v", name, now, before)
		}
		for side, want := range before {
			bundle := sides[name][0]
			if side == "after" {
				bundle = sides[name][1]
			}
			data := get(t, filepath.Join(bundle, "findings.json"))
			if digest(data) != now[side] {
				t.Errorf("%s %s: the golden cites %s, the side's findings.json is %s", name, side, now[side], digest(data))
			}
			f, err := report.ReadFindings(data)
			if err != nil || f.Runtimes == nil {
				t.Fatalf("%s %s: findings %v, runtimes %v", name, side, err, f.Runtimes != nil)
			}
			f.Runtimes = nil
			for i := range f.Projects {
				if f.Projects[i].Support == nil {
					t.Fatalf("%s %s: no support dates", name, side)
				}
				f.Projects[i].Support = nil
			}
			stripped, err := report.EncodeFindings(f)
			if err != nil || digest(stripped) != want {
				t.Errorf("%s %s: findings.json without runtimes is not the pre-19 findings (%v)", name, side, err)
			}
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
