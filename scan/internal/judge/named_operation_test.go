package judge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

// namedSources hold one call of each kind that is known by its name only, and one known
// call of the same family, which keeps its request.
var namedSources = map[string]string{
	"app.py": `import requests
from flask import Flask, request
from kit import go_back_redirect
app = Flask(__name__)
web = requests.Session()

@app.route('/client')
def client():
    return web.get(request.args['u']).text

@app.route('/back')
def back():
    return go_back_redirect(request.args['u'])

@app.route('/known')
def known():
    return requests.get(request.args['u']).text
`,
	"site.py": `from acme.web import Kernel, request
site = Kernel()

@site.get('/page')
def page():
    return '<b>' + request.args['k'] + '</b>'
`,
}

func namedUses(t *testing.T) []analysis.CandidateUse {
	t.Helper()
	root := t.TempDir()
	for name, text := range namedSources {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	var out []analysis.CandidateUse
	for _, u := range r.Uses {
		if u.Kind != "input_validation_candidate" {
			out = append(out, u)
		}
	}
	return out
}

func contractOf(u analysis.CandidateUse) string {
	if u.APIModel == nil {
		return ""
	}
	return u.APIModel.ID
}

// The request of a record known by its name carries the question about the operation, with
// the code that it names; every other request has no trace of it.
func TestNamedOperationQuestionIsAdded(t *testing.T) {
	uses := namedUses(t)
	seen := map[string]bool{}
	for provider, model := range map[string]string{"openai": "gpt-6-luna", "gemini": "", "jev": "jev-1.14.0"} {
		c, err := New(provider, model, "key")
		if err != nil {
			t.Fatal(err)
		}
		for _, u := range uses {
			id := contractOf(u)
			p, err := c.payload(u)
			if err != nil {
				t.Fatalf("%s %s: %v", provider, id, err)
			}
			if !analysispacks.NamedOperation(id) {
				if strings.Contains(string(p), "named_operation") {
					t.Errorf("%s: the request of %s (%s) asks about the operation", provider, u.Kind, id)
				}
				continue
			}
			seen[id] = true
			var body map[string]any
			if err := json.Unmarshal(p, &body); err != nil {
				t.Fatal(err)
			}
			text, _ := body["input"].(string)
			if provider == "jev" {
				text, _ = body["state"].(string)
			}
			var input struct {
				Named map[string]string `json:"named_operation"`
			}
			if err := json.Unmarshal([]byte(text), &input); err != nil {
				t.Fatalf("%s: the input is no longer JSON: %v", provider, err)
			}
			if input.Named["code"] != shortText(u.Sink, maxNamedCode) || input.Named["code"] == "" || input.Named["at"] != fmt.Sprintf("%s:%d", u.Sink.Span.File, u.Sink.Span.StartLine) {
				t.Errorf("%s %s: named_operation %v, sink %q", provider, id, input.Named, u.Sink.Text)
			}
			asked, _ := json.Marshal(body["questions"])
			want := []string{namedQuestion, `"` + analysispacks.NotThisOperation + `"`, `"` + analysispacks.OperationUnknown + `"`}
			for _, choice := range analysispacks.NamedOperationChoices(id) {
				want = append(want, `"`+choice["value"]+`"`)
			}
			for _, w := range want {
				if !strings.Contains(string(asked), w) {
					t.Errorf("%s %s: the questions lack %s", provider, id, w)
				}
			}
			if got := requestQuestions(u, p); !slices.ContainsFunc(got, func(q question) bool { return q.name == namedQuestion }) {
				t.Errorf("%s %s: the answer to the question would not be read", provider, id)
			}
		}
	}
	for _, id := range []string{analysispacks.PackageHTTPClientContract, analysispacks.NamedRedirectContract, analysispacks.NamedHTMLContract} {
		if !seen[id] {
			t.Errorf("no record of %s in the fixture", id)
		}
	}
	if !slices.ContainsFunc(uses, func(u analysis.CandidateUse) bool { return contractOf(u) == analysispacks.PythonHTTPURLContract }) {
		t.Error("the known call has no record")
	}
}

// Every named contract has the question, and its answers: the operation, not this
// operation and unknown.
func TestNamedOperationQuestionOfEachContract(t *testing.T) {
	for _, id := range []string{analysispacks.PackageHTTPClientContract, analysispacks.NamedRedirectContract, analysispacks.NamedHTMLContract, analysispacks.PHPNamedFileContract} {
		choices := analysispacks.NamedOperationChoices(id)
		if len(choices) != 3 || choices[1]["value"] != analysispacks.NotThisOperation || choices[2]["value"] != analysispacks.OperationUnknown ||
			!analysispacks.IsNamedOperation(id, choices[0]["value"]) || analysispacks.NamedOperationInstructions(id, analysispacks.ByItsName) == "" {
			t.Errorf("%s: %v", id, choices)
		}
	}
	for _, id := range []string{analysispacks.SQLTextContract, analysispacks.PythonHTTPURLContract, "python-redirect-v1", "python-html-output-v1", analysispacks.PHPFilesystemContract} {
		if analysispacks.NamedOperation(id) {
			t.Errorf("%s is asked about its operation", id)
		}
	}
}

func namedUse(id string) analysis.CandidateUse {
	at := analysis.Span{File: "app.py", StartLine: 9, EndLine: 9}
	return analysis.CandidateUse{Kind: "ssrf_candidate", APIModel: &analysis.APIModel{ID: id}, Sink: analysis.Evidence{Text: "web.get(u)", Span: at},
		Gaps: []analysis.Gap{analysis.OperationFromNameGap("web.get", at)}}
}

func TestNamedOperationDecidesTheStatus(t *testing.T) {
	floor, below := documentProtectedFloor, documentProtectedFloor-.1
	for _, tc := range []struct {
		family, answer string
		probability    *float64
		want           string
	}{
		{"confirmed_vulnerability", "sends_request", &floor, "confirmed_vulnerability"},
		{"poor_practice", "sends_request", nil, "poor_practice"},
		{"needs_evidence", "sends_request", &floor, "needs_evidence"},
		{"confirmed_vulnerability", analysispacks.NotThisOperation, &floor, "not_applicable"},
		{"needs_evidence", analysispacks.NotThisOperation, &floor, "not_applicable"},
		{"confirmed_vulnerability", analysispacks.NotThisOperation, &below, "needs_evidence"},
		{"confirmed_vulnerability", analysispacks.NotThisOperation, nil, "needs_evidence"},
		{"confirmed_vulnerability", analysispacks.OperationUnknown, &floor, "needs_evidence"},
		{"poor_practice", analysispacks.OperationUnknown, &floor, "needs_evidence"},
		{"needs_evidence", analysispacks.OperationUnknown, &floor, "needs_evidence"},
		{"confirmed_vulnerability", "", nil, "needs_evidence"},
	} {
		use := namedUse(analysispacks.PackageHTTPClientContract)
		a := analysis.Assessment{Status: "completed", FindingStatus: tc.family, Reason: "The family's reason."}
		if tc.answer != "" {
			r := analysis.Resolution{Question: namedQuestion, Answer: tc.answer, Probability: tc.probability}
			if tc.answer == analysispacks.NotThisOperation && (tc.probability == nil || *tc.probability < documentProtectedFloor) {
				r.Rejection = "below the floor"
			}
			a.Resolutions = []analysis.Resolution{r}
		}
		applyNamedOperation(use, &a)
		if a.FindingStatus != tc.want {
			t.Errorf("%s with %q: %s, want %s", tc.family, tc.answer, a.FindingStatus, tc.want)
		}
		if tc.want == "not_applicable" && !strings.HasPrefix(a.Reason, "The named call is not this operation") {
			t.Errorf("%s with %q: reason %q", tc.family, tc.answer, a.Reason)
		}
		if tc.want == "needs_evidence" && tc.family != "needs_evidence" && (len(a.BlockingGaps) == 0 || a.BlockingGaps[0].Kind != "operation_from_name") {
			t.Errorf("%s with %q names no limit: %+v", tc.family, tc.answer, a.BlockingGaps)
		}
	}
	// A record of a known operation is not touched.
	a := analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", Resolutions: []analysis.Resolution{{Question: namedQuestion, Answer: analysispacks.NotThisOperation}}}
	if applyNamedOperation(namedUse(analysispacks.PythonHTTPURLContract), &a); a.FindingStatus != "confirmed_vulnerability" {
		t.Error("the answer changed a record of a known operation")
	}
}

// namedStub answers every question with its first choice, and the question about the
// operation with answer at probability p; with no answer it leaves that question out.
func namedStub(t *testing.T, answer string, p float64) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Questions map[string]struct{ Criteria map[string]string }
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		answers := map[string]any{}
		for name, q := range body.Questions {
			values := []string{}
			for value := range q.Criteria {
				values = append(values, value)
			}
			slices.Sort(values)
			choice, score := values[0], 1.0
			if name == namedQuestion {
				if answer == "" {
					continue
				}
				choice, score = answer, p
			}
			probabilities := map[string]float64{}
			for _, value := range values {
				probabilities[value] = (1 - score) / float64(len(values)-1)
			}
			probabilities[choice] = score
			answers[name] = map[string]any{"type": "choice", "choice": choice, "probabilities": probabilities}
		}
		json.NewEncoder(w).Encode(map[string]any{"answers": answers})
	}))
}

