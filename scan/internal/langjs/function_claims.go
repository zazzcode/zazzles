package langjs

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// claimBody is the body of the function of a function entry, for the claim of one record.
type claimBody struct {
	m     *sourceModule
	fn    *sitter.Node
	body  *sitter.Node
	shown analysis.Evidence      // the body in the context of the record
	held  map[analysis.Span]bool // unread calls whose result goes on to the operation
}

// functionBody returns the body of the function that the project does not call, as the
// handler of a route is the body that a claim reads. It returns nil for every other entry,
// when a part of the way to the operation stands in another function (direct), when a step of
// the value on that way is of a kind that is not read (stepsRead), when the
// value is changed or read in a way that is not followed (unfollowed), and when a statement
// of the body is not understood (controlContextAnchored): such a record keeps its missing
// control flow, so no answer makes it a finding.
func (s *moduleSet) functionBody(u *analysis.CandidateUse, entry analysis.EntryPoint, covered func(*analysis.CandidateUse, analysis.Gap) bool) *claimBody {
	m := s.modules[entry.Location.Span.File]
	if entry.Kind != analysis.FunctionEntryKind || m == nil {
		return nil
	}
	fn := parse.NodeAt(m.tree.RootNode(), entry.Location.Span.StartByte, entry.Location.Span.EndByte)
	if fn == nil || fn.ChildByFieldName("body") == nil {
		return nil
	}
	b := &claimBody{m: m, fn: fn, body: fn.ChildByFieldName("body")}
	if !b.direct(s, u) || !s.stepsRead(u) || b.unfollowed(s, u) {
		return nil
	}
	at := parse.Span(m.file, b.body)
	for _, e := range u.Context {
		if e.Kind != "invoked_callable" || e.Span != at {
			continue
		}
		b.shown = e
		_, missing := controlContextAnchored(m, b.body, claimAnchors(u))
		for _, g := range missing {
			if covered == nil || !covered(u, g) {
				return nil
			}
		}
		return b
	}
	return nil
}

// direct reports that the function itself gets each value of the operation and holds the
// operation, or the call of the helper on the way to it, and that no helper on the way does
// that in a callback. What a function around this one, a callback or a constructor checks is
// not read.
func (b *claimBody) direct(s *moduleSet, u *analysis.CandidateUse) bool {
	if insideFunction(b.fn) {
		return false
	}
	at := parse.Span(b.m.file, b.fn)
	for _, d := range u.Dependencies {
		if !within(d.Source.Span, at) {
			return false
		}
	}
	found := false
	for _, a := range claimAnchors(u) {
		m := s.modules[a.File]
		if m == nil {
			return false
		}
		n := parse.NodeAt(m.tree.RootNode(), a.StartByte, a.EndByte)
		if n == nil {
			return false
		}
		around := functionAround(n)
		if within(a, at) {
			if !sameNode(around, b.fn) {
				return false
			}
			found = true
		} else if around != nil && insideFunction(around) {
			return false
		}
	}
	return found
}

// readSteps are the kinds of steps (analysis.Dependency.Transfers) that a value of a function
// entry may take to the operation: syntax of the language, whose meaning is known. A call is
// the one other kind, because unreadResults names it unless its result is followed. Each kind
// that is not here, also one that is added later, keeps the record in Review.
var readSteps = map[string]bool{
	"assignment": true, "await": true, "conditional_value": true, "field_projection": true,
	"parameter_binding": true, "property_read": true, "return_value": true,
	branchTruePrecondition: true, branchFalsePrecondition: true,
	"call_argument_dependency": true,
}

// readExpressions are the nodes that a step of the kind expression may have. The kind covers
// each node that has no kind of its own, also new Clean(m.a) and yield, which run other code.
var readExpressions = map[string]bool{
	"array": true, "pair": true, "spread_element": true, "parenthesized_expression": true,
	"binary_expression": true, "unary_expression": true, "sequence_expression": true,
	"template_string": true, "template_substitution": true,
	"as_expression": true, "satisfies_expression": true, "type_assertion": true, "non_null_expression": true,
}

// stepsRead reports that each step of each value between the entry and the operation is of a
// kind that is read. A value with more steps than the flow keeps has the gap transfer_limit.
func (s *moduleSet) stepsRead(u *analysis.CandidateUse) bool {
	for _, d := range u.Dependencies {
		for _, t := range d.Transfers {
			if readSteps[t.Kind] {
				continue
			}
			m := s.modules[t.Span.File]
			if t.Kind != "expression" || m == nil {
				return false
			}
			n := parse.NodeAt(m.tree.RootNode(), t.Span.StartByte, t.Span.EndByte)
			if n == nil || !readExpressions[n.Kind()] {
				return false
			}
		}
	}
	return true
}

// insideFunction reports a function that is written inside another one, also as the method of
// a class there.
func insideFunction(fn *sitter.Node) bool {
	for p := fn.Parent(); p != nil; p = p.Parent() {
		if aFunction(p) {
			return true
		}
	}
	return false
}

