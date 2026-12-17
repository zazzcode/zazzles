package langjs

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A class that the project does not construct gets its values from outside too: run()
// reads this.dir, and constructor(dir) { this.dir = dir } keeps what somebody passes.

// constructorOf returns the constructor of the class around a method.
func constructorOf(m *sourceModule, fn *sitter.Node) *sitter.Node {
	for fn != nil && fn.Parent() != nil && fn.Parent().Kind() != "class_body" {
		if fn.Kind() != "arrow_function" && aFunction(fn) {
			return nil // this is another object here
		}
		fn = fn.Parent()
	}
	if fn == nil || fn.Parent() == nil {
		return nil
	}
	for _, r := range classMembers(m, fn.Parent(), "constructor") {
		if r.n.Kind() == "method_definition" {
			return r.n
		}
	}
	return nil
}

// keptParameter returns the parameter of a constructor that this.name holds.
func (s *moduleSet) keptParameter(m *sourceModule, constructor *sitter.Node, name string) *sitter.Node {
	var kept *sitter.Node
	for i, p := range parameterPatterns(constructor) {
		if p == nil || p.Kind() != "identifier" || s.holdsObject(m, parameterType(constructor, i)) {
			continue
		}
		text := p.Utf8Text(m.src)
		if text == name && memberParameter(p.Parent()) {
			return p
		}
		walkNodes(constructor.ChildByFieldName("body"), func(n *sitter.Node) {
			if kept != nil || n.Kind() != "assignment_expression" || textNode(n.ChildByFieldName("left"), m.src) != "this."+name {
				return
			}
			walkNodes(n.ChildByFieldName("right"), func(v *sitter.Node) {
				if v.Kind() == "identifier" && v.Utf8Text(m.src) == text {
					kept = p
				}
			})
		})
	}
	return kept
}

// memberParameter reports a parameter that TypeScript keeps as a member: private dir.
func memberParameter(p *sitter.Node) bool {
	for i := uint(0); i < p.ChildCount(); i++ {
		switch p.Child(i).Kind() {
		case "accessibility_modifier", "override_modifier", "readonly":
			return true
		}
	}
	return false
}

// holdsObject reports a declared type that is a class of the project or comes from a
// package. A framework passes such an object, as a service, and it is no outside value.
func (s *moduleSet) holdsObject(m *sourceModule, declared *sitter.Node) bool {
	if declared == nil {
		return false
	}
	for _, d := range s.nameDefs(m, declared) {
		if d.imp == nil {
			return instanceBodyOf(d.ref.n) != nil
		}
		refs := s.importRefs(m, d.imp.module, d.imp.name, nil)
		for _, r := range refs {
			if instanceBodyOf(r.n) != nil {
				return true
			}
		}
		return s.importModule(m, d.imp.module) == nil
	}
	return false
}

// readsConstructor reports a method that uses a value which its constructor keeps, in a
// class that the project does not construct.
func (x *rootSearch) readsConstructor(m *sourceModule, fn *sitter.Node) bool {
	constructor := constructorOf(m, fn)
	if constructor == nil || sameNode(constructor, fn) || !x.use(m, constructor).root {
		return false
	}
	found := false
	walkNodes(fn.ChildByFieldName("body"), func(n *sitter.Node) {
		if !found && n.Kind() == "member_expression" && n.ChildByFieldName("object").Kind() == "this" {
			found = x.set.keptParameter(m, constructor, textNode(n.ChildByFieldName("property"), m.src)) != nil
		}
	})
	return found
}

// fromConstructor is the value of this.dir in such a method.
func (f *flow) fromConstructor(n *sitter.Node) (value, bool) {
	x := f.outside
	if x == nil || n.Kind() != "member_expression" || n.ChildByFieldName("object").Kind() != "this" {
		return value{}, false
	}
	constructor := constructorOf(f.module, n)
	if constructor == nil || encloses(constructor, n) || !x.all && !x.use(f.module, constructor).root {
		return value{}, false
	}
	p := x.set.keptParameter(f.module, constructor, textNode(n.ChildByFieldName("property"), f.module.src))
	if p == nil {
		return value{}, false
	}
	if !x.all {
		f.context = append(f.context, f.module.evidence("helper_definition", constructor))
	}
	return f.transfer(value{deps: []analysis.Dependency{{Source: f.module.evidence("input_source", p), Transfers: []analysis.Evidence{}}}}, "property_read", n), true
}
