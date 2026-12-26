package langpy

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

const (
	// generalFramework is the framework of an entry that no framework reader knows.
	generalFramework = "unknown"
	// anyMethod is the method of a route whose code does not limit the method.
	anyMethod = "ALL"
	// generalContainer marks a value that comes from outside in a way that was not read.
	generalContainer = "value"
	// ownerBinding marks self and cls in a method that is read without its framework.
	ownerBinding = "method_owner"
)

// generalEntries adds what no reader of a framework has found: routes that are known by
// their shape (general_routes.go), then functions that the project does not call
// (function_roots.go). Both work without the name of a framework, so a record says that
// the code around the handler was not read, and it is never Protected.
func (s *pythonSet) generalEntries(out *analysis.AnalysisReport, known []pythonRoute, entry string) *generalReader {
	g := s.generalRoutes(out, known, entry)
	s.noteEntries(g.routes)
	for _, r := range g.routes {
		s.analyzeEntry(out, r)
	}
	if s.values != nil {
		// The files of tests in which the report has an entry are known here, before the
		// walk of the uses: the routes above have their records, and neither a route of
		// g.unread (generalRoutes reads no file of tests) nor a function entry
		// (dangerousFunctions) lies in a file of tests. entriesAfterWalk checks that.
		s.values.scope = parse.ScopeOfReport(out, entry)
	}
	used := s.functionRoots(out, g.classes, append(slices.Clone(known), g.routes...), entry)
	for _, r := range g.unread {
		if !used[r.route.ID] {
			r.registerUnread(out)
		}
	}
	return g
}

// registerUnread adds the entry of a route whose handler is not read.
func (r pythonRoute) registerUnread(out *analysis.AnalysisReport) {
	registration := r.site.evidence("entry_registration", r.decorator)
	e := parse.HTTPEntry(r.route, registration, generalInstance(r.site))
	e.Gaps = r.gaps
	parse.RegisterInvocation(out, e, nil, "decorator_registration", nil, r.gaps)
}

// handlerName is the name of the handler of a route that is known by its form, as the
// question about who calls it shows it: show, or PingView.get for a method. A lambda has
// none.
func handlerName(d pythonDefinition) string {
	if d.node.Kind() != "function_definition" {
		return ""
	}
	name := functionName(d)
	for p := d.node.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "class_definition":
			return functionName(pythonDefinition{d.module, p}) + "." + name
		case "function_definition", "lambda":
			return name
		}
	}
	return name
}

// nameHandler gives the callable of the last dispatch binding its name.
func nameHandler(out *analysis.AnalysisReport, name string) {
	if name == "" || len(out.DispatchBindings) == 0 {
		return
	}
	id := out.DispatchBindings[len(out.DispatchBindings)-1].CallableID
	for i := range out.Callables {
		if c := &out.Callables[i]; c.ID == id && c.Name == "" {
			c.Name = name
		}
	}
}

func generalInstance(m *pythonModule) string {
	return m.file + ":" + m.hash + ":" + generalFramework
}

// general reports an entry that is read without its framework.
func (f *pythonFlow) general() bool { return f.route.route.Framework == generalFramework }

// generalInput is a parameter of such an entry: it can hold data from outside.
func (f *pythonFlow) generalInput(p *sitter.Node, key string) pythonValue {
	f.invocation.Inputs = append(f.invocation.Inputs, parse.HTTPInput("http."+generalContainer, key, f.module.evidence("input_binding", p)))
	return f.source(p, generalContainer, key)
}

// textMethods are the methods of str that change its content. After one of them a value
// is no longer what came in, and the general rule below does not hold.
var textMethods = map[string]bool{"replace": true, "translate": true, "removeprefix": true, "removesuffix": true, "lstrip": true, "rstrip": true,
	"strip": true, "split": true, "rsplit": true, "partition": true, "rpartition": true, "format": true, "join": true, "lower": true, "upper": true}

