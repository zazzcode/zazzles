package analysis

import "strings"

// RecordCompletedPythonChecks records the conclusion of the Python declared
// check pass. It depends on operation and caller evidence, not assessor output.
func (r *AnalysisReport) RecordCompletedPythonChecks(checks []Check) {
	catalog := newCoverageCatalog(r)
	declared := make(map[string]bool, len(checks))
	for _, check := range checks {
		declared[check.ID] = check.Kind == "sql_query"
	}
	byCaller := map[string][]string{}
	for key, outcome := range indexCoveragePythonOutcomes(r, catalog, declared, false) {
		if outcome.complete && declared[key.check] {
			byCaller[key.context] = append(byCaller[key.context], key.check)
		}
	}
	for i := range r.InvocationContexts {
		c := &r.InvocationContexts[i]
		c.CompletedChecks = byCaller[c.ID]
	}
}

type coveragePythonOutcome struct{ seen, complete bool }

func indexCoveragePythonOutcomes(r *AnalysisReport, catalog coverageCatalog, checks map[string]bool, finalized bool) map[coverageKey]coveragePythonOutcome {
	if len(checks) == 0 {
		return nil
	}
	registrations := make(map[string]EntryRegistration, len(r.Registrations))
	for _, reg := range r.Registrations {
		registrations[reg.ID] = reg
	}
	callables := make(map[string]Callable, len(r.Callables))
	for _, callable := range r.Callables {
		callables[callable.ID] = callable
	}
	blockedFiles := map[string]bool{}
	for _, gap := range r.Gaps {
		switch gap.Kind {
		case "work_limit", "dependency_limit", "transfer_limit", "python_registration_unresolved", "python_analysis_failed":
			blockedFiles[gap.At.File] = true
		}
	}
	callerSources := map[string]coverageCallerSources{}
	result := map[coverageKey]coveragePythonOutcome{}
	for _, use := range r.Uses {
		key, _ := catalog.useKey(use)
		if use.Check == nil || key.check == "" || !checks[key.check] {
			continue
		}
		binding := catalog.bindingFor(key)
		context := catalog.contexts[key.context]
		registration := registrations[binding.RegistrationID]
		prior := result[key]
		callable := callables[binding.CallableID]
		entry := catalog.entries[key.entry]
		complete := (!prior.seen || prior.complete) && !blockedFiles[""] && !blockedFiles[entry.Location.Span.File] &&
			!blockedFiles[registration.Origin.Span.File] && !blockedFiles[use.Sink.Span.File] &&
			key.surface == "http" && context.EntryID == key.entry &&
			binding.Resolution == "resolved" && binding.EntryID == key.entry && binding.CallableID != "" &&
			registration.EntryID == key.entry && len(registration.Gaps) == 0 && len(binding.Gaps) == 0 &&
			len(entry.Gaps) == 0 && len(context.Gaps) == 0 && callable.Language == "python" &&
			matchesPythonRole(use.Completeness, "invoked_callable", "invoked_callable", callable.Definition) &&
			completePythonCheckUse(use)
		if complete {
			selector := use.Check.NormalizedSelector()
			complete = selector.Matches(entry) && (selector.RegistrationFile == "" || selector.RegistrationFile == registration.Origin.Span.File)
		}
		if complete && finalized {
			sources, known := callerSources[context.ID]
			if !known {
				sources = indexCoverageCallerSources(context)
				callerSources[context.ID] = sources
			}
			complete = matchesPythonRole(use.Completeness, "entry_registration", "entry_registration", registration.Origin) &&
				matchesPythonRole(use.Completeness, "dispatch_binding", "entry_registration", entry.Location) &&
				matchesCoverageSources(use, sources)
		}
		result[key] = coveragePythonOutcome{seen: true, complete: complete}
	}
	return result
}

func completePythonCheckUse(u CandidateUse) bool {
	if u.Kind != "sql_query_candidate" || u.Check == nil || u.Check.Kind != "sql_query" || len(u.Check.Fields) == 0 ||
		u.APIModel == nil || u.APIModel.ID != "python-sqlite3-dbapi-v1" || u.APIModel.Library != "sqlite3" || !coverageEvidenceSpan(u.Sink) ||
		u.Completeness == nil {
		return false
	}
	c := u.Completeness
	if len(c.Blockers) > 0 || len(c.Judged) > 0 ||
		!pythonOperationGapsAllowCompletion(u.Gaps) || !pythonOperationGapsAllowCompletion(c.Coverage) {
		return false
	}
	query, validQuery := pythonArgumentEvidence(c.Evidence["query_text"], "query_text", u.Sink)
	parameters, validParameters := pythonArgumentEvidence(c.Evidence["bound_parameters"], "bound_parameters", u.Sink)
	if !validQuery || validParameters && parameters.Span.StartByte < query.Span.EndByte ||
		!matchesPythonOperationContext(u, query) {
		return false
	}
	fields := make(map[string]bool, len(u.Check.Fields))
	for _, field := range u.Check.Fields {
		fields[field] = true
	}
	for _, d := range u.Dependencies {
		operand := query
		switch d.SinkSlot {
		case "sql_text":
		case "sql_parameters":
			if !validParameters {
				return false
			}
			operand = parameters
		default:
			return false
		}
		if d.Source.Kind != "input_source" || !coverageEvidenceSpan(d.Source) || !dependencyReachesOperand(d, operand) {
			return false
		}
		delete(fields, d.Source.Text)
		if name, _, ok := strings.Cut(d.Source.Text, ":"); ok {
			delete(fields, name)
		}
		for _, e := range d.Transfers {
			if e.Kind == "field_projection" && coversEvidence(e, d.Source) {
				delete(fields, e.Text)
			}
		}
	}
	return len(fields) == 0
}

