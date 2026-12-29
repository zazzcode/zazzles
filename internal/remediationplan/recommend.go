package remediationplan

import "slices"

// The rules of Recommend, in the order in which they are asked.
const (
	RuleNoPlan          = 1 // there is no ordered plan
	RuleOneStack        = 2 // merge the one stack
	RuleGoUp            = 3 // go on to Option B, which is credited with something
	RuleStopFirst       = 4 // stop at the first place, because Option B is credited with nothing
	RuleMigrationAlone  = 5 // as the two before, where no ordinary step stands below Option B
	RuleFork            = 6 // the option that leaves less open
	RuleNothingCompared = 7 // the numbers that decide were not worked out
)

// Recommendation is the answer of the first rule that fits, with the numbers that decided. Place is
// the part to go up to, "" when there is nothing to merge or nothing to recommend.
type Recommendation struct {
	Rule  int
	Place string
	// Credit is what the ordinary steps of Option B are credited with, for the three rules that ask it.
	Credit *Count
	// OptionA and OptionB are what each option of a fork leaves open.
	OptionA, OptionB *SeverityRow
	// NotJudged and NoSeverities say why a fork has no answer. NotJudged: an end was not judged with its
	// whole plan in place, so its count adds up credits or is not known. NoSeverities: both were judged,
	// and the severities of what each leaves open are not there.
	NotJudged, NoSeverities bool
}

// Recommend says how far up to merge, or which option of a fork. It is worked out and never saved, so
// no saved value can differ from it.
func Recommend(p Project) Recommendation {
	switch {
	case p.NoPlan != nil || p.Shape == ShapeNone:
		return Recommendation{Rule: RuleNoPlan}
	case p.Shape == ShapeOneStack:
		return Recommendation{Rule: RuleOneStack, Place: PlaceCommon}
	case p.Shape == ShapeFork:
		return recommendOption(p)
	}
	at := slices.IndexFunc(p.Parts, func(part Part) bool { return part.Place == PlaceOptionB })
	if at < 0 || p.Parts[at].Clears.Value == nil {
		return Recommendation{Rule: RuleNothingCompared}
	}
	r := Recommendation{Rule: RuleGoUp, Place: PlaceOptionB, Credit: &p.Parts[at].Clears}
	alone := p.Shape == ShapeMigrationAlone
	if *r.Credit.Value == 0 {
		r.Rule, r.Place = RuleStopFirst, PlaceOptionA
		if alone && !slices.ContainsFunc(p.Ends, func(e End) bool { return e.Place == PlaceOptionA }) {
			r.Place = ""
		}
	}
	if alone {
		r.Rule = RuleMigrationAlone
	}
	return r
}

// recommendOption compares what the two options of a fork leave open: critical first, then high, then
// all. Option A is the answer to a tie, because it leaves no line.
func recommendOption(p Project) Recommendation {
	if !p.judgedAt(PlaceOptionA) || !p.judgedAt(PlaceOptionB) {
		return Recommendation{Rule: RuleNothingCompared, NotJudged: true}
	}
	a, b := p.leftOpen(PlaceOptionA), p.leftOpen(PlaceOptionB)
	if a == nil || b == nil {
		return Recommendation{Rule: RuleNothingCompared, NoSeverities: true}
	}
	r := Recommendation{Rule: RuleFork, Place: PlaceOptionA, OptionA: a, OptionB: b}
	if slices.Compare([]int{b.Critical, b.High, b.Total()}, []int{a.Critical, a.High, a.Total()}) < 0 {
		r.Place = PlaceOptionB
	}
	return r
}

// judgedAt says whether an end was judged with its whole plan in place.
func (p Project) judgedAt(place string) bool {
	return slices.ContainsFunc(p.Ends, func(e End) bool { return e.Place == place && e.Cleared.Basis == BasisEvaluated })
}

// leftOpen gives the severities at an end, or nil.
func (p Project) leftOpen(place string) *SeverityRow {
	if p.Beside == nil {
		return nil
	}
	i := slices.IndexFunc(p.Beside.Severity, func(r SeverityRow) bool { return r.At == place })
	if i < 0 {
		return nil
	}
	return &p.Beside.Severity[i]
}
