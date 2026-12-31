package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	htmlstd "html"
	"regexp"
	"strings"
	"testing"
)

func TestHTMLPinsOnlyBundledSortingScript(t *testing.T) {
	r := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{testHTTPEntry(analysis.Route{ID: "r", Method: "GET", PathPattern: `/path/"<script>bad()</script>`})}}
	var out bytes.Buffer
	if err := HTML(&out, r); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	start := strings.Index(html, "<script>")
	end := strings.Index(html, "</script>")
	if start < 0 || end < start || strings.Count(html, "<script>") != 1 {
		t.Fatal("expected one bundled script")
	}
	actual := html[start+len("<script>") : end]
	hash := sha256.Sum256([]byte(actual))
	if actual != sortSource || !strings.Contains(htmlstd.UnescapeString(html), "script-src 'sha256-"+base64.StdEncoding.EncodeToString(hash[:])+"'") {
		t.Fatal("script differs from the bundled source or CSP hash")
	}
	for _, want := range []string{`data-sort="path"`, `class="sort-button" data-sort="vulnerable"`, `data-vulnerable="0" data-exposed="0" data-poor-practice="0" data-review="0" data-protected="0"`, `class="categories-heading"`, `data-path="/path/&#34;&lt;script&gt;bad()&lt;/script&gt;"`} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing sort structure or escaped attribute: %s", want)
		}
	}
	// Each table header sorts by its label, each of the six counts and
	// "Shown elsewhere"; no rule writes a color value outside :root.
	if strings.Count(html, "data-sort=") != 8*strings.Count(html, "data-sort-for=") || strings.Contains(html, "background:#f0f2f2") {
		t.Fatal("unexpected independent sort controls or shaded empty category")
	}
}

