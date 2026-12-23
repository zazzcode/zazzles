package judge

import (
	"fmt"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// A page whose values were set by earlier calls is asked one more question: which call gave the value
// that the page has (analysispacks/page_value.go)? An unsafe output stands only when that call hands
// over a request value. Every other answer, and none, gives Review. Nothing is closed or Protected by it.
// A reader of a new language only has to record the calls (parse.PageSets).

const pageValueQuestion = analysispacks.PageValueQuestion

// pageValueUnresolved is the gap of a finding whose page was not shown to have the request value.
const pageValueUnresolved = "page_value_unresolved"

// earlierCalls are the calls on the object of a page before the operation, in the order of the code.
func earlierCalls(use analysis.CandidateUse) (out []analysis.Evidence) {
	for _, e := range use.Context {
		if e.Kind == parse.PageSetKind || e.Kind == parse.PageSetOtherKind {
			out = append(out, e)
		}
	}
	return out
}

// pageValueNames are the names that the page writes and that a call gives a request value.
func pageValueNames(use analysis.CandidateUse) (out []string) {
	for _, e := range use.Context {
		if e.Kind == parse.PageNameKind {
			out = append(out, e.Text)
		}
	}
	return out
}

// asksPageValue reports a page call whose record has the names. A reader gives them only together with
// the calls (parse.PageSets.Calls).
func asksPageValue(use analysis.CandidateUse) bool {
	return asksRenderOutput(use) && namedContract(use) == analysispacks.PageCallContract && len(pageValueNames(use)) > 0
}

// withPageValueQuestion adds the question to a finished request. Other requests keep their bytes.
func (c *Client) withPageValueQuestion(payload []byte, use analysis.CandidateUse) ([]byte, error) {
	if !asksPageValue(use) {
		return payload, nil
	}
	entry := func(name string, e analysis.Evidence, request bool) map[string]any {
		return map[string]any{"entry": name, "at": fmt.Sprintf("%s:%d", e.Span.File, e.Span.StartLine), "code": shortText(e, maxNamedCode), "hands_over_request_value": request}
	}
	var entries []map[string]any
	var at, code []string
	for i, e := range earlierCalls(use) {
		entries = append(entries, entry(analysispacks.PageValueCall(i), e, e.Kind == parse.PageSetKind))
		at, code = append(at, fmt.Sprintf("%s:%d", e.Span.File, e.Span.StartLine)), append(code, shortText(e, maxNamedCode))
	}
	entries = append(entries, entry(analysispacks.PageValueOperation, use.Sink, operationHands(use)))
	names := pageValueNames(use)
	return c.withQuestion(payload, "page_value", map[string]any{"names": names, "entries": entries}, pageValueQuestion, analysispacks.PageValueInstructions(names), analysispacks.PageValueChoices(at, code))
}

// operationHands reports a request value that reaches the page by none of the earlier calls.
func operationHands(use analysis.CandidateUse) bool {
	calls := earlierCalls(use)
	return slices.ContainsFunc(use.Dependencies, func(d analysis.Dependency) bool {
		return !slices.ContainsFunc(d.Transfers, func(t analysis.Evidence) bool {
			return slices.ContainsFunc(calls, func(e analysis.Evidence) bool { return e.Span == t.Span })
		})
	})
}

func (c *Client) pageValueResolution(use analysis.CandidateUse, data []byte, answers map[string]string, model string) []analysis.Resolution {
	if !asksPageValue(use) {
		return nil
	}
	return c.plainResolution(pageValueQuestion, analysispacks.PageValueVersion, data, answers, model)
}

// requestValueArrives reports a page that has a request value: it was not asked, or the answer names
// an entry that hands one over.
func requestValueArrives(use analysis.CandidateUse, a *analysis.Assessment) bool {
	if !asksPageValue(use) {
		return true
	}
	for _, r := range a.Resolutions {
		if r.Question != pageValueQuestion {
			continue
		}
		if r.Answer == analysispacks.PageValueOperation {
			return operationHands(use)
		}
		for i, e := range earlierCalls(use) {
			if r.Answer == analysispacks.PageValueCall(i) {
				return e.Kind == parse.PageSetKind
			}
		}
	}
	return false
}
