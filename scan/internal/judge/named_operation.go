package judge

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// A record whose operation the scanner knows by a name only (analysispacks.NamedOperation)
// is asked one more closed question with its family's questions: is the code this
// operation? The answer is a resolution. applyNamedOperation reads it after the policy of
// the family, which judged the operation as if it were one:
//
//   - the operation itself keeps the family's status;
//   - not_this_operation at documentProtectedFloor or above, the floor of the SQL text
//     request, gives Not applicable: the named call is not this operation;
//   - any other answer, a weaker one or none turns a finding into Review, here and in the
//     report, where a poor practice of a scanner rule follows the same outcome.
//
// Nothing is Protected: what the package does was not read.
//
// An output that a page call feeds, as res.send(show('list', { q })), is asked the question of the
// page call too, because its page answers for the value only when the call renders it. There
// not_this_operation takes nothing away: the output is certain, and it was asked about before its
// call named a page. Without a known content type nothing says that it is HTML, and it is Review.

const namedQuestion = analysispacks.NamedOperationQuestion

// maxNamedCode bounds the code of the record that the question names. The request shows
// the source around it already.
const maxNamedCode = 400

// namedOperation reports a record that is asked the question.
func namedOperation(use analysis.CandidateUse) bool { return namedContract(use) != "" }

// namedContract is the contract whose question a record is asked: its own when that is known by a
// name only, or the one of a page call that feeds this output.
func namedContract(use analysis.CandidateUse) string {
	switch {
	case use.APIModel == nil:
		return ""
	case analysispacks.NamedOperation(use.APIModel.ID):
		return use.APIModel.ID
	case pageOutput(use):
		return analysispacks.PageCallContract
	}
	return ""
}

// withNamedQuestion adds the question and the code that it names to a finished request.
// Other requests keep their bytes.
func (c *Client) withNamedQuestion(payload []byte, use analysis.CandidateUse) ([]byte, error) {
	if !namedOperation(use) {
		return payload, nil
	}
	id := namedContract(use)
	instructions, choices := analysispacks.NamedOperationInstructions(id, frameworkUnknown(use)), analysispacks.NamedOperationChoices(id)
	code := map[string]string{"at": fmt.Sprintf("%s:%d", use.Sink.Span.File, use.Sink.Span.StartLine), "code": shortText(use.Sink, maxNamedCode)}
	if id == analysispacks.PageCallContract {
		// The name of the page can stand in other code than the one that hands the values over. An
		// output can write the results of several page calls.
		var at, by, through []string
		for _, e := range use.Context {
			if e.Kind == parse.PageCallKind {
				at, by = append(at, fmt.Sprintf("%s:%d", e.Span.File, e.Span.StartLine)), append(by, shortText(e, maxNamedCode))
			}
			if e.Kind == parse.PageNameCallKind {
				through = append(through, shortText(e, maxNamedCode))
			}
		}
		if len(by) > 0 {
			code["page_named_at"], code["page_named_by"] = strings.Join(at, ", "), strings.Join(by, "\n")
		}
		if len(through) > 0 { // a function on the way can give the name of another page back
			code["page_name_goes_through"] = strings.Join(through, "\n")
			instructions, choices = analysispacks.PageNameQuestion(instructions, choices)
		}
	}
	return c.withQuestion(payload, "named_operation", code, namedQuestion, instructions, choices)
}

// frameworkUnknown reports a record whose route is known by its form only.
func frameworkUnknown(use analysis.CandidateUse) bool {
	return slices.ContainsFunc(analysis.UnreadAround(use), func(g analysis.Gap) bool { return g.Kind == "framework_unknown" })
}

// namedHTML reports a record of HTML known by a name whose request says how the scanner
// knows it: by its route (framework_unknown) or by a call named after a response.
func namedHTML(use analysis.CandidateUse) (named, unknown bool) {
	if use.APIModel == nil || use.APIModel.ID != analysispacks.NamedHTMLContract {
		return false, false
	}
	return true, frameworkUnknown(use)
}

// namedResolution records the answer, with its probability when the provider sends one.
// It cites nothing: it says what the code is.
func (c *Client) namedResolution(use analysis.CandidateUse, data []byte, answers map[string]string, model string) []analysis.Resolution {
	choice := answers[namedQuestion]
	if !namedOperation(use) || choice == "" {
		return nil
	}
	r := analysis.Resolution{Question: namedQuestion, QuestionVersion: analysispacks.NamedOperationVersion, Answer: choice, Provider: c.provider, Model: model}
	// The blocker is that the operation is known by its name, when it is; else the first
	// other limit, such as a framework that is not known.
	if limits := analysis.UnreadAround(use); len(limits) > 0 {
		i := max(0, slices.IndexFunc(limits, func(g analysis.Gap) bool { return g.Kind == analysis.OperationFromName }))
		r.Blocker = &limits[i]
	}
	if p, ok := c.choiceProbability(data, namedQuestion, choice); ok {
		r.Probability = &p
	}
	if choice == analysispacks.NotThisOperation && (r.Probability == nil || *r.Probability < documentProtectedFloor) {
		p := 0.0
		if r.Probability != nil {
			p = *r.Probability
		}
		r.Rejection = fmt.Sprintf("the answer %s has a probability of %.2f, and below %.2f it does not close the record", choice, p, documentProtectedFloor)
	}
	return []analysis.Resolution{r}
}

// namedAnswer returns the saved resolution of the question, if there is one.
func namedAnswer(a analysis.Assessment) (analysis.Resolution, bool) {
	for _, r := range a.Resolutions {
		if r.Question == namedQuestion {
			return r, true
		}
	}
	return analysis.Resolution{}, false
}

// applyNamedOperation runs after the policy of the family. The report applies the same
// outcome (analysispacks.NamedOperationOutcome) to a poor practice of a scanner rule.
func applyNamedOperation(use analysis.CandidateUse, a *analysis.Assessment) {
	if !namedOperation(use) {
		return
	}
	reason := "The model could not tell whether the named call is this operation. "
	switch analysispacks.NamedOperationOutcome(namedContract(use), *a) {
	case analysispacks.NamedOperationNotIt:
		if pageOutput(use) {
			if use.XSS.ContentType != "" {
				return
			}
			reason = "The model answered that the named call does not render the page, and nothing else says that the output is HTML. "
			break
		}
		a.FindingStatus, a.Protection = "not_applicable", "not_applicable"
		a.Reason = "The named call is not this operation: the model answered that the code does not do what its name suggests."
		return
	case analysispacks.NamedOperationHolds, "":
		return
	}
	if slices.Contains([]string{"confirmed_vulnerability", "poor_practice", "supported_potential", "protected_for_claim"}, a.FindingStatus) {
		a.FindingStatus, a.Protection = "needs_evidence", "uncertain"
		a.Reason = strings.TrimSpace(reason + a.Reason)
		for _, g := range analysis.UnreadAround(use) {
			if !slices.Contains(a.BlockingGaps, g) {
				a.BlockingGaps = append(a.BlockingGaps, g)
			}
		}
	}
}
