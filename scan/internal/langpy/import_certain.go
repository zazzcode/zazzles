package langpy

import (
	"math"
	"reflect"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// A name can have several imports, as in if and else, or try and except. resolve takes the last
// one, and its function is followed. This file answers one more question where the value flow
// enters that function: can another import give other code? Then the entry has a gap, and the
// result of the function never counts as protected.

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

// certain reports that no other import on the way leads to other code of the project than what
// resolve gives for a name. A name that gives nothing of the project has nothing to follow.
func (s *pythonSet) certain(m *pythonModule, name string) bool {
	certain, known := m.certain[name]
	if !known {
		target, key := s.resolve(m, name, 0)
		certain = target == nil || s.leadsOnlyTo(pythonPlace{target, key}, pythonPlace{m, name}, map[pythonPlace]bool{})
		if m.certain == nil {
			m.certain = map[string]bool{}
		}
		m.certain[name] = certain
	}
	return certain
}

// certainFunction asks the same only of a name that gives a function.
func (s *pythonSet) certainFunction(m *pythonModule, name string) bool {
	target, key := s.resolve(m, name, 0)
	return target == nil || target.funcs[key] == nil || s.certain(m, name)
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
		replaced = min(replaced, blockOf(imp.node).StartByte())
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

// openDetail is what the gap of an uncertain import says, before the name.
const openDetail = "more than one import can give this name, the last one is followed: "

// importOpen returns the gap of a call, or of a name that is handed over, when another import can
// give another function, else nil. The function of the last import is followed all the same.
func (f *pythonFlow) importOpen(n, name *sitter.Node) *analysis.Gap {
	if f.set.certainFunction(f.module, pyText(f.module, name)) {
		return nil
	}
	return f.openGap(n, pyText(f.module, name))
}

// openGap returns the gap of a name with several imports. The entry shows it, also when no value
// gets there.
func (f *pythonFlow) openGap(n *sitter.Node, name string) *analysis.Gap {
	gap := f.gap("python_call_unresolved", openDetail+name, n)
	f.keepGaps([]analysis.Gap{gap})
	return &gap
}

// opened returns the function with the gap of an uncertain import, if there is one.
func (c *pythonBoundCallable) opened(gap *analysis.Gap) *pythonBoundCallable {
	if c == nil || gap == nil {
		return c
	}
	out := *c
	out.open = gap
	return &out
}

// withArguments adds to the result of a function the arguments that it does not hand back: the
// function of another import can. All else of the result stays as it is.
func withArguments(v pythonValue, arguments []pythonValue) pythonValue {
	back := v.deps
	v.deps = slices.Clone(back)
	for _, a := range arguments {
		v.configuration = parse.JoinConfiguration(v.configuration, a.configuration)
		for _, d := range a.deps {
			if !slices.ContainsFunc(back, func(have pythonDep) bool { return have.dep.Source.Span == d.dep.Source.Span }) {
				v.deps = append(v.deps, d)
			}
		}
	}
	return v
}

// openValue marks the result of a function that is not certain, with its fields. A protection and
// a check hold for that function only, and what a function that it hands back returns is not
// certain either.
func openValue(v pythonValue, gap *analysis.Gap, call analysis.Evidence) pythonValue {
	done := map[uintptr]map[string]pythonValue{} // dictionaries can share a value: each is marked once
	var mark func(pythonValue) pythonValue
	mark = func(v pythonValue) pythonValue {
		v = pyTransfer(pyProtect(v, "unknown"), call)
		for i := range v.deps {
			v.deps[i].dep.Transforms = nil // the pattern that a check of the function matched
		}
		v.guessed, v.regex = true, nil
		v.gaps = append(slices.Clone(v.gaps), *gap)
		v.callable = v.callable.opened(gap)
		if v.templateEscape != "" {
			v.templateEscape = "unknown"
		}
		if v.fields == nil {
			return v
		}
		at := reflect.ValueOf(v.fields).Pointer()
		fields, marked := done[at]
		if !marked {
			fields = make(map[string]pythonValue, len(v.fields))
			done[at] = fields
			for key, field := range v.fields {
				fields[key] = mark(field)
			}
		}
		v.fields = fields
		return v
	}
	return mark(v)
}

// unprotected marks the values that a template gets when its text or its settings are not certain.
func unprotected(locals map[string]pythonValue) {
	for key, v := range locals {
		locals[key] = pyProtect(v, "unknown")
	}
}
