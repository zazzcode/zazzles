package langpy

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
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
		unread := f.unreadLocals(locals, nil)
		f.templateUsed = nil
		f.pageRest(n, unread, before)
		return pythonValue{rendered: true}
	}
	if v, ok := f.constantLookup(n); ok {
		return v
	}
	before := len(f.report.Uses)
	if ok, rest, unread := f.renderNamed(n); ok {
		f.noteMethod(n, nil, nil, true)
		if made := len(f.report.Uses); f.pageRest(n, unread, before) && len(f.report.Uses) > made {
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
	if target, key := f.set.resolve(m, name, 0); target != nil && target.funcs[key] != nil {
		// Local assignments/parameters override helper declarations and imported helpers.
		if _, shadow := f.env[strings.Split(name, ".")[0]]; !shadow && !f.set.staticInvalid[m.file+":"+strings.Split(name, ".")[0]] && !f.set.staticInvalid[target.file+":"+key] {
			if callable := f.staticCallable(n); callable != nil {
				return pythonValue{callable: callable}
			}
			return f.helper(n, &pythonBoundCallable{module: target, fn: target.funcs[key], open: f.importOpen(n, fn)}, values, kwValues)
		}
	}
	if v, ok := f.finiteCall(n, name, q, values, all); ok {
		return v
	}
	if pyTrustedHTMLName(name) || pyTrustedHTMLName(q) {
		return pyTransfer(all, m.evidence("trusted_html_wrapper", n))
	}

	v := pyCombine(receiver, all)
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
		v.binding, v.callable = wsgiItemBinding, f.route.dispatch.opened(callable.open)
	}
	return v
}

