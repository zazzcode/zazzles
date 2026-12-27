package langpy

import (
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

var pyMutatingCollectionMethods = map[string]bool{
	"add": true, "update": true, "append": true, "extend": true, "insert": true,
	"pop": true, "remove": true, "discard": true, "clear": true, "setdefault": true,
}

func pythonCollectionMutated(m *pythonModule, name string) bool {
	mutated := false
	pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
		if mutated {
			return
		}
		switch n.Kind() {
		case "assignment", "augmented_assignment", "delete_statement":
			left := n.ChildByFieldName("left")
			if left != nil && left.Kind() == "subscript" {
				if v := left.ChildByFieldName("value"); v != nil && v.Kind() == "identifier" && pyText(m, v) == name {
					mutated = true
				}
			}
		case "call":
			fn := n.ChildByFieldName("function")
			if fn != nil && fn.Kind() == "attribute" {
				obj, attr := fn.ChildByFieldName("object"), fn.ChildByFieldName("attribute")
				if obj != nil && attr != nil && obj.Kind() == "identifier" && pyText(m, obj) == name && pyMutatingCollectionMethods[pyText(m, attr)] {
					mutated = true
				}
			}
		}
	})
	return mutated
}

// pyConstantCollection reports a module-level list, tuple, set or dict (or a
// set/frozenset/tuple/list call of one) made only of string literals and never mutated.
func pyConstantCollection(m *pythonModule, name string) bool {
	trimmed := strings.TrimSpace(name)
	node := m.vars[trimmed]
	if node == nil || pythonReassigned(m, trimmed) || pythonCollectionMutated(m, trimmed) {
		return false
	}
	if node.Kind() == "call" {
		fn := pyText(m, node.ChildByFieldName("function"))
		args := pyArgs(node)
		if (fn != "set" && fn != "frozenset" && fn != "tuple" && fn != "list") || len(args) != 1 {
			return false
		}
		node = args[0]
	}
	switch node.Kind() {
	case "set", "list", "tuple":
		count := 0
		for i := uint(0); i < node.NamedChildCount(); i++ {
			c := node.NamedChild(i)
			if c.Kind() == "comment" {
				continue
			}
			if c.Kind() != "string" || stringHasInterpolation(c) {
				return false
			}
			count++
		}
		return count > 0
	case "dictionary":
		count := 0
		for i := uint(0); i < node.NamedChildCount(); i++ {
			c := node.NamedChild(i)
			if c.Kind() == "comment" {
				continue
			}
			if c.Kind() != "pair" {
				return false // dictionary_splat or non-pair leaves contents dynamic
			}
			key := c.ChildByFieldName("key")
			if key == nil || key.Kind() != "string" || stringHasInterpolation(key) {
				return false
			}
			count++
		}
		return count > 0
	}
	return false
}

func stringHasInterpolation(n *sitter.Node) bool {
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if n.NamedChild(i).Kind() == "interpolation" {
			return true
		}
	}
	return false
}

// fileDeclaration returns the assignment of the file that a name of the handler stands for, and
// nil when the handler has a value of its own under the name: a parameter, a local, or a name of
// a function around it. A value that is the text of the file under this name is still the file's.
func (f *pythonFlow) fileDeclaration(m *pythonModule, name string) *sitter.Node {
	name = strings.TrimSpace(name)
	if v, own := f.env[name]; m == f.module && own && v.file != name {
		return nil
	}
	return pyModuleVarDecl(m, name)
}

// fileCollection returns the declaration of a constant collection of the file (pyConstantCollection).
func (f *pythonFlow) fileCollection(name string) *sitter.Node {
	if !pyConstantCollection(f.module, name) {
		return nil
	}
	return f.fileDeclaration(f.module, name)
}

// fileBase returns the declaration of a constant path of the file (pyConstantPath).
func (f *pythonFlow) fileBase(m *pythonModule, name string) *sitter.Node {
	name = strings.TrimSpace(name)
	if m.vars[name] == nil || pythonReassigned(m, name) || !f.pyConstantPath(m, m.vars[name], 0) {
		return nil
	}
	return f.fileDeclaration(m, name)
}

