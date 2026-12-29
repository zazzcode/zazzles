package langjs

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (f *flow) transfer(v value, kind string, n *sitter.Node) value {
	out := v
	if len(v.configuration) > 0 {
		state := ""
		if nonContentNode(n, f.module.src) {
			state = analysis.ConfiguredNonContent
		}
		out.configuration = v.configuration.Transfer(f.module.evidence(kind, n), state)
	}
	if v.grpcInput != nil {
		out.grpcTransfers = append(append([]analysis.Evidence{}, v.grpcTransfers...), f.module.evidence(kind, n))
		if len(out.grpcTransfers) > 64 {
			out.grpcTransfers = out.grpcTransfers[:64]
			out.gaps = append(out.gaps, f.gap("transfer_limit", "gRPC object exceeds 64 transfer steps", n))
		}
	}
	if v.graphqlArgs != nil {
		out.graphqlTransfers = append(append([]analysis.Evidence{}, v.graphqlTransfers...), f.module.evidence(kind, n))
		if len(out.graphqlTransfers) > 64 {
			out.graphqlTransfers = out.graphqlTransfers[:64]
			out.gaps = append(out.gaps, f.gap("transfer_limit", "GraphQL object exceeds 64 transfer steps", n))
		}
	}
	out.deps = nil
	out.gaps = append([]analysis.Gap{}, out.gaps...)
	for _, d := range v.deps {
		if len(d.Transfers) >= 64 {
			out.gaps = append(out.gaps, f.gap("transfer_limit", "dependency exceeds 64 transfer steps", n))
			out.deps = append(out.deps, d)
			continue
		}
		d.Transfers = append(append([]analysis.Evidence{}, d.Transfers...), f.module.evidence(kind, n))
		out.deps = append(out.deps, d)
	}
	return out
}

// maxJoinDepth bounds the objects inside each other that either joins field by field. Below it
// an object is one value, with all its sources.
const maxJoinDepth = 4

// either is a value that can be a or b: an alternative of a condition, or a member of a list.
// Each field can come from both sides, so neither side decides a field alone.
func (f *flow) either(a, b value, at *sitter.Node) value {
	same := sameObject(a, b)
	return f.join(a, b, same, same, at, 0)
}

// sameObject reports two states of one object, for example after the branches of a condition.
func sameObject(a, b value) bool { return a.object != nil && a.object == b.object }

// join joins two values field by field. exactA and exactB say how a side answers for a field
// that it does not name, see fieldOf.
func (f *flow) join(a, b value, exactA, exactB bool, at *sitter.Node, depth int) value {
	out := combine(a, b)
	out.opened = max(out.opened, metBy(a, b), metBy(b, a))
	if a.fields == nil && b.fields == nil {
		return out
	}
	if out.fields = nil; depth == maxJoinDepth {
		return f.notEstablished(out, at)
	}
	if depth == 0 && fieldTree(a, maxFieldTree)+fieldTree(b, maxFieldTree) >= maxFieldTree {
		depth = maxJoinDepth - 1
	}
	out.fields = make(map[string]value, len(a.fields)+len(b.fields))
	for _, side := range []map[string]value{a.fields, b.fields} {
		for name := range side {
			if _, done := out.fields[name]; done {
				continue
			}
			x, y := f.fieldOf(a, name, exactA, at), f.fieldOf(b, name, exactB, at)
			same := sameObject(x, y)
			out.fields[name] = f.join(x, y, same, same, at, depth+1)
		}
	}
	out.allFields = a.allFields && b.allFields
	return out
}

// anyOf is one of several values.
func (f *flow) anyOf(values []value, at *sitter.Node) value {
	v := value{}
	for i, next := range values {
		if i == 0 {
			v = combine(v, next)
			v.allFields, v.object = next.allFields, next.object
		} else {
			v = f.either(v, next, at)
		}
	}
	return v
}

