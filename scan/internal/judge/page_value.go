package judge

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// A record about a value that an earlier line gave a page (parse/page_values.go) is asked one more question: does the
// page still have this value (analysispacks/page_value.go)? An unsafe output stands only when it does. Every other
// answer, and none, gives Review. Nothing is closed or Protected by it.
//
// The record is about one name that one line gives, and so is each question of its request. When a fact, or the
// answer about the output, is about another value of the page, a right answer confirms safe code.

const pageValueQuestion = analysispacks.PageValueQuestion

// asksPageValue reports a record about one earlier value.
func asksPageValue(use analysis.CandidateUse) bool {
	_, _, ok := analysis.EarlierValue(use)
	return ok
}

// withPageValueQuestion adds the question to a finished request. Other requests keep their bytes.
func (c *Client) withPageValueQuestion(payload []byte, use analysis.CandidateUse) ([]byte, error) {
	if !asksPageValue(use) {
		return payload, nil
	}
	line := func(e analysis.Evidence) map[string]any {
		return map[string]any{"at": fmt.Sprintf("%s:%d", e.Span.File, e.Span.StartLine), "code": shortText(e, maxNamedCode)}
	}
	name, _, _ := analysis.EarlierValue(use)
	facts, called := map[string]any{"name": name, "shown_by": line(use.Sink)}, []map[string]any{}
	inside, object, code, given := "", "", analysis.Evidence{}, analysis.Evidence{}
	whole := func(e analysis.Evidence) map[string]any {
		return map[string]any{"at": fmt.Sprintf("%s:%d-%d", e.Span.File, e.Span.StartLine, e.Span.EndLine), "code": cmp.Or(e.ModelText, e.Text)}
	}
	for _, e := range use.Context {
		switch e.Kind {
		case analysis.PageValueGiven:
			facts["given_by"], given = line(e), e
		case analysis.PageValueObject:
			object = e.Text
		case analysis.PageValueInside:
			inside = "the data that this call hands over next to the text `" + e.Text + "`"
		case analysis.PageValueCode: // whole: the scanner asks only about code that it can show (parse/page_values.go)
			facts["all_code"], code = whole(e), e
		case analysis.PageValueBefore:
			facts["code_before"] = whole(e)
		case "helper_definition":
			called = append(called, whole(e))
		}
	}
	if given, ok := facts["given_by"].(map[string]any); ok && inside != "" {
		given["name_stands_inside"] = inside
	}
	facts["called_functions"], facts["lines_to_check"] = called, linesToCheck(name, object, code, given.Span.EndByte, use.Sink.Span.StartByte)
	ask := func() ([]byte, error) {
		return c.withQuestion(payload, "page_value", facts, pageValueQuestion, analysispacks.PageValueInstructions(name), analysispacks.PageValueChoices())
	}
	out, err := ask()
	if err == nil && len(out) > requestLimit && len(called) > 0 { // their code is also in the other part of the request
		for i := range called {
			called[i]["code"] = "see use.source_excerpts"
		}
		return ask()
	}
	return out, err
}

// linesToCheck are the lines of the code after the one that gives the value, in which the name of the value stands again or, before
// the page call, the variable of its object. That says nothing about what a line does, so it needs no rule for a
// language, and the question does not call it complete. given is where the giving call ends, and show where the page call starts.
func linesToCheck(name, object string, code analysis.Evidence, given, show int) []map[string]any {
	word := func(text string) *regexp.Regexp {
		return regexp.MustCompile(`(^|[^\pL\pN_])` + regexp.QuoteMeta(strings.TrimLeft(text, "$")) + `($|[^\pL\pN_])`)
	}
	value, variable, out := word(name), word(object), []map[string]any{}
	text := cmp.Or(code.ModelText, code.Text)
	within := func(at, from int) int { return min(max(at, from), len(text)) }
	at := within(given-code.Span.StartByte, 0)
	end := within(show-code.Span.StartByte, at)
	for _, line := range strings.SplitAfter(text[at:], "\n") {
		if value.MatchString(line) || variable.MatchString(text[at:min(at+len(line), max(at, end))]) {
			number := code.Span.StartLine + strings.Count(text[:at], "\n")
			out = append(out, map[string]any{"at": fmt.Sprintf("%s:%d", code.Span.File, number), "code": strings.TrimSpace(line)})
		}
		at += len(line)
	}
	return out
}

// withoutPageValueFacts is the record without the evidence that only this question reads.
func withoutPageValueFacts(use analysis.CandidateUse) analysis.CandidateUse {
	if slices.ContainsFunc(use.Context, analysis.PageValueFact) {
		use.Context = slices.DeleteFunc(slices.Clone(use.Context), analysis.PageValueFact)
	}
	return use
}

func (c *Client) pageValueResolution(use analysis.CandidateUse, data []byte, answers map[string]string, model string) []analysis.Resolution {
	if !asksPageValue(use) {
		return nil
	}
	return c.plainResolution(pageValueQuestion, analysispacks.PageValueVersion, data, answers, model)
}

// valueArrives reports a page that has the value of the record: another record has no such question.
func valueArrives(use analysis.CandidateUse, a *analysis.Assessment) bool {
	return !asksPageValue(use) || pageValueAnswer(a) == analysispacks.PageValueArrives
}

func pageValueAnswer(a *analysis.Assessment) string {
	for _, r := range a.Resolutions {
		if r.Question == pageValueQuestion {
			return r.Answer
		}
	}
	return ""
}

// valueMissing is the reason of a record whose value was not shown to arrive.
func valueMissing(use analysis.CandidateUse, a *analysis.Assessment) string {
	name, _, _ := analysis.EarlierValue(use)
	switch pageValueAnswer(a) {
	case analysispacks.PageValueReplaced:
		return "The model answered that `" + name + "` has another value when the page is shown; the scanner did not verify it"
	case analysispacks.PageValueNotHere:
		return "The model answered that this value of `" + name + "` does not go to the page; the scanner did not verify it"
	}
	return "It is not known whether the page still has this value of `" + name + "`"
}