// pyModuleVarDecl returns the full assignment node (`NAME = ...`) for a module constant.
func pyModuleVarDecl(m *pythonModule, name string) *sitter.Node {
	v := m.vars[strings.TrimSpace(name)]
	if v == nil {
		return nil
	}
	if p := v.Parent(); p != nil && p.Kind() == "assignment" {
		return p
	}
	return v
}

// safeSendDirectory reports a directory expression for send_from_directory that
// is neither request-derived nor built from a local helper call, such as a
// literal, module-level configuration attribute or app.config subscript.
func (f *pythonFlow) safeSendDirectory(m *pythonModule, n *sitter.Node) bool {
	if f.pyConstantPath(m, n, 0) {
		return true
	}
	v := f.quiet(n)
	if len(v.deps) > 0 || v.unnamed != nil || v.openConfig {
		return false // includes an open enclosing value carried by a local alias
	}
	uncertain := false
	pyWalk(n, func(c *sitter.Node) {
		// An unresolved receiver may have no known request dependencies.
		// Do not restore its framework guard through the fallback.
		if configReceiver(m, c) != nil && !f.pyConstantPath(m, c, 0) {
			uncertain = true
		}
		if c.Kind() == "call" {
			q := f.set.qualified(m, pyText(m, c.ChildByFieldName("function")))
			if !pyModeledPathCalls[q] && !pyPathObjectNames[q] {
				uncertain = true
			}
		}
	})
	return !uncertain
}

// configReceiver returns the object whose configuration is indexed.
func configReceiver(m *pythonModule, n *sitter.Node) *sitter.Node {
	if n.Kind() == "subscript" {
		if obj := unwrapped(pyField(n, "value")); obj != nil && obj.Kind() == "attribute" && pyText(m, pyField(obj, "attribute")) == "config" {
			return unwrapped(pyField(obj, "object"))
		}
	}
	return nil
}

// localBindingsAt returns the nearest function binding the identifier,
// including the function that reads it. A global resolves at file scope.
func (m *pythonModule) localBindingsAt(n *sitter.Node) []*sitter.Node {
	name := pyText(m, n)
	for p := scopeAround(n); p != nil; p = scopeAround(p) {
		if p.Kind() == "class_definition" {
			continue
		}
		bound, global := m.boundIn(p, name)
		if global {
			break
		}
		if len(bound) > 0 {
			return bound
		}
	}
	return nil
}

// fileFlaskApp checks the receiver at its use, including gap evidence
// that can come from a different function than the current flow.
func (f *pythonFlow) fileFlaskApp(m *pythonModule, n *sitter.Node) bool {
	if n == nil || n.Kind() != "identifier" {
		return false
	}
	for n != nil && n.Kind() == "identifier" {
		if bound := m.localBindingsAt(n); len(bound) > 0 {
			n = m.pathAlias(n, bound)
			continue
		}
		value := m.vars[pyText(m, n)]
		if value == nil || !f.fileBinding(m, n, value) {
			return false
		}
		n = unwrapped(value)
	}
	return n != nil && n.Kind() == "call" && f.set.qualified(m, pyText(m, unwrapped(pyField(n, "function")))) == "flask.Flask"
}

// pathAlias follows an earlier plain name assignment that dominates the
// read. A branch, loop mutation or capture with competing writes cannot
// establish application identity. Each alias step moves back in the file.
func (m *pythonModule) pathAlias(n *sitter.Node, bound []*sitter.Node) *sitter.Node {
	var last *sitter.Node
	for _, at := range bound {
		if at.Kind() != "assignment" || pyText(m, pyField(at, "left")) != pyText(m, n) {
			return nil
		}
		if at.EndByte() <= n.StartByte() && (last == nil || at.EndByte() > last.EndByte()) {
			last = at
		}
	}
	if last == nil || last.Parent() == nil || last.Parent().Kind() != "expression_statement" {
		return nil
	}
	block := last.Parent().Parent()
	for p := n.Parent(); p != nil; p = p.Parent() {
		if sameNode(p, block) {
			value := unwrapped(pyField(last, "right"))
			if value != nil && value.Kind() == "identifier" {
				return value
			}
			return nil
		}
		switch p.Kind() {
		case "function_definition", "lambda", "for_statement", "while_statement":
			if len(bound) > 1 {
				return nil
			}
		}
	}
	return nil
}

