package parse

import (
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// OpenSource binds the language's input and operation readers to a parsed file.
// Operation returns the candidate family and the index of its sensitive operand.
type OpenSource struct {
	Root      *sitter.Node
	Source    []byte
	Evidence  func(string, *sitter.Node) analysis.Evidence
	Input     func(*sitter.Node) bool
	Operation func(call, target *sitter.Node) (string, int)
	Indirect  func(call, target *sitter.Node) bool
	// StableFunction checks language-specific dispatch before a local
	// return can rule out a possible input or supply binding evidence.
	StableFunction    func(call, definition *sitter.Node) bool
	ResponseOperation func(call, target *sitter.Node) (string, int)
}

type operationSite struct {
	file, kind string
	start, end int
}

func operationAt(kind string, span analysis.Span) operationSite {
	return operationSite{span.File, kind, span.StartByte, span.EndByte}
}

type callSiteKey struct {
	entry, kind, file string
	at                int
}

// FindOpenCalls checks the variable operands of calls against the records of
// this invocation. A possible input is a reason to ask, never a verified path.
// All trees belong to the language runner and are still open here.
func FindOpenCalls(r *analysis.AnalysisReport, source func(string) OpenSource) {
	findOpenCalls(r, source, false)
}

// FindOpenReturns considers only the return value of a function handed
// to other code. Its arguments need not be external. A request read in
// the body is the input, and whether the return is a response is open.
func FindOpenReturns(r *analysis.AnalysisReport, source func(string) OpenSource) {
	findOpenCalls(r, source, true)
}

func findOpenCalls(r *analysis.AnalysisReport, source func(string) OpenSource, returns bool) {
	bindings := map[string]string{}
	defs := map[string]analysis.Evidence{}
	entries := map[string]analysis.EntryPoint{}
	for _, b := range r.DispatchBindings {
		bindings[b.ID] = b.CallableID
	}
	for _, d := range r.Callables {
		defs[d.ID] = d.Definition
	}
	for _, e := range r.Entries {
		entries[e.ID] = e
	}
	seen := map[callSiteKey][]int{}
	recorded := map[operationSite]bool{}
	for i, u := range r.Uses {
		// A standalone record with an unresolved limit can be held
		// before a request. It must not suppress a separate HTTP path.
		if entries[u.EntryID].Kind == analysis.FunctionEntryKind && u.Completeness != nil && len(u.Completeness.Blockers) == 0 {
			recorded[operationAt(u.Kind, u.Sink.Span)] = true
		}
		k := callSiteKey{u.EntryID, u.Kind, u.Sink.Span.File, u.Sink.Span.StartByte}
		seen[k] = append(seen[k], i)
		if u.Kind == "outbound_http_candidate" && slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "request_path_in_internal_url" }) {
			k.kind = "ssrf_candidate"
			seen[k] = append(seen[k], i)
		}
	}
	files := map[string]*openFile{}
	for _, ctx := range r.InvocationContexts {
		entry := entries[ctx.EntryID]
		if returns && entry.Kind != analysis.FunctionEntryKind || !returns && entry.Kind != "http" {
			continue
		}
		id := bindings[ctx.DispatchBindingID]
		if id == "" {
			// Unresolved dispatch has its own gaps and no callable to read.
			continue
		}
		def := defs[id]
		unread := func(detail string) {
			r.Gaps = append(r.Gaps, analysis.Gap{Kind: "open_call_unread", Detail: detail, At: def.Span})
		}
		file := def.Span.File
		if file == "" {
			unread("The invocation has no source file for the additional operation search.")
			continue
		}
		f := files[file]
		if f == nil {
			src := source(file)
			if src.Root == nil || src.Root.HasError() {
				unread("The additional operation search requires a parsed source file without syntax errors.")
				continue
			}
			f = &openFile{OpenSource: src, file: file, defs: map[string]*sitter.Node{}, seen: seen, recorded: recorded, report: r}
			files[file] = f
			f.index()
		}
		body := f.Root.NamedDescendantForByteRange(uint(def.Span.StartByte), uint(def.Span.EndByte))
		if body != nil && isDefinition(body) {
			body = body.ChildByFieldName("body")
		}
		if body == nil {
			unread("The additional operation search could not locate the invoked body.")
			continue
		}
		b := &openBlock{openFile: f, entry: entry, ctx: ctx, returnsOnly: returns, vars: map[string]possibleValue{}, remaining: 20000, refs: map[string]string{}}
		for _, input := range ctx.Inputs {
			if !returns && input.Role == "http.response" && input.Parameter != "" {
				b.vars[input.Parameter] = possibleValue{response: true}
			} else if !returns && input.Origin.Kind == "external" && input.Parameter != "" && strings.HasPrefix(input.Role, "http.") {
				b.vars[input.Parameter] = possibleValue{external: true}
			}
		}
		if p := body.Parent(); p != nil && isDefinition(p) {
			body = p.ChildByFieldName("body")
			b.addCode(p)
		} else {
			b.addCode(body)
		}
		b.top = body
		b.eval(body, 0)
		if b.remaining <= 0 {
			r.Gaps = append(r.Gaps, analysis.Gap{Kind: "work_limit", Detail: "Additional operation search stopped at its syntax or call limit", At: def.Span})
		}
	}
}

