package langjs

import (
	"bytes"
	"path/filepath"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// Package origin: which database client package a value derives from.
//
// The scanner does not list the methods of a driver, the ways a client is
// created, cached or passed, or the names an application gives its handles. It
// follows definitions backwards from the receiver or callee of a call: names to
// what is assigned to them, members to the value they are read from, calls to
// what the called function returns or, for a method of a derived value, to that
// value, parameters to the arguments of the calls, and imports to the package.
// The result is a may-fact: one definition path from the package import to the
// value exists. What the call does is the decision model's question; the path
// is its evidence.

// storePackage is the query language a database client package speaks.
type storePackage struct {
	kind     string // candidate kind of a call on a value from the package
	contract string
}

// storePackages maps a package to its query language. A new driver of a known
// language is one entry; nothing else in the scanner names it.
var storePackages = map[string]storePackage{
	"mongodb": {"nosql_query_candidate", analysispacks.MongoDBDocumentContract},
}

const (
	maxOriginWork  = 1500
	maxOriginSteps = 14
	maxOriginDepth = 14
)

// originTrace is one backwards search from a receiver.
type originTrace struct {
	set   *moduleSet
	work  int
	seen  map[string]bool
	stack []analysis.Evidence
	pkg   string
	path  []analysis.Evidence
}

// namesStorePackage reports source text that names a database package as a
// module path. It is a cheap filter, not evidence: the search still has to
// reach the import.
func namesStorePackage(src []byte) bool {
	for pkg := range storePackages {
		if bytes.Contains(src, []byte("'"+pkg+"'")) || bytes.Contains(src, []byte("\""+pkg+"\"")) || bytes.Contains(src, []byte("`"+pkg+"`")) {
			return true
		}
	}
	return false
}

// findStorePackages sets storeActive when any JavaScript or TypeScript file of
// the target names a database package: the import may be in a file that is
// loaded only when a handler reaches it.
//
// An ordinary scan stops at the first match. A run receipt needs every
// candidate observed, so with a recorder the probe reads every file. The
// answer is the same either way.
func (s *moduleSet) findStorePackages() {
	for file := range s.allowed {
		if s.storeActive && s.inputs == nil {
			return
		}
		s.storeActive = s.probeStorePackage(file) || s.storeActive
	}
}

func (s *moduleSet) probeStorePackage(file string) bool {
	if m := s.modules[file]; m != nil {
		return namesStorePackage(m.src)
	}
	src, err := s.inputs.ReadFile(filepath.Join(s.root, filepath.FromSlash(file)), "source_store_probe")
	return err == nil && namesStorePackage(src)
}

// storeOrigin returns the database package a call's callee derives from, with
// the definition path as binding evidence. The path ends at the call.
func (s *moduleSet) storeOrigin(m *sourceModule, call *sitter.Node) (string, []analysis.Evidence) {
	if call == nil || call.Kind() != "call_expression" {
		return "", nil
	}
	fn := unwrapTS(call.ChildByFieldName("function"))
	if fn == nil || !s.storeActive {
		return "", nil
	}
	t := &originTrace{set: s, seen: map[string]bool{}}
	if !t.derive(m, fn, nil) {
		return "", nil
	}
	return t.pkg, append(t.path, m.evidence("sink_binding", call))
}

func (t *originTrace) push(m *sourceModule, n *sitter.Node) int {
	mark := len(t.stack)
	if n == nil {
		return mark
	}
	e := m.evidence("sink_binding", n)
	for _, old := range t.stack {
		if old.Span == e.Span {
			return mark
		}
	}
	t.stack = append(t.stack, e)
	return mark
}

// pushDefinition records the statement that gives n its place in the path: the
// declaration, assignment, return or class field it is written in.
func (t *originTrace) pushDefinition(m *sourceModule, n *sitter.Node) int {
	mark := len(t.stack)
	for p := n; p != nil; p = p.Parent() {
		switch p.Kind() {
		case "variable_declarator", "assignment_expression", "augmented_assignment_expression", "return_statement", "field_definition", "public_field_definition":
			t.push(m, p)
			return mark
		case "statement_block", "program", "class_body":
			return mark
		}
	}
	return mark
}

func (t *originTrace) found(pkg string) bool {
	t.pkg = pkg
	// The import comes first and the receiver last; the search ran backwards.
	for i := len(t.stack) - 1; i >= 0 && len(t.path) < maxOriginSteps; i-- {
		t.path = append(t.path, t.stack[i])
	}
	return true
}

func prepend(key string, fields []string) []string {
	return append([]string{key}, fields...)
}

func memberKey(n *sitter.Node, src []byte) (string, bool) {
	if n.Kind() == "member_expression" {
		if p := n.ChildByFieldName("property"); p != nil {
			return p.Utf8Text(src), true
		}
		return "", false
	}
	if key, ok := stringLiteral(n.ChildByFieldName("index"), src); ok {
		return key, true
	}
	return "", false
}

// derive reports whether the value at fields of expression n may come from a
// database package.
func (t *originTrace) derive(m *sourceModule, n *sitter.Node, fields []string) bool {
	n = unwrapTS(n)
	if n == nil || m == nil {
		return false
	}
	t.work++
	if t.work > maxOriginWork || len(fields) > maxOriginDepth {
		return false
	}
	key := m.file + ":" + strconv.Itoa(int(n.StartByte())) + ":" + strconv.Itoa(int(n.EndByte())) + ":" + strings.Join(fields, ".")
	if t.seen[key] {
		return false
	}
	t.seen[key] = true
	switch n.Kind() {
	case "await_expression", "spread_element":
		if n.NamedChildCount() == 1 {
			return t.derive(m, n.NamedChild(0), fields)
		}
	case "identifier", "shorthand_property_identifier":
		return t.name(m, n, fields)
	case "member_expression", "subscript_expression":
		obj := unwrapTS(n.ChildByFieldName("object"))
		if obj == nil {
			return false
		}
		key, ok := memberKey(n, m.src)
		if !ok {
			return t.derive(m, obj, nil)
		}
		if obj.Kind() == "this" {
			for _, r := range classMembers(m, enclosingClass(n), key) {
				mark := t.pushDefinition(r.m, r.n)
				if t.derive(r.m, r.n, fields) {
					return true
				}
				t.stack = t.stack[:mark]
			}
			return false
		}
		if obj.Kind() == "identifier" && globalObjectName(obj.Utf8Text(m.src)) && len(t.set.nameDefs(m, obj)) == 0 {
			return t.global(key, fields)
		}
		return t.derive(m, obj, prepend(key, fields))
	case "call_expression":
		return t.call(m, n, fields)
	case "new_expression":
		ctor := n.ChildByFieldName("constructor")
		if len(fields) > 0 {
			// A property of an instance of the application's own class.
			for _, c := range t.set.resolveRefs(m, ctor, nil, 0) {
				for _, r := range classMembers(c.m, instanceBody(c.n), fields[0]) {
					mark := t.pushDefinition(r.m, r.n)
					if t.derive(r.m, r.n, fields[1:]) {
						return true
					}
					t.stack = t.stack[:mark]
				}
			}
		}
		return t.derive(m, ctor, nil)
	case "object":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			p := n.NamedChild(i)
			switch p.Kind() {
			case "spread_element":
				if t.derive(m, p, fields) {
					return true
				}
			case "pair":
				k, v := p.ChildByFieldName("key"), p.ChildByFieldName("value")
				if k == nil || v == nil {
					continue
				}
				if len(fields) == 0 {
					if t.derive(m, v, nil) {
						return true
					}
				} else if strings.Trim(k.Utf8Text(m.src), `"'`) == fields[0] && t.derive(m, v, fields[1:]) {
					return true
				}
			case "shorthand_property_identifier":
				if len(fields) == 0 {
					if t.derive(m, p, nil) {
						return true
					}
				} else if p.Utf8Text(m.src) == fields[0] && t.derive(m, p, fields[1:]) {
					return true
				}
			}
		}
	case "array":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if t.derive(m, n.NamedChild(i), nil) {
				return true
			}
		}
	case "ternary_expression":
		return t.derive(m, n.ChildByFieldName("consequence"), fields) || t.derive(m, n.ChildByFieldName("alternative"), fields)
	case "binary_expression":
		if op := n.ChildByFieldName("operator"); op != nil {
			switch op.Utf8Text(m.src) {
			case "||", "??", "&&":
				return t.derive(m, n.ChildByFieldName("left"), fields) || t.derive(m, n.ChildByFieldName("right"), fields)
			}
		}
	case "assignment_expression", "augmented_assignment_expression":
		return t.derive(m, n.ChildByFieldName("right"), fields) || t.derive(m, n.ChildByFieldName("left"), fields)
	case "sequence_expression":
		if c := n.NamedChildCount(); c > 0 {
			return t.derive(m, n.NamedChild(c-1), fields)
		}
	}
	return false
}

