package langphp

import (
	"fmt"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// recordPicker chooses the records of the roots that were read. A record of one entry at a
// call does not stand for another function's path to it: a protection holds for its own
// claim only. So a root gets its own record at a call unless every value of it starts in,
// or passes through, the own code of a function that has a record there already.
type recordPicker struct {
	existing map[string][]analysis.CandidateUse
	roots    map[string]*pickedRoot // by the id of the entry
	failed   []analysis.Gap
	// always are gaps that stay whether a root keeps a record or not: a call that its flow
	// did not follow.
	always []analysis.Gap
	// around names the function nearest around a place (phpSet.functionAround), and
	// handlers the function of each entry that has a record already.
	around   func(analysis.Span) string
	handlers map[string]string
	places   map[analysis.Span]string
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

func newRecordPicker(out *analysis.AnalysisReport, around func(analysis.Span) string) *recordPicker {
	p := &recordPicker{existing: map[string][]analysis.CandidateUse{}, roots: map[string]*pickedRoot{}, around: around, handlers: map[string]string{}, places: map[analysis.Span]string{}}
	for _, u := range out.Uses {
		p.existing[phpSinkKey(u)] = append(p.existing[phpSinkKey(u)], u)
	}
	callables := map[string]analysis.Span{}
	for _, c := range out.Callables {
		callables[c.ID] = c.Definition.Span
	}
	for _, b := range out.DispatchBindings {
		if at, ok := callables[b.CallableID]; ok && p.handlers[b.EntryID] == "" {
			p.handlers[b.EntryID] = p.place(at)
		}
	}
	return p
}

// place is the function nearest around a place, or "" when it is not known.
func (p *recordPicker) place(at analysis.Span) string {
	if p.around == nil {
		return ""
	}
	if key, ok := p.places[at]; ok {
		return key
	}
	key := p.around(at)
	p.places[at] = key
	return key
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
// of a function through whose own code every value of this record comes: the record of
// that function already reads these values as data from outside.
func (p *recordPicker) covered(f foundRecord, taken []foundRecord) bool {
	for _, e := range p.existing[phpSinkKey(f.use)] {
		if e.EntryID == f.use.EntryID || p.passesThrough(f.use, p.handlers[e.EntryID]) {
			return true
		}
	}
	for _, t := range taken {
		if t.use.EntryID == f.use.EntryID || p.passesThrough(f.use, t.root.key) {
			return true
		}
	}
	return false
}

// passesThrough reports a record each of whose values starts in, or goes through, the own
// code of this function: not in a closure inside it, which has parameters of its own.
func (p *recordPicker) passesThrough(u analysis.CandidateUse, function string) bool {
	if function == "" || len(u.Dependencies) == 0 {
		return false
	}
	for _, d := range u.Dependencies {
		if p.place(d.Source.Span) != function && !slices.ContainsFunc(d.Transfers, func(e analysis.Evidence) bool { return p.place(e.Span) == function }) {
			return false
		}
	}
	return true
}

func rootGaps(root *pickedRoot) []analysis.Gap {
	if root == nil {
		return nil
	}
	return root.gaps
}

func inSpan(in, at analysis.Span) bool {
	return in.File == at.File && in.StartByte >= at.StartByte && in.EndByte <= at.EndByte
}
