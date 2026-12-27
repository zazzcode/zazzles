package langpy

import (
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (f *pythonFlow) call(n *sitter.Node) pythonValue {
	m := f.module
	fn := n.ChildByFieldName("function")
	name := pyText(m, fn)
	q := f.qualified(name)
	if q == "flask.render_template" {
		f.set.followedCall(m, n)
		before := len(f.report.Uses)
		f.templateUsed = map[string]bool{}
		locals := f.renderTemplate(n)
		handed := f.localValues(locals, nil)
		f.templateUsed = nil
		f.pageRest(n, f.pageTexts(n.ChildByFieldName("arguments"))[0], handed, before)
		return pythonValue{rendered: true}
	}
	if v, ok := f.constantLookup(n); ok {
		return v
	}
	before := len(f.report.Uses)
	if ok, rest, names, handed := f.renderNamed(n); ok {
		f.noteMethod(n, nil, nil, true)
		if f.pageRest(n, names, handed, before) {
			rest = pyTransfer(rest, m.evidence("call_argument_dependency", n)) // an output of it gets the page
		}
		if len(rest.deps) > 0 {
			// data that no read output writes goes on as through a call that is not read
			return pyProtect(rest, "unknown")
		}
		return pythonValue{rendered: true}
	}
	uses := len(f.report.Uses)
	nodes, values, all, kwNodes, kwValues := f.callArgumentsKW(n)
	f.noteMethod(n, values, kwValues, false)
	if givenValues(values) && givenValues(kwValues) {
		f.set.followedCall(m, n)
	}
	defer f.sqlTextRecord(n, fn, nodes, values, kwNodes, kwValues, uses)
	defer f.pageCall(n, fn, nodes, values, kwNodes, kwValues, uses)
	if len(nodes) > 0 && (q == "os.getenv" || q == "os.environ.get") {
		if key, literal := pyLiteral(m, nodes[0]); literal && key != "" {
			return f.pythonConfigurationRead(n)
		}
	}
	if len(values) == 1 && (q == "urllib.parse.urlparse" || q == "urllib.parse.urlsplit") && len(values[0].configuration) > 0 {
		return pythonValue{binding: "configuration_url", configuration: values[0].configuration.Transfer(m.evidence("configuration_url_parse", n), "")}
	}
	f.interpreterOperation(n, fn, nodes, values)
	f.deserializationOperation(n, fn, nodes, values)
	if v, ok := f.regexMatch(n, q, nodes, values); ok {
		return v
	}
	if v, ok := f.regexGroup(n, fn, nodes); ok {
		return v
	}

	object := pyField(fn, "object")
	method := pyText(m, pyField(fn, "attribute"))
	var receiver pythonValue
	if object != nil {
		receiver = f.eval(object)
	}
	f.clientCall(n, fn, q, method, object, nodes, values, kwNodes, kwValues)
	f.networkClient(n, fn, q, values, kwNodes, kwValues)
	f.namedRedirect(n, fn, object, method, receiver, nodes, values, kwNodes, kwValues)
	// Recording a filesystem candidate is additive and precedes framework call
	// models, which can consume a call such as send_from_directory whole.
	f.pathCall(n, fn, receiver, object, method)
	f.uploadCall(n, fn, object, receiver, method, nodes, values)
	if receiver.binding == "jinja_environment" && method == "from_string" && len(values) > 0 && len(values[0].deps) > 0 {
		f.pythonInterpreter(n, "jinja2.Environment.from_string", fn, values[0], "code", "python-template-source-v1")
	}
	if v, ok := f.frameworkCall(n, q, nodes, values, all); ok {
		return v
	}
	if v, ok := f.namedHTML(n, fn, object, method, receiver, values, all); ok {
		return v
	}
	// Recording a process candidate is additive: the call is then handled exactly as
	// before, so existing candidates, gaps and identities are unchanged.
	f.commandCall(n, fn)

	if receiver.binding == "db_connection" && method == "cursor" {
		return pythonValue{binding: "db_cursor", driver: receiver.driver, evidence: append(receiver.evidence, m.evidence("sink_binding", n))}
	}
	connectionExecution := receiver.binding == "db_connection" && (receiver.driver == "sqlite3" || receiver.driver == "psycopg")
	operation := method == "execute" || method == "executemany" || (method == "executescript" && receiver.driver == "sqlite3")
	if (connectionExecution || receiver.binding == "db_cursor") && operation {
		result := f.sql(n, object, values, receiver)
		result.binding = "db_cursor"
		return result
	}
	if receiver.binding == "db_cursor" && (method == "fetchone" || method == "fetchall") {
		v := receiver
		v.binding = "db_row"
		v.evidence = append(v.evidence, m.evidence("storage_read", n))
		return v
	}
	if method == "get_template" && len(values) == 1 {
		if v, ok := f.jinjaFileTemplate(object, nodes[0]); ok {
			return v
		}
	}
	if receiver.binding == "jinja_file" && method == "render" {
		f.renderJinjaFile(n, receiver)
		return pythonValue{rendered: true}
	}
	if method == "append" && len(values) == 1 && f.route.route.Framework == "wsgi" && len(values[0].deps) > 0 && f.wsgiHTML() && f.wsgiDispatchBranch(n) {
		f.recordXSS(m.evidence("html_response", n), values[0], "html_text", nil)
	}
	if v, ok := f.containerWrite(n, object, method, receiver, values); ok {
		return v
	}
	if receiver.binding == "jinja_template" && method == "render" {
		arguments := all
		// Escaping affects substituted variables, never text compiled as template source.
		if receiver.constant {
			arguments = pyProtect(arguments, receiver.templateEscape)
		}
		v := pyCombine(receiver, arguments)
		v = pyTransfer(v, m.evidence("template_render", n))
		v.binding = ""
		return v
	}
	if receiver.binding == "flask_request" && (method == "get_param" || method == "get_param_as_bool") && len(nodes) > 0 {
		key, _ := pyLiteral(m, nodes[0])
		v := f.source(n, "query", key)
		if method == "get_param_as_bool" {
			v = pyProtect(v, "non_content")
		}
		return v
	}
	if receiver.binding == "flask_request" && method == "get" && f.route.route.Framework == "wsgi" && len(nodes) > 0 {
		if key, _ := pyLiteral(m, nodes[0]); wsgiInput(key) {
			v := f.source(n, "environ", key)
			for _, fallback := range values[1:] {
				v = pyCombine(v, fallback)
			}
			return v
		}
	}
	if callable := receiver.methods[method]; callable != nil && object != nil && object.Kind() == "identifier" {
		// self.<method>(...) in a class-based handler resolves to the registered class's method.
		return f.boundHelper(n, callable, f.ownArguments(receiver, callable, values), kwValues...)
	}
	if v, ok := f.generalRequestCall(n, receiver, object, method, nodes, values); ok {
		return v
	}
	if q == "threading.Thread" {
		return f.threadValue(n)
	}
	if method == "start" && receiver.thread != nil {
		t := receiver.thread
		v := f.boundHelper(n, t.callable, t.args)
		_ = v
		return pythonValue{}
	}
	if method == "get" && len(values) > 0 {
		if v, ok := f.wsgiSelect(receiver, values[0], n); ok {
			for _, fallback := range values[1:] {
				v = pyCombine(v, fallback)
			}
			return v
		}
		key, _ := pyLiteral(m, nodes[0])
		if len(receiver.deps) > 0 || receiver.fields != nil {
			v := f.projectValue(receiver, key, n)
			if len(values) > 1 {
				v = pyCombine(v, values[1])
			}
			return v
		}
	}
	if f.outbound(q) {
		return f.outboundCall(n, q, fn, nodes, values, kwNodes, kwValues)
	}

	if f.logger(q, name, receiver, method) {
		packaged := receiver.binding == pyPackageLogger
		given := len(receiver.deps) > 0 || len(receiver.configuration) > 0
		// A package logger can have a form of its own, and it can hold more values.
		f.recordLoggingPrivacy(n, append(append([]*sitter.Node{}, nodes...), kwNodes...), append(append([]pythonValue{}, values...), kwValues...), packaged || given || len(kwNodes) != 0 || method == "log" || q == "logging.log")
		written := values
		if packaged {
			all = pythonValue{}
			written = append(slices.Clone(values), pyLogFields(m, kwNodes, kwValues)...)
		}
		if given {
			bound := receiver
			bound.binding = ""
			written = append(slices.Clone(written), bound)
		}
		f.configuredLogEmission(n, method == "log" || q == "logging.log", receiver, nodes, values, kwNodes, kwValues)
		for _, v := range written {
			all = pyCombine(all, f.logValue(n, v))
		}
		f.log(n, all)
		return pythonValue{}
	}
	if receiver.binding == "logger" || receiver.binding == pyPackageLogger {
		return f.givenLogger(n, receiver, slices.Concat(nodes, kwNodes), slices.Concat(values, pyLogFields(m, kwNodes, kwValues)))
	}
	if (name == "len" || name == "bool") && f.builtin(name) {
		return pyTransfer(pyProtect(all, "non_content"), m.evidence("non_content", n))
	}
	if (name == "int" || name == "float") && f.builtin(name) {
		return pyTransfer(pyProtect(all, "numeric"), m.evidence("numeric_conversion", n))
	}
	if name == "str" && f.builtin(name) {
		return pyTransfer(all, m.evidence("string_conversion", n))
	}
	if method == "format" || method == "join" {

		v := pyCombine(receiver, all)
		v.built = true
		return pyTransfer(v, m.evidence("string_construction", n))
	}
	if method == "strip" || method == "lower" || method == "upper" || method == "split" {
		return pyTransfer(pyCombine(receiver, all), m.evidence("string_transform", n))
	}
	if q == "logging.getLogger" {
		return pythonValue{binding: "logger", evidence: []analysis.Evidence{m.evidence("logger_binding", n)}}
	}
	called := f.env[name]
	if f.route.dispatch != nil && fn.Kind() != "identifier" && fn.Kind() != "attribute" {
		called = f.eval(fn)
		if called.callable == nil && len(called.others) == 0 && called.replaced && slices.ContainsFunc(values, func(v pythonValue) bool { return v.binding == "flask_request" }) {
			f.unfollowed("A function that gets the request is not followed", n)
		}
	}
	if called.callable != nil || len(called.others) > 0 {
		return f.wsgiCall(n, called, values, kwValues)
	}
	if v, ok := f.declaredCall(n, fn, name, values, kwValues, all); ok {
		return v
	}
	if v, ok := f.finiteCall(n, name, q, values, all); ok {
		return v
	}
	if pyTrustedHTMLName(name) || pyTrustedHTMLName(q) {
		return pyTransfer(all, m.evidence("trusted_html_wrapper", n))
	}

	v := pyCombine(receiver, all)
	v.file = ""
	if v.binding == wsgiItemBinding {
		// What an unknown call makes of the selected function is not that function.
		v.binding, v.callable = "", nil
	}
	v.others, v.replaced = nil, f.route.dispatch != nil && !fromRequestPath(v)
	v.configuration = v.configuration.Transfer(m.evidence("configuration_transform", n), analysis.ConfiguredUnknownContent)
	if len(v.deps) > 0 {
		// parse_qs decodes a query string and keeps its content: no effect on protection.
		if q != "urllib.parse.parse_qs" {
			v = pyProtect(v, "unknown")
		}
		v = pyTransfer(v, m.evidence("call_argument_dependency", n))
		v.gaps = append(v.gaps, f.gap("python_call_unresolved", "unmodeled return/content effect: "+name, n))
		if f.route.generated {
			f.gaps = append(f.gaps, f.gap("python_dispatch_unresolved", "Request-dependent call lacks a supported callable: "+name, n))
		}
	}
	if pyPathObjectNames[q] {
		// A pathlib object keeps the value's dependencies; the receiver of a later
		// read or write method carries the effective path.
		v.binding = "pathlib_path"
	}
	if v.binding == pyPackageLogger {
		v.binding = "" // what a call makes of a logger is no logger
	}
	if makesPackageLogger(f.installed(fn)) {
		v.binding = pyPackageLogger
	}
	if strings.HasPrefix(q, "tarfile.") && pyArchiveOpens[q] != "" {
		// Opened TarFile carries archive provenance into extractall.
		v.binding = "tarfile_archive"
	}
	return v
}

// declaredCall resolves a file helper only after accounting for local bindings.
func (f *pythonFlow) declaredCall(n, fn *sitter.Node, name string, values, kwValues []pythonValue, all pythonValue) (pythonValue, bool) {
	m := f.module
	if target, key := f.set.resolve(m, name, 0); target != nil && target.funcs[key] != nil {
		root, _, _ := strings.Cut(name, ".")
		_, shadow := f.env[root]
		switch {
		case shadow:
			// An assignment or parameter hides the file helper.
		case f.localImport(fn, root):
			// Only a uniquely bound project function can replace the file helper.
			// Otherwise keep the ordinary unresolved call and its inputs below.
			if d, ok := f.set.boundTo(m, fn, true); ok && f.imports[root].node != nil &&
				d.node.Kind() == "function_definition" && f.set.runsAsWritten(d) &&
				!f.set.staticInvalid[d.module.file+":"+functionName(d)] {
				return f.helper(n, &pythonBoundCallable{module: d.module, fn: d.node}, values, kwValues), true
			}
		case !f.set.staticInvalid[m.file+":"+root] && !f.set.staticInvalid[target.file+":"+key]:
			if callable := f.staticCallable(n); callable != nil {
				return pythonValue{callable: callable}, true
			}
			return f.helper(n, &pythonBoundCallable{module: target, fn: target.funcs[key], open: f.importOpen(n, fn)}, values, kwValues), true
		}
	}
	return pythonValue{}, false
}

// localImport checks the lexical scope too. An import inside a branch binds
// the name in the function even when the branch environments were joined.
func (f *pythonFlow) localImport(fn *sitter.Node, root string) bool {
	scope := scopeAround(fn)
	if scope == nil {
		return false
	}
	for _, at := range f.module.bindingsIn(scope, root) {
		if at.Kind() == "import_statement" || at.Kind() == "import_from_statement" {
			return true
		}
	}
	return false
}

// pyTrustedHTMLName reports a name of a call that is not read whose last part is that of
// the wrapper that marks text as trusted HTML: Markup, mark_safe, SafeString, SafeText. A
// package re-exports the wrapper under its own name (flask.Markup, jinja2.Markup,
// django.utils.html.mark_safe), and an output that escapes passes such a value as it is.
func pyTrustedHTMLName(name string) bool {
	switch name[strings.LastIndexByte(name, '.')+1:] {
	case "Markup", "mark_safe", "SafeString", "SafeText":
		return true
	}
	return false
}

func (f *pythonFlow) builtin(name string) bool {
	_, local := f.env[name]
	return !local && f.module.vars[name] == nil && f.module.funcs[name] == nil && f.module.imports[name].node == nil
}
func (f *pythonFlow) helper(call *sitter.Node, callable *pythonBoundCallable, values, named []pythonValue) pythonValue {
	v := f.boundHelper(call, callable, values, named...)
	if s := f.route.selecting; s != nil && s.same(callable) {
		if len(values) != 2 || !fromRequestPath(values[0]) || !fromRequestPath(values[1]) {
			f.unfollowed("The selecting function is called with a value that is not from the request path", call)
			return v
		}
		v.binding, v.callable = wsgiItemBinding, f.route.dispatch
	}
	return v
}

// boundHelper runs a project function. named are the values of its named arguments.
func (f *pythonFlow) boundHelper(call *sitter.Node, callable *pythonBoundCallable, values []pythonValue, named ...pythonValue) pythonValue {
	if callable.open {
		last := *callable
		last.open = false
		v := f.boundHelper(call, &last, values, named...)
		return guessedValue(withArguments(v, slices.Concat(values, named)), f.module.evidence("call_argument_dependency", call))
	}
	m, fn := callable.module, callable.fn
	f.context = append(f.context, callable.evidence...)
	key := fmt.Sprintf("%s:%d", m.file, fn.StartByte())
	calls, limit := f.calls()
	if f.depth >= 3 || *calls >= limit || f.stack[key] {
		if f.budget != nil && (f.depth >= 3 || *calls >= limit) {
			f.budget.leaveOut(f.module, call)
		}
		if f.closedSummaryCall(call, callable, values) {
			return pythonValue{}
		}
		if v, ok := f.applyWitness(call, callable, values); ok {
			return v
		}

		f.configuredUnfollowed(call, values, named)
		v := pythonValue{}
		for _, a := range slices.Concat(values, named) {
			v = pyCombine(v, a)
		}
		v = pyProtect(v, "unknown")
		limited := f.gap("work_limit", "Python helper expansion depth/cycle/work limit", call)
		v.gaps = append(v.gaps, limited)
		if f.late && *calls >= limit {
			f.keepGaps([]analysis.Gap{limited})
		}
		return v
	}
	*calls++
	f.stack[key] = true
	defer delete(f.stack, key)
	if bound := f.route.dispatch; bound != nil && f.followed != nil && bound.module == m && bound.fn.Id() == fn.Id() {
		f.followed.run = true
	}
	return f.helperFrame(call, callable, values, named, nil)
}

func (f *pythonFlow) helperFrame(call *sitter.Node, callable *pythonBoundCallable, values, named []pythonValue, plan *pythonWitnessPlan) pythonValue {
	m, fn := callable.module, callable.fn
	f.context = append(f.context, m.evidence("helper_definition", fn), f.module.evidence("call_binding", call))
	usesBefore := len(f.report.Uses)
	h := f.clone()
	h.module = m
	h.entered, h.repeats = 0, f.repeats && f.entered != call.Id()
	h.selectionActive = f.selectionActive || f.selectorMatches(callable, values)
	h.depth++
	h.env = map[string]pythonValue{}
	for k, v := range callable.closure {
		h.env[k] = v
	}
	h.imports = map[string]pythonImport{}
	h.openEnclosingNames(fn)
	h.context = append(h.context, m.evidence("helper_definition", fn), f.module.evidence("call_binding", call))
	h.path = append(slices.Clip(f.path), f.module.evidence("call_binding", call))
	params := fn.ChildByFieldName("parameters")
	bound := f.bindsKeywordOnly(call, callable, values, named)
	for i := uint(0); !bound && params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		if p.IsExtra() {
			continue
		}
		if strings.Contains(p.Kind(), "splat") || strings.Contains(pyText(m, p), "*") {
			f.configuredUnfollowed(call, values, named)
			v := pythonValue{unknown: true, gaps: []analysis.Gap{{Kind: "python_parameter_unresolved", Detail: "variadic helper binding is not modeled", At: parse.Span(m.file, p)}}}
			for _, arg := range slices.Concat(values, named) {
				v = pyCombine(v, arg)
			}
			return pyTransfer(pyProtect(v, "unknown"), f.module.evidence("call_argument_dependency", call))
		}
	}
	if !f.bindHelperInputs(h, call, params, values, named) {
		f.configuredUnfollowed(call, values, named)
		return f.unboundInputs(call, values, named, "The values supplied here do not match the function definition. Check which function runs and which values it receives.")
	}
	if plan == nil {
		h.block(fn.ChildByFieldName("body"))
	} else {
		h.witnessValues = map[uintptr]pythonValue{}
		for _, op := range plan.ops {
			v := h.witnessExpression(op.expr)
			if op.returned {
				h.returns = pyCombine(h.returns, v)
				break
			}
			if op.expr != nil {
				h.markGuard(op.expr.node, v)
			}
		}
	}
	f.mergeGuards(h)
	f.context = pythonMergeEvidence(f.context, h.context)
	h.returns.gaps = pythonMergeGaps(h.returns.gaps, h.gaps)
	if pythonSummaryShadow != nil {
		pythonSummaryShadow(f, call, callable, values, h.returns, len(f.report.Uses)-usesBefore)
	}
	return pyTransfer(h.returns, f.module.evidence("helper_return", call))
}

