package langphp

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// methodCall models OO operations: SQL engines, upload handling and helpers.
func (f *phpFlow) methodCall(n *sitter.Node, nodes []*sitter.Node, values []phpValue) phpValue {
	m := f.module
	fn := phpField(n, "name")
	method := ""
	if fn != nil {
		method = phpText(m, fn)
	}
	obj := phpField(n, "object")
	if obj == nil {
		return sliceFrom(values, 0)
	}
	receiver := f.eval(obj)
	if v, ok := f.mailerCall(n, receiver, method, values); ok {
		return v
	}
	if v, ok := f.symfonyOperationMethod(n, receiver, method, nodes, values); ok {
		return v
	}
	if v, ok := f.requestCall(n, receiver, method, values); ok {
		return v
	}
	if f.phpLoggingMethod(n, receiver, method, nodes, values) {
		return phpValue{}
	}
	if f.symfonyUploadMove(n, receiver, method, nodes, values) {
		return phpValue{unknown: true}
	}
	if v, ok := f.symfonyRedirectCall(n, receiver, method, nodes, values); ok {
		return v
	}
	if v, ok := f.symfonyControllerCall(n, receiver, method, values); ok {
		return v
	}
	if v, ok := f.doctrineStorageCall(n, receiver, method, values); ok {
		return v
	}
	if v, ok := f.doctrineSQLCall(n, receiver, method, nodes, values); ok {
		return v
	}
	name := ""
	if obj.Kind() == "variable_name" {
		name = phpVarName(m, obj)
	}
	if len(values) == 0 && receiver.binding == "db_connection" {
		switch method {
		case "query", "real_query", "multi_query", "exec", "prepare":
			// A SQL operation without a SQL operand has no claim.
			return phpValue{}
		}
	}

	switch {
	case receiver.binding == "db_connection" && receiver.driver == "mysqli" && (method == "query" || method == "real_query" || method == "multi_query"):
		return f.sql(n, nodes, values, receiver, values[0], "mysqli")
	case receiver.binding == "db_connection" && receiver.driver == "mysqli" && method == "prepare":
		return f.sqlPrepare(n, nodes, values, receiver, values[0], "mysqli", "")
	case receiver.binding == "db_connection" && receiver.driver == "pdo" && (method == "query" || method == "exec"):
		return f.sql(n, nodes, values, receiver, values[0], "pdo")
	case receiver.binding == "db_connection" && receiver.driver == "pdo" && method == "prepare":
		return f.sqlPrepare(n, nodes, values, receiver, values[0], "pdo", "")
	case receiver.binding == "db_connection" && receiver.driver == "sqlite3" && (method == "query" || method == "exec"):
		return f.sql(n, nodes, values, receiver, values[0], "sqlite3")
	case receiver.binding == "db_connection" && receiver.driver == "sqlite3" && method == "prepare":
		return f.sqlPrepare(n, nodes, values, receiver, values[0], "sqlite3", "")
	case receiver.binding == "db_statement" && (method == "bindParam" || method == "bindValue"):
		stmt := receiver
		stmt.bindingControls = append(stmt.bindingControls, m.evidence("parameter_binding", n))
		// bindParam(name, &var)/bindValue(name, var): argument 1 is the bound
		// value operand; it rides the statement to execute().
		if len(values) > 1 {
			stmt.sqlParams = append(append([]phpValue{}, receiver.sqlParams...), values[1])
		}
		if name != "" {
			f.env[name] = stmt
			f.markDirty(name)
		}
		return phpValue{}
	case receiver.binding == "db_statement" && method == "execute":
		executed := f.sqlExecPrepared(n, receiver)
		executed.evidence = append(executed.evidence, m.evidence("statement_execute", n))
		if name != "" {
			f.env[name] = executed
			f.markDirty(name)
		}
		return executed
	case receiver.binding == "db_statement" || receiver.binding == "db_connection":
		switch method {
		case "fetch", "fetchAll", "fetchAssoc", "fetchArray", "fetchObject", "fetchColumn", "fetchassoc", "fetcharray":
			return f.sqlFetch(n, receiver)
		}
	case receiver.binding == "db_result":
		if method == "fetchArray" || method == "fetchassoc" || method == "fetchAssoc" || method == "fetch" {
			return f.sqlFetch(n, receiver)
		}
	}

	// Twig Environment::createTemplate(source) compiles template source
	// (close-findings-gaps D-24); the class is matched by its qualified name.
	if method == "createTemplate" && len(values) >= 1 && receiver.class == "Twig\\Environment" {
		f.templateUse(n, "Twig\\Environment::createTemplate", values[0], nodes[0])
		// The compiled template renders its own source text.
		t := phpTransfer(values[0], m.evidence("template_source_construction", n))
		t.binding, t.literals, t.constant = "twig_template", nil, false
		return t
	}
	if method == "render" && receiver.binding == "twig_template" {
		// Render variables are data under the environment's autoescape
		// setting, which is not established here.
		out := phpCombine(phpTransfer(receiver, m.evidence("template_render", n)), phpProtect(sliceFrom(values, 0), "unknown"))
		out.binding = ""
		return out
	}
	f.namedCall(n, receiver, nodes, values)
	if v, ok := f.outsideCall(n, receiver, method, values); ok {
		return v
	}
	// Method of a tracked object: its class, used traits and in-repository
	// parents (D-9).
	if receiver.classDecl != nil {
		self := receiver
		if v, ok := f.classMethodCall(n, receiver.classDecl, method, &self, values); ok {
			return v
		}
	}
	// mysqli procedural-style object kept in a global (DVWA stores the
	// connection in $GLOBALS["___mysqli_ston"]) resolves member queries too.
	if len(values) > 0 {
		v := sliceFrom(values, 0)
		v.unread = true
		if len(v.deps) > 0 {
			v = phpTransfer(phpProtect(v, "unknown"), m.evidence("call_argument_dependency", n))
			v.gaps = append(v.gaps, f.gap("php_call_unresolved", "unmodeled method effect: "+method, n))
			v.chosenByName = phpChosenByName(m, append(phpWords(method), phpObjectWords(m, obj)...), nodes, values)
			return v
		}
		return v
	}
	return phpValue{}
}

