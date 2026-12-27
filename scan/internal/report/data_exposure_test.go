package report

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const (
	vulnerable  = "confirmed_vulnerability"
	exposed     = "confirmed_data_exposure"
	weak        = "poor_practice"
	review      = "needs_review"
	open        = "needs_evidence"
	protectedBy = "protected_for_claim"
	notApplied  = "not_applicable"
)

func at(line int) analysis.Span {
	return analysis.Span{File: "handler.ts", StartLine: line, EndLine: line, StartByte: 10 * line, EndByte: 10*line + 9}
}

// logRecord is a record of a verified log call with the given scanner facts.
func logRecord(a analysis.Assessment, gaps ...string) analysis.CandidateUse {
	u := analysis.CandidateUse{ID: "use:log", EntryID: "entry", Kind: "log_sink_candidate", Assessment: a,
		Sink:         analysis.Evidence{Kind: "log_sink_candidate", Text: "log.write(value)", Span: at(7)},
		Dependencies: []analysis.Dependency{{Source: analysis.Evidence{Kind: "input_source", Text: "request value", Span: at(5)}, SinkSlot: "log_content"}},
		Context:      []analysis.Evidence{{Kind: "logger_binding", Text: "log", Span: at(1)}},
		Gaps:         []analysis.Gap{{Kind: "log_destination_unresolved", Detail: "who reads the log is open", At: at(7)}}}
	for _, kind := range gaps {
		u.Gaps = append(u.Gaps, analysis.Gap{Kind: kind, Detail: kind, At: at(7)})
	}
	return u
}

// configuredRecord is a log call that gets a configured value, which the
// program also uses as a credential.
func configuredRecord(a analysis.Assessment, gaps ...string) analysis.CandidateUse {
	u := logRecord(a, gaps...)
	source := analysis.Evidence{Kind: analysis.ConfigurationSource, Text: "configuration value", Span: at(2)}
	u.Dependencies = []analysis.Dependency{{Source: source, SinkSlot: analysis.ConfiguredContent},
		{Source: source, SinkSlot: analysis.ConfiguredAuthorization, Transfers: []analysis.Evidence{{Kind: "credential_role_operand", Text: "key", Span: at(4)}}}}
	return u
}

// outputRecord is a record of a diagnostic operation or a rendered document.
func outputRecord(subject string, a analysis.Assessment) analysis.CandidateUse {
	return analysis.CandidateUse{ID: "use:output", EntryID: "entry", Kind: analysis.ExposureKind, Assessment: a,
		Sink:     analysis.Evidence{Kind: analysis.ExposureKind, Text: "show(state)", Span: at(7)},
		Exposure: &analysis.ExposureFacts{Operation: "show", Subject: subject, EntryServed: "yes"}}
}

// accessRecord is an authorization record. With fields it claims that a
// response emits stored credential fields.
func accessRecord(a analysis.Assessment, fields ...string) analysis.CandidateUse {
	u := analysis.CandidateUse{ID: "use:access", EntryID: "entry", Kind: analysis.AuthorizationKind, Assessment: a,
		Sink:          analysis.Evidence{Kind: analysis.AuthorizationKind, Text: "send(records)", Span: at(7)},
		Authorization: &analysis.AuthorizationFacts{Facets: []string{analysis.FacetDataExposure}, SubjectClass: "Account"}}
	for _, name := range fields {
		u.Authorization.ResponseFields = append(u.Authorization.ResponseFields, analysis.DisclosedField{StorageKey: "store:account." + name, Path: []string{name}})
	}
	return u
}

// judged is a completed assessment. Its answers say what its raw status says.
func judged(protocol, status string, answers map[string]string) analysis.Assessment {
	return analysis.Assessment{Status: "completed", FindingStatus: status, QuestionVersion: protocol, Answers: answers, Reason: "policy"}
}

func blocked(a analysis.Assessment) analysis.Assessment {
	a.BlockingGaps = []analysis.Gap{{Kind: "evidence_missing", Detail: "the content was not established", At: at(7)}}
	return a
}

