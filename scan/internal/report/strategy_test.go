package report

import (
	"html/template"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestPracticeRuleStrategy is AC-2 of the strategy index: each scanner rule
// that sets poor practice gets its strategy with basis practice_rule, both
// without a judgment and beside an answer that says the use is protected.
func TestPracticeRuleStrategy(t *testing.T) {
	for _, tt := range []struct {
		name, kind string
		edit       func(*analysis.CandidateUse)
		protected  map[string]string
		want       string
	}{
		{"SQL query text", "sql_query_candidate", nil, map[string]string{"injection_protection": "protected"}, "bind-values"},
		{"NoSQL query text", "nosql_query_candidate", nil, map[string]string{"injection_protection": "protected"}, "remove-dynamic-code"},
		{"XSS raw output", "xss_candidate", nil, map[string]string{"xss_exposure": "protected", "output_context": "html_text"}, "encode-for-the-output"},
		{"logged protocol credential", "log_sink_candidate", func(u *analysis.CandidateUse) {
			u.Gaps = []analysis.Gap{{Kind: "log_protocol_credential"}}
		}, map[string]string{"log_exposure": "protected"}, "keep-secrets-out-of-output"},
		{"logged request line credential", "log_sink_candidate", func(u *analysis.CandidateUse) {
			u.Gaps = []analysis.Gap{{Kind: "log_request_line_credential"}}
		}, map[string]string{"log_exposure": "protected"}, "keep-secrets-out-of-output"},
		{"client-chosen upload type", "file_upload_candidate", nil, map[string]string{"execution_exposure": "not_served", "type_restriction": "none"}, "restrict-stored-files"},
	} {
		for _, a := range []analysis.Assessment{
			{Status: "not_run"},
			{Status: "completed", FindingStatus: "protected_for_claim", Protection: "sufficient", Answers: tt.protected},
		} {
			name := tt.name + "/" + a.Status
			u := statusUse(tt.kind, a)
			if tt.edit != nil {
				tt.edit(&u)
			}
			f := describe(u)
			if f.Status != "poor_practice" {
				t.Fatalf("%s: fixture is %s, not a practice-rule finding", name, f.Status)
			}
			s := f.Strategy
			if s == nil || s.Primary == nil || *s.Primary != tt.want || s.Basis == nil || *s.Basis != analysis.StrategyBasisPracticeRule || !s.Established {
				t.Errorf("%s: strategy %+v, want %s by practice_rule", name, s, tt.want)
				continue
			}
			if len(s.Matched) != 0 {
				t.Errorf("%s: a protected answer matched a selector: %v", name, s.Matched)
			}
			answers := map[string]string{}
			if a.Status == "completed" {
				answers = a.Answers
			}
			if err := analysis.ValidateStrategy(s, f.Status, answers); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
}

// TestStrategyFollowsFinalStatus holds describe to selecting from the final
// status: a not-applicable record gets no strategy even beside an answer that
// would select one, an unjudged review record gets the pattern to check, and
// an observation kind gets none.
func TestStrategyFollowsFinalStatus(t *testing.T) {
	protected := describe(statusUse("deserialization_candidate", analysis.Assessment{Status: "completed", FindingStatus: "not_applicable", Answers: map[string]string{"deserialization_exposure": "vulnerable"}}))
	if protected.Status != "not_applicable" || protected.Strategy == nil || protected.Strategy.Primary != nil || *protected.Strategy.Reason != analysis.StrategyNoRepairForStatus {
		t.Errorf("not applicable: %s %+v", protected.Status, protected.Strategy)
	}
	review := describe(statusUse("command_execution_candidate", analysis.Assessment{Status: "not_run"}))
	if review.Strategy == nil || review.Strategy.Primary == nil || *review.Strategy.Primary != "constrain-the-process-call" || review.Strategy.Established ||
		*review.Strategy.Basis != analysis.StrategyBasisKind {
		t.Errorf("review: %s %+v", review.Status, review.Strategy)
	}
	outbound := describe(analysis.CandidateUse{ID: "o", Kind: "outbound_http_candidate", Assessment: analysis.Assessment{Status: "not_run"}})
	if outbound.Strategy == nil || outbound.Strategy.Primary != nil || *outbound.Strategy.Reason != analysis.StrategyNoStrategyForKind {
		t.Errorf("outbound: %+v", outbound.Strategy)
	}
}

// TestHTMLStrategy shows the strategy title and ID above the recommendation,
// marks a Review record's strategy as the pattern to check, shows an unknown
// ID as written and shows nothing for a report without strategies.
func TestHTMLStrategy(t *testing.T) {
	confirmed := analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", QuestionVersion: "sql-text-operation-v1",
		Answers: map[string]string{"operation": "runs_sql", "request_control": "name", "injection_protection": "vulnerable"}}
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion}
	for id, a := range map[string]analysis.Assessment{"confirmed": confirmed, "review": {Status: "not_run"}, "future": {Status: "not_run"}, "older": {Status: "not_run"}} {
		r.Entries = append(r.Entries, testHTTPEntry(analysis.Route{ID: "entry-" + id, Method: "GET", PathPattern: "/" + id}))
		r.Uses = append(r.Uses, answerUse(id, a))
	}
	Enrich(r)
	byUse := map[string]*analysis.Finding{}
	for i := range r.Findings {
		byUse[r.Findings[i].UseID] = &r.Findings[i]
	}
	// The fixture has no claim evidence; present it as the policy's finding.
	established := byUse["use-confirmed"]
	established.Status, established.RecordType = "confirmed_vulnerability", "finding"
	strategy := StrategyFor(r.Uses[slices.IndexFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.ID == "use-confirmed" })], established.Status)
	established.Strategy = &strategy
	future := "a-strategy-of-a-later-build"
	byUse["use-future"].Strategy.Primary = &future
	byUse["use-older"].Strategy = nil
	html := renderAnswers(t, r)
	for _, tt := range []struct{ id, want string }{
		{"confirmed", `<strong>Repair strategy</strong>: Map request names to a fixed list <code>map-names-to-a-list</code></p>`},
		{"review", `<strong>Repair strategy</strong>: Bind request values apart from the statement <code>bind-values</code> · pattern to check</p>`},
		{"future", `<strong>Repair strategy</strong>: a-strategy-of-a-later-build <code>a-strategy-of-a-later-build</code> · pattern to check</p>`},
	} {
		f := byUse["use-"+tt.id]
		article := html[strings.LastIndex(html[:strings.Index(html, f.ID)], "<article"):]
		article = article[:strings.Index(article, "</article>")]
		at, rec := strings.Index(article, tt.want), strings.Index(article, "<h4>"+template.HTMLEscapeString(f.Recommendations.Title)+"</h4>")
		if at < 0 || rec < 0 || at > rec {
			t.Errorf("%s (%s): strategy line missing or not above the recommendation: %v", tt.id, f.Status, f.Strategy)
		}
	}
	if strings.Count(html, `class="strategy"`) != 3 {
		t.Errorf("strategy lines = %d, want 3 (none for the older finding)", strings.Count(html, `class="strategy"`))
	}
}
