package judge

import (
	"context"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

// A text with markup that a function returns which the project does not call: the request
// says how the scanner knows it and that its use was not read, never that it is sent. The
// scanner's own rule leaves the record in Review; only the answer that the text is written
// as HTML gives it the status of a route.
func TestReturnedTextOfAFunction(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"python": {"a.py": "from flask import request\ndef deny():\n    return '<b>' + request.args['x']\napp.before_request(deny)\n"},
		"php":    {"a.php": "<?php\nfunction deny() {\n    return '<b>' . $_GET['x'];\n}\n$app->add('deny');\n"},
	} {
		uses := namedHTMLUses(t, files)
		if len(uses) != 1 || !analysis.ReturnsUnreadText(uses[0]) {
			t.Fatalf("%s: %+v", name, uses)
		}
		u := uses[0]
		c, err := New("gemini", "", "key")
		if err != nil {
			t.Fatal(err)
		}
		p, err := c.payload(u)
		if err != nil {
			t.Fatal(err)
		}
		text := string(p)
		for part, want := range map[string]int{
			"because a function that the project does not call returns it and it holds markup; what the caller of the function does with the returned text was not read": 1,
			"A function that the project does not call returns text with HTML markup.":                                                                                   2, // the guidance and the record
			namedQuestion:                        1,
			analysis.FunctionOriginQuestion:      1,
			"The handler belongs to a framework": 0,
			"The handler of a framework":         0,
			"a call named after a response":      0,
			"A call named after a response":      0,
		} {
			if got := strings.Count(text, part); got < want || want == 0 && got > 0 {
				t.Errorf("%s: %q %d times, want %d", name, part, got, want)
			}
		}
		if f := shownReport(u).Findings[0]; f.Status != "needs_review" || f.RecordType != "analysis" {
			t.Errorf("%s: without a model: %s %s", name, f.Status, f.RecordType)
		}
		for _, tc := range []struct {
			answer      string
			probability float64
			want        string
		}{
			{analysispacks.NotThisOperation, .97, "not_applicable"},
			{analysispacks.NotThisOperation, .8, "needs_evidence"},
			{analysispacks.OperationUnknown, .97, "needs_evidence"},
			{"", 0, "needs_evidence"},
			{"writes_html", .97, "poor_practice"},
		} {
			server := namedStub(t, tc.answer, tc.probability)
			c.UseEndpoint(server.URL, server.Client())
			judged := u
			judged.Assessment, _ = c.AssessTrace(context.Background(), u)
			server.Close()
			if judged.Assessment.Status != "completed" {
				t.Fatalf("%s %q: %s", name, tc.answer, judged.Assessment.Reason)
			}
			if r, ok := namedAnswer(judged.Assessment); ok && (r.Blocker == nil || r.Blocker.Kind != analysis.ReturnedTextUnread) {
				t.Errorf("%s %q: the answer names the limit %+v", name, tc.answer, r.Blocker)
			}
			if f := shownReport(judged).Findings[0]; f.Status != tc.want {
				t.Errorf("%s %q at %.2f: %s, want %s", name, tc.answer, tc.probability, f.Status, tc.want)
			}
		}
	}
}

func shownReport(u analysis.CandidateUse) *analysis.AnalysisReport {
	r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{u}}
	report.Enrich(r)
	return r
}
