package model

import "testing"

// TestRuntimeViewHelpers: the assessment marker, the declaration index and the baseline lookup
// every lifecycle view shares, including on a bundle without a context, lifecycle or companion.
func TestRuntimeViewHelpers(t *testing.T) {
	var none *RuntimeContext
	if state, by := none.Assessment(); state != "fresh" || by != "" {
		t.Errorf("no context: %s %q", state, by)
	}
	if state, by := (&RuntimeContext{ReplayedBy: "enrich", CandidateAssessedAt: "2026-12-14T00:00:00Z"}).Assessment(); state != "replayed" || by != "enrich" {
		t.Errorf("replayed: %s %q", state, by)
	}
	var missing *Runtimes
	if missing.DeclarationsByID() != nil {
		t.Error("no lifecycle indexes declarations")
	}
	r := &Runtimes{Declarations: []RuntimeDeclaration{{ID: "rd:1", File: "package.json"}}}
	if got := r.DeclarationsByID()["rd:1"]; got.File != "package.json" {
		t.Errorf("declaration rd:1: %+v", got)
	}
	var noCompanion *CandidateOverview
	if noCompanion.RuntimeBaseline(".", "node") != nil {
		t.Error("no companion holds a baseline")
	}
	c := &CandidateOverview{Runtimes: []CandidateRuntimeSummary{{Project: ".", Runtime: "node", Evaluated: "24.x"}}}
	if b := c.RuntimeBaseline(".", "node"); b == nil || b.Evaluated != "24.x" || c.RuntimeBaseline(".", "python") != nil {
		t.Errorf("baseline lookup: %+v", b)
	}
}

// TestRuntimeStatusRank: statuses rank from supported to eol, and an unrecognized status ranks
// with supported.
func TestRuntimeStatusRank(t *testing.T) {
	for status, want := range map[string]int{"supported": 0, "unknown": 1, "ending": 2, "eol": 3, "": 0, "retired": 0} {
		if got := RuntimeStatusRank(status); got != want {
			t.Errorf("rank of %q: %d, want %d", status, got, want)
		}
	}
}

// AC19: a Yarn project's runtime is Node, as npm's and pnpm's are.
func TestRuntimeOfEcosystem(t *testing.T) {
	for ecosystem, want := range map[string]string{"npm": "node", "pnpm": "node", "yarn": "node", "python": "python", "php": "php", "maven": "java", "gradle": "java", "jvm": "java", "bun": ""} {
		if got := RuntimeOfEcosystem(ecosystem); got != want {
			t.Errorf("RuntimeOfEcosystem(%q) = %q, want %q", ecosystem, got, want)
		}
	}
}
