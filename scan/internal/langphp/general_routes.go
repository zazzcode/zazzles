package langphp

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// generalFramework is the framework of a route that is known only by its shape.
const generalFramework = "unknown"

// generalRoute is a place where a path text stands beside a function of the project.
type generalRoute struct {
	module  *phpModule
	at      *sitter.Node
	methods []string // empty: every method
	path    string
	handler phpFunction
}

// generalRoutes reads the routes of any framework: a path text beside a function, in one
// call ($app->get('/a', f), register_rest_route('v1', '/a', ['callback' => f])), in one
// array ('/a' => [A::class, 'a']) or in an attribute of the function (#[Get('/a')]). No
// framework is named. A closure that holds routes is a group: its path is their prefix.
//
// What the request is and what runs before the handler are not known, so the entry has the
// gap framework_unknown. Routes that the Symfony reader has are left out, and so are
// files of tests.
func (s *phpSet) generalRoutes() []generalRoute {
	if s.general != nil {
		return *s.general
	}
	known, seen := map[string]bool{}, map[string]bool{}
	for _, p := range s.symfony {
		for _, r := range p.routes(s) {
			if r.action != nil && !r.unresolved {
				known[phpFunctionPlace(r.target.module, r.action)] = true
			}
		}
	}
	found := []generalRoute{}
	s.handlers = maps.Clone(known)
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || phpTestFile(file) || m.tree.RootNode().HasError() {
			continue
		}
		for _, r := range (&routeReader{set: s, module: m}).read(m.tree.RootNode(), "") {
			id := strings.Join(r.methods, ",") + " " + r.path + " " + r.handler.key()
			if known[r.handler.key()] || seen[id] {
				continue
			}
			seen[id] = true
			s.handlers[r.handler.key()] = true
			found = append(found, r)
		}
	}
	s.general = &found
	return found
}

func (r generalRoute) verbs() []string {
	if len(r.methods) == 0 {
		return []string{""}
	}
	return r.methods
}

// analyzeGeneralRoutes walks the handlers. entry selects a file, as for the other entries.
func (s *phpSet) analyzeGeneralRoutes(out *analysis.AnalysisReport, entry string) {
	for _, r := range s.generalRoutes() {
		if entry != "" && entry != r.module.file && entry != r.handler.module.file {
			continue
		}
		at := r.module.lineEvidence("entry_registration", r.at)
		gap := analysis.Gap{Kind: "framework_unknown", Detail: "the route is known by its shape only: each parameter of the handler can hold input, and what runs before the handler is not read", At: at.Span}
		instance := "php:" + r.handler.module.file + ":" + r.handler.module.hash + ":" + r.handler.name()
		for _, verb := range r.verbs() {
			name := verb
			if name == "" {
				name = "ANY"
			}
			s.outsideEntry(out, analysis.EntryPoint{
				ID: parse.SnapshotID("entry", at, instance, "general:"+verb+":"+r.path), Kind: "http", Name: name + " " + r.path, InstanceID: instance, Location: at,
				HTTP: &analysis.HTTPEntryMetadata{SourcePath: r.handler.module.file, Framework: generalFramework, Method: verb, Path: r.path},
				Gaps: []analysis.Gap{gap},
			}, r.handler, "registration")
		}
	}
}

// routeReader reads the routes of one file.
type routeReader struct {
	set    *phpSet
	module *phpModule
	// receivers are the calls of the file that surely register a route, by their receiver.
	receivers map[string][]uintptr
	// groups counts the closures taken for a group body: a call that holds one is a group too.
	groups int
}

// read returns the routes in a piece of code. prefix is the path of the groups around it.
func (r *routeReader) read(n *sitter.Node, prefix string) []generalRoute {
	var out []generalRoute
	switch n.Kind() {
	case "function_call_expression", "member_call_expression", "scoped_call_expression", "object_creation_expression":
		return r.call(n, prefix)
	case "array_creation_expression":
		out = r.table(n, prefix)
	case "class_declaration":
		prefix = "" // the routes in a class do not belong to a group around it
		out = r.marked(n)
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		out = append(out, r.read(n.NamedChild(i), prefix)...)
	}
	return out
}