// fieldOf is a field of one side: its known value, a read of the stored row, or all that the side
// can hold. An object that was written out without the field gives nothing when the answer is
// exact: a copy of an object that stands right there, or one object before and after a branch.
// Otherwise code that was not followed can have set the field, before or after this place. What
// the object holds is then kept, as a value whose way into the field is not established.
func (f *flow) fieldOf(v value, name string, exact bool, at *sitter.Node) value {
	field, known := v.fields[name]
	switch {
	case known:
		return field
	case v.model != "" && v.read != nil:
		return f.rowField(v, name, at)
	case v.allFields && exact:
		return field
	case v.allFields:
		return f.notEstablished(originsOf(v), at)
	}
	return originsOf(v)
}

// notEstablished marks origins that can be in a value, with no step of the code that puts them
// there. No output of it is protected or confirmed by them.
func (f *flow) notEstablished(v value, at *sitter.Node) value {
	if withoutOrigin(v) {
		return v
	}
	v = f.transfer(v, fieldNotEstablished, at)
	v.gaps = append(v.gaps, f.gap("unknown_transfer", "an object here does not name the field that is read; code that was not followed can have set it", at))
	return v
}

// fieldNotEstablished is the kind of the step that notEstablished adds.
const fieldNotEstablished = "field_not_established"

// writtenHere reports an expression that makes its object in this place, so that no other code
// can have changed it before it is copied.
func writtenHere(n *sitter.Node) bool {
	n = unwrapTS(n)
	switch n.Kind() {
	case "object":
		return true
	case "parenthesized_expression":
		return writtenHere(n.NamedChild(n.NamedChildCount() - 1))
	case "binary_expression":
		return writtenHere(n.ChildByFieldName("right")) && (n.ChildByFieldName("operator").Kind() == "&&" || writtenHere(n.ChildByFieldName("left")))
	case "ternary_expression":
		return writtenHere(n.ChildByFieldName("consequence")) && writtenHere(n.ChildByFieldName("alternative"))
	}
	return false
}

func combine(a, b value) value {
	if len(b.disclosureRows) > 0 {
		a.disclosureRows = joinDisclosureRows(a.disclosureRows, b.disclosureRows)
	}
	a.opened = max(a.opened, b.opened)
	if a.object != b.object {
		a.object = nil
	}
	a.allFields = false // only a join that looks at the fields can say so, see either
	// An expression may transform a literal. Only a direct alias or a modeled
	// value-selection join can carry an exact literal into its result.
	a.outboundLiterals = nil
	a.outboundUnresolved = a.outboundUnresolved || b.outboundUnresolved
	a.configuration = parse.JoinConfiguration(a.configuration, b.configuration)
	if a.pathArchive == "" {
		a.pathArchive = b.pathArchive
	}
	if a.pathArchiveBinding == nil {
		a.pathArchiveBinding = b.pathArchiveBinding
	}
	if a.model == "" {
		opened := a.opened
		a.takeModel(b)
		a.opened = opened
		a.readAlternatives = append([]analysis.Evidence{}, b.readAlternatives...)
	}
	if a.fields == nil && b.fields != nil {
		a.fields = b.fields
	}
	if a.templateFile == "" {
		a.templateFile = b.templateFile
	}
	a.outputHTML = a.outputHTML || b.outputHTML
	a.routeResponse = a.routeResponse && b.routeResponse
	a.domNode = a.domNode || b.domNode
	a.jqueryNode = a.jqueryNode || b.jqueryNode
	a.urlParams = a.urlParams || b.urlParams
	if a.trustedContext == "" {
		a.trustedContext = b.trustedContext
	}
	if a.apiPath == "" {
		a.apiPath, a.apiMethod, a.responseField = b.apiPath, b.apiMethod, b.responseField
	} else if b.apiPath != "" && (b.apiPath != a.apiPath || b.responseField != a.responseField) {
		a.responseField = "*"
	}
	if a.outputContext == "" {
		a.outputContext = b.outputContext
	}
	// A web object kind survives only an accumulation from an empty value.
	switch {
	case a.web == b.web:
	case a.web == "" && len(a.deps) == 0:
		a.web = b.web
	case b.web == "" && len(b.deps) == 0:
	default:
		a.web = ""
	}
	// An identical source path reached twice (for example an unchanged value on
	// two merged branches) is one path; distinct transfer sequences stay separate.
	deps := append([]analysis.Dependency{}, a.deps...)
	seen := map[string]bool{}
	for _, d := range deps {
		seen[dependencyKey(d)] = true
	}
	for _, d := range b.deps {
		if k := dependencyKey(d); !seen[k] {
			seen[k] = true
			deps = append(deps, d)
		}
	}
	a.deps = deps
	a.gaps = append(append([]analysis.Gap{}, a.gaps...), b.gaps...)
	if len(a.deps) > 64 {
		a.deps = a.deps[:64]
		a.gaps = append(a.gaps, analysis.Gap{Kind: "dependency_limit", Detail: "more than 64 dependencies; remaining paths unexamined", At: a.deps[0].Source.Span})
	}
	if len(a.gaps) > 64 {
		a.gaps = uniqueGaps(a.gaps)
	}
	if len(a.gaps) > 64 {
		if limits := loopLimits(a); len(limits) > 0 {
			a.gaps[0] = limits[0] // this limit bars a protection, so it stays
		}
		a.gaps = append(a.gaps[:63], analysis.Gap{Kind: "gap_limit", Detail: "additional uncertainty reasons omitted", At: a.gaps[0].At})
	}
	return a
}

