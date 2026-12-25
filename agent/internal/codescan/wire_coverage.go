package codescan

import (
	"path"
	"slices"
	"strings"
)

type coverageInput struct {
	Projection []string `json:"projection"`
	Role       string   `json:"role"`
	Parameter  string   `json:"parameter"`
	Constant   *string  `json:"constant"`
	Origin     struct {
		Kind           string     `json:"kind"`
		RelatedEntryID string     `json:"related_entry_id"`
		Evidence       []evidence `json:"evidence"`
	} `json:"origin"`
}
type coverageSelector struct {
	Kind             string `json:"kind"`
	Method           string `json:"method"`
	Path             string `json:"path"`
	RegistrationFile string `json:"registration_file"`
}

type rowKey [6]string

func (k rowKey) id() string {
	raw, _ := canonical(k)
	return "row:" + digest(raw)
}

type coverageCoordinate struct {
	ledger, use, dispatch string
	index                 int
}
type coverageExpectation struct {
	logging  bool
	uses     []string
	bindings []dispatch
	state    string
	reasons  []string
	gaps     []coverageCoordinate
}

func knownSurface(surface string) bool {
	return oneOf(surface, "http", "browser", "graphql", "grpc", "function")
}
func entryCoverageKey(i reportIndex, entry, inv string) rowKey {
	surface := i.entries[entry].Kind
	if !knownSurface(surface) {
		surface = "unknown"
	}
	return rowKey{surface, entry, inv}
}

