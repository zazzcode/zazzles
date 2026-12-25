package langjs

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// helperExpansion bounds one handler's helper-call traversal. The stack stops
// recursion along the current path; budget counts call expansions, not unique names.
type helperExpansion struct {
	budget int
	stack  map[string]bool
	// storeWrites holds the ids of server-held stores written in this flow (keyed_store_lookup.go).
	storeWrites map[string]bool
	// sideWalks counts the side walks for database package operations (package_origin_flow.go).
	sideWalks int
	// aliases holds renamed destructured properties, by module file and local
	// name, for database package operations only (package_origin_flow.go).
	aliases map[string]value
	// aliasWalk marks a side walk that already reads the aliases.
	aliasWalk bool
	// pageLimit is the first use of this in a class page that is not read (next_class_pages.go).
	pageLimit *analysis.Gap
	// pageMethods and pageEntered hold the methods of a class page by name, and those read by place.
	pageMethods map[string]originRef
	pageEntered map[string]bool
	// open marks a walk in which no literal argument decides a condition (walkOpen).
	open bool
}

type boundParam struct {
	name string
	node *sitter.Node
	// optional marks a parameter with a default value, so omitting it is not unknown.
	optional     bool
	defaultValue *sitter.Node
}

// responseArgument reports an argument at position i of a call that is the response of
// the route that the flow reads: its name, or a value that is a plain alias of it.
func (f *flow) responseArgument(call *sitter.Node, i int, arg value) bool {
	if arg.routeResponse {
		return true
	}
	if nodes := call.ChildByFieldName("arguments"); nodes != nil && uint(i) < nodes.NamedChildCount() {
		if n := nodes.NamedChild(uint(i)); n.Kind() == "identifier" {
			return f.responseName(n.Utf8Text(f.module.src))
		}
	}
	return false
}

// responseName reports the name of the response of the route that the flow reads.
func (f *flow) responseName(name string) bool {
	return name != "" && (name == f.response || name == f.redirectResponse)
}

