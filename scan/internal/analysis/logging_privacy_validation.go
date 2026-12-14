package analysis

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// ValidLoggingCheckPins checks reserved IDs even for a run without coverage.
func ValidLoggingCheckPins(checkIDs []string, pins []LoggingCheckPin) bool {
	if len(pins) > 20 {
		return false
	}
	for i, pin := range pins {
		if !validLoggingCheckID(pin.ID) || !slices.Contains(checkIDs, pin.ID) || !sourceDigestValid(pin.SHA256) ||
			!validLoggingSelector(pin.Selector) || i > 0 && pins[i-1].ID >= pin.ID {
			return false
		}
	}
	for _, id := range checkIDs {
		if strings.HasPrefix(id, LoggingPrivacyIDPrefix) {
			if _, found := slices.BinarySearchFunc(pins, id, func(p LoggingCheckPin, id string) int { return cmp.Compare(p.ID, id) }); !found {
				return false
			}
		}
	}
	return true
}

type loggingValidation struct {
	catalog       coverageCatalog
	registrations map[string]EntryRegistration
	callables     map[string]Callable
	files         map[string]string
}

func newLoggingValidation(r *AnalysisReport, catalog coverageCatalog) loggingValidation {
	v := loggingValidation{catalog, map[string]EntryRegistration{}, map[string]Callable{}, map[string]string{}}
	for _, reg := range r.Registrations {
		v.registrations[reg.ID] = reg
	}
	for _, c := range r.Callables {
		v.callables[c.ID] = c
	}
	for _, file := range r.Files {
		v.files[file.Span.File] = file.SHA256
	}
	return v
}

func validateLoggingMatches(r *AnalysisReport, scope AppliedRunScope, catalog coverageCatalog) (map[coverageKey]bool, error) {
	if !ValidLoggingCheckPins(scope.CheckIDs, scope.LoggingPrivacy) {
		return nil, fmt.Errorf("invalid logging privacy declaration pin")
	}
	pins := map[string]LoggingCheckPin{}
	for _, pin := range scope.LoggingPrivacy {
		pins[pin.ID] = pin
	}
	if len(pins) == 0 {
		for _, m := range r.CheckMatches {
			if m.LoggingPrivacy != nil {
				return nil, fmt.Errorf("logging privacy witness lacks a declaration")
			}
		}
		return nil, nil
	}
	v := newLoggingValidation(r, catalog)
	expected := map[coverageKey]bool{}
	counts := map[string]int{}
	for _, ctx := range r.InvocationContexts {
		reg := v.registrations[catalog.bindings[ctx.DispatchBindingID].RegistrationID]
		for _, pin := range scope.LoggingPrivacy {
			check := Check{Kind: LoggingPrivacyKind, Selector: &pin.Selector}
			if reg.Origin.Span.File == pin.Selector.RegistrationFile && check.MatchesEntry(catalog.entries[ctx.EntryID]) {
				key := catalog.entryKey(ctx.EntryID, ctx.ID)
				key.check = pin.ID
				expected[key] = true
				counts[pin.ID]++
			}
		}
	}
	result := map[coverageKey]bool{}
	for _, m := range r.CheckMatches {
		pin, w := pins[m.CheckID], m.LoggingPrivacy
		if pin.ID == "" && w == nil {
			continue
		}
		key := catalog.entryKey(m.EntryID, m.InvocationContextID)
		key.check = m.CheckID
		if !expected[key] || w == nil || w.Selector != pin.Selector || !validLoggingFields(w.Fields) || !slices.IsSorted(w.Fields) ||
			!sourceDigestValid(w.ApprovedSHA256) || loggingPolicyDigest(w.Selector, w.Fields, w.ApprovedSHA256) != pin.SHA256 ||
			!slices.Equal(w.Limits, []string{"log_destination_unresolved", "middleware_unresolved"}) {
			return nil, fmt.Errorf("logging privacy witness contradicts its declared caller or policy")
		}
		delete(expected, key)
		if w.Outcome == "" {
			if w.UseID != "" {
				return nil, fmt.Errorf("unproved logging privacy witness claims a use")
			}
			continue
		}
		if counts[m.CheckID] != 1 || !v.supportedOperation(r, catalog.contexts[m.InvocationContextID], w) {
			return nil, fmt.Errorf("logging privacy completion lacks affirmative operation evidence")
		}
		result[key] = true
	}
	if len(expected) != 0 {
		return nil, fmt.Errorf("logging privacy coverage omits a matching caller")
	}
	return result, nil
}

