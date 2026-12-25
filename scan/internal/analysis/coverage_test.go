package analysis

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestCoverageMatrix(t *testing.T) {
	e := EntryPoint{ID: "entry:selected", Kind: "http"}
	ctx := InvocationContext{ID: "invocation:selected", EntryID: e.ID, DispatchBindingID: "binding:selected"}
	unknown := InvocationContext{ID: "invocation:unresolved", EntryID: e.ID, DispatchBindingID: "binding:unresolved"}
	checks := []CheckMatch{
		{CheckID: "empty", EntryID: e.ID, InvocationContextID: ctx.ID},
		{CheckID: "fail", EntryID: e.ID, InvocationContextID: ctx.ID, UseCount: 1},
		{CheckID: "partial", EntryID: e.ID, InvocationContextID: unknown.ID},
		{CheckID: "matched", EntryID: e.ID, InvocationContextID: ctx.ID, UseCount: 1},
	}
	report := &AnalysisReport{
		Entries: []EntryPoint{e}, InvocationContexts: []InvocationContext{ctx, unknown}, CheckMatches: checks,
		DispatchBindings: []DispatchBinding{
			{ID: ctx.DispatchBindingID, EntryID: e.ID, Resolution: "resolved"},
			{ID: unknown.DispatchBindingID, EntryID: e.ID, Resolution: "unresolved", Gaps: []Gap{{Kind: "dynamic_target"}}},
		},
		Uses: []CandidateUse{
			{ID: "use:partial", EntryID: e.ID, InvocationContextID: ctx.ID, Check: &Check{ID: "fail"}, Gaps: []Gap{{Kind: "bounded_analysis"}}},
			{ID: "use:observed", EntryID: e.ID, InvocationContextID: ctx.ID, Check: &Check{ID: "matched"}},
		},
	}
	filtered := "entry:filtered"
	goFile := "main.go"
	scope := AppliedRunScope{CheckIDs: []string{"absent-one", "absent-two", "empty", "fail", "matched", "partial"}, Exclusions: []InputExclusion{
		{EntryID: &filtered, Stage: "entry_selection", Reason: "entry_not_selected"},
		{Path: &goFile, Stage: "runner", Reason: "runner_unsupported"},
	}}
	events := report.ObserveCoverageScope([]Check{
		{ID: "absent-one"}, {ID: "absent-two"},
	})
	events = append(events, RunnerCoverage(scope, report.Entries)...)
	events = append(events,
		Observation{Surface: "http", EntryID: e.ID, InvocationContextID: ctx.ID, CheckID: "empty", State: "completed"},
		Observation{Surface: "http", EntryID: e.ID, InvocationContextID: ctx.ID, CheckID: "fail", State: "failed"},
		Observation{Surface: "http", EntryID: filtered, InvocationContextID: "invocation:filtered"},
	)
	matrix := testBuildCoverage(t, report, events)
	if err := ValidateCoverage(&matrix, report, scope, []RunClaim{}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		check, surface, entry, state string
		complete                     bool
		uses                         []string
		reason                       string
	}{
		{"empty", "http", e.ID, "checked_zero", true, nil, ""},
		{"fail", "http", e.ID, "failed", false, []string{"use:partial"}, "check_failed"},
		{"matched", "http", e.ID, "observed", false, []string{"use:observed"}, "check_completion_unrecorded"},
		{"partial", "http", e.ID, "unknown", false, nil, "dispatch_unresolved"},
		{"", "http", filtered, "excluded", false, nil, "entry_excluded"},
		{"", "go", "", "unsupported", false, nil, "runner_unsupported"},
		{"absent-one", "http", "", "unknown", false, nil, "selector_unmatched"},
		{"absent-two", "http", "", "unknown", false, nil, "selector_unmatched"},
	} {
		i := slices.IndexFunc(matrix.Rows, func(r CoverageRow) bool {
			return inputString(r.CheckID) == tc.check && r.Surface == tc.surface && inputString(r.EntryID) == tc.entry
		})
		if i < 0 {
			t.Fatalf("%+v: row absent", tc)
		}
		row := matrix.Rows[i]
		if row.State != tc.state || row.Complete != tc.complete || !slices.Equal(row.UseIDs, tc.uses) ||
			tc.reason != "" && !slices.Contains(row.Reasons, tc.reason) {
			t.Fatalf("%+v: unexpected row %+v", tc, row)
		}
	}
	matrix.Events = slices.DeleteFunc(matrix.Events, func(event CoverageEvent) bool { return inputString(event.EntryID) == filtered })
	matrix.Rows = slices.DeleteFunc(matrix.Rows, func(row CoverageRow) bool { return inputString(row.EntryID) == filtered })
	matrix.Counts.Rows = len(matrix.Rows)
	if err := ValidateCoverage(&matrix, report, scope, []RunClaim{}); err == nil {
		t.Fatal("coverage allowed an excluded caller and its event to be removed together")
	}
}

