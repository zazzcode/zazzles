package langjs

import (
	"cmp"
	"fmt"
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
	next     int // the order of the next record found
	// claims are, by entry, the parameters where its flow takes data from outside by claim:
	// those of a root, and of a handler whose framework is not known.
	claims map[string]map[placeKey]bool
	// function reports an entry that the search made: only the records of a function entry
	// are charged to the budget, the records of a known entry are those of its handler.
	function func(entry string) bool
	// spent is the text of the evidence of the records of function entries that may be
	// kept, by entry and in all (all); charged are their entry and call. overBudget counts
	// the records left out by the budget, the first of them at overAt.
	spent      map[string]int
	all        int
	charged    map[string]bool
	places     map[string]int // the number of records found at a call (pageCallPlace)
	overBudget int
	overAt     analysis.Span
	dropped    map[string]bool // the calls of the records left out by the budget
	// question is set while a function that the language calls is read for the question of
	// its origin alone: its records count in the cap of recordsPerCall (commit).
	question bool
	// uncovered is set while the call's own function is read beside the functions that the
	// language calls, because a caller of it is not covered by them (coveredByLanguage).
	uncovered bool
}

// The budget of the evidence of the records that the search takes, in bytes of text: per
// entry, and for a scan. Past either, a record is left out and counted in the gap of the
// limits (finish). One exported function with 2,100 dangerous calls gave 2,100 records,
// each with the whole function: 4.7 GB (pull request 284). They are variables so that a
// test can lower them.
var (
	maxEntryEvidence = 1 << 20
	maxScanEvidence  = 16 << 20
)

// evidenceText is the text of the evidence of a record. The code around an earlier value is a part of the function, which the record
// has already.
func evidenceText(u analysis.CandidateUse) int {
	n := len(u.Sink.Text)
	for _, e := range u.Context {
		if e.Kind != analysis.PageValueBefore && e.Kind != analysis.PageValueCode {
			n += len(e.Text)
		}
	}
	for _, d := range u.Dependencies {
		n += len(d.Source.Text)
		for _, e := range d.Transfers {
			n += len(e.Text)
		}
	}
	return n
}

type foundRecord struct {
	use analysis.CandidateUse
	// phase 0 is a root or a known entry, 1 a function read for a call that no read way
	// came to; round is the step up in which it was read, the nearest first; outside is set
	// when the call stands outside of the function read.
	phase, round int
	outside      bool
	n            int // the order in which it was found
	size         int // the text charged to the budget for it
	question     bool
	uncovered    bool // read because a caller is not covered (recordPicker.uncovered)
}

func newRecordPicker(out *analysis.AnalysisReport, function func(entry string) bool) *recordPicker {
	p := &recordPicker{existing: map[string][]analysis.CandidateUse{}, ids: map[string]bool{}, claims: map[string]map[placeKey]bool{}, function: function, spent: map[string]int{}, charged: map[string]bool{}, places: map[string]int{}, dropped: map[string]bool{}}
	for _, u := range out.Uses {
		p.existing[dangerousCall(u)] = append(p.existing[dangerousCall(u)], u)
	}
	return p
}

// add notes a record that a read gave, within the budget of evidence. A function read
// again gives its records again. Only what can be kept is charged: not a record of an
// entry that has one at the call in the report already (commit leaves it out), nor a second
// record of an entry at one call, nor a record of a known entry. What a read takes back
// (remove) is given back.
func (p *recordPicker) add(u analysis.CandidateUse, phase, round int, outside bool) {
	id := u.ID + "|" + dangerousCall(u)
	if p.ids[id] {
		return
	}
	p.ids[id] = true
	call := dangerousCall(u)
	if slices.ContainsFunc(p.existing[call], func(e analysis.CandidateUse) bool { return e.EntryID == u.EntryID }) {
		return // covered: commit would leave it out
	}
	f := foundRecord{use: u, phase: phase, round: round, outside: outside, question: p.question, uncovered: p.uncovered}
	if at := u.EntryID + "|" + call; p.function(u.EntryID) && !p.charged[at] {
		f.size = evidenceText(u)
		for room := p.places[pageCallPlace(u)] == 0 && f.size <= min(maxEntryEvidence, maxScanEvidence); room; {
			switch {
			case p.spent[u.EntryID]+f.size > maxEntryEvidence:
				room = p.giveWay(u.EntryID)
			case p.all+f.size > maxScanEvidence:
				room = p.giveWay("")
			default:
				room = false
			}
		}
		if p.spent[u.EntryID]+f.size > maxEntryEvidence || p.all+f.size > maxScanEvidence {
			p.leftOut(u)
			return
		}
		p.charged[at] = true
		p.spent[u.EntryID] += f.size
		p.all += f.size
	}
	p.places[pageCallPlace(u)]++
	f.n = p.next
	p.found = append(p.found, f)
	p.next++
}

