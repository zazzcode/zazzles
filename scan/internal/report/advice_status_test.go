package report

import (
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const reviewAdviceTitle = "Resolve the specific claim blockers"

// statusUse returns a synthetic use of kind carrying the family facts its
// presentation reads, so every describe step for the kind runs.
func statusUse(kind string, a analysis.Assessment) analysis.CandidateUse {
	u := analysis.CandidateUse{ID: "use:" + kind, Kind: kind, Dependencies: requestDependency(), Assessment: a,
		Sink:         analysis.Evidence{Text: "operation(value)", Span: analysis.Span{File: "handler.ts", StartLine: 7}},
		Completeness: &analysis.Completeness{ClaimKind: "injection"}}
	switch kind {
	case "code_execution_candidate", "template_injection_candidate":
		u.Code = &analysis.CodeFacts{}
	case "open_redirect_candidate":
		u.Redirect = &analysis.RedirectFacts{}
	case "file_upload_candidate":
		u.Upload = &analysis.UploadFacts{ExtensionOrigin: "client"}
	case analysis.DeserializationKind:
		u.Deserialization = &analysis.DeserializationFacts{}
	case "xss_candidate":
		u.XSS = &analysis.XSSFacts{Protection: "raw", OutputContext: "html_text", OriginResolved: true}
	case "command_execution_candidate":
		u.Command = &analysis.CommandFacts{}
	case "path_traversal_candidate":
		u.Path = &analysis.PathFacts{}
	case "ssrf_candidate":
		u.Outbound = &analysis.OutboundFacts{}
	case analysis.ExposureKind:
		u.Exposure = &analysis.ExposureFacts{}
	case analysis.MassAssignmentKind:
		u.MassAssignment = &analysis.MassAssignmentFacts{}
	case analysis.AuthorizationKind:
		u.Authorization = &analysis.AuthorizationFacts{}
	case analysis.AccountEnumerationKind:
		u.Enumeration = &analysis.EnumerationFacts{}
	case analysis.RecoveryDeliveryKind:
		u.Recovery = &analysis.RecoveryFacts{}
	case analysis.PasswordHashKind:
		u.PasswordHash = &analysis.PasswordHashFacts{}
	case analysis.ConfigurationKind:
		u.Configuration = &analysis.ConfigurationFacts{}
	case analysis.PollutionKind:
		u.Pollution = &analysis.PollutionFacts{}
	case "input_validation_candidate":
		u.Check = &analysis.Check{Kind: kind, Fields: []string{"name"}}
		u.Completeness.ClaimKind = "validation"
	case "log_sink_candidate":
		u.Gaps = []analysis.Gap{{Kind: "query_text_interpolated"}}
	case "sql_query_candidate", "nosql_query_candidate":
		u.Gaps = []analysis.Gap{{Kind: "query_text_interpolated"}}
	}
	return u
}

// TestRecommendationFollowsStatusForEveryKind builds a record of every family
// kind under every judged status and question version, and checks that the
// saved recommendation agrees with the record's final status: a confirmed, an
// exposed or a poor-practice record never carries the Review text, and a Review record
// never carries advice that says a defect is established.
func TestRecommendationFollowsStatusForEveryKind(t *testing.T) {
	statuses := []string{"confirmed_vulnerability", "poor_practice", "supported_potential", "needs_evidence", "protected_for_claim", "not_applicable"}
	answers := map[string]string{"injection_protection": "vulnerable", "xss_exposure": "vulnerable", "log_exposure": "vulnerable",
		"field_requirement": "established", "enforcement_coverage": "complete", "validation": "insufficient", "request_control": "operator"}
	findingKinds := map[string]bool{}
	for _, family := range analysispacks.Families() {
		for _, kind := range family.Kinds {
			base := statusUse(kind, analysis.Assessment{})
			protocols := []string{"", analysispacks.ProtocolFor(kind), analysispacks.ExposureProtocolFor(base), analysispacks.ConfigurationProtocolFor(base),
				analysispacks.MassAssignmentProtocolV2, analysispacks.ParticipationAuthorizationProtocol, analysispacks.ResponseDisclosureProtocol,
				analysispacks.DocumentOperationProtocol, analysispacks.SQLTextOperationProtocol}
			cases := []analysis.Assessment{{Status: "not_run"}, {Status: "failed", Reason: "transport"}}
			for _, status := range statuses {
				for _, protocol := range protocols {
					cases = append(cases, analysis.Assessment{Status: "completed", FindingStatus: status, QuestionVersion: protocol, Answers: answers})
				}
			}
			for _, a := range cases {
				f := describe(statusUse(kind, a))
				g := f.Recommendations
				text := g.Title + " " + strings.Join(g.Actions, " ")
				switch f.Status {
				case "confirmed_vulnerability", "confirmed_data_exposure", "poor_practice":
					findingKinds[kind] = true
					if f.RecordType != "finding" || g.Title == reviewAdviceTitle || strings.Contains(text, "current Review status") {
						t.Errorf("%s %s/%s (%s): %s record carries Review advice: %+v", kind, a.Status, a.FindingStatus, a.QuestionVersion, f.Status, g)
					}
				case "needs_review", "needs_evidence", "supported_potential":
					if g.Title != reviewAdviceTitle || strings.Contains(text, "Remediate established") || strings.Contains(text, "Change the observed operation") {
						t.Errorf("%s %s/%s (%s): Review record carries finding advice: %+v", kind, a.Status, a.FindingStatus, a.QuestionVersion, g)
					}
				}
			}
		}
	}
	// Every kind must reach a finding here, or the test would not guard it.
	for _, family := range analysispacks.Families() {
		for _, kind := range family.Kinds {
			if !findingKinds[kind] {
				t.Errorf("%s never reached a finding status in this test", kind)
			}
		}
	}
	reached := make([]string, 0, len(findingKinds))
	for kind := range findingKinds {
		reached = append(reached, kind)
	}
	sort.Strings(reached)
	t.Logf("kinds that reached a finding status: %s", strings.Join(reached, ", "))
}

func judgedOperationUse(kind, contract, protocol, status string, answers map[string]string) analysis.CandidateUse {
	model := &analysis.APIModel{ID: contract, Library: "synthetic"}
	if contract == analysispacks.SQLTextContract {
		model.Library = analysispacks.SQLTextLibrary
	}
	return analysis.CandidateUse{ID: "use:op", Kind: kind, Dependencies: requestDependency(), APIModel: model,
		Sink:         analysis.Evidence{Text: "items.find(filter)", Span: analysis.Span{File: "store.ts", StartLine: 12}},
		Completeness: &analysis.Completeness{ClaimKind: "injection"},
		Assessment:   analysis.Assessment{Status: "completed", FindingStatus: status, QuestionVersion: protocol, Answers: answers}}
}

// TestDocumentAdviceFollowsRequestControl checks that a confirmed MongoDB
// document operation gets the actions of its request_control answer, and that
// other contracts, protocols and Review records keep today's advice.
func TestDocumentAdviceFollowsRequestControl(t *testing.T) {
	fixed := map[string]string{
		"operator":        "a whole filter",
		"expression_text": "server-side JavaScript",
		"pattern":         "regular-expression metacharacter",
		"name":            "own-property lookup",
		"written_fields":  "Copy only named fields",
	}
	generic := "Reject objects and operators in fields that should be scalars"
	for _, protocol := range []string{analysispacks.DocumentOperationProtocol, documentOperationV2} {
		for control, want := range fixed {
			answers := map[string]string{"operation": "database_query", "request_control": control, "injection_protection": "vulnerable"}
			f := describe(judgedOperationUse("nosql_query_candidate", analysispacks.MongoDBDocumentContract, protocol, "confirmed_vulnerability", answers))
			text := strings.Join(f.Recommendations.Actions, " ")
			if f.Status != "confirmed_vulnerability" || !strings.Contains(text, want) || strings.Contains(text, generic) {
				t.Errorf("%s %s: status %s, actions %q", protocol, control, f.Status, f.Recommendations.Actions)
			}
			if !strings.Contains(text, "Change the observed operation at store.ts:12") || !strings.HasPrefix(f.Recommendations.Actions[1], "Remediate established") {
				t.Errorf("%s %s: location or posture lost: %q", protocol, control, f.Recommendations.Actions)
			}
			actions := f.Recommendations.Actions
			n := len(actions)
			if actions[n-2] != documentValueAction || actions[n-1] != documentReachAction ||
				strings.Count(text, "Every request value that ends up compared or stored") != 1 || strings.Count(text, "Then ask what the repaired call") != 1 {
				t.Errorf("%s %s: the value and reach actions are not last, once each: %q", protocol, control, actions)
			}
			if !strings.Contains(text, "wrap the value in $literal even after the type check") {
				t.Errorf("%s %s: no $literal rule for expressions: %q", protocol, control, actions)
			}
			// A number or boolean is a value only in $set and $addFields; in
			// $project it means include or exclude.
			if control == "expression_text" && (!strings.Contains(text, "wrap the request value in $literal, or, in $set and $addFields, accept only a number or boolean") ||
				strings.Contains(text, "$literal, or accept only a number or boolean")) {
				t.Errorf("%s: the number-or-boolean exemption is not limited to $set and $addFields: %q", protocol, actions)
			}
			// Location and posture lines first, then at most five actions.
			if n-2 > 5 {
				t.Errorf("%s %s: %d actions after location and posture: %q", protocol, control, n-2, actions)
			}
			for _, claim := range []string{"does not limit", "is missing", "lacks"} {
				if strings.Contains(documentReachAction, claim) {
					t.Errorf("reach action makes a claim about the code: %q", claim)
				}
			}
			for other, phrase := range fixed {
				if other != control && strings.Contains(text, phrase) {
					t.Errorf("%s %s: carries the %s action: %q", protocol, control, other, f.Recommendations.Actions)
				}
			}
		}
	}
	operator := map[string]string{"operation": "database_query", "request_control": "operator", "injection_protection": "vulnerable"}
	for _, tc := range []struct {
		name, contract, protocol, status string
		review                           bool
	}{
		{"mongoose contract", "mongoose-model-query-v2", analysispacks.NoSQLProtocol, "confirmed_vulnerability", false},
		{"document contract, family protocol", analysispacks.MongoDBDocumentContract, analysispacks.NoSQLProtocol, "confirmed_vulnerability", false},
		{"document contract, Review", analysispacks.MongoDBDocumentContract, analysispacks.DocumentOperationProtocol, "needs_evidence", true},
		{"document contract, poor practice", analysispacks.MongoDBDocumentContract, analysispacks.DocumentOperationProtocol, "needs_evidence", false},
	} {
		u := judgedOperationUse("nosql_query_candidate", tc.contract, tc.protocol, tc.status, operator)
		if strings.HasSuffix(tc.name, "poor practice") {
			// A value built into a $where string is poor practice without a model;
			// a Review answer leaves it so.
			u.Gaps = []analysis.Gap{{Kind: "query_text_interpolated"}}
		}
		f := describe(u)
		if strings.HasSuffix(tc.name, "poor practice") && f.Status != "poor_practice" {
			t.Fatalf("%s: fixture status %s", tc.name, f.Status)
		}
		text := strings.Join(f.Recommendations.Actions, " ")
		if tc.review {
			if f.Recommendations.Title != reviewAdviceTitle || strings.Contains(text, documentValueAction) || strings.Contains(text, documentReachAction) {
				t.Errorf("%s: %+v", tc.name, f.Recommendations)
			}
			continue
		}
		if f.Status != "confirmed_vulnerability" && f.Status != "poor_practice" || !strings.Contains(text, generic) || strings.Contains(text, documentValueAction) || strings.Contains(text, documentReachAction) {
			t.Errorf("%s: status %s, actions %q", tc.name, f.Status, f.Recommendations.Actions)
		}
	}
}

// TestSQLTextAdviceFollowsRequestControl checks the SQL text record: a name
// cannot be bound, and a record with no driver contract names no driver.
func TestSQLTextAdviceFollowsRequestControl(t *testing.T) {
	for control, want := range map[string]string{"statement_text": "with an ESCAPE clause where the database needs one", "name": "cannot be bound"} {
		answers := map[string]string{"operation": "runs_sql", "request_control": control, "injection_protection": "vulnerable"}
		f := describe(judgedOperationUse("sql_query_candidate", analysispacks.SQLTextContract, analysispacks.SQLTextOperationProtocol, "confirmed_vulnerability", answers))
		text := strings.Join(f.Recommendations.Actions, " ")
		if f.Status != "confirmed_vulnerability" || !strings.Contains(text, want) || strings.Contains(text, "verified driver") {
			t.Errorf("%s: status %s, actions %q", control, f.Status, f.Recommendations.Actions)
		}
	}
	answers := map[string]string{"injection_protection": "vulnerable"}
	f := describe(judgedOperationUse("sql_query_candidate", "synthetic-driver-v1", analysispacks.SQLProtocol, "confirmed_vulnerability", answers))
	if text := strings.Join(f.Recommendations.Actions, " "); f.Status != "confirmed_vulnerability" || !strings.Contains(text, "verified driver's parameter-binding API") {
		t.Errorf("driver contract advice changed: %q", f.Recommendations.Actions)
	}
}

// TestUnreadOutputNeedsTheOutputAnswer: a record whose output the scanner did not establish is
// reported as Confirmed only with an unsafe answer about that output.
func TestUnreadOutputNeedsTheOutputAnswer(t *testing.T) {
	for answer, want := range map[string]bool{"": false, analysispacks.OutputMadeSafe: false, analysispacks.OutputWrittenRaw: true, analysispacks.OutputNotEnough: true} {
		u := statusUse("xss_candidate", analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", QuestionVersion: analysispacks.XSSProtocol,
			Answers: map[string]string{"xss_exposure": "vulnerable"}, Resolutions: []analysis.Resolution{{Question: analysispacks.RenderOutputQuestion, Answer: answer}}})
		u.XSS = &analysis.XSSFacts{Protection: "unknown"}
		if got := describe(u).Status; (got == "confirmed_vulnerability") != want {
			t.Errorf("%q: %s", answer, got)
		}
	}
}