// addNewSources appends the dependencies of more whose source deps does not
// already have.
func addNewSources(deps, more []analysis.Dependency) []analysis.Dependency {
	have := map[analysis.Span]bool{}
	for _, d := range deps {
		have[d.Source.Span] = true
	}
	out := deps
	for _, d := range more {
		if !have[d.Source.Span] {
			have[d.Source.Span] = true
			out = append(append([]analysis.Dependency{}, out...), d)
		}
	}
	return out
}

// tagBranch appends a branch condition to the selected dependencies of a value
// and of its nested fields, so a field read later keeps the same precondition.
func tagBranch(v value, branch analysis.Evidence, selected func(analysis.Dependency) bool, depth int) value {
	v.configuration = v.configuration.Transfer(branch, "")
	v.outboundLiterals = tagDestinationLiterals(v.outboundLiterals, branch)
	v.deps = append([]analysis.Dependency{}, v.deps...)
	for i, d := range v.deps {
		if selected(d) {
			d.Transfers = append(append([]analysis.Evidence{}, d.Transfers...), branch)
			v.deps[i] = d
		}
	}
	if len(v.fields) > 0 && depth < 8 {
		fields := map[string]value{}
		for k, field := range v.fields {
			fields[k] = tagBranch(field, branch, selected, depth+1)
		}
		v.fields = fields
	}
	return v
}

func dependencyKey(d analysis.Dependency) string {
	var b strings.Builder
	key := func(e analysis.Evidence) {
		fmt.Fprintf(&b, "%s:%s:%d:%d;", e.Kind, e.Span.File, e.Span.StartByte, e.Span.EndByte)
	}
	b.WriteString(d.StorageKey + "|" + d.SinkSlot + "|" + d.OutputContext + "|" + d.ResponseField + "|")
	key(d.Source)
	for _, e := range d.Transfers {
		key(e)
	}
	return b.String()
}

func copyValues(in map[string]value) map[string]value {
	out := map[string]value{}
	for k, v := range in {
		out[k] = v
	}
	return out
}

func joinField(base, segment string) string {
	switch {
	case base == "":
		return segment
	case segment == "[]":
		return base + "[]"
	}
	return base + "." + segment
}

// assignLocalField records a write such as result.data[0] = v into the fields of
// a local object value. Model instances keep their storage semantics instead.
func (f *flow) assignLocalField(left *sitter.Node, v value) bool {
	var path []string
	n := left
	for n != nil && (n.Kind() == "member_expression" || n.Kind() == "subscript_expression") {
		segment := writtenKey(n, f.module.src)
		if segment == "" {
			segment = "[]"
		}
		path = append([]string{segment}, path...)
		n = n.ChildByFieldName("object")
	}
	if n == nil || n.Kind() != "identifier" || len(path) == 0 {
		return false
	}
	name := n.Utf8Text(f.module.src)
	base, ok := f.env[name]
	if !ok || base.model != "" || base.domNode || f.client != nil {
		return false
	}
	f.env[name] = f.withField(base, path, v, left)
	return true
}

