package langjs

import (
	"fmt"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Object-level authorization for Express (lane decision D-3). A candidate is a
// state change on a record the request selects:
//
//   - a Sequelize Model.update, destroy, increment or decrement with a where
//     option (https://sequelize.org/docs/v6/core-concepts/model-querying-basics/),
//   - an update, destroy or save on an instance that findByPk or findOne
//     returned for a request-selected key,
//   - an update or remove on a Mongo-style collection that the nosql family
//     already models.
//
// A key of the selector carries a request value that reaches it without a
// server-side lookup. A second key whose value is not the request's (a lookup
// result, or a request field that a middleware on the entry's chain overwrites
// before the handler) is recorded as an ownership_check guard in the
// query_scope form. Guards never suppress the record. Reads are not covered.
var sequelizeStaticWrites = map[string]string{"update": "update", "destroy": "delete", "increment": "update", "decrement": "update"}
var instanceWrites = map[string]string{"update": "update", "destroy": "delete", "save": "update"}
var collectionWrites = map[string]string{"update": "update", "remove": "delete"}

type authzSelector struct {
	subject   string
	operation string
	call      *sitter.Node
	pairs     map[string]*sitter.Node // selector key -> value node
	order     []string
	// written holds the value nodes an update writes; document is set when the
	// first of them is a Mongo-style update document (hardening 3 D-8).
	written  []*sitter.Node
	document bool
	// opaque marks a write the listed values do not describe in full: an
	// option object with a spread, or an instance that a call can change
	// before it is saved. Such a write is never "no".
	opaque bool
}

func (s *moduleSet) authorizationCandidates(out *analysis.AnalysisReport) {
	callables := map[string]analysis.Callable{}
	for _, c := range out.Callables {
		callables[c.ID] = c
	}
	bindings := map[string]string{}
	for _, b := range out.DispatchBindings {
		bindings[b.EntryID] = b.CallableID
	}
	nosqlCalls := map[string]bool{}
	for _, u := range out.Uses {
		if u.Kind == "nosql_query_candidate" {
			nosqlCalls[authzSpanKey(u.Sink.Span)] = true
		}
	}
	entries := append([]analysis.EntryPoint{}, out.Entries...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	for _, e := range entries {
		if e.Kind != "http" || e.HTTP == nil || e.HTTP.Method == "USE" || e.HTTP.Framework != "express" {
			continue
		}
		if e.Access != nil && e.Access.RejectsAll {
			continue
		}
		def := callables[bindings[e.ID]].Definition.Span
		m := s.modules[def.File]
		if m == nil || def.File == "" {
			continue
		}
		node := parse.NodeAt(m.tree.RootNode(), def.StartByte, def.EndByte)
		if node == nil {
			continue
		}
		fn, body := handlerFunction(node)
		if body == nil || fn == nil {
			continue
		}
		params := plainOrDestructuredParameters(fn, m.src)
		overwritten := s.chainOverwrites(out, e)
		walkCalls(body, func(call *sitter.Node) {
			if f := enclosingFunction(call); f != nil && f.StartByte() != fn.StartByte() {
				return
			}
			sel, ok := s.authzSelectorOf(m, call, params, nosqlCalls)
			if !ok {
				if read, found := s.authzReadOf(m, fn, call, params); found && !instanceWritten(m, fn, call) {
					s.recordAuthorizationRead(out, e, m, params, overwritten, read)
				}
				return
			}
			s.recordAuthorization(out, e, m, params, overwritten, sel)
		})
	}
}

func authzSpanKey(sp analysis.Span) string {
	return fmt.Sprintf("%s:%d:%d", sp.File, sp.StartByte, sp.EndByte)
}

// authzSelectorOf recognizes a protected operation and its selector.
func (s *moduleSet) authzSelectorOf(m *sourceModule, call *sitter.Node, p handlerParams, nosqlCalls map[string]bool) (authzSelector, bool) {
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || args == nil || fn.Kind() != "member_expression" {
		return authzSelector{}, false
	}
	obj := fn.ChildByFieldName("object")
	if obj == nil {
		return authzSelector{}, false
	}
	method := memberName(m, fn)
	// Mongo-style collection write, on a call the nosql family records.
	if op, ok := collectionWrites[method]; ok && nosqlCalls[authzSpanKey(m.evidence("x", call).Span)] && firstArg(args) != nil {
		name := obj.Utf8Text(m.src)
		if i := strings.LastIndex(name, "."); i >= 0 {
			name = name[i+1:]
		}
		sel := selectorFrom(m, "collection:"+name, op, call, firstArg(args))
		if doc := nthArg(args, 1); op == "update" && doc != nil {
			sel.written, sel.document = []*sitter.Node{doc}, true
		}
		return sel, true
	}
	if obj.Kind() != "identifier" {
		return authzSelector{}, false
	}
	name := obj.Utf8Text(m.src)
	// Sequelize static write on a verified model.
	if op, ok := sequelizeStaticWrites[method]; ok && !shadowed(call, name, m.src) && strings.HasPrefix(s.modelIdentity(m, name, 0), "sequelize:") {
		for i := uint(0); i < args.NamedChildCount(); i++ {
			if o := unwrapTS(args.NamedChild(i)); o != nil && o.Kind() == "object" {
				if w := property(o, "where", m.src); w != nil {
					sel := selectorFrom(m, "model:"+name, op, call, w)
					// Every argument before the options object is a written value
					// (update) or names the column and amount (increment, decrement).
					for j := uint(0); j < i && op == "update"; j++ {
						if v := args.NamedChild(j); v.Kind() != "comment" {
							sel.written = append(sel.written, v)
						}
					}
					if method == "increment" || method == "decrement" {
						// The amount is the `by` option, 1 when absent (Sequelize v6
						// API, Model.increment: "options.by: The number to increment by").
						if by := property(o, "by", m.src); by != nil {
							sel.written = append(sel.written, by)
						}
						sel.opaque = hasSpread(o)
					}
					return sel, true
				}
			}
		}
		return authzSelector{}, false
	}
	// Instance write on a record that findByPk or findOne returned.
	if op, ok := instanceWrites[method]; ok {
		init := unwrapTS(localConst(m, call, name))
		if init != nil && init.Kind() == "await_expression" && init.NamedChildCount() == 1 {
			init = init.NamedChild(0)
		}
		if init == nil || init.Kind() != "call_expression" {
			return authzSelector{}, false
		}
		ifn, iargs := init.ChildByFieldName("function"), init.ChildByFieldName("arguments")
		if ifn == nil || iargs == nil || ifn.Kind() != "member_expression" || firstArg(iargs) == nil {
			return authzSelector{}, false
		}
		model := ifn.ChildByFieldName("object")
		if model == nil || model.Kind() != "identifier" || shadowed(init, model.Utf8Text(m.src), m.src) || !strings.HasPrefix(s.modelIdentity(m, model.Utf8Text(m.src), 0), "sequelize:") {
			return authzSelector{}, false
		}
		var written []*sitter.Node
		opaque := false
		switch method {
		case "update":
			if v := firstArg(args); v != nil {
				written = []*sitter.Node{v}
			}
		case "save":
			written, opaque = instanceAssignments(m, call, name)
		}
		switch memberName(m, ifn) {
		case "findByPk":
			sel := authzSelector{subject: "model:" + model.Utf8Text(m.src), operation: op, call: call, pairs: map[string]*sitter.Node{"primary key": firstArg(iargs)}, order: []string{"primary key"}, written: written, opaque: opaque}
			return sel, true
		case "findOne":
			if o := unwrapTS(firstArg(iargs)); o != nil && o.Kind() == "object" {
				if w := property(o, "where", m.src); w != nil {
					sel := selectorFrom(m, "model:"+model.Utf8Text(m.src), op, call, w)
					sel.written, sel.opaque = written, opaque
					return sel, true
				}
			}
		}
	}
	return authzSelector{}, false
}

func selectorFrom(m *sourceModule, subject, op string, call, sel *sitter.Node) authzSelector {
	out := authzSelector{subject: subject, operation: op, call: call, pairs: map[string]*sitter.Node{}}
	obj := unwrapTS(sel)
	if obj == nil || obj.Kind() != "object" {
		return out
	}
	for i := uint(0); i < obj.NamedChildCount(); i++ {
		c := obj.NamedChild(i)
		switch c.Kind() {
		case "pair":
			if k, v := c.ChildByFieldName("key"), c.ChildByFieldName("value"); k != nil && v != nil {
				key := strings.Trim(k.Utf8Text(m.src), `"'`)
				out.pairs[key] = v
				out.order = append(out.order, key)
			}
		case "shorthand_property_identifier":
			out.pairs[c.Utf8Text(m.src)] = c
			out.order = append(out.order, c.Utf8Text(m.src))
		}
	}
	return out
}

// chainOverwrites returns the request fields that a middleware on the entry's
// registration call assigns before the handler, with the assignment evidence.
func (s *moduleSet) chainOverwrites(out *analysis.AnalysisReport, e analysis.EntryPoint) map[string]analysis.Evidence {
	m, _, chain, ok := s.entryStages(e)
	if !ok {
		return map[string]analysis.Evidence{}
	}
	return s.overwrittenFields(m, chain)
}

// entryStages returns the registration of an entry, with its module and the
// handlers of its route that run before the entry's handler.
func (s *moduleSet) entryStages(e analysis.EntryPoint) (*sourceModule, routeRegistration, []*sitter.Node, bool) {
	m := s.modules[e.Location.Span.File]
	if m == nil {
		return nil, routeRegistration{}, nil, false
	}
	reg, ok := m.registrationAt(e.Location.Span)
	if !ok || reg.call.Kind() != "call_expression" {
		return nil, routeRegistration{}, nil, false
	}
	stage := reg.last()
	if c := s.nodeHTTP[e.ID]; c != nil && c.pathOnly && reg.route != nil {
		stage = uint(c.pathIndex)
	}
	return m, reg, reg.stagesBefore(m.src, stage), true
}

// overwrittenFields returns the request fields that the given middleware
// arguments assign before the handler runs, keyed by the field's last name.
func (s *moduleSet) overwrittenFields(m *sourceModule, chain []*sitter.Node) map[string]analysis.Evidence {
	fields := map[string]analysis.Evidence{}
	for _, arg := range chain {
		hm, body, req, gaps := s.handler(m, arg)
		if body == nil || len(gaps) > 0 || req == "" {
			continue
		}
		var walk func(*sitter.Node)
		walk = func(x *sitter.Node) {
			if x == nil || (x != body && isFunction(x)) {
				return
			}
			if x.Kind() == "assignment_expression" {
				left := x.ChildByFieldName("left")
				if left != nil && left.Kind() == "member_expression" && chainRoot(left, hm.src) == req {
					fields[memberName(hm, left)] = hm.evidence("chain_overwrite", x)
				}
			}
			for j := uint(0); j < x.NamedChildCount(); j++ {
				walk(x.NamedChild(j))
			}
		}
		walk(body)
	}
	return fields
}

// requestKeyed reports whether a selector value is a request value that is not
// overwritten by the chain.
func (s *moduleSet) requestKeyed(m *sourceModule, value *sitter.Node, p handlerParams, overwritten map[string]analysis.Evidence) (*sitter.Node, bool) {
	src := s.requestValue(m, value, p, 0)
	if src == nil {
		return nil, false
	}
	if src.Kind() == "member_expression" {
		if _, ok := overwritten[memberName(m, src)]; ok {
			return nil, false
		}
	}
	return src, true
}

func (s *moduleSet) recordAuthorization(out *analysis.AnalysisReport, e analysis.EntryPoint, m *sourceModule, p handlerParams, overwritten map[string]analysis.Evidence, sel authzSelector) {
	var selecting []string
	var source *sitter.Node
	for _, key := range sel.order {
		if src, ok := s.requestKeyed(m, sel.pairs[key], p, overwritten); ok {
			selecting = append(selecting, key)
			if source == nil {
				source = src
			}
		}
	}
	if source == nil {
		return
	}
	var guards []analysis.AuthorizationGuard
	for _, key := range sel.order {
		if contains(selecting, key) {
			continue
		}
		v := sel.pairs[key]
		if lit := unwrapTS(v); lit == nil || isLiteralNode(lit) {
			continue // a constant scopes the write but not to the caller
		}
		ev := m.evidence("guard_test", v)
		if src := s.requestValue(m, v, p, 0); src != nil && src.Kind() == "member_expression" {
			if over, ok := overwritten[memberName(m, src)]; ok {
				ev = over
			}
		}
		guards = append(guards, analysis.AuthorizationGuard{Kind: analysis.GuardOwnership, Form: "query_scope", Evidence: ev})
	}
	sink := m.evidence(analysis.AuthorizationKind, sel.call)
	subject := m.evidence("subject_selection", source)
	operation := m.evidence("protected_operation", sel.call)
	access, _ := expressEntryAccess(e)
	accessEvidence := append([]analysis.Evidence{}, access.Sources...)
	if len(accessEvidence) == 0 {
		accessEvidence = []analysis.Evidence{e.Location}
	}
	safe := "no"
	switch e.HTTP.Method {
	case "GET", "HEAD", "OPTIONS":
		safe = "yes"
	}
	flowEvidence := []analysis.Evidence{asEvidenceKind(sink, "operation")}
	for _, g := range guards {
		flowEvidence = append(flowEvidence, g.Evidence)
	}
	facts := &analysis.AuthorizationFacts{
		Facets: []string{analysis.FacetObjectLevel}, SubjectClass: sel.subject, SubjectProvenance: analysis.SubjectRequestSelected,
		Operation:      analysis.StateChange{StorageKey: "js-" + sel.subject, Operation: sel.operation, Span: sink.Span},
		SecurityFields: []analysis.SecurityFieldFact{}, Guards: append([]analysis.AuthorizationGuard{}, guards...), MethodSafe: safe,
	}
	if sel.operation == "update" {
		facts.Written = s.writtenValues(m, p, sel)
	}
	evidence := map[string][]analysis.Evidence{
		"subject_selection": {subject}, "protected_operation": {operation}, "entry_access": accessEvidence,
		"control_flow": flowEvidence, "sink_binding": {asEvidenceKind(sink, "sink_binding")},
	}
	required := analysispacks.AuthorizationRoles()
	if len(guards) == 0 && len(s.collectionBinding(analysis.CandidateUse{Sink: sink})) > 0 {
		if check, write := s.participationEvidence(m, p, sel, access); check != nil && write != nil {
			evidence[analysis.ParticipationCheck] = []analysis.Evidence{m.evidence(analysis.ParticipationCheck, check)}
			evidence[analysis.ParticipationWrite] = []analysis.Evidence{m.evidence(analysis.ParticipationWrite, write)}
			handler := enclosingFunction(sel.call)
			evidence["participation_context"] = []analysis.Evidence{m.evidence("participation_context", handler)}
			if actor := firstArg(write.ChildByFieldName("arguments")); actor != nil {
				if verifiedClaim(m, actor, p, access) {
					evidence["participation_actor"] = []analysis.Evidence{m.evidence("participant_identity_source", actor)}
				} else {
					evidence["participation_actor"] = s.participationIdentitySource(m, actor)
				}
			}
			required = append(required, analysis.ParticipationCheck, analysis.ParticipationWrite, "participation_context", "participation_actor")
		}
	}
	out.Uses = append(out.Uses, analysis.CandidateUse{
		EntryID: e.ID, Kind: analysis.AuthorizationKind, Sink: sink, Authorization: facts,
		Dependencies: []analysis.Dependency{{Source: asEvidenceKind(subject, "input_source")}},
		APIModel:     analysispacks.AuthorizationContract(analysispacks.NodeAuthorizationOperation),
		Gaps:         []analysis.Gap{}, Assessment: analysis.Assessment{Status: "not_run"},
		Completeness: &analysis.Completeness{
			ClaimKind: "authorization", Required: required,
			Scope:    "One protected operation, the keys that select its record, the entry's access and the conditions that dominate it.",
			Evidence: evidence, Blockers: []analysis.Gap{}, Coverage: []analysis.Gap{},
		},
	})
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func isLiteralNode(n *sitter.Node) bool {
	switch n.Kind() {
	case "number", "string", "true", "false", "null", "undefined", "template_string":
		return n.Kind() != "template_string" || n.NamedChildCount() == 0
	}
	return false
}

// firstArg returns the first argument of a call, skipping comments that sit
// between the parenthesis and the argument.
func firstArg(args *sitter.Node) *sitter.Node {
	if args == nil {
		return nil
	}
	for i := uint(0); i < args.NamedChildCount(); i++ {
		if c := args.NamedChild(i); c.Kind() != "comment" {
			return c
		}
	}
	return nil
}

// instanceWritten reports that the record a read returned is also the receiver
// of an instance write in the handler. That write is an authorization
// candidate of its own and carries the claim on the record.
func instanceWritten(m *sourceModule, handler, read *sitter.Node) bool {
	parent := read.Parent()
	for parent != nil && (parent.Kind() == "await_expression" || parent.Kind() == "parenthesized_expression" || parent.Kind() == "as_expression") {
		parent = parent.Parent()
	}
	if parent == nil || parent.Kind() != "variable_declarator" {
		return false
	}
	id := parent.ChildByFieldName("name")
	if id == nil || id.Kind() != "identifier" {
		return false
	}
	written := false
	walkCalls(handler, func(call *sitter.Node) {
		fn := call.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "member_expression" {
			return
		}
		if obj := fn.ChildByFieldName("object"); obj != nil && obj.Kind() == "identifier" && obj.Utf8Text(m.src) == id.Utf8Text(m.src) {
			if _, ok := instanceWrites[memberName(m, fn)]; ok {
				written = true
			}
		}
	})
	return written
}

// instanceAssignments returns the values a handler puts on the instance name
// before a save call in the same function: the right side of each assignment
// to a member of it, plain or computed, and the arguments of each call that
// can change it (a method of the instance, or a call that receives it). opaque
// reports that such a call exists, so the assignments are not the whole write.
func instanceAssignments(m *sourceModule, save *sitter.Node, name string) (out []*sitter.Node, opaque bool) {
	fn := enclosingFunction(save)
	if fn == nil {
		return nil, true
	}
	instance := map[string]bool{name: true}
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if x == nil || x.StartByte() >= save.StartByte() {
			return
		}
		if x != fn && isFunction(x) {
			// A nested function that reads the instance may change it when called.
			opaque = opaque || mentionsName(m, x, instance)
			return
		}
		switch x.Kind() {
		case "assignment_expression", "augmented_assignment_expression":
			left := unwrapTS(x.ChildByFieldName("left"))
			root := left
			if left != nil && left.Kind() == "subscript_expression" {
				root = unwrapTS(left.ChildByFieldName("object"))
			}
			if left != nil && (left.Kind() == "member_expression" || left.Kind() == "subscript_expression") && chainRoot(root, m.src) == name {
				if index := left.ChildByFieldName("index"); index != nil {
					out = append(out, index)
				}
				if right := x.ChildByFieldName("right"); right != nil {
					out = append(out, right)
				}
			}
		case "call_expression":
			callee, args := x.ChildByFieldName("function"), x.ChildByFieldName("arguments")
			method := callee != nil && callee.Kind() == "member_expression" && chainRoot(callee, m.src) == name
			if args != nil && (method || mentionsName(m, args, instance)) {
				opaque = true
				for i := uint(0); i < args.NamedChildCount(); i++ {
					// The instance as an argument is the record, not a written value.
					if a := args.NamedChild(i); !mentionsName(m, a, instance) {
						out = append(out, a)
					}
				}
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(fn)
	return out, opaque
}

// hasSpread reports an object literal with a spread element.
func hasSpread(o *sitter.Node) bool {
	for i := uint(0); i < o.NamedChildCount(); i++ {
		if o.NamedChild(i).Kind() == "spread_element" {
			return true
		}
	}
	return false
}

// writtenValues is the D-8 fact of an update: whether any written value
// depends on the request, and the operators of an update document. "no" is
// stated only when every written value is built from literals and the listed
// values are the whole write; a value the scanner cannot follow to the request
// or to a literal, and a write a call can extend, is "unknown".
func (s *moduleSet) writtenValues(m *sourceModule, p handlerParams, sel authzSelector) *analysis.WrittenValues {
	w := &analysis.WrittenValues{RequestDependent: "unknown"}
	if sel.document && len(sel.written) > 0 {
		if doc := unwrapTS(sel.written[0]); doc != nil && doc.Kind() == "object" {
			for i := uint(0); i < doc.NamedChildCount(); i++ {
				if k := doc.NamedChild(i).ChildByFieldName("key"); k != nil {
					if key := strings.Trim(k.Utf8Text(m.src), `"'`); strings.HasPrefix(key, "$") {
						w.Operators = append(w.Operators, key)
					}
				}
			}
			sort.Strings(w.Operators)
		}
	}
	if len(sel.written) == 0 {
		if method := memberName(m, sel.call.ChildByFieldName("function")); (method == "increment" || method == "decrement") && !sel.opaque {
			// Model.increment({ where }) with no `by` option adds the default amount of 1.
			w.RequestDependent = "no"
		}
		return w
	}
	constant := !sel.opaque
	for _, v := range sel.written {
		if s.requestValue(m, v, p, 0) != nil {
			w.RequestDependent = "yes"
			return w
		}
		constant = constant && literalTree(unwrapTS(v))
	}
	if constant {
		w.RequestDependent = "no"
	}
	return w
}

// literalTree reports a value built only from literals, objects and arrays.
func literalTree(n *sitter.Node) bool {
	if n == nil {
		return false
	}
	switch n.Kind() {
	case "object", "array":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			if c.Kind() == "pair" {
				if k := c.ChildByFieldName("key"); k == nil || k.Kind() == "computed_property_name" {
					return false
				}
				c = unwrapTS(c.ChildByFieldName("value"))
			}
			if !literalTree(c) {
				return false
			}
		}
		return true
	case "unary_expression":
		return n.NamedChildCount() == 1 && literalTree(n.NamedChild(0))
	}
	return isLiteralNode(n)
}

// nthArg returns the argument at index n, not counting comments.
func nthArg(args *sitter.Node, n int) *sitter.Node {
	if args == nil {
		return nil
	}
	for i := uint(0); i < args.NamedChildCount(); i++ {
		if c := args.NamedChild(i); c.Kind() != "comment" {
			if n == 0 {
				return c
			}
			n--
		}
	}
	return nil
}
