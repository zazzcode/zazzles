package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type value struct {
	disclosureRows     []disclosureRow
	outboundLiterals   []analysis.DestinationPath
	outboundUnresolved bool
	configuration      parse.ConfigurationPaths
	configuredURL      bool
	pathArchive        string
	pathArchiveBinding *analysis.Evidence
	pathObjectClosed   bool
	allFields          bool // fields has every field that this object can have, beside those of a stored row
	opened             bool // a stored row that can have fields which were set on it and not read
	absent             bool // a field that one alternative of its object was read not to have
	grpcInput          *grpcInput
	grpcTransfers      []analysis.Evidence
	graphqlArgs        *analysis.Evidence
	graphqlTransfers   []analysis.Evidence
	domNode            bool
	jqueryNode         bool
	urlParams          bool
	trustedContext     string
	apiPath, apiMethod string
	// responseField is the JSON path read from an API response ("data[].id"); "*" when ambiguous.
	responseField    string
	model            string
	modelAt          modelPlace // where a Mongoose or Sequelize model is defined
	read             *analysis.Evidence
	readAlternatives []analysis.Evidence
	fields           map[string]value
	templateFile     string
	outputHTML       bool
	outputContext    string
	deps             []analysis.Dependency
	gaps             []analysis.Gap
	// web is the web-request-v1 object kind this value is (searchParams,
	// headers, formData, ...); "" for ordinary values.
	web string
	// routeResponse marks the response object of the route that the flow reads, or a
	// plain alias of it (const out = res). A property, a call or a join is not.
	routeResponse bool
}
type flow struct {
	loggingReport    *analysis.AnalysisReport
	configuredLogs   *parse.ConfiguredLogging
	pollutionRead    bool
	witness          *jsWitnessFrame
	redirectResponse string
	nextData         bool
	report           *analysis.AnalysisReport
	jsxDepth         int
	// web is the web-request acquisition context of a Next.js entry; nil elsewhere.
	web       *webState
	constants registrationSeeds
	// path holds the calls of the project that are open on the way to the
	// statement being read, outermost first (CandidateUse.CallPath). addUse gives
	// it to each record. Every flow that is made from another one does one of
	// three things, by the entry its records belong to:
	//   - It enters a function of the project through a call and adds that call:
	//     enterHelper, instantiateJSWitness, enterHanded, storeMethodCall.
	//   - It reads more code of the same entry and copies the path: `*f`, and
	//     enterQueryCallback, which names each field that it takes.
	//   - Its records belong to another entry and it starts without a path, whatever
	//     its context was copied from: readOwnRoot, enterClosureAs when bind changes
	//     the entry, and a component or an effect that runs in the browser. A flow
	//     from newClientFlow has none by construction.
	// A flow that records nothing, such as a probe, needs none.
	path         []analysis.Evidence
	client       *clientContext
	response     string
	responseType string
	registration *sourceModule
	module       *sourceModule
	set          *moduleSet
	entry        analysis.EntryPoint
	invocation   analysis.InvocationContext
	request      string
	env          map[string]value
	context      []analysis.Evidence
	gaps         []analysis.Gap
	uses         []analysis.CandidateUse
	returns      []value
	work         int
	depth        int
	helpers      *helperExpansion
	facts        *inputFacts
	// parts maps destructured request-parameter names (query, body, ...) to their container.
	parts map[string]string
	// setterValue, inside a model attribute setter, receives what the setter stores.
	setterValue *value
	// heapWrites records unmodeled heap/property writes whose expression value is
	// discarded. A conditional join keeps them as gaps for later code.
	heapWrites []analysis.Gap
	// conditions, when set, collects the modeled conditionals of a helper body so
	// the helper keeps its precision policy for tests that may guard content.
	conditions *[]modeledCondition
	// methodThis marks the flow of an entered object method, where this is the
	// object it was called on and is not modeled.
	methodThis bool
	// pageClasses are the classes of a Next.js page whose render method is read.
	pageClasses []originRef
	// outside, set for a function that the project does not call, reads also the closures
	// in a body.
	outside *rootSearch
}

