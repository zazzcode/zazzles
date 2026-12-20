package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const modelAnswerMeaning = "The first number is the probability the provider reported for this answer. Confidence is the provider's separate figure for how sure the model was. Neither is the probability that the code is vulnerable."

func scores(confidence *float64, probabilities ...any) analysis.AnswerDetail {
	d := analysis.AnswerDetail{Confidence: confidence}
	for n := 0; n+1 < len(probabilities); n += 2 {
		d.Probabilities = append(d.Probabilities, analysis.ChoiceProbability{Value: probabilities[n].(string), Probability: probabilities[n+1].(float64)})
	}
	return d
}

// answerUse returns a judged use on its own entry.
func answerUse(id string, a analysis.Assessment) analysis.CandidateUse {
	return analysis.CandidateUse{ID: "use-" + id, EntryID: "entry-" + id, InvocationContextID: "invocation-" + id, Kind: "sql_query_candidate",
		Sink: analysis.Evidence{Kind: "sql_query_candidate", Text: "db.query(" + id + ")", Span: analysis.Span{File: id + ".js", StartLine: 1, EndLine: 1, StartByte: 0, EndByte: 9}}, Assessment: a}
}

func renderAnswers(t *testing.T, r *analysis.AnalysisReport) string {
	t.Helper()
	var out bytes.Buffer
	if err := HTMLSaved(&out, r, nil); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// answerBlock returns the model-answer block of one finding; the n-th one
// when a finding appears more than once.
func answerBlock(t *testing.T, html, findingID string, n int) string {
	t.Helper()
	marker := `data-model-answers="` + findingID + `"`
	parts := strings.Split(html, marker)
	if len(parts) <= n+1 {
		t.Fatalf("finding %s has %d model-answer blocks, want more than %d", findingID, len(parts)-1, n)
	}
	block, _, _ := strings.Cut(parts[n+1], "</div>")
	return block
}

// TestHTMLModelAnswers covers AC-5.
func TestHTMLModelAnswers(t *testing.T) {
	answered := analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", QuestionVersion: "contract-v1",
		Answers: map[string]string{"request_control": "operator", "validation": "uncertain", "operation": "read", "scope": "all", "tie": "keep"},
		AnswerDetails: map[string]analysis.AnswerDetail{
			"request_control": scores(new(0.234), "operator", 0.444, "data_only", 0.406, "none", 0.15),
			// Probability without confidence, and the reverse.
			"operation": scores(nil, "read", 0.7),
			"scope":     scores(new(0.3)),
			// The alphabetically later of two equal choices is listed first.
			"tie": scores(nil, "keep", 0.4, "zeta", 0.3, "alpha", 0.3),
		}}
	grouped := answered
	grouped.PathGroups = []analysis.PathGroupResult{
		{Group: 0, Key: "path-a", Status: "completed", FindingStatus: "needs_evidence"},
		{Group: 1, Key: "path-b", Status: "completed", FindingStatus: "confirmed_vulnerability"},
	}
	practice := analysis.Assessment{Status: "completed", FindingStatus: "needs_evidence", QuestionVersion: "contract-v1",
		Answers: map[string]string{"validation": "uncertain"}}
	practiceJudged := practice
	practiceJudged.FindingStatus = "poor_practice"
	blocked := answered
	blocked.BlockingGaps = []analysis.Gap{{Kind: "unresolved_call"}}
	failed := answered
	failed.Status = "failed"
	document := answered
	document.QuestionVersion = "document-operation-v3"
	document.Answers = map[string]string{"request_control": "operator", "injection_protection": "vulnerable"}
	hostile := analysis.Assessment{Status: "completed", FindingStatus: "needs_evidence", QuestionVersion: "contract-v1",
		Answers:       map[string]string{`q"><script>alert(1)</script>`: `<img src=x onerror=alert(1)>`},
		AnswerDetails: map[string]analysis.AnswerDetail{`q"><script>alert(1)</script>`: scores(nil, `<b>next</b>`, 0.5)}}
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion}
	for id, a := range map[string]analysis.Assessment{"answered": answered, "grouped": grouped, "practice": practice,
		"failed": failed, "unjudged": {Status: "not_run"}, "document": document, "hostile": hostile,
		"exposed": answered, "exposed-practice": practiceJudged, "exposed-blocked": blocked, "exposed-rule": practice, "exposed-unjudged": {Status: "not_run"}} {
		r.Entries = append(r.Entries, testHTTPEntry(analysis.Route{ID: "entry-" + id, Method: "GET", PathPattern: "/" + id}))
		r.Uses = append(r.Uses, answerUse(id, a))
	}
	slices.SortFunc(r.Uses, func(a, b analysis.CandidateUse) int { return strings.Compare(a.ID, b.ID) })
	Enrich(r)
	finding := map[string]*analysis.Finding{}
	for i := range r.Findings {
		finding[strings.TrimPrefix(r.Findings[i].UseID, "use-")] = &r.Findings[i]
	}
	// The fixture's statuses follow its answers, except where a scanner rule set
	// the status and the completed answers did not.
	for id, f := range finding {
		if a := r.Uses[slices.IndexFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.ID == f.UseID })].Assessment; a.Status == "completed" {
			f.Status = a.FindingStatus
		}
		if id == "practice" {
			f.Status, f.RecordType = "poor_practice", "finding"
		}
		if strings.HasPrefix(id, "exposed") {
			f.Status, f.RecordType = "confirmed_data_exposure", "finding"
		}
	}
	html := renderAnswers(t, r)
	block := func(id string) string { return answerBlock(t, html, finding[id].ID, 0) }

	t.Run("directly under the summary", func(t *testing.T) {
		f := finding["answered"]
		line := `<div class="model-answers" data-model-answers="` + f.ID + `"`
		at := strings.Index(html, line)
		if at < 0 || !strings.HasSuffix(html[:at], "<p>"+template.HTMLEscapeString(f.Summary)+"</p>") {
			t.Fatalf("model answers do not follow the summary of %s", f.ID)
		}
	})
	t.Run("rows, rounding and missing confidence", func(t *testing.T) {
		b := block("answered")
		for _, want := range []string{
			"Model's answer: <code>request_control</code> = operator 0.44 · next: data_only 0.41 · confidence 0.23",
			"Model's answer: <code>validation</code> = uncertain · confidence not reported",
			"Model's answer: <code>operation</code> = read 0.70 · confidence not reported",
			"Model's answer: <code>scope</code> = all · confidence 0.30",
			"Model's answer: <code>tie</code> = keep 0.40 · next: alpha 0.30 · confidence not reported",
			`title="` + template.HTMLEscapeString(modelAnswerMeaning) + `"`,
		} {
			if !strings.Contains(b, want) {
				t.Errorf("answered block lacks %q:\n%s", want, b)
			}
		}
		if strings.Index(b, "request_control") > strings.Index(b, "validation") {
			t.Error("rows are not in question order")
		}
		if strings.Contains(b, "scanner rule") || strings.Contains(b, "path group") {
			t.Errorf("answered block carries a note it does not need:\n%s", b)
		}
	})
	t.Run("path group", func(t *testing.T) {
		if b := block("grouped"); !strings.Contains(b, "answers of path group <code>path-b</code>") {
			t.Errorf("path-group block:\n%s", b)
		}
	})
	t.Run("scanner rule", func(t *testing.T) {
		b := block("practice")
		if !strings.Contains(b, "The status comes from a scanner rule, not from these answers.") || !strings.Contains(b, "<code>validation</code> = uncertain") {
			t.Errorf("scanner-rule block:\n%s", b)
		}
	})
	// An assessment never says confirmed_data_exposure. The answers set the
	// status when the completed confirmation or poor practice is its basis,
	// and a scanner rule set it otherwise (scanmeaning.StatusFromAssessment).
	t.Run("exposure", func(t *testing.T) {
		const rule = "The status comes from a scanner rule, not from these answers."
		for id, fromAnswers := range map[string]bool{"exposed": true, "exposed-practice": true, "exposed-blocked": false, "exposed-rule": false} {
			b := block(id)
			if strings.Contains(b, rule) == fromAnswers || !strings.Contains(b, fmt.Sprintf(`data-status-from-assessment="%v"`, fromAnswers)) || !strings.Contains(b, "Model's answer") {
				t.Errorf("%s block, status from the answers %v:\n%s", id, fromAnswers, b)
			}
		}
		if b := block("exposed-unjudged"); !strings.Contains(b, "No model answer") || !strings.Contains(b, `data-status-from-assessment="false"`) {
			t.Errorf("exposure without an assessment:\n%s", b)
		}
	})
	t.Run("no model answer", func(t *testing.T) {
		for _, id := range []string{"failed", "unjudged"} {
			b := block(id)
			if !strings.Contains(b, "No model answer") || strings.Contains(b, "<code>") || strings.Contains(b, "scanner rule") {
				t.Errorf("%s block:\n%s", id, b)
			}
		}
	})
	t.Run("go-written answer left out", func(t *testing.T) {
		b := block("document")
		if strings.Contains(b, "injection_protection") || !strings.Contains(b, "<code>request_control</code>") {
			t.Errorf("document block:\n%s", b)
		}
	})
	t.Run("escaped", func(t *testing.T) {
		b := block("hostile")
		if strings.Contains(b, "<script>") || strings.Contains(b, "<img") || strings.Contains(b, "<b>") ||
			!strings.Contains(b, "&lt;img src=x onerror=alert(1)&gt;") || !strings.Contains(b, "= &lt;img src=x onerror=alert(1)&gt; · next: &lt;b&gt;next&lt;/b&gt; 0.50 · confidence not reported") {
			t.Errorf("hostile block:\n%s", b)
		}
	})
	t.Run("meaning", func(t *testing.T) {
		if !strings.Contains(html, template.HTMLEscapeString(modelAnswerMeaning)) {
			t.Error("the report does not say what confidence means")
		}
	})
	t.Run("what the answer means", func(t *testing.T) {
		const version = "document-operation-v3"
		q, _ := analysispacks.QuestionMeaningOf(version, "request_control")
		esc := template.HTMLEscapeString
		b := block("document")
		for _, want := range []string{
			`data-meaning="` + esc(q.Answers["operator"]) + `"`,
			`data-next-meaning="` + esc(q.Answers["data_only"]) + `"`,
			"<summary>What this answer means</summary>",
			"<p>Question: " + esc(q.Asks) + "</p>",
			"<p><code>operator</code>: " + esc(q.Answers["operator"]) + "</p>",
			"<p>Next, <code>data_only</code>: " + esc(q.Answers["data_only"]) + "</p>",
			"<p>" + esc(analysispacks.AnswerMeaningsNote) + "</p>",
		} {
			if !strings.Contains(b, want) {
				t.Errorf("document block lacks %q:\n%s", want, b)
			}
		}
		// A version the catalog does not know shows the name and says so;
		// it never borrows a similar version's text.
		unknown := block("answered")
		if strings.Contains(unknown, q.Answers["operator"]) || !strings.Contains(unknown, `data-meaning=""`) ||
			!strings.Contains(unknown, "<p><code>operator</code>: No description in this build</p>") ||
			!strings.Contains(unknown, "<p>Question: No description in this build</p>") {
			t.Errorf("unknown version block:\n%s", unknown)
		}
	})
	t.Run("technical list stays", func(t *testing.T) {
		if !strings.Contains(html, "<h4>Decision API answers</h4>") || !strings.Contains(html, "data_only: 0.406") {
			t.Error("the full probabilities left the technical section")
		}
	})
}

