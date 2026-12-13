package analysis_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

type savedCorpusCounts struct {
	uses, representatives, members, auxiliarySinks int
}

type savedCorpusSample struct {
	name, digest string
	counts       savedCorpusCounts
}

const savedCorpusCorrectedOopsSecDigest = "bdc77f9f7230ec84a6faf4ff684dfb9cba1ff740107883eb4f5a6792d6a22277"

func TestSavedReportCorpus(t *testing.T) {
	samples := []savedCorpusSample{
		{"ThreatByte", "ec72fbebc3660babf8c84d7731e93f12f32e5b6b51619fe9aa3541e7193d3b17", savedCorpusCounts{64, 64, 0, 0}},
		{"juice-shop", "5878d455f6e60e75daa52611c0fa4d7fef21af38b994b595578a6ca176f7a9f2", savedCorpusCounts{347, 210, 137, 0}},
		{"nodejs-goof", "871733547012b6bdcd78ba883dcfbff99ce0c376956131e82af048d218068d8f", savedCorpusCounts{36, 36, 0, 0}},
		{"oss-oopssec-store", "8f70dfc0d6ac0eac82f4e9dce64b85174008fc2404026bc9a602634f8a98a1c7", savedCorpusCounts{128, 95, 33, 0}},
		{"python-insecure-app", "cab6724dfd1e7310e66eb1f5e2712c3033b52e046d76875f4eb8c7b54d679f1d", savedCorpusCounts{2, 2, 0, 0}},
		{"vuln-nextjs", "c8d6b8fc0f8426a71c8a5be0e671a44127169b3533ac525018de6d8f3aa8b31b", savedCorpusCounts{54, 54, 0, 0}},
		{"vuln-symfony", "08e5de8771afd74609f8633652f4e175050f8333194a862cef30f1b60f48a4cf", savedCorpusCounts{84, 71, 13, 5}},
		{"vulnerable-flask-app", "787391cf5ee397e5ffd73cbbc0cbe17f53990da77163f07f5eab4101af7cf2ce", savedCorpusCounts{30, 30, 0, 0}},
		{"vulnerable-typescript-app", "ee37c75a27f98045b7a4cea0e9f307542c71d7f39cff65b2118cea9fcee141ce", savedCorpusCounts{27, 27, 0, 0}},
	}

	var originals, strict savedCorpusCounts
	for _, sample := range samples {
		t.Run(sample.name, func(t *testing.T) {
			path := filepath.Join("..", "..", "..", "docs", "samples", sample.name, "findings.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := checkSavedCorpusDigest(raw, sample.digest); err != nil {
				t.Fatal(err)
			}
			var original analysis.AnalysisReport
			if err := json.Unmarshal(raw, &original); err != nil {
				t.Fatal(err)
			}
			counts := countSavedCorpus(t, &original)
			if counts != sample.counts {
				t.Fatalf("original census %+v, want %+v", counts, sample.counts)
			}
			originals.add(counts)
			if sample.name == "oss-oopssec-store" {
				t.Run("reject_original_unprovable_outbound_folds", func(t *testing.T) {
					r, err := analysis.ReadSaved(raw)
					if err != nil {
						t.Fatalf("original analysis references: %v", err)
					}
					if err := report.ValidateSavedGroups(r); err == nil {
						t.Fatal("accepted two historical outbound folds lacking proof")
					}
				})
				t.Run("corrected_oss_oopssec_store_derivative", func(t *testing.T) {
					derived := correctedOopsSecSavedCorpus(t.Fatal, raw)
					if err := checkSavedCorpusDigest(derived, savedCorpusCorrectedOopsSecDigest); err != nil {
						t.Fatal(err)
					}
					strict.add(requireStrictSavedCorpus(t, derived, savedCorpusCounts{128, 97, 31, 0}))
				})
				return
			}

			strict.add(requireStrictSavedCorpus(t, raw, sample.counts))
			if sample.name == "vuln-symfony" {
				t.Run("independently_reordered_findings", func(t *testing.T) {
					slices.Reverse(original.Findings)
					shuffled, err := json.Marshal(&original)
					if err != nil {
						t.Fatal(err)
					}
					requireStrictSavedCorpus(t, shuffled, sample.counts)
				})
			}
			if sample.name == "python-insecure-app" {
				t.Run("corrupt_source_digest", func(t *testing.T) {
					corrupted := slices.Clone(raw)
					corrupted[0] ^= 1
					if err := checkSavedCorpusDigest(corrupted, sample.digest); err == nil {
						t.Fatal("accepted modified corpus input under original digest")
					}
				})
			}
		})
	}
	if got, want := originals, (savedCorpusCounts{772, 589, 183, 5}); got != want {
		t.Errorf("original totals %+v, want %+v", got, want)
	}
	if got, want := strict, (savedCorpusCounts{772, 591, 181, 5}); got != want {
		t.Errorf("strict totals %+v, want %+v", got, want)
	}
	t.Logf("original census %+v, strict census with corrected derivative %+v", originals, strict)
}