func (f *pythonFlow) unboundInputs(call *sitter.Node, values, named []pythonValue, reason string) pythonValue {
	v := pythonValue{unknown: true}
	for _, arg := range slices.Concat(values, named) {
		v = pyCombine(v, arg)
	}
	// An arbitrary field map from one argument cannot describe the others.
	v.fields = nil
	v.gaps = append(slices.Clip(v.gaps), f.gap("python_parameter_unresolved", reason, call))
	return pyTransfer(pyProtect(v, "unknown"), f.module.evidence("call_argument_dependency", call))
}

// bindHelperInputs fills the existing helper frame. For a function supplied by
// a local import, only rely on its result when every input has a unique slot.
// Other frames can receive implicit arguments from the framework.
func (f *pythonFlow) bindHelperInputs(h *pythonFlow, call, params *sitter.Node, values, named []pythonValue) bool {
	m := h.module
	root := leftmostName(pyField(call, "function"))
	check := root != nil && f.imports[pyText(f.module, root)].node != nil
	// Values before the first unpacking (including a bound receiver) and
	// explicit keywords still have certain slots. Read the body with the
	// remaining dependencies for each slot the unpacking could supply.
	var unpacked *pythonValue
	if hasSplat(pyField(call, "arguments")) {
		nodes := pyArgs(call)
		for i, arg := range nodes {
			if arg.Kind() == "list_splat" || arg.Kind() == "dictionary_splat" {
				first := min(len(values), max(0, len(values)-len(nodes))+i)
				input := f.unboundInputs(call, values[first:], nil, "This call passes a group of values together. Check which of those values the function uses and how it handles them.")
				unpacked = &input
				values = values[:first]
				break
			}
		}
	}
	pos, used := 0, 0
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		switch {
		case p.IsExtra():
			continue
		case p.Kind() == "positional_separator":
			if check && used != 0 {
				return false
			}
			continue
		case p.Kind() == "keyword_separator":
			if check && pos < len(values) {
				return false
			}
			pos = len(values)
			continue
		}
		name := p
		if p.Kind() != "identifier" {
			name = pyField(p, "name")
			if name == nil && p.Kind() == "typed_parameter" {
				name = p.NamedChild(0)
			}
		}
		if name == nil || name.Kind() != "identifier" {
			if check {
				return false
			}
			h.gaps = append(h.gaps, analysis.Gap{Kind: "python_parameter_unresolved", Detail: "unsupported helper parameter", At: parse.Span(m.file, p)})
			continue
		}
		key := pyText(m, name)
		var v pythonValue
		switch {
		case pos < len(values):
			v = pyTransfer(values[pos], m.evidence("argument_to_parameter", p))
			pos++
		default:
			if keyword := pyKeywordIn(f.module, call, key); keyword != nil {
				v = pyTransfer(f.keywordValue(call, keyword, named), m.evidence("argument_to_parameter", p))
				used++
			} else if unpacked != nil {
				v = pyTransfer(*unpacked, m.evidence("argument_to_parameter", p))
			} else if value := pyField(p, "value"); value != nil {
				v = h.eval(value)
			} else if check {
				return false
			}
		}
		h.env[key] = v
	}
	return !check || pos == len(values) && used == len(named)
}