// phpRouteSite is what one call, array or attribute says about a route.
type phpRouteSite struct {
	path     string
	hasPath  bool
	slash    bool
	handler  *phpFunction
	node     *sitter.Node // the part that names the handler
	methods  []string
	prefixed string // the value of a key "prefix"
	depth    int    // how many arrays of options deeper the handler stands
	unread   bool   // no handler is chosen, and one stands among the parts
}

func (r *routeReader) call(call *sitter.Node, prefix string) []generalRoute {
	m := r.module
	args := phpField(call, "arguments")
	if args == nil {
		args = firstChildOfKind(call, "arguments")
	}
	name := phpText(m, phpCallee(call))
	var out []generalRoute
	for i := uint(0); i < call.NamedChildCount(); i++ {
		if c := call.NamedChild(i); args == nil || c.Id() != args.Id() {
			out = append(out, r.read(c, prefix)...) // $app->get('/a', f)->add(...)
		}
	}
	parts := phpArguments(m, args)
	site := phpRouteSite{}
	if call.Kind() != "function_call_expression" || !phpLanguageCallback(name) {
		site = r.site(parts)
	}
	chained := r.chainPath(call)
	inner := prefix
	switch {
	case site.prefixed != "":
		inner = joinRoute(prefix, site.prefixed)
	case site.hasPath && (site.slash || phpGroupName(name)):
		inner = joinRoute(prefix, site.path)
	case chained != "":
		inner = joinRoute(prefix, chained)
	}
	nested := 0
	for _, part := range parts {
		before := r.groups
		routes := r.read(part.value, inner)
		if site.node == nil || part.value.Id() == site.node.Id() {
			nested += len(routes) + r.groups - before
		}
		out = append(out, routes...)
	}
	if site.handler == nil || nested > 0 || phpIsClosure(site.handler.fn) && phpResultUsed(call) {
		return out // a group, no function, or $menu = $cache->get('/menu', f)
	}
	verb := phpHTTPVerb(name)
	switch {
	case site.hasPath && (site.slash || (verb != "" || phpRouteName(name)) && (!phpIsClosure(site.handler.fn) || r.otherRoute(call))):
	case !site.hasPath && !phpIsClosure(site.handler.fn):
		// $routes->add('a', '/a')->controller([A::class, 'a'])
		before := r.before(call)
		if before.path == "" || before.handler != nil {
			return out
		}
		site.path, chained = before.path, ""
	default:
		return out
	}
	verbs := site.methods
	if verb != "" {
		verbs = []string{verb}
	}
	if len(verbs) == 0 {
		verbs = r.chainVerbs(call)
	}
	if len(verbs) == 0 && !phpRouteName(name) && r.groupBody(site.handler.fn) {
		r.groups++
		return out // a group whose routes are not read: X::scope('/', function ($routes) { ... })
	}
	return append(out, generalRoute{module: m, at: call, path: joinRoute(joinRoute(prefix, chained), site.path), handler: *site.handler, methods: verbs})
}

// groupBody reports a closure whose body only registers routes, so that it is the body of a
// group and not the handler of a route, also when none of its routes is read because their
// targets name no function of the project. It is asked only for a call that names no verb
// and no route. Every statement of the body is one chain of calls, each by a plain name, on
// one of the closure's own parameters, with nothing done with what it gives, and one of these
// calls registers a route. The arguments of these calls are fixed values: what an argument
// may be is listed by phpFixedValue, and anything else leaves the closure a handler, so a new
// way of reading needs no new rule. Any other statement and a call on anything else leave the
// closure a handler too. Only a closure is asked, never a function with a name. An arrow
// function has no statements: it returns what its call gives, as a handler returns its
// response, so it is never a group body here.
func (r *routeReader) groupBody(fn *sitter.Node) bool {
	if fn.Kind() != "anonymous_function" {
		return false
	}
	own := map[string]bool{}
	for _, p := range phpParameters(fn) {
		own[phpText(r.module, phpField(p, "name"))] = true
	}
	taken := phpUseNames(r.module, fn)
	found := false
	body := phpField(fn, "body")
	for i := uint(0); i < body.NamedChildCount(); i++ {
		statement := body.NamedChild(i)
		if statement.Kind() == "comment" {
			continue
		}
		if statement.Kind() != "expression_statement" {
			return false
		}
		n := statement.NamedChild(0)
		for ; strings.HasSuffix(n.Kind(), "member_call_expression"); n = phpField(n, "object") {
			if name := phpField(n, "name"); name == nil || name.Kind() != "name" || !phpFixedValue(r.module, phpField(n, "arguments"), taken) {
				return false
			}
			found = found || r.registers(n)
		}
		if !own[phpText(r.module, n)] {
			return false
		}
	}
	return found
}

