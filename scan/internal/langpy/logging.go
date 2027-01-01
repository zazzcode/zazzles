package langpy

import (
	"path"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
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
		if makesPackageLogger(f.installed(fn)) {
			return true
		}
		if fn.Kind() == "attribute" {
			_, writes := analysispacks.PythonLogMethods.Get(pyText(m, fn.ChildByFieldName("attribute")))
			return !writes && f.packageLogger(fn.ChildByFieldName("object"), depth+1)
		}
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
	return strings.Contains(q, ".") && !strings.HasPrefix(q, analysispacks.PythonLogging+".") && strings.HasSuffix(name, "logger")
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
		name := pyText(m, n.Parent().ChildByFieldName("name"))
		if _, ok := analysispacks.PythonLogOptions.Get(name); ok {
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

// pyLogContainer names the part of a request that a logged value comes from with
// the words of LogDataClass. A field with an unknown name is not the whole part;
// only a header or cookie of unknown name is recorded like all of them, as before.
func pyLogContainer(d pythonDep) string {
	switch d.container {
	case "body", "query", "headers", "cookies":
		return d.container
	case generalContainer:
		if part := pyWholePart(d); part != "" {
			return part
		}
	}
	part := map[string]string{"http.query": "query", "http.form": "body", "http.body": "body", "http.query_or_form": "body", "http.headers": "headers"}[pythonInputOrigin(d.container, d.key)]
	if part == "" || d.key == "" && slices.ContainsFunc(d.dep.Transfers, func(e analysis.Evidence) bool { return e.Kind == "field_projection" }) {
		return d.container
	}
	return part
}

func (f *pythonFlow) logger(q, name string, v pythonValue, method string) bool {
	if name == analysispacks.PythonPrint && f.builtin(analysispacks.PythonPrint) {
		return true
	}
	if v.binding == pyPackageLogger {
		_, writes := analysispacks.PythonLogMethods.Get(method)
		return writes
	}
	if strings.HasPrefix(q, analysispacks.PythonLogging+".") || v.binding == "logger" {
		switch method {
		case analysispacks.PythonLogDebug, analysispacks.PythonLogInfo, analysispacks.PythonLogWarning,
			analysispacks.PythonLogWarn, analysispacks.PythonLogError, analysispacks.PythonLogException,
			analysispacks.PythonLogCritical, analysispacks.PythonLogAtLevel:
			return true
		}
		// The fallback accepts warning but omits warn.
		switch strings.TrimPrefix(q, analysispacks.PythonLogging+".") {
		case analysispacks.PythonLogDebug, analysispacks.PythonLogInfo, analysispacks.PythonLogWarning,
			analysispacks.PythonLogError, analysispacks.PythonLogException, analysispacks.PythonLogCritical,
			analysispacks.PythonLogAtLevel:
			return true
		}
	}
	return false
}

func (f *pythonFlow) log(n *sitter.Node, v pythonValue) {
	var claims []analysis.Gap
	var entries []string
	for _, d := range v.deps {
		at := f.logPlace(d)
		class, hint, entry := parse.LogDataClass(f.set.sensitiveFields, at.Container, at.Key)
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
		case class != "container" && f.logWrites.Between(d.dep, at):
			kind, detail = parse.LogWrittenGap(d.key)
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
				if d.dep.Source.Kind == "input_source" && d.container != "" && d.key != "" && (d.protection == "" || d.protection == "raw") && len(d.dep.Transforms) == 0 && !f.logWrites.Between(d.dep, f.logPlace(d)) {
					sources = append(sources, parse.LoggingInput(d.key, d.dep))
				}
			}
		}
		return sources
	})
	op.Direct = op.Direct && f.depth == 0 && !keyword
	f.report.RecordLoggingOperation(f.invocation.ID, op)
}