func (r *AnalysisReport) supportedLoggingWitness(ctx InvocationContext, w *LoggingPrivacyWitness) bool {
	if w.Outcome == "" {
		return false
	}
	v := newLoggingValidation(r, newCoverageCatalog(r))
	return v.supportedOperation(r, ctx, w)
}

func (v loggingValidation) supportedOperation(r *AnalysisReport, ctx InvocationContext, w *LoggingPrivacyWitness) bool {
	op := w.Operation
	binding := v.catalog.bindings[ctx.DispatchBindingID]
	definition := v.callables[binding.CallableID].Definition
	if op == nil || !op.Direct || len(op.Arguments) == 0 || len(op.Arguments) > 16 || binding.Resolution != "resolved" ||
		op.Call.Kind != "log_call" || op.Binding.Kind != "logger_binding" || !v.known(op.Call) || !v.known(op.Binding) ||
		loggingTruncated(r, ctx, v.catalog.entries[ctx.EntryID], binding, op.Call.Span.File) {
		return false
	}
	if !wholeLoggingCall(op, definition, v.callables[binding.CallableID].Language) {
		return false
	}
	var priorEnd int
	for _, arg := range op.Arguments {
		if arg.At.Kind != "log_argument" || !v.known(arg.At) || !nestedLoggingEvidence(arg.At, op.Call) ||
			arg.At.Span.StartByte < priorEnd || len(arg.Sources) > 24 {
			return false
		}
		priorEnd = arg.At.Span.EndByte
		for i, source := range arg.Sources {
			provenance := source.Source
			if source.Projection != nil {
				if source.Projection.Kind != "field_projection" || !v.known(*source.Projection) ||
					!nestedLoggingEvidence(source.Source, *source.Projection) {
					return false
				}
				provenance = *source.Projection
			}
			text, exact := loggingExcerpt(provenance, definition)
			if !slices.Contains(w.Fields, source.Field) || source.Source.Kind != "input_source" ||
				!v.known(source.Source) || !exact || !LoggingKeyAtSource(source.Field, text) ||
				i > 0 && compareLoggingInput(arg.Sources[i-1], source) >= 0 {
				return false
			}
		}
	}
	useID, matching := loggingUse(r.Uses, ctx.ID, w)
	switch w.Outcome {
	case "approved_event":
		if w.UseID != "" || matching != 0 || len(op.Arguments) != 1 || len(op.Arguments[0].Sources) != 0 {
			return false
		}
		a := op.Arguments[0]
		s, exact := loggingExcerpt(a.At, definition)
		return exact && s == a.At.Text && len(s) >= 2 && (s[0] == '\'' || s[0] == '"') && s[0] == s[len(s)-1] &&
			loggingPrivacyEvent.MatchString(s[1:len(s)-1]) && LoggingDigest(s[1:len(s)-1]) == w.ApprovedSHA256 &&
			a.LiteralSHA256 == w.ApprovedSHA256
	case "declared_input":
		return loggingFieldsObserved(*op, w.Fields) && matching >= 0 && matching <= 1 && w.UseID == useID
	default:
		return false
	}
}

func loggingUse(uses []CandidateUse, contextID string, w *LoggingPrivacyWitness) (string, int) {
	op := w.Operation
	var id string
	matches := 0
	for _, use := range uses {
		if use.Kind != "log_sink_candidate" || use.InvocationContextID != contextID || !sameLoggingSpan(use.Sink, op.Call) {
			continue
		}
		if w.Outcome == "declared_input" &&
			(!slices.ContainsFunc(use.Context, func(e Evidence) bool {
				return e.Kind == "logger_binding" && sameLoggingSpan(e, op.Binding)
			}) || slices.ContainsFunc(op.Arguments, func(a LoggingArgument) bool {
				return slices.ContainsFunc(a.Sources, func(s LoggingInput) bool {
					return !slices.ContainsFunc(use.Dependencies, func(d Dependency) bool { return sameLoggingSpan(d.Source, s.Source) })
				})
			})) {
			return "", -1
		}
		matches++
		id = use.ID
	}
	return id, matches
}