type openFile struct {
	file string
	OpenSource
	report   *analysis.AnalysisReport
	defs     map[string]*sitter.Node
	seen     map[callSiteKey][]int
	recorded map[operationSite]bool
	imports  []*sitter.Node
}

func (f *openFile) text(n *sitter.Node) string {
	if n == nil {
		return ""
	}
	return n.Utf8Text(f.Source)
}

func isDefinition(n *sitter.Node) bool {
	switch n.Kind() {
	case "function_definition", "function_declaration", "method_definition", "method_declaration", "function_expression", "arrow_function", "lambda", "anonymous_function", "class_definition", "class_declaration":
		return true
	}
	return false
}

func (f *openFile) index() {
	for i := uint(0); i < f.Root.NamedChildCount(); i++ {
		n := f.Root.NamedChild(i)
		switch n.Kind() {
		case "import_statement", "import_from_statement", "future_import_statement", "namespace_use_declaration":
			f.imports = append(f.imports, n)
		case "lexical_declaration", "variable_declaration":
			if strings.Contains(f.text(n), "require(") {
				f.imports = append(f.imports, n)
			}
		case "decorated_definition":
			continue // a decorator can replace the function
		}
		if n != nil && isDefinition(n) {
			key := f.text(n.ChildByFieldName("name"))
			if _, dup := f.defs[key]; dup {
				f.defs[key] = nil
			} else {
				f.defs[key] = n
			}
		}
	}
}

// Values retain a possible input and a reference to the expression bound to
// a callable. No operation or protection facts are inferred from this walk.
type possibleValue struct {
	external, indirect bool
	response           bool
	opaque             bool // An unread call stands between the input and the returned value.
	target, instance   *sitter.Node
	projection         []analysis.Evidence
	selection          *sitter.Node // first statement allowed to read a fresh selection
	fixed              bool
}

type openBlock struct {
	entry analysis.EntryPoint
	*openFile
	ctx              analysis.InvocationContext
	vars             map[string]possibleValue
	code             []*sitter.Node
	remaining, calls int
	returned         possibleValue
	returnsOnly      bool
	refs             map[string]string
	// top is the body being read. A binding below it is conditional or
	// repeated, and cannot remove a possible input.
	top      *sitter.Node
	merge    bool
	callback bool
}

func (b *openBlock) addCode(n *sitter.Node) {
	for _, other := range b.code {
		if other.StartByte() <= n.StartByte() && other.EndByte() >= n.EndByte() {
			return
		}
	}
	b.code = append(b.code, n)
}

