package langpy

import (
	"maps"
	"reflect"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// An entry is read in two walks. The first one has the rules that were there before
// known_values.go and statement_calls.go, and its records stay. Where it meets code that the new
// rules read in another way, a second walk reads the entry again, with limits of its own, and
// adds what it finds. So code that is read now can take nothing from the code that was read
// before: no call of a limit, no place of a record.

// secondOnly reports that this is the second walk. In the first one it notes that there is
// something to read again.
func (f *pythonFlow) secondOnly() bool {
	if !f.route.second && f.set != nil {
		f.set.differs = true
	}
	return f.route.second
}

// decided tells whether a condition is decided, and how.
func (f *pythonFlow) decided(n *sitter.Node) (outcome, known bool) {
	outcome, known = f.constantCondition(n)
	if f.route.second {
		return outcome, known
	}
	was, folded := f.conditionBefore(n)
	if known != folded || known && outcome != was {
		f.secondOnly()
	}
	return was, folded
}

// conditionBefore decides a condition for the first walk. Every text of a constant counts as its
// value, also one that a call or a table gave.
func (f *pythonFlow) conditionBefore(n *sitter.Node) (bool, bool) {
	if outcome, known := f.methodCondition(n); known {
		return outcome, true
	}
	if n == nil {
		return false, false
	}
	// Only literal/closure comparisons and their Boolean combinations are folded.
	// Calls, request predicates and unknown bindings retain the existing may-paths.
	var allowed func(*sitter.Node) bool
	allowed = func(n *sitter.Node) bool {
		if n == nil {
			return false
		}
		switch n.Kind() {
		case "identifier":
			v, ok := f.env[pyText(f.module, n)]
			return ok && v.constant && !v.guessed
		case "string", "true", "false", "integer":
			return true
		case "comparison_operator", "boolean_operator", "not_operator":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				if !allowed(n.NamedChild(i)) {
					return false
				}
			}
			return true
		}
		return false
	}
	if !allowed(n) {
		return false, false
	}
	count := 0
	h := &pythonStatic{set: f.set, module: f.module, env: map[string]*pythonStaticValue{}, stack: map[string]bool{}, work: &count}
	for k, v := range f.env {
		if v.constant {
			h.env[k] = staticText(v.literal)
		}
	}
	v := h.eval(n)
	return staticTruth(v), v.known
}

// walkAgain reads the entry at this place of the report once more and adds what is new.
func (s *pythonSet) walkAgain(out *analysis.AnalysisReport, r pythonRoute, at int) {
	r.second = true
	again, writes := &analysis.AnalysisReport{}, maps.Clone(s.writes)
	func() {
		s.completeUses = 0
		defer func() {
			if cause := recover(); cause != nil {
				again.Uses = again.Uses[:min(s.completeUses, len(again.Uses))]
				gap := s.failed("following this entry again", cause, r.route.Registration)
				out.Gaps = append(out.Gaps, gap)
				out.Entries[at].Gaps = append(out.Entries[at].Gaps, gap)
			}
		}()
		s.analyze(again, r)
	}()
	s.writes = writes // as with a method, what it stores is not linked: that would change the record of a page
	for _, e := range again.Entries {
		for _, g := range e.Gaps {
			switch {
			case slices.Contains(out.Entries[at].Gaps, g):
			case uncertainImport(g):
				out.Entries[at].Gaps = append(out.Entries[at].Gaps, g)
			case g.Kind == "work_limit" && !slices.Contains(out.Gaps, g):
				out.Gaps = append(out.Gaps, g) // the entry says what the first walk left out
			}
		}
	}
	for _, u := range again.Uses {
		if !slices.ContainsFunc(out.Uses, func(o analysis.CandidateUse) bool {
			return sameWay(o, u) && (o.ID == u.ID || s.sameWithStar(o, u)) && bringsNothing(u, o)
		}) {
			u.Added = true
			out.Uses = append(out.Uses, u)
		}
	}
	s.completeUses = len(out.Uses)
}

// sameWithStar reports two records of one call that has a star before its function. The first walk
// has the call with the star, so only the end of the place is the same.
func (s *pythonSet) sameWithStar(a, b analysis.CandidateUse) bool {
	m := s.modules[b.Sink.Span.File]
	return m != nil && m.starred[uint(b.Sink.Span.EndByte)] != nil && a.Kind == b.Kind && a.Sink.Span.File == b.Sink.Span.File && a.Sink.Span.EndByte == b.Sink.Span.EndByte
}

// bringsNothing reports a record whose values another one has too, each on the same way.
func bringsNothing(u, by analysis.CandidateUse) bool {
	return !slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool {
		return !slices.ContainsFunc(by.Dependencies, func(o analysis.Dependency) bool { return reflect.DeepEqual(d, o) })
	})
}

// takeAdded takes the added records from this place on out of the report and returns them
// linked with all the others. The report is linked without them, so none of its records changes.
func (s *pythonSet) takeAdded(out *analysis.AnalysisReport, from int) []analysis.CandidateUse {
	old := func(u analysis.CandidateUse) bool { return !u.Added }
	if !slices.ContainsFunc(out.Uses[from:], func(u analysis.CandidateUse) bool { return u.Added }) {
		return nil
	}
	all := &analysis.AnalysisReport{Entries: out.Entries, InvocationContexts: out.InvocationContexts, Uses: slices.Clone(out.Uses[from:])}
	for i := range all.Uses {
		u := &all.Uses[i]
		u.Context, u.Gaps, u.Dependencies = slices.Clone(u.Context), slices.Clone(u.Gaps), slices.Clone(u.Dependencies)
		if u.XSS != nil {
			xss := *u.XSS
			u.XSS = &xss
		}
	}
	out.Uses = append(out.Uses[:from], slices.DeleteFunc(out.Uses[from:], func(u analysis.CandidateUse) bool { return u.Added })...)
	s.linkStorage(all)
	parse.AssembleXSSClaims(all)
	return slices.DeleteFunc(all.Uses, old)
}

// inSecondWalk is a noted call as the second walk runs it, with limits of that walk.
func (s *pythonSet) inSecondWalk(c notedCall) notedCall {
	f := c.flow.clone()
	f.route.second = true
	f.budget = s.methods.budget(budgetOf{f.invocation.ID, c.flow.budget.what, true})
	f.work = &f.budget.work
	f.stack, f.inputs = maps.Clone(f.stack), maps.Clone(f.inputs)
	f.entryGaps, f.configuredLogs, f.followed = &[]analysis.Gap{}, &parse.ConfiguredLogging{}, &wsgiFollowed{}
	c.flow = f
	return c
}

// budget returns the limits of a kind of calls, new ones when there are none.
func (m *followedMethods) budget(key budgetOf) *methodBudget {
	if m.budgets == nil {
		m.budgets = map[budgetOf]*methodBudget{}
	}
	if m.budgets[key] == nil {
		m.budgets[key] = &methodBudget{what: key.what}
	}
	return m.budgets[key]
}