// enterHelper analyzes a same-file or relative-imported function body.
// entered means sinks inside the body were sought. precise means the call result
// is the modeled return value rather than a may-dependency on every argument.
func (f *flow) enterHelper(call *sitter.Node, name string, args []value) (ret value, entered bool, precise bool) {
	if f.helpers == nil || callHasSpread(call) {
		return value{}, false, false
	}
	if f.witness != nil {
		if plan := f.witness.plan.calls[call.Id()]; plan != nil {
			return f.instantiateJSWitness(call, plan, args)
		}
	}
	hm, helper := f.set.resolveCall(f.module, call)
	// An object method is entered only when the shared module lookup alone finds
	// it; its result is then not used (lookupOnlyCall).
	method := helper != nil && helper.Kind() == "method_definition" && f.set.lookupOnlyCall(f.module, call)
	var byName []analysis.Gap
	if helper == nil && f.outside != nil {
		// On the way to a dangerous call, the method of an object is followed as far as
		// its class is known. Its result is not used.
		if fns := f.outside.methodsOf(f.module, call); len(fns) == 1 {
			hm, helper, method = fns[0].m, fns[0].n, true
			byName = []analysis.Gap{{Kind: "callee_by_name", Detail: "this function was found by the name of the method in the call: another function can stand there", At: parse.Span(hm.file, helper)}}
		}
	}
	page, ofPage := f.pageCallee(call)
	if ofPage {
		hm, helper, method = page.m, page.n, true
	}
	if hm == nil || helper == nil || !supportedCallee(helper) && !method {
		return value{}, false, false
	}
	params, ok := functionParameters(helper, hm.src)
	if !ok || len(args) > len(params) {
		return value{}, false, false
	}
	key := fmt.Sprintf("%s:%d", hm.file, helper.StartByte())
	if f.helpers.stack[key] {
		if f.closedSummaryCall(call, hm, helper, args) {
			return value{}, true, true
		}
		g := f.gap("recursive_helper", "recursive helper call is not re-entered: "+name, call)
		f.gaps = append(f.gaps, g)
		return value{}, false, false
	}
	if f.helpers.budget <= 0 || f.depth >= 3 {
		// A closed summary stands in for the refused expansion (spec §8b D-14).
		if f.closedSummaryCall(call, hm, helper, args) {
			return value{}, true, true
		}
		if ret, entered, precise := f.summaryWitnessCall(call, hm, helper, args); entered {
			return ret, entered, precise
		}
		kind := "helper_call_limit"
		// Unrelated helpers that cannot close over request data are not path blockers
		// (path_modeled.go); keep that classification on the shared single pass.
		if pathUnrelatedHelper(args, helper) {
			kind = "path_unrelated_helper_limit"
		}
		f.gaps = append(f.gaps, f.gap(kind, "helper call expansion reached its depth or count limit: "+name, call))
		return value{}, false, false
	}
	f.helpers.budget--
	f.helpers.stack[key] = true
	defer delete(f.helpers.stack, key)

	f.context = append(f.context, hm.evidence("helper_definition", helper))
	before := len(f.gaps)
	child := flow{
		loggingReport:  f.loggingReport,
		configuredLogs: f.configuredLogs,
		client:         f.client,
		registration:   f.registration,
		module:         hm,
		set:            f.set,
		entry:          f.entry, invocation: f.invocation,
		env:        map[string]value{},
		context:    append(append([]analysis.Evidence{}, f.context...), f.module.evidence("helper_call", call)),
		gaps:       append(append([]analysis.Gap{}, f.gaps...), byName...),
		depth:      f.depth + 1,
		helpers:    f.helpers,
		methodThis: method,
		facts:      f.facts,
		web:        f.web,
		outside:    f.outside,
	}
	var conditions []modeledCondition
	child.conditions = &conditions
	if ofPage {
		if f.helpers.pageEntered == nil {
			f.helpers.pageEntered = map[string]bool{}
		}
		f.helpers.pageEntered[key] = true
		child.pageClasses, child.env["this"] = f.pageClasses, f.env["this"]
		child.unreadThis(helper)
	}
	if !f.helpers.open {
		child.literals = bindLiterals(call, hm, helper, params)
	}
	unbound := false
	response := map[int]bool{} // the positions bound to the response of the route
	for i, p := range params {
		arg := call.ChildByFieldName("arguments").NamedChild(uint(i))
		if p.defaultValue != nil && (i >= len(args) || f.explicitUndefined(arg)) {
			configured := child.configurationRead(hm, p.defaultValue, 0)
			literals := child.outboundLiteral(hm, p.defaultValue)
			if len(configured)+len(literals) > 0 {
				if i < len(args) {
					child.env[p.name] = args[i]
				}
				bound := child.env[p.name]
				binding := hm.evidence("configuration_default", p.defaultValue.Parent())
				bound.configuration = configured.Transfer(binding, "")
				binding.Kind = "parameter_default"
				bound.outboundLiterals = tagDestinationLiterals(literals, binding)
				child.env[p.name] = bound
				continue
			}
		}
		if i < len(args) {
			// Passing the request object into a helper rebinds the request name so
			// req.path / req.file / … stay shared acquisition sources in the callee.
			if f.request != "" && call.ChildByFieldName("arguments") != nil {
				if argNode := call.ChildByFieldName("arguments").NamedChild(uint(i)); argNode != nil && argNode.Kind() == "identifier" && argNode.Utf8Text(f.module.src) == f.request {
					child.request = p.name
				}
			}
			if f.responseArgument(call, i, args[i]) {
				child.redirectResponse = p.name
				response[i] = true
			}
			// Bind on the callee flow so the parameter span stays in the callee file.
			child.env[p.name] = child.transfer(args[i], "parameter_binding", p.node)
			continue
		}
		if p.optional {
			child.env[p.name] = value{}
			continue
		}
		unbound = true
		child.env[p.name] = value{gaps: []analysis.Gap{{Kind: "unknown_value", Detail: "helper parameter has no argument: " + p.name, At: parse.Span(hm.file, p.node)}}}
	}
	if x := f.outside; x != nil && x.reached != nil {
		x.passes(hm, helper, args, response) // function_roots.go
	}
	if child.literals != nil && f.outside != nil && f.outside.reached != nil {
		child.walkOpen(helper.ChildByFieldName("body"))
	}
	child.statements(helper.ChildByFieldName("body"))
	f.uses = append(f.uses, child.uses...)
	for _, g := range child.gaps[before:] {
		switch g.Kind {
		case "work_limit", "helper_call_limit", "recursive_helper":
			f.gaps = append(f.gaps, g)
		}
	}
	precise = len(child.returns) > 0 && !unbound
	for _, g := range child.gaps[before:] {
		switch g.Kind {
		case "unsupported_control_flow":
			// Branches merge as may-paths. They stay precise only when no condition
			// can act as a content guard for the values returned.
			if n := parse.NodeAt(hm.tree.RootNode(), g.At.StartByte, g.At.EndByte); n == nil || n.Kind() != "if_statement" ||
				!contentNeutral(n.ChildByFieldName("condition"), helper, hm.src, 0) {
				precise = false
			}
		case "branch_exit", "work_limit", "unsupported_binding", "helper_call_limit", "recursive_helper":
			precise = false
		}
	}
	// A modeled conditional keeps its return paths apart, but the caller's checks
	// do not see a helper's tests. As for an unmodeled branch, an arm that leaves
	// early, or a test that may guard content, keeps the result a may-dependency.
	for _, c := range conditions {
		if c.exits || !contentNeutral(c.test, helper, hm.src, 0) {
			precise = false
		}
	}
	if !precise {
		if summaryShadow != nil {
			summaryShadow(f, call, hm, helper, args, value{}, false, child.uses)
		}
		return value{}, true, false
	}
	for _, r := range child.returns {
		ret = combine(ret, r)
	}
	ret.outboundLiterals, ret.outboundUnresolved = destinationAlternatives(child.returns, nil)
	if len(child.returns) > 1 {
		ret.gaps = append(ret.gaps, f.gap("conditional_merge", "multiple helper returns merged without path feasibility: "+name, call))
	}
	if summaryShadow != nil {
		summaryShadow(f, call, hm, helper, args, ret, true, child.uses)
	}
	return ret, true, true
}

