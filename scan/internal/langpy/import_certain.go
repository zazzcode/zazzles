package langpy

import (
	"math"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// A name can have several imports, as in if and else, or try and except. resolve takes the last
// one. This file answers one more question, only where the value flow enters the function of the
// project that a call names: is it certain that this import applies?

// addImport notes an import of a name. The last one is the import of the name, with the earlier
// ones behind it.
func (m *pythonModule) addImport(alias string, imp pythonImport) {
	if before, ok := m.imports[alias]; ok {
		imp.before = &before
	}
	m.imports[alias] = imp
}

// pythonPlace is a name of a module of the project.
type pythonPlace struct {
	module *pythonModule
	name   string
}

// certainFunction reports that no other import on the way leads to other code of the project than
// the function that resolve gives for a name. A name that gives no function has nothing to enter.
func (s *pythonSet) certainFunction(m *pythonModule, name string) bool {
	certain, known := m.certain[name]
	if !known {
		target, key := s.resolve(m, name, 0)
		certain = target == nil || target.funcs[key] == nil || s.leadsOnlyTo(pythonPlace{target, key}, pythonPlace{m, name}, map[pythonPlace]bool{})
		if m.certain == nil {
			m.certain = map[string]bool{}
		}
		m.certain[name] = certain
	}
	return certain
}

// leadsOnlyTo follows each import that can apply, and each place once. It stops at the first one
// that ends elsewhere. An import of a package ends nowhere in the project: resolve decides it.
func (s *pythonSet) leadsOnlyTo(want, at pythonPlace, seen map[pythonPlace]bool) bool {
	if seen[at] {
		return true
	}
	seen[at] = true
	root, rest, _ := strings.Cut(at.name, ".")
	last, ok := at.module.imports[root]
	if !ok {
		return at == want
	}
	replaced := uint(math.MaxUint) // an import from here on is replaced by a later one
	for imp := &last; imp != nil; imp = imp.before {
		types := onlyForTypes(at.module, imp.node)
		if imp.node.StartByte() >= replaced || types && imp != &last {
			continue
		}
		if to, ok := s.importedPlace(at.module, *imp, rest); ok && !s.leadsOnlyTo(want, to, seen) {
			return false
		}
		if types {
			continue
		}
		if block := blockOf(imp.node); block.Kind() == "module" {
			break
		} else if block.StartByte() < replaced {
			replaced = block.StartByte()
		}
	}
	return true
}

// blockOf returns the block in which a statement always runs: its own, or the one around a try
// when it stands in finally. The body of a with is a block of its own: what the with opens can
// end the body early and go on, as suppress(ImportError) does.
func blockOf(n *sitter.Node) *sitter.Node {
	block := n.Parent()
	for p := block.Parent(); p != nil && p.Kind() == "finally_clause"; p = block.Parent() {
		block = p.Parent().Parent()
	}
	return block
}

// onlyForTypes reports a statement in the body of if TYPE_CHECKING, which never runs.
func onlyForTypes(m *pythonModule, n *sitter.Node) bool {
	for p := n.Parent(); p != nil; n, p = p, p.Parent() {
		body, condition := p.ChildByFieldName("consequence"), unwrapped(p.ChildByFieldName("condition"))
		if body == nil || body.Id() != n.Id() || condition == nil {
			continue
		}
		if condition.Kind() == "attribute" {
			condition = condition.ChildByFieldName("attribute")
		}
		if condition.Kind() == "identifier" && pyText(m, condition) == "TYPE_CHECKING" {
			return true
		}
	}
	return false
}

// importedPlace returns what an import names in the project, as one step of resolve does.
func (s *pythonSet) importedPlace(m *pythonModule, imp pythonImport, rest string) (pythonPlace, bool) {
	if imp.name != "" {
		path := imp.module
		if !strings.HasSuffix(path, ".") {
			path += "."
		}
		if target := s.importModule(m, path+imp.name); target != nil {
			return pythonPlace{target, rest}, true
		}
	}
	target := s.importModule(m, imp.module)
	return pythonPlace{target, strings.Trim(imp.name+"."+rest, ".")}, target != nil
}

// importOpen leaves a gap at a call, or at a name that is handed over, whose function is not
// entered because another import can apply. The entry shows it, also when no value gets there.
func (f *pythonFlow) importOpen(n, name *sitter.Node) analysis.Gap {
	gap := f.gap("python_call_unresolved", "more than one import can give this name: "+pyText(f.module, name), n)
	f.keepGaps([]analysis.Gap{gap})
	return gap
}

// openCall is a call of a function that is not certain. Nothing that happens in the function is
// recorded. The value has all that the call was given, and what the function of the last import
// hands back, so that a request value that it reads is not lost. Nothing counts as protected.
// given are the values of the arguments by their nodes, so that they are read once.
func (f *pythonFlow) openCall(n *sitter.Node, given map[uintptr]pythonValue, all pythonValue) pythonValue {
	gap := f.importOpen(n, n.ChildByFieldName("function"))
	trying, read, followed, logs := f.trying, f.witnessValues, f.set.followed, f.configuredLogs
	f.trying, f.witnessValues, f.set.followed, f.configuredLogs = n.Id(), given, nil, &parse.ConfiguredLogging{}
	back := f.quiet(n)
	f.trying, f.witnessValues, f.set.followed, f.configuredLogs = trying, read, followed, logs
	back.deps = slices.DeleteFunc(slices.Clone(back.deps), func(d pythonDep) bool {
		return slices.ContainsFunc(all.deps, func(g pythonDep) bool { return g.dep.Source.Span == d.dep.Source.Span })
	})
	v := openValue(pyCombine(all, back), gap, f.module.evidence("call_argument_dependency", n), 0)
	v.others, v.replaced = nil, f.route.dispatch != nil && !fromRequestPath(v)
	return v
}

// openValue takes from a value, and from its fields, what only the code of the function shows.
func openValue(v pythonValue, gap analysis.Gap, call analysis.Evidence, depth int) pythonValue {
	v = pyTransfer(pyProtect(v, "unknown"), call)
	v.configuration = v.configuration.Transfer(call, analysis.ConfiguredUnknownContent)
	v.constant, v.literal, v.choices, v.rendered, v.unknown = false, "", nil, false, true
	v.gaps = append(slices.Clone(v.gaps), gap)
	if v.binding != wsgiItemBinding {
		v.callable = nil
	}
	if v.templateEscape != "" {
		v.templateEscape = "unknown"
	}
	fields := v.fields
	v.fields = nil
	for key, field := range fields {
		if depth < 8 {
			if v.fields == nil {
				v.fields = map[string]pythonValue{}
			}
			v.fields[key] = openValue(field, gap, call, depth+1)
		}
	}
	return v
}
