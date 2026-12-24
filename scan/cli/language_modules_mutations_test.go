package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Start from real saved records, including the open differences. These
// mutations must be visible even when the source row expected no operation.
func TestLanguageModuleSourceMutations(t *testing.T) {
	for _, tc := range []struct{ name, archive, program, caller, sink string }{
		{"merge calls", "A-js", "A1b", "/one", "store.js:4"},
		{"unreachable", "B-php", "B2a", "two.php", "store.php:6"},
		{"unexpected function", "A-php", "A2a", "@read", "store.php:6"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			names := moduleCaseNames(tc.archive[:1])
			c := readModuleCases(t, tc.archive, names)[slices.Index(names, tc.program)]
			r := scanModule(t, c, false)
			before := moduleSource(c, r)
			slices.Reverse(r.Uses)
			if !slices.Equal(before, moduleSource(c, r)) {
				t.Fatal("comparison depends on use order")
			}
			var operations []analysis.CandidateUse
			for _, u := range r.Uses {
				if u.Kind != "sql_query_candidate" || moduleAt(u.Sink.Span) != tc.sink {
					continue
				}
				if slices.ContainsFunc(r.Entries, func(e analysis.EntryPoint) bool { return e.ID == u.EntryID && moduleCaller(e) == tc.caller }) {
					operations = append(operations, u)
				}
			}
			if tc.program == "A1b" {
				if len(operations) != 2 {
					t.Fatal("need both calls")
				}
				a, b := operations[0], operations[1]
				a.Context = append(slices.Clone(a.Context), b.Context...)
				r.Uses = []analysis.CandidateUse{a}
				r.Findings = slices.DeleteFunc(r.Findings, func(f analysis.Finding) bool { return f.UseID == b.ID })
				if slices.Equal(before, moduleSource(c, r)) {
					t.Fatal("one use satisfied both calls")
				}
				return
			}
			if len(operations) != 1 {
				t.Fatal("missing extra operation")
			}
			u := operations[0]
			for i := range r.Uses {
				if r.Uses[i].ID == u.ID {
					r.Uses[i].Assessment.Status = "changed"
					if slices.Equal(before, moduleSource(c, r)) {
						t.Error("missed changed assessment")
					}
					r.Uses[i] = u
				}
			}
			for i := range r.Findings {
				if r.Findings[i].UseID == u.ID {
					r.Findings[i].Status = "protected_for_claim"
				}
			}
			if !slices.ContainsFunc(moduleSource(c, r), func(d string) bool { return strings.Contains(d, "protected_for_claim") }) {
				t.Fatal("missed changed result")
			}
		})
	}
}
