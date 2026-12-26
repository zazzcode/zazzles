// Package langpy is the Python language adapter. It analyzes Python modules
// through bounded value, control and call flow for the supported web
// frameworks, and builds on the language core API exported by internal/parse
// (core_api.go). Its one JS/TS seam is the inline-script bridge
// (langjs.AnalyzeInlineScripts). Run produces the Python report and Routes the
// Python part of the route inventory. Only internal/pipeline calls them.
package langpy

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	sitter "github.com/tree-sitter/go-tree-sitter"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/guidelines"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type pythonImport struct {
	module, name string
	node         *sitter.Node
}
type pythonModule struct {
	scoped                map[string]*scopedBindings // by name; see bindingsIn
	witnessBindingsUnsafe *bool
	client                *bool // importsClient
	commentsReady         bool
	comments              []parse.SourceComment
	file                  string
	src                   []byte
	hash                  string
	tree                  *sitter.Tree
	imports               map[string]pythonImport
	vars, funcs           map[string]*sitter.Node
	// mounts is the lazily built list of possible blueprint/router mount calls;
	// see mountCalls.
	mounts      []*sitter.Node
	mountsReady bool
	// fills is the lazily built index of fillings.
	fills map[string][]string
	// bindings is the lazily built write index; see python_binding_index.go.
	bindings *pythonBindingIndex
	// names is the lazily built index of the names that the file binds; see pyLine.
	names *parse.Bindings
	// source is what parse.AttachSQLTextSource reads of this file, built once.
	source *pySourceCache
	// locals and owners are lazily built; see function_uses.go.
	locals map[uintptr]*localNames
	owners map[uintptr]*pythonOwner
	// clients is lazily built; see clientObjects.
	clients map[string]bool
}
type pythonSet struct {
	// defsIn keeps, while functionUses walks, what a name resolves to in a function
	// (definitionIn). Nil outside that walk.
	defsIn       map[defInKey]defInResult
	acquisition  *analysis.InputRecorder
	witnessPlans map[string]*pythonWitnessPlan
	summaries    map[string]*parse.ClosedCallable
	inputs       map[string]map[analysis.Evidence]pythonInputSource
	root         string
	parser       *sitter.Parser
	modules      map[string]*pythonModule
	// entries holds, by file, the top-level statements that are the handler of a
	// route and nothing more.
	entries       map[string][]parse.EntryStatement
	files         []string
	gaps          []analysis.Gap
	text          *parse.TextSources
	writes        map[string][]pythonWrite
	staticInvalid map[string]bool
	// packageVersions caches the PyYAML pin read from each directory.
	packageVersions map[string]pythonDirVersion
	// tampered caches command-API shadowing and monkey-patch facts.
	tampered map[string]bool
	// dynamicMembers records setattr(module, name, value) registrations.
	dynamicMembers map[string]map[string]*pythonStaticValue
	// completeUses counts the records of the report that no statement still
	// changes; see analyzeEntry.
	completeUses int
	// sensitiveFields is the list of names that counts for the target.
	sensitiveFields *sensitivefields.List
	// followed are the calls that the value flow of an entry has read; see unfollowedCalls.
	followed map[callSite]bool
	// private is read once; see namedElsewhere.
	private *privateText
	// forms holds what the forms of constant_tables.go and templates.go read once.
	forms pyFormFacts
	// pages and pageSetups find the pages of render calls (page_templates.go).
	pages        *parse.PageTemplates
	pageSets     parse.PageSets[pythonValue]
	given        parse.ScopeValues          // what made the objects of page calls
	pageMaps     parse.PageMaps             // what the code does to the dictionaries that pages get
	handlerNames map[string]map[string]bool // what each function gets, for page calls
	handlers     map[string]bool            // the functions of the known entries, for the page calls
	pageSetups   map[bool]*pageSetup
	// methods are the calls that only followed_methods.go resolves; see there.
	methods followedMethods
	// values is the collection of value uses, when it is asked for (value_uses.go).
	values *pythonValues
}