func (b *openBlock) bind(lhs *sitter.Node, v possibleValue, depth int) {
	if lhs == nil || depth > 128 {
		return
	}
	if v.external && b.bindProjection(lhs, v, depth) {
		return
	}
	switch lhs.Kind() {
	case "assignment_pattern", "object_assignment_pattern":
		// A default has a second possible origin. Do not assign a value to
		// the initializer. Only project a container supplied in the source.
		if v.target != nil && (v.target.Kind() == "object" || v.target.Kind() == "array") {
			b.bind(lhs.ChildByFieldName("left"), v, depth+1)
		}
	case "pair_pattern":
		b.bind(lhs.ChildByFieldName("value"), v, depth+1)
	case "identifier", "variable_name", "shorthand_property_identifier_pattern", "member_expression", "attribute", "member_access_expression", "subscript", "subscript_expression":
		name := b.text(lhs)
		if b.merge && b.vars[name].response {
			v.response = true
		}
		if old := b.vars[name]; b.merge && old.external {
			// A branch cannot prove a new binding or a fixed member. The
			// primary reader still owns ordinary direct transfers.
			v.external = true
			v.indirect = v.indirect || old.indirect
			v.opaque = v.opaque || old.opaque
			v.projection, v.target = nil, nil
			v.selection, v.fixed = nil, false
		}
		b.vars[name] = v
		if ref := b.refs[name]; ref != "" {
			v.indirect = true
			b.vars[ref] = v
		}
		// A write through an index can change a later read through a
		// different index. Keep exact field writes for independent reads.
		if v.external && (lhs.Kind() == "subscript" || lhs.Kind() == "subscript_expression") {
			b.vars[b.text(lhs.NamedChild(0))] = v
		}
	default:
		for i := uint(0); i < lhs.NamedChildCount(); i++ {
			b.bind(lhs.NamedChild(i), v, depth+1)
		}
	}
}

func (b *openBlock) eval(n *sitter.Node, depth int) possibleValue {
	if n == nil || b.remaining <= 0 {
		return possibleValue{}
	}
	b.remaining--
	if depth > 128 {
		b.remaining = 0
		return possibleValue{}
	}
	if n.Kind() == "decorated_definition" {
		return possibleValue{}
	}
	if isDefinition(n) {
		if name := n.ChildByFieldName("name"); name != nil {
			b.vars[b.text(name)] = possibleValue{target: n}
		}
		return possibleValue{target: n}
	}
	if !b.callback && b.Input != nil && b.Input(n) {
		return possibleValue{external: true}
	}
	switch n.Kind() {
	case "identifier", "variable_name", "this", "shorthand_property_identifier", "attribute", "member_expression", "member_access_expression", "subscript", "subscript_expression":
		if v, ok := b.vars[b.text(n)]; ok {
			if v.selection != nil {
				// Never erase the possible input from the binding. A later
				// write can be hidden in an opaque call, loop or closure.
				if b.freshRead(n, v.selection) {
					if v.fixed {
						return possibleValue{}
					}
				} else {
					v.projection = nil
				}
				v.selection, v.fixed = nil, false
			}
			return v
		}
	case "variable_declarator", "assignment", "assignment_expression", "augmented_assignment", "augmented_assignment_expression", "named_expression", "reference_assignment_expression", "for_in_statement", "for_statement":
		left, right := n.ChildByFieldName("left"), n.ChildByFieldName("right")
		if right == nil {
			left, right = n.ChildByFieldName("name"), n.ChildByFieldName("value")
		}
		if left != nil && right != nil {
			v := b.eval(right, depth+1)
			// Ordinary local bindings are covered by the primary reader.
			// A projection, an embedded binding or an iteration has another
			// transfer between the expression and its later use.
			if left.Kind() != "identifier" && left.Kind() != "variable_name" || n.Parent() != nil && n.Parent().Kind() != "expression_statement" && n.Parent().Kind() != "lexical_declaration" && n.Parent().Kind() != "variable_declaration" {
				v.indirect = true
			}
			update := strings.HasPrefix(n.Kind(), "augmented_")
			if update {
				old := b.vars[b.text(left)]
				v.external = v.external || old.external
				v.indirect = v.indirect || old.indirect
				v.opaque = v.opaque || old.opaque
				v.target, v.projection = nil, nil
			}
			b.merge = update || !b.unconditional(n)
			b.bind(left, v, depth)
			b.merge = false
			if n.Kind() == "reference_assignment_expression" {
				l, r := b.text(left), b.text(right)
				b.refs[l], b.refs[r] = r, l
			}
			if body := n.ChildByFieldName("body"); body != nil {
				b.eval(body, depth+1)
			}
			return v
		}
	case "argument":
		if n.NamedChildCount() == 1 {
			return b.eval(n.NamedChild(0), depth+1)
		}
	case "call", "call_expression", "new_expression", "function_call_expression", "member_call_expression", "scoped_call_expression":
		return b.call(n, depth+1)
	}
	v := possibleValue{target: n}
	for i := uint(0); i < n.NamedChildCount() && b.remaining > 0; i++ {
		child := n.NamedChild(i)
		part := b.eval(child, depth+1)
		// A lookup key is not the content read out of a container.
		if i > 0 && (n.Kind() == "subscript_expression" || n.Kind() == "subscript") {
			continue
		}
		if part.external {
			if v.external {
				v.projection = nil
			} else {
				v.projection = part.projection
			}
		}
		v.response = v.response || part.response
		v.external = v.external || part.external
		v.indirect = v.indirect || part.indirect
		v.opaque = v.opaque || part.opaque
	}
	switch n.Kind() {
	case "spread_element", "list_splat", "variadic_unpacking":
		v.indirect = true
	}
	if n.Kind() == "return_statement" {
		b.returned.external = b.returned.external || v.external
		b.returned.response = b.returned.response || v.response
		b.returned.opaque = b.returned.opaque || v.opaque
	}
	if n.Kind() == "echo_statement" || n.Kind() == "return_statement" || n.Kind() == "print_intrinsic" {
		if kind, _ := b.Operation(n, nil); kind != "" && v.external && (b.returnsOnly || v.indirect || len(b.code) > 1) && b.calls == 0 {
			b.record(n, kind, true, v)
		}
	}
	return v
}