func (f *pythonFlow) callArguments(n *sitter.Node) ([]*sitter.Node, []pythonValue, pythonValue) {
	nodes, values, all, _, _ := f.callArgumentsKW(n)
	return nodes, values, all
}

// callArgumentsKW is callArguments that also returns keyword argument value
// nodes and their values (same evaluation order, each evaluated once).
func (f *pythonFlow) callArgumentsKW(n *sitter.Node) ([]*sitter.Node, []pythonValue, pythonValue, []*sitter.Node, []pythonValue) {
	nodes := pyArgs(n)
	values := make([]pythonValue, len(nodes))
	var all pythonValue
	for i, a := range nodes {
		values[i] = f.eval(a)
		all = pyCombine(all, values[i])
	}
	var kwNodes []*sitter.Node
	var kwValues []pythonValue
	args := n.ChildByFieldName("arguments")
	if args != nil {
		for i := uint(0); i < args.NamedChildCount(); i++ {
			a := args.NamedChild(i)
			if a.Kind() == "keyword_argument" {
				v := f.eval(a.ChildByFieldName("value"))
				all = pyCombine(all, v)
				kwNodes = append(kwNodes, a.ChildByFieldName("value"))
				kwValues = append(kwValues, v)
			}
		}
	}
	return nodes, values, all, kwNodes, kwValues
}