func TestHTMLHidesOnlyNotApplicableResultsByDefault(t *testing.T) {
	r := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{
		testHTTPEntry(analysis.Route{ID: "only", Method: "POST", PathPattern: "/only"}),
		testHTTPEntry(analysis.Route{ID: "mixed", Method: "POST", PathPattern: "/mixed"}),
	}, Uses: []analysis.CandidateUse{
		{ID: "only-insert", EntryID: "only", Kind: "nosql_query_candidate",
			APIModel: &analysis.APIModel{ID: "marsdb-collection-v1"},
			Completeness: &analysis.Completeness{Evidence: map[string][]analysis.Evidence{
				"sink_binding":                 {{Text: "collection binding"}},
				analysis.StoredDocumentOperand: {{Text: "document"}},
			}},
		},
		{ID: "mixed-insert", EntryID: "mixed", Kind: "outbound_http_candidate",
			Assessment: analysis.Assessment{Status: "completed", FindingStatus: "not_applicable"}},
		{ID: "mixed-review", EntryID: "mixed", Kind: "input_validation_candidate"},
	}}
	var out bytes.Buffer
	if err := HTML(&out, r); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`id="show-not-applicable" disabled`,
		`<strong data-figure="protected">0</strong>`, `<strong data-figure="not-applicable">2</strong>`,
		`data-gaps="0" data-path="/only" data-method="POST" data-vulnerable="0" data-exposed="0" data-poor-practice="0" data-review="0" data-protected="0" data-not-applicable="1" data-repair-rank="2">`,
		`data-gaps="0" data-path="/mixed" data-method="POST" data-vulnerable="0" data-exposed="0" data-poor-practice="0" data-review="1" data-protected="0" data-not-applicable="1" data-repair-rank="1">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
	if got := strings.Count(html, "<h4>No remediation for this claim</h4>"); got != 2 {
		t.Errorf("Not applicable remediation labels = %d, want 2", got)
	}
	if got := strings.Count(html, `data-record-status="not_applicable">`); got != 2 {
		t.Errorf("native Not applicable records = %d, want 2", got)
	}
	if !strings.Contains(sortSource, "!showNotApplicable && item.dataset.recordStatus") {
		t.Fatal("the scripted default applicability filter was lost")
	}
}

func TestInconclusiveDisplayPreservesRawAssessment(t *testing.T) {
	for _, value := range []string{"unknown", "uncertain", "needs_evidence"} {
		t.Run(value, func(t *testing.T) {
			if got := displayLabel(value); got != "Inconclusive" {
				t.Fatalf("displayLabel(%q) = %q", value, got)
			}
			u := analysis.CandidateUse{ID: "u", Kind: "outbound_http_candidate", Assessment: analysis.Assessment{
				Status: "completed", FindingStatus: "needs_evidence", Protection: value,
				Answers: map[string]string{"validation": value},
			}}
			r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{u}}
			uses := snapshot(t, u)
			var b bytes.Buffer
			if err := HTML(&b, r); err != nil {
				t.Fatal(err)
			}
			before, _ := json.Marshal(withAnswers(uses, r.Findings))
			if !strings.Contains(b.String(), "Assessed injection/use protection: Inconclusive.") || !strings.Contains(b.String(), "Model validation answer: Inconclusive.") {
				t.Fatal("human-facing judgment was not translated")
			}
			after, _ := json.Marshal(r.Uses)
			if !bytes.Equal(before, after) {
				t.Fatal("display label changed raw assessment")
			}
		})
	}
	if displayLabel("not_run") != "Not assessed" || displayLabel("failed") != "Assessment failed" {
		t.Fatal("execution status confused with an inconclusive judgment")
	}
}

func TestHumanFindingsPreserveEvidenceAndSeparateUncertainty(t *testing.T) {
	cases := []struct{ name, kind, gap, text, record, title string }{
		{"SQL text", "sql_query_candidate", "query_text_interpolated", "db.query(`SELECT ${value}`)", "finding", "SQL query text"},
		{"ORM value", "sql_query_candidate", "query_text_interpolated", "Model.findAll({[Op.like]: `%${value}%`})", "analysis", "library review"},
		{"NoSQL expression", "nosql_query_candidate", "query_text_interpolated", "collection.find({$where: 'id == '+id})", "finding", "NoSQL $where"},
		{"NoSQL document", "nosql_query_candidate", "query_document_unvalidated", "collection.update({_id: req.body.id})", "analysis", "type constraints need review"},
		{"unknown validator", "input_validation_candidate", "input_validation_unresolved", "req.body.email", "analysis", "validation needs review"},
		{"no validator observed", "input_validation_candidate", "input_validation_absent", "req.body.email", "analysis", "evidence is incomplete"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			u := analysis.CandidateUse{ID: "u", EntryID: "r", Kind: tt.kind, Sink: analysis.Evidence{Text: tt.text}, Dependencies: requestDependency(), Gaps: []analysis.Gap{{Kind: tt.gap}}, Assessment: analysis.Assessment{Status: "not_run"}}
			r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{u}}
			uses := snapshot(t, u)
			Enrich(r)
			before, _ := json.Marshal(withAnswers(uses, r.Findings)[0])
			f := r.Findings[0]
			if f.RecordType != tt.record || !strings.Contains(f.Title, tt.title) || len(f.Recommendations.Actions) == 0 || !strings.Contains(f.Uncertainty, "not run") {
				t.Fatalf("finding=%+v", f)
			}
			after, _ := json.Marshal(r.Uses[0])
			if !bytes.Equal(before, after) {
				t.Fatal("presentation changed detector evidence")
			}
			if tt.gap == "input_validation_unresolved" && !strings.Contains(f.Validation, "not been established") {
				t.Fatal(f.Validation)
			}
		})
	}
}

func TestHumanFindingAssessmentStatus(t *testing.T) {
	for _, tt := range []struct{ assessment, finding, record string }{{"completed", "protected_for_claim", "protection"}, {"completed", "supported_potential", "analysis"}, {"failed", "protected_for_claim", "analysis"}, {"not_run", "supported_potential", "analysis"}} {
		u := analysis.CandidateUse{Kind: "outbound_http_candidate", Assessment: analysis.Assessment{Status: tt.assessment, FindingStatus: tt.finding}}
		f := describe(u)
		if f.RecordType != tt.record {
			t.Fatalf("%+v -> %+v", tt, f)
		}
	}
}

func TestStandaloneHTMLGroupsAndEscapesSavedEvidence(t *testing.T) {
	hostile := `<script>alert('source')</script><img src="https://example.invalid/beacon">`
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Root: hostile, Entries: []analysis.EntryPoint{
		testHTTPEntry(analysis.Route{ID: "one", Method: "GET", PathPattern: "/same", Registration: analysis.Span{File: hostile, StartLine: 1}}),
		testHTTPEntry(analysis.Route{ID: "two", Method: "POST", PathPattern: "/same"}),
		testHTTPEntry(analysis.Route{ID: "empty", Method: "GET", PathPattern: "/empty"}),
	}, Uses: []analysis.CandidateUse{
		{ID: "u1", EntryID: "one", Kind: "nosql_query_candidate", Sink: analysis.Evidence{Text: hostile}, Dependencies: requestDependency(), Gaps: []analysis.Gap{{Kind: "query_text_interpolated"}}},
		{ID: "u2", EntryID: "two", Kind: "input_validation_candidate"},
		{ID: "u3", EntryID: "missing", Kind: "outbound_http_candidate"},
	}}
	var b bytes.Buffer
	if err := HTML(&b, r); err != nil {
		t.Fatal(err)
	}
	html := b.String()
	for _, want := range []string{"GET /same", "POST /same", "GET /empty", "Unresolved entry", "No established findings", "Remediation", "$where", "default-src 'none'"} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Count(html, `<details class="entry`) != 4 || strings.Count(html, `<article class="finding" `) != 3 {
		t.Fatal("lost or duplicated rows/findings")
	}
	for _, bad := range []string{"<img", "fetch(", "XMLHttpRequest"} {
		if strings.Contains(html, bad) {
			t.Fatalf("active or external content: %s", bad)
		}
	}
	if strings.Count(html, "<link") != 1 || !strings.Contains(html, `<link rel="icon" href="data:image/svg+xml,`) {
		t.Fatal("expected only the embedded SVG favicon link")
	}
	if strings.Count(html, "<script>") != 1 || !strings.Contains(html, "<script>"+sortSource+"</script>") {
		t.Fatal("report included a script other than the bundled sorter")
	}
	if !strings.Contains(html, "&lt;script&gt;") {
		t.Fatal("hostile source was not escaped")
	}
	var next bytes.Buffer
	if err := HTML(&next, r); err != nil {
		t.Fatal(err)
	}
	if b.String() != next.String() {
		t.Fatal("unstable output")
	}
}