// Run analyzes the inventory's Python files. A full scan of an inventory
// with no Python files returns nil, nil and opens no grammar; a Python entry
// always runs so that an unselected entry keeps its error.
func Run(inv parse.Inventory, entry string, checks []analysis.Check) (*analysis.AnalysisReport, error) {
	if entry == "" && !inv.HasLanguage(lang.Python) {
		return nil, nil
	}
	py, err := openPythonSet(inv)
	if err != nil {
		return nil, err
	}
	defer py.close()
	return py.report(entry, checks)
}

func openPythonSet(inv parse.Inventory) (*pythonSet, error) {
	root := inv.Root
	p, err := parse.OpenParser(python.Language())
	if err != nil {
		return nil, err
	}
	s := &pythonSet{root: root, acquisition: inv.Inputs, sensitiveFields: inv.SensitiveFields, parser: p, modules: map[string]*pythonModule{}, writes: map[string][]pythonWrite{}, text: parse.NewObservedTextSources(root, inv.Inputs, "template")}
	for _, f := range inv.Files {
		if f.Language == lang.Python {
			s.files = append(s.files, f.Path)
		}
	}
	for _, file := range s.files {
		src, err := s.acquisition.ReadFile(filepath.Join(root, filepath.FromSlash(file)), "source")
		if err != nil {
			s.close()
			return nil, err
		}
		if len(src) > 2<<20 {
			s.gaps = append(s.gaps, analysis.Gap{Kind: "work_limit", Detail: "Python source exceeds 2 MiB", At: analysis.Span{File: file, StartLine: 1}})
			continue
		}
		tree := p.Parse(src, nil)
		if tree == nil {
			continue
		}
		m := &pythonModule{source: &pySourceCache{}, file: file, src: src, hash: fmt.Sprintf("%x", sha256.Sum256(src)), tree: tree, imports: map[string]pythonImport{}, vars: map[string]*sitter.Node{}, funcs: map[string]*sitter.Node{}}
		s.modules[file] = m
		if tree.RootNode().HasError() {
			s.gaps = append(s.gaps, analysis.Gap{Kind: "parse_error", Detail: "Python syntax errors; module omitted", At: parse.Span(file, tree.RootNode())})
			continue
		}
		m.declarations(tree.RootNode(), true)
	}
	s.indexStaticMutations()
	return s, nil
}
func (s *pythonSet) close() {
	for _, m := range s.modules {
		m.tree.Close()
	}
	s.parser.Close()
}
func (m *pythonModule) evidence(kind string, n *sitter.Node) analysis.Evidence {
	if n == nil {
		return analysis.Evidence{Kind: kind, SHA256: m.hash, Span: analysis.Span{File: m.file}}
	}
	if !m.commentsReady {
		m.comments = parse.SourceComments(m.tree.RootNode(), m.src, true)
		m.commentsReady = true
	}
	modelText := ""
	if kind != "file" {
		modelText = parse.ModelSource(m.src, n.StartByte(), n.EndByte(), m.comments)
	}
	return analysis.Evidence{ModelText: modelText, Kind: kind, Text: n.Utf8Text(m.src), Span: parse.Span(m.file, n), SHA256: m.hash}
}
func pyWalk(n *sitter.Node, fn func(*sitter.Node)) {
	if n == nil {
		return
	}
	fn(n)
	for i := uint(0); i < n.NamedChildCount(); i++ {
		pyWalk(n.NamedChild(i), fn)
	}
}

// pyPlace is where the scoped walk is: the parent of the node, and the functions around
// it, the outermost first.
type pyPlace struct {
	parent *sitter.Node
	fns    []*sitter.Node
}

