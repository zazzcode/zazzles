package langpy

import (
	"path"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

var pythonEmailLiteral = regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)

func (f *pythonFlow) logValue(n *sitter.Node, v pythonValue) pythonValue {
	if v.constant && pythonEmailLiteral.MatchString(v.literal) {
		source := f.module.evidence("literal_sensitive_source", n)
		if len(v.evidence) > 0 {
			source = v.evidence[0]
			source.Kind = "literal_sensitive_source"
		}
		v.deps = append(v.deps, pythonDep{dep: analysis.Dependency{Source: source, Transfers: []analysis.Evidence{f.module.evidence("log_argument", n)}}, protection: "raw", container: "literal", key: "email"})
	}
	if v.binding == "db_row" && len(v.deps) == 0 {
		source := f.module.evidence("storage_source", n)
		if len(v.evidence) > 0 {
			source = v.evidence[len(v.evidence)-1]
			source.Kind = "storage_source"
		}
		v.deps = append(v.deps, pythonDep{dep: analysis.Dependency{Source: source, Transfers: append([]analysis.Evidence{}, v.evidence...)}, protection: "unknown", container: "body", key: ""})
	}
	for i := range v.deps {
		d := &v.deps[i]
		if d.dep.StorageKey != "" {
			parts := strings.Split(d.dep.StorageKey, ".")
			d.key = parts[len(parts)-1]
			d.container = "stored"
		}
	}
	return v
}

// pyPackageLogger is the binding of a logger that an installed package offers. A
// logger of the standard module logging has the binding "logger".
const pyPackageLogger = "package_logger"

// pyPackageLogMethods are the methods with which such a logger writes. Any other
// method gives a logger again.
var pyPackageLogMethods = map[string]bool{"debug": true, "info": true, "warning": true, "warn": true, "error": true, "exception": true, "critical": true, "log": true,
	"fatal": true, "trace": true, "success": true, "notice": true}

// packageLogger reports whether a name or an attribute is a logger that an
// installed package offers: its name in the package is logger, or it is the
// attribute logger of an object that the package made. A name of the module
// counts through the expression that sets it.
func (f *pythonFlow) packageLogger(n *sitter.Node, depth int) bool {
	if n == nil || depth > 4 {
		return false
	}
	m := f.module
	switch n.Kind() {
	case "identifier":
		if offersLogger(f.installed(n)) {
			return true
		}
		name := pyText(m, n)
		if f.localName(name) {
			return false
		}
		// logger = logger.bind(...) after the import keeps the imported logger.
		if imp, ok := m.imports[name]; ok && depth > 0 && offersLogger(f.outside(imp.module+"."+imp.name)) {
			return true
		}
		return slices.ContainsFunc(f.makers(name), func(made *sitter.Node) bool { return f.packageLogger(made, depth+1) })
	case "attribute":
		if pyText(m, n.ChildByFieldName("attribute")) != "logger" {
			return false
		}
		return offersLogger(f.installed(n)) || f.packageObject(n.ChildByFieldName("object"))
	case "call":
		fn := n.ChildByFieldName("function")
		return makesPackageLogger(f.installed(fn)) ||
			fn.Kind() == "attribute" && !pyPackageLogMethods[pyText(m, fn.ChildByFieldName("attribute"))] && f.packageLogger(fn.ChildByFieldName("object"), depth+1)
	}
	return false
}

// packageObject reports whether a name of this module, or of one that it imports,
// is set to what a call of an installed package returns.
func (f *pythonFlow) packageObject(n *sitter.Node) bool {
	name := pyText(f.module, n)
	if f.madeByPackage(name) {
		return true
	}
	if f.localName(strings.Split(name, ".")[0]) {
		return false
	}
	m, key := f.set.resolve(f.module, name, 0)
	if m == nil || m.vars[key] == nil || m.vars[key].Kind() != "call" {
		return false
	}
	other := pythonFlow{set: f.set, module: m}
	return other.installed(m.vars[key].ChildByFieldName("function")) != ""
}

func (f *pythonFlow) localName(name string) bool {
	v, local := f.env[name]
	_, imported := f.imports[name]
	return local && !v.open() || imported
}

func offersLogger(q string) bool { return strings.HasSuffix(q, ".logger") }

// makesPackageLogger reports whether a function of a package makes a logger, for
// example get_logger or getLogger. The module logging has its own binding.
func makesPackageLogger(q string) bool {
	name := strings.ToLower(strings.ReplaceAll(q[strings.LastIndex(q, ".")+1:], "_", ""))
	return strings.Contains(q, ".") && !strings.HasPrefix(q, "logging.") && strings.HasSuffix(name, "logger")
}

// installed returns the full name of an imported name or attribute when its
// package is installed. It is empty when the import is a file of the project.
// Python looks for a file beside the program first, so the folders above this
// module count as places of the project.
func (f *pythonFlow) installed(n *sitter.Node) string {
	if n == nil || n.Kind() != "identifier" && n.Kind() != "attribute" {
		return ""
	}
	return f.outside(f.qualified(pyText(f.module, n)))
}