// unconditional reports whether a binding is a statement of the body being
// read itself, so that it runs once on every path through that body.
func (b *openBlock) unconditional(n *sitter.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "expression_statement", "lexical_declaration", "variable_declaration":
			continue
		}
		return b.top != nil && SameNode(p, b.top)
	}
	return false
}

func (b *openBlock) operation(call, target *sitter.Node, response bool) (string, int) {
	if response && b.ResponseOperation != nil {
		if kind, slot := b.ResponseOperation(call, target); kind != "" {
			return kind, slot
		}
	}
	return b.Operation(call, target)
}

func (b *openBlock) call(n *sitter.Node, depth int) possibleValue {
	fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
	if fn == nil {
		fn = n.ChildByFieldName("constructor")
	}
	if fn == nil {
		fn = n.ChildByFieldName("name")
	}
	if fn == nil || args == nil {
		return possibleValue{}
	}
	target := fn
	if v, ok := b.vars[b.text(fn)]; ok && v.target != nil {
		target = v.target
	}
	var values []possibleValue
	result := possibleValue{target: n}
	for i := uint(0); i < args.NamedChildCount() && b.remaining > 0; i++ {
		arg := args.NamedChild(i)
		if arg.Kind() == "comment" {
			continue
		}
		v := b.eval(arg, depth+1)
		values = append(values, v)
		result.response = result.response || v.response
		result.external = result.external || v.external
		result.indirect = result.indirect || v.indirect
	}
	recv := fn.ChildByFieldName("object")
	if recv == nil {
		recv = n.ChildByFieldName("object")
	}
	receiver := b.eval(recv, depth+1)
	callee := b.defs[b.text(target)]
	if isDefinition(target) {
		callee = target
	}
	// A function handed to code that is not read here may be called by it.
	// Read its body with the bindings it closes over. Its parameters stay unknown.
	if callee == nil && !b.callback && receiver.instance == nil {
		// The receiving function can run later under a different entry.
		// Only a captured input ties it to this invocation.
		for _, v := range values {
			if v.target != nil && isDefinition(v.target) && v.target.ChildByFieldName("body") != nil && v.target.Kind() != "class_declaration" && v.target.Kind() != "class_definition" {
				b.callback = true
				b.invoke(v.target, possibleValue{}, nil, depth)
				b.callback = false
			}
		}
	}
	if callee != nil && (callee.Kind() == "class_declaration" || callee.Kind() == "class_definition") {
		b.addCode(callee)
		result.instance = callee
		result.indirect = true
		return result
	}
	if receiver.instance != nil {
		body := receiver.instance.ChildByFieldName("body")
		prop := b.text(fn.ChildByFieldName("property"))
		if prop == "" {
			prop = b.text(fn.ChildByFieldName("attribute"))
		}
		for i := uint(0); body != nil && i < body.NamedChildCount(); i++ {
			method := body.NamedChild(i)
			if isDefinition(method) && b.text(method.ChildByFieldName("name")) == prop {
				callee = method
				break
			}
		}
	}
	if callee != nil && callee.ChildByFieldName("body") != nil {
		// The outer call may itself be the recorded operation.
		if len(b.seen[callSiteKey{b.ctx.EntryID, "sql_query_candidate", b.file, int(n.StartByte())}]) > 0 {
			return possibleValue{}
		}
		returned := b.invoke(callee, receiver, values, depth)
		result.external = returned.external
		result.response = result.response || returned.response
		result.opaque = returned.opaque
	} else if kind, slot := b.operation(n, target, receiver.response || b.vars[b.text(fn)].response); kind != "" {
		// Revisit a transfer the ordinary expression reader cannot
		// account for, or a callable reached through a different binding.
		if slot >= 0 && slot < len(values) && values[slot].external {
			indirect := values[slot].indirect || !SameNode(target, fn) || receiver.indirect || b.Indirect != nil && b.Indirect(n, target)
			b.record(n, kind, indirect, values[slot])
		}
		// The effect of an operation is separate from its result. In
		// particular a database read does not return its query text.
		return possibleValue{}
	}
	// A call can write into its receiver or a container passed alongside
	// another argument. The primary trace need not understand that mutation.
	if result.external {
		if recv != nil && receiver.target != nil && receiver.target.Kind() != "identifier" && (recv.Kind() == "identifier" || recv.Kind() == "variable_name") {
			b.vars[b.text(recv)] = possibleValue{external: true, indirect: true}
		}
		for i, v := range values {
			if !v.external && v.target != nil && (v.target.Kind() == "array_creation_expression" || v.target.Kind() == "list" || v.target.Kind() == "array") {
				b.bind(args.NamedChild(uint(i)), possibleValue{external: true, indirect: true}, depth)
			}
		}
	}
	result.opaque = result.opaque || callee == nil && (result.external || receiver.opaque)
	result.response = result.response || receiver.response
	result.external = result.external || receiver.external
	result.indirect = result.indirect || receiver.indirect
	return result
}

