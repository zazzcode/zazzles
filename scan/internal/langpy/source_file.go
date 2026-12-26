package langpy

import (
	"fmt"
	"slices"
	"sync"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file holds the Python answers for the source of a SQL text record: what
// parse.SourceFile asks about a file, and which statements are an entry and its route.

// noteEntries adds the statements of the handlers of routes to s.entries: the
// function with its decorators. One in a function counts only when that function is opened
// (parse.SourceFile.slice). A call that registers a route is not noted: by its shape
// app.add_url_rule('/x', view) is no other than app.before('/x', check).
func (s *pythonSet) noteEntries(routes []pythonRoute) {
	read := map[string]bool{} // the registrations that are a route
	for _, r := range routes {
		if d := r.decorator; d != nil {
			if d.Kind() == "decorator" && d.NamedChildCount() > 0 {
				d = d.NamedChild(0)
			}
			read[fmt.Sprintf("%s:%d", r.registeredIn().file, d.StartByte())] = true
		}
	}
	for _, r := range routes {
		if r.module == nil || r.fn == nil {
			continue
		}
		at, route := r.fn, r.literalRoute()
		if p := at.Parent(); p != nil && p.Kind() == "decorated_definition" {
			at = p
			// Another mark of the same object, such as @app.before_request beside
			// @app.get('/x'), is a further way to run the function.
			for _, d := range decorators(r.fn) {
				if object := pyDecoratorObject(r.module, d); object != "" && !read[fmt.Sprintf("%s:%d", r.module.file, d.StartByte())] &&
					slices.ContainsFunc(decorators(r.fn), func(o *sitter.Node) bool {
						return read[fmt.Sprintf("%s:%d", r.module.file, o.StartByte())] && pyDecoratorObject(r.module, o) == object
					}) {
					route = parse.EntryRoute{}
				}
			}
		}
		s.entries[r.module.file] = append(s.entries[r.module.file], parse.EntryStatement{From: int(at.StartByte()), To: int(at.EndByte()), EntryRoute: route})
	}
}

// pyDecoratorObject returns app of @app.get('/x') and @app.before_request.
func pyDecoratorObject(m *pythonModule, d *sitter.Node) string {
	if d != nil && d.Kind() == "call" {
		d = d.ChildByFieldName("function")
	}
	if d == nil || d.Kind() != "attribute" {
		return ""
	}
	return pyText(m, d.ChildByFieldName("object"))
}

// literalRoute returns the route for parse.EntryRoute. The readers take a path only
// from literal text.
func (r pythonRoute) literalRoute() parse.EntryRoute {
	if r.function != nil {
		return parse.EntryRoute{}
	}
	route := parse.EntryRoute{Method: r.route.Method, Path: r.route.PathPattern}
	if slices.ContainsFunc(r.gaps, func(g analysis.Gap) bool { return g.Kind == "route_mount_unresolved" }) {
		m := r.registeredIn()
		if route.Router = pyDecoratorObject(m, r.decorator); route.Router == "" {
			route.Path = ""
		}
		route.Router = m.file + ":" + route.Router
	}
	return route
}

// sourceFile gives parse.AttachSQLTextSource the Python answers: which node is the
// name of a value, which places only read a name, and which binding in a
// function writes a name of the file (global, nonlocal).
func (m *pythonModule) sourceFile() parse.SourceFile {
	cache := m.source
	if cache == nil {
		cache = &pySourceCache{} // a module made without one, as in a test
	}
	cache.once.Do(func() {
		var mu sync.Mutex
		outer := map[uint]bool{} // by the place of a binding
		cache.file = parse.SourceFile{Root: m.tree.RootNode(), Src: m.src, Hash: m.hash, Bindings: pyLine{f: &pythonFlow{module: m}}.bindings(),
			Comments: parse.SourceComments(m.tree.RootNode(), m.src, true),
			// A type in quotes, item: 'Item', reads its names.
			Name: func(n *sitter.Node, parent, field string) bool {
				kind := n.Kind()
				return kind == "identifier" && !(parent == "attribute" && field == "attribute") && !(parent == "keyword_argument" && field == "name") ||
					kind == "string_content" && n.Parent().Parent().Kind() == "type"
			},
			Reads: func(x parse.Binding) bool {
				parent := x.Parent.Kind()
				return parent == "decorator" || parent == "dictionary_splat" || parent == "await" || pyMember(x)
			},
			WritesOuter: func(name string, x parse.Binding) bool {
				mu.Lock()
				defer mu.Unlock()
				if known, ok := outer[x.At]; ok {
					return known
				}
				for n := x.Parent; n != nil; n = n.Parent() {
					if n.Kind() == "function_definition" {
						outer[x.At] = pyDeclaresOuter(m, n, name)
						return outer[x.At]
					}
				}
				outer[x.At] = false
				return false
			},
			Defines:   pyOnlyDefines,
			Functions: pyBindingForms.Functions,
			Block:     "block",
		}.Indexed()
	})
	return cache.file
}

// pyMember reports a binding in the body of a class, outside its methods. It names a
// member of the class and nothing of the file.
func pyMember(x parse.Binding) bool {
	n := x.Parent
	if n.Kind() == "function_definition" || n.Kind() == "class_definition" {
		n = n.Parent() // the name of the definition is a name of what is around it
	}
	for n != nil && n.Kind() != "function_definition" && n.Kind() != "class_definition" {
		n = n.Parent()
	}
	return n != nil && n.Kind() == "class_definition"
}

// pyOnlyDefines reports a top-level statement that only gives something a name. A
// decorated definition is none: a decorator can do more.
func pyOnlyDefines(n *sitter.Node) bool {
	switch n.Kind() {
	case "import_statement", "future_import_statement", "function_definition", "class_definition":
		return !pyRuns(n)
	case "import_from_statement":
		return n.NamedChildCount() == 0 || n.NamedChild(n.NamedChildCount()-1).Kind() != "wildcard_import"
	case "expression_statement":
		return n.NamedChildCount() == 1 && n.NamedChild(0).Kind() == "assignment" && !pyRuns(n)
	}
	return false
}

// pyRuns reports code that does more than make a value when the file is loaded: a
// call, or a write to a member of an object. The body of a function does not run, and a
// value in the body of a class is taken for a definition: id = Column(Integer).
func pyRuns(n *sitter.Node) bool {
	switch n.Kind() {
	case "call":
		return true
	case "lambda", "function_definition", "decorated_definition":
		return false
	case "assignment", "augmented_assignment":
		if body := n.Parent().Parent(); body.Kind() == "block" && body.Parent().Kind() == "class_definition" {
			return false
		}
		if n.ChildByFieldName("left").Kind() != "identifier" {
			return true
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if pyRuns(n.NamedChild(i)) {
			return true
		}
	}
	return false
}

// pySourceCache holds the parse.SourceFile of a module. The module points to
// it, so a copy of the module shares it.
type pySourceCache struct {
	once sync.Once
	file parse.SourceFile
}

// pyDeclaresOuter reports a global or nonlocal statement for a name in a function.
func pyDeclaresOuter(m *pythonModule, n *sitter.Node, name string) bool {
	if k := n.Kind(); k == "global_statement" || k == "nonlocal_statement" {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if pyText(m, n.NamedChild(i)) == name {
				return true
			}
		}
		return false
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if pyDeclaresOuter(m, n.NamedChild(i), name) {
			return true
		}
	}
	return false
}