func TestPoorPracticeRemainsActionableAcrossModelOutcomes(t *testing.T) {
	for _, tt := range []struct{ status, finding, protection string }{
		{"not_run", "", ""}, {"failed", "", ""}, {"completed", "needs_evidence", "uncertain"}, {"completed", "supported_potential", "insufficient"}, {"completed", "protected_for_claim", "sufficient"},
	} {
		u := analysis.CandidateUse{ID: "u", Kind: "sql_query_candidate", Sink: analysis.Evidence{Text: "db.query(`SELECT ${value}`)"}, Dependencies: requestDependency(), Gaps: []analysis.Gap{{Kind: "query_text_interpolated"}}, Assessment: analysis.Assessment{Status: tt.status, FindingStatus: tt.finding, Protection: tt.protection}}
		r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{u}}
		uses := snapshot(t, u)
		Enrich(r)
		original, _ := json.Marshal(withAnswers(uses, r.Findings)[0].Assessment)
		f := r.Findings[0]
		if f.RecordType != "finding" || f.Status != "poor_practice" {
			t.Fatalf("%+v -> %+v", tt, f)
		}
		after, _ := json.Marshal(r.Uses[0].Assessment)
		if !bytes.Equal(original, after) {
			t.Fatal("changed raw assessment")
		}
		result := SARIF(r)["runs"].([]any)[0].(map[string]any)["results"].([]any)[0].(map[string]any)
		if result["kind"] != "fail" || result["level"] != "warning" {
			t.Fatal("SARIF hid actionable practice")
		}
	}
}