// pageCallPlace is the page call of a record about an earlier value, and of the records beside it: one entry, one place.
func pageCallPlace(u analysis.CandidateUse) string {
	return u.EntryID + "|" + operationPlace(u)
}

// operationPlace is the dangerous call of a record without the value that the record is about: one page call has a record for each value.
func operationPlace(u analysis.CandidateUse) string {
	return fmt.Sprintf("%s|%s:%d-%d", u.Kind, u.Sink.Span.File, u.Sink.Span.StartByte, u.Sink.Span.EndByte)
}

// giveWay takes back the last record about an earlier value whose page call has another record, for a call that has none. One page call
// has a record for each value, and they would use the budget of the other calls. entry limits it to one entry, "" does not.
func (p *recordPicker) giveWay(entry string) bool {
	for _, f := range slices.Backward(p.found) {
		if _, _, earlier := analysis.EarlierValue(f.use); earlier && f.size > 0 && (entry == "" || f.use.EntryID == entry) && p.places[pageCallPlace(f.use)] > 1 {
			p.remove(func(g foundRecord) bool { return g.n == f.n })
			p.leftOut(f.use)
			return true
		}
	}
	return false
}

// leftOut counts a record that the budget leaves out.
func (p *recordPicker) leftOut(u analysis.CandidateUse) {
	if p.overBudget++; p.overBudget == 1 {
		p.overAt = u.Sink.Span
	}
	p.dropped[dangerousCall(u)] = true
}

// remove takes back the records found that drop reports, and gives back their text.
func (p *recordPicker) remove(drop func(foundRecord) bool) {
	p.found = slices.DeleteFunc(p.found, func(f foundRecord) bool {
		if !drop(f) {
			return false
		}
		p.places[pageCallPlace(f.use)]--
		if f.size > 0 {
			p.spent[f.use.EntryID] -= f.size
			p.all -= f.size
			delete(p.charged, f.use.EntryID+"|"+dangerousCall(f.use))
		}
		return true
	})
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
// over the cap. A record of a function read for a call that no read way came to (phase 1)
// is outside the cap: it is the call's own function, which says why the way was not read,
// as "has 40 callers". It is not counted with the functions that the cap leaves out. The
// records of the functions that the language calls, read for the question of their origin
// alone, are in the cap: a helper that ten callbacks call gets four records and the gap.
func (p *recordPicker) commit() ([]analysis.CandidateUse, map[string]*overCap) {
	order := slices.Clone(p.found)
	slices.SortStableFunc(order, func(a, b foundRecord) int {
		return cmp.Or(cmp.Compare(a.phase, b.phase), cmp.Compare(a.round, b.round), cmp.Compare(boolInt(a.outside), boolInt(b.outside)), cmp.Compare(a.n, b.n))
	})
	taken, own, over := map[string][]foundRecord{}, map[string][]foundRecord{}, map[string]*overCap{}
	chosen := map[int]bool{}
	for _, f := range order {
		key := dangerousCall(f.use)
		if p.covered(f, append(slices.Clip(taken[key]), own[key]...)) {
			continue
		}
		if f.phase == 1 && !f.question {
			own[key] = append(own[key], f)
			chosen[f.n] = true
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
		// The record under a helper whose callers no callback covers lists the calls that
		// the callback records do not show: neither covers the other (pull request 332).
		if t.use.EntryID == f.use.EntryID || p.sameWay(f.use, t.use) && !f.uncovered && !t.uncovered {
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