func (f *pythonFlow) outside(q string) string {
	if q == "" || q[0] == '.' || strings.ContainsAny(q, "()[] ") {
		return ""
	}
	file := ""
	for _, part := range strings.Split(q, ".") {
		file = path.Join(file, part)
		for dir := path.Dir(f.module.file); ; dir = path.Dir(dir) {
			for _, own := range []string{path.Join(dir, file+".py"), path.Join(dir, file, "__init__.py")} {
				if f.set.modules[own] != nil && own != f.module.file {
					return ""
				}
			}
			if dir == "." {
				break
			}
		}
	}
	return q
}

// givenLogger is the logger that a method such as bind returns. Each later call
// of it writes the values that the method got.
func (f *pythonFlow) givenLogger(n *sitter.Node, logger pythonValue, nodes []*sitter.Node, values []pythonValue) pythonValue {
	v := pythonValue{binding: logger.binding, evidence: logger.evidence, deps: logger.deps, configuration: logger.configuration}
	if len(v.deps) > 0 {
		v.gaps = logger.gaps
	}
	for i, value := range values {
		value.binding, value.callable, value.fields = "", nil, nil
		v = pyCombine(v, pyTransfer(value, f.module.evidence("log_argument", nodes[i])))
	}
	v.binding = logger.binding
	return v
}

// pyLogFields returns the values of the named arguments that a log call writes.
// An option of the call itself keeps its place without a value.
func pyLogFields(m *pythonModule, nodes []*sitter.Node, values []pythonValue) []pythonValue {
	out := append([]pythonValue{}, values...)
	for i, n := range nodes {
		switch pyText(m, n.Parent().ChildByFieldName("name")) {
		case "exc_info", "stack_info", "stacklevel":
			out[i] = pythonValue{}
		}
	}
	return out
}

// pyWholeRequestPart maps the names under which frameworks offer a whole part of a request.
var pyWholeRequestPart = map[string]string{"post": "body", "form": "body", "data": "body", "body": "body", "json": "body",
	"get": "query", "args": "query", "query": "query", "query_params": "query", "params": "query", "query_string": "query",
	"headers": "headers", "meta": "headers", "environ": "headers", "cookies": "cookies"}

// pyWholePart returns the part of the request that a value of a request of a framework
// found by its form is as a whole: request.POST, request.POST.dict() and
// self.request.headers are, because an attribute that names a part is the last step that
// selects a field. request.POST['data'] and request.POST.get('data') are one field,
// whatever the field is named.
func pyWholePart(d pythonDep) string {
	part := pyWholeRequestPart[strings.ToLower(d.key)]
	if d.container != generalContainer || part == "" {
		return ""
	}
	last := -1 // the step that selected the key; a later call such as .dict() selects none
	for i, e := range d.dep.Transfers {
		if e.Kind == "field_projection" && e.Text == d.key {
			last = i
		}
	}
	if last < 0 {
		return ""
	}
	at := d.dep.Transfers[last].Span
	for _, e := range d.dep.Transfers {
		if e.Kind == "field_projection" && e.Span == at && strings.HasSuffix(strings.TrimSpace(e.Text), "."+d.key) {
			return part
		}
	}
	return ""
}

// pyStep is one step on the way of a value in which the code takes something out of
// something else: by an "attribute", by a "key", also with get, by a "call" that is not
// read, or one "item" of several. The way has it at the place at.
type pyStep struct {
	by, name string
	at       int
}

// steps returns the way of a value and the steps on it, in their order. The source is the
// first step when it is more than a name, as self.headers is.
func (s *pythonSet) steps(d pythonDep) ([]analysis.Evidence, []pyStep) {
	var out []pyStep
	way := append([]analysis.Evidence{d.dep.Source}, d.dep.Transfers...)
	for i, e := range way {
		switch {
		case i > 1 && e.Kind == "field_projection" && e.Kind == d.dep.Transfers[i-2].Kind && e.Span == d.dep.Transfers[i-2].Span:
			out[len(out)-1].name = e.Text // the field that the step before it selects
		case i == 0 || e.Kind == "field_projection":
			m, n := s.nodeOf(e)
			switch {
			case n == nil:
				return nil, nil
			case n.Kind() == "attribute":
				out = append(out, pyStep{"attribute", pyText(m, n.ChildByFieldName("attribute")), i})
			case n.Kind() == "subscript":
				key, _ := pyLiteral(m, n.ChildByFieldName("subscript"))
				out = append(out, pyStep{"key", key, i})
			case n.Kind() == "call" && pyText(m, pyField(n.ChildByFieldName("function"), "attribute")) == "get":
				key := ""
				if args := pyArgs(n); len(args) > 0 {
					key, _ = pyLiteral(m, args[0])
				}
				out = append(out, pyStep{"key", key, i})
			case i > 0 || n.Kind() == "call": // a parameter is a source without a step
				out = append(out, pyStep{by: "call", at: i})
			}
		case e.Kind == "loop_item" || e.Kind == "tuple_unpack":
			out = append(out, pyStep{by: "item", at: i})
		}
	}
	return way, out
}