// TestHTMLModelAnswersWithoutScores: answers whose provider reported no
// scores are shown, with the missing scores as missing.
func TestHTMLModelAnswersWithoutScores(t *testing.T) {
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Entries: []analysis.EntryPoint{testHTTPEntry(analysis.Route{ID: "entry-plain", Method: "GET", PathPattern: "/plain"})},
		Uses: []analysis.CandidateUse{answerUse("plain", analysis.Assessment{Status: "completed", FindingStatus: "needs_evidence", Answers: map[string]string{"validation": "uncertain"}})}}
	var out bytes.Buffer
	if err := HTML(&out, r); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Model's answer: <code>validation</code> = uncertain · confidence not reported") {
		t.Error("answers without scores are not shown")
	}
}

// TestHTMLModelAnswersPerCaller: in a group of callers each caller shows its own line.
func TestHTMLModelAnswersPerCaller(t *testing.T) {
	sink := analysis.Evidence{Kind: "sql_query_candidate", Text: "shared operation", SHA256: strings.Repeat("a", 64), Span: analysis.Span{File: "helper.js", StartLine: 8, EndLine: 8, StartByte: 30, EndByte: 46}}
	high := analysis.Assessment{Status: "completed", FindingStatus: "needs_evidence", Answers: map[string]string{"request_control": "operator"},
		AnswerDetails: map[string]analysis.AnswerDetail{"request_control": scores(new(0.91))}}
	low := high
	low.AnswerDetails = map[string]analysis.AnswerDetail{"request_control": scores(new(0.12))}
	r := &analysis.AnalysisReport{
		SchemaVersion: analysis.ReportSchemaVersion,
		Entries: []analysis.EntryPoint{
			testHTTPEntry(analysis.Route{ID: "entry-one", Method: "GET", PathPattern: "/one"}),
			testHTTPEntry(analysis.Route{ID: "entry-two", Method: "GET", PathPattern: "/two"}),
		},
		Uses: []analysis.CandidateUse{
			{ID: "use-one", EntryID: "entry-one", InvocationContextID: "invocation-one", Kind: "sql_query_candidate", Sink: sink, Assessment: high},
			{ID: "use-two", EntryID: "entry-two", InvocationContextID: "invocation-two", Kind: "sql_query_candidate", Sink: sink, Assessment: low},
		},
	}
	Enrich(r)
	if len(r.Findings) != 2 || r.Findings[1].GroupedInto != r.Findings[0].ID {
		t.Fatal("fixture must contain two callers in one display group")
	}
	html := renderAnswers(t, r)
	for i, want := range []string{"confidence 0.91", "confidence 0.12"} {
		f := r.Findings[i]
		at := strings.Index(html, `data-caller-finding="`+f.ID+`"`)
		if at < 0 {
			t.Fatalf("caller %s missing", f.ID)
		}
		card, _, _ := strings.Cut(html[at:], "</li>")
		if b := answerBlock(t, card, f.ID, 0); !strings.Contains(b, want) {
			t.Errorf("caller %s shows %q, want %q", f.ID, b, want)
		}
	}
}