// walkOpen walks the body of an entered helper with every condition open and keeps
// nothing but the places it comes to (rootSearch.note). The search for functions
// without a caller reads a dangerous call again, with unknown values, when the flow
// of an entry does not come to it. A call in a branch that a literal argument rules
// out was looked at: it is no such call.
func (f flow) walkOpen(body *sitter.Node) {
	helpers := *f.helpers
	helpers.open = true
	helpers.stack, helpers.storeWrites, helpers.aliases, helpers.pageEntered = maps.Clone(helpers.stack), maps.Clone(helpers.storeWrites), maps.Clone(helpers.aliases), maps.Clone(helpers.pageEntered)
	f.helpers, f.literals, f.facts, f.conditions = &helpers, nil, newInputFacts(), nil
	f.env, f.context, f.gaps = copyValues(f.env), slices.Clip(f.context), slices.Clip(f.gaps)
	f.statements(body)
}

// summaryShadow, when set by a test, observes every inline expansion so the
// summary parity test can compare it with the callee's summary. It is nil in
// production.
var summaryShadow func(f *flow, call *sitter.Node, hm *sourceModule, helper *sitter.Node, args []value, ret value, precise bool, uses []analysis.CandidateUse)

func supportedCallee(n *sitter.Node) bool {
	return n.Kind() == "function_declaration" || isFunction(n)
}

func functionParameters(fn *sitter.Node, src []byte) ([]boundParam, bool) {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		params = fn.ChildByFieldName("parameter")
	}
	if params == nil {
		return nil, true
	}
	// `value => ...` stores the identifier directly. `(value) => ...` wraps it.
	if params.Kind() == "identifier" {
		return []boundParam{{name: params.Utf8Text(src), node: params}}, true
	}
	out := []boundParam{}
	for i := uint(0); i < params.NamedChildCount(); i++ {
		node := params.NamedChild(i)
		var defaultValue *sitter.Node
		if node.Kind() == "required_parameter" || node.Kind() == "optional_parameter" {
			defaultValue = node.ChildByFieldName("value")
			node = node.ChildByFieldName("pattern")
		}
		optional := false
		if node != nil && node.Kind() == "assignment_pattern" {
			defaultValue = node.ChildByFieldName("right")
			node, optional = node.ChildByFieldName("left"), true
		} else if outer := params.NamedChild(i); outer.ChildByFieldName("value") != nil {
			optional = true
		}
		if node == nil || node.Kind() != "identifier" {
			return nil, false
		}
		out = append(out, boundParam{name: node.Utf8Text(src), node: node, optional: optional, defaultValue: defaultValue})
	}
	return out, true
}

func callHasSpread(call *sitter.Node) bool {
	args := call.ChildByFieldName("arguments")
	if args == nil {
		return false
	}
	for i := uint(0); i < args.NamedChildCount(); i++ {
		if args.NamedChild(i).Kind() == "spread_element" {
			return true
		}
	}
	return false
}

