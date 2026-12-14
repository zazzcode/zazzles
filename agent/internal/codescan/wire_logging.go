package codescan

import (
	"cmp"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

const loggingPrefix = "logging-privacy:"

type loggingSelector coverageSelector
type loggingPin struct {
	ID       string          `json:"id"`
	SHA256   string          `json:"sha256"`
	Selector loggingSelector `json:"selector"`
}
type loggingWitness struct {
	Selector  loggingSelector   `json:"selector"`
	Fields    []string          `json:"fields"`
	Approved  string            `json:"approved_sha256"`
	Outcome   string            `json:"outcome"`
	Limits    []string          `json:"limits"`
	Operation *loggingOperation `json:"operation"`
	UseID     string            `json:"use_id"`
}
type loggingOperation struct {
	Call      evidence          `json:"call"`
	Binding   evidence          `json:"binding"`
	Direct    bool              `json:"direct"`
	Arguments []loggingArgument `json:"arguments"`
}
type loggingArgument struct {
	At      evidence       `json:"at"`
	Literal string         `json:"literal_sha256"`
	Sources []loggingInput `json:"sources"`
}
type loggingInput struct {
	Field      string    `json:"field"`
	Source     evidence  `json:"source"`
	Projection *evidence `json:"projection"`
}

var (
	loggingMethod      = regexp.MustCompile("^[A-Z]{1,12}$")
	loggingField       = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_-]{0,63}$")
	loggingEvent       = regexp.MustCompile(`^[A-Za-z0-9_\[][A-Za-z0-9_ .:/=\[\]*-]{0,127}$`)
	loggingName        = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*(\.[A-Za-z_$][A-Za-z0-9_$]*)*$`)
	loggingPHPReceiver = regexp.MustCompile(`^\$[A-Za-z_][A-Za-z0-9_]*(->[A-Za-z_][A-Za-z0-9_]*)*->$`)
)

func (s loggingSelector) valid() bool {
	return s.Kind == "http" && validManifestRoute(s.Path) && safePath(s.RegistrationFile) && loggingMethod.MatchString(s.Method) &&
		(s.Method != "FILE" || strings.HasSuffix(s.RegistrationFile, ".php") && s.Path == "/"+s.RegistrationFile)
}
func validLoggingPins(p ScopePolicy) bool {
	if p.LoggingPrivacy != nil && len(p.LoggingPrivacy) == 0 {
		return false
	}
	n := 0
	for _, id := range p.CheckIDs {
		if !strings.HasPrefix(id, loggingPrefix) {
			continue
		}
		if id == loggingPrefix || n >= len(p.LoggingPrivacy) {
			return false
		}
		pin := p.LoggingPrivacy[n]
		n++
		if pin.ID != id || !isHex(pin.SHA256, 64) || !pin.Selector.valid() {
			return false
		}
	}
	return n == len(p.LoggingPrivacy)
}
func (s loggingSelector) matches(i reportIndex, v invocation) bool {
	e := i.entries[v.EntryID]
	d := i.dispatch[v.DispatchID]
	if e.Kind != "http" || e.HTTP == nil || s.Path != e.HTTP.Path || i.registrations[d.RegistrationID].Origin.Span.File != s.RegistrationFile {
		return false
	}
	if s.Method == "FILE" {
		return e.HTTP.Framework == "php" && e.HTTP.Method == "" && e.HTTP.SourcePath == s.RegistrationFile
	}
	return e.HTTP.Method == s.Method
}
func (w loggingWitness) pinned(p loggingPin) bool {
	if w.Selector != p.Selector || !isHex(w.Approved, 64) || !slices.Equal(w.Limits, []string{"log_destination_unresolved", "middleware_unresolved"}) || len(w.Fields) < 1 || len(w.Fields) > 12 || !sortedSet(w.Fields) {
		return false
	}
	for _, key := range w.Fields {
		if !loggingField.MatchString(key) {
			return false
		}
	}
	raw, _ := json.Marshal(struct {
		Selector loggingSelector
		Fields   []string
		Event    string
	}{w.Selector, w.Fields, w.Approved})
	return digest(raw) == p.SHA256
}

// Account for every matching invocation, including ambiguous and held rows.
// Neither a missing check nor a sibling's completed event proves this caller.
func validateLoggingEvidence(m *manifest, r report, i reportIndex) error {
	var pins []loggingPin
	if m != nil && m.Scope != nil {
		pins = m.Scope.Applied.LoggingPrivacy
	}
	if len(pins) > 20 {
		return referenceError("too many logging checks")
	}
	type key struct{ check, inv string }
	expected := map[key]loggingPin{}
	counts := map[string]int{}
	for _, p := range pins {
		for _, v := range r.Invocations {
			if p.Selector.matches(i, v) {
				if len(expected) >= len(r.CheckMatches) {
					return referenceError("missing logging caller")
				}
				expected[key{p.ID, v.ID}] = p
				counts[p.ID]++
			}
		}
	}
	for _, match := range r.CheckMatches {
		w := match.Logging
		if w == nil && !strings.HasPrefix(match.CheckID, loggingPrefix) {
			continue
		}
		k := key{match.CheckID, match.InvocationID}
		p, ok := expected[k]
		if !ok || w == nil || !w.pinned(p) {
			return referenceError("logging caller or policy mismatch")
		}
		delete(expected, k)
		if w.Outcome == "" {
			if w.UseID != "" {
				return referenceError("unproved logging use")
			}
			continue
		}
		if counts[k.check] != 1 || !w.proven(r, i, i.invocations[k.inv]) {
			return referenceError("logging operation lacks affirmative evidence")
		}
	}
	if len(expected) != 0 {
		return referenceError("missing logging caller")
	}
	return nil
}
func loggingContains(parent, part evidence) bool {
	a, b := parent.Span, part.Span
	return b.File == a.File && part.SHA256 == parent.SHA256 && b.StartLine > 0 && b.StartByte >= a.StartByte && b.EndByte <= a.EndByte && b.EndByte > b.StartByte
}
func (w loggingWitness) proven(r report, i reportIndex, v invocation) bool {
	op := w.Operation
	d := i.dispatch[v.DispatchID]
	c := i.callables[d.CallableID]
	def := c.Definition
	if op == nil || !op.Direct || d.Resolution != "resolved" || len(op.Arguments) < 1 || len(op.Arguments) > 16 ||
		!isHex(def.SHA256, 64) || len(def.Text) != def.Span.EndByte-def.Span.StartByte ||
		!slices.ContainsFunc(r.Files, func(f evidence) bool { return f.Span.File == def.Span.File && f.SHA256 == def.SHA256 }) ||
		op.Call.Kind != "log_call" || op.Binding.Kind != "logger_binding" || !loggingContains(def, op.Call) || !loggingContains(op.Call, op.Binding) {
		return false
	}
	for _, gaps := range [][]gap{r.Gaps, v.Gaps, d.Gaps, i.entries[v.EntryID].Gaps} {
		for _, g := range gaps {
			if (g.At.File == "" || g.At.File == def.Span.File) && oneOf(g.Kind, "parse_error", "coverage_limit", "work_limit", "transfer_limit", "dependency_limit", "gap_limit", "helper_limit", "callable_limit", "function_limit", "dynamic_path") {
				return false
			}
		}
	}
	// Consume the entire source interval. No trailing or hidden arguments.
	excerpt := func(start, end int) string { return def.Text[start-def.Span.StartByte : end-def.Span.StartByte] }
	prefix := excerpt(op.Call.Span.StartByte, op.Binding.Span.StartByte)
	if prefix != "" && (c.Language != "php" || !loggingPHPReceiver.MatchString(prefix)) || !loggingName.MatchString(excerpt(op.Binding.Span.StartByte, op.Binding.Span.EndByte)) {
		return false
	}
	cursor, separator := op.Binding.Span.EndByte, "("
	seen := map[string]bool{}
	for _, arg := range op.Arguments {
		at := arg.At
		if at.Kind != "log_argument" || !loggingContains(op.Call, at) || at.Span.StartByte < cursor || strings.TrimSpace(excerpt(cursor, at.Span.StartByte)) != separator || len(arg.Sources) > 24 {
			return false
		}
		cursor, separator = at.Span.EndByte, ","
		for j, src := range arg.Sources {
			if src.Source.Kind != "input_source" || !slices.Contains(w.Fields, src.Field) || j > 0 && loggingOrder(arg.Sources[j-1], src) >= 0 {
				return false
			}
			loc := src.Source
			if src.Projection != nil {
				if src.Projection.Kind != "field_projection" || !loggingContains(*src.Projection, loc) {
					return false
				}
				loc = *src.Projection
			}
			if !loggingContains(def, loc) || !loggingKey(excerpt(loc.Span.StartByte, loc.Span.EndByte), src.Field) {
				return false
			}
			seen[src.Field] = true
		}
	}
	if strings.TrimSpace(excerpt(cursor, op.Call.Span.EndByte)) != ")" || !w.linked(r.Uses, v.ID) {
		return false
	}
	switch w.Outcome {
	case "declared_input":
		return len(seen) == len(w.Fields)
	case "approved_event":
		arg := op.Arguments[0]
		literal := arg.At.Text
		if len(op.Arguments) != 1 || len(seen) != 0 || arg.Literal != w.Approved || len(literal) < 3 || literal != excerpt(arg.At.Span.StartByte, arg.At.Span.EndByte) || literal[0] != literal[len(literal)-1] || !strings.ContainsRune("'\"", rune(literal[0])) {
			return false
		}
		event := literal[1 : len(literal)-1]
		return loggingEvent.MatchString(event) && digest([]byte(event)) == w.Approved
	}
	return false
}
func loggingOrder(a, b loggingInput) int {
	x, y := a.Source.Span, b.Source.Span
	return cmp.Or(cmp.Compare(a.Field, b.Field), cmp.Compare(x.File, y.File), cmp.Compare(x.StartByte, y.StartByte), cmp.Compare(x.EndByte, y.EndByte))
}
func loggingKey(text, key string) bool {
	s := strings.TrimSpace(text)
	for _, tail := range []string{"." + key, "['" + key + "']", "[\"" + key + "\"]", ".get('" + key + "')", ".get(\"" + key + "\")"} {
		if strings.HasSuffix(s, tail) {
			return true
		}
	}
	return false
}
func (w loggingWitness) linked(uses []scanUse, inv string) bool {
	same := func(x, y evidence) bool { return x.Span == y.Span && x.SHA256 == y.SHA256 }
	linked := ""
	for _, u := range uses {
		if u.Kind != "log_sink_candidate" || u.InvocationID != inv || !same(u.Sink, w.Operation.Call) {
			continue
		}
		if linked != "" || w.Outcome != "declared_input" || !slices.ContainsFunc(u.Context, func(e evidence) bool { return e.Kind == "logger_binding" && same(e, w.Operation.Binding) }) {
			return false
		}
		linked = u.ID
		for _, arg := range w.Operation.Arguments {
			for _, src := range arg.Sources {
				found := false
				for _, dep := range u.Dependencies {
					if same(dep.Source, src.Source) {
						found = true
						break
					}
				}
				if !found {
					return false
				}
			}
		}
	}
	return w.UseID == linked
}
