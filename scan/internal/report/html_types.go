package report

import (
	"sort"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

type htmlTypePill struct {
	ID, Label, Status, Tone                                                              string
	Count, PoorPractice, Review, Potential, Protected, Confirmed, Exposed, NotApplicable int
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
	for i := range pills {
		p := &pills[i]
		switch {
		case p.Confirmed == p.Count:
			p.Status = "vulnerability"
			p.Tone = "confirmed-vulnerability"
		case p.Exposed == p.Count:
			p.Status = "data exposure"
			p.Tone = "confirmed-data-exposure"
		case p.Potential == p.Count:
			p.Status = "review"
			p.Tone = "review"
		case p.PoorPractice == p.Count:
			p.Status = "poor practice"
			p.Tone = "poor-practice"
		case p.Protected == p.Count:
			p.Status = "protected"
			p.Tone = "protected"
		case p.NotApplicable == p.Count:
			p.Status = "not applicable"
			p.Tone = "analysis"
		case p.Review == p.Count:
			p.Status = "review"
			p.Tone = "review"
		default:
			p.Status = "mixed status"
			p.Tone = "review"
		}
	}
	sort.Slice(pills, func(i, j int) bool { return pills[i].Label < pills[j].Label })
	return pills
}