// The answer is read from the response, saved as a resolution, and gives the same status
// when the saved response is replayed.
func TestNamedOperationAnswerFromTheModel(t *testing.T) {
	uses := namedUses(t)
	for _, tc := range []struct {
		answer      string
		probability float64
		want        func(string) bool
	}{
		{analysispacks.NotThisOperation, .97, func(s string) bool { return s == "not_applicable" }},
		{analysispacks.NotThisOperation, .8, func(s string) bool {
			return s != "not_applicable" && s != "confirmed_vulnerability" && s != "protected_for_claim"
		}},
		{analysispacks.OperationUnknown, .97, func(s string) bool {
			return s != "not_applicable" && s != "confirmed_vulnerability" && s != "protected_for_claim"
		}},
	} {
		server := namedStub(t, tc.answer, tc.probability)
		c, err := New("gemini", "", "key")
		if err != nil {
			t.Fatal(err)
		}
		c.UseEndpoint(server.URL, server.Client())
		for _, u := range uses {
			if !analysispacks.NamedOperation(contractOf(u)) {
				continue
			}
			a, trace := c.AssessTrace(context.Background(), u)
			replayed := c.Replay(u, trace)
			for name, got := range map[string]analysis.Assessment{"scan": a, "replay": replayed} {
				r, ok := namedAnswer(got)
				if got.Status != "completed" || !ok || r.Answer != tc.answer || r.Probability == nil || r.QuestionVersion != analysispacks.NamedOperationVersion || !tc.want(got.FindingStatus) {
					t.Errorf("%s %s with %s at %.2f: %s %s %s, resolution %+v", name, contractOf(u), tc.answer, tc.probability, got.Status, got.FindingStatus, got.Reason, r)
				}
				if _, left := got.Answers[namedQuestion]; left {
					t.Errorf("%s %s: the answer stays among the family's answers", name, contractOf(u))
				}
			}
		}
		server.Close()
	}
}