func (s *pythonSet) nodeOf(e analysis.Evidence) (*pythonModule, *sitter.Node) {
	m := s.modules[e.Span.File]
	if m == nil {
		return nil, nil
	}
	return m, parse.NodeAt(m.tree.RootNode(), e.Span.StartByte, e.Span.EndByte)
}

// pyHandsOn are the expressions that give one of their values on as it is. The value on
// which a method is called, and the one from which an item is taken, are under the last three.
var pyHandsOn = map[string]bool{"parenthesized_expression": true, "boolean_operator": true, "conditional_expression": true, "await": true,
	"assignment": true, "keyword_argument": true, "pair": true, "attribute": true, "call": true, "subscript": true}

// handedOn reports whether the code gives a value on alone from one place of its way to the
// next, and in how many dictionaries it puts the value there. A tuple, a list, a longer text
// or a call that is not read can hold other values beside it, so any other form is not alone.
// When the next place reads a key by its name, the way goes up to the value of that key.
func (s *pythonSet) handedOn(e, next analysis.Evidence, key string) (dictionaries int, alone bool) {
	switch e.Kind {
	case "tuple_unpack", "loop_item", "argument_to_parameter", "closure_capture":
		return 0, key == "" // the value has a name, and the next place reads it
	}
	m, n := s.nodeOf(e)
	for n != nil && (e.Span.File != next.Span.File || int(n.StartByte()) != next.Span.StartByte || int(n.EndByte()) != next.Span.EndByte) {
		if n = n.Parent(); n == nil {
			break
		}
		if n.Kind() == "pair" && key != "" {
			if name, _ := pyLiteral(m, n.ChildByFieldName("key")); name == key {
				return dictionaries, true
			}
		}
		switch kind := n.Kind(); {
		case kind == "dictionary":
			dictionaries++
		case kind == "argument_list":
			return dictionaries, key == "" && (next.Kind == "argument_to_parameter" || next.Kind == "string_conversion")
		case !pyHandsOn[kind]:
			return dictionaries, key == "" && (strings.HasSuffix(kind, "_statement") || next.Kind == "loop_item" && kind == "for_in_clause")
		}
	}
	return dictionaries, n != nil && key == ""
}

// partsOnly reports whether each step after the first takes a part of the value that the
// first one selects. A step into something that the code built around the value can take what
// stands beside it. Only the named key of a dictionary is known to give the value back.
func (s *pythonSet) partsOnly(way []analysis.Evidence, steps []pyStep) bool {
	dictionaries := 0
	for i, step := range steps[1:] {
		for at := steps[i].at + 1; at <= step.at; at++ {
			key := ""
			if at == step.at {
				key = step.name
			}
			more, alone := s.handedOn(way[at-1], way[at], key)
			if !alone {
				return false
			}
			dictionaries += more
		}
		if step.by == "attribute" || step.by == "call" || step.name == "" && dictionaries > 0 {
			return false
		}
	}
	return true
}

// headerField reports the content of a field that is read from the headers of a value from
// outside: message.headers.get('Cookie') or ctx.request.headers['Cookie']. Only attributes
// lead to the headers, and none before them names another part, so the headers of
// message.data, of message.json() and of event['request'] are not known to be those of
// HTTP. The next step selects the field. A part of the field, such as a word or a slice, is
// content too; an attribute or a call that takes something from it is not read, and an item
// of a tuple or list that the code puts the field into can be another value.
// What the code did to the object before is not read either: a field that it set to
// another value first is reported like any other.
func (f *pythonFlow) headerField(d pythonDep) bool {
	way, steps := f.set.steps(d)
	at := slices.IndexFunc(steps, func(s pyStep) bool {
		return s.by != "attribute" || pyWholeRequestPart[strings.ToLower(s.name)] != ""
	})
	return at >= 0 && at+1 < len(steps) && steps[at].by == "attribute" && strings.EqualFold(steps[at].name, "headers") &&
		steps[at+1].by != "call" && steps[at+1].name == d.key &&
		f.set.partsOnly(way, steps[at+1:])
}

// logContainer names the part of a request that a logged value comes from with
// the words of LogDataClass. A field with an unknown name is not the whole part;
// only a header or cookie of unknown name is recorded like all of them, as before.
func (f *pythonFlow) logContainer(d pythonDep) string {
	switch d.container {
	case "body", "query", "headers", "cookies":
		return d.container
	case generalContainer:
		if part := pyWholePart(d); part != "" {
			return part
		}
		if f.headerField(d) {
			return "headers"
		}
	}
	part := map[string]string{"http.query": "query", "http.form": "body", "http.body": "body", "http.query_or_form": "body", "http.headers": "headers"}[pythonInputOrigin(d.container, d.key)]
	if part == "" || d.key == "" && slices.ContainsFunc(d.dep.Transfers, func(e analysis.Evidence) bool { return e.Kind == "field_projection" }) {
		return d.container
	}
	return part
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
		class, hint, entry := parse.LogDataClass(f.set.sensitiveFields, f.logContainer(d), key)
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