func checkSavedCorpusDigest(raw []byte, want string) error {
	if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != want {
		return fmt.Errorf("saved corpus SHA-256 %s, want %s", got, want)
	}
	return nil
}

func (c *savedCorpusCounts) add(other savedCorpusCounts) {
	c.uses += other.uses
	c.representatives += other.representatives
	c.members += other.members
	c.auxiliarySinks += other.auxiliarySinks
}

func requireStrictSavedCorpus(t *testing.T, raw []byte, want savedCorpusCounts) savedCorpusCounts {
	t.Helper()
	r, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := report.ValidateSavedGroups(r); err != nil {
		t.Fatal(err)
	}
	got := countSavedCorpus(t, r)
	if got != want {
		t.Fatalf("strict census %+v, want %+v", got, want)
	}
	return got
}

func countSavedCorpus(t *testing.T, r *analysis.AnalysisReport) savedCorpusCounts {
	t.Helper()
	if r.SchemaVersion != 4 || r.PresentationVersion != 7 || r.SourceSchemaVersion != 0 {
		t.Fatal("corpus report must use native v4/p7")
	}
	type edge struct{ representative, memberUse string }

	var counts savedCorpusCounts
	files := make(map[string]bool, len(r.Files))
	for _, file := range r.Files {
		files[file.Span.File] = true
	}
	uses := make(map[string]bool, len(r.Uses))
	for i, u := range r.Uses {
		if u.ID == "" || uses[u.ID] {
			t.Fatalf("use index %d has a missing or duplicate ID", i)
		}
		uses[u.ID] = true
		if !files[u.Sink.Span.File] {
			counts.auxiliarySinks++
		}
	}
	counts.uses = len(uses)

	findings := make(map[string]analysis.Finding, len(r.Findings))
	joined := make(map[string]bool, len(r.Findings))
	listed := make(map[edge]bool)
	for i, f := range r.Findings {
		if _, exists := findings[f.ID]; exists || f.ID == "" || !uses[f.UseID] || joined[f.UseID] {
			t.Fatalf("finding index %d lacks a unique ID and explicit use join", i)
		}
		findings[f.ID] = f
		joined[f.UseID] = true
		if f.GroupedInto == "" {
			counts.representatives++
		}
		for _, member := range f.GroupedUseIDs {
			e := edge{f.ID, member}
			if f.GroupedInto != "" || member == f.UseID || !uses[member] || listed[e] {
				t.Fatalf("finding index %d has invalid grouped use membership", i)
			}
			listed[e] = true
		}
	}
	if len(joined) != len(uses) {
		t.Fatal("findings and uses do not form a bijection")
	}
	for i, f := range r.Findings {
		if f.GroupedInto == "" {
			continue
		}
		representative := findings[f.GroupedInto]
		e := edge{f.GroupedInto, f.UseID}
		if representative.ID == "" || representative.GroupedInto != "" || !listed[e] {
			t.Fatalf("finding index %d has no direct reciprocal representative", i)
		}
		delete(listed, e)
		counts.members++
	}
	if len(listed) != 0 {
		t.Fatal("a representative lists a member without a reciprocal reference")
	}
	return counts
}

// correctedOopsSecSavedCorpus is a separately pinned test-only report. Its
// input hash pins these indices. The only JSON value changes are deletion of
// both directions of two outbound folds whose original proof is unavailable.
func correctedOopsSecSavedCorpus(fatal func(...any), raw []byte) []byte {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		fatal(err)
	}

	var findings []json.RawMessage
	if err := json.Unmarshal(fields["findings"], &findings); err != nil {
		fatal(err)
	}
	for _, pair := range [][2]int{{13, 16}, {15, 17}} {
		var representative, member map[string]json.RawMessage
		if err := json.Unmarshal(findings[pair[0]], &representative); err != nil {
			fatal(err)
		}
		if err := json.Unmarshal(findings[pair[1]], &member); err != nil {
			fatal(err)
		}
		var listed []string
		if err := json.Unmarshal(representative["grouped_use_ids"], &listed); err != nil {
			fatal(err)
		}
		var memberUse string
		if err := json.Unmarshal(member["use_id"], &memberUse); err != nil {
			fatal(err)
		}
		if len(listed) != 1 || listed[0] != memberUse || string(representative["id"]) != string(member["grouped_into"]) {
			fatal("corrected corpus derivative no longer identifies the pinned singleton fold")
		}
		delete(representative, "grouped_use_ids")
		delete(member, "grouped_into")
		var err error
		findings[pair[0]], err = json.Marshal(representative)
		if err != nil {
			fatal(err)
		}
		findings[pair[1]], err = json.Marshal(member)
		if err != nil {
			fatal(err)
		}
	}

	var err error
	fields["findings"], err = json.Marshal(findings)
	if err != nil {
		fatal(err)
	}
	corrected, err := json.Marshal(fields)
	if err != nil {
		fatal(err)
	}
	return corrected
}