// boundHelper runs a project function. named are the values of its named arguments.
func (f *pythonFlow) boundHelper(call *sitter.Node, callable *pythonBoundCallable, values []pythonValue, named ...pythonValue) pythonValue {
	if open := callable.open; open != nil {
		last := *callable
		last.open = nil
		v := f.boundHelper(call, &last, values, named...)
		return openValue(withArguments(v, slices.Concat(values, named)), open, f.module.evidence("call_argument_dependency", call))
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
		for _, a := range values {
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
	h.context = append(h.context, m.evidence("helper_definition", fn), f.module.evidence("call_binding", call))
	params := fn.ChildByFieldName("parameters")
	bound := f.bindsKeywordOnly(call, callable, values, named)
	for i := uint(0); !bound && params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		if strings.Contains(p.Kind(), "splat") || strings.Contains(pyText(m, p), "*") {
			f.configuredUnfollowed(call, values, named)
			v := pythonValue{unknown: true, gaps: []analysis.Gap{{Kind: "python_parameter_unresolved", Detail: "variadic helper binding is not modeled", At: parse.Span(m.file, p)}}}
			for _, arg := range values {
				v = pyCombine(v, arg)
			}
			return pyTransfer(pyProtect(v, "unknown"), f.module.evidence("call_argument_dependency", call))
		}
	}
	pos := 0
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		if p.Kind() == "keyword_separator" {
			pos = len(values) // what stands after a bare * is given by its name
			continue
		}
		name := p
		if p.Kind() != "identifier" {
			name = p.ChildByFieldName("name")
			if name == nil && p.Kind() == "typed_parameter" && p.NamedChildCount() > 0 {
				name = p.NamedChild(0)
			}
		}
		if name == nil {
			h.gaps = append(h.gaps, analysis.Gap{Kind: "python_parameter_unresolved", Detail: "unsupported helper parameter", At: parse.Span(m.file, p)})
			continue
		}
		v := pythonValue{}
		if pos < len(values) {
			v = pyTransfer(values[pos], m.evidence("argument_to_parameter", p))
		} else if keyword := pyKeywordIn(f.module, call, pyText(m, name)); keyword != nil {
			v = pyTransfer(f.keywordValue(call, keyword, named), m.evidence("argument_to_parameter", p))
		} else {
			v = h.eval(p.ChildByFieldName("value"))
		}
		h.env[pyText(m, name)] = v
		pos++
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
	h.returns.gaps = append(h.returns.gaps, h.gaps...)
	if pythonSummaryShadow != nil {
		pythonSummaryShadow(f, call, callable, values, h.returns, len(f.report.Uses)-usesBefore)
	}
	return pyTransfer(h.returns, f.module.evidence("helper_return", call))
}
func (f *pythonFlow) outbound(q string) bool {
	for _, p := range []string{"requests.", "httpx."} {
		if strings.HasPrefix(q, p) {
			switch strings.TrimPrefix(q, p) {
			case "get", "post", "put", "patch", "delete", "head", "request":
				return true
			}
		}
	}
	return q == "urllib.request.urlopen"
}

// pyNetworkClients are the network clients of the standard library whose names do not say
// HTTP. Their meaning is fixed, so they are listed and not known by a name rule: the first
// argument, or the keyword given here, is the host or the URL that they connect to.
var pyNetworkClients = map[string]string{
	"ftplib.FTP": "host", "ftplib.FTP_TLS": "host",
	"smtplib.SMTP": "host", "smtplib.SMTP_SSL": "host", "smtplib.LMTP": "host",
	"poplib.POP3": "host", "poplib.POP3_SSL": "host",
	"imaplib.IMAP4": "host", "imaplib.IMAP4_SSL": "host",
	"telnetlib.Telnet":          "host",
	"socket.create_connection":  "address", // a (host, port) pair
	"asyncio.open_connection":   "host",
	"xmlrpc.client.ServerProxy": "uri", "xmlrpc.client.Server": "uri",
	"urllib.robotparser.RobotFileParser": "url", // read() requests it
}

// networkClient records a network client of the standard library when a value from
// outside selects its host or URL.
func (f *pythonFlow) networkClient(n, fn *sitter.Node, q string, values []pythonValue, kwNodes []*sitter.Node, kwValues []pythonValue) {
	key, listed := pyNetworkClients[q]
	if !listed || f.set.commandTampered(f.module, strings.Split(q, ".")[0]) {
		return
	}
	var destination pythonValue
	if len(values) > 0 {
		destination = values[0]
	}
	if keyword, value := pythonKeywordValue(f.module, n, kwNodes, kwValues, key); keyword != nil {
		destination = value
	}
	if fromOutside(destination) {
		f.ssrf(n, q, fn, destination, analysispacks.PythonNetworkClientContract, nil)
	}
}
func (f *pythonFlow) logger(q, name string, v pythonValue, method string) bool {
	if name == "print" && f.builtin("print") {
		return true
	}
	if v.binding == pyPackageLogger {
		return pyPackageLogMethods[method]
	}
	if strings.HasPrefix(q, "logging.") || v.binding == "logger" {
		switch method {
		case "debug", "info", "warning", "warn", "error", "exception", "critical", "log":
			return true
		}
		switch strings.TrimPrefix(q, "logging.") {
		case "debug", "info", "warning", "error", "exception", "critical", "log":
			return true
		}
	}
	return false
}
func (f *pythonFlow) log(n *sitter.Node, v pythonValue) {
	var claims []analysis.Gap
	var entries []string
	for _, d := range v.deps {
		key := d.key
		if pyWholePart(d) != "" {
			key = "" // the whole part, every field of it
		}
		class, hint, entry := parse.LogDataClass(f.set.sensitiveFields, pyLogContainer(d), key)
		if d.container == "session" {
			class = "container"
		}
		if class == "" {
			continue
		}
		entries = parse.AddFieldEntry(entries, entry)
		kind, detail := "log_sensitive_field_hint", hint+" field hint: "+d.key
		switch {
		case d.protection == "non_content":
			kind, detail = "log_non_content_only", "only a derived non-content fact is emitted"
		case d.protection == "unknown":
			kind, detail = "log_transform_unresolved", "unmodeled content transformation"
		case class == "protocol_credential":
			kind, detail = "log_protocol_credential", "HTTP credential content is emitted"
		case class == "container":
			kind, detail = "log_request_container", "whole request/session container may include sensitive data"
		}
		claims = append(claims, f.gap(kind, detail, n))
		if d.dep.Source.Kind == "literal_sensitive_source" {
			claims = append(claims, f.gap("log_literal_sensitivity_unresolved", "Email syntax alone does not establish that a constant address is private or identifies a person", n))
		}
	}
	leftOut := slices.ContainsFunc(v.gaps, func(g analysis.Gap) bool { return g.Kind == "dependency_limit" })
	if leftOut && len(claims) > 0 {
		// The content itself can be on a path that was left out.
		claims = append(claims, f.gap("log_transform_unresolved", "a path of the logged value was left out", n))
	}
	if len(claims) == 0 {
		if leftOut {
			// The sensitive field can be one that was left out.
			f.keepGaps([]analysis.Gap{f.gap("dependency_limit", "A logged value can be set in more than 64 ways; a log record of it can be missing", n)})
		}
		return
	}
	u := f.addUse("log_sink_candidate", n, v)
	u.SensitiveFieldEntries = entries
	u.Context = append(u.Context, f.module.evidence("logger_binding", n.ChildByFieldName("function")))
	u.Gaps = append(u.Gaps, claims...)
	u.Gaps = append(u.Gaps, f.gap("log_destination_unresolved", "logger handlers/formatters/retention not modeled", n))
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

// pythonRegexFlags maps re flag names to the classifier's flag letters.
var pythonRegexFlags = map[string]string{"re.I": "i", "re.IGNORECASE": "i", "re.X": "x", "re.VERBOSE": "x", "re.A": "a", "re.ASCII": "a",
	"re.S": "s", "re.DOTALL": "s", "re.M": "m", "re.MULTILINE": "m"}

// regexMatch models re.match/fullmatch/search(<literal>, subject[, flags]):
// the match object holds substrings of the subject, so it keeps the
// subject's paths with a regex_match transfer.
func (f *pythonFlow) regexMatch(n *sitter.Node, q string, nodes []*sitter.Node, values []pythonValue) (pythonValue, bool) {
	if q != "re.match" && q != "re.fullmatch" && q != "re.search" {
		return pythonValue{}, false
	}
	if len(nodes) < 2 || len(nodes) > 3 || nodes[0].Kind() != "string" || nodes[1].Kind() == "keyword_argument" {
		return pythonValue{}, false
	}
	m := f.module
	pattern, ok := analysispacks.PythonStringLiteral(pyText(m, nodes[0]))
	if !ok {
		return pythonValue{}, false
	}
	flags := ""
	if len(nodes) == 3 {
		text := pyText(m, nodes[2])
		if nodes[2].Kind() == "keyword_argument" {
			key := pyText(m, nodes[2].ChildByFieldName("name"))
			if key != "flags" {
				return pythonValue{}, false
			}
			text = pyText(m, nodes[2].ChildByFieldName("value"))
		}
		for _, part := range strings.Split(text, "|") {
			letter, known := pythonRegexFlags[strings.TrimSpace(part)]
			if !known {
				return pythonValue{}, false
			}
			flags += letter
		}
	}
	v := pyTransfer(values[1], m.evidence("regex_match", n))
	v.literal, v.constant, v.fields, v.finite = "", false, nil, nil
	v.regex = &pythonRegex{pattern: pattern, flags: flags, text: pyText(m, nodes[0]), call: m.evidence("regex_match", n)}
	return v, true
}

// regexGroup models m.group(n) on a literal regex match object: group n of
// the subject, recorded as a regex_capture transform on each path.
func (f *pythonFlow) regexGroup(n, fn *sitter.Node, nodes []*sitter.Node) (pythonValue, bool) {
	m := f.module
	object := pyField(fn, "object")
	if fn.Kind() != "attribute" || object == nil || object.Kind() != "identifier" || pyText(m, pyField(fn, "attribute")) != "group" || len(nodes) != 1 || nodes[0].Kind() != "integer" {
		return pythonValue{}, false
	}
	match, ok := f.env[pyText(m, object)]
	if !ok || match.regex == nil {
		return pythonValue{}, false
	}
	group, err := strconv.Atoi(pyText(m, nodes[0]))
	if err != nil || group < 1 {
		return pythonValue{}, false
	}
	re := match.regex
	sub, ok := analysispacks.CaptureSubPattern(re.pattern, group)
	if !ok {
		return pythonValue{}, false
	}
	class := analysispacks.ClassifyCapture(sub, analysispacks.FlavorPython, re.flags)
	v := pyTransfer(match, m.evidence("regex_capture", n))
	v.regex = nil
	v.deps = append([]pythonDep{}, v.deps...)
	for i := range v.deps {
		d := &v.deps[i]
		d.dep.Transforms = append(append([]analysis.ValueTransform{}, d.dep.Transforms...), analysis.ValueTransform{Kind: "regex_capture", At: parse.Span(m.file, n),
			Flavor: analysispacks.FlavorPython, Pattern: re.pattern, Flags: re.flags, Group: group, SubPattern: sub, Class: class.Class, Alphabet: class.Alphabet,
			Regex: re.text, Tests: []string{re.call.Text, pyText(m, object)}})
	}
	return v, true
}

// regexMatchTest reports a condition that only tests the presence of a
// literal regex match object: the regex test itself.
func (f *pythonFlow) regexMatchTest(text string) bool {
	for name, v := range f.env {
		if v.regex != nil && parse.MentionsAny(text, []string{name}) && parse.PresenceOnlyCondition(text, []string{name}) {
			return true
		}
	}
	return false
}

func (f *pythonFlow) recordLoggingPrivacy(n *sitter.Node, nodes []*sitter.Node, values []pythonValue, keyword bool) {
	if !f.report.WantsLoggingOperation(parse.HTTPEntry(f.route.route, analysis.Evidence{}, ""), f.route.module.file) {
		return
	}
	op := parse.LoggingOperation(n, nodes, f.module.evidence("logger_binding", n.ChildByFieldName("function")), f.module.evidence, func(i int) []analysis.LoggingInput {
		var sources []analysis.LoggingInput
		if i < len(values) {
			for _, d := range values[i].deps {
				if d.dep.Source.Kind == "input_source" && d.container != "" && d.key != "" && (d.protection == "" || d.protection == "raw") && len(d.dep.Transforms) == 0 {
					sources = append(sources, parse.LoggingInput(d.key, d.dep))
				}
			}
		}
		return sources
	})
	op.Direct = op.Direct && f.depth == 0 && !keyword
	f.report.RecordLoggingOperation(f.invocation.ID, op)
}
