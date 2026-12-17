package langjs

import (
	"cmp"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// recordsPerCall is the number of functions that can each give a record at one dangerous
// call. Each has its own callers, so one record says nothing about the values of another.
// Above it, a gap counts the functions that were left out.
const recordsPerCall = 4

// recordPicker chooses the records of the functions that were read. A record of one entry
// at a call does not stand for another function's path to it: a protection holds for its
// own claim only. So an entry gets its own record at a call unless each value of it takes
// the same way to the call as a value of a record there, from a parameter where that
// record's own entry takes outside data (covered). The same rule holds in Python and PHP.
type recordPicker struct {
	existing map[string][]analysis.CandidateUse
	found    []foundRecord
	ids      map[string]bool
	// claims are, by entry, the parameters where its flow takes data from outside by claim:
	// those of a root, and of a handler whose framework is not known.
	claims map[string]map[placeKey]bool
}

type foundRecord struct {
	use analysis.CandidateUse
	// phase 0 is a root or a known entry, 1 a function read for a call that no read way
	// came to; round is the step up in which it was read, the nearest first; outside is set
	// when the call stands outside of the function read.
	phase, round int
	outside      bool
	n            int // the order in which it was found
}

func newRecordPicker(out *analysis.AnalysisReport) *recordPicker {
	p := &recordPicker{existing: map[string][]analysis.CandidateUse{}, ids: map[string]bool{}, claims: map[string]map[placeKey]bool{}}
	for _, u := range out.Uses {
		p.existing[dangerousCall(u)] = append(p.existing[dangerousCall(u)], u)
	}
	return p
}

// add notes a record that a read gave. A function read again gives its records again.
func (p *recordPicker) add(u analysis.CandidateUse, phase, round int, outside bool) {
	id := u.ID + "|" + dangerousCall(u)
	if p.ids[id] {
		return
	}
	p.ids[id] = true
	p.found = append(p.found, foundRecord{use: u, phase: phase, round: round, outside: outside, n: len(p.found)})
}

// claim notes the parameters where an entry takes outside data by claim.
func (p *recordPicker) claim(entry string, inputs []analysis.InputBinding) {
	if p.claims[entry] == nil {
		p.claims[entry] = map[placeKey]bool{}
	}
	for _, input := range inputs {
		for _, e := range input.Origin.Evidence {
			p.claims[entry][spanPlace(e.Span)] = true
		}
	}
}

// overCap is a call at which more functions than recordsPerCall have a record.
type overCap struct {
	left   int           // the functions left out
	others int           // the routes and functions that keep a record there
	at     analysis.Span // the place of the call
}

// commit returns the chosen records in the order in which they were found, and the calls
// over the cap.
func (p *recordPicker) commit() ([]analysis.CandidateUse, map[string]*overCap) {
	order := slices.Clone(p.found)
	slices.SortStableFunc(order, func(a, b foundRecord) int {
		return cmp.Or(cmp.Compare(a.phase, b.phase), cmp.Compare(a.round, b.round), cmp.Compare(boolInt(a.outside), boolInt(b.outside)), cmp.Compare(a.n, b.n))
	})
	taken, over := map[string][]foundRecord{}, map[string]*overCap{}
	chosen := map[int]bool{}
	for _, f := range order {
		key := dangerousCall(f.use)
		if p.covered(f, taken[key]) {
			continue
		}
		if len(taken[key]) >= recordsPerCall {
			if over[key] == nil {
				over[key] = &overCap{others: len(taken[key]) + len(p.existing[key]), at: taken[key][0].use.Sink.Span}
			}
			over[key].left++
			continue
		}
		taken[key] = append(taken[key], f)
		chosen[f.n] = true
	}
	var out []analysis.CandidateUse
	for _, f := range p.found {
		if chosen[f.n] {
			out = append(out, f.use)
		}
	}
	return out, over
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// covered reports a record that adds no path: an earlier record of the same entry, or one
// each of whose values takes the same way to the call as a value of another entry's record
// there, from a parameter where that record's entry takes outside data by claim (sameWay).
// That parameter holds outside data whatever its callers give: the other record is the raw
// way. A read of the request does not cover across entries, also when it stands in a shared
// helper: code before it, such as a check in one of two functions that call the helper,
// protects one way only. A value that comes to the call another way may meet other code:
// its record stays.
func (p *recordPicker) covered(f foundRecord, taken []foundRecord) bool {
	for _, e := range p.existing[dangerousCall(f.use)] {
		if e.EntryID == f.use.EntryID || p.sameWay(f.use, e) {
			return true
		}
	}
	for _, t := range taken {
		if t.use.EntryID == f.use.EntryID || p.sameWay(f.use, t.use) {
			return true
		}
	}
	return false
}

// sameWay reports a record each of whose values starts at a parameter where the other
// record's entry takes data from outside by claim, or passes it, and then takes the same
// transfers to the call as that record's value from there.
func (p *recordPicker) sameWay(u, by analysis.CandidateUse) bool {
	var starts []analysis.Dependency
	for _, d := range by.Dependencies {
		if d.Source.Kind == "input_source" && p.claims[by.EntryID][spanPlace(d.Source.Span)] {
			starts = append(starts, d)
		}
	}
	if len(starts) == 0 || len(u.Dependencies) == 0 {
		return false
	}
	for _, d := range u.Dependencies {
		if !slices.ContainsFunc(starts, func(b analysis.Dependency) bool { return sameWayFrom(d, b) }) {
			return false
		}
	}
	return true
}

// sameWayFrom reports a value d that starts at the start of b, or passes it, with the same
// transfers after that place as b. A transfer at that place itself, such as the argument
// that fills the parameter where b starts, is not a step after it.
func sameWayFrom(d, b analysis.Dependency) bool {
	start := spanPlace(b.Source.Span)
	after := func(ts []analysis.Evidence) []analysis.Evidence {
		for len(ts) > 0 && spanPlace(ts[0].Span) == start {
			ts = ts[1:]
		}
		return ts
	}
	way := after(b.Transfers)
	if spanPlace(d.Source.Span) == start && sameTransfers(after(d.Transfers), way) {
		return true
	}
	for i, e := range d.Transfers {
		if spanPlace(e.Span) == start && sameTransfers(after(d.Transfers[i:]), way) {
			return true
		}
	}
	return false
}

func sameTransfers(a, b []analysis.Evidence) bool {
	return slices.EqualFunc(a, b, func(x, y analysis.Evidence) bool {
		return x.Kind == y.Kind && spanPlace(x.Span) == spanPlace(y.Span)
	})
}

func inSpan(in, at analysis.Span) bool {
	return in.File == at.File && in.StartByte >= at.StartByte && in.EndByte <= at.EndByte
}