func loggingTruncated(r *AnalysisReport, ctx InvocationContext, entry EntryPoint, binding DispatchBinding, file string) bool {
	for _, gaps := range [][]Gap{r.Gaps, ctx.Gaps, entry.Gaps, binding.Gaps} {
		for _, g := range gaps {
			if g.At.File != "" && g.At.File != file {
				continue
			}
			switch g.Kind {
			case "parse_error", "coverage_limit", "work_limit", "transfer_limit", "dependency_limit", "gap_limit",
				"helper_limit", "callable_limit", "function_limit", "dynamic_path":
				return true
			}
		}
	}
	return false
}

// LoggingKeyAtSource selects a literal request key from an already resolved input
// dependency. It deliberately excludes an unquoted computed property.
func LoggingKeyAtSource(field, text string) bool {
	text = strings.TrimSpace(text)
	if strings.HasSuffix(text, "."+field) {
		return true
	}
	for _, quote := range []string{"'", `"`} {
		key := quote + field + quote
		if strings.HasSuffix(text, "["+key+"]") || strings.HasSuffix(text, ".get("+key+")") {
			return true
		}
	}
	return false
}

func sameLoggingSpan(a, b Evidence) bool {
	return a.Span == b.Span && a.SHA256 == b.SHA256
}

func compareLoggingInput(a, b LoggingInput) int {
	return cmp.Or(cmp.Compare(a.Field, b.Field), cmp.Compare(a.Source.Span.File, b.Source.Span.File),
		cmp.Compare(a.Source.Span.StartByte, b.Source.Span.StartByte), cmp.Compare(a.Source.Span.EndByte, b.Source.Span.EndByte))
}

func sourceDigestValid(s string) bool {
	return len(s) == 64 && strings.IndexFunc(s, func(r rune) bool { return !strings.ContainsRune("0123456789abcdef", r) }) == -1
}

func (v loggingValidation) known(e Evidence) bool {
	return v.files[e.Span.File] == e.SHA256 && sourceDigestValid(e.SHA256) && e.Span.StartByte >= 0 &&
		e.Span.StartLine > 0 && e.Span.EndLine >= e.Span.StartLine && e.Span.EndByte > e.Span.StartByte
}

func nestedLoggingEvidence(child, parent Evidence) bool {
	return child.Span.File == parent.Span.File && child.SHA256 == parent.SHA256 &&
		child.Span.StartByte >= parent.Span.StartByte && child.Span.EndByte <= parent.Span.EndByte
}

func loggingExcerpt(child, parent Evidence) (string, bool) {
	if !nestedLoggingEvidence(child, parent) || len(parent.Text) != parent.Span.EndByte-parent.Span.StartByte {
		return "", false
	}
	return parent.Text[child.Span.StartByte-parent.Span.StartByte : child.Span.EndByte-parent.Span.StartByte], true
}

// A positive event requires a direct callee and the entire argument list.
// Logger creation sites outside the call cannot prove this direct form.
var directLogCallee = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*(\.[A-Za-z_$][A-Za-z0-9_$]*)*$`)
var phpLogReceiver = regexp.MustCompile(`^\$[A-Za-z_][A-Za-z0-9_]*(->[A-Za-z_][A-Za-z0-9_]*)*->$`)

func wholeLoggingCall(op *LoggingOperation, definition Evidence, language string) bool {
	call, ok := loggingExcerpt(op.Call, definition)
	if !ok || !nestedLoggingEvidence(op.Binding, op.Call) {
		return false
	}
	offset := op.Call.Span.StartByte
	start, end := op.Binding.Span.StartByte-offset, op.Binding.Span.EndByte-offset
	if start != 0 && (language != "php" || !phpLogReceiver.MatchString(call[:start])) {
		return false
	}
	if !directLogCallee.MatchString(call[start:end]) {
		return false
	}
	delimiter := "("
	for _, arg := range op.Arguments {
		if !nestedLoggingEvidence(arg.At, op.Call) || arg.At.Span.StartByte < offset+end || arg.At.Span.EndByte <= arg.At.Span.StartByte {
			return false
		}
		if strings.TrimSpace(call[end:arg.At.Span.StartByte-offset]) != delimiter {
			return false
		}
		delimiter = ","
		end = arg.At.Span.EndByte - offset
	}
	return strings.TrimSpace(call[end:]) == ")"
}