func validateCoverageProjection(c scanCoverage, r report, i reportIndex, scope AppliedScope) (map[string]coverageRow, map[string]map[string]bool, error) {
	fail := func(reason string) (map[string]coverageRow, map[string]map[string]bool, error) {
		return nil, nil, referenceError(reason)
	}
	if c.Rows == nil || c.Events == nil {
		return fail("coverage arrays must be recorded")
	}
	expect := map[rowKey]*coverageExpectation{}
	ensure := func(key rowKey) *coverageExpectation {
		if expect[key] == nil {
			expect[key] = &coverageExpectation{}
		}
		return expect[key]
	}
	core, matched := map[rowKey]bool{}, map[rowKey]bool{}
	hasContext := map[string]bool{}
	for _, v := range r.Invocations {
		key := entryCoverageKey(i, v.EntryID, v.ID)
		ensure(key)
		core[key], hasContext[v.EntryID] = true, true
	}
	for _, entry := range r.Entries {
		if !hasContext[entry.ID] {
			key := entryCoverageKey(i, entry.ID, "")
			ensure(key)
			core[key] = true
		}
	}
	for _, b := range r.Dispatch {
		if oneOf(b.Resolution, "partial", "unresolved") {
			row := ensure(entryCoverageKey(i, b.EntryID, ""))
			row.bindings = append(row.bindings, b)
		}
	}
	for _, m := range r.CheckMatches {
		if safeLabel(m.CheckID, 128) {
			key := entryCoverageKey(i, m.EntryID, m.InvocationID)
			key[3] = m.CheckID
			ensure(key)
			core[key], matched[key] = true, true
			if w := m.Logging; w != nil && w.Outcome != "" {
				row := ensure(key)
				row.logging = true
				if w.UseID != "" {
					row.uses = append(row.uses, w.UseID)
				}
			}
		}
	}
	checks := map[string]bool{}
	for _, id := range scope.CheckIDs {
		checks[id] = true
	}
	excluded, unsupported := map[string]bool{}, map[string]string{}
	if slices.Contains(scope.Runners, "java") {
		unsupported["java"] = "syntax_only"
		if slices.ContainsFunc(r.Entries, func(e entry) bool { return e.Location.Kind == "java_http_mapping" }) {
			unsupported["java"] = "partial"
		}
	}
	for _, cut := range scope.Exclusions {
		if cut.Stage == "entry_selection" && cut.EntryID != nil {
			excluded[*cut.EntryID] = true
		}
		if cut.Stage == "runner" && cut.Reason == "runner_unsupported" && cut.Path != nil {
			switch strings.ToLower(path.Ext(*cut.Path)) {
			case ".go":
				unsupported["go"] = "unsupported"
			case ".java":
				unsupported["java"] = "unsupported"
			}
		}
	}
	seenExcluded, checkEvents, unmatchedChecks := map[string]bool{}, map[string]bool{}, map[string]bool{}
	outcomes := map[rowKey]bool{}
	operation := coverageOperationProof(r, i)
	blockedFiles := map[string]bool{}
	for _, g := range r.Gaps {
		if oneOf(g.Kind, "work_limit", "dependency_limit", "transfer_limit", "python_registration_unresolved") {
			blockedFiles[g.At.File] = true
		}
	}
	usesByCheck := map[rowKey][]scanUse{}
	for _, u := range r.Uses {
		k := entryCoverageKey(i, u.EntryID, u.InvocationID)
		reason := ""
		switch {
		case u.Check != nil && safeLabel(u.Check.ID, 128):
			k[3] = u.Check.ID
			usesByCheck[k] = append(usesByCheck[k], u)
		default:
			if u.Check != nil {
				reason = "check_id_redacted"
			}
			if u.Components != nil && safeLabel(u.Components.Pack.ID, 256) {
				k[4] = u.Components.Pack.ID
			}
		}
		row := ensure(k)
		row.uses = append(row.uses, u.ID)
		if reason != "" {
			row.reasons = append(row.reasons, reason)
		}
		for n := range u.Gaps {
			row.gaps = append(row.gaps, coverageCoordinate{"use", u.ID, "", n})
		}
	}
	var prev [5]string
	for n, e := range c.Events {
		key := rowKey{e.Surface, str(e.EntryID), str(e.InvocationID), str(e.CheckID)}
		ordered := [5]string{key[0], key[1], key[2], key[3], e.State}
		if n > 0 && slices.Compare(prev[:], ordered[:]) >= 0 || e.CheckID != nil && !checks[key[3]] ||
			e.EntryID != nil && key[1] == "" || e.InvocationID != nil && key[2] == "" {
			return fail("invalid or unordered coverage event")
		}
		prev = ordered
		switch e.State {
		case "unsupported", "syntax_only", "partial":
			if key[1] != "" || key[2] != "" || key[3] != "" || unsupported[e.Surface] != e.State {
				return fail("coverage contradicts the selected runners or inventory cuts")
			}
			delete(unsupported, e.Surface)
			ensure(key).state = e.State
		case "selector_unmatched":
			if key[1] != "" || key[2] != "" || key[3] == "" || !knownSurface(e.Surface) || unmatchedChecks[key[3]] {
				return fail("invalid unmatched coverage event")
			}
			unmatchedChecks[key[3]] = true
			key[5] = key[3]
			ensure(key).state = "unmatched"
		case "context_observed":
			if i.entries[key[1]].ID != "" {
				if !core[key] {
					return fail("coverage event lacks saved context or check match")
				}
				delete(core, key)
			} else {
				if !excluded[key[1]] || !knownSurface(e.Surface) && e.Surface != "unknown" || key[2] != "" && !safeLabel(key[2], 256) {
					return fail("coverage event lacks selected or excluded entry")
				}
				seenExcluded[key[1]] = true
				ensure(key).state = "excluded"
			}
			if key[3] != "" {
				checkEvents[key[3]] = true
			}
		case "operation_unresolved", "completed", "failed":
			if key[3] == "" || !matched[key] || outcomes[key] {
				return fail("coverage outcome conflicts or lacks a matched caller")
			}
			outcomes[key] = true
			d := i.dispatch[i.invocations[key[2]].DispatchID]
			potential, precise := operation(key)
			if e.State == "operation_unresolved" {
				if !precise {
					return fail("unresolved coverage outcome lacks a scoped gap")
				}
				ensure(key).reasons = append(ensure(key).reasons, "operation_unresolved")
			} else {
				if e.State == "completed" && (potential || d.Resolution != "resolved" || !ensure(key).logging && (strings.HasPrefix(key[3], loggingPrefix) || !pythonCoverageProof(i, key, usesByCheck[key], blockedFiles))) {
					return fail("coverage completion contradicts saved operation facts")
				}
				ensure(key).state = e.State
			}
		default:
			return fail("unsupported coverage event state")
		}
	}
	for check := range checks {
		if checkEvents[check] == unmatchedChecks[check] {
			return fail("coverage must account for each declared check")
		}
	}
	if len(core) != 0 || len(unsupported) != 0 || len(seenExcluded) != len(excluded) || len(c.Rows) != len(expect) {
		return fail("coverage omits required events or rows")
	}
	rows := make(map[string]coverageRow, len(c.Rows))
	memberships := make(map[string]map[string]bool, len(r.Uses))
	remaining := 0
	for _, r := range c.Rows {
		remaining += len(r.GapRefs) + len(r.UseIDs)
	}
	var prior rowKey
	for n, row := range c.Rows {
		key := rowKey{row.Surface, str(row.EntryID), str(row.InvocationID), str(row.CheckID), str(row.ComponentID)}
		if row.Selector != nil {
			if row.Selector.Kind != "check" || row.Selector.ID == "" {
				return fail("invalid coverage selector")
			}
			key[5] = row.Selector.ID
		}
		e := expect[key]
		if e == nil || n > 0 && slices.Compare(prior[:], key[:]) >= 0 || row.ID != key.id() ||
			row.UseIDs == nil || row.GapRefs == nil || row.Reasons == nil ||
			row.EntryID != nil && key[1] == "" || row.InvocationID != nil && key[2] == "" ||
			row.CheckID != nil && key[3] == "" || row.ComponentID != nil && key[4] == "" {
			return fail("invalid or unordered coverage row")
		}
		prior = key
		d := i.dispatch[i.invocations[key[2]].DispatchID]
		if oneOf(d.Resolution, "partial", "unresolved") {
			e.bindings = append(e.bindings, d)
		}
		remaining -= len(e.uses) + len(e.gaps)
		for _, binding := range e.bindings {
			remaining -= len(binding.Gaps)
		}
		if remaining < 0 {
			return fail("coverage reference projection exceeds submitted inventory")
		}
		if len(e.bindings) > 0 {
			e.reasons = append(e.reasons, "dispatch_unresolved")
		}
		for _, binding := range e.bindings {
			for n := range binding.Gaps {
				e.gaps = append(e.gaps, coverageCoordinate{"dispatch", "", binding.ID, n})
			}
		}
		if !sameCoverageRow(row, key, e) {
			return fail("coverage row disagrees with saved inventory or outcome")
		}
		rows[row.ID] = row
		for _, id := range row.UseIDs {
			if memberships[id] == nil {
				memberships[id] = map[string]bool{}
			}
			memberships[id][row.ID] = true
		}
	}
	return rows, memberships, nil
}

