package langpy

import sitter "github.com/tree-sitter/go-tree-sitter"

// readHeader reads what a def or a class in a handler computes where it stands, whether it is
// used later or not: its decorators, base classes and default values, each like any other
// expression at that place. A call of the function gets the default values from here.
func (f *pythonFlow) readHeader(n *sitter.Node) map[uintptr]pythonValue {
	if n == nil {
		return nil
	}
	for _, mark := range decorators(n) {
		f.readHere(mark)
	}
	if bases := n.ChildByFieldName("superclasses"); bases != nil {
		for i := uint(0); i < bases.NamedChildCount(); i++ {
			base := bases.NamedChild(i)
			if base.Kind() == "keyword_argument" {
				base = base.ChildByFieldName("value")
			}
			f.readHere(base)
		}
	}
	defaults := map[uintptr]pythonValue{}
	parameters := n.ChildByFieldName("parameters")
	for i := uint(0); parameters != nil && i < parameters.NamedChildCount(); i++ {
		p := parameters.NamedChild(i)
		if value := p.ChildByFieldName("value"); value != nil {
			defaults[p.Id()] = f.readHere(value)
		}
	}
	return defaults
}

// readTarget reads what an assignment computes to find the place that it sets: thing and key in
// thing[key].x = 1. A plain name is set without being read.
func (f *pythonFlow) readTarget(n *sitter.Node) {
	switch {
	case n == nil || n.Kind() == "identifier":
	case n.Kind() == "attribute":
		f.readHere(n.ChildByFieldName("object"))
	case n.Kind() == "subscript":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			f.readHere(n.NamedChild(i))
		}
	default:
		for i := uint(0); i < n.NamedChildCount(); i++ {
			f.readTarget(n.NamedChild(i))
		}
	}
}

// readHere reads an expression with a limit of its own for the helper calls in it, so that it
// takes none from the statements around it.
func (f *pythonFlow) readHere(n *sitter.Node) pythonValue {
	work, late := f.work, f.lateWork
	defer func() { f.work, f.lateWork = work, late }()
	f.work, f.lateWork = f.headerWork, f.headerWork
	return f.eval(n)
}
