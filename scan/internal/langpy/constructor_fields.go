package langpy

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// construction is a call that makes an object of a class.
type construction struct {
	module *pythonModule
	call   *sitter.Node
}

// addConstruction keeps Job(...) for the class and for the bases whose constructor it runs.
func (s *pythonSet) addConstruction(built map[string][]construction, m *pythonModule, name *sitter.Node) {
	d, ok := s.definition(m, name)
	if !ok || d.node.Kind() != "class_definition" {
		return
	}
	made := s.ownerOf(d)
	for _, class := range made.classes {
		if s.ownerOf(class).constructor() == made.constructor() {
			built[class.key()] = append(built[class.key()], construction{m, name.Parent()})
		}
	}
}

// constructor returns the key of __init__, or "" when the class has none of its own.
func (o *pythonOwner) constructor() string {
	if init := o.methods["__init__"]; init != nil {
		return pythonDefinition{init.module, init.fn}.key()
	}
	return ""
}

// constructorFields returns the fields that hold a value of whoever makes the object:
// self.host = host in __init__. A value that the project always gives as a constant is
// left out. Each field has the lines that show where its value comes from.
func (s *pythonSet) constructorFields(o *pythonOwner, built map[string][]construction) map[string][]analysis.Evidence {
	init := o.methods["__init__"]
	if init == nil {
		return nil
	}
	m, params := init.module, parameterNames(init.module, init.fn)
	assigned := map[string][]*sitter.Node{}
	for _, class := range o.classes {
		pyWalk(pyBody(class.node), func(n *sitter.Node) {
			left := n.ChildByFieldName("left")
			if (n.Kind() == "assignment" || n.Kind() == "augmented_assignment") && !declaresOnly(n) && left != nil && left.Kind() == "attribute" && pyText(class.module, left.ChildByFieldName("object")) == "self" {
				name := pyText(class.module, left.ChildByFieldName("attribute"))
				assigned[name] = append(assigned[name], n)
			}
		})
	}
	fields := map[string][]analysis.Evidence{}
	for name, places := range assigned {
		at := places[0]
		right := at.ChildByFieldName("right")
		if len(places) != 1 || right == nil || right.Kind() != "identifier" || !within(at, init.fn) {
			continue // a second assignment can change it
		}
		index := slices.Index(params, pyText(m, right))
		if index < 0 {
			continue
		}
		lines, outside := []analysis.Evidence{m.evidence("assignment", at)}, len(built[o.classes[0].key()]) == 0
		for _, c := range built[o.classes[0].key()] {
			if !fixedArgument(c, index-1, params[index]) {
				outside = true
				if len(lines) < 3 {
					lines = append(lines, c.module.evidence("constructor_call", c.call))
				}
			}
		}
		if outside {
			fields[name] = lines
		}
	}
	return fields
}

func within(n, outer *sitter.Node) bool {
	return n.StartByte() >= outer.StartByte() && n.EndByte() <= outer.EndByte() && n.Id() != outer.Id()
}

// parameterNames returns the parameters in their order; one with a star has its star.
func parameterNames(m *pythonModule, fn *sitter.Node) []string {
	var out []string
	params := fn.ChildByFieldName("parameters")
	for i := uint(0); params != nil && i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		if name := p.ChildByFieldName("name"); name != nil {
			p = name
		} else if p.Kind() == "typed_parameter" {
			p = p.NamedChild(0)
		}
		if p.Kind() != "comment" {
			out = append(out, pyText(m, p))
		}
	}
	return out
}

// fixedArgument reports a parameter that the call leaves out or gives a constant.
func fixedArgument(c construction, index int, name string) bool {
	args := c.call.ChildByFieldName("arguments")
	position := 0
	for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		switch a.Kind() {
		case "comment":
		case "list_splat", "dictionary_splat":
			return false
		case "keyword_argument":
			if pyText(c.module, a.ChildByFieldName("name")) == name {
				return fixedValue(c.module, a.ChildByFieldName("value"))
			}
		default:
			if position == index {
				return fixedValue(c.module, a)
			}
			position++
		}
	}
	return true
}

func fixedValue(m *pythonModule, n *sitter.Node) bool {
	switch n.Kind() {
	case "integer", "float", "true", "false", "none":
		return true
	}
	_, ok := pyStaticString(m, n)
	return ok
}
