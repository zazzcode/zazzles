package langphp

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// phpFunction is a function, method or closure of the project. class is the class whose
// object is $this in it, nil outside a class.
type phpFunction struct {
	module *phpModule
	fn     *sitter.Node
	class  *phpClassDecl
}

func phpFunctionPlace(m *phpModule, fn *sitter.Node) string {
	return fmt.Sprintf("%s:%d", m.file, fn.StartByte())
}

func (h phpFunction) key() string { return phpFunctionPlace(h.module, h.fn) }

// name is empty for a closure.
func (h phpFunction) name() string {
	name := phpText(h.module, phpField(h.fn, "name"))
	if name != "" && h.class != nil && h.fn.Kind() == "method_declaration" {
		return h.class.fqn + "::" + name
	}
	return name
}

func phpIsFunction(n *sitter.Node) bool {
	switch n.Kind() {
	case "function_definition", "method_declaration":
		return true
	}
	return phpIsClosure(n)
}

func phpIsClosure(n *sitter.Node) bool {
	return n != nil && (n.Kind() == "anonymous_function" || n.Kind() == "arrow_function")
}

// phpInvokeMethods are the methods that run when an object stands where a function is
// expected: the one of the language, and the two of the PSR-15 standard.
var phpInvokeMethods = func() []string {
	names := analysispacks.PHPInvocationMethods.Names()
	slices.SortFunc(names, func(a, b string) int {
		first, _ := analysispacks.PHPInvocationMethods.Get(a)
		second, _ := analysispacks.PHPInvocationMethods.Get(b)
		return cmp.Compare(first, second)
	})
	return names
}()

