package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
)

// A settled path is one that the files decide before a request arrives. Only the forms below are
// read. Any other form, and any name with a binding that is not read, leaves the path open, and an
// open path gets no protection from the framework.

// pyNameRead is what a name stands for where it is read: the statements that can have given it its
// value. There are none when that is not known.
type pyNameRead struct {
	bound []*sitter.Node
	scope *sitter.Node // the function that binds it, nil for the file
	own   bool         // the function that binds it is also the one that reads it
}

// nameAt finds the binding of a name by the scopes of Python: a comprehension, the function that
// reads it, a function around that one, the file. A class is no scope of its methods, but a default
// of a method is read in it.
func (f *pythonFlow) nameAt(m *pythonModule, n *sitter.Node) pyNameRead {
	name, own := pyText(m, n), true
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "list_comprehension", "set_comprehension", "dictionary_comprehension", "generator_expression":
			for i := uint(0); i < p.NamedChildCount(); i++ {
				if c := p.NamedChild(i); c.Kind() == "for_in_clause" && namesIn(m, c.ChildByFieldName("left"), name) > 0 {
					return pyNameRead{}
				}
			}
		case "class_definition":
			if own && len(m.bindingsByScope(name).in[p.Id()]) > 0 {
				return pyNameRead{}
			}
		case "function_definition", "lambda":
			if spans(p.ChildByFieldName("parameters"), n) {
				continue // a default is read where the function is defined
			}
			bound, global := m.boundIn(p, name)
			switch {
			case global:
				return pyNameRead{bound: f.fileBindings(m, name)}
			case len(bound) > 0 && own:
				return pyNameRead{m.reachingBinding(p, n, bound), p, true}
			case len(bound) > 0:
				return pyNameRead{bound, p, false}
			}
			own = false
		case "module":
			if p.Id() != m.tree.RootNode().Id() {
				return pyNameRead{} // a call that was parsed without its star (called_names.go): its scopes are not known
			}
		}
	}
	return pyNameRead{bound: f.fileBindings(m, name)}
}

// fileBindings returns what binds a name at the top of the file. There is nothing when a function
// can bind it too, because that can happen during a request.
func (f *pythonFlow) fileBindings(m *pythonModule, name string) []*sitter.Node {
	var out []*sitter.Node
	if writes := f.set.functionWrites(); writes["set:"+m.file+":"+name] || writes["set:"+m.file+":"] {
		return nil
	}
	for _, at := range m.bindingsIn(nil, name) {
		switch at.Kind() {
		case "nonlocal_statement": // never a name of the file
		case "global_statement":
			if fn := scopeAround(at); fn != nil {
				if writes, _ := m.boundIn(fn, name); len(writes) > 0 {
					return nil
				}
			}
		default:
			if !inComprehension(at) && (len(out) == 0 || !sameNode(out[len(out)-1], at)) {
				out = append(out, at) // a binding before a star stands in the list twice
			}
		}
	}
	for _, star := range m.stars {
		if len(out) > 0 && star.node.StartByte() > out[0].StartByte() && f.set.rebinds(m, star, name, onlyValue(out) != nil) {
			out = append(out, star.node)
		}
	}
	return out
}

// assignment reports name = value as a statement of its own.
func assignment(at *sitter.Node) bool {
	return at.Kind() == "assignment" && at.Parent().Kind() == "expression_statement"
}

// onlyValue returns the value of the one binding of a name when that is an assignment.
func onlyValue(bound []*sitter.Node) *sitter.Node {
	if len(bound) == 1 && assignment(bound[0]) {
		return bound[0].ChildByFieldName("right")
	}
	return nil
}

// spans reports that n is outer or a part of it.
func spans(outer, n *sitter.Node) bool {
	return outer != nil && n.StartByte() >= outer.StartByte() && n.EndByte() <= outer.EndByte()
}

// reachingBinding returns the parameter or the assignment of fn that alone gives a name its value
// at n: the last one before n, in a block around n. It returns nothing when something else than a
// parameter or a plain assignment binds the name, or when a loop around n can bring a later value.
func (m *pythonModule) reachingBinding(fn, n *sitter.Node, bound []*sitter.Node) []*sitter.Node {
	params := fn.ChildByFieldName("parameters")
	var last *sitter.Node
	for _, at := range bound {
		if !spans(params, at) && !assignment(at) {
			return nil
		}
		if at.EndByte() <= n.StartByte() && (last == nil || at.StartByte() > last.StartByte()) {
			last = at
		}
	}
	if last == nil {
		return nil
	}
	block := fn
	if !spans(params, last) {
		block = last.Parent().Parent()
	}
	for p := n.Parent(); p != nil; p = p.Parent() {
		if sameNode(p, block) {
			return []*sitter.Node{last}
		}
		if p.Kind() == "for_statement" || p.Kind() == "while_statement" {
			for _, at := range bound {
				if spans(p, at) {
					return nil
				}
			}
		}
	}
	return nil
}

