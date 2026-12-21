package report

import (
	"fmt"
	"sort"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type htmlTypePill struct {
	ID, Label, Tone                                                                      string
	Count, PoorPractice, Review, Potential, Protected, Confirmed, Exposed, NotApplicable int
	// Named is the worst outcome, which gives the tone, with the number of its
	// records. Vulnerable and Exposed have one priority, so a pill with both
	// names both. Others counts the records whose outcome is not named.
	Named  string
	Others int
}

func rowTypePills(items []htmlItem) []htmlTypePill {
	indexes := map[string]int{}
	pills := []htmlTypePill{}
	for _, item := range items {
		for _, id := range item.Finding.TypeIDs {
			i, ok := indexes[id]
			if !ok {
				i = len(pills)
				indexes[id] = i
				pills = append(pills, htmlTypePill{ID: id, Label: findingTypesByID[id].Label})
			}
			p := &pills[i]
			p.Count++
			status := item.Finding.Status
			if id == "input-validation" {
				status = "needs_evidence"
				c, a := item.Use.Completeness, item.Use.Assessment
				if c != nil && c.ClaimKind == "validation" && a.Status == "completed" && a.Answers["validation"] == "sufficient" && len(a.BlockingGaps) == 0 && item.Finding.Status == "protected_for_claim" {
					status = "protected_for_claim"
				} else if c != nil && c.ClaimKind == "validation" && a.Status == "completed" && a.Answers["validation"] == "insufficient" && len(a.BlockingGaps) == 0 && item.Finding.Status == "poor_practice" {
					status = "poor_practice"
				}
			}
			// A potential issue is a Review that the pill counts apart. A status
			// outside the list reads as Review.
			outcome, _, _ := scanmeaning.FinalStatus(status)
			switch {
			case status == "supported_potential":
				p.Potential++
			case outcome == analysis.OutcomeConfirmed:
				p.Confirmed++
			case outcome == analysis.OutcomeExposed:
				p.Exposed++
			case outcome == analysis.OutcomePoorPractice:
				p.PoorPractice++
			case outcome == analysis.OutcomeProtected:
				p.Protected++
			case outcome == analysis.OutcomeNotApplicable:
				p.NotApplicable++
			default:
				p.Review++
			}
		}
	}
	// The words and the tone are those of the worst outcome, as on the
	// category of a card: one record with another result does not turn a
	// pill with a confirmed result into Review.
	for i := range pills {
		p := &pills[i]
		counts := p.Counts()
		worst := analysis.OutcomeNotApplicable
		for n, o := range scanmeaning.Outcomes() {
			if counts[n].N > 0 && scanmeaning.Worst(worst, o) == o {
				worst = o
			}
		}
		p.Others = p.Count
		var named []string
		for n, o := range scanmeaning.Outcomes() {
			if counts[n].N > 0 && (o == worst || scanmeaning.Also(worst, o)) {
				named = append(named, fmt.Sprintf("%s (%d)", strings.ToLower(o.Column()), counts[n].N))
				p.Others -= counts[n].N
			}
		}
		p.Named, p.Tone = strings.Join(named, " · "), pillTone(worst)
	}
	sort.Slice(pills, func(i, j int) bool { return pills[i].Label < pills[j].Label })
	return pills
}

// Counts lists the records of a pill by outcome, in column order. A potential
// issue is a Review.
func (p htmlTypePill) Counts() []outcomeCount {
	return outcomeCounts(analysis.OutcomeCounts{Vulnerable: p.Confirmed, Exposed: p.Exposed, PoorPractice: p.PoorPractice,
		Review: p.Review + p.Potential, Protected: p.Protected, NotApplicable: p.NotApplicable})
}

// pillTone is the style class of a type pill for an outcome.
func pillTone(o analysis.Outcome) string {
	switch o {
	case analysis.OutcomeConfirmed:
		return "confirmed-vulnerability"
	case analysis.OutcomeExposed:
		return "confirmed-data-exposure"
	case analysis.OutcomePoorPractice:
		return "poor-practice"
	case analysis.OutcomeProtected:
		return "protected"
	case analysis.OutcomeNotApplicable:
		return "analysis"
	}
	return "review"
}
