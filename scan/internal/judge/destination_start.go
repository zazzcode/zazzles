package judge

import (
	"fmt"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const startQuestion = analysispacks.DestinationStartQuestion

// startUnresolved is the gap of a redirect whose start the sender was not shown to choose.
const startUnresolved = "redirect_start_unresolved"

// destinationStart reports a redirect whose raw destination can be the request's own path:
// its input origin says so or is not known. A value from the query, the body, a header or a
// cookie is the sender's, so those records keep their request and their policy.
func destinationStart(use analysis.CandidateUse) bool {
	if use.Kind != "open_redirect_candidate" || use.Redirect == nil {
		return false
	}
	return slices.ContainsFunc(use.CodePaths(), func(p analysis.CommandPath) bool {
		if p.Protection != "raw" || p.Dependency < 0 || p.Dependency >= len(use.Dependencies) || use.Dependencies[p.Dependency].Source.Kind != "input_source" {
			return false
		}
		if use.InputFacts != nil {
			for _, v := range use.InputFacts.Values {
				if v.Dependency == p.Dependency {
					return analysispacks.CanHoldOwnPath(v.Origin)
				}
			}
		}
		return true
	})
}

// withStartQuestion adds the question with the call and its registration. Other requests
// keep their bytes.
func (c *Client) withStartQuestion(payload []byte, use analysis.CandidateUse) ([]byte, error) {
	if !destinationStart(use) {
		return payload, nil
	}
	line := func(e analysis.Evidence) map[string]string {
		return map[string]string{"at": fmt.Sprintf("%s:%d", e.Span.File, e.Span.StartLine), "text": shortText(e, maxOriginLine)}
	}
	registered := []map[string]string{}
	facts := map[string]any{"call": line(use.Sink)}
	if e := use.EntryFacts; e != nil {
		if e.HTTP != nil {
			facts["route"] = map[string]string{"method": e.HTTP.Method, "path": e.HTTP.Path, "mount": e.HTTP.Mount}
			registered = append(registered, line(e.Location))
		}
		if e.Function != nil {
			for _, h := range e.Function.HandedOver {
				registered = append(registered, line(h))
			}
		}
	}
	facts["registered"] = registered
	return c.withQuestion(payload, "destination_start", facts, startQuestion, analysispacks.DestinationStartInstructions, analysispacks.DestinationStartChoices())
}

// startResolution records the answer. It cites nothing.
func (c *Client) startResolution(use analysis.CandidateUse, data []byte, answers map[string]string, model string) []analysis.Resolution {
	choice := answers[startQuestion]
	if !destinationStart(use) || choice == "" {
		return nil
	}
	r := analysis.Resolution{Question: startQuestion, QuestionVersion: analysispacks.DestinationStartVersion, Answer: choice, Provider: c.provider, Model: model}
	if p, ok := c.choiceProbability(data, startQuestion, choice); ok {
		r.Probability = &p
	}
	return []analysis.Resolution{r}
}

// applyDestinationStart runs after the policy of the family. That policy takes path_only for
// control of the destination, which holds only when the sender chooses its start. Every other
// answer, and none, leaves the record in Review: nothing is Protected or closed.
func applyDestinationStart(use analysis.CandidateUse, a *analysis.Assessment) {
	if a.FindingStatus != "confirmed_vulnerability" || a.Answers["destination_control"] != "path_only" || !destinationStart(use) {
		return
	}
	detail := "The model did not say whether the sender can choose the start of the destination"
	for _, r := range a.Resolutions {
		if r.Question != startQuestion {
			continue
		}
		switch r.Answer {
		case analysispacks.SenderChoosesStart:
			return
		case analysispacks.StartFixed:
			detail = "The model answered that the start of the destination is fixed, so this redirect was not shown to leave the site"
		}
	}
	a.FindingStatus, a.Protection, a.Reason = "needs_evidence", "uncertain", detail+"."
	a.BlockingGaps = append(a.BlockingGaps, analysis.Gap{Kind: startUnresolved, Detail: detail, At: use.Sink.Span})
}
