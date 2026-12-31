package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Two uses of the same operation. Only the function has a finding.
func practiceReport() *analysis.AnalysisReport {
	r := homePageReport()
	u, f := r.Uses[0], r.Findings[0]
	u.Kind = "nosql_query_candidate"
	f.TypeIDs = []string{"nosql-injection"}
	f.Title = "Route needs review"
	f.AssessmentState = "not_run"
	f.Summary = "Check the route separately."
	u.Assessment.Status = "not_run"
	r.Uses = []analysis.CandidateUse{u}
	r.Findings = []analysis.Finding{f}
	u.ID, u.EntryID, u.InvocationContextID = "fn-use", "job", "ctx-job"
	u.Gaps = []analysis.Gap{{Kind: "query_text_interpolated"}, {Kind: "validation_type_only"}}
	u.Assessment = analysis.Assessment{Status: "completed", Protection: "uncertain", FindingStatus: "needs_evidence"}
	f.ID, f.UseID, f.EntryID = "fn-finding", u.ID, u.EntryID
	f.Status, f.RecordType, f.AssessmentState = "poor_practice", "finding", "completed"
	f.Title = "A value is built into a NoSQL $where expression"
	f.Summary, f.Validation, f.Protection = "Keep the saved guidance.", "Input <field>", "Protection evidence"
	f.Uncertainty = "Saved limit"
	f.Recommendations.Title = "Existing repair"
	r.Uses = append(r.Uses, u)
	r.Findings = append(r.Findings, f)
	r.SharedCode = analysis.SharedCode(r)
	analysis.SetProtectionAnswers(r)
	return r
}

func TestPracticeCard(t *testing.T) {
	r := practiceReport()
	before, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	page := renderSharedHTML(t, r)
	again := renderSharedHTML(t, r)
	after, err := json.Marshal(r)
	if err != nil || !bytes.Equal(before, after) || page != again {
		t.Fatal("report changed during rendering", err)
	}
	_, card, found := strings.Cut(page, `<section class="problem"`)
	if !found {
		t.Fatal("missing shared problem")
	}
	card, _, _ = strings.Cut(card, "</section>")
	visible, details, ok := strings.Cut(card, `<details class="evidence practice"><summary>Assessment and repair</summary>`)
	if !ok {
		t.Fatal("missing assessment disclosure")
	}
	for _, part := range []string{
		"NoSQL Injection check", "2 evidence groups", "Poor practice · 1 function entry",
		"Review · 1 route", "GET /r00", "nightly", "Vulnerability unconfirmed.", "$where", "input restriction",
	} {
		if !strings.Contains(visible, part) {
			t.Errorf("missing %q above the details", part)
		}
	}
	inside, rest, closed := strings.Cut(details, "</details>")
	if !closed || !strings.Contains(rest, "Check the route separately.") {
		t.Error("the route needs its own explanation")
	}
	for _, part := range []string{
		"Keep the saved guidance.", "Input &lt;field&gt;", "Protection evidence", "Saved limit", "Existing repair",
	} {
		if strings.Contains(visible, part) || !strings.Contains(inside, part) {
			t.Errorf("expected %q in the disclosure only", part)
		}
	}
	if strings.Contains(card, "affects 2") || strings.Count(card, "Vulnerability unconfirmed.") != 1 || strings.Contains(card, "Input <field>") {
		t.Error("misleading reach, repeated verdict or raw field")
	}
	head, _, _ := strings.Cut(visible, "</h4>")
	if !strings.Contains(head, ">Poor practice</span> NoSQL Injection check") {
		t.Errorf("wrong visible heading %s", head)
	}
	for _, tc := range []struct{ result, label, id string }{
		{"Poor practice · 1 function entry", "nightly", "fn-finding"},
		{"Review · 1 route", "GET /r00", "finding-use-000"},
	} {
		link := reviewAnchor("finding", tc.id)
		chip := tc.result + `</span><a data-review-link href="#` + link + `">` + tc.label + `</a>`
		if !strings.Contains(visible, chip) || !strings.Contains(card, `id="`+link+`"`) {
			t.Errorf("%s should link to %s", tc.label, tc.id)
		}
	}
	u, f := r.Uses[0], r.Findings[0]
	u.ID, u.EntryID, u.InvocationContextID = "extra", "job", "extra-context"
	f.ID, f.UseID, f.EntryID = "other", u.ID, u.EntryID
	r.Uses = append(r.Uses, u)
	r.Findings = append(r.Findings, f)
	r.SharedCode = analysis.SharedCode(r)
	page = renderSharedHTML(t, r)
	if !strings.Contains(page, "have records with different results here") {
		t.Error("lost overlapping outcomes")
	}
	r.Findings[0].RecordType, r.Findings[0].Status = "finding", "confirmed_vulnerability"
	r.SharedCode = analysis.SharedCode(r)
	analysis.SetProtectionAnswers(r)
	page = renderSharedHTML(t, r)
	_, problem, _ := strings.Cut(page, `<section class="problem"`)
	head, _, _ = strings.Cut(problem, "</h4>")
	if !strings.Contains(head, ">Confirmed vulnerability</span>") || strings.Contains(head, "unconfirmed") {
		t.Errorf("changed the confirmed headline %s", head)
	}
	problem, _, _ = strings.Cut(problem, "</section>")
	if !strings.Contains(problem, "Poor practice for nightly · Vulnerability unconfirmed.") {
		t.Error("unconfirmed result must name the function when another caller is confirmed")
	}
	if !strings.Contains(problem, `href="#`+reviewAnchor("finding", r.Findings[0].ID)+`">GET /r00</a>`) {
		t.Error("confirmed route must keep its own link")
	}
}