func TestHTMLDefaultsToGroupedCountsThenRoutePath(t *testing.T) {
	r := &analysis.AnalysisReport{Entries: []analysis.EntryPoint{
		testHTTPEntry(analysis.Route{ID: "z", Method: "DELETE", PathPattern: "/z"}),
		testHTTPEntry(analysis.Route{ID: "b", Method: "GET", PathPattern: "/b"}),
		testHTTPEntry(analysis.Route{ID: "a-post", Method: "POST", PathPattern: "/a"}),
		testHTTPEntry(analysis.Route{ID: "a-get", Method: "GET", PathPattern: "/a"}),
	}, Uses: []analysis.CandidateUse{
		{ID: "finding", EntryID: "z", Kind: "sql_query_candidate", Dependencies: requestDependency(), Gaps: []analysis.Gap{{Kind: "query_text_interpolated"}}},
		{ID: "orphan", EntryID: "unresolved", Kind: "outbound_http_candidate"},
		{ID: "review", EntryID: "a-post", Kind: "outbound_http_candidate"},
		{ID: "protected", EntryID: "b", Kind: "outbound_http_candidate", Assessment: analysis.Assessment{Status: "completed", FindingStatus: "protected_for_claim"}},
	}}
	var out bytes.Buffer
	if err := HTML(&out, r); err != nil {
		t.Fatal(err)
	}
	previous := -1
	for _, id := range []string{"z", "a-post", "unresolved", "b", "a-get"} {
		position := strings.Index(out.String(), `data-entry-id="`+id+`"`)
		if position <= previous {
			t.Fatalf("route %s missing or out of order", id)
		}
		previous = position
	}
}