func changed(u analysis.CandidateUse, change func(*analysis.CandidateUse)) analysis.CandidateUse {
	change(&u)
	return u
}

var (
	notRun    = analysis.Assessment{Status: "not_run"}
	failed    = analysis.Assessment{Status: "failed", Reason: "transport"}
	leaks     = map[string]string{"log_exposure": "vulnerable", "data_class": "credential", "content_exposure": "yes", "redaction": "no"}
	internals = map[string]string{"exposure_output": "internal_state", "exposure_reach": "reachable"}
	secret    = map[string]string{"log_exposure": "vulnerable", "data_class": "configured_secret", "content_exposure": "yes", "redaction": "no"}
)

// answers are the four closed answers of the logging question.
func answers(exposure, class, content, redaction string) map[string]string {
	return map[string]string{"log_exposure": exposure, "data_class": class, "content_exposure": content, "redaction": redaction}
}

// repeating is an assessment that the log policy blocked with gaps of the
// record itself, as logRecord writes them.
func repeating(a analysis.Assessment, kinds ...string) analysis.Assessment {
	for _, kind := range kinds {
		a.BlockingGaps = append(a.BlockingGaps, analysis.Gap{Kind: kind, Detail: kind, At: at(7)})
	}
	return a
}

// policyBlocked is an assessment with a blocker that the policy adds itself.
func policyBlocked(a analysis.Assessment, kind string) analysis.Assessment {
	a.BlockingGaps = append(a.BlockingGaps, analysis.Gap{Kind: kind, Detail: "required evidence is missing"})
	return a
}

func logJudged(status string, answers map[string]string) analysis.Assessment {
	return judged(analysispacks.LoggingProtocol, status, answers)
}

