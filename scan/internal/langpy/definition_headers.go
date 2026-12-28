package langpy

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// readHeader reads what a def or a class in a handler computes where it stands, whether it is
// used later or not: its decorators, base classes and default values, each like any other
// expression at that place.
func (f *pythonFlow) readHeader(n *sitter.Node) {
	if n == nil {
		return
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
	parameters := n.ChildByFieldName("parameters")
	for i := uint(0); parameters != nil && i < parameters.NamedChildCount(); i++ {
		f.readHere(parameters.NamedChild(i).ChildByFieldName("value"))
	}
}

// defaultValue returns the default value of a parameter in the call that h reads. That of a function
// of the handler is read with the names and the path of the def, so its operations have the same
// records as those that readRest finds there, however often the function is called.
func (h *pythonFlow) defaultValue(callable *pythonBoundCallable, p *sitter.Node) pythonValue {
	value := p.ChildByFieldName("value")
	if callable.made == nil {
		return h.eval(value)
	}
	def, at := callable.made.clone(), h.clone()
	at.env, at.imports, at.context, at.guards = def.env, def.imports, def.context, def.guards
	at.holds, at.path, at.depth, at.gaps = def.holds, def.path, def.depth, def.gaps
	v := at.eval(value)
	h.mergeGuards(at)
	h.context = pythonMergeEvidence(h.context, at.context)
	h.gaps = pythonMergeGaps(h.gaps, at.gaps)
	return v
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

// readHere reads an expression for its value, its sources and its names. The records of the calls
// in it come from readRest, once and with its limits, so here the calls count as not read. What
// this enters has a limit of its own and takes none from the statements around it.
func (f *pythonFlow) readHere(n *sitter.Node) pythonValue {
	followed, uses := f.set.followed, f.set.completeUses
	defer func() { f.set.followed, f.set.completeUses = followed, uses }()
	f.set.followed = nil
	quiet := f.clone()
	quiet.report = &analysis.AnalysisReport{}
	if f.report != nil {
		quiet.report.InvocationContexts = f.report.InvocationContexts // a source is an input of the entry
	}
	quiet.repeats, quiet.read, quiet.configuredLogs = true, nil, &parse.ConfiguredLogging{}
	quiet.work, quiet.lateWork = f.headerWork, f.headerWork
	v := quiet.eval(n)
	v.gaps = pythonMergeGaps(v.gaps, quiet.guardGaps(v)) // of a call that gets the value first
	return v
}
