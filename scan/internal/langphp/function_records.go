package langphp

import (
	"fmt"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// recordPicker chooses the records of the roots that were read. A record of one entry at a
// call does not stand for another function's path to it: a protection holds for its own
// claim only. So a root gets its own record at a call unless each value of it starts at, or
// passes through, a place where a value of a record at that call starts (covered).
type recordPicker struct {
	existing map[string][]analysis.CandidateUse
	roots    map[string]*pickedRoot // by the id of the entry
	failed   []analysis.Gap
	// always are gaps that stay whether a root keeps a record or not: a function that the
	// flow of an entry stopped at and that was not read as a root.
	always []analysis.Gap
}

// pickedRoot is a root that was read: its function, its list and the gaps of the set that
// its flow left (a class that was not resolved, a limit).
type pickedRoot struct {
	span  analysis.Span
	key   string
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
	keep := func(g analysis.Gap) {
		if key := fmt.Sprintf("%s|%s|%v", g.Kind, g.Detail, g.At); !seen[key] {
			seen[key] = true
			out.Gaps = append(out.Gaps, g)
		}
	}
	for _, e := range scratch.Entries {
		root := p.roots[e.ID]
		if !kept[e.ID] {
			// A limit of a root's flow stays, also when the root keeps no record.
			for _, g := range rootGaps(root) {
				if g.Kind == "work_limit" {
					keep(g)
				}
			}
			continue
		}
		e.Function.HandedOver = imports(e.Function.HandedOver)
		out.Entries = append(out.Entries, e)
		for _, g := range rootGaps(root) {
			keep(g)
		}
	}
	for _, g := range p.always {
		keep(g)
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

// covered reports a record that adds no path: an earlier record of the same entry, or one
// each of whose values starts at, or passes through, a place where a value of another record
// at this call starts. That record reads these values as data from outside already. For a
// function, that place is its parameter, and a caller's value passes through it with the
// argument. A value that comes to the call through a property, a global or a static does not
// pass through such a place: its record stays.
func (p *recordPicker) covered(f foundRecord, taken []foundRecord) bool {
	for _, e := range p.existing[phpSinkKey(f.use)] {
		if e.EntryID == f.use.EntryID || passesThrough(f.use, e) {
			return true
		}
	}
	for _, t := range taken {
		if t.use.EntryID == f.use.EntryID || passesThrough(f.use, t.use) {
			return true
		}
	}
	return false
}

// passesThrough reports a record each of whose values starts at, or passes through, a place
// where a value from outside of the other record starts.
func passesThrough(u, by analysis.CandidateUse) bool {
	starts := map[[3]any]bool{}
	for _, d := range by.Dependencies {
		if d.Source.Kind == "input_source" {
			starts[phpPlaceKey(d.Source.Span)] = true
		}
	}
	if len(starts) == 0 || len(u.Dependencies) == 0 {
		return false
	}
	for _, d := range u.Dependencies {
		if !starts[phpPlaceKey(d.Source.Span)] && !slices.ContainsFunc(d.Transfers, func(e analysis.Evidence) bool { return starts[phpPlaceKey(e.Span)] }) {
			return false
		}
	}
	return true
}

func phpPlaceKey(at analysis.Span) [3]any { return [3]any{at.File, at.StartByte, at.EndByte} }

func rootGaps(root *pickedRoot) []analysis.Gap {
	if root == nil {
		return nil
	}
	return root.gaps
}

func inSpan(in, at analysis.Span) bool {
	return in.File == at.File && in.StartByte >= at.StartByte && in.EndByte <= at.EndByte
}