// phpUseNames gives the names of the variables that a closure takes with use, by value or by
// reference.
func phpUseNames(m *phpModule, fn *sitter.Node) map[string]bool {
	names := map[string]bool{}
	for i := uint(0); i < fn.NamedChildCount(); i++ {
		c := fn.NamedChild(i)
		if c.Kind() != "anonymous_function_use_clause" {
			continue
		}
		for j := uint(0); j < c.NamedChildCount(); j++ {
			names[strings.TrimSpace(strings.TrimPrefix(phpText(m, c.NamedChild(j)), "&"))] = true
		}
	}
	return names
}

// phpFixedValue reports arguments that are fixed values: texts without a variable in them,
// numbers, true, false and null, arrays of these, names of constants and classes, class
// constants, these joined or negated, and values that the closure took with use. A closure
// handed over is its own function and counts when it takes with use only such values; an
// arrow function takes every variable it names, so it never counts. Anything else may read
// when the code runs.
func phpFixedValue(m *phpModule, n *sitter.Node, taken map[string]bool) bool {
	if n == nil {
		return true
	}
	switch n.Kind() {
	case "variable_name":
		return taken[phpText(m, n)]
	case "anonymous_function":
		for name := range phpUseNames(m, n) {
			if !taken[name] {
				return false
			}
		}
		return true
	case "arguments", "argument", "string", "string_content", "escape_sequence", "encapsed_string", "integer", "float",
		"boolean", "null", "array_creation_expression", "array_element_initializer", "name", "qualified_name",
		"namespace_name", "class_constant_access_expression", "unary_op_expression", "binary_expression",
		"parenthesized_expression", "comment", "nowdoc", "nowdoc_body", "nowdoc_string", "heredoc_start", "heredoc_end":
	default:
		return false
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if !phpFixedValue(m, n.NamedChild(i), taken) {
			return false
		}
	}
	return true
}

// registers reports a call that hands over a path text and after it a target: an array, a
// text that is no path, or a closure that is a group body itself. A function beside a path
// is a route that the reader records, so the group around it is known without this rule.
func (r *routeReader) registers(call *sitter.Node) bool {
	path := false
	for _, p := range phpArguments(r.module, phpField(call, "arguments")) {
		text, isText := r.set.textOf(r.module, p.value, 0)
		switch {
		case !path:
			path = isText && phpPathText(text)
		case isText && !phpPathText(text), p.value.Kind() == "array_creation_expression", r.groupBody(p.value):
			return true
		}
	}
	return false
}

// phpResultUsed reports that the code does something with what a call returns. What a
// registration returns is used only for the next call of a chain.
func phpResultUsed(call *sitter.Node) bool {
	n := call
	for p := n.Parent(); p != nil; n, p = p, p.Parent() {
		if object := phpField(p, "object"); object == nil || object.Id() != n.Id() {
			return p.Kind() != "expression_statement" && p.Kind() != "arrow_function"
		}
	}
	return false
}

