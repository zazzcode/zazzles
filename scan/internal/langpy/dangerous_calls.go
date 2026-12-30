package langpy

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// dangerousNames are the last names of the operations that the analyzers of this package
// record. Looking for them is how functionRoots starts at the dangerous calls: only the
// functions that lead to one are read. An operation that is missing here is still found
// in a route, but not in a function that the project does not call, so a new operation
// also belongs in TestEachDangerousCallOfAFunction. A log call is not one.
var dangerousNames = func() map[string]bool {
	names := map[string]bool{}
	last := func(q string) { names[q[strings.LastIndexByte(q, '.')+1:]] = true }
	for _, q := range analysispacks.PythonCommandCalls.Names() {
		last(q)
	}
	for _, method := range analysispacks.PythonFileMethods.Names() {
		last(method)
	}
	for _, q := range analysispacks.PythonPathCalls.Names() {
		last(q)
	}
	for _, q := range analysispacks.PythonNetworkClients.Names() {
		client, _ := analysispacks.PythonNetworkClients.Get(q)
		if !client.QualifiedOnly {
			last(q)
		}
	}
	for _, q := range analysispacks.PythonRedirects.Names() {
		last(q)
	}
	for _, name := range strings.Fields("eval exec compile remove copy copy2 copyfile move extractall save send_file send_from_directory FileResponse " +
		"load loads decode load_all unsafe_load unsafe_load_all full_load full_load_all execute executemany executescript sql " +
		"Template from_string render render_template render_template_string HTMLResponse HttpResponse Response urlopen") {
		names[name] = true
	}
	return names
}()

// clientCall is a request of a client module: requests.get, httpx.post.
var clientCall = regexp.MustCompile(`^(requests|httpx)\.\w+$`)

// statementWords start the text of a database statement. Which call gets it is not asked.
var statementWords = regexp.MustCompile(`(?i)\b(select|insert|update|delete|replace|merge|create|alter|drop|truncate|call|exec|execute|with|grant|set|show)\s`)

// logMethods are the methods with which a logger writes.
var logMethods = map[string]bool{"debug": true, "info": true, "warning": true, "warn": true, "error": true, "exception": true, "critical": true, "log": true}

// sensitiveLogCall reports a log call in a function that names a field of the project's
// list of sensitive fields, or a whole part of a request: its log calls can write one, and
// the log rule decides later whether one does. Most log calls are no dangerous call.
func (s *pythonSet) sensitiveLogCall(m *pythonModule, n *sitter.Node) bool {
	fn := calledFunction(n)
	if fn == nil || fn.Kind() != "attribute" || !logMethods[pyText(m, fn.ChildByFieldName("attribute"))] {
		return false
	}
	var body *sitter.Node
	for p := n.Parent(); p != nil && body == nil; p = p.Parent() {
		if p.Kind() == "function_definition" {
			body = p
		}
	}
	if body == nil {
		return false
	}
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found {
			return
		}
		switch x.Kind() {
		case "identifier", "string_content":
			name := pyText(m, x)
			if pyWholeRequestPart[strings.ToLower(name)] != "" {
				found = true
				return
			}
			if s.sensitiveFields != nil {
				if _, ok := s.sensitiveFields.Match(name); ok {
					found = true
					return
				}
			}
		}
		for i := uint(0); i < x.ChildCount(); i++ {
			walk(x.Child(i))
		}
	}
	walk(body)
	return found
}

// dangerousFunctions returns the functions that hold a dangerous call, and the places of
// these calls by the function nearest to them. A call that a route already records is one
// too: the record of one entry does not stand for the path of another function to it, as
// do_it(shlex.quote(q)) in a route says nothing of a job that calls do_it(a); the
// recordPicker leaves out what an existing record covers. named are the functions with a call or a
// decorator that names a page. Many functions can have one, and a key, a route or a log can have
// the name too, so they are read last: the number of functions is limited.
func (s *pythonSet) dangerousFunctions() (holds map[string]bool, sites map[string][]analysis.Span, named map[string]bool) {
	holds, sites, named = map[string]bool{}, map[string][]analysis.Span{}, map[string]bool{}
	statements := s.statementNames()
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil || testCode(file) || m.tree.RootNode().HasError() {
			continue
		}
		s.walkModule("finding dangerous calls", m, func(n *sitter.Node) {
			found := false
			switch n.Kind() {
			case "call":
				found = s.dangerousName(m, calledFunction(m.withoutStar(n))) || s.sensitiveLogCall(m, n)
			case "string":
				found = !docstring(n) && statementWords.MatchString(pyText(m, n))
			case "aliased_import": // from subprocess import run as r, inside of a function
				found = s.dangerousName(m, n.ChildByFieldName("name"))
			case "identifier":
				found = statements[pyText(m, n)]
			case "argument_list":
				if !s.namesPage(m, n) {
					return
				}
				around := enclosingFunctions(m, n)
				if len(around) == 0 { // show = compile('list.pt') in the file: the functions that use show
					for _, use := range s.pageMaps.MadeWith((&pythonFlow{set: s, module: m}).mapCode(), n) {
						around = append(around, enclosingFunctions(m, use)...)
					}
				}
				for _, key := range around {
					named[key] = true
				}
				for p := n.Parent(); p != nil; p = p.Parent() {
					if fn := pyField(p.Parent(), "definition"); p.Kind() == "decorator" && fn != nil && fn.Kind() == "function_definition" {
						named[pythonDefinition{m, fn}.key()] = true // the function that returns the values
					}
				}
			}
			if found {
				around := enclosingFunctions(m, n)
				for _, key := range around {
					holds[key] = true
				}
				if n.Kind() == "call" && len(around) > 0 {
					sites[around[0]] = append(sites[around[0]], parse.Span(m.file, n))
				}
			}
		})
	}
	return holds, sites, named
}