func (b *openBlock) invoke(fn *sitter.Node, recv possibleValue, values []possibleValue, depth int) possibleValue {
	if b.calls >= 4 {
		// Treat a deeper call like an opaque transfer. The limit itself
		// supplies no input, and the caller still has statements to read.
		return possibleValue{
			external: recv.external || slices.ContainsFunc(values, func(v possibleValue) bool { return v.external }),
			response: recv.response || slices.ContainsFunc(values, func(v possibleValue) bool { return v.response }),
			opaque:   true,
		}
	}
	if recv.instance != nil {
		b.code = append(b.code, fn)
	} else {
		b.addCode(fn)
	}
	outer, refs, ret, top := b.vars, b.refs, b.returned, b.top
	b.top = fn.ChildByFieldName("body")
	b.refs = map[string]string{}
	b.returned = possibleValue{}
	b.vars = maps.Clone(outer)
	b.vars["this"] = recv
	if recv.instance != nil {
		b.vars["self"] = recv
	}
	if param := fn.ChildByFieldName("parameter"); b.callback && param != nil {
		b.bind(param, possibleValue{}, depth)
	}
	params := fn.ChildByFieldName("parameters")
	for i := uint(0); params != nil && i < params.NamedChildCount() && (int(i) < len(values) || b.callback); i++ {
		var val possibleValue
		if int(i) < len(values) {
			val = values[i]
		}
		val.indirect = true
		b.bind(params.NamedChild(i), val, depth)
	}
	b.calls++
	body := fn.ChildByFieldName("body")
	v := b.eval(body, depth+1)
	if fn.Kind() == "arrow_function" && body.Kind() != "statement_block" {
		b.returned = v
	}
	b.calls--
	result := b.returned
	b.vars, b.refs, b.returned, b.top = outer, refs, ret, top
	return result
}