func (f *flow) withField(base value, path []string, v value, at *sitter.Node) value {
	fields := map[string]value{}
	for k, old := range base.fields {
		fields[k] = old
		if path[0] == "[]" {
			fields[k] = f.either(old, originsOf(v), at) // the key can be any of them
		}
	}
	child := v
	if len(path) > 1 {
		child = f.withField(fields[path[0]], path[1:], v, at)
	}
	if fieldTree(child, maxFieldTree) >= maxFieldTree {
		child.fields = nil // its sources stay in child.deps
	}
	fields[path[0]] = child
	out := combine(base, v)
	out.fields, out.object, out.allFields = fields, base.object, base.allFields && path[0] != "[]"
	return out
}

// maxFieldTree bounds the values below one field. A read of an unknown field gives the whole
// object, so o.a = wrap(o.a) puts the object into itself, and each such line doubles the tree.
const maxFieldTree = 512

// fieldTree counts the values of a tree up to limit.
func fieldTree(v value, limit int) int {
	n := 1
	for _, field := range v.fields {
		if n >= limit {
			break
		}
		n += fieldTree(field, limit-n)
	}
	return n
}

// fieldValue resolves a JSON path (as produced by joinField) in a value's fields.
func fieldValue(v value, path string) (value, bool) {
	if path == "" {
		return v, true
	}
	for _, segment := range strings.Split(strings.ReplaceAll(path, "[]", ".[]"), ".") {
		if segment == "" {
			continue
		}
		next, ok := v.fields[segment]
		if !ok {
			return value{}, false
		}
		v = next
	}
	return v, true
}

// defaultProjection binds a shorthand destructuring default, `{ name = fallback }`.
// The local is the projected property when present and the fallback otherwise,
// so it keeps both values' dependencies. Aliased defaults stay unsupported.
func (f *flow) defaultProjection(binding *sitter.Node, v value) bool {
	if binding.Kind() != "object_assignment_pattern" {
		return false
	}
	left, right := binding.ChildByFieldName("left"), binding.ChildByFieldName("right")
	if left == nil || left.Kind() != "shorthand_property_identifier_pattern" {
		return false
	}
	name := left.Utf8Text(f.module.src)
	fallback := f.eval(right)
	if f.web != nil && v.web != "" {
		if wv, ok := f.webProjection(v, name, left); ok {
			f.env[name] = combine(wv, f.transfer(fallback, "assignment", right))
			return true
		}
	}
	projected := v
	if field, ok := v.fields[name]; ok && (v.model != "" || len(v.deps) == 0) {
		projected = field
	}
	f.env[name] = combine(f.transfer(projected, "field_projection", left), f.transfer(fallback, "assignment", right))
	return true
}

// patternBinding returns the local name, property and key node of one object
// pattern entry: `{ id }` or `{ id: orderId }`.
// aliasBinding reads a renamed property of an object pattern: the local name,
// the property key and the default value, if any.
func aliasBinding(b *sitter.Node, src []byte) (local string, key, fallback *sitter.Node) {
	if b.Kind() != "pair_pattern" {
		return "", nil, nil
	}
	k, v := b.ChildByFieldName("key"), b.ChildByFieldName("value")
	if k == nil || v == nil || k.Kind() != "property_identifier" {
		return "", nil, nil
	}
	if v.Kind() == "assignment_pattern" {
		v, fallback = v.ChildByFieldName("left"), v.ChildByFieldName("right")
	}
	if v == nil || v.Kind() != "identifier" {
		return "", nil, nil
	}
	return v.Utf8Text(src), k, fallback
}

func patternBinding(b *sitter.Node, src []byte) (local, prop string, key *sitter.Node) {
	switch b.Kind() {
	case "shorthand_property_identifier_pattern":
		return b.Utf8Text(src), b.Utf8Text(src), b
	case "pair_pattern":
		k, v := b.ChildByFieldName("key"), b.ChildByFieldName("value")
		if k != nil && v != nil && v.Kind() == "identifier" {
			return v.Utf8Text(src), k.Utf8Text(src), k
		}
	}
	return "", "", nil
}
