package langpy

import (
	"fmt"
	"runtime"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// pythonStatementHook is nil outside tests. It sees every statement that is
// interpreted, so a test can fail in the middle of a module or an entry.
var pythonStatementHook func(*pythonModule, *sitter.Node)

// contain runs one step of the discovery in a module. A panic ends this step
// only: what it found before stays, and the report says that the rest is missing.
func (s *pythonSet) contain(step string, m *pythonModule, run func()) {
	defer func() {
		if cause := recover(); cause != nil {
			s.gaps = append(s.gaps, s.failed(step, cause, parse.Span(m.file, m.tree.RootNode())))
		}
	}()
	run()
}

// walkModule is pyWalk over a whole module, as one contained step.
func (s *pythonSet) walkModule(step string, m *pythonModule, visit func(*sitter.Node)) {
	s.contain(step, m, func() { pyWalk(m.tree.RootNode(), visit) })
}

// walkModuleScoped is walkModule with the scoped walk (pyWalkScoped).
func (s *pythonSet) walkModuleScoped(step string, m *pythonModule, visit func(*sitter.Node, string, pyPlace)) {
	s.contain(step, m, func() { pyWalkScoped(m.tree.RootNode(), visit) })
}

// analyzeEntry follows one entry. When that fails, the entry and its complete
// records stay, and both the entry and the report name the failure. again gets the entry, with its
// place in the report, when a second walk has something to read there.
func (s *pythonSet) analyzeEntry(out *analysis.AnalysisReport, r pythonRoute, again func(r pythonRoute, at int)) {
	entries := len(out.Entries)
	s.completeUses = len(out.Uses)
	defer func() {
		if cause := recover(); cause != nil {
			gap := s.failed("following this entry", cause, r.route.Registration)
			out.Uses = out.Uses[:s.completeUses]
			out.Gaps = append(out.Gaps, gap)
			if len(out.Entries) > entries {
				out.Entries[entries].Gaps = append(out.Entries[entries].Gaps, gap)
			}
		}
	}()
	if r.owner != nil && r.owner.doubt != nil {
		r.gaps = append(r.gaps[:len(r.gaps):len(r.gaps)], *r.owner.doubt)
	}
	s.differs = false
	s.analyze(out, r)
	if s.differs && !followMethodsOff {
		again(r, entries)
	}
}

// failed describes a caught panic by its kind. A panic value that is no runtime
// error can hold source text, so only its type is named.
func (s *pythonSet) failed(step string, cause any, at analysis.Span) analysis.Gap {
	// A summary that was being built looks complete to the next reader.
	s.summaries, s.witnessPlans = nil, nil
	kind := fmt.Sprintf("%T", cause)
	if err, ok := cause.(runtime.Error); ok {
		kind = err.Error()
	}
	return analysis.Gap{Kind: "python_analysis_failed", Detail: "Analysis stopped in " + step + ": " + kind, At: at}
}
