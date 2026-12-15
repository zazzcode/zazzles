package analysis

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// OperandPosition records where one request-derived dependency lands in an
// operation. Slot can become a claim role; position, key path and reason are
// reported only. At is the dependency's own saved source or transfer.
type OperandPosition struct {
	Dependency int      `json:"dependency"`
	Slot       *string  `json:"slot"`
	Position   string   `json:"position"`
	KeyPath    []string `json:"key_path"`
	At         Evidence `json:"at"`
	Read       string   `json:"read"`
	Reason     *string  `json:"reason"`
}

// How an entry was read: from a literal operation argument, from a single
// rendering context, or projected from a fact the use already carries.
const (
	OperandReadLiteral    = "literal_argument"
	OperandReadXSSContext = "xss_context"
	OperandReadFact       = "existing_fact"
)

// The closed vocabularies. TestOperandVocabularySchemaParity holds them equal
// to the enums of the saved findings schema.
var (
	OperandReads         = []string{OperandReadLiteral, OperandReadXSSContext, OperandReadFact}
	OperandDocumentSlots = []string{"filter", "update", "document", "pipeline", "field", "options"}
	// OperandOutputContexts are the single rendering contexts the XSS
	// adapters emit; mixed and unknown are not single contexts.
	OperandOutputContexts    = []string{"html_text", "html_attribute", "unquoted_attribute", "url", "script", "style", "html_tag", "active_attribute", "template_code"}
	OperandDocumentPositions = []string{"whole", "field_value", "operator_value", "keys_and_values", "key", "expression",
		"literal", "code_text", "pattern", "field_name", "unknown"}
	OperandUnknownReasons = []string{"argument_not_literal", "walk_limit", "slot_unknown", "key_or_value_ambiguous"}
)

// Key path bounds of a literal argument entry.
const (
	OperandKeyPathSegments = 8
	OperandKeyPathBytes    = 64
	OperandComputedKey     = "[computed]"
)

// ProjectOperandPositions adds, to a use without literal-argument entries,
// one existing_fact entry per role today's derivation gives a dependency, and
// one xss_context entry per dependency of a single-context rendering use
// without per-path facts. Run it once, after the last dependency rewrite.
func ProjectOperandPositions(r *AnalysisReport) {
	for i := range r.Uses {
		u := &r.Uses[i]
		projected := projectedOperandPositions(*u)
		if len(projected) == 0 {
			continue
		}
		u.OperandPositions = append(u.OperandPositions, projected...)
		SortOperandPositions(u.OperandPositions)
	}
}

func projectedOperandPositions(u CandidateUse) []OperandPosition {
	if slices.ContainsFunc(u.OperandPositions, func(p OperandPosition) bool { return p.Read == OperandReadLiteral }) {
		return nil
	}
	var out []OperandPosition
	for i, roles := range baseClaimRoles(u) {
		at := lastDependencyEvidence(u.Dependencies[i])
		for _, role := range roles {
			out = append(out, OperandPosition{Dependency: i, Slot: &role, Position: role, At: at, Read: OperandReadFact})
		}
	}
	if x := u.XSS; x != nil && len(x.Paths) == 0 && slices.Contains(OperandOutputContexts, x.OutputContext) {
		for i, d := range u.Dependencies {
			context := x.OutputContext
			out = append(out, OperandPosition{Dependency: i, Slot: &context, Position: context, At: lastDependencyEvidence(d), Read: OperandReadXSSContext})
		}
	}
	SortOperandPositions(out)
	return out
}

func lastDependencyEvidence(d Dependency) Evidence {
	if n := len(d.Transfers); n > 0 {
		return d.Transfers[n-1]
	}
	return d.Source
}

// SortOperandPositions orders entries by dependency, the cited span, slot and
// position; key path and reason only break remaining ties.
func SortOperandPositions(p []OperandPosition) {
	slices.SortStableFunc(p, CompareOperandPositions)
}

func CompareOperandPositions(a, b OperandPosition) int {
	return cmp.Or(cmp.Compare(a.Dependency, b.Dependency),
		cmp.Compare(a.At.Span.StartByte, b.At.Span.StartByte), cmp.Compare(a.At.Span.EndByte, b.At.Span.EndByte),
		cmp.Compare(optionalText(a.Slot), optionalText(b.Slot)), cmp.Compare(a.Position, b.Position),
		cmp.Compare(keyPathText(a.KeyPath), keyPathText(b.KeyPath)), cmp.Compare(optionalText(a.Reason), optionalText(b.Reason)))
}

func optionalText(s *string) string {
	if s == nil {
		return ""
	}
	return "\x01" + *s
}

func keyPathText(path []string) string {
	if path == nil {
		return ""
	}
	return "\x01" + strings.Join(path, "\x00")
}

// ValidateOperandPositions checks every use's entries against its own saved
// dependencies and facts. A failure after a fresh scan means a dependency was
// rewritten after the entries were recorded.
func ValidateOperandPositions(r *AnalysisReport) error {
	for i, u := range r.Uses {
		if err := validateUseOperandPositions(u); err != nil {
			return fmt.Errorf("uses[%d].operand_positions%w", i, err)
		}
	}
	return nil
}