// fileBinding checks each step of an application alias. File initializers
// can refer only to earlier assignments, which also rules out cycles.
func (f *pythonFlow) fileBinding(m *pythonModule, n, value *sitter.Node) bool {
	name := pyText(m, n)
	if scopeAround(n) == nil && value.EndByte() > n.StartByte() {
		return false
	}
	if m == f.module && scopeAround(n) != nil {
		if _, local := f.env[name]; local {
			return false
		}
	}
	single := false
	for _, at := range m.bindingsIn(nil, name) {
		if inComprehension(at) {
			continue
		}
		switch at.Kind() {
		case "nonlocal_statement":
			continue // applies only to an enclosing function
		case "global_statement":
			if owner := scopeAround(at); owner != nil {
				if writes, _ := m.boundIn(owner, name); len(writes) > 0 {
					return false
				}
			}
		default:
			if single || !sameNode(at, value.Parent()) {
				return false
			}
			single = true
		}
	}
	return single
}

// pyConstantPath reports an expression built only from literals, __file__ and
// modeled path operations over those: a trusted base.
func (f *pythonFlow) pyConstantPath(m *pythonModule, n *sitter.Node, depth int) bool {
	if n == nil || depth > 6 {
		return false
	}
	switch n.Kind() {
	case "string":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() == "interpolation" && (c.NamedChildCount() == 0 || !f.pyConstantPath(m, c.NamedChild(0), depth+1)) {
				return false
			}
		}
		return true
	case "integer", "float":
		return true
	case "parenthesized_expression":
		return n.NamedChildCount() > 0 && f.pyConstantPath(m, n.NamedChild(0), depth+1)
	case "binary_operator":
		return f.pyConstantPath(m, n.ChildByFieldName("left"), depth+1) && f.pyConstantPath(m, n.ChildByFieldName("right"), depth+1)
	case "attribute":
		switch pyText(m, n.ChildByFieldName("attribute")) {
		case "parent", "name", "stem", "suffix", "sep":
			return f.pyConstantPath(m, n.ChildByFieldName("object"), depth+1) || strings.HasSuffix(pyText(m, n), "os.sep")
		}
		return false
	case "identifier":
		name := pyText(m, n)
		if name == "__file__" {
			return true
		}
		if _, local := f.env[name]; local {
			return false
		}
		if v := m.vars[name]; v != nil && !pythonReassigned(m, name) {
			return f.pyConstantPath(m, v, depth+1)
		}
		return false
	case "subscript":
		if !f.fileFlaskApp(m, configReceiver(m, n)) {
			return false
		}
		key := unwrapped(pyField(n, "subscript"))
		if key != nil && key.Kind() == "identifier" && m == f.module && scopeAround(key) != nil {
			if v, ok := f.env[pyText(m, key)]; ok {
				return v.constant && !v.unknown && len(v.deps) == 0
			}
			if len(m.localBindingsAt(key)) > 0 {
				return false
			}
		}
		return f.pyConstantPath(m, key, depth+1)
	case "call":
		q := f.set.qualified(m, pyText(m, n.ChildByFieldName("function")))
		if !pyModeledPathCalls[q] && !pyPathObjectNames[q] {
			return false
		}
		for _, a := range pyArgs(n) {
			if !f.pyConstantPath(m, a, depth+1) {
				return false
			}
		}
		return true
	}
	return false
}