// site reads the path, the function and the verbs of a list of parts.
// parse.ChooseHandler says which function is the handler; of several without a name it is
// the first.
func (r *routeReader) site(parts []phpElement) phpRouteSite {
	var site phpRouteSite
	s, m := r.set, r.module
	var seen []parse.HandlerPart
	for _, p := range parts {
		key := strings.ToLower(p.name)
		if text, ok := s.textOf(m, p.key, 0); ok {
			key = strings.ToLower(text)
		}
		text, isText := s.textOf(m, p.value, 0)
		if verb, path, ok := strings.Cut(text, " "); ok && len(phpVerbs(verb)) > 0 && phpPathText(strings.TrimSpace(path)) {
			site.methods, text = phpVerbs(verb), strings.TrimSpace(path) // 'GET /a'
		}
		verbs := r.verbList(p.value)
		switch {
		case key == "prefix" && isText:
			site.prefixed = text
		case len(verbs) > 0:
			site.methods = verbs
		case isText && phpPathText(text) && !site.slash:
			if site.hasPath && strings.Contains(site.path, "/") {
				text = joinRoute(site.path, text) // 'myplugin/v1', '/author/(?P<id>\d+)': the first is its prefix
			}
			site.path, site.hasPath, site.slash = text, true, true
		case key == "" && isText && !site.hasPath && phpPlainPath.MatchString(text):
			site.path, site.hasPath = text, true // 'users/{id}' without a slash before it
		case !strings.Contains(key, "middleware") && !strings.Contains(key, "permission"):
			part, in := parse.HandlerPart{Name: key}, phpRouteSite{handler: s.functionOf(m, p.value, 0)}
			nested := in.handler == nil && p.value.Kind() == "array_creation_expression"
			if nested { // ['callback' => f, 'methods' => 'GET']
				in = r.site(phpElements(p.value))
				if p.name == "" { // the arguments of a call stand side by side
					part.Depth = in.depth + 1
				}
			}
			if in.handler != nil {
				part.Function = in.handler.key()
			} else if part.Unread = in.unread; s.canBeCallable(m, p.value, 0) {
				part.Unread, part.Depth = true, 0 // the pair [X::class, 'm'] is no list of options
			}
			seen = append(seen, part)
			chosen := parse.ChooseHandler(seen, false) == len(seen)-1
			if chosen {
				site.handler, site.node, site.depth = in.handler, p.value, part.Depth
			}
			if nested && (chosen || site.handler == nil && in.prefixed != "") {
				site.node, site.prefixed = p.value, in.prefixed
				if len(in.methods) > 0 {
					site.methods = in.methods
				}
				if in.hasPath && !site.hasPath {
					site.path, site.hasPath, site.slash = in.path, true, in.slash
				}
			}
		}
	}
	if parse.ChooseHandler(seen, false) < 0 {
		// An unread value under another key is an option: ['timeout' => $t].
		site.unread = slices.ContainsFunc(seen, func(p parse.HandlerPart) bool { return p.Function != "" || p.Unread && p.Name == parse.HandlerName })
		if site.handler != nil {
			site.handler, site.node = nil, nil
		}
	}
	return site
}