// phpChosenByName reports a call that was not read whose name says that it makes a route, a
// URL or an action, whose first argument is a fixed text and whose outside values come in
// only after it: route('posts.show', $post), URL::route('a', ['id' => $id]),
// $urls->generate('a', $params). The fixed name chooses the result; the values fill its path.
// Any other call can return a later argument: session('url.intended', $u) and
// Cache::get('k', $u) give $u when nothing is stored.
func phpChosenByName(m *phpModule, words []string, nodes []*sitter.Node, values []phpValue) bool {
	if len(nodes) < 2 || len(values) < len(nodes) || len(values[0].deps) > 0 || !phpHas(words, "route", "routes", "router", "routing", "url", "urls", "action", "actions") {
		return false
	}
	_, fixed := phpStringLiteral(m, nodes[0])
	return fixed
}

// staticCall resolves ClassName::method() through the class method table.
func (f *phpFlow) staticCall(n *sitter.Node, nodes []*sitter.Node, values []phpValue) phpValue {
	m := f.module
	fn := phpField(n, "name")
	if fn == nil {
		return sliceFrom(values, 0)
	}
	method := phpText(m, fn)
	scope := phpField(n, "scope")
	clsName := phpText(m, scope)
	if v, ok := f.symfonyProcessStatic(n, clsName, scope, method, nodes, values); ok {
		return v
	}
	idx := f.set.classIndex()
	var decl *phpClassDecl
	relative := false
	switch strings.ToLower(clsName) {
	case "self", "static":
		decl, relative = f.class, true
	case "parent":
		relative = true
		if f.class != nil {
			decl, _ = idx.parentOf(f.class)
		}
	default:
		if scope != nil {
			decl, _ = idx.resolve(m, clsName, scope.StartByte())
		}
	}
	if decl != nil {
		var object *phpValue
		if this, ok := f.env["this"]; ok && relative {
			self := this
			object = &self
		}
		if v, ok := f.classMethodCall(n, decl, method, object, values); ok {
			return v
		}
	}
	if decl == nil {
		f.namedCall(n, phpValue{}, nodes, values)
	}
	if f.general && decl == nil && (phpRequestName(method) || phpRequestName(clsName[strings.LastIndex(clsName, `\`)+1:])) {
		return f.outsideRequest(n, phpConstantKey(values))
	}
	v := sliceFrom(values, 0)
	v.unread = true
	if decl == nil && len(v.deps) > 0 {
		v.chosenByName = phpChosenByName(m, append(phpWords(method), phpWords(clsName)...), nodes, values)
	}
	return v
}

func findClassMethod(m *phpModule, class *sitter.Node, name string) *sitter.Node {
	if class == nil {
		return nil
	}
	body := phpField(class, "body")
	if body == nil {
		return nil
	}
	for i := uint(0); i < body.NamedChildCount(); i++ {
		c := body.NamedChild(i)
		if c.Kind() == "method_declaration" && phpText(m, phpField(c, "name")) == name {
			return c
		}
	}
	return nil
}

func (f *phpFlow) classOf(varName string) *sitter.Node {
	if varName == "" {
		return nil
	}
	// Track classes by object creation: a `new C` assignment binds the class.
	if v, ok := f.env[varName]; ok && v.binding == "php_class" && len(v.evidence) > 0 {
		return f.module.classes[v.class]
	}
	return nil
}

// objectCreation binds `new mysqli(...)`, `new PDO(...)`, `new SQLite3(...)`
// and plain classes.
func (f *phpFlow) objectCreation(n *sitter.Node) phpValue {
	m := f.module
	if anonymous := phpAnonymousClass(n); anonymous != nil {
		return f.instantiate(n, f.set.classIndex().anonymousClass(m, anonymous))
	}
	// The class name may carry no field; fall back to the leading name child.
	clsNode := phpField(n, "class")
	if clsNode == nil {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() == "name" || f.symfony != nil && (c.Kind() == "qualified_name" || c.Kind() == "relative_name") {
				clsNode = c
				break
			}
		}
	}
	cls := phpText(m, clsNode)
	if v, ok := f.reflectionObject(n); ok {
		return v
	}
	if v, ok := f.symfonyOperationObject(n, clsNode, cls); ok {
		return v
	}
	if v, ok := f.symfonyRedirectCreation(n, clsNode, cls); ok {
		return v
	}
	if v, ok := f.symfonyObjectCreation(n, clsNode, cls); ok {
		return v
	}
	if v, ok := f.mailCreation(n, clsNode, cls); ok {
		return v
	}
	cls = strings.TrimPrefix(cls, "\\")
	switch cls {
	case "mysqli":
		return phpValue{binding: "db_connection", driver: "mysqli", evidence: []analysis.Evidence{m.evidence("sink_binding", n)}}
	case "PDO":
		return phpValue{binding: "db_connection", driver: "pdo", evidence: []analysis.Evidence{m.evidence("sink_binding", n)}}
	case "SQLite3":
		return phpValue{binding: "db_connection", driver: "sqlite3", evidence: []analysis.Evidence{m.evidence("sink_binding", n)}}
	case "mysqli_stmt":
		return phpValue{binding: "db_statement", driver: "mysqli", evidence: []analysis.Evidence{m.evidence("sink_binding", n)}}
	}
	if v, ok, reason := f.newObject(n, clsNode, cls); ok {
		f.doctrineTrackObject(v, n)
		return v
	} else if reason != "" && strings.Contains(reason, "more than once") {
		f.evalChildren(n)
		return phpValue{unknown: true, evidence: []analysis.Evidence{m.evidence("object_creation", n)}, gaps: []analysis.Gap{f.classGap("class "+cls+" is not resolved: "+reason, n)}}
	}
	var nodes []*sitter.Node
	var values []phpValue
	for _, arg := range phpArguments(m, firstChildOfKind(n, "arguments")) {
		nodes, values = append(nodes, arg.value), append(values, f.eval(arg.value))
	}
	// An out-of-repository class keeps its qualified name so verified
	// library contracts can match it.
	external := ""
	if name := phpClassNode(n); name != nil {
		external = f.set.classIndex().qualify(m, phpText(m, name), name.StartByte())
	}
	f.namedCreation(n, external, nodes, values)
	return phpValue{unknown: true, class: external, evidence: []analysis.Evidence{m.evidence("object_creation", n)}}
}
