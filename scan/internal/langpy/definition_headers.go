package langpy

import (
	"slices"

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
// records as those that readRest finds there, however often the function is called. The limit of
// nested calls and the imports are those of the call.
func (h *pythonFlow) defaultValue(callable *pythonBoundCallable, p *sitter.Node) pythonValue {
	value := p.ChildByFieldName("value")
	if callable.made == nil {
		return h.eval(value)
	}
	def, at := callable.made.clone(), h.clone()
	at.env, at.context, at.guards = def.env, def.context, def.guards
	at.holds, at.path, at.gaps = def.holds, def.path, def.gaps // holds: a log record names the conditions of the def
	v := at.eval(value)
	h.mergeGuards(at)
	// The conditions around the def do not hold for what follows the call: only what the default adds does.
	added := slices.DeleteFunc(slices.Clone(at.context), func(e analysis.Evidence) bool { return slices.Contains(def.context, e) })
	h.context = pythonMergeEvidence(h.context, added)
	h.gaps = pythonMergeGaps(h.gaps, at.gaps) // of a call in the default that is not followed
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

// readAside reads an expression whose value goes on to a place that is not followed. The value is
// not joined to the result there, where its limits would hide what is known of the other values:
// a gap of the entry names the place.
func (f *pythonFlow) readAside(n *sitter.Node) {
	if len(f.readHere(n).deps) > 0 {
		f.keepGaps([]analysis.Gap{f.gap("python_value_unresolved", "The value of an unpacked mapping or a called expression is not followed", n)})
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
	quiet.repeats, quiet.read = true, nil
	quiet.configuredLogs = &parse.ConfiguredLogging{} // the log records of the entry come from readRest
	quiet.work, quiet.lateWork = f.headerWork, f.headerWork
	return quiet.eval(n)
}
