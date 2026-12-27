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
// before: no call of a limit, no place of a record. All routes are read by the first walk before
// the second one starts, so the first never sees a record that is added.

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

// laterWalk is a route to read again, with the ID of its entry.
type laterWalk struct {
	route pythonRoute
	entry string
}

// analyzeRoute is analyzeEntry for a route. All routes share one report, so the second walk of
// each waits until the first one has read them all (secondWalks).
func (s *pythonSet) analyzeRoute(out *analysis.AnalysisReport, r pythonRoute) {
	s.analyzeEntry(out, r, func(r pythonRoute, at int) {
		s.again = append(s.again, laterWalk{r, out.Entries[at].ID})
	})
}

// secondWalks reads the noted routes again, when every record of the first walk is there and
// linked. The added records are linked with a copy of the others, so none of those changes.
func (s *pythonSet) secondWalks(out *analysis.AnalysisReport) error {
	files, gaps, uses := map[string]bool{}, len(s.gaps), len(out.Uses)
	for _, file := range s.text.Files() {
		files[file] = true
	}
	for _, w := range s.again {
		if at := slices.IndexFunc(out.Entries, func(e analysis.EntryPoint) bool { return e.ID == w.entry }); at >= 0 {
			s.added = append(s.added, s.walkAgain(out, s.unlinked, w.route, at)...)
		}
	}
	for _, g := range s.gaps[gaps:] {
		if g.Kind == "work_limit" || g.Kind == "python_analysis_failed" {
			out.Gaps = append(out.Gaps, g)
		}
	}
	if len(s.added) == 0 {
		return nil
	}
	link := func(uses []analysis.CandidateUse) []analysis.CandidateUse {
		part := &analysis.AnalysisReport{Entries: out.Entries, InvocationContexts: out.InvocationContexts, Uses: uses}
		s.linkStorage(part)
		parse.AssembleXSSClaims(part)
		return part.Uses
	}
	// The scripts of a page that only the second walk found have entries of their own.
	if err := s.browserTemplates(out, files); err != nil {
		return err
	}
	scripts := link(slices.Clone(out.Uses[uses:]))
	added := slices.DeleteFunc(link(append(s.unlinked, s.added...)), func(u analysis.CandidateUse) bool { return !u.Added })
	out.Uses = slices.Concat(out.Uses[:uses], scripts, added)
	return nil
}

// walkAgain reads the entry at this place of the report once more and returns the records that
// are not among the old ones. What else the walk leaves behind is not seen by a first walk.
func (s *pythonSet) walkAgain(out *analysis.AnalysisReport, old []analysis.CandidateUse, r pythonRoute, at int) (added []analysis.CandidateUse) {
	r.second = true
	again, writes, followed := &analysis.AnalysisReport{}, maps.Clone(s.writes), s.followed
	s.followed = nil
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
	s.followed = followed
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
		known := func(o analysis.CandidateUse) bool {
			return sameWay(o, u) && (o.ID == u.ID || s.sameWithStar(o, u)) && bringsNothing(u, o)
		}
		if !slices.ContainsFunc(old, known) && !slices.ContainsFunc(added, known) {
			u.Added = true
			added = append(added, u)
		}
	}
	return added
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

// copyUses copies records, so that linking changes only one of the two.
func copyUses(uses []analysis.CandidateUse) []analysis.CandidateUse {
	uses = slices.Clone(uses)
	for i := range uses {
		u := &uses[i]
		u.Context, u.Gaps, u.Dependencies = slices.Clone(u.Context), slices.Clone(u.Gaps), slices.Clone(u.Dependencies)
		if u.XSS != nil {
			xss := *u.XSS
			u.XSS = &xss
		}
	}
	return uses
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
