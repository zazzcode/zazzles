package codescan

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

// savedOperandPosition is one saved uses[].operand_positions entry: where a
// dependency lands in its operation. Only the slot of a literal-argument or
// rendering-context entry becomes a claim role.
type savedOperandPosition struct {
	Dependency int      `json:"dependency"`
	Slot       *string  `json:"slot"`
	Position   string   `json:"position"`
	KeyPath    []string `json:"key_path"`
	At         evidence `json:"at"`
	Read       string   `json:"read"`
	Reason     *string  `json:"reason"`
}

const (
	operandReadLiteral    = "literal_argument"
	operandReadXSSContext = "xss_context"
	operandReadFact       = "existing_fact"
	// documentOperandContract is the only contract whose literal arguments
	// the scanner reads.
	documentOperandContract = "mongodb-document-query-v1"
)

// The closed vocabularies, held equal to the saved findings schema by
// TestOperandVocabularySchemaParity.
var (
	operandReads          = []string{operandReadLiteral, operandReadXSSContext, operandReadFact}
	operandDocumentSlots  = []string{"filter", "update", "document", "pipeline", "field", "options"}
	operandOutputContexts = []string{"html_text", "html_attribute", "unquoted_attribute", "url", "script", "style", "html_tag", "active_attribute", "template_code"}
	operandPositions      = []string{"whole", "field_value", "operator_value", "keys_and_values", "key", "expression",
		"literal", "code_text", "pattern", "field_name", "unknown"}
	operandUnknownReasons = []string{"argument_not_literal", "walk_limit", "slot_unknown", "key_or_value_ambiguous"}
)

// validateOperandPositions checks one use's entries against its own saved
// dependencies and facts, as the scanner's saved validation does.
func validateOperandPositions(u scanUse) error {
	if u.OperandPositions == nil {
		return nil
	}
	if len(u.OperandPositions) == 0 {
		return errors.New("invalid_schema: an empty operand position list is written as an absent field")
	}
	for _, p := range u.OperandPositions {
		if !operandVocabulary(p) {
			return errors.New("invalid_schema: operand position outside the closed vocabulary")
		}
	}
	literal, nullSlot := map[int]int{}, map[int]bool{}
	var rest []savedOperandPosition
	for n, p := range u.OperandPositions {
		if n > 0 && compareOperandPositions(u.OperandPositions[n-1], p) >= 0 {
			return referenceError("operand positions must be ordered and distinct")
		}
		if !validIndex(p.Dependency, len(u.Dependencies)) {
			return referenceError("operand position dependency index out of bounds")
		}
		d := u.Dependencies[p.Dependency]
		if p.At != d.Source && !slices.Contains(d.Transfers, p.At) {
			return referenceError("operand position does not cite its dependency's source or transfer")
		}
		if p.Read != operandReadLiteral {
			rest = append(rest, p)
			continue
		}
		if u.APIModel == nil || u.APIModel.ID != documentOperandContract || !validLiteralOperandPosition(p) {
			return referenceError("invalid literal-argument operand position")
		}
		literal[p.Dependency]++
		nullSlot[p.Dependency] = nullSlot[p.Dependency] || p.Slot == nil
	}
	for dependency, unknown := range nullSlot {
		if unknown && literal[dependency] != 1 {
			return referenceError("a dependency with an unknown slot has only that entry")
		}
	}
	if !slices.EqualFunc(rest, projectedOperandPositions(u), func(a, b savedOperandPosition) bool {
		return compareOperandPositions(a, b) == 0 && a.At == b.At && a.Read == b.Read
	}) {
		return referenceError("projected operand positions differ from the saved facts")
	}
	return nil
}

func operandVocabulary(p savedOperandPosition) bool {
	ok := false
	switch p.Read {
	case operandReadLiteral:
		ok = (p.Slot == nil || slices.Contains(operandDocumentSlots, *p.Slot)) && slices.Contains(operandPositions, p.Position)
	case operandReadXSSContext:
		ok = p.Slot != nil && slices.Contains(operandOutputContexts, *p.Slot) && p.Position == *p.Slot
	case operandReadFact:
		ok = p.Slot != nil && safeLabel(*p.Slot, 128) && p.Position == *p.Slot
	}
	return ok && (p.Reason == nil || slices.Contains(operandUnknownReasons, *p.Reason))
}

func validLiteralOperandPosition(p savedOperandPosition) bool {
	unknown := p.Position == "unknown"
	if unknown != (p.Reason != nil) || (p.Slot == nil) != (p.Reason != nil && *p.Reason == "slot_unknown") ||
		p.Slot == nil && p.KeyPath != nil || len(p.KeyPath) > 8 {
		return false
	}
	for _, key := range p.KeyPath {
		if len(key) > 64 || !utf8.ValidString(key) || strings.ContainsFunc(key, func(c rune) bool { return c < ' ' || c == 127 }) {
			return false
		}
	}
	return true
}

// projectedOperandPositions recomputes the entries the scanner projects for
// a use without literal-argument entries.
func projectedOperandPositions(u scanUse) []savedOperandPosition {
	if slices.ContainsFunc(u.OperandPositions, func(p savedOperandPosition) bool { return p.Read == operandReadLiteral }) {
		return nil
	}
	last := func(n int) evidence {
		d := u.Dependencies[n]
		if len(d.Transfers) > 0 {
			return d.Transfers[len(d.Transfers)-1]
		}
		return d.Source
	}
	var out []savedOperandPosition
	for n, roles := range baseDescriptorRoles(u) {
		for _, role := range roles {
			out = append(out, savedOperandPosition{Dependency: n, Slot: &role, Position: role, At: last(n), Read: operandReadFact})
		}
	}
	if x := u.XSS; x != nil && len(x.Paths) == 0 && slices.Contains(operandOutputContexts, x.OutputContext) {
		for n := range u.Dependencies {
			context := x.OutputContext
			out = append(out, savedOperandPosition{Dependency: n, Slot: &context, Position: context, At: last(n), Read: operandReadXSSContext})
		}
	}
	slices.SortStableFunc(out, compareOperandPositions)
	return out
}

// compareOperandPositions is the saved order: dependency, cited span, slot
// and position; key path and reason break remaining ties.
func compareOperandPositions(a, b savedOperandPosition) int {
	optional := func(s *string) string {
		if s == nil {
			return ""
		}
		return "\x01" + *s
	}
	path := func(p []string) string {
		if p == nil {
			return ""
		}
		return "\x01" + strings.Join(p, "\x00")
	}
	return cmp.Or(cmp.Compare(a.Dependency, b.Dependency),
		cmp.Compare(a.At.Span.StartByte, b.At.Span.StartByte), cmp.Compare(a.At.Span.EndByte, b.At.Span.EndByte),
		cmp.Compare(optional(a.Slot), optional(b.Slot)), cmp.Compare(a.Position, b.Position),
		cmp.Compare(path(a.KeyPath), path(b.KeyPath)), cmp.Compare(optional(a.Reason), optional(b.Reason)))
}

// operandSlotRoles are the roles saved literal-argument and rendering-context
// entries add to each dependency.
func operandSlotRoles(u scanUse) map[int][]string {
	roles := map[int][]string{}
	for _, p := range u.OperandPositions {
		if p.Slot != nil && (p.Read == operandReadLiteral || p.Read == operandReadXSSContext) {
			roles[p.Dependency] = append(roles[p.Dependency], *p.Slot)
		}
	}
	return roles
}