func sameCoverageRow(row coverageRow, key rowKey, e *coverageExpectation) bool {
	state, complete := "unknown", false
	switch e.state {
	case "excluded":
		state = "excluded"
		e.reasons = append(e.reasons, "entry_excluded")
	case "partial":
		e.reasons = append(e.reasons, "partial_analysis")
	case "syntax_only":
		state = "unsupported"
		e.reasons = append(e.reasons, "syntax_only")
	case "unsupported":
		state = "unsupported"
		e.reasons = append(e.reasons, "runner_unsupported")
	case "unmatched":
		e.reasons = append(e.reasons, "selector_unmatched")
	case "failed":
		state = "failed"
		e.reasons = append(e.reasons, "check_failed")
	default:
		complete = e.state == "completed" && len(e.bindings) == 0 && !slices.Contains(e.reasons, "operation_unresolved")
		if e.logging || len(e.uses) > 0 {
			state = "observed"
		} else if complete {
			state = "checked_zero"
		}
		if !complete {
			if key[3] != "" {
				e.reasons = append(e.reasons, "check_completion_unrecorded")
			} else {
				e.reasons = append(e.reasons, "coverage_completion_unrecorded")
			}
		}
		if key[3] == "" && key[4] == "" && len(e.uses) > 0 {
			e.reasons = append(e.reasons, "component_unrecorded")
		}
	}
	if row.State != state || row.Complete != complete || !slices.Equal(row.UseIDs, canonicalSet(e.uses)) ||
		!slices.Equal(row.Reasons, canonicalSet(e.reasons)) || len(row.GapRefs) != len(e.gaps) {
		return false
	}
	slices.SortFunc(e.gaps, func(a, b coverageCoordinate) int {
		if order := slices.Compare([]string{a.ledger, a.use, a.dispatch}, []string{b.ledger, b.use, b.dispatch}); order != 0 {
			return order
		}
		return a.index - b.index
	})
	for n, ref := range row.GapRefs {
		if (coverageCoordinate{ref.Ledger, str(ref.UseID), str(ref.DispatchID), ref.Index}) != e.gaps[n] ||
			ref.UseID != nil && *ref.UseID == "" || ref.DispatchID != nil && *ref.DispatchID == "" {
			return false
		}
	}
	return true
}