// unfollowed reports a write of the value or of a member of it under a condition, such as
// if (!ok(m.a)) m.a = 'x', and a callback that a method of the value gets, such as
// m.list.forEach((x) => check(x)). A route does not follow them either.
func (b *claimBody) unfollowed(s *moduleSet, u *analysis.CandidateUse) bool {
	names, found := b.valueNames(u), false
	walkNodes(b.body, func(n *sitter.Node) {
		switch n.Kind() {
		case "assignment_expression", "augmented_assignment_expression":
			left := n.ChildByFieldName("left")
			if left == nil || !b.writes(left, names) {
				return
			}
			statement := n.Parent()
			found = found || left.Kind() != "identifier" && !replaced(left, u, b.m.src) || statement.Kind() != "expression_statement" || !sameNode(statement.Parent(), b.body)
		case "call_expression":
			if b.ofValue(n.ChildByFieldName("function"), names) {
				found = found || slices.ContainsFunc(namedArgs(n.ChildByFieldName("arguments")), func(arg *sitter.Node) bool {
					_, named := s.resolve(b.m, arg.Utf8Text(b.m.src))
					return aFunction(arg) || named != nil && aFunction(named)
				})
			}
		}
	})
	return found
}

// writes reports the target of an assignment that is a name or a member of the value, or a
// pattern that holds one: [m.a] = clean(m).
func (b *claimBody) writes(left *sitter.Node, names map[string]bool) bool {
	if left.Kind() != "object_pattern" && left.Kind() != "array_pattern" {
		return b.ofValue(left, names)
	}
	found := false
	walkNodes(left, func(n *sitter.Node) {
		switch n.Kind() {
		case "identifier", "shorthand_property_identifier_pattern", "member_expression", "subscript_expression":
			found = found || b.ofValue(n, names)
		}
	})
	return found
}

// replaced reports a write after which the operation reads the new value alone. The flow keeps
// the old value beside the new one (withField), and only a member that is named by its
// properties, in the write and in each read, is told apart: not after m[k] = clean(m[k]), and
// not when m.a = clean(m.a) is read as m['a'] or through const { a } = m.
func replaced(left *sitter.Node, u *analysis.CandidateUse, src []byte) bool {
	root, _, _ := strings.Cut(memberPath(left.Utf8Text(src)), ".") // empty for a key: no read has it
	source := slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return d.Source.Text == root })
	for _, d := range u.Dependencies {
		if source && d.Source.Text != root {
			continue // another parameter
		}
		if len(memberReads(d, root)) == 0 {
			return false
		}
	}
	return true
}

// ofValue reports an expression that starts at a name of the value: m.data.dir or
// m.list.map(...) for m.
func (b *claimBody) ofValue(n *sitter.Node, names map[string]bool) bool {
	for n != nil {
		if names[n.Utf8Text(b.m.src)] {
			return true
		}
		if n.Kind() == "call_expression" {
			n = n.ChildByFieldName("function")
		} else {
			n = n.ChildByFieldName("object")
		}
	}
	return false
}

// otherMember reports a member such as m.id, when the operation reads m.a: neither is part of
// the other. When the record does not name each member that is read, as after a write, it is
// false.
func otherMember(n *sitter.Node, u *analysis.CandidateUse, src []byte) bool {
	member := memberPath(n.Utf8Text(src))
	root, _, _ := strings.Cut(member, ".")
	other := false
	for _, d := range u.Dependencies {
		if d.Source.Text != root {
			continue
		}
		reads := memberReads(d, root)
		if len(reads) == 0 || slices.ContainsFunc(reads, func(read string) bool {
			return strings.HasPrefix(read, member) || strings.HasPrefix(member, read)
		}) {
			return false
		}
		other = true
	}
	return other
}

// memberReads are the members of root that a dependency reads on its way. There are none when it
// also reads a member that is not named by its properties.
func memberReads(d analysis.Dependency, root string) []string {
	var reads []string // req.query.a replaces req.query, which was read on the way to it
	for _, t := range d.Transfers {
		if t.Kind != "property_read" {
			continue
		}
		read := memberPath(t.Text)
		if read == "" {
			return nil
		}
		if len(reads) > 0 && strings.HasPrefix(read, reads[len(reads)-1]) {
			reads = reads[:len(reads)-1]
		}
		if strings.HasPrefix(read, root+".") {
			reads = append(reads, read)
		}
	}
	return reads
}

var plainMember = regexp.MustCompile(`^[\w$]+(\??\.[\w$]+)+$`)

// memberPath is the text of a member that is named by its properties only, with a point after
// each: m.data.a. for m.data?.a. It is empty for every other text.
func memberPath(text string) string {
	if !plainMember.MatchString(text) {
		return ""
	}
	return strings.ReplaceAll(text, "?.", ".") + "."
}