func TestPracticeReach(t *testing.T) {
	r := practiceReport()
	q := homePageReport()
	r.Uses = append(r.Uses, q.Uses[3])
	r.Findings = append(r.Findings, q.Findings[3])
	r.SharedCode = analysis.SharedCode(r)
	analysis.SetProtectionAnswers(r)
	parts := strings.Split(renderSharedHTML(t, r), `<section class="problem"`)
	if len(parts) != 3 {
		t.Fatalf("got %d problems, want two", len(parts)-1)
	}
	first, _, _ := strings.Cut(parts[1], "</section>")
	second, _, _ := strings.Cut(parts[2], "</section>")
	if !strings.Contains(first, "NoSQL Injection check · reached by 2 of the 3") ||
		strings.Contains(first, "affects 2") || !strings.Contains(first, "Vulnerability unconfirmed.") ||
		!strings.Contains(second, "reached by 1 of the 3") || !strings.Contains(second, "GET /r01") ||
		strings.Contains(second, "Vulnerability unconfirmed.") {
		t.Error("keep the explanation and the number of callers with the right problem")
	}
}

func TestPracticeDetails(t *testing.T) {
	for _, part := range []string{"settings", "entry"} {
		t.Run(part, func(t *testing.T) {
			// Check both contexts independently on reports without shared records.
			r := practiceReport()
			r.Uses, r.Findings = r.Uses[1:], r.Findings[1:]
			u := &r.Uses[0]
			u.FunctionID = ""
			if part == "settings" {
				u.Kind = "configuration_candidate"
				r.Findings[0].Title = "Check a setting <name>"
				u.Configuration = &analysis.ConfigurationFacts{Check: "existing", Scope: "project"}
				u.SettingScope = &analysis.SettingScope{Kind: analysis.SettingApplication, ApplicationID: "app1"}
				r.Findings[0].TypeIDs = []string{"insecure-configuration"}
			}
			r.SharedCode = analysis.SharedCode(r)
			page := renderSharedHTML(t, r)
			if strings.Count(page, "Vulnerability unconfirmed.") != 1 || !strings.Contains(page, "Saved limit") || !strings.Contains(page, "Existing repair") {
				t.Error("show the verdict once and retain details")
			}
			if part == "settings" && (!strings.Contains(page, "Check a setting &lt;name&gt;") || strings.Contains(page, "Check a setting <name>")) {
				t.Error("escaped setting title")
			}
			if strings.Contains(page, "input restriction") != (part == "entry") {
				t.Error("wrong query explanation")
			}
		})
	}
}

func TestPracticeExplanation(t *testing.T) {
	r := practiceReport()
	for _, tc := range []struct {
		name, kind, state, answer string
		limit                     bool
		want                      string
	}{
		{"NoSQL", "nosql_query_candidate", "completed", "uncertain", true, "The code adds a value to a $where expression as text. The scan could not tell whether the input restriction protects this query."},
		{"SQL", "sql_query_candidate", "completed", "unknown", false, "The code adds a value directly to the SQL text. The scan could not determine whether this query is protected."},
		{"no assessment", "nosql_query_candidate", "not_run", "uncertain", true, "The code adds a value to a $where expression as text."},
		{"failed", "sql_query_candidate", "failed", "uncertain", true, "The code adds a value directly to the SQL text."},
		{"protection", "sql_query_candidate", "completed", "protected", true, "The code adds a value directly to the SQL text."},
		{"unrelated", "other", "completed", "uncertain", true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := r.Uses[1]
			u.Kind = tc.kind
			u.Assessment.Status, u.Assessment.Protection = tc.state, tc.answer
			if !tc.limit {
				u.Gaps = u.Gaps[:1]
			}
			if got := practiceDetail(&u); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
	c := &reviewCaller{Finding: &r.Findings[1], Use: &r.Uses[1]}
	other := &reviewCaller{Finding: c.Finding, Use: &r.Uses[0]}
	item := htmlItem{Finding: *c.Finding, Use: *c.Use, Callers: []*reviewCaller{c, other}}
	reason := htmlReason{Groups: []*htmlEvidenceGroup{{Records: []*htmlHomeRecord{{reviewCaller: c}, {reviewCaller: other}}}}}
	for _, line := range []*practiceLine{item.Practice(), reason.Practice()} {
		if line == nil || line.Detail != "" {
			t.Fatal("shared the first record's explanation")
		}
		given := reasonParts{Validation: true, Protection: true, Uncertainty: true, Repair: true}
		if line.Fold(given) {
			t.Error("empty disclosure for repeated details")
		}
		given.Repair = false
		if !line.Fold(given) {
			t.Error("missing disclosure for a distinct repair")
		}
	}
	other.Finding = &r.Findings[0]
	if item.Practice() != nil || reason.Practice() != nil {
		t.Error("shared a verdict across different outcomes")
	}
}