func TestCoverageOperationEvidence(t *testing.T) {
	at := Span{File: "routes.js", StartByte: 10, EndByte: 20}
	first := EntryPoint{ID: "entry:first", Kind: "http", Location: Evidence{Span: at}}
	second := EntryPoint{ID: "entry:second", Kind: "http", Location: Evidence{Span: Span{File: "routes.js", StartByte: 30, EndByte: 40}}}
	report := &AnalysisReport{
		Entries:            []EntryPoint{first, second},
		InvocationContexts: []InvocationContext{{ID: "context:first", EntryID: first.ID, DispatchBindingID: "binding:first"}, {ID: "context:second", EntryID: second.ID, DispatchBindingID: "binding:second"}},
		DispatchBindings:   []DispatchBinding{{ID: "binding:first", EntryID: first.ID, Resolution: "resolved"}, {ID: "binding:second", EntryID: second.ID, Resolution: "resolved"}},
		CheckMatches:       []CheckMatch{{CheckID: "policy", EntryID: first.ID, InvocationContextID: "context:first"}, {CheckID: "policy", EntryID: second.ID, InvocationContextID: "context:second"}},
		Gaps:               []Gap{{Kind: "check_operation_missing", At: at}},
	}
	scope := AppliedRunScope{CheckIDs: []string{"policy"}}
	firstEvent := Observation{Surface: "http", EntryID: first.ID, InvocationContextID: "context:first", CheckID: "policy", State: "operation_unresolved"}
	secondEvent := Observation{Surface: "http", EntryID: second.ID, InvocationContextID: "context:second", CheckID: "policy", State: "completed"}
	for _, tc := range []struct {
		name   string
		events []Observation
		gap    *Gap
		err    bool
	}{
		{"independent caller", []Observation{firstEvent, secondEvent}, nil, false},
		{"forged completion", []Observation{{Surface: "http", EntryID: first.ID, InvocationContextID: "context:first", CheckID: "policy", State: "completed"}}, nil, true},
		{"transposed unresolved", []Observation{{Surface: "http", EntryID: second.ID, InvocationContextID: "context:second", CheckID: "policy", State: "operation_unresolved"}}, nil, true},
		{"contradictory outcomes", []Observation{secondEvent, {Surface: "http", EntryID: second.ID, InvocationContextID: "context:second", CheckID: "policy", State: "failed"}}, nil, true},
		{"unlocated typed gap", []Observation{secondEvent}, &Gap{Kind: "python_check_unresolved"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved := *report
			if tc.gap != nil {
				saved.Gaps = []Gap{*tc.gap}
			}
			events := append(saved.ObserveCoverageScope(nil), tc.events...)
			matrix := testBuildCoverage(t, &saved, events)
			if err := ValidateCoverage(&matrix, &saved, scope, []RunClaim{}); (err != nil) != tc.err {
				t.Fatalf("validation error = %v, want rejection %t", err, tc.err)
			}
		})
	}
	t.Run("explicit empty dimension", func(t *testing.T) {
		goFile := "main.go"
		scope.Exclusions = []InputExclusion{{Stage: "runner", Path: &goFile, Reason: "runner_unsupported"}}
		matrix := testBuildCoverage(t, report, append(report.ObserveCoverageScope(nil), RunnerCoverage(scope, report.Entries)...))
		for i := range matrix.Events {
			if matrix.Events[i].State == "unsupported" {
				empty := ""
				matrix.Events[i].CheckID = &empty
			}
		}
		if err := ValidateCoverage(&matrix, report, scope, []RunClaim{}); err == nil {
			t.Fatal("accepted non-null empty dimension")
		}
	})
}