// valueNames are the names that the values of the operation have on their way to it, and the
// variables that hold a plain copy of one of their members.
func (b *claimBody) valueNames(u *analysis.CandidateUse) map[string]bool {
	names := map[string]bool{}
	for _, d := range u.Dependencies {
		for _, name := range parse.CommandDepNames(d) {
			names[name] = true
		}
	}
	walkNodes(b.body, func(n *sitter.Node) {
		if n.Kind() != "variable_declarator" {
			return
		}
		if v := n.ChildByFieldName("value"); v != nil && (v.Kind() == "identifier" || v.Kind() == "member_expression") && b.ofValue(v, names) && !otherMember(v, u, b.m.src) {
			for _, name := range patternNames(n.ChildByFieldName("name"), b.m.src) {
				names[name] = true
			}
		}
	})
	return names
}

// helpers follows the value of the operation into the calls of the function, as the chain of
// a route does for its handler: the code of each function of the project that gets it, and a
// gap for each call whose code is not known.
func (b *claimBody) helpers(s *moduleSet, u *analysis.CandidateUse) ([]analysis.Evidence, []analysis.Gap) {
	names := b.valueNames(u)
	var fields []string
	walkNodes(b.fn, func(n *sitter.Node) {
		if n.Kind() == "member_expression" && b.ofValue(n, names) && !otherMember(n, u, b.m.src) {
			fields = append(fields, n.Utf8Text(b.m.src))
		}
	})
	var gaps []analysis.Gap
	for _, name := range slices.Sorted(maps.Keys(names)) {
		gaps = append(gaps, s.inputHelperGaps(b.m, b.fn, name, fields)...)
	}
	b.held = map[analysis.Span]bool{}
	for _, g := range s.unreadResults(u) {
		b.held[g.At] = true
		gaps = append(gaps, g)
	}
	var code []analysis.Evidence
	// readsInput takes job.payload.name for the value only when the list has its field, name.
	before := s.contextFields
	for _, field := range fields {
		if part := strings.SplitN(field, ".", 3); len(part) == 3 {
			s.contextFields = append(slices.Clip(s.contextFields), part[2])
		}
	}
	s.inputHelpers(b.m, b.body, &code, map[string]bool{}, 0, names)
	s.contextFields = before
	// The identifier of a record covers its context: code that it shows is not added again.
	code = slices.DeleteFunc(code, func(e analysis.Evidence) bool {
		return slices.ContainsFunc(u.Context, func(shown analysis.Evidence) bool { return within(e.Span, shown.Span) })
	})
	return code, parse.DedupeGaps(gaps)
}

// unreadResults gives a gap for each call on the way of the value whose result goes on to the
// operation and whose code is not known: m.a.clean() may check or change the value, in the
// function itself and in a helper on the way. The value stands before the method there, not in
// the arguments, so inputHelperGaps does not see it.
func (s *moduleSet) unreadResults(u *analysis.CandidateUse) []analysis.Gap {
	var gaps []analysis.Gap
	for _, d := range u.Dependencies {
		for _, t := range d.Transfers {
			m := s.modules[t.Span.File]
			if t.Kind != "call_argument_dependency" || m == nil {
				continue
			}
			call := parse.NodeAt(m.tree.RootNode(), t.Span.StartByte, t.Span.EndByte)
			if call == nil || call.Kind() != "call_expression" || nativeStringOperation(m, call) {
				continue
			}
			gaps = append(gaps, analysis.Gap{Kind: analysis.UnreadCallGap, Detail: "call receiving checked input lacks a definition: " + call.ChildByFieldName("function").Utf8Text(m.src), At: t.Span})
		}
	}
	return gaps
}

// knownCall reports a call that is known by its binding, not by the name of a method: an
// operation of the path module, a decoder or a conversion of the platform, and toString of what
// one of these gives. A family covers the gap of other calls by name too, such as ctx.download
// as a method that answers a request. That says nothing about a result that is the operand.
func knownCall(m *sourceModule, n *sitter.Node) bool {
	if n == nil || n.Kind() != "call_expression" {
		return false
	}
	if _, ok := nodePathModuleOp(m, n); ok || nodeRealpathCall(m, n) {
		return true
	}
	if fn := n.ChildByFieldName("function"); fn != nil && fn.Kind() == "member_expression" && fn.ChildByFieldName("property").Utf8Text(m.src) == "toString" {
		return knownCall(m, fn.ChildByFieldName("object"))
	}
	return jsDeserializationTransfer(m, n)
}

// holdsBack reports the gap of an unread call whose result is the operand: no family drops it.
func (b *claimBody) holdsBack(s *moduleSet, g analysis.Gap) bool {
	m := s.modules[g.At.File]
	return g.Kind == analysis.UnreadCallGap && b.held[g.At] && m != nil && !knownCall(m, parse.NodeAt(m.tree.RootNode(), g.At.StartByte, g.At.EndByte))
}

// holds reports a gap inside the body. The control flow of the body says nothing about a
// statement of another function.
func (b *claimBody) holds(g analysis.Gap) bool {
	return within(g.At, b.shown.Span)
}