// callSite is a call by its place. A record knows where its call starts; a followed call
// also by where it ends, since os.popen(a).read() starts where os.popen(a) does.
type callSite struct {
	file    string
	at, end uint
}

// followedCall notes that the value flow of an entry has read this call with values for
// its arguments. A call whose arguments the flow did not give a value, as a helper that a
// loop or a callback calls with a name that is not bound, is not followed: its function is
// read on its own; see unfollowedCalls.
func (s *pythonSet) followedCall(m *pythonModule, n *sitter.Node) {
	if s == nil {
		return
	}
	if s.followed == nil {
		s.followed = map[callSite]bool{}
	}
	s.followed[callSite{m.file, n.StartByte(), n.EndByte()}] = true
}

// givenValues reports values that the flow knows: each has a source, or is made of
// constants and of nothing that is not resolved.
func givenValues(values []pythonValue) bool {
	for _, v := range values {
		if len(v.deps) == 0 && len(v.configuration) == 0 && (pyEmpty(v) || v.unknown) {
			return false
		}
	}
	return true
}

// leadTo adds the functions that call these, and their callers.
func (g *functionGraph) leadTo(holds map[string]bool) map[string]bool {
	reach, queue := maps.Clone(holds), slices.Collect(maps.Keys(holds))
	for len(queue) > 0 {
		for _, caller := range g.callers[queue[0]] {
			if !reach[caller] {
				reach[caller] = true
				queue = append(queue, caller)
			}
		}
		queue = queue[1:]
	}
	return reach
}

func (s *pythonSet) dangerousName(m *pythonModule, fn *sitter.Node) bool {
	name := pyText(m, fn)
	if v := m.vars[name]; v != nil && (v.Kind() == "attribute" || v.Kind() == "identifier") {
		name = pyText(m, v) // run = subprocess.run
	}
	if fn.Kind() == "attribute" && strings.ContainsAny(name, "(\n") {
		name = pyText(m, fn.ChildByFieldName("attribute"))
	}
	last := func(q string) string { return q[strings.LastIndexByte(q, '.')+1:] }
	q := s.qualified(m, name)
	if _, sends := clientMethods[last(name)]; sends && fn.Kind() == "attribute" && s.importsClient(m) {
		return true
	}
	if dangerousNames[last(name)] || dangerousNames[last(q)] {
		return true
	}
	_, client := analysispacks.PythonNetworkClients.Get(q)
	return client || clientCall.MatchString(q) || clientCall.MatchString(name) || redirectWord.MatchString(last(name)) || connectionClass.MatchString(name)
}

// statementNames are the names that hold the text of a database statement.
func (s *pythonSet) statementNames() map[string]bool {
	out := map[string]bool{}
	for _, m := range s.modules {
		for name, v := range m.vars {
			if v != nil && v.Kind() != "class_definition" && statementWords.MatchString(pyText(m, v)) {
				out[name] = true
			}
		}
	}
	return out
}

// enclosingFunctions returns the functions around a node, the nearest first. What an
// inner function does is also seen when the outer one is read.
func enclosingFunctions(m *pythonModule, n *sitter.Node) []string {
	var out []string
	for p := n.Parent(); p != nil; p = p.Parent() {
		if p.Kind() == "function_definition" || p.Kind() == "lambda" {
			out = append(out, pythonDefinition{m, p}.key())
		}
	}
	return out
}

// docstring reports a text that is a statement by itself, as the description of a function
// is: it is handed to nobody, so its words say nothing about a database.
func docstring(n *sitter.Node) bool {
	p := n.Parent()
	if p != nil && p.Kind() == "concatenated_string" {
		p = p.Parent()
	}
	return p != nil && p.Kind() == "expression_statement" && p.NamedChildCount() == 1
}

// clientImport is an import of an HTTP client, also inside of a function.
var clientImport = regexp.MustCompile(`(?im)^\s*(from|import)\s[^\n]*(http|requests|urllib|fetch)`)

// importsClient reports a file that imports an HTTP client, or a file of the project that
// does: a client can be made there.
func (s *pythonSet) importsClient(m *pythonModule) bool {
	if m.client == nil {
		found := clientImport.Match(m.src)
		for name := range m.imports {
			if target, _ := s.resolve(m, name, 0); !found && target != nil && target != m {
				found = clientImport.Match(target.src)
			}
		}
		m.client = &found
	}
	return *m.client
}