func globalObjectName(name string) bool {
	return name == "globalThis" || name == "global"
}

// call is the value a call gives.
func (t *originTrace) call(m *sourceModule, n *sitter.Node, fields []string) bool {
	fn := unwrapTS(n.ChildByFieldName("function"))
	if fn == nil {
		return false
	}
	if path, ok := moduleLoad(m, n); ok {
		mark := t.push(m, n)
		defer func() { t.stack = t.stack[:mark] }()
		return t.module(m, path, "*", fields)
	}
	// A function of the repository gives what it returns.
	if fns := t.set.functionsOf(m, fn); len(fns) > 0 {
		for _, f := range fns {
			mark := t.pushDefinition(f.m, f.n)
			if t.returns(f.m, f.n, fields) {
				return true
			}
			t.stack = t.stack[:mark]
		}
		return false
	}
	if fn.Kind() == "member_expression" {
		obj, prop := fn.ChildByFieldName("object"), fn.ChildByFieldName("property")
		if obj != nil && prop != nil {
			switch prop.Utf8Text(m.src) {
			case "catch", "finally", "bind":
				// The same promise value, or the same function with its receiver fixed.
				return t.derive(m, obj, fields)
			}
		}
	}
	// A method or function of a derived value gives a derived value.
	return t.derive(m, fn, nil)
}

