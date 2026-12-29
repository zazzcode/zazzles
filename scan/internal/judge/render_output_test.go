package judge

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// unreadPage is a record as the reader of any language makes it for a call that names a page.
func unreadPage(code, page string) analysis.CandidateUse {
	u := analysis.CandidateUse{Kind: "xss_candidate", Sink: analysis.Evidence{Kind: analysis.TemplateRender, Text: "render(page)", Span: analysis.Span{File: code, StartLine: 9, EndLine: 9}},
		XSS:          &analysis.XSSFacts{Type: "reflected", ContentType: "text/html", OriginResolved: true, OutputContext: "unknown", Protection: "unknown", ProtectionReason: "The page was not read."},
		Dependencies: []analysis.Dependency{{Source: analysis.Evidence{Kind: "input_source", Text: "q", Span: analysis.Span{File: code, StartLine: 8, EndLine: 8}}}},
		APIModel:     analysispacks.XSSContract("html-output-v1", "any"),
		Context: []analysis.Evidence{{Kind: "render_binding", Text: "render(page)", Span: analysis.Span{File: code, StartLine: 9, EndLine: 9}},
			{Kind: analysis.TemplateSetting, Text: "engine(escape off)", Span: analysis.Span{File: code, StartLine: 2, EndLine: 2}}}}
	if page != "" {
		u.Context = append(u.Context, analysis.Evidence{Kind: analysis.TemplateSource, Text: "<p>${q}</p>", Span: analysis.Span{File: page, StartLine: 1, EndLine: 1}})
	}
	r := analysis.AnalysisReport{Uses: []analysis.CandidateUse{u}}
	parse.AssembleXSSClaims(&r)
	analysispacks.Attach(&r.Uses[0])
	return r.Uses[0]
}

var unsafePage = map[string]string{"output_context": "html_text", "encoding_adequacy": "not_present", "sanitizer_effectiveness": "absent", "xss_all_paths_protected": "no", "xss_exposure": "vulnerable"}

func judgePage(u analysis.CandidateUse, output string, change map[string]string) analysis.Assessment {
	a := analysis.Assessment{Status: "completed", QuestionVersion: xssQuestionVersion, Answers: maps.Clone(unsafePage)}
	maps.Copy(a.Answers, change)
	if output != "" {
		a.Resolutions = []analysis.Resolution{{Question: renderQuestion, Answer: output}}
	}
	applyPolicy(u, &a)
	return a
}