// modeledCondition is one conditional the flow modeled precisely: its test and
// whether an arm left the statement.
type modeledCondition struct {
	test  *sitter.Node
	exits bool
}

// addUse adds a record that this flow makes, with the calls that are open in it.
func (f *flow) addUse(u analysis.CandidateUse) {
	u.CallPath = f.path
	f.uses = append(f.uses, u)
}

func (f *flow) gap(kind, detail string, n *sitter.Node) analysis.Gap {
	g := analysis.Gap{Kind: kind, Detail: detail}
	if n != nil {
		g.At = parse.Span(f.module.file, n)
	}
	return g
}

// statements returns true when every path through body leaves by return or throw.
func (f *flow) statements(body *sitter.Node) bool {
	if body == nil {
		return false
	}
	if body.Kind() != "statement_block" && body.Kind() != "program" {
		// An expression-bodied function returns that expression. The route handler's
		// own implicit return is recorded and then ignored by the caller.
		f.returns = append(f.returns, f.transfer(f.eval(body), "return_value", body))
		return true
	}
	f.hoist(body)
	for i := uint(0); i < body.NamedChildCount(); i++ {
		if f.statement(body.NamedChild(i)) {
			return true
		}
	}
	return false
}

func (f *flow) statement(n *sitter.Node) bool {
	switch n.Kind() {
	case "statement_block":
		return f.block(n)
	case "try_statement":
		if f.set != nil && f.set.nextProjectFor(f.module.file) != nil {
			return f.tryStatement(n)
		}
		f.branches(n)
		return false
	case "if_statement":
		if yes, known := f.registrationCondition(n.ChildByFieldName("condition")); known {
			f.context = append(f.context, f.module.evidence("conditional_test", n.ChildByFieldName("condition")))
			if yes {
				return f.statement(n.ChildByFieldName("consequence"))
			}
			if alt := n.ChildByFieldName("alternative"); alt != nil && alt.NamedChildCount() > 0 {
				return f.statement(alt.NamedChild(alt.NamedChildCount() - 1))
			}
			return false
		}
		return f.conditional(n)
	case "lexical_declaration", "variable_declaration":
		for j := uint(0); j < n.NamedChildCount(); j++ {
			d := n.NamedChild(j)
			name := d.ChildByFieldName("name")
			if name == nil {
				continue
			}
			if f.reactState(d, name) {
				continue
			}
			if _, set := f.env[name.Utf8Text(f.module.src)]; set && n.Kind() == "variable_declaration" && d.ChildByFieldName("value") == nil {
				continue // var a does not change an a that has a value
			}
			if name.Kind() == "array_pattern" {
				if f.serverReactState(d, name) {
					f.eval(d.ChildByFieldName("value")) // the hook is still a call that receives the value
				} else {
					f.bindArray(name, d.ChildByFieldName("value"))
				}
				continue
			}
			v := f.eval(d.ChildByFieldName("value"))
			if name.Kind() == "identifier" {
				f.env[name.Utf8Text(f.module.src)] = f.transfer(v, "assignment", d)
				if name.Utf8Text(f.module.src) == f.request {
					f.request = ""
				}
				if name.Utf8Text(f.module.src) == f.response {
					f.response = ""
				}
			} else {
				if name.Kind() == "object_pattern" {
					for k := uint(0); k < name.NamedChildCount(); k++ {
						binding := name.NamedChild(k)
						if f.defaultProjection(binding, v) {
							continue
						}
						if f.web != nil && v.web != "" {
							if local, prop, key := patternBinding(binding, f.module.src); local != "" {
								if wv, ok := f.webProjection(v, prop, key); ok {
									f.env[local] = wv
									continue
								}
							}
						}
						if binding.Kind() == "rest_pattern" && binding.NamedChildCount() == 1 && binding.NamedChild(0).Kind() == "identifier" && v.model != "" {
							// The rest of a model row is that row's remaining columns.
							f.env[binding.NamedChild(0).Utf8Text(f.module.src)] = f.transfer(v, "field_projection", binding)
						} else if binding.Kind() == "shorthand_property_identifier_pattern" {
							projected := v
							if field, ok := v.fields[binding.Utf8Text(f.module.src)]; ok && (v.model != "" || len(v.deps) == 0) {
								projected = field // a modeled result object such as a query's { rows }
							}
							f.env[binding.Utf8Text(f.module.src)] = f.transfer(projected, "field_projection", binding)
						} else if local, key, fallback := aliasBinding(binding, f.module.src); local != "" {
							// { key: local } and { key: local = fallback } read the property key.
							projected := v
							if field, ok := v.fields[key.Utf8Text(f.module.src)]; ok && (v.model != "" || len(v.deps) == 0) {
								projected = field
							}
							bound := f.transfer(projected, "field_projection", key)
							if fallback != nil {
								bound = combine(bound, f.transfer(f.eval(fallback), "assignment", fallback))
							}
							// The flow itself does not model this binding: every other family keeps
							// its gap and its records. Database package operations read the value.
							f.noteStoreAlias(local, bound)
							f.gaps = append(f.gaps, f.gap("unsupported_binding", "destructuring alias/default not modeled", binding))
						} else {
							f.gaps = append(f.gaps, f.gap("unsupported_binding", "destructuring alias/default not modeled", binding))
						}
					}
				} else {
					f.gaps = append(f.gaps, f.gap("unsupported_binding", "binding not modeled", d))
				}
			}
		}
	case "return_statement":
		var v value
		if n.NamedChildCount() > 0 {
			recorded := len(f.uses)
			v = f.eval(n.NamedChild(0))
			f.pageReturn(n.NamedChild(0), v, recorded)
		}
		if f.nextData {
			if redirect, ok := v.fields["redirect"]; ok {
				if dest, ok := redirect.fields["destination"]; ok {
					f.recordInterpreter(n, n, dest, "redirect", "pages.redirect", "next-redirect-v1", []analysis.Evidence{f.module.evidence("sink_binding", n)}, 0)
				}
			}
		}
		if f.web != nil && f.web.surface == "server_action" {
			f.noteNextBoundary("action_return", n, v)
		}
		f.returns = append(f.returns, f.transfer(v, "return_value", n))
		return true
	case "expression_statement", "throw_statement":
		if n.NamedChildCount() > 0 {
			f.eval(n.NamedChild(0))
		}
		// The shared guard engine treats the Node global process.exit as an exit too.
		return n.Kind() == "throw_statement" || (n.NamedChildCount() == 1 && (f.module.nodeProcessExit(n.NamedChild(0)) || nextNavigationExit(f.module, n.NamedChild(0))))
	case "function_declaration", "generator_function_declaration", "comment", "empty_statement":
		if f.outside != nil && aFunction(n) {
			f.enterClosure(n, value{})
		}
	case "for_in_statement":
		if f.pathArchiveForOf(n) {
			return false
		}
		if !f.clientForOf(n) {
			f.storeIterable(n)
			f.branches(n)
		}
	default:
		f.branches(n)
	}
	return false
}