// moduleLoad is require('path') or import('path') with a literal path.
func moduleLoad(m *sourceModule, call *sitter.Node) (string, bool) {
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || args == nil || args.NamedChildCount() != 1 {
		return "", false
	}
	if fn.Kind() != "import" && (fn.Kind() != "identifier" || fn.Utf8Text(m.src) != "require" || topLevelBinding(m, "require")) {
		return "", false
	}
	return stringLiteral(args.NamedChild(0), m.src)
}

// module is the value of an export of a module path: a database package, or a
// module of the repository.
func (t *originTrace) module(m *sourceModule, path, name string, fields []string) bool {
	if _, ok := storePackages[path]; ok {
		return t.found(path)
	}
	for _, r := range t.set.importRefs(m, path, name, fields) {
		mark := t.pushDefinition(r.m, r.n)
		if t.derive(r.m, r.n, r.fields) {
			return true
		}
		t.stack = t.stack[:mark]
	}
	return false
}

// returns is what a function returns.
func (t *originTrace) returns(m *sourceModule, fn *sitter.Node, fields []string) bool {
	body := fn.ChildByFieldName("body")
	if body == nil {
		return false
	}
	if body.Kind() != "statement_block" {
		return t.derive(m, body, fields)
	}
	found := false
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if found || (n != body && scopeFunction(n)) {
			return
		}
		if n.Kind() == "return_statement" && n.NamedChildCount() == 1 {
			mark := t.push(m, n)
			if found = t.derive(m, n.NamedChild(0), fields); !found {
				t.stack = t.stack[:mark]
			}
			return
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	return found
}

// name follows an identifier to its definitions.
func (t *originTrace) name(m *sourceModule, id *sitter.Node, fields []string) bool {
	for _, d := range t.set.nameDefs(m, id) {
		mark := t.push(m, d.at)
		ok := false
		switch {
		case d.imp != nil:
			ok = t.module(m, d.imp.module, d.imp.name, fields)
		case d.param != nil:
			ok = t.argument(m, d.param, d.index, append(append([]string{}, d.ref.fields...), fields...))
		default:
			ok = t.derive(d.ref.m, d.ref.n, append(append([]string{}, d.ref.fields...), fields...))
		}
		if ok {
			return true
		}
		t.stack = t.stack[:mark]
	}
	return false
}

// global follows a property of the global object to every assignment of it.
func (t *originTrace) global(key string, fields []string) bool {
	for _, file := range t.set.moduleFiles() {
		m := t.set.modules[file]
		for _, a := range m.originIndex().assignments {
			left := a.ChildByFieldName("left")
			if left == nil || left.Kind() != "member_expression" {
				continue
			}
			obj, prop := left.ChildByFieldName("object"), left.ChildByFieldName("property")
			if obj == nil || prop == nil || obj.Kind() != "identifier" || !globalObjectName(obj.Utf8Text(m.src)) || prop.Utf8Text(m.src) != key {
				continue
			}
			mark := t.push(m, a)
			if t.derive(m, a.ChildByFieldName("right"), fields) {
				return true
			}
			t.stack = t.stack[:mark]
		}
	}
	return false
}

// argument follows parameter index of fn to the arguments it receives: at the
// calls of the function, or, for a callback, from the value whose method takes it.
func (t *originTrace) argument(m *sourceModule, fn *sitter.Node, index int, fields []string) bool {
	parent := fn.Parent()
	if parent != nil && parent.Kind() == "arguments" {
		call := parent.Parent()
		if call == nil || call.Kind() != "call_expression" {
			return false
		}
		callee := unwrapTS(call.ChildByFieldName("function"))
		position := -1
		for i := uint(0); i < parent.NamedChildCount(); i++ {
			if parent.NamedChild(i).Id() == fn.Id() {
				position = int(i)
			}
		}
		if callee == nil || position < 0 {
			return false
		}
		if isFunction(callee) {
			return false
		}
		if targets := t.set.functionsOf(m, callee); len(targets) > 0 {
			// A function of the repository calls its parameter with some arguments.
			for _, g := range targets {
				params := parameterPatterns(g.n)
				if position >= len(params) || params[position] == nil || params[position].Kind() != "identifier" {
					continue
				}
				name := params[position].Utf8Text(g.m.src)
				ok := false
				walkCalls(g.n.ChildByFieldName("body"), func(inner *sitter.Node) {
					f, args := inner.ChildByFieldName("function"), inner.ChildByFieldName("arguments")
					if ok || f == nil || args == nil || f.Kind() != "identifier" || f.Utf8Text(g.m.src) != name || uint(index) >= args.NamedChildCount() {
						return
					}
					ok = t.derive(g.m, args.NamedChild(uint(index)), fields)
				})
				if ok {
					return true
				}
			}
			return false
		}
		if callee.Kind() == "member_expression" {
			// A callback of a method of a derived value receives a derived value.
			return t.derive(m, callee.ChildByFieldName("object"), nil)
		}
		return false
	}
	if parent != nil && parent.Kind() == "call_expression" {
		// A function called where it is written receives the arguments written there.
		if args := parent.ChildByFieldName("arguments"); args != nil && uint(index) < args.NamedChildCount() {
			return t.derive(m, args.NamedChild(uint(index)), fields)
		}
		return false
	}
	name, constructor := callableName(m, fn)
	if name == "" {
		return false
	}
	plainFunction := fn.Kind() != "method_definition"
	for _, file := range t.set.moduleFiles() {
		cm := t.set.modules[file]
		sites := cm.originIndex().calls[name]
		// A module that imports the function under another name calls it by that name.
		for _, c := range cm.importedCallees() {
			if c.local == name {
				continue
			}
			for _, f := range t.set.functionTargets(cm, c.callee) {
				if f.m == m && f.n.Id() == fn.Id() {
					sites = append(sites[:len(sites):len(sites)], cm.originIndex().calls[c.local]...)
				}
			}
		}
		for _, site := range sites {
			// A class is constructed; a function may be called or constructed.
			if constructor != (site.Kind() == "new_expression") && !(plainFunction && !constructor) {
				continue
			}
			callee := unwrapTS(site.ChildByFieldName("function"))
			if site.Kind() == "new_expression" {
				callee = unwrapTS(site.ChildByFieldName("constructor"))
			}
			args := site.ChildByFieldName("arguments")
			if callee == nil || args == nil || uint(index) >= args.NamedChildCount() {
				continue
			}
			if callee.Kind() == "identifier" && site.Kind() != "new_expression" {
				// A plain name must resolve to this function; a method is matched by name.
				match := false
				for _, f := range t.set.functionsOf(cm, callee) {
					match = match || (f.m == m && f.n.Id() == fn.Id())
				}
				if !match {
					continue
				}
			}
			mark := t.push(cm, site)
			if t.derive(cm, args.NamedChild(uint(index)), fields) {
				return true
			}
			t.stack = t.stack[:mark]
		}
	}
	return false
}

func (m *sourceModule) originIndex() *originIndex {
	if m.origins != nil {
		return m.origins
	}
	idx := &originIndex{calls: map[string][]*sitter.Node{}, assigned: map[string][]*sitter.Node{}, importedFrom: -1}
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		switch n.Kind() {
		case "assignment_expression", "augmented_assignment_expression":
			idx.assignments = append(idx.assignments, n)
			if left := n.ChildByFieldName("left"); left != nil && left.Kind() == "identifier" {
				name := left.Utf8Text(m.src)
				idx.assigned[name] = append(idx.assigned[name], n)
			}
		case "call_expression", "new_expression":
			callee := n.ChildByFieldName("function")
			if n.Kind() == "new_expression" {
				callee = n.ChildByFieldName("constructor")
			}
			callee = unwrapTS(callee)
			if callee != nil && callee.Kind() == "member_expression" {
				callee = callee.ChildByFieldName("property")
			}
			if callee != nil && (callee.Kind() == "identifier" || callee.Kind() == "property_identifier") {
				name := callee.Utf8Text(m.src)
				idx.calls[name] = append(idx.calls[name], n)
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(m.tree.RootNode())
	m.origins = idx
	return idx
}