// TestFinalDataExposure is 350.19: each condition of the classification with
// the record that moves and the record beside it that stays. was is the result
// before the classification; only the status may differ from it.
func TestFinalDataExposure(t *testing.T) {
	const header, line, conditional = "log_protocol_credential", "log_request_line_credential", "log_request_line_conditional"
	const rule, byAnswer, byFact, byKind = analysis.StrategyBasisPracticeRule, analysis.StrategyBasisAnswer, analysis.StrategyBasisFact, analysis.StrategyBasisKind
	unsure := logJudged(open, map[string]string{"log_exposure": "unknown"})
	headerTitle, lineTitle := "Request credential is written to logs", "Credential in the URL query is written to access logs"
	judgedTitle := "Sensitive data written to logs, supported by source analysis"
	fieldTitle := "Stored credential fields exposed in an HTTP response"
	outputTitle := "Information exposure supported by source analysis"
	gapOf := func(kind string) func(*analysis.CandidateUse) {
		return func(u *analysis.CandidateUse) { u.Gaps = append(u.Gaps, analysis.Gap{Kind: kind, At: at(7)}) }
	}
	for _, tc := range []struct {
		name             string
		use              analysis.CandidateUse
		want, was, title string
		basis            string // of the strategy; empty for none
	}{
		// A scanner rule proves the disclosure.
		{"header", logRecord(notRun, header), exposed, weak, headerTitle, rule},
		{"request line", logRecord(notRun, line), exposed, weak, lineTitle, rule},
		{"header, failed request", logRecord(failed, header), exposed, weak, headerTitle, rule},
		{"request line, failed request", logRecord(failed, line), exposed, weak, lineTitle, rule},
		{"header, the model could not tell", logRecord(unsure, header), exposed, weak, headerTitle, rule},
		{"request line, the model could not tell", logRecord(unsure, line), exposed, weak, lineTitle, rule},
		{"header beside another value that was not followed", logRecord(notRun, header, "log_transform_unresolved"), exposed, weak, headerTitle, rule},
		// The same record with a model that confirms it: the log policy repeats
		// the record's own gap as a blocker and settles nothing. The rule had
		// that gap when it proved the disclosure, so the result is the same.
		{"header beside another value that was not followed, confirmed by a model", logRecord(repeating(logJudged(open, leaks), "log_transform_unresolved"), header, "log_transform_unresolved"), exposed, weak, headerTitle, rule},
		{"request line on a route whose mount was not followed, confirmed by a model", logRecord(repeating(logJudged(open, leaks), "route_mount_unresolved"), line, "route_mount_unresolved"), exposed, weak, lineTitle, rule},
		{"header, confirmed except for the redaction", logRecord(logJudged(open, answers("vulnerable", "credential", "yes", "unknown")), header), exposed, weak, headerTitle, rule},
		// No redaction applies to the content: that answer says nothing
		// against the rule, also beside a blocker that repeats the record's gap.
		{"header, redaction not applicable, confirmed by a model", logRecord(repeating(logJudged(open, answers("vulnerable", "credential", "yes", "not_applicable")), "log_transform_unresolved"), header, "log_transform_unresolved"), exposed, weak, headerTitle, rule},
		// Each condition of that proof, taken away.
		{"header, no verified logger", changed(logRecord(notRun, header), func(u *analysis.CandidateUse) { u.Context = nil }), weak, weak, headerTitle, rule},
		{"header, logger known by its name", changed(logRecord(notRun, header), gapOf(analysis.OperationFromName)), weak, weak, headerTitle, rule},
		{"request line, route known by its form", changed(logRecord(notRun, line), gapOf("framework_unknown")), weak, weak, lineTitle, rule},
		{"header, wrapper not read", changed(logRecord(notRun, header), gapOf("unresolved_wrapper")), weak, weak, headerTitle, rule},
		{"header, another import can give a called function", changed(logRecord(notRun, header), gapOf(analysis.ImportUncertain)), exposed, weak, headerTitle, rule},
		{"header, function that nobody calls", changed(logRecord(notRun, header), gapOf(analysis.FunctionOriginGap)), weak, weak, headerTitle, rule},
		{"header, blocked answer", logRecord(blocked(unsure), header), weak, weak, headerTitle, rule},
		{"request line, blocked answer", logRecord(blocked(unsure), line), weak, weak, lineTitle, rule},
		{"header, a blocker that the record does not have", logRecord(repeating(logJudged(open, leaks), "log_transform_unresolved"), header), weak, weak, headerTitle, rule},
		{"header, a blocker of the record's kind at another place", changed(logRecord(repeating(logJudged(open, leaks), "log_transform_unresolved"), header, "log_transform_unresolved"), func(u *analysis.CandidateUse) {
			u.Assessment.BlockingGaps[0].At = at(9)
		}), weak, weak, headerTitle, rule},
		{"header, the policy misses the source", logRecord(policyBlocked(logJudged(open, leaks), "log_source_missing"), header), weak, weak, headerTitle, rule},
		// An answer against the content stops the rule, also when the policy did
		// not accept it and the raw status stays open.
		{"header, protected without support", logRecord(logJudged(open, answers("protected", "credential", "unknown", "unknown")), header), weak, weak, headerTitle, rule},
		{"header, not applicable without a data class", logRecord(logJudged(open, answers("not_applicable", "unknown", "unknown", "unknown")), header), weak, weak, headerTitle, rule},
		{"header, vulnerable but no sensitive data", logRecord(logJudged(open, answers("vulnerable", "other", "yes", "no")), header), weak, weak, headerTitle, rule},
		{"header, the content is not written", logRecord(logJudged(open, answers("unknown", "credential", "no", "unknown")), header), weak, weak, headerTitle, rule},
		{"header, the content is redacted", logRecord(logJudged(open, answers("unknown", "credential", "unknown", "yes")), header), weak, weak, headerTitle, rule},
		{"request line, the content is not written", logRecord(logJudged(open, answers("unknown", "credential", "no", "yes")), line), weak, weak, lineTitle, rule},
		{"header, the model says protected", logRecord(logJudged(protectedBy, map[string]string{"log_exposure": "protected"}), header), weak, weak, headerTitle, rule},
		{"header, the model says not applicable", logRecord(logJudged(notApplied, map[string]string{"log_exposure": "not_applicable"}), header), weak, weak, headerTitle, rule},
		{"header, settled as protected, no answer saved", logRecord(logJudged(protectedBy, nil), header), weak, weak, headerTitle, rule},
		{"header, settled as not applicable, no answer saved", logRecord(logJudged(notApplied, nil), header), weak, weak, headerTitle, rule},
		{"request line under a condition", logRecord(notRun, line, conditional), review, review, "Possible sensitive data in the URL query of an access log", byKind},
		// The model settled it.
		{"judged header", logRecord(logJudged(vulnerable, leaks), header), exposed, vulnerable, judgedTitle, byAnswer},
		{"judged hint", logRecord(logJudged(vulnerable, leaks), "log_sensitive_field_hint"), exposed, vulnerable, judgedTitle, byAnswer},
		{"judged container", logRecord(logJudged(vulnerable, leaks), "log_request_container"), exposed, vulnerable, judgedTitle, byAnswer},
		{"judged, route known by its form", changed(logRecord(logJudged(vulnerable, leaks), header), gapOf("framework_unknown")), exposed, vulnerable, judgedTitle, byAnswer},
		{"judged request line under a condition", logRecord(logJudged(vulnerable, leaks), line, conditional), exposed, vulnerable, judgedTitle, byAnswer},
		{"judged configured secret", configuredRecord(judged(analysispacks.ConfiguredLoggingProtocol, vulnerable, secret)), exposed, vulnerable, judgedTitle, byAnswer},
		{"judged diagnostic output", outputRecord(analysis.ExposureConfiguration, judged(analysispacks.ExposureProtocol, vulnerable, internals)), exposed, vulnerable, outputTitle, byAnswer},
		{"judged rendered document", outputRecord(analysis.ExposureRenderedDocument, judged(analysispacks.RenderedDocumentProtocol, vulnerable, internals)), exposed, vulnerable, "Sensitive content in rendered documentation", byAnswer},
		{"judged response fields", accessRecord(judged(analysispacks.ResponseDisclosureProtocol, vulnerable, nil), "secret"), exposed, vulnerable, fieldTitle, byFact},
		// An answer that settles nothing promotes nothing.
		{"hint", logRecord(notRun, "log_sensitive_field_hint"), review, review, "Possible sensitive data in a log entry", byKind},
		{"hint, failed", logRecord(failed, "log_sensitive_field_hint"), review, review, "Possible sensitive data in a log entry", byKind},
		{"hint, unsure", logRecord(unsure, "log_sensitive_field_hint"), open, open, "Possible sensitive data in a log entry", byKind},
		{"container", logRecord(notRun, "log_request_container"), review, review, "Whole request data is sent to a logging call", byKind},
		{"container, failed", logRecord(failed, "log_request_container"), review, review, "Whole request data is sent to a logging call", byKind},
		{"container, unsure", logRecord(unsure, "log_request_container"), open, open, "Whole request data is sent to a logging call", byKind},
		{"mask not read", logRecord(notRun, "log_transform_unresolved"), review, review, "Possible sensitive data in a log entry", byKind},
		{"mask not read, failed", logRecord(failed, "log_transform_unresolved"), review, review, "Possible sensitive data in a log entry", byKind},
		{"mask not read, unsure", logRecord(blocked(unsure), "log_transform_unresolved"), open, open, "Possible sensitive data in a log entry", byKind},
		{"judged with a blocker", logRecord(blocked(logJudged(vulnerable, leaks)), "log_sensitive_field_hint"), review, review, "Possible sensitive data in a log entry", byAnswer},
		{"configured value", configuredRecord(notRun), review, review, "Configured value reaches a log", byKind},
		{"configured value, failed", configuredRecord(failed), review, review, "Configured value reaches a log", byKind},
		{"configured value with a rule's code", configuredRecord(notRun, header), review, review, "Configured value reaches a log", byKind},
		{"only length", logRecord(notRun, "log_non_content_only"), protectedBy, protectedBy, "Only non-revealing facts are logged", ""},
		{"diagnostic output", outputRecord(analysis.ExposureConfiguration, notRun), review, review, "Diagnostic output needs review", byKind},
		{"diagnostic output, failed", outputRecord(analysis.ExposureConfiguration, failed), review, review, "Diagnostic output needs review", byKind},
		{"diagnostic output, unsure", outputRecord(analysis.ExposureConfiguration, judged(analysispacks.ExposureProtocol, open, nil)), open, open, "Diagnostic output needs review", byKind},
		{"benign document", outputRecord(analysis.ExposureRenderedDocument, judged(analysispacks.RenderedDocumentProtocol, notApplied, nil)), notApplied, notApplied, "Rendered documentation is benign for this claim", ""},
		{"restricted document", outputRecord(analysis.ExposureRenderedDocument, judged(analysispacks.RenderedDocumentProtocol, protectedBy, nil)), protectedBy, protectedBy, "Rendered documentation is restricted", ""},
		{"response fields", accessRecord(notRun, "secret"), review, review, "Credential fields in an HTTP response need review", byFact},
		{"response fields, failed", accessRecord(failed, "secret"), review, review, "Credential fields in an HTTP response need review", byFact},
		{"response fields, serializer not read", accessRecord(blocked(judged(analysispacks.ResponseDisclosureProtocol, open, nil)), "secret"), open, open, "Credential fields in an HTTP response need review", byFact},
		// Another claim keeps its result, whatever it is about.
		{"access defect with the data facet", accessRecord(judged(analysispacks.AuthorizationProtocol, vulnerable, nil)), vulnerable, vulnerable, "Missing authorization supported by source analysis", byFact},
		{"SQL injection", statusUse("sql_query_candidate", judged("", vulnerable, map[string]string{"injection_protection": "vulnerable"})), vulnerable, vulnerable, "SQL injection supported by source analysis", byAnswer},
		{"SQL text", statusUse("sql_query_candidate", notRun), weak, weak, "A value is built into SQL query text", rule},
		{"raw markup", statusUse("xss_candidate", notRun), weak, weak, "", rule},
		{"missing field check", statusUse("input_validation_candidate", judged(analysispacks.ValidationProtocol, weak,
			map[string]string{"field_requirement": "established", "enforcement_coverage": "complete", "validation": "insufficient"})), weak, weak, "Declared field validation is not enforced", byAnswer},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := tc.use.Assessment
			f := describe(tc.use)
			if f.Status != tc.want {
				t.Fatalf("status %s, want %s (was %s)", f.Status, tc.want, tc.was)
			}
			if tc.was != tc.want && (tc.want != exposed || tc.was != weak && tc.was != vulnerable) {
				t.Fatalf("%s to %s is no transition of the contract", tc.was, tc.want)
			}
			if !scanmeaning.ValidRecord(f.RecordType, f.Status) || f.AssessmentState != before.Status || !reflect.DeepEqual(tc.use.Assessment, before) {
				t.Errorf("record type %s, state %s, assessment %+v", f.RecordType, f.AssessmentState, tc.use.Assessment)
			}
			if tc.title != "" && f.Title != tc.title {
				t.Errorf("title %q, want %q", f.Title, tc.title)
			}
			// The texts of a rule stay those of the rule: what it leaves open is
			// still open.
			if tc.was == weak && tc.use.Kind == "log_sink_candidate" && !strings.Contains(f.Uncertainty, "Who can read the log destination") {
				t.Errorf("uncertainty %q", f.Uncertainty)
			}
			// The strategy is the one of the former status, by the same basis.
			s, former := f.Strategy, StrategyFor(tc.use, tc.was)
			if s == nil || !reflect.DeepEqual(*s, former) {
				t.Fatalf("strategy %+v, want %+v", s, former)
			}
			basis := ""
			if s.Basis != nil {
				basis = *s.Basis
			}
			if basis != tc.basis {
				t.Errorf("basis %q, want %q", basis, tc.basis)
			}
			if tc.want == exposed && *s.Primary != "keep-secrets-out-of-output" {
				t.Errorf("strategy %s", *s.Primary)
			}
			if !reflect.DeepEqual(f.Recommendations, scopedGuidance(tc.use, analysis.Finding{RecordType: f.RecordType, Status: tc.was})) {
				t.Errorf("recommendations follow the new status: %+v", f.Recommendations)
			}
		})
	}
}