func testBuildCoverage(t *testing.T, report *AnalysisReport, events []Observation) Coverage {
	t.Helper()
	result, err := BuildCoverage(report, events)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestCoverageReferencePreflight(t *testing.T) {
	const contexts, gapCount = 12, 13
	r := &AnalysisReport{Entries: []EntryPoint{{ID: "entry:fixture", Kind: "http"}},
		DispatchBindings: []DispatchBinding{{ID: "binding:fixture", EntryID: "entry:fixture", Resolution: "partial", Gaps: make([]Gap, gapCount)}}}
	for i := range contexts {
		r.InvocationContexts = append(r.InvocationContexts, InvocationContext{ID: fmt.Sprintf("caller:%d", i), EntryID: "entry:fixture", DispatchBindingID: "binding:fixture"})
	}
	events := r.ObserveCoverageScope(nil)
	const exactBudget = contexts + (contexts+1)*(1+gapCount)
	at, err := buildCoverage(r, events, exactBudget)
	if err != nil || coverageReferenceCount(&at) != exactBudget {
		t.Fatalf("exact reference budget: got %d, err %v", coverageReferenceCount(&at), err)
	}
	if _, err := buildCoverage(r, events, exactBudget-1); err == nil {
		t.Fatal("over-budget shared gap references were accepted")
	}
	at.Rows = at.Rows[:1]
	at.Counts.Rows = 1
	if err := ValidateCoverage(&at, r, AppliedRunScope{}, nil); err == nil || !strings.Contains(err.Error(), "exceeds indexed rows or references") {
		t.Fatalf("forged small receipt did not reject before projected expansion: %v", err)
	}
	const largeContexts, largeGaps = 500, 2000
	r.DispatchBindings[0].Gaps = make([]Gap, largeGaps)
	r.InvocationContexts = nil
	for i := range largeContexts {
		r.InvocationContexts = append(r.InvocationContexts, InvocationContext{ID: fmt.Sprintf("caller:%d", i), EntryID: "entry:fixture", DispatchBindingID: "binding:fixture"})
	}
	if _, err := BuildCoverage(r, r.ObserveCoverageScope(nil)); err == nil {
		t.Fatal("generated coverage crossed the public reference ceiling")
	}
}

func TestCoveragePythonOperationOperandCompletion(t *testing.T) {
	digest := strings.Repeat("a", 64)
	evidence := func(kind string, start, end int) Evidence {
		return Evidence{Kind: kind, Span: Span{File: "app.py", StartByte: start, EndByte: end}, SHA256: digest}
	}
	source := evidence("input_source", 1, 2)
	source.Text = "id"
	sink := evidence("sql_query_candidate", 5, 27)
	sink.Text = "db.execute(aaa, (b,))"
	function := evidence("sink_binding", 5, 15)
	function.Text = "db.execute"
	operation := evidence("operation", 5, 27)
	operation.Text = sink.Text
	callable := evidence("invoked_callable", 0, 30)
	query, parameters := evidence("query_text", 16, 19), evidence("bound_parameters", 21, 25)
	query.Text, parameters.Text = sink.Text[11:14], sink.Text[16:20]
	for _, slot := range []string{"sql_text", "sql_parameters"} {
		t.Run(slot, func(t *testing.T) {
			use := CandidateUse{Kind: "sql_query_candidate", Sink: sink,
				Check:        &Check{Kind: "sql_query", Fields: []string{"id"}},
				APIModel:     &APIModel{ID: "python-sqlite3-dbapi-v1", Library: "sqlite3"},
				Dependencies: []Dependency{{Source: source, SinkSlot: slot}},
				Assessment:   Assessment{Status: "failed"},
				Completeness: &Completeness{Evidence: map[string][]Evidence{}},
			}
			use.Completeness.Evidence = map[string][]Evidence{
				"query_text": {query}, "bound_parameters": {parameters},
				"input_source": {source}, "sink_binding": {function},
				"invoked_callable": {callable}, "control_flow": {operation},
			}
			use.Context = []Evidence{function, callable}
			if slot == "sql_text" {
				use.Gaps = []Gap{{Kind: "query_text_interpolated"}}
				use.Dependencies[0].Transfers = []Evidence{evidence("value_reference", 16, 18)}
			} else {
				use.Dependencies[0].Transfers = []Evidence{evidence("value_reference", 22, 23)}
			}
			if !completePythonCheckUse(use) {
				t.Fatal("typed operand extraction completion was tied to a protection result")
			}
			use.Check.Fields = append(use.Check.Fields, "other")
			if completePythonCheckUse(use) {
				t.Fatal("missing declared field still completed")
			}
		})
	}
}