// canBeCallable reports a part that functionOf finds no function for and that can still be
// one: everything but a written value. Of the written values X::class, a text that names a
// method or a class with its namespace, and the pair [X::class, 'm'] can.
func (s *phpSet) canBeCallable(m *phpModule, n *sitter.Node, depth int) bool {
	if n == nil || depth > 4 {
		return true
	}
	if text, ok := s.textOf(m, n, 0); ok {
		return n.Kind() == "class_constant_access_expression" && strings.HasSuffix(strings.ToLower(phpText(m, n)), "::class") ||
			!strings.ContainsAny(text, " \t\n()$") && slices.ContainsFunc([]string{"::", "->", "@", `\`}, func(sep string) bool { return strings.Contains(text, sep) })
	}
	switch n.Kind() {
	case "string", "encapsed_string", "heredoc", "nowdoc", "integer", "float", "boolean", "null", "binary_expression", "unary_op_expression":
		return false
	case "array_creation_expression":
		parts := phpElements(n)
		if len(parts) != 2 || parts[0].key != nil || parts[1].key != nil {
			return false
		}
		_, method := s.textOf(m, parts[1].value, 0)
		return method && s.canBeCallable(m, parts[0].value, depth+1)
	case "variable_name":
		if v := s.soleValue(m, n); v != nil {
			return s.canBeCallable(m, v, depth+1)
		}
	}
	return true
}

// table reads an array of routes: '/a' => f, or the list ['GET', '/a', f].
func (r *routeReader) table(n *sitter.Node, prefix string) []generalRoute {
	var out []generalRoute
	parts := phpElements(n)
	keyed := false
	for _, p := range parts {
		path, ok := r.set.textOf(r.module, p.key, 0)
		if !ok || !phpPathText(path) {
			continue
		}
		keyed = true
		site := r.site([]phpElement{{value: p.value}})
		if site.handler != nil {
			out = append(out, generalRoute{module: r.module, at: p.value.Parent(), path: joinRoute(prefix, path), handler: *site.handler, methods: site.methods})
		}
	}
	if !keyed && len(parts) > 1 && r.set.functionOf(r.module, n, 0) == nil {
		// An argument of a call is read with the call.
		if p := n.Parent(); p != nil && p.Kind() == "argument" {
			return nil
		}
		if site := r.site(parts); site.slash && site.handler != nil {
			out = append(out, generalRoute{module: r.module, at: n, path: joinRoute(prefix, site.path), handler: *site.handler, methods: site.methods})
		}
	}
	return out
}

// marked reads the attributes of the methods of a class. A path on the class is the prefix
// of its methods, or the route of a class that is called as a function.
func (r *routeReader) marked(class *sitter.Node) []generalRoute {
	s, m := r.set, r.module
	decl := s.classAt(m, class)
	if decl == nil {
		return nil
	}
	prefix, _ := r.mark(class)
	var out []generalRoute
	body := phpField(class, "body")
	for i := uint(0); body != nil && i < body.NamedChildCount(); i++ {
		fn := body.NamedChild(i)
		if !symfonyPublicMethod(m, fn) {
			continue
		}
		if site, at := r.mark(fn); at != nil {
			out = append(out, generalRoute{module: m, at: at, path: joinRoute(prefix.path, site.path), handler: phpFunction{m, fn, decl}, methods: site.methods})
		}
	}
	if h := s.invoked(decl); len(out) == 0 && prefix.hasPath && h != nil {
		_, at := r.mark(class)
		out = append(out, generalRoute{module: m, at: at, path: prefix.path, handler: *h, methods: prefix.methods})
	}
	return out
}

// mark returns the first attribute of a declaration that has a path. Symfony's own
// attribute in a Symfony project belongs to the Symfony reader.
func (r *routeReader) mark(declaration *sitter.Node) (phpRouteSite, *sitter.Node) {
	s, m := r.set, r.module
	var found phpRouteSite
	var at *sitter.Node
	phpWalk(phpField(declaration, "attributes"), func(attr *sitter.Node) {
		if at != nil || attr.Kind() != "attribute" {
			return
		}
		name := phpText(m, attr.NamedChild(0))
		if s.symfonyProjectOf(m.file) != nil && symfonyRouteClass(s.classIndex().qualify(m, name, attr.StartByte())) {
			return
		}
		name = name[strings.LastIndex(name, `\`)+1:]
		verb := phpHTTPVerb(name)
		site := r.site(phpArguments(m, phpField(attr, "parameters")))
		if site.prefixed != "" && !site.hasPath {
			site.path, site.hasPath = site.prefixed, true
		}
		if !site.hasPath || !site.slash && verb == "" && !phpRouteName(name) && !phpGroupName(name) {
			return
		}
		if verb != "" {
			site.methods = []string{verb}
		}
		found, at = site, attr
	})
	return found, at
}

// before returns what the call before this one in a chain says: $r->add('a', '/a')->uses(f).
// A verb there is a request of a client: $http->get('/a')->then(f).
func (r *routeReader) before(call *sitter.Node) phpRouteSite {
	for n := phpField(call, "object"); n != nil && strings.HasSuffix(n.Kind(), "call_expression"); n = phpField(n, "object") {
		if site := r.site(phpArguments(r.module, phpField(n, "arguments"))); site.slash {
			if phpHTTPVerb(phpText(r.module, phpCallee(n))) != "" {
				return phpRouteSite{}
			}
			return site
		}
	}
	return phpRouteSite{}
}

// chainPath returns the prefix that the calls before this one set: X::prefix('v1')->group(f).
func (r *routeReader) chainPath(call *sitter.Node) string {
	path := ""
	for n := phpField(call, "object"); n != nil && strings.HasSuffix(n.Kind(), "call_expression"); n = phpField(n, "object") {
		if parts := phpArguments(r.module, phpField(n, "arguments")); len(parts) > 0 && strings.EqualFold(phpText(r.module, phpCallee(n)), "prefix") {
			if text, ok := r.set.textOf(r.module, parts[0].value, 0); ok {
				path = joinRoute(text, path)
			}
		}
	}
	return path
}

// chainVerbs returns the verbs that another call of the chain gives: ->methods(['GET']).
func (r *routeReader) chainVerbs(call *sitter.Node) []string {
	for n := call.Parent(); n != nil && n.Kind() == "member_call_expression"; n = n.Parent() {
		if verbs := r.site(phpArguments(r.module, phpField(n, "arguments"))).methods; len(verbs) > 0 {
			return verbs
		}
	}
	for n := phpField(call, "object"); n != nil && strings.HasSuffix(n.Kind(), "call_expression"); n = phpField(n, "object") {
		if verbs := r.site(phpArguments(r.module, phpField(n, "arguments"))).methods; len(verbs) > 0 {
			return verbs
		}
	}
	return nil
}

// otherRoute reports that the same receiver registers a path with a slash elsewhere in the
// file. $cache->get('menu', f) looks the same as a route without a slash.
func (r *routeReader) otherRoute(call *sitter.Node) bool {
	receiver := func(n *sitter.Node) string {
		if scope := phpField(n, "scope"); scope != nil {
			return phpText(r.module, scope)
		}
		return phpText(r.module, phpField(n, "object"))
	}
	if r.receivers == nil {
		r.receivers = map[string][]uintptr{}
		phpWalk(r.module.tree.RootNode(), func(n *sitter.Node) {
			if n.Kind() != "member_call_expression" && n.Kind() != "scoped_call_expression" || phpHTTPVerb(phpText(r.module, phpCallee(n))) == "" {
				return
			}
			site := r.site(phpArguments(r.module, phpField(n, "arguments")))
			if key := receiver(n); key != "" && site.handler != nil && (site.slash || site.hasPath && strings.ContainsAny(site.path, "/{")) {
				r.receivers[n.Kind()+key] = append(r.receivers[n.Kind()+key], n.Id())
			}
		})
	}
	return slices.ContainsFunc(r.receivers[call.Kind()+receiver(call)], func(id uintptr) bool { return id != call.Id() })
}

// verbList reads 'GET', 'GET|POST' and ['GET', 'POST'].
func (r *routeReader) verbList(n *sitter.Node) []string {
	if n.Kind() == "array_creation_expression" {
		var texts []string
		for _, e := range phpElements(n) {
			text, ok := r.set.textOf(r.module, e.value, 0)
			if !ok || e.key != nil {
				return nil
			}
			texts = append(texts, text)
		}
		return phpVerbs(strings.Join(texts, "|"))
	}
	text, _ := r.set.textOf(r.module, n, 0)
	return phpVerbs(text)
}

// phpVerbs returns the verbs of a text that has nothing else.
func phpVerbs(text string) []string {
	var out []string
	for _, text := range strings.FieldsFunc(text, func(c rune) bool { return c == '|' || c == ',' || c == ' ' }) {
		verb := phpHTTPVerb(text)
		if verb == "" {
			return nil
		}
		out = append(out, verb)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func phpHTTPVerb(name string) string {
	switch verb := strings.ToUpper(name); verb {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		return verb
	}
	return ""
}

// phpRouteName and phpGroupName are the words for a route and for a group of them. They
// are asked only when a path has no slash in front, so that it can be any text.
func phpRouteName(name string) bool {
	switch strings.ToLower(name) {
	case "any", "match", "route", "addroute":
		return true
	}
	return false
}

func phpGroupName(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "group") || strings.Contains(lower, "prefix")
}

var (
	phpRouteVariable = regexp.MustCompile(`\{[^{}]*(\{[^{}]*\}[^{}]*)*\}|\(\?P?<[^()]*(\([^()]*\)[^()]*)*\)`)
	phpRouteLiteral  = regexp.MustCompile(`^/[A-Za-z0-9/_.~%:@*+!,;=&\-\[\]()?]*$`)
	phpPlainPath     = regexp.MustCompile(`^[A-Za-z0-9_\-.]+(/[A-Za-z0-9_\-.:()]+)*(/?\{[^}]*\})*(/[A-Za-z0-9_\-.:(){}]+)*/?$`)
	phpRegexEnd      = regexp.MustCompile(`[+*?)\]]/[imsxuADU]*$`)
)

// phpPathText reports a text that can be the path of a route. A regular expression between
// slashes is not one.
func phpPathText(text string) bool {
	if !strings.HasPrefix(text, "/") || strings.HasPrefix(text, "//") {
		return false
	}
	rest := phpRouteVariable.ReplaceAllString(text, "")
	return phpRouteLiteral.MatchString("/"+strings.TrimPrefix(rest, "/")) && !phpRegexEnd.MatchString(rest)
}

func joinRoute(prefix, path string) string {
	prefix, path = strings.Trim(prefix, "/"), strings.TrimLeft(path, "/")
	if prefix == "" {
		return "/" + path
	}
	if path == "" {
		return "/" + prefix
	}
	if strings.HasPrefix(path, "[/") || strings.HasPrefix(path, "{/") {
		return "/" + prefix + path // Slim: '[/{id}]'
	}
	return "/" + prefix + "/" + path
}
