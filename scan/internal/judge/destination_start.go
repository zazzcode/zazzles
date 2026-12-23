package judge

import (
	"fmt"
	"slices"
	"strings"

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

const scriptNote = "No line registers this code. The server runs this file for a request whose path starts with the path of the file, and can be set up to run it for other paths too. A value that holds the path of the running script starts with the path of this file in both cases; a value that holds the path or URL as the sender wrote it does so only in the first case."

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
		switch {
		case e.HTTP == nil:
		case strings.TrimSpace(e.Location.Text) == "":
			// No line registers the code: the entry is a file that the server runs. Its path is
			// the path of the script, and not a route that every request must match.
			facts["script"] = map[string]string{"file": e.HTTP.Path, "note": scriptNote}
		default:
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
	if !destinationStart(use) {
		return nil
	}
	return c.plainResolution(startQuestion, analysispacks.DestinationStartVersion, data, answers, model)
}

// plainResolution records the answer to a question that cites nothing.
func (c *Client) plainResolution(question, version string, data []byte, answers map[string]string, model string) []analysis.Resolution {
	choice := answers[question]
	if choice == "" {
		return nil
	}
	r := analysis.Resolution{Question: question, QuestionVersion: version, Answer: choice, Provider: c.provider, Model: model}
	if p, ok := c.choiceProbability(data, question, choice); ok {
		r.Probability = &p
	}
	return []analysis.Resolution{r}
}

// applyDestinationStart runs after the policy of the family. The answers of the family say how
// much of the destination is request data; that is control of the site only when the sender
// chooses its start. Every other answer, and none, gives Review, whatever the family answered:
// a fixed start contradicts control of the whole URL. Nothing is Protected or closed.
func applyDestinationStart(use analysis.CandidateUse, a *analysis.Assessment) {
	if a.FindingStatus != "confirmed_vulnerability" || !destinationStart(use) {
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