func coverageOperationProof(r report, i reportIndex) func(rowKey) (bool, bool) {
	located := map[span]int{}
	global := false
	for _, g := range r.Gaps {
		if oneOf(g.Kind, "check_context_unresolved", "check_operation_missing", "python_check_unresolved") {
			if g.At.File == "" {
				global = true
			} else {
				located[g.At] = 0
			}
		}
	}
	locations := func(key rowKey) (span, span) {
		d := i.dispatch[i.invocations[key[2]].DispatchID]
		return i.entries[key[1]].Location.Span, i.registrations[d.RegistrationID].Origin.Span
	}
	for _, m := range r.CheckMatches {
		a, b := locations(rowKey{"", m.EntryID, m.InvocationID})
		if n, ok := located[a]; ok {
			located[a] = n + 1
		}
		if n, ok := located[b]; ok && a != b {
			located[b] = n + 1
		}
	}
	for _, n := range located {
		global = global || n == 0
	}
	return func(key rowKey) (bool, bool) {
		a, b := locations(key)
		an, aok := located[a]
		bn, bok := located[b]
		return global || aok || bok, aok && an == 1 || bok && bn == 1
	}
}

func pythonCoverageProof(i reportIndex, key rowKey, uses []scanUse, blockedFiles map[string]bool) bool {
	if len(uses) == 0 {
		return true
	}
	v := i.invocations[key[2]]
	b := i.dispatch[v.DispatchID]
	c := i.callables[b.CallableID]
	registration := i.registrations[b.RegistrationID]
	entry := i.entries[key[1]]
	if blockedFiles[""] || blockedFiles[entry.Location.Span.File] || blockedFiles[registration.Origin.Span.File] ||
		c.Language != "python" || len(v.Gaps) != 0 || len(entry.Gaps) != 0 || len(registration.Gaps) != 0 {

		return false
	}

	sources, external := map[coverageWitness]bool{}, map[coverageWitness]bool{}
	for _, input := range v.Inputs {
		for _, e := range input.Origin.Evidence {
			k := witnessOf(e)
			sources[k] = true
			if input.Origin.Kind == "external" && e.Kind == "input_source" && sourceBacked(e) {
				external[k] = true
			}
		}
	}
	for _, u := range uses {
		if key[0] != "http" || u.Kind != "sql_query_candidate" || u.Check == nil || u.Check.Kind != "sql_query" ||
			u.APIModel == nil || u.APIModel.ID != "python-sqlite3-dbapi-v1" || u.APIModel.Library != "sqlite3" ||
			u.Completeness == nil || !matchesCoverageSelector(u, entry, registration) || blockedFiles[u.Sink.Span.File] || len(b.Gaps) != 0 || !sourceBacked(u.Sink) || len(u.Completeness.Blockers) > 0 || len(u.Completeness.Judged) > 0 {
			return false
		}
		for _, anchor := range []struct {
			role, kind string
			ev         evidence
		}{
			{"invoked_callable", "invoked_callable", c.Definition}, {"entry_registration", "entry_registration", registration.Origin}, {"dispatch_binding", "entry_registration", entry.Location},
		} {
			if ev := u.Completeness.Evidence[anchor.role]; len(ev) != 1 || ev[0].Kind != anchor.kind || ev[0].Span != anchor.ev.Span ||
				ev[0].SHA256 != anchor.ev.SHA256 || !sourceBacked(ev[0]) {
				return false
			}
		}
		for _, gs := range [][]gap{u.Gaps, u.Completeness.Coverage} {
			for _, g := range gs {
				if !oneOf(g.Kind, "input_validation_absent", "validation_type_only", "query_text_interpolated") {
					return false
				}
			}
		}
		if !pythonOperationWitness(u, sources, external) {
			return false
		}
	}
	return true
}

type coverageWitness struct {
	Span         span
	Kind, Digest string
}

func witnessOf(e evidence) coverageWitness { return coverageWitness{e.Span, e.Kind, e.SHA256} }

func matchesCoverageSelector(u scanUse, entry entry, reg registration) bool {
	if entry.HTTP == nil {
		return false
	}
	check := u.Check
	method, wantPath := check.Method, check.Path
	if s := check.Selector; s != nil {
		if s.Kind != "http" || s.RegistrationFile != "" && s.RegistrationFile != reg.Origin.Span.File {
			return false
		}
		method, wantPath = s.Method, s.Path
	}
	return method != "" && strings.EqualFold(method, entry.HTTP.Method) && (wantPath == entry.HTTP.Path || slices.Contains(entry.HTTP.Aliases, wantPath))
}

