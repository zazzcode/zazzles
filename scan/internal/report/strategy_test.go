package report

import (
	"html/template"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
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
			if err := analysis.ValidateStrategy(s, u, f.Status); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
}

// TestPracticeRuleBasis holds the one rule of the writer that both readers
// check: the basis is practice_rule exactly when the status asks for a repair
// and the assessment did not set it. A confirmation with a blocking gap does
// not set an exposure.
func TestPracticeRuleBasis(t *testing.T) {
	blocker := []analysis.Gap{{Kind: "evidence_missing"}}
	answers := map[string]string{"log_exposure": "vulnerable"}
	for _, tc := range []struct {
		name, status string
		a            analysis.Assessment
		rule         bool
	}{
		{"an exposure, not judged", "confirmed_data_exposure", analysis.Assessment{Status: "not_run"}, true},
		{"an exposure, failed", "confirmed_data_exposure", analysis.Assessment{Status: "failed", FindingStatus: "confirmed_vulnerability", Answers: answers}, true},
		{"an exposure, judged open", "confirmed_data_exposure", analysis.Assessment{Status: "completed", FindingStatus: "needs_evidence", Answers: answers}, true},
		{"an exposure, confirmed", "confirmed_data_exposure", analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", Answers: answers}, false},
		{"an exposure, judged a poor practice", "confirmed_data_exposure", analysis.Assessment{Status: "completed", FindingStatus: "poor_practice", Answers: answers}, false},
		{"an exposure, confirmed with a blocker", "confirmed_data_exposure", analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", Answers: answers, BlockingGaps: blocker}, true},
		{"an exposure, judged a poor practice with a blocker", "confirmed_data_exposure", analysis.Assessment{Status: "completed", FindingStatus: "poor_practice", Answers: answers, BlockingGaps: blocker}, true},
		{"a poor practice, not judged", "poor_practice", analysis.Assessment{Status: "not_run"}, true},
		{"a poor practice, judged protected", "poor_practice", analysis.Assessment{Status: "completed", FindingStatus: "protected_for_claim", Answers: answers}, true},
		{"a poor practice, judged so", "poor_practice", analysis.Assessment{Status: "completed", FindingStatus: "poor_practice", Answers: answers}, false},
		{"a poor practice, judged so with a blocker", "poor_practice", analysis.Assessment{Status: "completed", FindingStatus: "poor_practice", Answers: answers, BlockingGaps: blocker}, false},
		{"a vulnerability, confirmed", "confirmed_vulnerability", analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", Answers: answers}, false},
		{"a review", "needs_review", analysis.Assessment{Status: "not_run"}, false},
		{"a review, judged open", "needs_evidence", analysis.Assessment{Status: "completed", FindingStatus: "needs_evidence", Answers: answers}, false},
	} {
		u := statusUse("log_sink_candidate", tc.a)
		s := StrategyFor(u, tc.status)
		if s.Basis == nil || (*s.Basis == analysis.StrategyBasisPracticeRule) != tc.rule {
			t.Errorf("%s: %+v, want a practice rule %v", tc.name, s, tc.rule)
			continue
		}
		// What the writer writes, the reader accepts.
		if err := analysis.ValidateStrategy(&s, u, tc.status); err != nil {
			t.Errorf("%s: %v", tc.name, err)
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
		{"confirmed", `<strong>Repair strategy</strong>: Map names to a fixed list <code>map-names-to-a-list</code></p>`},
		{"review", `<strong>Repair strategy</strong>: Bind outside values apart from the statement <code>bind-values</code> · pattern to check</p>`},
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

// TestStrategySentenceFitsEveryOrigin holds the coverage rule where code can
// check it: records whose values come only from storage or a file, and an
// upload the assessment found not served, get a strategy whose title and
// pattern name neither the request nor serving.
func TestStrategySentenceFitsEveryOrigin(t *testing.T) {
	stored := func(kind string) []analysis.Dependency {
		return []analysis.Dependency{{Source: analysis.Evidence{Kind: kind, Text: "row.value", Span: analysis.Span{File: "handler.ts", StartLine: 1}}}}
	}
	for _, tt := range []struct {
		name, kind string
		a          analysis.Assessment
		origin     string
		words      []string
		want       string
	}{
		{"SQL text from storage", "sql_query_candidate", analysis.Assessment{Status: "not_run"}, "storage_source", []string{"request"}, "bind-values"},
		{"SQL text from a file", "sql_query_candidate", analysis.Assessment{Status: "not_run"}, "file_read", []string{"request"}, "bind-values"},
		{"$where text from storage", "nosql_query_candidate", analysis.Assessment{Status: "not_run"}, "storage_source", []string{"request"}, "remove-dynamic-code"},
		{"stored statement text judged", "sql_query_candidate", analysis.Assessment{Status: "completed", FindingStatus: "needs_evidence",
			Answers: map[string]string{"operation": "runs_sql", "request_control": "statement_text"}}, "storage_source", []string{"request"}, "bind-values"},
		{"upload not served", "file_upload_candidate", analysis.Assessment{Status: "completed", FindingStatus: "needs_evidence",
			Answers: map[string]string{"execution_exposure": "not_served", "type_restriction": "none"}}, "input_source", []string{"serve", "run", "place"}, "restrict-stored-files"},
	} {
		u := statusUse(tt.kind, tt.a)
		u.Dependencies = stored(tt.origin)
		f := describe(u)
		if f.Strategy == nil || f.Strategy.Primary == nil || *f.Strategy.Primary != tt.want {
			t.Errorf("%s: %s %+v", tt.name, f.Status, f.Strategy)
			continue
		}
		s, _ := analysispacks.StrategyByID(tt.want)
		text := strings.ToLower(s.Title + " " + s.Pattern)
		for _, w := range tt.words {
			if strings.Contains(text, w) {
				t.Errorf("%s (%s): %q says %q", tt.name, f.Status, text, w)
			}
		}
	}
}
