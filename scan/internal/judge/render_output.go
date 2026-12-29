package judge

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The scanner found that a request value reaches a page, and not whether the page escapes it.
// Such an output is a limit of the scanner, not a reason to keep the record from the model,
// when the code that writes the value is in the request: one more question asks what it does
// with the value. An unsafe answer stands only when the shown code writes the value raw, or
// escapes it in a way that does not help at that place. Nothing is Protected, because the
// scanner did not verify the output.
//
// What the reader of a new language (Java and Go are planned) has to record:
//   - the gap render_protection_unresolved, which parse.AssembleXSSClaims adds to each XSS
//     record with the protection "unknown";
//   - an operation that only names a template has the sink kind analysis.TemplateRender. The
//     reader adds the source of the template as analysis.TemplateSource evidence, and the lines
//     that set up its engine as analysis.TemplateSetting. Without the source the record stays
//     held back. Every other sink writes the value itself, so its own line is the source.
//
// parse.PageTemplates finds the template and its parts. This file and the gate need no change;
// the list of languages that the questions accept is in analysispacks/select.go.

const renderOutputGap = "render_protection_unresolved"

const renderQuestion = analysispacks.RenderOutputQuestion

// renderUnresolved is the gap of a finding whose output was not shown to be unsafe.
const renderUnresolved = "render_output_unresolved"

// asksRenderOutput reports a record that is held back by its unknown output and whose request
// shows the code that writes the value.
func asksRenderOutput(u analysis.CandidateUse) bool {
	if familyOf(u) != "xss" || u.XSS == nil || u.Completeness == nil || !slices.ContainsFunc(u.Completeness.Blockers, func(g analysis.Gap) bool { return g.Kind == renderOutputGap }) {
		return false
	}
	// The question is about the output. Where it is not known that a request value arrives, or
	// that the response is a page, or where the page may have another value or a limit cut its setup, an answer about the output would settle nothing.
	// Of a page call, the question about the operation settles whether the response is the page. So it
	// does for an output that a page call feeds when the code sets no content type: a page is text,
	// and a text is sent as HTML.
	if (u.XSS.ContentType == "" || u.XSS.ContentType == "unknown") && !pageCall(u) && !(u.XSS.ContentType == "" && pageOutput(u)) || slices.ContainsFunc(u.Gaps, analysis.NothingToAsk) || slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return d.Source.Kind == "unresolved_source" }) {
		return false
	}
	return u.Sink.Kind != analysis.TemplateRender || slices.ContainsFunc(u.Context, isTemplateSource)
}

// pageCall reports a record of a call that names a page of the project (parse/page_calls.go).
func pageCall(u analysis.CandidateUse) bool {
	return u.APIModel != nil && u.APIModel.ID == analysispacks.PageCallContract
}

// pageOutput reports the record of an output that gets the result of a page call, with the page
// (parse.AssembleXSSClaims).
func pageOutput(u analysis.CandidateUse) bool {
	return u.XSS != nil && u.APIModel != nil && !analysispacks.NamedOperation(u.APIModel.ID) && slices.ContainsFunc(u.Context, isTemplateSource) &&
		slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool { return e.Kind == parse.PageCallKind })
}

func isTemplateSource(e analysis.Evidence) bool { return e.Kind == analysis.TemplateSource }

func decidesOutput(e analysis.Evidence) bool {
	return analysis.PageValueFact(e) || isTemplateSource(e) || e.Kind == analysis.TemplateSetting || e.Kind == "helper_definition"
}

// renderLimit reports a blocker that the question judges: the unknown output, and a template
// that the scanner could not read itself, when its source is in the request.
func renderLimit(u analysis.CandidateUse) func(analysis.Gap) bool {
	asked, shown := asksRenderOutput(u), slices.ContainsFunc(u.Context, isTemplateSource)
	return func(g analysis.Gap) bool {
		return asked && (g.Kind == renderOutputGap || shown && g.Kind == "template_parse_unresolved")
	}
}

// renderJudgedApart is the record as its request states it, for the reason of judgedApart.
func renderJudgedApart(u analysis.CandidateUse) analysis.CandidateUse {
	if !asksRenderOutput(u) {
		return u
	}
	c, limit := *u.Completeness, renderLimit(u)
	c.Blockers = nil
	c.Coverage = slices.Clone(c.Coverage)
	for _, g := range u.Completeness.Blockers {
		if limit(g) {
			c.Coverage = append(c.Coverage, g)
		} else {
			c.Blockers = append(c.Blockers, g)
		}
	}
	u.Completeness = &c
	return u
}

const renderOutputNote = "The scanner did not establish what this output does with the request value. resolve_render_output judges it from the shown source; the other questions use the same source, and an unresolved protection fact is no reason to answer unknown when the source shows the output. "

// What the questions are about: a record can have several values, or one that an earlier line gave (page_value.go).
const (
	leastProtectedPlace = "When the page writes request values at several places, answer every question for the one place where the value is least protected; output_context is that place."
	oneValueNote        = "This record is about one value only: the one that page_value.given_by gives the page under the name `NAME`. Every other value has a record of its own: leave it out, also where it is less protected. When the page writes `NAME` at several places, answer every question for the place where it is least protected; output_context is that place."
)