// A scanner rule gives a poor practice to raw HTML output. In a framework that the scanner
// does not know, the rule took the value for HTML from its form, so the poor practice stands
// only when the model answers that the value is HTML; otherwise the record follows the same
// outcome as a status of the judge.
func TestNamedOperationOutcomeHoldsForScannerRules(t *testing.T) {
	root := t.TempDir()
	src := `from acme.web import Kernel, request
kernel = Kernel()

@kernel.get("/export")
def export():
    return kernel.response("<td>" + request.args["name"] + "</td>", mimetype="text/csv")
`
	if err := os.WriteFile(filepath.Join(root, "pages.py"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := pipeline.Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	var html []analysis.CandidateUse
	for _, u := range r.Uses {
		if u.Kind == "xss_candidate" && contractOf(u) == analysispacks.NamedHTMLContract {
			html = append(html, u)
		}
	}
	if len(html) != 1 {
		t.Fatalf("%d records of %s", len(html), analysispacks.NamedHTMLContract)
	}
	shown := func(u analysis.CandidateUse) analysis.Finding {
		r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{u}}
		report.Enrich(r)
		return r.Findings[0]
	}
	if f := shown(html[0]); f.Status != "poor_practice" {
		t.Fatalf("unjudged, the facts give %s, want poor_practice", f.Status)
	}
	for _, tc := range []struct {
		answer      string
		probability float64
		want        string
	}{
		{analysispacks.NotThisOperation, .91, "needs_evidence"},
		{"", 0, "needs_evidence"},
		{analysispacks.OperationUnknown, .97, "needs_evidence"},
		{analysispacks.NotThisOperation, .97, "not_applicable"},
		{"writes_html", .97, "poor_practice"},
	} {
		server := namedStub(t, tc.answer, tc.probability)
		c, err := New("gemini", "", "key")
		if err != nil {
			t.Fatal(err)
		}
		c.UseEndpoint(server.URL, server.Client())
		u := html[0]
		a, _ := c.AssessTrace(context.Background(), u)
		server.Close()
		if a.Status != "completed" {
			t.Fatalf("%q: assessment %s %s", tc.answer, a.Status, a.Reason)
		}
		if _, ok := namedAnswer(a); ok == (tc.answer == "") {
			t.Errorf("%q: resolution saved %v", tc.answer, ok)
		}
		// The first choice of every family question gives the XSS policy Review; the answer
		// that the value is HTML keeps it.
		if tc.answer == "writes_html" && (a.FindingStatus != "needs_evidence" || strings.Contains(a.Reason, "named call")) {
			t.Errorf("%q: the family's status changed: %s %s", tc.answer, a.FindingStatus, a.Reason)
		}
		u.Assessment = a
		f := shown(u)
		if f.Status != tc.want {
			t.Errorf("%q at %.2f: shown %s, want %s (assessment %s)", tc.answer, tc.probability, f.Status, tc.want, a.FindingStatus)
		}
		if tc.want != "poor_practice" && (f.RecordType != "analysis" || f.Strategy != nil && (f.Strategy.Established || f.Strategy.Basis != nil && *f.Strategy.Basis == analysis.StrategyBasisPracticeRule)) {
			t.Errorf("%q: record %s, strategy %+v", tc.answer, f.RecordType, f.Strategy)
		}
	}
}

// The saved answer names the limit that the question is about, the name of the operation,
// also when another limit comes first.
func TestNamedOperationResolutionNamesItsLimit(t *testing.T) {
	c, err := New("gemini", "", "key")
	if err != nil {
		t.Fatal(err)
	}
	use := namedUse(analysispacks.NamedRedirectContract)
	use.Gaps = append([]analysis.Gap{{Kind: "framework_unknown", Detail: "the framework is not known", At: use.Sink.Span}}, use.Gaps...)
	r := c.namedResolution(use, nil, map[string]string{namedQuestion: analysispacks.OperationUnknown}, "m")
	if len(r) != 1 || r[0].Blocker == nil || r[0].Blocker.Kind != analysis.OperationFromName {
		t.Errorf("resolutions %+v, want one blocked by %s", r, analysis.OperationFromName)
	}
	use.Gaps = use.Gaps[:1] // an HTML record of a framework that is not known has no name gap
	if r := c.namedResolution(use, nil, map[string]string{namedQuestion: analysispacks.OperationUnknown}, "m"); len(r) != 1 || r[0].Blocker == nil || r[0].Blocker.Kind != "framework_unknown" {
		t.Errorf("resolutions %+v, want one blocked by framework_unknown", r)
	}
}