func pythonOperationWitness(u scanUse, caller, external map[coverageWitness]bool) bool {
	c := u.Completeness.Evidence
	query, queryOK := operationArgument(u.Sink, c["query_text"], "query_text")
	params, paramsOK := operationArgument(u.Sink, c["bound_parameters"], "bound_parameters")
	if !queryOK || paramsOK && params.Span.StartByte < query.Span.EndByte {
		return false
	}
	ctx := map[coverageWitness]bool{}
	for _, e := range u.Context {
		ctx[witnessOf(e)] = true
	}
	function := false
	for _, e := range c["sink_binding"] {
		if !ctx[witnessOf(e)] {
			return false
		}
		if e.Kind != "sink_binding" || e.Span.StartByte != u.Sink.Span.StartByte || e.Span.EndByte >= query.Span.StartByte || !containsEvidence(u.Sink, e) {
			continue
		}
		n := e.Span.EndByte - u.Sink.Span.StartByte
		dot := strings.LastIndexByte(e.Text, '.')
		if n > 0 && n < len(u.Sink.Text) && u.Sink.Text[:n] == e.Text && strings.HasPrefix(strings.TrimSpace(u.Sink.Text[n:]), "(") &&
			dot >= 0 && oneOf(strings.TrimSpace(e.Text[dot+1:]), "execute", "executemany", "executescript") {
			function = true
		}
	}
	if !function || len(c["invoked_callable"]) != 1 || !ctx[witnessOf(c["invoked_callable"][0])] {
		return false
	}
	sourceOperation := false
	for _, e := range c["control_flow"] {
		if e.Kind == "operation" && e.Span == u.Sink.Span && e.SHA256 == u.Sink.SHA256 && e.Text == u.Sink.Text {
			sourceOperation = true
		} else if !ctx[witnessOf(e)] {
			return false
		}
	}
	if !sourceOperation {
		return false
	}
	invocation := map[coverageWitness]bool{}
	for _, e := range c["invocation_binding"] {
		w := witnessOf(e)
		if !caller[w] {
			return false
		}
		invocation[w] = true
	}
	if len(invocation) != len(caller) {
		return false
	}
	sources := map[coverageWitness]bool{}
	for _, e := range c["input_source"] {
		w := witnessOf(e)
		if !external[w] || !invocation[w] {
			return false
		}
		sources[w] = true
	}
	fields := map[string]bool{}
	for _, field := range u.Check.Fields {
		fields[field] = true
	}
	if len(fields) == 0 {
		return false
	}
	seenSources := map[coverageWitness]bool{}
	for _, d := range u.Dependencies {
		if !sources[witnessOf(d.Source)] {
			return false
		}
		seenSources[witnessOf(d.Source)] = true
		operand := query
		if d.SinkSlot == "sql_parameters" {
			if !paramsOK {
				return false
			}
			operand = params
		} else if d.SinkSlot != "sql_text" {
			return false
		}
		if !containsEvidence(operand, d.Source) && !slices.ContainsFunc(d.Transfers, func(e evidence) bool { return containsEvidence(operand, e) }) {
			return false
		}
		delete(fields, d.Source.Text)
		if name, _, ok := strings.Cut(d.Source.Text, ":"); ok {
			delete(fields, name)
		}
		for _, e := range d.Transfers {
			if e.Kind == "field_projection" && containsEvidence(e, d.Source) {
				delete(fields, e.Text)
			}
		}
	}
	return len(fields) == 0 && len(sources) == len(seenSources)
}

func operationArgument(sink evidence, items []evidence, kind string) (evidence, bool) {
	if len(items) != 1 || items[0].Kind != kind || !containsEvidence(sink, items[0]) || items[0].Span == sink.Span {
		return evidence{}, false
	}
	item := items[0]
	a, b := item.Span.StartByte-sink.Span.StartByte, item.Span.EndByte-sink.Span.StartByte
	return item, b <= len(sink.Text) && sink.Text[a:b] == item.Text
}

func containsEvidence(outer, inner evidence) bool {
	return sourceBacked(inner) && outer.Span.File == inner.Span.File && outer.SHA256 == inner.SHA256 &&
		outer.Span.StartByte <= inner.Span.StartByte && outer.Span.EndByte >= inner.Span.EndByte
}