// TestUnreadPageInEveryLanguage: a record is sent when the request shows the page, for the
// languages of today and for the planned ones, which need no change here.
func TestUnreadPageInEveryLanguage(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	for code, page := range map[string]string{"a.js": "v/p.ejs", "a.ts": "v/p.hbs", "a.py": "v/p.html", "a.php": "v/p.twig", "A.java": "v/p.jsp", "a.go": "v/p.tmpl"} {
		u := unreadPage(code, page)
		if _, held := resolutionGate(u); held {
			t.Errorf("%s: held back although the page is shown", code)
		}
		if a := judgePage(u, analysispacks.OutputWrittenRaw, nil); a.FindingStatus != "confirmed_vulnerability" {
			t.Errorf("%s: %s (%s)", code, a.FindingStatus, a.Reason)
		}
		if _, held := resolutionGate(unreadPage(code, "")); !held {
			t.Errorf("%s: sent without the page", code)
		}
		payload, err := c.payload(u)
		if code == "A.java" || code == "a.go" {
			// The list of supported languages is one place of its own (analysispacks/select.go).
			if err == nil || !strings.Contains(err.Error(), "source language") {
				t.Errorf("%s: %v", code, err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{renderQuestion, `"render_output"`, page + ":1-1", code + ":2-2", code + ":9-9"} {
			if !strings.Contains(strings.ReplaceAll(string(payload), `\"`, `"`), want) {
				t.Errorf("%s: the request does not have %s", code, want)
			}
		}
	}
}

// TestUnreadPageAnswers has one case for each condition of a Confirmed finding.
func TestUnreadPageAnswers(t *testing.T) {
	const confirmed, review = "confirmed_vulnerability", "needs_evidence"
	raw, weak := analysispacks.OutputWrittenRaw, analysispacks.OutputNotEnough
	for _, tt := range []struct {
		name, output string
		change       map[string]string
		want         string
	}{
		{"raw", raw, nil, confirmed},
		{"not enough", weak, map[string]string{"output_context": "url", "encoding_adequacy": "inadequate"}, confirmed},
		{"open details", raw, map[string]string{"encoding_adequacy": "unknown", "sanitizer_effectiveness": "unknown"}, confirmed},
		{"not enough, one detail open", weak, map[string]string{"encoding_adequacy": "unknown"}, confirmed},
		{"not enough, nothing known", weak, map[string]string{"encoding_adequacy": "unknown", "sanitizer_effectiveness": "unknown"}, review},
		{"cleaned before", analysispacks.OutputCleaned, nil, review},
		{"made safe", analysispacks.OutputMadeSafe, nil, review},
		{"not written", analysispacks.OutputNotWritten, nil, review},
		{"cannot tell", analysispacks.OutputUnknown, nil, review},
		{"no answer", "", nil, review},
		{"family says protected", raw, map[string]string{"xss_exposure": "protected"}, review},
		{"family says unknown", raw, map[string]string{"xss_exposure": "unknown"}, review},
		{"encoding contradicts", raw, map[string]string{"encoding_adequacy": "adequate"}, review},
		{"sanitizer contradicts", raw, map[string]string{"sanitizer_effectiveness": "effective"}, review},
		{"no unprotected path", raw, map[string]string{"xss_all_paths_protected": "unknown"}, review},
		{"unknown place", raw, map[string]string{"output_context": "unknown"}, review},
		{"all safe", analysispacks.OutputMadeSafe, map[string]string{"xss_exposure": "protected", "xss_all_paths_protected": "yes", "encoding_adequacy": "adequate", "sanitizer_effectiveness": "effective"}, review},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a := judgePage(unreadPage("a.go", "p.tmpl"), tt.output, tt.change)
			if a.FindingStatus != tt.want {
				t.Fatalf("%s (%s)", a.FindingStatus, a.Reason)
			}
			unsafe := tt.output == raw || tt.output == weak
			if named := hasGapKind(a.BlockingGaps, renderUnresolved); named == unsafe {
				t.Errorf("the gap of the output with the answer %q: %+v", tt.output, a.BlockingGaps)
			}
		})
	}
}

// TestOpenDetailsNeedTheOutputAnswer: "unknown" beside a raw output that the scanner read
// itself still leaves the record in Review.
func TestOpenDetailsNeedTheOutputAnswer(t *testing.T) {
	a := judgePage(xssClaim("raw"), "", map[string]string{"encoding_adequacy": "unknown"})
	if a.FindingStatus != "needs_evidence" {
		t.Fatalf("%s", a.FindingStatus)
	}
}

// TestUnreadPageLimits: an omitted part of the page, and every other blocker, keep Review.
func TestUnreadPageLimits(t *testing.T) {
	u := unreadPage("a.go", "p.tmpl")
	u.Context = append(u.Context, analysis.Evidence{Kind: "helper_definition", Text: "loud(v)", Span: analysis.Span{File: "h.go", StartLine: 1, EndLine: 1}})
	for _, page := range slices.DeleteFunc(slices.Clone(u.Context), func(e analysis.Evidence) bool { return e.Kind == "render_binding" }) {
		for _, lossless := range []bool{false, true} {
			a := analysis.Assessment{Status: "completed", QuestionVersion: xssQuestionVersion, Answers: maps.Clone(unsafePage),
				Resolutions:       []analysis.Resolution{{Question: renderQuestion, Answer: analysispacks.OutputWrittenRaw}},
				EvidenceOmissions: []analysis.EvidenceOmission{{Kind: page.Kind, Span: page.Span, Lossless: lossless}}}
			applyPolicy(u, &a)
			if (a.FindingStatus == "confirmed_vulnerability") != lossless {
				t.Errorf("%s, lossless %v: %s", page.Kind, lossless, a.FindingStatus)
			}
		}
	}
	for kind, sent := range map[string]bool{"template_parse_unresolved": true, "work_limit": false, "storage_origin_unresolved": false} {
		u := unreadPage("a.go", "p.tmpl")
		u.Completeness.Blockers = append(u.Completeness.Blockers, analysis.Gap{Kind: kind})
		a := judgePage(u, analysispacks.OutputWrittenRaw, nil)
		if (a.FindingStatus == "confirmed_vulnerability") != sent {
			t.Errorf("%s: %s", kind, a.FindingStatus)
		}
	}
}

// TestUnreadPageRequestAndRecord: the request states the unknown output as a limit, the
// record keeps its blocker, and a record without it has the request of before.
func TestUnreadPageRequestAndRecord(t *testing.T) {
	c, _ := New("gemini", "", "key")
	u := unreadPage("a.go", "p.tmpl")
	if left := renderJudgedApart(u).Completeness; len(left.Blockers) != 0 || !hasGapKind(left.Coverage, renderOutputGap) {
		t.Errorf("the request states %+v", left)
	}
	if !hasGapKind(u.Completeness.Blockers, renderOutputGap) {
		t.Error("the record lost its blocker")
	}
	bare := unreadPage("a.js", "p.tmpl")
	bare.Context = slices.DeleteFunc(bare.Context, func(e analysis.Evidence) bool { return e.Kind == analysis.TemplateSetting })
	for want, u := range map[bool]analysis.CandidateUse{true: unreadPage("a.js", "p.tmpl"), false: bare} {
		if payload, err := c.payload(u); err != nil || strings.Contains(string(payload), "settings_note") != want {
			t.Errorf("the remark about the settings, wanted %v: %v", want, err)
		}
	}
	payload, err := c.payload(xssClaim("raw"))
	if err != nil || strings.Contains(string(payload), "render_output") {
		t.Errorf("a record with a read output is asked: %v", err)
	}
}

func TestUnreadPageReplay(t *testing.T) {
	answers := maps.Clone(unsafePage)
	answers[renderQuestion], answers[neededQuestion] = analysispacks.OutputWrittenRaw, citeNone
	stub := fixedAnswerStub(t, answers)
	defer stub.Close()
	c, _ := New("openai", "fixture-model", "key")
	c.UseEndpoint(stub.URL, stub.Client())
	use, _ := familyFixtureUse(t, map[string]string{
		"app.js":          "const express=require('express');const app=express();app.engine('tpl',load());app.set('view engine','tpl');\napp.get('/s',(req,res)=>{ res.render('found',{q:req.query.q}); });",
		"views/found.tpl": "<p>[[raw q]]</p>"}, "xss_candidate")
	a, trace := c.AssessTrace(context.Background(), use)
	if a.FindingStatus != "confirmed_vulnerability" || len(a.Resolutions) != 1 || a.Resolutions[0].Question != renderQuestion || a.Resolutions[0].Rejection != "" {
		t.Fatalf("%s (%s), resolutions %+v", a.FindingStatus, a.Reason, a.Resolutions)
	}
	if !strings.Contains(string(trace.Request), "[[raw q]]") {
		t.Error("the request does not show the page")
	}
	data, err := json.Marshal(use)
	if err != nil {
		t.Fatal(err)
	}
	var saved analysis.CandidateUse
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	again := use
	again.Context, again.Completeness, again.Gaps = saved.Context, saved.Completeness, saved.Gaps
	if replay := c.Replay(again, trace); replay.RequestDigest != a.RequestDigest || replay.FindingStatus != a.FindingStatus || !sameJSON(replay.Resolutions, a.Resolutions) {
		t.Errorf("replay %s (%s)", replay.FindingStatus, replay.Reason)
	}
}

// TestUnreadPageNeedsARequestValueAndAPage: an unknown source or an unknown content type is no
// question about the output, so the record stays held back.
func TestUnreadPageNeedsARequestValueAndAPage(t *testing.T) {
	source, media, none, cut := unreadPage("a.go", "p.tmpl"), unreadPage("a.go", "p.tmpl"), unreadPage("a.go", "p.tmpl"), unreadPage("a.go", "p.tmpl")
	source.Dependencies = append(source.Dependencies, analysis.Dependency{Source: analysis.Evidence{Kind: "unresolved_source"}})
	media.XSS.ContentType, none.XSS.ContentType = "unknown", ""
	cut.Gaps = append(cut.Gaps, analysis.Gap{Kind: analysis.PageSetupCut})
	records := map[string]analysis.CandidateUse{"source": source, "unknown content type": media, "no content type": none, "cut setup": cut}
	for _, code := range []string{"a.js", "a.py", "a.php", "A.java", "a.go"} { // a page call that gets a value from an earlier line
		earlier := pageCallRecord(code, "v/p.x")
		if _, held := resolutionGate(earlier); held {
			t.Fatalf("%s: a page call is held back", code)
		}
		earlier.Gaps = append(slices.Clone(earlier.Gaps), analysis.PageValueGap(earlier.Sink.Span))
		records["set earlier, "+code] = earlier
	}
	for name, u := range records {
		if _, held := resolutionGate(u); !held {
			t.Errorf("%s: sent", name)
		}
		if a := judgePage(u, analysispacks.OutputWrittenRaw, nil); a.FindingStatus != "needs_evidence" {
			t.Errorf("%s: %s", name, a.FindingStatus)
		}
	}
	shown := unreadPage("a.go", "")
	shown.Completeness.Blockers = append(shown.Completeness.Blockers, analysis.Gap{Kind: "template_parse_unresolved"})
	shown.Sink.Kind = "html_output"
	if _, held := resolutionGate(shown); !held {
		t.Error("a page that was not parsed and is not shown is sent")
	}
}

// TestUnreadPageIsNeverProtected: no answer to any other question clears such a record.
func TestUnreadPageIsNeverProtected(t *testing.T) {
	a := analysis.Assessment{FindingStatus: "protected_for_claim", Protection: "sufficient", Resolutions: []analysis.Resolution{{Question: renderQuestion, Answer: analysispacks.OutputWrittenRaw}}}
	settleRenderOutput(unreadPage("a.go", "p.tmpl"), &a)
	if a.FindingStatus != "needs_evidence" || a.Protection != "uncertain" {
		t.Errorf("%s, %s", a.FindingStatus, a.Protection)
	}
}

// TestOutputReasonNamesADisagreement: a reason that repeats an answer about the output says so
// when the answer about the exposure contradicts it, and the gap says the same.
func TestOutputReasonNamesADisagreement(t *testing.T) {
	const (
		safe       = "The model answered that the page makes the request value safe"
		cleaned    = "The model answered that a step before the page cleans the request value"
		notWritten = "The model answered that the page does not write the request value"
		open       = "It is not known what the page does with the request value."
		unverified = "; the scanner did not verify it."
		disagree   = ", and also that the output is vulnerable to XSS; the two answers do not fit together."
	)
	for _, tt := range []struct{ name, output, exposure, origin, want string }{
		{"made safe, vulnerable", analysispacks.OutputMadeSafe, "vulnerable", "", safe + disagree},
		{"made safe, protected", analysispacks.OutputMadeSafe, "protected", "", safe + unverified},
		{"made safe, unknown", analysispacks.OutputMadeSafe, "unknown", "", safe + unverified},
		{"made safe, not applicable", analysispacks.OutputMadeSafe, "not_applicable", "", safe + unverified},
		{"cleaned before, vulnerable", analysispacks.OutputCleaned, "vulnerable", "", cleaned + disagree},
		{"cleaned before, protected", analysispacks.OutputCleaned, "protected", "", cleaned + unverified},
		{"cleaned before, unknown", analysispacks.OutputCleaned, "unknown", "", cleaned + unverified},
		{"cleaned before, not applicable", analysispacks.OutputCleaned, "not_applicable", "", cleaned + unverified},
		{"not written, vulnerable", analysispacks.OutputNotWritten, "vulnerable", "", notWritten + disagree},
		{"not written, protected", analysispacks.OutputNotWritten, "protected", "", notWritten + unverified},
		{"not written, unknown", analysispacks.OutputNotWritten, "unknown", "", notWritten + unverified},
		{"not written, not applicable", analysispacks.OutputNotWritten, "not_applicable", "", notWritten + unverified},
		{"cannot tell, vulnerable", analysispacks.OutputUnknown, "vulnerable", "", open},
		{"no answer, vulnerable", "", "vulnerable", "", open},
		{"made safe, vulnerable, closed", analysispacks.OutputMadeSafe, "vulnerable", "operator", safe + disagree},
	} {
		t.Run(tt.name, func(t *testing.T) {
			u, change := unreadPage("a.go", "p.tmpl"), map[string]string{"xss_exposure": tt.exposure}
			a, status, closing := judgePage(u, tt.output, change), "needs_evidence", ""
			if tt.origin != "" {
				u.EntryFacts = functionUse().EntryFacts
				a = analysis.Assessment{Status: "completed", QuestionVersion: xssQuestionVersion, Answers: maps.Clone(unsafePage), Resolutions: []analysis.Resolution{
					{Question: renderQuestion, Answer: tt.output}, {Question: originQuestion, Answer: tt.origin}}}
				applyPolicy(u, &a)
				status = "not_applicable"
				closing = "Not reachable from outside: only the person who builds, configures or starts the program sets the values of this function. "
			}
			if a.FindingStatus != status {
				t.Errorf("status %s, want %s", a.FindingStatus, status)
			}
			if a.Reason != closing+tt.want {
				t.Errorf("reason\n%s\nwant\n%s", a.Reason, closing+tt.want)
			}
			var details []string
			for _, g := range a.BlockingGaps {
				if g.Kind == renderUnresolved {
					details = append(details, g.Detail+".")
				}
			}
			if !slices.Equal(details, []string{strings.TrimPrefix(a.Reason, closing)}) {
				t.Errorf("the gap says %q, the reason %q", details, a.Reason)
			}
		})
	}
}