func pythonOperationGapsAllowCompletion(gaps []Gap) bool {
	for _, gap := range gaps {
		switch gap.Kind {
		case "input_validation_absent", "validation_type_only", "query_text_interpolated":
		default:
			return false
		}
	}
	return true
}

func matchesPythonRole(c *Completeness, role, kind string, anchor Evidence) bool {
	if c == nil || !coverageEvidenceSpan(anchor) {
		return false
	}
	evidence := c.Evidence[role]
	return len(evidence) == 1 && evidence[0].Kind == kind &&
		evidence[0].Span == anchor.Span && evidence[0].SHA256 == anchor.SHA256
}

// Verify the bounded Python recorder's role links to the call and its saved
// context; neither a same-file span nor another invocation proves the role.
func matchesPythonOperationContext(u CandidateUse, query Evidence) bool {
	ctx := make(map[coverageWitness]bool, len(u.Context))
	for _, item := range u.Context {
		ctx[coverageWitnessFor(item)] = true
	}
	hasFunction := false
	for _, e := range u.Completeness.Evidence["sink_binding"] {
		if !ctx[coverageWitnessFor(e)] {
			return false
		}
		if e.Kind == "sink_binding" && e.Span.StartByte == u.Sink.Span.StartByte &&
			e.Span.EndByte < query.Span.StartByte && coversEvidence(u.Sink, e) && pythonOperationFunction(u.Sink, e) {
			hasFunction = true
		}
	}
	if !hasFunction {
		return false
	}
	hasOperation := false
	for _, e := range u.Completeness.Evidence["control_flow"] {
		if e.Kind == "operation" && e.Span == u.Sink.Span && e.SHA256 == u.Sink.SHA256 && e.Text == u.Sink.Text {
			hasOperation = true
		} else if !ctx[coverageWitnessFor(e)] {
			return false
		}
	}
	invoked := u.Completeness.Evidence["invoked_callable"]
	return hasOperation && len(invoked) == 1 && ctx[coverageWitnessFor(invoked[0])]
}

func pythonOperationFunction(sink, function Evidence) bool {
	n := function.Span.EndByte - sink.Span.StartByte
	if n <= 0 || n >= len(sink.Text) || sink.Text[:n] != function.Text ||
		!strings.HasPrefix(strings.TrimSpace(sink.Text[n:]), "(") {
		return false
	}
	at := strings.LastIndexByte(function.Text, '.')
	switch strings.TrimSpace(function.Text[at+1:]) {
	case "execute", "executemany", "executescript":
		return at >= 0
	}
	return false
}

type coverageWitness struct {
	span         Span
	digest, kind string
}

func coverageWitnessFor(e Evidence) coverageWitness {
	return coverageWitness{e.Span, e.SHA256, e.Kind}
}

type coverageCallerSources struct {
	invocation map[coverageWitness]bool
	external   map[coverageWitness]bool
}

func indexCoverageCallerSources(c InvocationContext) coverageCallerSources {
	sources := coverageCallerSources{invocation: map[coverageWitness]bool{}, external: map[coverageWitness]bool{}}
	for _, input := range c.Inputs {
		for _, e := range input.Origin.Evidence {
			key := coverageWitnessFor(e)
			sources.invocation[key] = true
			if input.Origin.Kind == "external" && e.Kind == "input_source" && coverageEvidenceSpan(e) {
				sources.external[key] = true
			}
		}
	}
	return sources
}

func matchesCoverageSources(use CandidateUse, sources coverageCallerSources) bool {
	roles := use.Completeness.Evidence
	invocation := make(map[coverageWitness]bool)
	for _, e := range roles["invocation_binding"] {
		key := coverageWitnessFor(e)
		if !sources.invocation[key] {
			return false
		}
		invocation[key] = true
	}
	if len(invocation) != len(sources.invocation) {
		return false
	}
	recorded := make(map[coverageWitness]bool)
	for _, e := range roles["input_source"] {
		key := coverageWitnessFor(e)
		if !sources.external[key] || !invocation[key] {
			return false
		}
		recorded[key] = true
	}
	dependencies := make(map[coverageWitness]bool)
	for _, d := range use.Dependencies {
		key := coverageWitnessFor(d.Source)
		if !recorded[key] {
			return false
		}
		dependencies[key] = true
	}
	return len(dependencies) == len(recorded)
}

func pythonArgumentEvidence(items []Evidence, kind string, sink Evidence) (Evidence, bool) {
	if len(items) != 1 || items[0].Kind != kind || !coversEvidence(sink, items[0]) || items[0].Span == sink.Span {
		return Evidence{}, false
	}
	arg := items[0]
	start, end := arg.Span.StartByte-sink.Span.StartByte, arg.Span.EndByte-sink.Span.StartByte
	if end > len(sink.Text) || sink.Text[start:end] != arg.Text {
		return Evidence{}, false
	}
	return arg, true
}

func coversEvidence(outer, inner Evidence) bool {
	return coverageEvidenceSpan(inner) && outer.Span.File == inner.Span.File && outer.SHA256 == inner.SHA256 &&
		outer.Span.StartByte <= inner.Span.StartByte && outer.Span.EndByte >= inner.Span.EndByte
}

func dependencyReachesOperand(d Dependency, operand Evidence) bool {
	if coversEvidence(operand, d.Source) {
		return true
	}
	for _, e := range d.Transfers {
		if coversEvidence(operand, e) {
			return true
		}
	}
	return false
}

func coverageEvidenceSpan(item Evidence) bool {
	return item.Span.File != "" && item.Span.StartByte >= 0 && item.Span.EndByte > item.Span.StartByte && len(item.SHA256) == 64
}