// TestExposureClaimIdentity is 350.20: an access defect and a disclosure at
// one operation stay two records with their own IDs and types, one of them
// Vulnerable and one Exposed, and a disclosure alone is one record.
func TestExposureClaimIdentity(t *testing.T) {
	access := accessRecord(judged(analysispacks.AuthorizationProtocol, vulnerable, nil))
	fields := accessRecord(judged(analysispacks.ResponseDisclosureProtocol, vulnerable, nil), "secret")
	fields.ID = "use:fields"
	r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Uses: []analysis.CandidateUse{access, fields}}
	Enrich(r)
	got := []string{}
	for _, f := range r.Findings {
		got = append(got, f.ID+" "+f.UseID+" "+f.Status+" "+strings.Join(f.TypeIDs, ","))
		if f.GroupedInto != "" || len(f.GroupedUseIDs) != 0 {
			t.Errorf("%s is folded", f.ID)
		}
	}
	want := []string{"finding:use:access use:access " + vulnerable + " missing-authorization", "finding:use:fields use:fields " + exposed + " " + strings.Join(findingTypeIDs(fields), ",")}
	if !slices.Equal(got, want) {
		t.Errorf("records %q, want %q", got, want)
	}
	alone := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Uses: []analysis.CandidateUse{fields}}
	Enrich(alone)
	if len(alone.Findings) != 1 || alone.Findings[0].Status != exposed {
		t.Errorf("a disclosure alone: %+v", alone.Findings)
	}
}