// generalRequestCall reads req.get_param('d'), await req.json() and self.get_argument('d'):
// what a method of a parameter returns can be data from outside, whatever its name is.
// The same holds for a method that a class gets from a package, and for the request of a
// known framework: the names above are only those that say more than "from outside".
func (f *pythonFlow) generalRequestCall(n *sitter.Node, receiver pythonValue, object *sitter.Node, method string, nodes []*sitter.Node, values []pythonValue) (pythonValue, bool) {
	if object == nil || textMethods[method] || f.route.route.Framework == "wsgi" {
		return pythonValue{}, false
	}
	key := ""
	if len(nodes) > 0 {
		key, _ = pyLiteral(f.module, nodes[0])
	}
	var v pythonValue
	switch {
	case receiver.binding == ownerBinding:
		if f.route.owner.names[method] || !f.route.owner.outside {
			return pythonValue{}, false
		}
		v = f.source(n, generalContainer, key)
	case receiver.binding == "flask_request" || f.qualified(pyText(f.module, object)) == "flask.request":
		if method == "get_json" {
			return pythonValue{}, false // frameworkCall knows it
		}
		v = f.source(n, generalContainer, key)
	case len(receiver.deps) > 0 && !receiver.built && !slices.ContainsFunc(receiver.deps, func(d pythonDep) bool { return d.container != generalContainer || d.protection != "raw" }):
		v = f.projectValue(receiver, key, n)
	default:
		return pythonValue{}, false
	}
	for i, fallback := range values { // req.get('d', other)
		if i > 0 {
			v = pyCombine(v, fallback)
		}
	}
	return v, true
}

// packageRequest gives the object request of any package the name that the readers of
// request values know, as "from some_package import request" in an unknown framework.
func packageRequest(q string) string {
	before, after, found := strings.Cut(q+".", ".request.")
	if root := strings.Split(before, ".")[0]; !found || languageModules[root] || clientModules[root] {
		return q
	}
	return strings.TrimSuffix("flask.request."+after, ".")
}

// ownerField reads self.name. A name that the classes of the project do not define comes
// from a package, as self.request does in a view.
// So does one that the constructor takes from a parameter; see constructor_fields.go.
func (f *pythonFlow) ownerField(n *sitter.Node, key string) pythonValue {
	if field, ok := f.route.fields[key]; ok {
		v := f.source(n, generalContainer, key)
		for _, e := range field {
			v = pyTransfer(v, e)
		}
		return v
	}
	if f.route.owner != nil && f.route.owner.outside && !f.route.owner.names[key] {
		return f.source(n, generalContainer, key)
	}
	return pythonValue{}
}

// ownArguments are the arguments of self.method(...). A general entry passes self on, so
// that the method can call the next one.
func (f *pythonFlow) ownArguments(self pythonValue, callable *pythonBoundCallable, values []pythonValue) []pythonValue {
	if self.binding != ownerBinding {
		return append([]pythonValue{{}}, values...)
	}
	if slices.Contains(decoratorNames(callable.module, callable.fn), "staticmethod") {
		return values
	}
	return append([]pythonValue{self}, values...)
}

// pythonOwner is the class of a method as the project shows it.
type pythonOwner struct {
	classes []pythonDefinition
	// outside: the class also gets methods and fields from a package.
	outside bool
	// names are the methods and fields that the classes of the project define.
	names   map[string]bool
	methods map[string]*pythonBoundCallable
	// doubt: an import * can put another class in the place of a base class that was read.
	doubt *analysis.Gap
}

// pythonDefinition is a function, a lambda or a class with the module it stands in.
type pythonDefinition struct {
	module *pythonModule
	node   *sitter.Node
}

func (d pythonDefinition) key() string {
	return d.module.file + ":" + parse.Itoa(int(d.node.StartByte()))
}