func TestConfirmedVulnerabilityKeepsValidationAsReviewCategory(t *testing.T) {
	u := analysis.CandidateUse{ID: "u", EntryID: "r", Kind: "sql_query_candidate", Sink: analysis.Evidence{Text: "query text"}, Dependencies: requestDependency(), Gaps: []analysis.Gap{{Kind: "query_text_interpolated"}, {Kind: "input_validation_absent"}}, APIModel: &analysis.APIModel{ID: "sequelize-raw-query-v1"}, Completeness: &analysis.Completeness{ClaimKind: "injection"}, Assessment: analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", Answers: map[string]string{"injection_protection": "vulnerable"}}}
	f := describe(u)
	if f.Status != "confirmed_vulnerability" || f.RecordType != "finding" {
		t.Fatalf("finding=%+v", f)
	}
	pills := rowTypePills([]htmlItem{{Finding: f, Use: u}})
	for _, p := range pills {
		if p.ID == "sql-injection" && p.Tone != "confirmed-vulnerability" {
			t.Fatal(p)
		}
		if p.ID == "input-validation" && p.Named != "review (1)" {
			t.Fatal("injection confirmation leaked into validation", p)
		}
	}
}

// TestValidationPillReadsItsOwnAnswer: the validation pill of a record counts
// by its status only when the settled answer of its own validation claim set
// that status (scanmeaning.ValidationSetsStatus); every other record is an
// open validation, a Review.
func TestValidationPillReadsItsOwnAnswer(t *testing.T) {
	validation := &analysis.Completeness{ClaimKind: "validation"}
	for _, tc := range []struct {
		name, status, state, answer string
		claim                       *analysis.Completeness
		gaps                        []analysis.Gap
		want                        string
	}{
		{"sufficient sets Protected", "protected_for_claim", "completed", "sufficient", validation, nil, "protected (1)"},
		{"insufficient sets Poor practice", "poor_practice", "completed", "insufficient", validation, nil, "poor practice (1)"},
		{"another claim", "poor_practice", "completed", "insufficient", &analysis.Completeness{ClaimKind: "injection"}, nil, "review (1)"},
		{"no claim", "protected_for_claim", "completed", "sufficient", nil, nil, "review (1)"},
		{"a blocking gap", "poor_practice", "completed", "insufficient", validation, []analysis.Gap{{Kind: "unknown_value"}}, "review (1)"},
		{"not answered", "protected_for_claim", "not_run", "sufficient", validation, nil, "review (1)"},
		{"the answer of another status", "poor_practice", "completed", "sufficient", validation, nil, "review (1)"},
		{"a potential issue", "supported_potential", "completed", "insufficient", validation, nil, "review (1)"},
	} {
		u := analysis.CandidateUse{Completeness: tc.claim, Assessment: analysis.Assessment{Status: tc.state, BlockingGaps: tc.gaps,
			Answers: map[string]string{"validation": tc.answer}}}
		pills := rowTypePills([]htmlItem{{Finding: analysis.Finding{TypeIDs: []string{"input-validation"}, Status: tc.status}, Use: u}})
		if len(pills) != 1 || pills[0].Named != tc.want || pills[0].Potential != 0 {
			t.Errorf("%s: %+v, want %s", tc.name, pills, tc.want)
		}
	}
}

func TestInconclusiveRenderingNeverUsesProtectedBadge(t *testing.T) {
	u := analysis.CandidateUse{ID: "x", Kind: "xss_candidate", XSS: &analysis.XSSFacts{Type: "stored", OutputContext: "html_text", Protection: "encoded", OriginResolved: true}, Assessment: analysis.Assessment{Status: "completed", FindingStatus: "needs_evidence", Protection: "uncertain", Answers: map[string]string{"xss_exposure": "unknown"}}}
	r := &analysis.AnalysisReport{Uses: []analysis.CandidateUse{u}}
	var out bytes.Buffer
	if err := HTML(&out, r); err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) != 1 || r.Findings[0].RecordType != "analysis" || r.Findings[0].Status != "needs_evidence" {
		t.Fatalf("inconclusive claim remains Protected: %+v", r.Findings)
	}
	if !strings.Contains(out.String(), `class="badge analysis status-needs_evidence"`) {
		t.Fatal("inconclusive claim did not retain its analysis status")
	}
	if strings.Contains(out.String(), `class="badge protection status-needs_evidence"`) {
		t.Fatal("Inconclusive badge inherits green protection styling")
	}
}

// TestClaimAppliesIsOneAnswer: whether a record's claim applies is asked once,
// of the record's outcome. "What remains" in a reason and in a record, and
// the guidance heading, read that answer, and the page template compares no
// status with a word of its own.
func TestClaimAppliesIsOneAnswer(t *testing.T) {
	for _, status := range append(scanmeaning.FinalStatuses(), "a_new_status") {
		for _, kind := range []string{"finding", "protection", "analysis"} {
			f := analysis.Finding{Status: status, RecordType: kind}
			want := analysis.OutcomeOf(f) != analysis.OutcomeNotApplicable
			if got := claimApplies(f); got != want {
				t.Errorf("%s %s: the claim applies is %t, want %t", kind, status, got, want)
			}
			if got := scopedGuidance(analysis.CandidateUse{Kind: "sql_query_candidate"}, f).Title != "No remediation for this claim"; got != want {
				t.Errorf("%s %s: the guidance heading says the claim applies %t, want %t", kind, status, got, want)
			}
		}
	}
	if m := regexp.MustCompile(`\{\{[^}]*\b(eq|ne)\b[^}]*Status[^}]*"[^}]*\}\}`).FindAllString(htmlSource, -1); len(m) != 0 {
		t.Errorf("the page template compares a status with a word of its own: %q", m)
	}
	if n := strings.Count(htmlSource, "{{if applies .Finding}}"); n != 2 {
		t.Errorf("the page template asks whether the claim applies %d times, want 2 (a record and a reason)", n)
	}
}