// htmlSignificant characters make a literal substring test a possible XSS guard.
const htmlSignificant = "<>\"'&`=/:"

// contentNeutral reports whether a branch condition only tests facts that cannot
// guard browser markup: literal presence/position of a string without HTML-significant
// characters, lengths, typeof, literals and comparisons/logic over those. Local names
// resolve to a single unreassigned declaration in scope. Anything else may be a guard.
func contentNeutral(n, scope *sitter.Node, src []byte, depth int) bool {
	if n == nil || depth > 8 {
		return false
	}
	switch n.Kind() {
	case "parenthesized_expression":
		return n.NamedChildCount() == 1 && contentNeutral(n.NamedChild(0), scope, src, depth+1)
	case "number", "true", "false", "null", "undefined", "string":
		return true
	case "unary_expression":
		op := n.ChildByFieldName("operator")
		if op != nil && op.Utf8Text(src) == "typeof" {
			return true
		}
		return op != nil && op.Utf8Text(src) == "!" && contentNeutral(n.ChildByFieldName("argument"), scope, src, depth+1)
	case "binary_expression":
		op := n.ChildByFieldName("operator")
		if op == nil {
			return false
		}
		switch op.Utf8Text(src) {
		case "&&", "||", ">", "<", ">=", "<=", "==", "===", "!=", "!==":
			return contentNeutral(n.ChildByFieldName("left"), scope, src, depth+1) && contentNeutral(n.ChildByFieldName("right"), scope, src, depth+1)
		}
		return false
	case "member_expression":
		prop := n.ChildByFieldName("property")
		return prop != nil && prop.Utf8Text(src) == "length"
	case "call_expression":
		fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
		if fn == nil || fn.Kind() != "member_expression" || args == nil || args.NamedChildCount() != 1 {
			return false
		}
		switch fn.ChildByFieldName("property").Utf8Text(src) {
		case "indexOf", "lastIndexOf", "includes", "startsWith", "endsWith":
		default:
			return false
		}
		lit := args.NamedChild(0)
		if lit.Kind() == "identifier" {
			lit = singleDeclaration(lit.Utf8Text(src), scope, src)
		}
		if lit == nil || lit.Kind() != "string" {
			return false
		}
		text := lit.Utf8Text(src)
		return len(text) >= 2 && !strings.ContainsAny(text[1:len(text)-1], htmlSignificant)
	case "identifier":
		decl := singleDeclaration(n.Utf8Text(src), scope, src)
		return decl != nil && contentNeutral(decl, scope, src, depth+1)
	}
	return false
}

// singleDeclaration returns the initializer of a name declared once in scope and
// never reassigned; otherwise nil.
func singleDeclaration(name string, scope *sitter.Node, src []byte) *sitter.Node {
	var decl *sitter.Node
	count := 0
	var walk func(*sitter.Node)
	walk = func(c *sitter.Node) {
		switch c.Kind() {
		case "variable_declarator":
			if id := c.ChildByFieldName("name"); id != nil && id.Utf8Text(src) == name {
				decl = c.ChildByFieldName("value")
				count++
			}
		case "assignment_expression", "augmented_assignment_expression", "update_expression":
			target := c.ChildByFieldName("left")
			if target == nil {
				target = c.ChildByFieldName("argument")
			}
			if target != nil && target.Utf8Text(src) == name {
				count += 2
			}
		}
		for i := uint(0); i < c.NamedChildCount(); i++ {
			walk(c.NamedChild(i))
		}
	}
	walk(scope)
	if count != 1 {
		return nil
	}
	return decl
}

// namespaceCallee reports a call ns.name(...) whose receiver is a namespace
// import (import * as ns from './module') of a scanned module and whose member
// resolves to a function that module exports. The binding must be the import:
// a local of the same name is a value.
func (f *flow) namespaceCallee(call, fn *sitter.Node) bool {
	if f.set == nil {
		return false
	}
	obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
	if obj == nil || prop == nil || obj.Kind() != "identifier" || prop.Kind() != "property_identifier" {
		return false
	}
	name := obj.Utf8Text(f.module.src)
	if _, local := f.env[name]; local {
		return false
	}
	if imp, ok := f.module.imports[name]; !ok || imp.name != "*" {
		return false
	}
	hm, helper := f.set.resolveCallBase(f.module, call)
	return hm != nil && hm != f.module && helper != nil && supportedCallee(helper)
}
