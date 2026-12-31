package report

import "github.com/zazzcode/zazzles/scan/internal/analysis"

// practiceDetail is a short reading of one saved result. A restriction
// alone does not say what the assessment concluded about the query.
func practiceDetail(u *analysis.CandidateUse) string {
	if !hasGap(*u, "query_text_interpolated") {
		return ""
	}
	var text string
	switch u.Kind {
	case "nosql_query_candidate":
		text = "The code adds a value to a $where expression as text."
	case "sql_query_candidate":
		text = "The code adds a value directly to the SQL text."
	default:
		return ""
	}
	a := &u.Assessment
	if a.Status == "completed" && (a.Protection == "uncertain" || a.Protection == "unknown" || a.Protection == "needs_evidence") {
		if hasGap(*u, "validation_type_only") || hasGap(*u, "validation_insufficient_for_sink") {
			return text + " The scan could not tell whether the input restriction protects this query."
		}
		return text + " The scan could not determine whether this query is protected."
	}
	return text
}

// A nil line leaves other outcomes alone. An empty detail keeps the
// general verdict and the saved title when a group has different evidence.
type practiceLine struct{ Scope, Detail string }

// Fold keeps the full saved title behind a specific explanation. With
// only a general verdict, leave the title visible and avoid an empty
// disclosure when an earlier reason already gives every other detail.
func (p *practiceLine) Fold(same reasonParts) bool {
	return p != nil && (p.Detail != "" || !same.Validation || !same.Protection || !same.Uncertainty || !same.Repair)
}

func (r *htmlReason) Practice() *practiceLine {
	var p *practiceLine
	for _, g := range r.Groups {
		for _, rec := range g.Records {
			if rec.Finding.Status != "poor_practice" {
				return nil
			}
			if p == nil {
				p = &practiceLine{Detail: practiceDetail(rec.Use)}
			} else if p.Detail != "" && p.Detail != practiceDetail(rec.Use) {
				p.Detail = ""
			}
		}
	}
	// Another caller of this operation can have a confirmed result.
	// Name the records this reason covers before giving their verdict.
	if p != nil {
		p.Scope = "Poor practice"
		if len(r.Groups) == 1 {
			g := r.Groups[0]
			if g.Entries != "" && !g.Records[0].Carrier {
				p.Scope += " for " + g.Entries
			}
		}
	}
	return p
}

func (i *htmlItem) Practice() *practiceLine {
	if i.Finding.Status != "poor_practice" {
		return nil
	}
	p := &practiceLine{Detail: practiceDetail(&i.Use)}
	for _, c := range i.Callers {
		if c.Finding.Status != "poor_practice" {
			return nil
		}
		if p.Detail != "" && p.Detail != practiceDetail(c.Use) {
			p.Detail = ""
		}
	}
	return p
}

// HasPractice keeps the group count short above a practice explanation.
func (body htmlProblemBody) HasPractice() bool {
	for _, reason := range body.Reasons {
		for _, group := range reason.Groups {
			if group.Status == "poor_practice" {
				return true
			}
		}
	}
	return false
}