// plainBases add no value to a class.
var plainBases = map[string]bool{"abc": true, "typing": true, "enum": true, "dataclasses": true}

// owner reads a class with its base classes in the project, the class itself first.
func (s *pythonSet) owner(class pythonDefinition) *pythonOwner {
	o := &pythonOwner{names: map[string]bool{}, methods: map[string]*pythonBoundCallable{}}
	seen := map[string]bool{}
	var read func(pythonDefinition)
	read = func(c pythonDefinition) {
		if seen[c.key()] || len(seen) > 32 {
			return
		}
		seen[c.key()] = true
		o.classes = append(o.classes, c)
		for _, fn := range classFunctions(c.node) {
			name := pyText(c.module, fn.ChildByFieldName("name"))
			o.names[name] = true
			if o.methods[name] == nil {
				o.methods[name] = &pythonBoundCallable{module: c.module, fn: fn}
			}
		}
		pyWalk(pyBody(c.node), func(n *sitter.Node) {
			if n.Kind() != "assignment" {
				return
			}
			left := n.ChildByFieldName("left")
			if left.Kind() == "identifier" && n.Parent().Parent() != nil && n.Parent().Parent().Id() == pyBody(c.node).Id() {
				o.names[pyText(c.module, left)] = true
			}
			pyWalk(left, func(t *sitter.Node) {
				if t.Kind() == "attribute" && pyText(c.module, t.ChildByFieldName("object")) == "self" {
					o.names[pyText(c.module, t.ChildByFieldName("attribute"))] = true
				}
			})
		})
		bases := c.node.ChildByFieldName("superclasses")
		for i := uint(0); bases != nil && i < bases.NamedChildCount(); i++ {
			b := bases.NamedChild(i)
			if b.Kind() == "keyword_argument" || b.Kind() == "comment" || pyText(c.module, b) == "object" {
				continue
			}
			if d, ok := s.definition(c.module, b); ok && d.node.Kind() == "class_definition" {
				name := pyText(c.module, b)
				target, key := s.resolve(c.module, name, 0)
				if o.doubt == nil && target != nil && s.starReplaces(pythonPlace{target, key}, pythonPlace{c.module, name}) {
					gap := importGap(name, parse.Span(c.module.file, b))
					o.doubt = &gap
				}
				read(d)
			} else if !plainBases[strings.Split(s.qualified(c.module, pyText(c.module, b)), ".")[0]] {
				o.outside = true
			}
		}
	}
	read(class)
	return o
}

// classFunctions returns the methods that a class defines.
func classFunctions(class *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	body := pyBody(class)
	for i := uint(0); body != nil && i < body.NamedChildCount(); i++ {
		d := body.NamedChild(i)
		if d.Kind() == "decorated_definition" {
			d = d.ChildByFieldName("definition")
		}
		if d != nil && d.Kind() == "function_definition" {
			out = append(out, d)
		}
	}
	return out
}

// decorators returns the expressions that mark a function or class.
func decorators(fn *sitter.Node) []*sitter.Node {
	var out []*sitter.Node
	if p := fn.Parent(); p != nil && p.Kind() == "decorated_definition" {
		for i := uint(0); i < p.NamedChildCount(); i++ {
			if d := p.NamedChild(i); d.Kind() == "decorator" && d.NamedChildCount() > 0 {
				out = append(out, d.NamedChild(0))
			}
		}
	}
	return out
}

func decoratorNames(m *pythonModule, fn *sitter.Node) []string {
	var out []string
	for _, d := range decorators(fn) {
		if d.Kind() == "call" {
			d = d.ChildByFieldName("function")
		}
		out = append(out, pyText(m, d))
	}
	return out
}

// testCode reports a file of tests. What it registers or calls says nothing about the
// application.
func testCode(file string) bool {
	return testHarnessFile(file) || strings.HasSuffix("/"+file, "/tests.py") || strings.HasSuffix("/"+file, "/conftest.py")
}