// TestExposureFolds: the status is final before records are folded by sink and
// status. A fold moves as a whole, a member whose rule proof has a limit
// leaves it, and no fold holds two statuses, in any order of the records.
func TestExposureFolds(t *testing.T) {
	record := func(id string, limit bool) analysis.CandidateUse {
		u := logRecord(notRun, "log_protocol_credential")
		u.ID, u.EntryID = "use:"+id, "entry:"+id
		if limit {
			u.Gaps = append(u.Gaps, analysis.Gap{Kind: "framework_unknown", At: at(3)})
		}
		return u
	}
	for _, tc := range []struct {
		name  string
		uses  []analysis.CandidateUse
		folds map[string]string // representative and members, with their status
	}{
		{"no limit", []analysis.CandidateUse{record("a", false), record("b", false), record("c", false)}, map[string]string{"use:a use:b use:c": exposed}},
		{"one limit", []analysis.CandidateUse{record("a", false), record("b", true), record("c", false)}, map[string]string{"use:a use:c": exposed, "use:b": weak}},
		{"the former representative has the limit", []analysis.CandidateUse{record("a", true), record("b", false), record("c", false)}, map[string]string{"use:a": weak, "use:b use:c": exposed}},
		{"every record has the limit", []analysis.CandidateUse{record("a", true), record("b", true)}, map[string]string{"use:a use:b": weak}},
	} {
		r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Uses: tc.uses}
		Enrich(r)
		statusOf, folds := map[string]string{}, map[string]string{}
		for _, f := range r.Findings {
			statusOf[f.UseID] = f.Status
		}
		for _, f := range r.Findings {
			if f.GroupedInto != "" {
				continue
			}
			folds[strings.Join(append([]string{f.UseID}, f.GroupedUseIDs...), " ")] = f.Status
			for _, id := range f.GroupedUseIDs {
				if statusOf[id] != f.Status {
					t.Errorf("%s: %s (%s) stands in a fold of %s", tc.name, id, statusOf[id], f.Status)
				}
			}
			if len(f.GroupedUseIDs) > 0 && !strings.Contains(f.Summary, "with status "+f.Status+" ") {
				t.Errorf("%s: the summary of the fold names another status: %q", tc.name, f.Summary)
			}
		}
		if !reflect.DeepEqual(folds, tc.folds) {
			t.Errorf("%s: folds %v, want %v", tc.name, folds, tc.folds)
		}
		if err := ValidateSavedGroups(r); err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

// TestExposureGuards holds the conditions of classifyExposure that no record
// of today reaches through describe, or reaches only with another one: each
// changes one thing in a record that moves.
func TestExposureGuards(t *testing.T) {
	proven := func(change func(*analysis.CandidateUse)) analysis.CandidateUse {
		u := logRecord(analysis.Assessment{Status: "not_run"}, "log_protocol_credential")
		if change != nil {
			change(&u)
		}
		return u
	}
	binding := proven(nil).Context
	for _, tc := range []struct {
		name, record, want string
		use                analysis.CandidateUse
	}{
		{"the proven record", "finding", exposed, proven(nil)},
		{"a record that is no finding", "analysis", weak, proven(nil)},
		{"a log call that no binding verifies", "finding", weak, proven(func(u *analysis.CandidateUse) { u.Context = nil })},
		{"other context than a binding", "finding", weak, proven(func(u *analysis.CandidateUse) { u.Context[0].Kind = "configuration" })},
		{"a configured value", "finding", weak, configuredRecord(analysis.Assessment{Status: "not_run"})},
		{"no dependency", "finding", weak, proven(func(u *analysis.CandidateUse) { u.Dependencies = nil })},
		{"a source the log policy rejects", "finding", weak, proven(func(u *analysis.CandidateUse) {
			u.Dependencies = []analysis.Dependency{{Source: analysis.Evidence{Kind: "unresolved_source", Text: "value", Span: at(5)}, SinkSlot: "log_content"}}
		})},
		{"one accepted source beside it", "finding", exposed, proven(func(u *analysis.CandidateUse) {
			u.Dependencies = []analysis.Dependency{{Source: analysis.Evidence{Kind: "unresolved_source", Text: "value", Span: at(5)}, SinkSlot: "log_content"},
				{Source: analysis.Evidence{Kind: "storage_source", Text: "stored value", Span: at(6)}, SinkSlot: "log_content"}}
		})},
		{"a failed assessment settles nothing", "finding", exposed, proven(func(u *analysis.CandidateUse) {
			u.Assessment = analysis.Assessment{Status: "failed", FindingStatus: protectedBy, Answers: answers("protected", "other", "no", "yes")}
		})},
		{"a weak response with a binding beside it", "finding", weak, func() analysis.CandidateUse {
			u := accessRecord(analysis.Assessment{Status: "not_run"}, "secret")
			u.Context = binding
			return u
		}()},
	} {
		f := analysis.Finding{RecordType: tc.record, Status: weak}
		if classifyExposure(tc.use, &f); f.Status != tc.want || f.RecordType != tc.record {
			t.Errorf("%s: %s as %s, want %s", tc.name, f.Status, f.RecordType, tc.want)
		}
	}
	if f := describe(proven(func(u *analysis.CandidateUse) { u.Context = nil })); f.Status != weak {
		t.Errorf("a credential at a call that no binding verifies is %s, want %s", f.Status, weak)
	}
	if f := describe(proven(func(u *analysis.CandidateUse) { u.Dependencies = nil })); f.Status != weak {
		t.Errorf("a credential in a log without source evidence is %s, want %s", f.Status, weak)
	}
}

// TestExposureBeforeAdvice holds the place of the one call in describe: before
// the advice and the strategy, which read the final status. Both are the same
// for an exposure and for the status it had, so no record shows a later call
// today; an advice that reads the status would get the former one.
func TestExposureBeforeAdvice(t *testing.T) {
	raw, err := os.ReadFile("findings.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	call, advice, strategy := strings.Index(src, "\tclassifyExposure(u, &f)\n"), strings.Index(src, "f.Recommendations = scopedGuidance(u, f)"), strings.Index(src, "StrategyFor(u, f.Status)")
	if call < 0 || advice < call || strategy < call || strings.Count(src, "classifyExposure(") != 1 {
		t.Errorf("classifyExposure at %d, the advice at %d, the strategy at %d", call, advice, strategy)
	}
}
