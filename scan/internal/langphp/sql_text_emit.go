package langphp

import (
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// sqlTextEmit builds the record of a statement, or rebuilds it in place when a
// later call added values.
func (f *phpFlow) sqlTextEmit(s *sqlTextStatement) {
	m := s.module
	n := s.sink
	text := s.text
	all := s.params
	if s.textInSlot {
		all = phpCombine(phpSlot(text, parse.SQLTextSlot), s.params)
	}
	if len(all.deps) == 0 {
		return
	}
	sinkEv := m.evidence("sql_query_candidate", n)
	u := f.addUseAt("sql_query_candidate", sinkEv, all)
	idx := len(f.report.Uses) - 1
	if s.useID != "" {
		// A statement's record already exists: replace it where it is, so its place
		// in the report and its id stay.
		for i := len(f.report.Uses) - 2; i >= 0; i-- {
			if f.report.Uses[i].ID == s.useID {
				idx = i
				break
			}
		}
	}
	s.useID = u.ID
	binding := []analysis.Evidence{m.evidence("sink_binding", phpCallee(n))}
	u.Context = append(u.Context, binding...)
	u.APIModel = analysispacks.SQLContract(analysispacks.SQLTextContract)
	if s.textInSlot && text.built {
		u.Gaps = append(u.Gaps, f.gap("query_text_interpolated", "PHP string interpolation constructs executable SQL text", n))
	}
	if s.fragment != "" {
		u.Gaps = append(u.Gaps, analysis.OperationFromNameGap(s.fragment, u.Sink.Span))
	}
	for _, d := range all.deps {
		kind := "input_validation_absent"
		if d.protection == "numeric" {
			kind = "validation_type_only"
		}
		u.Gaps = append(u.Gaps, f.gap(kind, "No complete business-policy enforcement established for "+d.container+"."+d.key, n))
	}
	c := &analysis.Completeness{ClaimKind: "injection", Required: []string{"input_source", "sink_binding", "invoked_callable", "control_flow"}, Evidence: map[string][]analysis.Evidence{"sink_binding": binding, "invoked_callable": {f.entryEvidence()}, "control_flow": append([]analysis.Evidence{m.evidence("operation", n)}, f.context...)}, Blockers: []analysis.Gap{}, Coverage: append([]analysis.Gap{}, u.Gaps...), Scope: "Bounded PHP source-to-operation flow; SQL text and bound parameters have separate roles."}
	for _, d := range all.deps {
		if d.dep.Source.Kind == "input_source" || d.dep.Source.Kind == "storage_source" {
			c.Evidence["input_source"] = append(c.Evidence["input_source"], d.dep.Source)
		}
	}
	c.Evidence["query_text"] = append([]analysis.Evidence{}, s.query...)
	if len(s.pieces) > 0 && len(s.query) > 0 {
		if e, ok := parse.SQLTextPlacementEvidence(s.pieces, s.query[0].Span); ok {
			c.Evidence[parse.SQLTextPlacementKind] = []analysis.Evidence{e}
		}
	}
	u.Context = append(u.Context, s.prepared...)
	// Blockers are limits on the SQL text and on the values reaching the call; a
	// limit elsewhere in the flow is recorded for judgment.
	blocking := func(kind string) bool {
		switch kind {
		case "php_parameter_unresolved", "php_value_unresolved", "php_call_unresolved", "php_loop_unresolved", "php_expression_unresolved", "php_global_unresolved", "work_limit", "dependency_limit", "transfer_limit":
			return true
		}
		return false
	}
	for _, g := range append(append([]analysis.Gap{}, text.gaps...), all.gaps...) {
		if blocking(g.Kind) {
			c.Blockers = append(c.Blockers, g)
		}
	}
	for _, g := range f.gaps {
		if !blocking(g.Kind) {
			continue
		}
		among := false
		for _, b := range c.Blockers {
			if b.Kind == g.Kind && b.At == g.At {
				among = true
				break
			}
		}
		if !among {
			c.Judged = append(c.Judged, g)
		}
	}
	if s.textInSlot && text.built && len(text.deps) == 0 {
		c.Blockers = append(c.Blockers, f.gap("query_structure_unresolved", "Dynamic SQL structure/key restrictions are not resolved", n))
	}
	fields := []string{}
	for _, d := range all.deps {
		if d.key != "" {
			fields = parse.AppendUniqueString(fields, d.key)
		}
	}
	entryPath := ""
	if f.entry.HTTP != nil {
		entryPath = f.entry.HTTP.Path
	}
	u.Check = &analysis.Check{ID: "automatic-php-query", Path: entryPath, Kind: "sql_query", Fields: fields, Validation: "Assess only requirements established by supplied server code and source-backed form-field policy. A browser form can declare a requirement but does not enforce it on direct HTTP requests. Missing business requirements remain uncertain.", Protection: "Request values must remain data and must not change SQL syntax. Bound values and dynamic identifiers are separate slots."}
	var constructed []phpDep
	for _, d := range all.deps {
		if d.dep.SinkSlot == parse.SQLTextSlot {
			constructed = append(constructed, d)
		}
	}
	if stored := phpStoredOnlyBlockers(constructed, u.Sink.Span); len(stored) > 0 {
		c.Blockers = append(c.Blockers, stored...)
		f.set.storedOnly[u.ID] = phpStoredKeys(constructed)
	}
	u.Completeness = c
	f.sqlTextExcerpts(u, m, all, s)
	if idx != len(f.report.Uses)-1 {
		f.report.Uses[idx] = *u
		f.report.Uses = f.report.Uses[:len(f.report.Uses)-1]
	}
}

// sqlTextExcerpts attaches the source the judge reads: an excerpt of the sink's
// file and, for a file that holds a value's source or the statement text and no
// context evidence covers, an excerpt of that file.
func (f *phpFlow) sqlTextExcerpts(u *analysis.CandidateUse, m *phpModule, all phpValue, s *sqlTextStatement) {
	attach := func(file string, at analysis.Span, force bool) {
		if !force {
			for _, e := range u.Context {
				if e.Span.File == file && sqlTextJudgeKind(e.Kind) {
					return
				}
			}
		}
		src := m.src
		if file != m.file {
			other := f.set.modules[file]
			if other == nil {
				return
			}
			src = other.src
		}
		if ev, ok := parse.SQLTextExcerptEvidence(src, at); ok {
			u.Context = append(u.Context, ev)
		}
	}
	attach(u.Sink.Span.File, u.Sink.Span, true)
	f.sqlTextDefinitionEvidence(u, s.defs)
	for _, d := range all.deps {
		if sp := d.dep.Source.Span; sp.File != "" && sp.File != u.Sink.Span.File {
			attach(sp.File, sp, false)
		}
	}
	for _, e := range u.Completeness.Evidence["query_text"] {
		if e.Span.File != "" && e.Span.File != u.Sink.Span.File {
			attach(e.Span.File, e.Span, false)
		}
	}
}

// sqlTextJudgeKind reports whether a context kind counts toward excerpt coverage.
func sqlTextJudgeKind(kind string) bool {
	switch kind {
	case "handler", "invoked_callable", "helper_definition", "selected_callable", "validation_schema", "validation_control", "condition_helper", "referenced_definition", parse.SQLTextSourceExcerptKind:
		return true
	}
	return false
}