const renderSettingsNote = "The settings come from the whole project, which can have several applications. A setting counts only for the application that serves this page."

// withRenderQuestion adds the question to a finished request. Other requests keep their bytes.
func (c *Client) withRenderQuestion(payload []byte, use analysis.CandidateUse) ([]byte, error) {
	if !asksRenderOutput(use) {
		return payload, nil
	}
	at := func(e analysis.Evidence) string {
		return fmt.Sprintf("%s:%d-%d", e.Span.File, e.Span.StartLine, e.Span.EndLine)
	}
	about, question := leastProtectedPlace, analysispacks.RenderOutputInstructions
	if name, _, ok := analysis.EarlierValue(use); ok {
		about, question = strings.ReplaceAll(oneValueNote, "NAME", name), analysispacks.RenderOutputInstructionsFor(name)
	}
	facts := map[string]any{"note": renderOutputNote + about, "operation": at(use.Sink)}
	for field, kind := range map[string]string{"templates": analysis.TemplateSource, "settings": analysis.TemplateSetting} {
		var places []string
		for _, e := range use.Context {
			if e.Kind == kind && !slices.Contains(places, at(e)) {
				places = append(places, at(e))
			}
		}
		if len(places) > 0 {
			facts[field] = places
		}
	}
	if facts["settings"] != nil {
		facts["settings_note"] = renderSettingsNote
	}
	return c.withQuestion(payload, "render_output", facts, renderQuestion, question, analysispacks.RenderOutputChoices())
}

// renderResolution records the answer. It cites nothing.
func (c *Client) renderResolution(use analysis.CandidateUse, data []byte, answers map[string]string, model string) []analysis.Resolution {
	if !asksRenderOutput(use) {
		return nil
	}
	return c.plainResolution(renderQuestion, analysispacks.RenderOutputVersion, data, answers, model)
}

// judgedOutput is the record with the output that the model established, for the policy of
// the family. Only an unsafe answer establishes one, and only when no shown part of the
// template, its settings and its helpers was left out of the request, and when the page has the
// value that the record is about. The place comes from the answer where the scanner does not know it.
func judgedOutput(use analysis.CandidateUse, a *analysis.Assessment) (analysis.CandidateUse, bool) {
	if !asksRenderOutput(use) || !valueArrives(use, a) || slices.ContainsFunc(a.EvidenceOmissions, func(o analysis.EvidenceOmission) bool {
		return !o.Lossless && slices.ContainsFunc(use.Context, func(e analysis.Evidence) bool { return decidesOutput(e) && e.Span == o.Span })
	}) {
		return use, false
	}
	protection := analysispacks.UnsafeOutput(a.Resolutions)
	if protection == "" {
		return use, false
	}
	facts, c, limit := *use.XSS, *use.Completeness, renderLimit(use)
	facts.Protection = protection
	if place := a.Answers["output_context"]; facts.OutputContext == "unknown" && place != "" && place != "unknown" {
		facts.OutputContext = place
	}
	c.Blockers = slices.DeleteFunc(slices.Clone(c.Blockers), limit)
	use.XSS, use.Completeness = &facts, &c
	return use, true
}

// settleRenderOutput names the answer in the reason of a record that stays in Review. A record
// whose output the scanner did not establish is never Protected, whatever else was answered.
func settleRenderOutput(use analysis.CandidateUse, a *analysis.Assessment) {
	missing := !valueArrives(use, a)
	if !asksRenderOutput(use) && !missing {
		return
	}
	if a.FindingStatus == "protected_for_claim" {
		a.FindingStatus, a.Protection = "needs_evidence", "uncertain"
		a.Reason = "The scanner did not establish what the page does with the value, so the record is not Protected."
	}
	if missing {
		a.FindingStatus, a.Protection = "needs_evidence", "uncertain" // also when the scanner knows the output
	}
	if a.FindingStatus != "needs_evidence" {
		return
	}
	detail := outputDetail(a)
	if missing {
		detail = valueMissing(use, a)
	} else if analysispacks.UnsafeOutput(a.Resolutions) != "" {
		return // the reason of the family says what contradicts it
	}
	a.Reason = detail + "."
	a.BlockingGaps = append(a.BlockingGaps, analysis.Gap{Kind: renderUnresolved, Detail: detail, At: use.Sink.Span})
}

// outputDetail names an answer about the output that is not unsafe, and says so when the
// answer about the exposure contradicts it. It names no status, because a later step can change it.
func outputDetail(a *analysis.Assessment) string {
	said := ""
	for _, r := range a.Resolutions {
		if r.Question != renderQuestion {
			continue
		}
		switch r.Answer {
		case analysispacks.OutputMadeSafe:
			said = "the page makes the request value safe"
		case analysispacks.OutputCleaned:
			said = "a step before the page cleans the request value"
		case analysispacks.OutputNotWritten:
			said = "the page does not write the request value"
		}
	}
	switch {
	case said == "":
		return "It is not known what the page does with the request value"
	case a.Answers["xss_exposure"] == "vulnerable":
		return "The model answered that " + said + ", and also that the output is vulnerable to XSS; the two answers do not fit together"
	}
	return "The model answered that " + said + "; the scanner did not verify it"
}