// settledPath reports an expression that is made only of texts, of names that the file binds, of
// constants of other files of the project, and of the configuration of the application under a
// settled key. Code at the top of a file runs before any request. given holds the parameters of the
// function around n whose argument is settled.
func (f *pythonFlow) settledPath(m *pythonModule, n *sitter.Node, depth int, given map[string]bool) bool {
	if n == nil || depth > 6 {
		return false
	}
	switch n.Kind() {
	case "true", "false", "none":
		return true
	case "concatenated_string":
		return f.settledParts(m, n, depth+1, given)
	case "identifier":
		name := pyText(m, n)
		if name == "__file__" || name == "__name__" {
			return true
		}
		read := f.nameAt(m, n)
		if len(read.bound) == 0 || read.scope == nil {
			return len(read.bound) > 0
		}
		if !read.own {
			given = nil // they are not the arguments of the function around
		}
		if value := onlyValue(read.bound); value != nil {
			return f.settledPath(m, value, depth+1, given)
		}
		return read.scope.Kind() == "function_definition" && given[name] && f.set.onlyCalled(pythonDefinition{m, read.scope})
	case "subscript":
		return f.application(m, configured(m, n), depth+1, false) && f.settledPath(m, n.ChildByFieldName("subscript"), depth+1, given)
	case "attribute":
		if target, key := f.importedName(m, n); target != nil && target.vars[key] != nil {
			return len(f.fileBindings(target, key)) > 0
		}
		switch name := pyText(m, n.ChildByFieldName("attribute")); name {
		case "root_path", "static_folder", "instance_path":
			// Flask joins static_folder from root_path at each read.
			writes := f.set.functionWrites()
			return !writes["attribute:"+name] && !(name == "static_folder" && writes["attribute:root_path"]) && f.application(m, n.ChildByFieldName("object"), depth+1, true)
		}
	}
	parts, read := f.pathParts(m, n)
	for _, part := range parts {
		read = read && (part.Kind() == "comment" || f.settledPath(m, part, depth+1, given))
	}
	return read
}

// settledParts reports that each text of adjacent texts, or each argument of a call, is settled.
func (f *pythonFlow) settledParts(m *pythonModule, n *sitter.Node, depth int, given map[string]bool) bool {
	for i := uint(0); i < n.NamedChildCount(); i++ {
		part := n.NamedChild(i)
		if part.Kind() == "keyword_argument" {
			part = part.ChildByFieldName("value")
		}
		if part.Kind() != "comment" && !f.settledPath(m, part, depth, given) {
			return false
		}
	}
	return true
}

// configured returns app of app.config[key]. The key of a[k, l] is a pair, which is not read.
func configured(m *pythonModule, n *sitter.Node) *sitter.Node {
	config := unwrapped(n.ChildByFieldName("value"))
	if pyText(m, config.ChildByFieldName("attribute")) != "config" || n.NamedChildCount() != 2 {
		return nil
	}
	return config.ChildByFieldName("object")
}

// importedName returns the file of the project, and the name in it, that a name or a chain of names
// stands for when it starts with an import at the top of this file.
func (f *pythonFlow) importedName(m *pythonModule, n *sitter.Node) (*pythonModule, string) {
	start := leftmostName(n)
	if start == nil {
		return nil, ""
	}
	read := f.nameAt(m, start)
	if _, same := m.importedBy(read.bound, pyText(m, start)); read.scope != nil || len(read.bound) == 0 || !same {
		return nil, ""
	}
	return f.set.resolve(m, pyText(m, n), 0)
}

// importedAs returns the name of a package's object, such as os.path.join, that a name or a chain
// of names stands for at its place.
func (f *pythonFlow) importedAs(m *pythonModule, n *sitter.Node) string {
	if target, _ := f.importedName(m, unwrapped(n)); target == nil {
		return ""
	}
	return f.set.qualified(m, pyText(m, unwrapped(n)))
}

// application reports a name of the Flask application: the one binding of the name is
// flask.Flask(...), or another such name, also in another file, or it is flask.current_app. The
// arguments of that call decide its folders, so for a folder each of them has to be settled.
func (f *pythonFlow) application(m *pythonModule, n *sitter.Node, depth int, folder bool) bool {
	n = unwrapped(n)
	if n == nil || depth > 6 {
		return false
	}
	if q := f.importedAs(m, n); q != "" {
		return q == "flask.current_app"
	}
	bound := f.nameAt(m, n).bound
	if target, key := f.importedName(m, n); target != nil {
		m, bound = target, f.fileBindings(target, key)
	}
	made := unwrapped(onlyValue(bound))
	if made == nil || made.Kind() != "call" {
		return f.application(m, made, depth+1, folder)
	}
	return f.importedAs(m, made.ChildByFieldName("function")) == "flask.Flask" &&
		(!folder || f.settledParts(m, made.ChildByFieldName("arguments"), depth+1, nil))
}

// fileApplication reports a name that the file itself sets, once, to flask.Flask(...).
func (f *pythonFlow) fileApplication(m *pythonModule, n *sitter.Node) bool {
	made := m.vars[pyText(m, n)]
	return made != nil && made.Kind() == "call" && f.application(m, n, 0, false)
}