func validateUseOperandPositions(u CandidateUse) error {
	if u.OperandPositions == nil {
		return nil
	}
	if len(u.OperandPositions) == 0 {
		return errors.New(": an empty list is written as an absent field")
	}
	literal := map[int]int{}
	nullSlot := map[int]bool{}
	var rest []OperandPosition
	for i, p := range u.OperandPositions {
		if i > 0 && CompareOperandPositions(u.OperandPositions[i-1], p) >= 0 {
			return fmt.Errorf("[%d]: entries must be ordered and distinct", i)
		}
		if p.Dependency < 0 || p.Dependency >= len(u.Dependencies) {
			return fmt.Errorf("[%d].dependency: index out of bounds", i)
		}
		if !operandEvidenceOf(u.Dependencies[p.Dependency], p.At) {
			return fmt.Errorf("[%d].at: not a saved source or transfer of the dependency", i)
		}
		if p.Read != OperandReadLiteral {
			rest = append(rest, p)
			continue
		}
		if u.APIModel == nil || u.APIModel.ID != DocumentOperandContract {
			return fmt.Errorf("[%d].read: literal-argument entries belong to document operations", i)
		}
		if err := validLiteralOperandPosition(p); err != nil {
			return fmt.Errorf("[%d]%w", i, err)
		}
		literal[p.Dependency]++
		nullSlot[p.Dependency] = nullSlot[p.Dependency] || p.Slot == nil
	}
	for dependency := range nullSlot {
		if nullSlot[dependency] && literal[dependency] != 1 {
			return errors.New(": a dependency with an unknown slot has only that entry")
		}
	}
	want := projectedOperandPositions(u)
	if !slices.EqualFunc(rest, want, func(a, b OperandPosition) bool {
		return CompareOperandPositions(a, b) == 0 && a.At == b.At && a.Read == b.Read
	}) {
		return errors.New(": projected entries differ from the saved facts")
	}
	return nil
}

// DocumentOperandContract is the only operation contract whose literal
// arguments the scanner reads; it equals analysispacks.MongoDBDocumentContract.
const DocumentOperandContract = "mongodb-document-query-v1"

func validLiteralOperandPosition(p OperandPosition) error {
	if p.Slot != nil && !slices.Contains(OperandDocumentSlots, *p.Slot) {
		return errors.New(".slot: outside the document slot vocabulary")
	}
	if !slices.Contains(OperandDocumentPositions, p.Position) {
		return errors.New(".position: outside the position vocabulary")
	}
	if (p.Position == "unknown") != (p.Reason != nil) || p.Reason != nil && !slices.Contains(OperandUnknownReasons, *p.Reason) {
		return errors.New(".reason: required exactly for an unknown position")
	}
	if (p.Slot == nil) != (p.Reason != nil && *p.Reason == "slot_unknown") {
		return errors.New(".slot: null exactly with reason slot_unknown")
	}
	if p.Slot == nil && p.KeyPath != nil {
		return errors.New(".key_path: null for an unknown slot")
	}
	if len(p.KeyPath) > OperandKeyPathSegments {
		return errors.New(".key_path: too many segments")
	}
	for _, key := range p.KeyPath {
		if len(key) > OperandKeyPathBytes || !utf8.ValidString(key) || strings.ContainsFunc(key, func(c rune) bool { return c < ' ' || c == 127 }) {
			return errors.New(".key_path: invalid segment")
		}
	}
	return nil
}

func operandEvidenceOf(d Dependency, at Evidence) bool {
	return at == d.Source || slices.Contains(d.Transfers, at)
}

// operandSlotRoles are the slots that saved literal-argument and rendering
// context entries give each dependency.
func operandSlotRoles(u CandidateUse) map[int][]string {
	roles := map[int][]string{}
	for _, p := range u.OperandPositions {
		if p.Slot != nil && (p.Read == OperandReadLiteral || p.Read == OperandReadXSSContext) {
			roles[p.Dependency] = append(roles[p.Dependency], *p.Slot)
		}
	}
	return roles
}

// operandWireVocabulary checks the closed vocabularies of one saved entry on
// the wire, so an unknown value is a schema failure rather than a reference
// failure. Slot and position depend on read, which may come later.
type operandWireVocabulary struct {
	values map[string]*string
}

func (v *operandWireVocabulary) scalar(field string) bool {
	switch field {
	case "slot", "position", "read", "reason":
		return true
	}
	return false
}

func (v *operandWireVocabulary) record(path, field string, token any) error {
	if v.values == nil {
		v.values = map[string]*string{}
	}
	switch value := token.(type) {
	case nil:
		if field == "position" || field == "read" {
			return fmt.Errorf("%s: non-null field is required", path)
		}
		v.values[field] = nil
	case string:
		v.values[field] = &value
	default:
		return fmt.Errorf("%s: invalid JSON type", path)
	}
	return nil
}

func (v *operandWireVocabulary) check(path string) error {
	read, slot, position, reason := v.values["read"], v.values["slot"], v.values["position"], v.values["reason"]
	if read == nil || position == nil {
		return nil // the required-field check reports the missing member
	}
	ok := true
	switch *read {
	case OperandReadLiteral:
		ok = (slot == nil || slices.Contains(OperandDocumentSlots, *slot)) && slices.Contains(OperandDocumentPositions, *position)
	case OperandReadXSSContext:
		ok = slot != nil && slices.Contains(OperandOutputContexts, *slot) && *position == *slot
	case OperandReadFact:
		ok = slot != nil && SafeInputLabel(*slot, 128) && *position == *slot
	default:
		ok = false
	}
	if reason != nil && !slices.Contains(OperandUnknownReasons, *reason) {
		ok = false
	}
	if !ok {
		return fmt.Errorf("%s: value outside the closed operand vocabulary", path)
	}
	return nil
}