// TestConfidenceChangesNothingElse covers AC-4 for the HTML report.
func TestConfidenceChangesNothingElse(t *testing.T) {
	render := func(confidence float64) (string, []string) {
		r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion}
		for _, id := range []string{"a", "b", "c"} {
			a := analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", Answers: map[string]string{"request_control": "operator"},
				AnswerDetails: map[string]analysis.AnswerDetail{"request_control": scores(new(confidence), "operator", confidence, "data_only", 1-confidence)}}
			if id == "b" {
				a.FindingStatus = "needs_evidence"
			}
			r.Entries = append(r.Entries, testHTTPEntry(analysis.Route{ID: "entry-" + id, Method: "GET", PathPattern: "/" + id}))
			r.Uses = append(r.Uses, answerUse(id, a))
		}
		Enrich(r)
		saved, err := json.Marshal(r.Findings)
		if err != nil {
			t.Fatal(err)
		}
		html := renderAnswers(t, r)
		var shape []string
		shape = append(shape, string(saved))
		for _, re := range []*regexp.Regexp{regexp.MustCompile(`data-review-count="[^"]+">[^<]*`), regexp.MustCompile(`<article class="finding" id="[^"]+"`),
			regexp.MustCompile(`data-entry-id="[^"]+"[^>]*data-vulnerable="[^"]*" data-exposed="[^"]*" data-poor-practice="[^"]*" data-review="[^"]*" data-protected="[^"]*"`), regexp.MustCompile(`<strong>\d+</strong><span>[^<]+`)} {
			shape = append(shape, re.FindAllString(html, -1)...)
		}
		return html, shape
	}
	lowHTML, low := render(0.05)
	highHTML, high := render(0.95)
	if !slices.Equal(low, high) {
		t.Errorf("confidence changed findings, counts or order:\n%v\n%v", low, high)
	}
	if lowHTML == highHTML || !strings.Contains(lowHTML, "confidence 0.05") {
		t.Error("the model-answer line did not follow the saved confidence")
	}
}