// pyWalkScoped walks as pyWalk does and gives each node its kind and its place, so that
// what it visits need not climb the tree for them (06.P).
func pyWalkScoped(n *sitter.Node, fn func(n *sitter.Node, kind string, at pyPlace)) {
	var walk func(n *sitter.Node, at pyPlace)
	walk = func(n *sitter.Node, at pyPlace) {
		kind := n.Kind()
		fn(n, kind, at)
		inner := pyPlace{parent: n, fns: at.fns}
		if kind == "function_definition" {
			inner.fns = append(at.fns[:len(at.fns):len(at.fns)], n)
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i), inner)
		}
	}
	if n != nil {
		walk(n, pyPlace{})
	}
}

// mountCalls returns, in pyWalk order, every call whose callee could be a
// register_blueprint or include_router mount: an attribute callee with that
// name, or callee text ending in it. Callers apply their own exact filter. The
// list is built once per module, replacing a whole-repository walk per route.
func (m *pythonModule) mountCalls() []*sitter.Node {
	if !m.mountsReady {
		m.mountsReady = true
		pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
			if isMountCall(m, n) {
				m.mounts = append(m.mounts, n)
			}
		})
	}
	return m.mounts
}

func isMountCall(m *pythonModule, n *sitter.Node) bool {
	if n.Kind() != "call" {
		return false
	}
	fn := n.ChildByFieldName("function")
	if fn == nil {
		return false
	}
	text := pyText(m, fn)
	if strings.HasSuffix(text, ".register_blueprint") || strings.HasSuffix(text, ".include_router") {
		return true
	}
	if fn.Kind() != "attribute" {
		return false
	}
	method := pyText(m, fn.ChildByFieldName("attribute"))
	return method == "register_blueprint" || method == "include_router"
}

func eachNode(nodes []*sitter.Node, fn func(*sitter.Node)) {
	for _, n := range nodes {
		fn(n)
	}
}

// declaresOnly reports a type without a value, name: str or self.name: str. It binds nothing,
// so it is no write: the name keeps the value that it has.
func declaresOnly(n *sitter.Node) bool {
	return n.Kind() == "assignment" && n.ChildByFieldName("right") == nil
}