func TestHTMLAuditStyleHeader(t *testing.T) {
	repoID, rev := "juice-shop", "f189f521266f42c6bd05884468292000cee852ed"
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Root: "/tmp/juice-shop"}
	run := &analysis.RunManifest{Target: &analysis.RunTarget{RepositoryID: &repoID, Revision: &rev}}
	var out bytes.Buffer
	if err := HTMLPrepared(&out, prepareInPlace(r), run); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	for _, want := range []string{
		`<title>juice-shop · Code Scan Results</title>`,
		`<link rel="icon" href="data:image/svg+xml,`,
		`<header><div class="logo"><b aria-hidden="true">Z</b>Zazzles <span>Code Scan Results</span></div><h1>juice-shop</h1>`,
		`Revision <code>f189f521266f42c6bd05884468292000cee852ed</code>`,
		`data-review-presentation="saved"`,
		`<nav><a href="#server-entries">Server / API</a> <a href="#browser-entries">Browser</a> <a href="#evidence">Evidence</a></nav></header>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing Audit-style header fragment %q", want)
		}
	}
}

func TestReportTargetTitleAndRevisionFallbacks(t *testing.T) {
	empty := "   "
	hostile := `<script>alert("x")</script>`
	for _, tc := range []struct {
		name string
		root string
		run  *analysis.RunManifest
		want string
	}{
		{"repository id wins", "/tmp/other", &analysis.RunManifest{Target: &analysis.RunTarget{RepositoryID: strPtr("my-app")}}, "my-app"},
		{"blank repository id falls back to root", "/tmp/my-repo/", &analysis.RunManifest{Target: &analysis.RunTarget{RepositoryID: &empty}}, "my-repo"},
		{"windows backslash path", `C:\work\demo-app\`, nil, "demo-app"},
		{"empty root fallback", "   ", nil, "Source findings"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := reportTargetTitle(tc.root, tc.run); got != tc.want {
				t.Errorf("reportTargetTitle(%q) = %q, want %q", tc.root, got, tc.want)
			}
		})
	}
	if got := reportTargetRevision(nil); got != "" {
		t.Errorf("reportTargetRevision(nil) = %q, want empty", got)
	}
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Root: hostile}
	run := &analysis.RunManifest{Target: &analysis.RunTarget{RepositoryID: &hostile, Revision: &hostile}}
	var out bytes.Buffer
	if err := HTMLPrepared(&out, prepareInPlace(r), run); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	if strings.Contains(html, hostile) || !strings.Contains(html, "&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;") {
		t.Fatal("Target or TargetRevision was not HTML-escaped")
	}
}

func TestBuildReviewSummaryAndObservationTile(t *testing.T) {
	// Empty Review returns nil summary and zero counts.
	emptyReport := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Root: "empty"}
	emptyPrepared := prepareInPlace(emptyReport)
	if sum, c, o := buildReviewSummary(emptyReport, emptyPrepared.Homes); sum != nil || c != 0 || o != 0 {
		t.Fatalf("empty review = (%v, %d, %d), want (nil, 0, 0)", sum, c, o)
	}

	span := func(line int) analysis.Evidence {
		return analysis.Evidence{Text: "op()", Span: analysis.Span{File: "app.js", StartLine: line, EndLine: line, StartByte: line * 10, EndByte: line*10 + 4}}
	}
	r := &analysis.AnalysisReport{
		SchemaVersion: analysis.ReportSchemaVersion,
		Root:          "review-app",
		Entries:       []analysis.EntryPoint{testHTTPEntry(analysis.Route{ID: "r1", Method: "GET", PathPattern: "/a"})},
		Uses: []analysis.CandidateUse{
			{ID: "u-judged", EntryID: "r1", Kind: "nosql_query_candidate", Sink: span(1), Assessment: analysis.Assessment{Status: "completed", FindingStatus: "needs_evidence"}},
			{ID: "u-limits", EntryID: "r1", Kind: "nosql_query_candidate", Sink: span(2), Completeness: &analysis.Completeness{Judged: []analysis.Gap{{Kind: "unknown_transfer"}}}, Assessment: analysis.Assessment{Status: "completed", FindingStatus: "needs_evidence"}},
			{ID: "u-blocked", EntryID: "r1", Kind: "ssrf_candidate", Sink: span(3), Assessment: analysis.Assessment{Status: "not_run", Reason: "blocker_unresolvable: work_limit"}},
			{ID: "u-dest", EntryID: "r1", Kind: "log_sink_candidate", Sink: span(4), Assessment: analysis.Assessment{Status: "not_run", Reason: "configured_destination_credential_role_unresolved"}},
			{ID: "u-failed", EntryID: "r1", Kind: "sql_query_candidate", Sink: span(5), Assessment: analysis.Assessment{Status: "failed", Reason: "provider timeout"}},
			{ID: "u-filtered", EntryID: "r1", Kind: "input_validation_candidate", Sink: span(6), Assessment: analysis.Assessment{Status: "not_run", Reason: "skipped by --skip-family"}},
			{ID: "u-val", EntryID: "r1", Kind: "input_validation_candidate", Sink: span(7), Assessment: analysis.Assessment{Status: "not_run", Reason: "validation_evidence_missing: needs field_policy"}},
			{ID: "u-xssdata", EntryID: "r1", Kind: "xss_data_candidate", Sink: span(8), Assessment: analysis.Assessment{Status: "not_run", Reason: "API data has no linked rendering claim to assess."}},
			{ID: "u-outbound", EntryID: "r1", Kind: "outbound_http_candidate", Sink: span(9), Assessment: analysis.Assessment{Status: "not_run"}},
			// Same sink span as u-val (line 7) with a real claim -> mixed problem counts as claim problem, not observation.
			{ID: "u-mixed", EntryID: "r1", Kind: "input_validation_candidate", Sink: span(7), Assessment: analysis.Assessment{Status: "failed", Reason: "error"}},
		},
	}
	var out bytes.Buffer
	if err := HTML(&out, r); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	// Verify safe lookup fallback when a finding's UseID is absent from r.Uses.
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatal(err)
	}
	r.Findings = append(r.Findings, analysis.Finding{ID: "f-orphan", UseID: "missing-use", EntryID: "r1", Status: "needs_review", RecordType: "analysis"})
	sum, probClaims, probObs := buildReviewSummary(r, h)
	if sum == nil || sum.Total != 11 || sum.Observations != 3 || sum.Claims != 8 {
		t.Fatalf("summary = %+v, want total=11 claims=8 obs=3", sum)
	}
	if probObs != 2 || probClaims < 7 {
		t.Fatalf("problem split claims=%d obs=%d, want obs=2 (xssdata + outbound; mixed line 7 is claim)", probClaims, probObs)
	}
	for _, want := range []string{
		`data-figure="review-observations">2<`,
		`Code that should be reviewed (10 evidence records)`,
		`<th scope="col">Category</th>`,
		`Configured destination role unresolved`,
		`Assessment failed or incomplete`,
		`Not assessed (offline, filtered or stopped)`,
		`Ingress reads without validation or declared policy`,
		`Unlinked API data responses`,
		`Outbound call observations`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered HTML missing %q", want)
		}
	}
}

func strPtr(s string) *string { return &s }
