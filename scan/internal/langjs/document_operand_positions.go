package langjs

import (
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Operand positions of a database package operation.
//
// For each dependency the walk records the argument slot it lands in and the
// position inside that argument. It reads only the call's own literal
// arguments and locates a dependency only by span: its saved source or one of
// its saved transfers lies inside an argument, or an identifier inside an
// argument resolves lexically to a declaration whose span is a saved transfer
// of that dependency. A position is stated only for shapes recognized end to
// end; everything else is unknown with its reason.

// documentArgumentSlots are the slots of each method's arguments by index.
var documentArgumentSlots = map[string][]string{
	"find": {"filter"}, "findOne": {"filter"}, "countDocuments": {"filter"}, "count": {"filter"},
	"deleteOne": {"filter"}, "deleteMany": {"filter"}, "remove": {"filter"}, "findOneAndDelete": {"filter"},
	"updateOne": {"filter", "update"}, "updateMany": {"filter", "update"}, "update": {"filter", "update"},
	"findOneAndUpdate": {"filter", "update"},
	"replaceOne":       {"filter", "document"}, "findOneAndReplace": {"filter", "document"},
	"insertOne": {"document"}, "insertMany": {"document"},
	"aggregate": {"pipeline"},
	"distinct":  {"field", "filter"},
}

var (
	logicalOperators    = map[string]bool{"$and": true, "$or": true, "$nor": true}
	comparisonOperators = map[string]bool{"$eq": true, "$ne": true, "$gt": true, "$gte": true, "$lt": true, "$lte": true,
		"$in": true, "$nin": true, "$all": true, "$size": true}
	arrayOperators = map[string]bool{"$in": true, "$nin": true, "$all": true}
	// Update operators whose operand names fields by key; those in
	// fieldValueUpdates take each field's value as data.
	keyedUpdates      = map[string]bool{"$set": true, "$setOnInsert": true, "$inc": true, "$push": true, "$addToSet": true, "$unset": true, "$rename": true, "$min": true, "$max": true, "$mul": true, "$pull": true}
	fieldValueUpdates = map[string]bool{"$set": true, "$setOnInsert": true, "$inc": true, "$push": true, "$addToSet": true, "$min": true, "$max": true, "$mul": true}
	// accumulatorCode are the $accumulator members that hold function text.
	accumulatorCode   = map[string]bool{"init": true, "accumulate": true, "merge": true, "finalize": true}
	conversionNatives = map[string]bool{"String": true, "Number": true, "Boolean": true, "parseInt": true, "parseFloat": true}
)

const (
	maxOperandSearchNodes = 256
	maxOperandWalkHops    = 256
)

// documentOperandPositions records the operand positions of every native
// document operation. It runs after the last dependency rewrite in this package.
func (s *moduleSet) documentOperandPositions(r *analysis.AnalysisReport) {
	for i := range r.Uses {
		u := &r.Uses[i]
		if u.APIModel == nil || u.APIModel.ID != analysispacks.MongoDBDocumentContract || len(u.Dependencies) == 0 {
			continue
		}
		u.OperandPositions = s.operandPositions(u)
		analysis.SortOperandPositions(u.OperandPositions)
	}
}

func (s *moduleSet) operandPositions(u *analysis.CandidateUse) []analysis.OperandPosition {
	unknown := func(i int) analysis.OperandPosition {
		reason := "slot_unknown"
		return analysis.OperandPosition{Dependency: i, Position: "unknown", At: lastEvidence(u.Dependencies[i]), Read: analysis.OperandReadLiteral, Reason: &reason}
	}
	var out []analysis.OperandPosition
	m := s.modules[u.Sink.Span.File]
	var call *sitter.Node
	if m != nil {
		call = parse.NodeAt(m.tree.RootNode(), u.Sink.Span.StartByte, u.Sink.Span.EndByte)
	}
	var fn, args *sitter.Node
	if call != nil && call.Kind() == "call_expression" {
		fn, args = call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	}
	// A spread argument fills slots the syntax does not show.
	if fn == nil || args == nil || fn.Kind() != "member_expression" || documentArgumentSlots[memberName(m, fn)] == nil ||
		slices.ContainsFunc(namedArgs(args), func(a *sitter.Node) bool { return a.Kind() == "spread_element" }) {
		for i := range u.Dependencies {
			out = append(out, unknown(i))
		}
		return out
	}
	w := operandWalk{m: m, method: memberName(m, fn), args: namedArgs(args), deps: u.Dependencies}
	for i := range u.Dependencies {
		entries, located := w.dependency(i)
		if !located {
			out = append(out, unknown(i))
			continue
		}
		for _, e := range entries {
			e.Dependency = i
			if !slices.ContainsFunc(out, func(x analysis.OperandPosition) bool { return analysis.CompareOperandPositions(x, e) == 0 }) {
				out = append(out, e)
			}
		}
	}
	return out
}

func lastEvidence(d analysis.Dependency) analysis.Evidence {
	if n := len(d.Transfers); n > 0 {
		return d.Transfers[n-1]
	}
	return d.Source
}

type operandWalk struct {
	m      *sourceModule
	method string
	args   []*sitter.Node
	deps   []analysis.Dependency
}

// operandOccurrence is one place a dependency is found in an argument.
// itself is true when the node holds the dependency's source value itself.
type operandOccurrence struct {
	node   *sitter.Node
	at     analysis.Evidence
	itself bool
}

// slot is the slot of argument i, or "" when the argument has none.
func (w operandWalk) slot(i int) string {
	listed := documentArgumentSlots[w.method]
	if i < len(listed) {
		return listed[i]
	}
	if i == len(listed) && unwrapTS(w.args[i]).Kind() == "object" {
		return "options"
	}
	return ""
}

// dependency returns the entries of one dependency. located is false when
// the dependency has no occurrence, or one in an argument without a slot.
func (w operandWalk) dependency(i int) ([]analysis.OperandPosition, bool) {
	var out []analysis.OperandPosition
	for ai, arg := range w.args {
		occurrences, truncated := w.occurrences(i, arg)
		if len(occurrences) == 0 {
			continue
		}
		slot := w.slot(ai)
		if slot == "" {
			return nil, false
		}
		for _, o := range occurrences {
			position, reason, path := w.position(slot, ai, arg, o)
			if truncated {
				// The reference search stopped at its bound in this argument.
				position, reason, path = "unknown", "walk_limit", nil
			}
			e := analysis.OperandPosition{Slot: &slot, Position: position, At: o.at, Read: analysis.OperandReadLiteral, KeyPath: path}
			if reason != "" {
				e.Reason = &reason
			}
			out = append(out, e)
		}
	}
	return out, len(out) > 0
}

// chainEntry reads where dependency d's own chain enters the call: read is
// its first transfer inside the arguments, if any, and carrier the index of
// the last declaration (assignment, field projection or parameter binding)
// before that read, or -1.
func (w operandWalk) chainEntry(d analysis.Dependency) (carrier int, read analysis.Span, hasRead bool) {
	start, end := int(w.args[0].StartByte()), int(w.args[len(w.args)-1].EndByte())
	carrier = -1
	for k, t := range d.Transfers {
		if t.Span.File == w.m.file && t.Span.StartByte >= start && t.Span.EndByte <= end {
			return carrier, t.Span, true
		}
		switch t.Kind {
		case "assignment", "field_projection", "parameter_binding":
			carrier = k
		}
	}
	return carrier, analysis.Span{}, false
}

// occurrences lists the innermost occurrences of dependency i inside arg, and
// whether the reference search stopped at its bound.
//
// An occurrence is where the dependency's own chain enters the call. A name
// counts only when it resolves to the chain's carrying declaration, the last
// one before the chain's first read inside the arguments; a name declared by
// an earlier step belongs to the dependency that stops there. With a read
// inside the arguments, the name must lie inside that read. Without one, a
// name that another dependency with the same chain up to the carrier reads
// inside its own read is that dependency's. A name read as the object of a
// member access is never an occurrence: the flow records the member read as a
// transfer of the dependency for that member.
func (w operandWalk) occurrences(i int, arg *sitter.Node) ([]operandOccurrence, bool) {
	d := w.deps[i]
	root := w.m.tree.RootNode()
	carrier, read, hasRead := w.chainEntry(d)
	claimedByOther := func(n *sitter.Node) bool {
		for e, other := range w.deps {
			if e == i || other.Source != d.Source || len(other.Transfers) <= carrier {
				continue
			}
			oc, oread, ok := w.chainEntry(other)
			if ok && oc == carrier && slices.Equal(other.Transfers[:carrier+1], d.Transfers[:carrier+1]) &&
				oread.StartByte <= int(n.StartByte()) && int(n.EndByte()) <= oread.EndByte {
				return true
			}
		}
		return false
	}
	var found []operandOccurrence
	inside := func(e analysis.Evidence) *sitter.Node {
		if e.Span.File != w.m.file || e.Span.StartByte < int(arg.StartByte()) || e.Span.EndByte > int(arg.EndByte()) {
			return nil
		}
		return parse.NodeAt(root, e.Span.StartByte, e.Span.EndByte)
	}
	if n := inside(d.Source); n != nil {
		found = append(found, operandOccurrence{n, d.Source, true})
	}
	for k, t := range d.Transfers {
		if n := inside(t); n != nil {
			found = append(found, operandOccurrence{n, t, valueItself(w.m, d, k)})
		}
	}
	visited := 0
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if visited >= maxOperandSearchNodes {
			return
		}
		visited++
		if d.Source.Span.File == w.m.file && int(n.StartByte()) == d.Source.Span.StartByte && int(n.EndByte()) == d.Source.Span.EndByte {
			return // the source is already an occurrence
		}
		switch n.Kind() {
		case "arrow_function", "function_expression", "function", "generator_function", "class", "method_definition":
			return
		case "identifier", "shorthand_property_identifier":
			if p := n.Parent(); p != nil && (p.Kind() == "member_expression" || p.Kind() == "subscript_expression") && sameNode(p.ChildByFieldName("object"), n) {
				return
			}
			if b := resolveLexical(w.m, n); b != nil {
				for j, t := range d.Transfers {
					if t.Span.File == w.m.file && b.declares(t.Span) && (t.Kind == "assignment" || t.Kind == "field_projection" || t.Kind == "parameter_binding") {
						entered := j == carrier && (hasRead && read.StartByte <= int(n.StartByte()) && int(n.EndByte()) <= read.EndByte ||
							!hasRead && !claimedByOther(n))
						if entered && !b.written(w.m) {
							found = append(found, operandOccurrence{n, t, valueItself(w.m, d, j)})
						}
						break
					}
				}
			}
			return
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(arg)
	// A member read inside a longer member read of the same dependency is
	// the path to it, not a place it lands.
	found = slices.DeleteFunc(found, func(o operandOccurrence) bool {
		return o.at.Kind == "property_read" && slices.ContainsFunc(found, func(x operandOccurrence) bool {
			return x.at.Kind == "property_read" && nodeContains(x.node, o.node) && !sameNode(x.node, o.node)
		})
	})
	// Keep only occurrences that contain no other occurrence.
	var out []operandOccurrence
	for i, o := range found {
		inner := true
		for j, x := range found {
			if i != j && nodeContains(o.node, x.node) && (!sameNode(o.node, x.node) || j < i) {
				inner = false
				break
			}
		}
		if inner {
			out = append(out, o)
		}
	}
	return out, visited >= maxOperandSearchNodes
}

func nodeContains(outer, inner *sitter.Node) bool {
	return outer.StartByte() <= inner.StartByte() && inner.EndByte() <= outer.EndByte()
}

// Steps of the path from an argument to an occurrence, read bottom-up.
const (
	stepKey          = iota // the value of a literal key
	stepIndex               // an array element
	stepComputedKey         // inside a computed key
	stepComputedPair        // the value of a pair whose key is computed
	stepSpread              // the operand of a spread element in an object
	stepRegExp              // the first argument of a native RegExp constructor
)

type operandStep struct {
	kind int
	key  string
}

// position classifies one occurrence. It returns the position, the reason of
// an unknown position and the key path of a known one.
func (w operandWalk) position(slot string, ai int, arg *sitter.Node, o operandOccurrence) (string, string, []string) {
	if o.node.Kind() == "pair" {
		return pairPosition(w.m, o.node)
	}
	if !o.itself {
		return "unknown", "argument_not_literal", nil
	}
	var steps []operandStep // bottom-up
	derived := false
	n := o.node
	for hops := 0; !sameNode(n, arg); hops++ {
		p := n.Parent()
		if p == nil || hops >= maxOperandWalkHops {
			return "unknown", "walk_limit", nil
		}
		step, transparent, ok := w.relation(p, n)
		if !ok {
			return "unknown", "argument_not_literal", nil
		}
		if step != nil {
			steps = append(steps, *step)
		} else if !transparent {
			derived = true
		}
		if p.Kind() == "arguments" {
			p = p.Parent() // past the arguments to the constructor or conversion call
		}
		n = p
	}
	if len(steps) == 0 {
		if derived {
			return "unknown", "argument_not_literal", nil
		}
		if slot == "field" {
			return "field_name", "", []string{}
		}
		return "whole", "", []string{}
	}
	path := make([]operandStep, len(steps))
	for i, s := range steps {
		path[len(steps)-1-i] = s
	}
	keys := make([]string, 0, len(path))
	for _, s := range path {
		switch s.kind {
		case stepKey:
			keys = append(keys, s.key)
		case stepIndex:
			keys = append(keys, s.key)
		case stepComputedKey:
			keys = append(keys, analysis.OperandComputedKey)
		}
		if len(keys) > analysis.OperandKeyPathSegments || len(s.key) > analysis.OperandKeyPathBytes {
			return "unknown", "walk_limit", nil
		}
	}
	position := classifyPath(slot, w.method, w.args[ai].Kind() == "array" || unwrapTS(w.args[ai]).Kind() == "array", path)
	if position == "" {
		return "unknown", "argument_not_literal", nil
	}
	return position, "", keys
}

// relation reads how child n sits in parent p. It returns a path step, or
// transparent when p passes n's value through unchanged, or ok false for any
// construct the walk does not read. A step of neither kind (a conversion,
// a concatenation, a choice) still lands a value derived from n.
func (w operandWalk) relation(p, n *sitter.Node) (*operandStep, bool, bool) {
	src := w.m.src
	switch p.Kind() {
	case "parenthesized_expression", "as_expression", "satisfies_expression", "non_null_expression", "type_assertion":
		return nil, true, true
	case "template_substitution", "template_string":
		return nil, false, true
	case "binary_expression":
		// The value of a choice is one of its operands; the left operand of
		// && lands only when falsy, so it is left unknown.
		switch op := p.ChildByFieldName("operator"); op.Utf8Text(src) {
		case "+", "||", "??":
			return nil, false, true
		case "&&":
			if sameNode(p.ChildByFieldName("right"), n) {
				return nil, false, true
			}
		}
	case "ternary_expression":
		if sameNode(p.ChildByFieldName("consequence"), n) || sameNode(p.ChildByFieldName("alternative"), n) {
			return nil, false, true
		}
	case "pair":
		key := p.ChildByFieldName("key")
		if sameNode(key, n) {
			if n.Kind() == "computed_property_name" {
				return &operandStep{kind: stepComputedKey}, false, true
			}
			return nil, false, false
		}
		if sameNode(p.ChildByFieldName("value"), n) {
			if k, ok := literalKey(w.m, key); ok {
				return &operandStep{kind: stepKey, key: k}, false, true
			}
			return &operandStep{kind: stepComputedPair}, false, true
		}
	case "computed_property_name":
		return nil, true, true
	case "object":
		switch n.Kind() {
		case "pair", "spread_element":
			return nil, true, true
		case "shorthand_property_identifier":
			return &operandStep{kind: stepKey, key: n.Utf8Text(src)}, false, true
		}
	case "spread_element":
		if parent := p.Parent(); parent != nil && parent.Kind() == "object" {
			return &operandStep{kind: stepSpread}, false, true
		}
	case "array":
		index := 0
		for i := uint(0); i < p.NamedChildCount(); i++ {
			c := p.NamedChild(i)
			if sameNode(c, n) {
				return &operandStep{kind: stepIndex, key: strconv.Itoa(index)}, false, true
			}
			if c.Kind() != "comment" {
				index++
			}
		}
	case "arguments":
		c := p.Parent()
		if c == nil || len(namedArgs(p)) == 0 || !sameNode(namedArgs(p)[0], n) {
			return nil, false, false
		}
		switch c.Kind() {
		case "new_expression":
			if ctor := c.ChildByFieldName("constructor"); ctor != nil && ctor.Kind() == "identifier" && ctor.Utf8Text(src) == "RegExp" && nativeGlobal(w.m, ctor) {
				return &operandStep{kind: stepRegExp}, false, true
			}
		case "call_expression":
			if f := c.ChildByFieldName("function"); f != nil && f.Kind() == "identifier" && conversionNatives[f.Utf8Text(src)] && nativeGlobal(w.m, f) {
				return nil, false, true
			}
		}
		return nil, false, false
	case "call_expression":
		// A conversion call is reached through its arguments node.
		return nil, false, false
	}
	return nil, false, false
}

// classifyPath reads a top-down path. It returns "" for a shape it does not
// recognize.
func classifyPath(slot, method string, arrayArgument bool, path []operandStep) string {
	// A spread with further steps below it spreads a literal object: its keys
	// join the enclosing object, so the step is dropped. Only a spread of the
	// value itself supplies keys and values.
	if len(path) > 0 && path[len(path)-1].kind == stepSpread {
		return "keys_and_values"
	}
	path = slices.DeleteFunc(slices.Clone(path), func(s operandStep) bool { return s.kind == stepSpread })
	queryLanguage := slot == "filter" || slot == "pipeline" || slot == "update" && arrayArgument
	for j := len(path) - 1; j >= 0; j-- {
		s := path[j]
		switch s.kind {
		case stepComputedKey:
			return "key"
		case stepComputedPair:
			return ""
		case stepRegExp:
			if queryLanguage {
				return "pattern"
			}
			return ""
		case stepKey:
			if !queryLanguage {
				continue
			}
			parent := ""
			if j > 0 && path[j-1].kind == stepKey {
				parent = path[j-1].key
			}
			switch {
			case s.key == "$where", s.key == "body" && parent == "$function", accumulatorCode[s.key] && parent == "$accumulator":
				return "code_text"
			case s.key == "$literal":
				return "literal"
			case s.key == "$expr":
				return "expression"
			case s.key == "$regex":
				return "pattern"
			}
		}
	}
	switch {
	case slot == "filter":
		return filterPosition(path)
	case slot == "pipeline" || slot == "update" && arrayArgument:
		if len(path) >= 2 && path[0].kind == stepIndex && path[1].kind == stepKey {
			if expressionStages[path[1].key] {
				return "expression"
			}
			if path[1].key == "$match" && slot == "pipeline" {
				return filterPosition(path[2:])
			}
		}
	case slot == "update":
		if len(path) >= 1 && path[0].kind == stepKey && keyedUpdates[path[0].key] {
			if len(path) == 1 {
				return "keys_and_values"
			}
			if len(path) == 2 && path[1].kind == stepKey && fieldValueUpdates[path[0].key] && fieldName(path[1].key) {
				return "field_value"
			}
		}
	case slot == "document" || slot == "options":
		if len(path) == 1 && path[0].kind == stepKey && fieldName(path[0].key) {
			return "field_value"
		}
	}
	return ""
}

// filterPosition: a field value or an operator operand under only $and, $or
// or $nor arrays.
func filterPosition(path []operandStep) string {
	for len(path) >= 2 && path[0].kind == stepKey && logicalOperators[path[0].key] && path[1].kind == stepIndex {
		path = path[2:]
	}
	if len(path) == 0 || path[0].kind != stepKey || !fieldName(path[0].key) {
		return ""
	}
	switch {
	case len(path) == 1:
		return "field_value"
	case len(path) == 2 && path[1].kind == stepKey && comparisonOperators[path[1].key]:
		return "operator_value"
	case len(path) == 3 && path[1].kind == stepKey && arrayOperators[path[1].key] && path[2].kind == stepIndex:
		return "operator_value"
	}
	return ""
}

func fieldName(key string) bool { return !strings.HasPrefix(key, "$") }

// pairPosition reads an occurrence that is a whole pair: the dependency is in
// its key or its value, and only a computed key without a reference in the
// value settles which.
func pairPosition(m *sourceModule, pair *sitter.Node) (string, string, []string) {
	key, value := pair.ChildByFieldName("key"), pair.ChildByFieldName("value")
	if key == nil || value == nil || key.Kind() != "computed_property_name" {
		return "unknown", "argument_not_literal", nil
	}
	if holdsReference(value) {
		return "unknown", "key_or_value_ambiguous", nil
	}
	return "key", "", nil
}

func holdsReference(n *sitter.Node) bool {
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier", "member_expression", "subscript_expression", "this":
		return true
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if holdsReference(n.NamedChild(i)) {
			return true
		}
	}
	return false
}

// literalKey reads a property key written as a name, a string without escape
// sequences, or a decimal integer.
func literalKey(m *sourceModule, key *sitter.Node) (string, bool) {
	if key == nil {
		return "", false
	}
	switch key.Kind() {
	case "property_identifier":
		return key.Utf8Text(m.src), true
	case "string":
		text := ""
		for i := uint(0); i < key.NamedChildCount(); i++ {
			c := key.NamedChild(i)
			if c.Kind() != "string_fragment" {
				return "", false
			}
			text += c.Utf8Text(m.src)
		}
		return text, true
	case "number":
		text := key.Utf8Text(m.src)
		if _, err := strconv.ParseUint(text, 10, 32); err == nil && (text == "0" || text[0] != '0') {
			return text, true
		}
	}
	return "", false
}

// valueItself reports that dependency d's value at its transfer j is the
// source value itself or a field read from it: every step from the source to
// that transfer is in the sink module and reads exactly the previous step,
// without parentheses and type casts, or a name declared by it whose variable
// is not reassigned. The
// steps are a declaration, a shorthand or renamed destructuring, an await, a
// member read by name, and a request parameter read by `.get('name')`.
func valueItself(m *sourceModule, d analysis.Dependency, j int) bool {
	if d.Source.Span.File != m.file {
		return false
	}
	root := m.tree.RootNode()
	prev := d.Source.Span
	for k := 0; k <= j; k++ {
		t := d.Transfers[k]
		if t.Span.File != m.file {
			return false
		}
		n := parse.NodeAt(root, t.Span.StartByte, t.Span.EndByte)
		if n == nil {
			return false
		}
		var init *sitter.Node
		switch t.Kind {
		case "assignment":
			if n.Kind() != "variable_declarator" || n.ChildByFieldName("name") == nil || n.ChildByFieldName("name").Kind() != "identifier" {
				return false
			}
			init = n.ChildByFieldName("value")
		case "field_projection":
			if n.Kind() == "string_fragment" && t.Span.StartByte >= prev.StartByte && t.Span.EndByte <= prev.EndByte {
				continue // the parameter name inside a request read already taken
			}
			init = projectionInitializer(n)
		case "await", "await_request_read":
			if n.Kind() != "await_expression" || n.NamedChildCount() != 1 {
				return false
			}
			init = n.NamedChild(0)
		case "property_read":
			if n.Kind() != "member_expression" || n.ChildByFieldName("property") == nil || n.ChildByFieldName("property").Kind() != "property_identifier" {
				return false
			}
			init = n.ChildByFieldName("object")
		case "request_read":
			init = parameterGetReceiver(m, n)
		default:
			return false
		}
		if !readsStep(m, unwrapTS(init), prev) {
			return false
		}
		prev = t.Span
	}
	return true
}

// readsStep: n is exactly the previous step, or a name declared by it whose
// variable is not reassigned.
func readsStep(m *sourceModule, n *sitter.Node, prev analysis.Span) bool {
	if n == nil {
		return false
	}
	if int(n.StartByte()) == prev.StartByte && int(n.EndByte()) == prev.EndByte {
		return true
	}
	if n.Kind() != "identifier" {
		return false
	}
	b := resolveLexical(m, n)
	return b != nil && b.declares(prev) && !b.written(m)
}

// parameterGetReceiver is the receiver of `receiver.get('name')` with one
// string argument, or nil.
func parameterGetReceiver(m *sourceModule, n *sitter.Node) *sitter.Node {
	if n.Kind() != "call_expression" {
		return nil
	}
	fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
	if fn == nil || args == nil || fn.Kind() != "member_expression" || memberName(m, fn) != "get" {
		return nil
	}
	if list := namedArgs(args); len(list) != 1 || list[0].Kind() != "string" {
		return nil
	}
	return fn.ChildByFieldName("object")
}

// projectionInitializer is the initializer of a declaration `const { name } =
// init` (or `{ name = fallback }`) whose shorthand pattern is n, or nil.
func projectionInitializer(n *sitter.Node) *sitter.Node {
	p := n.Parent()
	if n.Kind() == "property_identifier" && p != nil && p.Kind() == "pair_pattern" && sameNode(p.ChildByFieldName("key"), n) {
		// `{ key: name }` reads key; the flow records the key's span.
		if v := p.ChildByFieldName("value"); v == nil || v.Kind() != "identifier" {
			return nil
		}
		n, p = p, p.Parent()
	} else if n.Kind() != "shorthand_property_identifier_pattern" {
		return nil
	}
	if p != nil && p.Kind() == "object_assignment_pattern" && sameNode(p.ChildByFieldName("left"), n) {
		p = p.Parent()
	}
	if p == nil || p.Kind() != "object_pattern" {
		return nil
	}
	d := p.Parent()
	if d == nil || d.Kind() != "variable_declarator" || !sameNode(d.ChildByFieldName("name"), p) {
		return nil
	}
	return d.ChildByFieldName("value")
}

// nativeGlobal reports that name refers to the global binding: no
// declaration in scope, no import and no assignment of it in the module.
func nativeGlobal(m *sourceModule, name *sitter.Node) bool {
	text := name.Utf8Text(m.src)
	if _, imported := m.imports[text]; imported || m.bindingWrites().assigned[text] {
		return false
	}
	return resolveLexical(m, name) == nil
}