func (b *openBlock) record(n *sitter.Node, kind string, indirect bool, value possibleValue) {
	projection := value.projection
	if b.returnsOnly && n.Kind() != "return_statement" {
		return
	}
	sink := b.Evidence("possible_operation", n)
	key := callSiteKey{b.ctx.EntryID, kind, sink.Span.File, sink.Span.StartByte}
	// Some readers record the operand of a statement as the sink.
	if n.Kind() == "return_statement" || n.Kind() == "echo_statement" {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			operand := key
			operand.at = int(n.NamedChild(i).StartByte())
			if len(b.seen[operand]) > 0 {
				key = operand
				break
			}
		}
	}
	opaqueReturn := n.Kind() == "return_statement" && value.opaque
	if len(b.seen[key]) != 0 {
		for _, i := range b.seen[key] {
			u := &b.report.Uses[i]
			if !opaqueReturn && u.Completeness != nil && len(u.Completeness.Blockers) > 0 && !u.OpenCall() {
				code := append(b.excerpts(), projection...)
				if u.CanAskOperation(code) {
					u.OperationSource = code
				}
			}
			if kind == "xss_candidate" && n.Kind() == "return_statement" {
				for _, c := range b.code {
					if c.Kind() == "class_definition" && c.ChildByFieldName("body") != nil && slices.ContainsFunc(b.code, func(fn *sitter.Node) bool {
						return fn.Kind() == "function_definition" && fn.StartByte() >= c.StartByte() && fn.EndByte() <= c.EndByte()
					}) {
						u.Context = append(slices.Clip(u.Context), b.Evidence("referenced_definition", c))
					}
				}
			}
		}
		return
	}
	if !indirect || !b.returnsOnly && n.Kind() == "return_statement" && len(b.code) > 1 {
		return
	}
	// A standalone function can already own this exact operation. Never
	// copy another invocation's bindings into that record.
	site := operationAt(kind, sink.Span)
	if b.recorded[site] {
		return
	}
	gap := analysis.Gap{Kind: analysis.OpenCall, Detail: "An input may affect this operation. The binding and value transfer require review.", At: sink.Span}
	u := analysis.CandidateUse{EntryID: b.ctx.EntryID, InvocationContextID: b.ctx.ID, Kind: kind, Sink: sink,
		ID:   SnapshotID("candidate", sink, b.ctx.ID, analysis.OpenCall+":"+kind),
		Gaps: []analysis.Gap{gap}, Dependencies: []analysis.Dependency{},
		Completeness: &analysis.Completeness{ClaimKind: analysis.OpenCall, Blockers: []analysis.Gap{gap}},
		Assessment:   analysis.Assessment{Status: "not_run"}}
	if opaqueReturn {
		// A call's argument does not establish what that call renders.
		// Keep the possible use visible, but require the missing output
		// evidence before asking a question about its effect.
		limit := analysis.Gap{Kind: "output_unresolved", Detail: "The returned value depends on a call whose output is not established.", At: sink.Span}
		u.Gaps = append(u.Gaps, limit)
		u.Completeness.Blockers = append(u.Completeness.Blockers, limit)
	}
	if b.entry.HTTP != nil {
		u.InputFacts = &analysis.InputFacts{Version: 1, Acquisition: "http", Framework: b.entry.HTTP.Framework, Binding: b.entry.Location, Values: []analysis.InputValueFact{}, Gaps: slices.Concat(b.entry.Gaps, u.Gaps)}
	}
	code := append(b.excerpts(), projection...)
	u.Completeness.Evidence = map[string][]analysis.Evidence{analysis.OpenCall: code}
	b.seen[key] = []int{len(b.report.Uses)}
	b.report.Uses = append(b.report.Uses, u)
}

func (b *openBlock) excerpts() []analysis.Evidence {
	var code []analysis.Evidence
	for _, c := range slices.Concat(b.imports, b.code) {
		if slices.ContainsFunc(code, func(e analysis.Evidence) bool {
			return e.Span.StartByte <= int(c.StartByte()) && e.Span.EndByte >= int(c.EndByte())
		}) {
			continue
		}
		code = append(code, b.Evidence("operation_source", c))
	}
	return code
}
