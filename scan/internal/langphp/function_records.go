package langphp

import (
	"fmt"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// recordPicker chooses the records of the roots that were read. A record of one entry at a
// call does not stand for another function's path to it: a protection holds for its own
// claim only. So a root gets its own record at a call unless a record there already starts
// in it, or its path passes through a root that has one.
type recordPicker struct {
	existing map[string][]analysis.CandidateUse
	roots    map[string]*pickedRoot // by the id of the entry
	failed   []analysis.Gap
}

// pickedRoot is a root that was read: its function, its list and the gaps of the set that
// its flow left (a class that was not resolved, a limit).
type pickedRoot struct {
	span  analysis.Span
	phase int
	gaps  []analysis.Gap
}

type foundRecord struct {
	root  *pickedRoot
	use   analysis.CandidateUse
	index int // in the report of the roots
	order int // 2 * the list, and one more when the call stands outside of the root
}

func newRecordPicker(out *analysis.AnalysisReport) *recordPicker {
	p := &recordPicker{existing: map[string][]analysis.CandidateUse{}, roots: map[string]*pickedRoot{}}
	for _, u := range out.Uses {
		p.existing[phpSinkKey(u)] = append(p.existing[phpSinkKey(u)], u)
	}
	return p
}

// commit moves the chosen records into the report, with their entries and the gaps of
// their roots. A failure is always kept.
func (p *recordPicker) commit(out, scratch *analysis.AnalysisReport, imports func([]analysis.Evidence) []analysis.Evidence) {
	var found []foundRecord
	for i, u := range scratch.Uses {
		root := p.roots[u.EntryID]
		if root == nil || !slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return d.Source.Kind == "input_source" }) {
			continue
		}
		order := 2 * root.phase
		if !inSpan(u.Sink.Span, root.span) {
			order++
		}
		found = append(found, foundRecord{root, u, i, order})
	}
	slices.SortStableFunc(found, func(a, b foundRecord) int { return a.order - b.order })
	taken, over, kept, chosen := map[string][]foundRecord{}, map[string]int{}, map[string]bool{}, map[int]bool{}
	for _, f := range found {
		key := phpSinkKey(f.use)
		if p.covered(f, taken[key]) {
			continue
		}
		if len(taken[key]) >= recordsPerCall {
			over[key]++
			continue
		}
		taken[key] = append(taken[key], f)
		kept[f.use.EntryID], chosen[f.index] = true, true
	}
	// The report keeps the order in which the roots were read.
	for _, i := range slices.Sorted(maps.Keys(chosen)) {
		out.Uses = append(out.Uses, scratch.Uses[i])
	}
	seen := map[string]bool{}
	for _, e := range scratch.Entries {
		if !kept[e.ID] {
			continue
		}
		e.Function.HandedOver = imports(e.Function.HandedOver)
		out.Entries = append(out.Entries, e)
		for _, g := range p.roots[e.ID].gaps {
			if key := fmt.Sprintf("%s|%s|%v", g.Kind, g.Detail, g.At); !seen[key] {
				seen[key] = true
				out.Gaps = append(out.Gaps, g)
			}
		}
	}
	for _, r := range scratch.Registrations {
		if kept[r.EntryID] {
			out.Registrations = append(out.Registrations, r)
		}
	}
	callables := map[string]bool{}
	for _, b := range scratch.DispatchBindings {
		if kept[b.EntryID] {
			out.DispatchBindings = append(out.DispatchBindings, b)
			callables[b.CallableID] = true
		}
	}
	for _, c := range scratch.Callables {
		if callables[c.ID] {
			out.Callables = append(out.Callables, c)
		}
	}
	for _, c := range scratch.InvocationContexts {
		if kept[c.EntryID] {
			out.InvocationContexts = append(out.InvocationContexts, c)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(over)) {
		out.Gaps = append(out.Gaps, analysis.Gap{Kind: "work_limit", Detail: fmt.Sprintf("%d more functions that the project does not call reach this dangerous call; each of %d others has a record", over[key], recordsPerCall), At: taken[key][0].use.Sink.Span})
	}
	out.Gaps = append(out.Gaps, p.failed...)
}

// covered reports a record that adds no path: an earlier record of the same entry, one
// whose values start in this root, or one of a root that this path goes through.
func (p *recordPicker) covered(f foundRecord, taken []foundRecord) bool {
	for _, e := range p.existing[phpSinkKey(f.use)] {
		if e.EntryID == f.use.EntryID || startsIn(e, f.root.span) {
			return true
		}
	}
	for _, t := range taken {
		if t.use.EntryID == f.use.EntryID || startsIn(t.use, f.root.span) || passesThrough(f.use, t.root.span) {
			return true
		}
	}
	return false
}

// startsIn reports a record whose values come from this place.
func startsIn(u analysis.CandidateUse, at analysis.Span) bool {
	return slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return inSpan(d.Source.Span, at) })
}

// passesThrough reports a record whose values go through this place on their way.
func passesThrough(u analysis.CandidateUse, at analysis.Span) bool {
	return slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool {
		return slices.ContainsFunc(d.Transfers, func(e analysis.Evidence) bool { return inSpan(e.Span, at) })
	})
}

func inSpan(in, at analysis.Span) bool {
	return in.File == at.File && in.StartByte >= at.StartByte && in.EndByte <= at.EndByte
}