// heapWrite returns the gap for an unmodeled heap write and records it for
// conditional joins, where the discarded expression value would otherwise lose it.
func (f *flow) heapWrite(detail string, n *sitter.Node) analysis.Gap {
	g := f.gap("unsupported_write", detail, n)
	f.heapWrites = append(f.heapWrites, g)
	return g
}

// block runs a nested statement block. let/const/class bindings it declares are
// block scoped: after the block, a shadowed outer binding is restored and a new
// one is removed, so it cannot leak into a sibling branch or later code.
func (f *flow) block(n *sitter.Node) bool {
	names := blockDeclarations(n, f.module.src)
	if len(names) == 0 {
		return f.statements(n)
	}
	type saved struct {
		v     value
		bound bool
	}
	prior := map[string]saved{}
	for _, name := range names {
		v, ok := f.env[name]
		prior[name] = saved{v, ok}
	}
	request, response := f.request, f.response
	exits := f.statements(n)
	for _, name := range names {
		if p := prior[name]; p.bound {
			f.env[name] = p.v
		} else {
			delete(f.env, name)
		}
		if name == request && request != "" {
			f.request = request
		}
		if name == response && response != "" {
			f.response = response
		}
	}
	return exits
}

// blockDeclarations lists the names a block's own let/const/class declarations bind.
func blockDeclarations(n *sitter.Node, src []byte) []string {
	var names []string
	seen := map[string]bool{}
	add := func(name string) {
		if name != "" && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	var pattern func(*sitter.Node)
	pattern = func(p *sitter.Node) {
		if p == nil {
			return
		}
		switch p.Kind() {
		case "identifier", "shorthand_property_identifier_pattern":
			add(p.Utf8Text(src))
			return
		case "pair_pattern":
			pattern(p.ChildByFieldName("value"))
			return
		case "assignment_pattern":
			pattern(p.ChildByFieldName("left"))
			return
		}
		for i := uint(0); i < p.NamedChildCount(); i++ {
			pattern(p.NamedChild(i))
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		switch c.Kind() {
		case "lexical_declaration":
			for j := uint(0); j < c.NamedChildCount(); j++ {
				if d := c.NamedChild(j); d.Kind() == "variable_declarator" {
					pattern(d.ChildByFieldName("name"))
				}
			}
		case "class_declaration":
			if name := c.ChildByFieldName("name"); name != nil {
				add(name.Utf8Text(src))
			}
		}
	}
	return names
}

// branches explores the bodies of a statement the flow does not model precisely.
// Each body that can fall through contributes its exit environment; an if without
// else, and every other construct, also keeps the path that skips all bodies.
// This is a may-depend relationship, not a proven witness.
func (f *flow) branches(n *sitter.Node) {
	// Preserve branch evidence without claiming a resolved control-flow path.
	f.gaps = append(f.gaps, f.gap("unsupported_control_flow", "statement not traversed: "+n.Kind(), n))
	f.context = append(f.context, f.module.evidence("control_statement", n))
	f.carriedNames(n)
	if condition := n.ChildByFieldName("condition"); condition != nil {
		f.noteWeakCondition(condition)
		f.eval(condition)
	}
	items := f.loopItems(n)
	type exit struct {
		env               map[string]value
		branch            *analysis.Evidence
		request, response string
	}
	saved := copyValues(f.env)
	request, response := f.request, f.response
	var exits []exit
	runs := 0
	baseContext := append([]analysis.Evidence{}, f.context...)
	var added []analysis.Evidence
	run := func(body *sitter.Node, branch *analysis.Evidence) {
		runs++
		f.env = copyValues(saved)
		// Each body starts from the request/response identifiers and the context
		// before the statement; one body's path controls never reach another.
		f.request, f.response = request, response
		f.context = append([]analysis.Evidence{}, baseContext...)
		defer func() { added = append(added, f.context[len(baseContext):]...) }()
		leave := f.loopNames(n, items)
		done := f.statement(body)
		leave()
		if !done {
			exits = append(exits, exit{f.env, branch, f.request, f.response})
		}
	}
	complete := false
	if n.Kind() == "if_statement" {
		condition := n.ChildByFieldName("condition")
		if body := n.ChildByFieldName("consequence"); body != nil {
			e := f.module.evidence("branch_consequence", condition)
			run(body, &e)
		}
		if alternative := n.ChildByFieldName("alternative"); alternative != nil {
			complete = true
			e := f.module.evidence("branch_alternative", condition)
			for j := uint(0); j < alternative.NamedChildCount(); j++ {
				if c := alternative.NamedChild(j); c.Kind() != "comment" {
					run(c, &e)
				}
			}
		}
	} else {
		switch n.Kind() {
		case "switch_statement":
			// Case/default bodies are field-named "body" (possibly several); they are
			// never statement_block children of the switch itself.
			if body := n.ChildByFieldName("body"); body != nil {
				for j := uint(0); j < body.NamedChildCount(); j++ {
					c := body.NamedChild(j)
					if c.Kind() != "switch_case" && c.Kind() != "switch_default" {
						continue
					}
					if value := c.ChildByFieldName("value"); value != nil {
						f.eval(value)
					}
					for k := uint(0); k < c.ChildCount(); k++ {
						child := c.Child(k)
						if !child.IsNamed() || c.FieldNameForChild(uint32(k)) != "body" {
							continue
						}
						run(child, nil)
					}
				}
			}
		case "labeled_statement", "while_statement", "for_statement", "do_statement", "for_in_statement":
			// Brace-less loop/label bodies are expression_statement (or other
			// non-block) under the "body" field; the generic walk below misses them.
			if body := n.ChildByFieldName("body"); body != nil {
				run(body, nil)
			}
		default:
			for j := uint(0); j < n.NamedChildCount(); j++ {
				c := n.NamedChild(j)
				switch c.Kind() {
				case "statement_block":
					run(c, nil)
				case "else_clause", "catch_clause", "finally_clause":
					if body := c.ChildByFieldName("body"); body != nil {
						run(body, nil)
					} else if c.NamedChildCount() > 0 {
						run(c.NamedChild(c.NamedChildCount()-1), nil)
					}
				}
			}
		}
	}
	if bodies := len(exits); bodies < runs {
		f.gaps = append(f.gaps, f.gap("branch_exit", "a branch returns or throws; its condition may guard later code", n))
	}
	if !complete {
		exits = append(exits, exit{saved, nil, request, response})
	}
	// A body may run zero times or only partly: later code keeps the binding
	// evidence the bodies found, never a path control recorded inside one.
	f.context = joinArmContext(baseContext, added, nil)
	// An identifier still bound on some continuing path keeps its role there; a
	// path that rebinds it is a may-change, not a removal of the feasible source.
	f.request, f.response = "", ""
	rebound := false
	for _, e := range exits {
		if e.request == request {
			f.request = request
		}
		if e.response == response {
			f.response = response
		}
		rebound = rebound || e.request != request || e.response != response
	}
	if len(exits) == 0 {
		f.request, f.response = request, response
	}
	if rebound {
		f.gaps = append(f.gaps, f.gap("unknown_control_effect", "request or response identifier may be rebound on a path", n))
	}
	merged := map[string]value{}
	keys := map[string]bool{}
	for _, e := range exits {
		for key := range e.env {
			keys[key] = true
		}
	}
	for key := range keys {
		// A dependency present on every exit is not specific to one branch. Others
		// keep the branch condition as a precondition of that path.
		count := map[string]int{}
		for _, e := range exits {
			seen := map[string]bool{}
			for _, d := range e.env[key].deps {
				if k := dependencyKey(d); !seen[k] {
					seen[k] = true
					count[k]++
				}
			}
		}
		var v value
		alternatives := make([]value, 0, len(exits))
		for _, e := range exits {
			branch := e.env[key]
			if e.branch != nil {
				branch = tagBranch(branch, *e.branch, func(d analysis.Dependency) bool { return count[dependencyKey(d)] < len(exits) }, 0)
			}
			if len(alternatives) == 0 {
				v = f.anyOf([]value{branch}, n)
			} else {
				v = f.either(v, branch, n)
			}
			alternatives = append(alternatives, branch)
		}
		v.outboundLiterals, v.outboundUnresolved = destinationAlternatives(alternatives, nil)
		if len(exits) > 0 && exits[0].env[key].graphqlArgs != nil {
			marker := exits[0].env[key].graphqlArgs
			unchanged := true
			for _, e := range exits {
				unchanged = unchanged && e.env[key].graphqlArgs == marker
			}
			if unchanged {
				v.graphqlArgs = marker
				v.graphqlTransfers = append([]analysis.Evidence{}, exits[0].env[key].graphqlTransfers...)
			}
		}
		if len(exits) > 0 && exits[0].env[key].grpcInput != nil {
			marker := exits[0].env[key].grpcInput
			unchanged := true
			for _, e := range exits {
				unchanged = unchanged && e.env[key].grpcInput == marker
			}
			if unchanged {
				v.grpcInput = marker
				v.grpcTransfers = append([]analysis.Evidence{}, exits[0].env[key].grpcTransfers...)
			}
		}
		v.gaps = append(v.gaps, f.gap("unknown_control_effect", "value may change across unsupported control flow", n))
		merged[key] = v
	}
	if len(exits) == 0 {
		// Every explored body leaves; keep the prior bindings for any later statements.
		merged = saved
	}
	f.env = merged
}