// pythonPathGuards finds statements that dominate or enclose the call and
// mention a request-derived path value, and classifies each with AST polarity.
func (f *pythonFlow) pythonPathGuards(call *sitter.Node, u *analysis.CandidateUse, operand map[string]bool, info *parse.PathGuardInfo) ([]analysis.Evidence, []analysis.Evidence) {
	m := f.module
	lang := f.guardLang()
	scope := lang.Scope(call)
	type depNames struct {
		idx   int
		names map[string]bool
		list  []string
	}
	var all []depNames
	defs := map[string]string{}
	defNodes := map[string]*sitter.Node{}
	for i, d := range u.Dependencies {
		if d.SinkSlot != analysis.PathSlotFile {
			continue
		}
		names := map[string]bool{}
		for name := range operand {
			names[name] = true
		}
		for _, name := range parse.CommandDepNames(d) {
			names[name] = true
		}
		lang.Derive(scope, names, defs, defNodes)
		list := make([]string, 0, len(names))
		for name := range names {
			list = append(list, name)
		}
		sort.Strings(list)
		all = append(all, depNames{i, names, list})
	}
	var declEvidence []analysis.Evidence
	declSeen := map[int]bool{}
	collection := func(name string) bool {
		decl := f.fileCollection(name)
		if decl == nil {
			return false
		}
		if !declSeen[int(decl.StartByte())] {
			declSeen[int(decl.StartByte())] = true
			declEvidence = append(declEvidence, m.evidence("allowlist_definition", decl))
		}
		return true
	}
	baseConst := func(name string) bool {
		if decl := f.fileBase(m, name); decl != nil {
			if !declSeen[int(decl.StartByte())] {
				declSeen[int(decl.StartByte())] = true
				declEvidence = append(declEvidence, m.evidence("constant_base", decl))
			}
			return true
		}
		return false
	}
	var guards []analysis.Evidence
	seen := map[int]bool{}
	consider := func(kind string, polarity parse.GuardPolarity, cond, whole *sitter.Node, guardEnd uint) {
		if cond == nil || seen[int(whole.StartByte())] {
			return
		}
		text := pyText(m, cond)
		covered := map[int]bool{}
		var union []string
		for _, d := range all {
			if !parse.MentionsAny(text, d.list) || parse.PresenceOnlyCondition(text, d.list) {
				continue
			}
			var mentioned []string
			for _, name := range d.list {
				if parse.MentionsAny(text, []string{name}) {
					mentioned = append(mentioned, name)
				}
			}
			if lang.AssignedBetween(scope, guardEnd, call.StartByte(), mentioned) {
				continue
			}
			covered[d.idx] = true
			union = append(union, d.list...)
		}
		if len(covered) == 0 {
			return
		}
		seen[int(whole.StartByte())] = true
		class, rootContain := parse.ClassifyPathGuardAST(cond, m.src, polarity, union, defs, defNodes, collection, baseConst)
		if class == analysis.PathGuardPresenceOrType {
			return
		}
		ev := m.evidence(kind, whole)
		info.NoteWithMeta(ev, class, covered, rootContain)
		guards = append(guards, ev)
	}
	climb := func(start *sitter.Node) *sitter.Node {
		return lang.Climb(start, func(site parse.GuardSite) {
			consider(site.Kind, site.Polarity, site.Cond, site.Whole, site.End)
		})
	}
	helper := climb(call)
	sites := f.pyHelperCallSites(helper)
	if len(sites) > 1 {
		for _, site := range sites {
			before := len(guards)
			climb(site)
			siteEnforcing := false
			for _, g := range guards[before:] {
				if analysis.EnforcingPathGuard(info.Kinds[parse.GuardKey(g)]) {
					siteEnforcing = true
				}
			}
			if !siteEnforcing {
				info.AmbiguousCallers = true
			}
		}
	} else if len(sites) == 1 {
		climb(sites[0])
	}
	// Also attach verified import declaration for any terminating abort/HTTPException
	// used inside dominating guards so the model knows abort(403) does not fall through.
	for _, g := range guards {
		if n := parse.NodeAt(m.tree.RootNode(), g.Span.StartByte, g.Span.EndByte); n != nil {
			pyWalk(n, func(c *sitter.Node) {
				if c.Kind() == "call" {
					callee := pyText(m, c.ChildByFieldName("function"))
					switch f.qualified(callee) {
					case "flask.abort", "werkzeug.exceptions.abort", "sys.exit", "fastapi.HTTPException":
						root := strings.Split(callee, ".")[0]
						if imp, ok := m.imports[root]; ok && imp.node != nil && !declSeen[int(imp.node.StartByte())] {
							declSeen[int(imp.node.StartByte())] = true
							declEvidence = append(declEvidence, m.evidence("module_import", imp.node))
						}
					}
				}
			})
		}
	}
	return guards, declEvidence
}