// classAt returns the class around a node.
func (s *phpSet) classAt(m *phpModule, n *sitter.Node) *phpClassDecl {
	idx := s.classIndex()
	for p := n; p != nil; p = p.Parent() {
		switch p.Kind() {
		case "anonymous_class":
			return idx.anonymousClass(m, p)
		case "class_declaration", "trait_declaration", "enum_declaration", "interface_declaration":
			name := idx.qualify(m, `namespace\`+phpText(m, phpField(p, "name")), p.StartByte())
			for _, d := range idx.byName[strings.ToLower(name)] {
				if d.module == m && d.node.StartByte() == p.StartByte() {
					return d
				}
			}
			return nil
		}
	}
	return nil
}

// classNamed resolves a class name in code. A name in a text has no namespace around it,
// so there a short name also means the only class of the project that ends with it.
func (s *phpSet) classNamed(m *phpModule, name string, at *sitter.Node, text bool) *phpClassDecl {
	idx := s.classIndex()
	switch strings.ToLower(name) {
	case "self", "static":
		return s.classAt(m, at)
	case "parent":
		if d := s.classAt(m, at); d != nil {
			p, _ := idx.parentOf(d)
			return p
		}
		return nil
	}
	if !text {
		d, _ := idx.resolve(m, name, at.StartByte())
		return d
	}
	name = strings.ToLower(strings.Trim(strings.ReplaceAll(name, "/", `\`), `\`))
	if decls := idx.byName[name]; len(decls) == 1 {
		return decls[0]
	}
	if s.shortNames == nil {
		s.shortNames = map[string][]*phpClassDecl{}
		for fqn, decls := range idx.byName {
			short := fqn[strings.LastIndex(fqn, `\`)+1:]
			s.shortNames[short] = append(s.shortNames[short], decls...)
		}
	}
	var found *phpClassDecl
	for _, d := range s.shortNames[name[strings.LastIndex(name, `\`)+1:]] {
		if strings.HasSuffix(strings.ToLower(d.fqn), `\`+name) {
			if found != nil {
				return nil
			}
			found = d
		}
	}
	return found
}

// typeClass returns the class of the project that a declared type names.
func (s *phpSet) typeClass(m *phpModule, typ *sitter.Node) *phpClassDecl {
	text := strings.TrimPrefix(phpText(m, typ), "?")
	if typ == nil || text == "" || strings.ContainsAny(text, "|&") {
		return nil
	}
	return s.classNamed(m, text, typ, false)
}

// classOf returns the class of the project that an expression gives an object of, as far
// as the code around it says it: new A, $this, a type, or one assignment.
func (s *phpSet) classOf(m *phpModule, n *sitter.Node, depth int) *phpClassDecl {
	if n == nil || depth > 4 {
		return nil
	}
	switch n.Kind() {
	case "parenthesized_expression":
		return s.classOf(m, n.NamedChild(0), depth+1)
	case "object_creation_expression":
		if a := phpAnonymousClass(n); a != nil {
			return s.classIndex().anonymousClass(m, a)
		}
		if c := n.NamedChild(0); c != nil && (c.Kind() == "name" || c.Kind() == "qualified_name") {
			return s.classNamed(m, phpText(m, c), c, false)
		}
	case "variable_name":
		if phpText(m, n) == "$this" {
			return s.classAt(m, n)
		}
		scope := phpVariableScope(n)
		for _, p := range phpParameters(scope) {
			if phpVarName(m, phpField(p, "name")) == phpVarName(m, n) {
				return s.typeClass(m, phpField(p, "type"))
			}
		}
		if value := s.soleValue(m, n); value != nil {
			return s.classOf(m, value, depth+1)
		}
		if scope.Kind() == "arrow_function" && scope.Parent() != nil {
			outer := phpVariableScope(scope)
			for _, p := range phpParameters(outer) {
				if phpVarName(m, phpField(p, "name")) == phpVarName(m, n) {
					return s.typeClass(m, phpField(p, "type"))
				}
			}
		}
	case "member_access_expression":
		owner, name := s.classOf(m, phpField(n, "object"), depth+1), phpText(m, phpField(n, "name"))
		for i := 0; owner != nil && i <= phpClassDepth; i++ {
			if typ := phpPropertyType(owner, name); typ != nil {
				return s.typeClass(owner.module, typ)
			}
			owner, _ = s.classIndex().parentOf(owner)
		}
	}
	return nil
}

// phpPropertyType returns the declared type of a property, also of one that the
// constructor declares.
func phpPropertyType(d *phpClassDecl, name string) *sitter.Node {
	if p := symfonyProperties(d)[name]; p != nil {
		return phpField(p, "type")
	}
	if ctor := phpOwnMethod(d, "__construct"); ctor != nil {
		for _, p := range phpParameters(ctor) {
			if p.Kind() == "property_promotion_parameter" && phpVarName(d.module, phpField(p, "name")) == name {
				return phpField(p, "type")
			}
		}
	}
	return nil
}

func phpParameters(fn *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	params := phpField(fn, "parameters")
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		if p := params.NamedChild(i); strings.HasSuffix(p.Kind(), "_parameter") {
			out = append(out, p)
		}
	}
	return out
}

// soleValue returns the value of a variable that its scope assigns exactly once. The
// readers of routes and functions ask it for many variables, so each scope is read once.
func (s *phpSet) soleValue(m *phpModule, n *sitter.Node) *sitter.Node {
	scope := phpVariableScope(n)
	if s.sole == nil {
		s.sole = map[phpNodeKey]map[string]*sitter.Node{}
	}
	key := phpNodeKey{m, scope.Id()}
	values, ok := s.sole[key]
	if !ok {
		values = phpSoleValues(m, scope)
		s.sole[key] = values
	}
	return values[phpText(m, n)]
}

// phpSoleValues returns the variables of a scope that one plain assignment sets, with
// their value. A function inside the scope has a scope of its own.
func phpSoleValues(m *phpModule, scope *sitter.Node) map[string]*sitter.Node {
	values, count := map[string]*sitter.Node{}, map[string]int{}
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		switch n.Kind() {
		case "function_definition", "method_declaration", "anonymous_function", "arrow_function":
			if n.Id() != scope.Id() {
				return
			}
		case "assignment_expression", "augmented_assignment_expression":
			if l := phpField(n, "left"); l != nil && l.Kind() == "variable_name" {
				name := phpText(m, l)
				if count[name]++; n.Kind() == "assignment_expression" {
					values[name] = phpField(n, "right")
				}
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c != nil {
				walk(c)
			}
		}
	}
	walk(scope)
	for name, c := range count {
		if c != 1 {
			delete(values, name)
		}
	}
	return values
}

// phpNodeKey is a node of a module.
type phpNodeKey struct {
	module *phpModule
	id     uintptr
}

// classConstant returns the value of a constant of a class, read once for each class.
func (s *phpSet) classConstant(d *phpClassDecl, name string) *sitter.Node {
	if s.constantsOf == nil {
		s.constantsOf = map[*phpClassDecl]map[string]*sitter.Node{}
	}
	values, ok := s.constantsOf[d]
	if !ok {
		values = map[string]*sitter.Node{}
		phpWalk(phpField(d.node, "body"), func(c *sitter.Node) {
			if c.Kind() == "const_element" {
				values[phpText(d.module, c.NamedChild(0))] = c.NamedChild(1)
			}
		})
		s.constantsOf[d] = values
	}
	return values[name]
}

// textOf reads an expression that is one fixed text: a literal, a constant, A::class, and
// what "." makes of them.
func (s *phpSet) textOf(m *phpModule, n *sitter.Node, depth int) (string, bool) {
	if n == nil || depth > 6 {
		return "", false
	}
	switch n.Kind() {
	case "string", "encapsed_string":
		return phpStringLiteral(m, n)
	case "parenthesized_expression":
		return s.textOf(m, n.NamedChild(0), depth+1)
	case "name":
		return s.constant(m, phpText(m, n))
	case "variable_name":
		return s.textOf(m, s.soleValue(m, n), depth+1)
	case "binary_expression":
		a, ok := s.textOf(m, phpField(n, "left"), depth+1)
		b, also := s.textOf(m, phpField(n, "right"), depth+1)
		return a + b, ok && also && phpOperator(m, n) == "."
	case "class_constant_access_expression":
		scope, name := n.NamedChild(0), phpText(m, n.NamedChild(1))
		if name == "class" {
			if scope.Kind() == "name" && (strings.EqualFold(phpText(m, scope), "self") || strings.EqualFold(phpText(m, scope), "static")) {
				d := s.classAt(m, n)
				if d == nil {
					return "", false
				}
				return d.fqn, true
			}
			return s.classIndex().qualify(m, phpText(m, scope), n.StartByte()), true
		}
		if d := s.classNamed(m, phpText(m, scope), scope, false); d != nil {
			return s.textOf(d.module, s.classConstant(d, name), depth+1)
		}
	}
	return "", false
}

// functionOf returns the function of the project that an expression stands for where a
// function is expected: a closure, [A::class, 'm'], [$this, 'm'], 'A@m', 'A::m', 'A:m',
// A::class, new A, m(...) and the name of a function.
func (s *phpSet) functionOf(m *phpModule, n *sitter.Node, depth int) *phpFunction {
	if n == nil || depth > 4 {
		return nil
	}
	switch n.Kind() {
	case "anonymous_function", "arrow_function":
		return &phpFunction{m, n, s.classAt(m, n)}
	case "parenthesized_expression":
		return s.functionOf(m, n.NamedChild(0), depth+1)
	case "variable_name":
		return s.functionOf(m, s.soleValue(m, n), depth+1)
	case "array_creation_expression":
		parts := phpElements(n)
		if len(parts) != 2 || parts[0].key != nil || parts[1].key != nil {
			return nil
		}
		method, ok := s.textOf(m, parts[1].value, 0)
		if !ok {
			return nil
		}
		d := s.classOf(m, parts[0].value, 0)
		if name, named := s.textOf(m, parts[0].value, 0); d == nil && named {
			d = s.classNamed(m, name, n, true)
		}
		return s.methodOf(d, method)
	case "object_creation_expression":
		return s.invoked(s.classOf(m, n, 0))
	case "function_call_expression", "member_call_expression", "scoped_call_expression":
		if phpCallablePlaceholder(n) {
			return s.calledFunctionAt(m, n, depth+1)
		}
		// Closure::fromCallable([$this, 'm']) and other code around a function.
		for _, a := range phpArgs(n) {
			if a.Kind() == "array_creation_expression" || phpIsClosure(a) {
				if h := s.functionOf(m, a, depth+1); h != nil {
					return h
				}
			}
		}
		return nil
	}
	text, ok := s.textOf(m, n, 0)
	if !ok || text == "" || strings.ContainsAny(text, " \t\n()$") {
		return nil
	}
	class, method := phpCallableText(text)
	if method != "" {
		return s.methodOf(s.classNamed(m, class, n, true), method)
	}
	if target := s.resolveFunction(m, strings.TrimPrefix(text, `\`)); target != nil {
		return &phpFunction{target.module, target.fn, nil}
	}
	return s.invoked(s.classNamed(m, class, n, true))
}

// phpCallableText splits a text that names a method into its class and its method: 'A::m',
// 'A->m', 'A@m' and 'A:m'. A text without such a part is returned whole, with no method.
// It is the one owner of these forms: functionOf and the collection of value uses read
// them here.
func phpCallableText(text string) (class, method string) {
	for _, sep := range []string{"::", "->", "@", ":"} {
		if before, after, found := strings.Cut(text, sep); found {
			return before, strings.Split(after, "/")[0] // CodeIgniter: 'A::m/$1'
		}
	}
	return text, ""
}

func (s *phpSet) methodOf(d *phpClassDecl, name string) *phpFunction {
	if d == nil {
		return nil
	}
	if _, fn, module, _ := s.classIndex().method(d, name); fn != nil {
		return &phpFunction{module, fn, d}
	}
	return nil
}

func (s *phpSet) invoked(d *phpClassDecl) *phpFunction {
	for _, name := range phpInvokeMethods {
		if h := s.methodOf(d, name); h != nil {
			return h
		}
	}
	return nil
}

// phpCallablePlaceholder reports m(...), which makes a closure of m and does not call it.
func phpCallablePlaceholder(n *sitter.Node) bool {
	args := phpField(n, "arguments")
	return args != nil && args.NamedChildCount() == 1 && args.NamedChild(0).Kind() == "variadic_placeholder"
}

// calledFunction returns the function of the project that a call runs. It is nil when the
// code around the call does not say it.
func (s *phpSet) calledFunction(m *phpModule, call *sitter.Node) *phpFunction {
	return s.calledFunctionAt(m, call, 0)
}

// calledFunctionAt keeps the depth of functionOf: in $f = $f(...) each asks the other.
func (s *phpSet) calledFunctionAt(m *phpModule, call *sitter.Node, depth int) *phpFunction {
	name := phpText(m, phpField(call, "name"))
	switch call.Kind() {
	case "function_call_expression":
		callee := phpField(call, "function")
		if callee == nil {
			return nil
		}
		if callee.Kind() == "name" || callee.Kind() == "qualified_name" {
			text := phpText(m, callee)
			if target := s.resolveFunction(m, text[strings.LastIndex(text, `\`)+1:]); target != nil {
				return &phpFunction{target.module, target.fn, nil}
			}
			return nil
		}
		return s.functionOf(m, callee, depth)
	case "scoped_call_expression":
		if scope := phpField(call, "scope"); scope != nil && (scope.Kind() == "name" || scope.Kind() == "qualified_name" || scope.Kind() == "relative_scope") {
			return s.methodOf(s.classNamed(m, phpText(m, scope), scope, false), name)
		}
	case "member_call_expression", "nullsafe_member_call_expression":
		return s.methodOf(s.classOf(m, phpField(call, "object"), 0), name)
	}
	return nil
}

// phpElement is one part of an array or of the arguments of a call.
type phpElement struct {
	key, value *sitter.Node
	name       string // the name of a named argument
}

// phpElements returns the parts of an array.
func phpElements(n *sitter.Node) []phpElement {
	var out []phpElement
	for i := uint(0); i < n.NamedChildCount(); i++ {
		e := n.NamedChild(i)
		if e.Kind() != "array_element_initializer" || e.NamedChildCount() == 0 {
			continue
		}
		part := phpElement{value: e.NamedChild(e.NamedChildCount() - 1)}
		if e.NamedChildCount() > 1 {
			part.key = e.NamedChild(0)
		}
		out = append(out, part)
	}
	return out
}

// phpArguments returns the parts of a list of arguments.
func phpArguments(m *phpModule, args *sitter.Node) []phpElement {
	var out []phpElement
	for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
		if a := args.NamedChild(i); a.Kind() == "argument" && a.NamedChildCount() > 0 {
			out = append(out, phpElement{value: a.NamedChild(a.NamedChildCount() - 1), name: phpText(m, phpField(a, "name"))})
		}
	}
	return out
}

// lineEvidence is the code of at up to the body of a function in it: the line that hands
// a function over, without the function.
func (m *phpModule) lineEvidence(kind string, at *sitter.Node) analysis.Evidence {
	end, inner := at.EndByte(), false
	// Only the code before the first body counts: an array can hold thousands of functions.
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		body := phpField(n, "body")
		if body != nil && (phpIsFunction(n) || strings.HasSuffix(n.Kind(), "_declaration")) && body.StartByte() < end {
			end, inner = body.StartByte(), true
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			if c.StartByte() >= end {
				return
			}
			walk(c)
		}
	}
	walk(at)
	e := m.evidence(kind, at)
	if !inner {
		return e
	}
	start := int(at.StartByte())
	part := parse.TextRange(e, 0, int(end)-start, kind)
	part.Span.StartByte, part.Span.EndByte = start, int(end)
	part.Span.StartLine += e.Span.StartLine - 1
	part.Span.EndLine += e.Span.StartLine - 1
	part.ModelText = parse.ModelSource(m.src, at.StartByte(), end, m.comments)
	return part
}

// phpTestFile reports a file of tests by its folder or its name.
func phpTestFile(file string) bool {
	parts := strings.Split(strings.ToLower(file), "/")
	for _, part := range parts[:len(parts)-1] {
		if part == "test" || part == "tests" || part == "spec" {
			return true
		}
	}
	return strings.HasSuffix(file, "Test.php") || strings.HasSuffix(file, "Cest.php") || strings.HasSuffix(file, ".test.php")
}