func pyText(m *pythonModule, n *sitter.Node) string {
	if n == nil {
		return ""
	}
	return n.Utf8Text(m.src)
}
func pyField(n *sitter.Node, key string) *sitter.Node {
	if n == nil {
		return nil
	}
	return n.ChildByFieldName(key)
}
func pyArgs(n *sitter.Node) []*sitter.Node {
	a := pyField(n, "arguments")
	var out []*sitter.Node
	if a != nil && a.Kind() == "generator_expression" {
		return []*sitter.Node{a}
	}
	if a != nil {
		for i := uint(0); i < a.NamedChildCount(); i++ {
			c := a.NamedChild(i)
			if c.Kind() != "keyword_argument" {
				out = append(out, c)
			}
		}
	}
	return out
}
func pyKeywordIn(m *pythonModule, n *sitter.Node, key string) *sitter.Node {
	a := pyField(n, "arguments")
	if a != nil {
		for i := uint(0); i < a.NamedChildCount(); i++ {
			c := a.NamedChild(i)
			if c.Kind() == "keyword_argument" && pyText(m, c.ChildByFieldName("name")) == key {
				return c.ChildByFieldName("value")
			}
		}
	}
	return nil
}
func pyLiteral(m *pythonModule, n *sitter.Node) (string, bool) {
	if n == nil || n.Kind() != "string" {
		return "", false
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if n.NamedChild(i).Kind() == "interpolation" {
			return "", false
		}
	}
	text := pyText(m, n)
	pos := strings.IndexAny(text, "\"'")
	if pos < 0 {
		return "", false
	}
	prefix := strings.ToLower(text[:pos])
	if strings.Contains(prefix, "f") {
		return "", false
	}
	text = text[pos:]
	q := text[:1]
	if strings.HasPrefix(text, strings.Repeat(q, 3)) {
		q = strings.Repeat(q, 3)
	}
	if len(text) < 2*len(q) {
		return "", false
	}
	return text[len(q) : len(text)-len(q)], true
}
func (m *pythonModule) declarations(n *sitter.Node, top bool) {
	if n == nil {
		return
	}
	switch n.Kind() {
	case "import_statement", "import_from_statement":
		from := pyText(m, n.ChildByFieldName("module_name"))
		for i := uint(0); i < n.NamedChildCount(); i++ {
			c := n.NamedChild(i)
			if from != "" && c.Id() == n.ChildByFieldName("module_name").Id() {
				continue
			}
			if c.Kind() != "dotted_name" && c.Kind() != "aliased_import" {
				continue
			}
			name := pyText(m, c)
			alias := name
			if c.Kind() == "aliased_import" {
				name = pyText(m, c.ChildByFieldName("name"))
				alias = pyText(m, c.ChildByFieldName("alias"))
			}
			if from == "" {
				mod := name
				if c.Kind() != "aliased_import" {
					alias = strings.Split(name, ".")[0]
					mod = alias
				}
				m.imports[alias] = pythonImport{mod, "", n}
			} else {
				m.imports[alias] = pythonImport{from, name, n}
			}
		}
		return
	case "function_definition":
		if top {
			m.funcs[pyText(m, n.ChildByFieldName("name"))] = n
		}
		return
	case "assignment":
		if top {
			left := n.ChildByFieldName("left")
			if left != nil && left.Kind() == "identifier" && !declaresOnly(n) {
				m.vars[pyText(m, left)] = n.ChildByFieldName("right")
			}
		}
		return
	case "class_definition":
		if top {
			m.vars[pyText(m, n.ChildByFieldName("name"))] = n
		}
		return
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		m.declarations(n.NamedChild(i), top)
	}
}
func (s *pythonSet) importModule(m *pythonModule, module string) *pythonModule {
	base := ""
	if strings.HasPrefix(module, ".") {
		dots := len(module) - len(strings.TrimLeft(module, "."))
		base = filepath.Dir(m.file)
		for i := 1; i < dots; i++ {
			base = filepath.Dir(base)
		}
		module = strings.TrimLeft(module, ".")
	}
	path := filepath.ToSlash(filepath.Join(base, strings.ReplaceAll(module, ".", "/")))
	for _, p := range []string{path + ".py", path + "/__init__.py", "src/" + path + ".py", "src/" + path + "/__init__.py"} {
		if found := s.modules[p]; found != nil {
			return found
		}
	}
	return nil
}
func (s *pythonSet) resolve(m *pythonModule, name string, depth int) (*pythonModule, string) {
	if depth > 8 {
		return nil, ""
	}
	parts := strings.Split(name, ".")
	imp, ok := m.imports[parts[0]]
	if !ok {
		return m, name
	}
	if imp.name != "" {
		path := imp.module
		if !strings.HasSuffix(path, ".") {
			path += "."
		}
		path += imp.name
		if target := s.importModule(m, path); target != nil {
			return s.resolve(target, strings.Join(parts[1:], "."), depth+1)
		}
	}
	if target := s.importModule(m, imp.module); target != nil {
		rest := imp.name
		if len(parts) > 1 {
			if rest != "" {
				rest += "."
			}
			rest += strings.Join(parts[1:], ".")
		}
		return s.resolve(target, rest, depth+1)
	}
	return m, name
}
func (s *pythonSet) qualified(m *pythonModule, name string) string {
	target, key := s.resolve(m, name, 0)
	if target == nil {
		return ""
	}
	parts := strings.Split(key, ".")
	if target.funcs[parts[0]] != nil || target.vars[parts[0]] != nil {
		return ""
	}
	if imp, ok := target.imports[parts[0]]; ok {
		q := imp.module
		if imp.name != "" {
			q += "." + imp.name
		}
		if len(parts) > 1 {
			q += "." + strings.Join(parts[1:], ".")
		}
		return q
	}
	return ""
}
func (s *pythonSet) report(entry string, checks []analysis.Check) (*analysis.AnalysisReport, error) {
	if entry != "" && s.modules[entry] == nil {
		return nil, fmt.Errorf("entry must be a selected JS/TS/Python file relative to target root: %s", entry)
	}
	logging, checks := analysis.SplitLoggingChecks(checks)
	routes := s.routeEntries()
	dynamic := s.dynamicRouteEntries()
	routes = append(routes, dynamic...)
	resolvedSites := map[string]bool{}
	for _, r := range dynamic {
		resolvedSites[fmt.Sprintf("%s:%d", r.route.Registration.File, r.route.Registration.StartByte)] = true
	}
	gaps := s.gaps[:0]
	for _, g := range s.gaps {
		if (g.Kind == "dynamic_path" || g.Kind == "python_registration_unresolved") && resolvedSites[fmt.Sprintf("%s:%d", g.At.File, g.At.StartByte)] {
			continue
		}
		gaps = append(gaps, g)
	}
	s.gaps = gaps
	before := len(s.gaps)
	out := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Root: s.root, Entries: []analysis.EntryPoint{}, Uses: []analysis.CandidateUse{}, Gaps: append([]analysis.Gap{}, s.gaps...), Files: []analysis.Evidence{}, Limitations: []string{
		"Python supports static Flask/Blueprint, RESTX Resource and FastAPI routes plus bounded source-derived Flask/FastAPI generation; runtime registry mutation, unsupported decorators and response overrides remain gaps",
		"Python helper expansion is bounded to depth 3 and 24 calls per route; loops, comprehensions, mutation, exceptions and external dispatch are conservative",
		"Jinja output requires a verified Flask template binding; unresolved configuration, includes/macros and stored origins remain Review; no runtime execution or SCA",
	}}
	out.LoggingPrivacyChecks = logging
	s.entries = map[string][]parse.EntryStatement{}
	s.noteEntries(routes)
	for _, r := range routes {
		if entry != "" && r.module.file != entry {
			s.acquisition.RecordPathExclusion(r.module.file, "registration", "entry_not_selected")
			continue
		}
		s.analyzeEntry(out, r)
	}
	s.generalEntries(out, routes, entry)
	// A limit or a failure that the steps above noted belongs in the report too. Other notes
	// of a later step, such as those of a static reading, stay where they were.
	for _, g := range s.gaps[before:] {
		if g.Kind == "work_limit" || g.Kind == "python_analysis_failed" {
			out.Gaps = append(out.Gaps, g)
		}
	}
	if err := s.browserTemplates(out); err != nil {
		return nil, err
	}
	s.linkStorage(out)
	parse.AssembleXSSClaims(out)
	if len(checks) > 0 {
		s.attachChecks(out, checks)
	}
	s.assemblePythonInputs(out)
	s.followMethods(out)
	for _, file := range s.files {
		if m := s.modules[file]; m != nil {
			e := m.evidence("file", m.tree.RootNode())
			e.Text = ""
			out.Files = append(out.Files, e)
		}
	}
	for _, k := range s.text.Files() {
		e, _ := s.text.Get(k)
		e.Kind = "file"
		e.Text = ""
		out.Files = append(out.Files, e)
	}
	for _, r := range guidelines.ForPaths(s.files) {
		out.AnalysisGuidelines = append(out.AnalysisGuidelines, analysis.GuidelinesRef{ID: r.ID, Version: r.Version, Languages: r.Languages})
	}
	if err := parse.FinalizeEntries(out); err != nil {
		return nil, err
	}
	s.readUnreadCalls(out)
	// Last, while the trees are open. The uses of inline scripts have theirs.
	if err := s.attachFunctions(out, 0); err != nil {
		return nil, err
	}
	return out, nil
}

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
