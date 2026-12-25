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

func TestLanguageModuleRelationships(t *testing.T) {
	c := readModuleCases(t, "A-py", moduleCaseNames("A"))[5]
	r := scanModule(t, c, false)
	for _, e := range r.Entries {
		if e.Function == nil {
			continue
		}
		f := e.Function
		if len(f.ProjectCalls) != 2 || len(f.HandedOver) != 2 {
			t.Fatal("need two calls, handover and import")
		}
		before := moduleSource(c, r)
		slices.Reverse(f.ProjectCalls)
		slices.Reverse(f.HandedOver)
		if !slices.Equal(before, moduleSource(c, r)) {
			t.Fatal("order changed the result")
		}
		site := slices.IndexFunc(f.HandedOver, func(e analysis.Evidence) bool { return moduleAt(e.Span) == "app.py:15" })
		if site < 0 {
			t.Fatal("missing bus registration")
		}
		original := *f
		for _, tc := range []struct {
			name   string
			change func()
		}{
			{"double call", func() { f.ProjectCalls = append(f.ProjectCalls, f.ProjectCalls[0]) }},
			{"handover counted as call", func() {
				extra := f.HandedOver[site]
				extra.Kind = "function_call"
				f.ProjectCalls = append(f.ProjectCalls, extra)
			}},
			{"duplicate handover", func() { f.HandedOver = append(f.HandedOver, f.HandedOver[site]) }},
			{"extra calls", func() { f.CallsLeftOut++ }},
			{"wrong evidence kind", func() { f.ProjectCalls[0].Kind = "function_reference" }},
		} {
			*f = original
			f.ProjectCalls = slices.Clone(f.ProjectCalls)
			f.HandedOver = slices.Clone(f.HandedOver)
			tc.change()
			if slices.Equal(before, moduleSource(c, r)) {
				t.Errorf("%s invisible", tc.name)
			}
		}
		return
	}
	t.Fatal("missing function entry")
}

func TestLanguageModuleRuntimeHandover(t *testing.T) {
	names := moduleCaseNames("A")
	c := readModuleCases(t, "A-php", names)[slices.Index(names, "A4b")]
	r := scanModule(t, c, false)
	for _, e := range r.Entries {
		if e.Function == nil {
			continue
		}
		f := e.Function
		if len(f.HandedOver) == 0 || len(f.ProjectCalls) == 0 {
			t.Fatal("missing function evidence")
		}
		// Construct a single handover, then remove a call or repeat the
		// handover. Neither mutation needs to alter a single operation.
		f.HandedOver = f.HandedOver[:1]
		first := moduleSource(c, r)
		f.HandedOver = append(f.HandedOver, f.HandedOver[0])
		if slices.Equal(first, moduleSource(c, r)) {
			t.Error("duplicate runtime handover invisible")
		}
		f.HandedOver = f.HandedOver[:1]
		f.ProjectCalls = f.ProjectCalls[:len(f.ProjectCalls)-1]
		if slices.Equal(first, moduleSource(c, r)) {
			t.Error("missing direct call invisible")
		}
		return
	}
	t.Fatal("missing function entry")
}
