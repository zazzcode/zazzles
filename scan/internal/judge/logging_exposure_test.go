package judge

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

// TestLogRuleWithAndWithoutModel runs the log policy and then the final
// classification on one record that a scanner rule proves: a request
// credential at a verified log call. Without a model and with a model that
// confirms it the result is the same, whichever of its own gaps the policy
// repeats as a blocker. An answer against the content leaves Poor practice,
// also when the policy did not accept that answer.
func TestLogRuleWithAndWithoutModel(t *testing.T) {
	at := analysis.Span{File: "handler.ts", StartLine: 7, EndLine: 7, StartByte: 70, EndByte: 79}
	record := func(a analysis.Assessment, gaps ...string) analysis.CandidateUse {
		u := analysis.CandidateUse{ID: "use:log", EntryID: "entry", Kind: "log_sink_candidate", Assessment: a,
			Sink:         analysis.Evidence{Kind: "log_sink_candidate", Text: "log.write(a, mask(b))", Span: at},
			Dependencies: []analysis.Dependency{{Source: analysis.Evidence{Kind: "input_source", Text: "request value", Span: at}}},
			Context:      []analysis.Evidence{{Kind: "logger_binding", Text: "log", Span: at}},
			Gaps:         []analysis.Gap{{Kind: "log_protocol_credential", At: at}, {Kind: "log_destination_unresolved", At: at}}}
		for _, kind := range gaps {
			u.Gaps = append(u.Gaps, analysis.Gap{Kind: kind, Detail: kind, At: at})
		}
		return u
	}
	final := func(u analysis.CandidateUse) string {
		r := &analysis.AnalysisReport{SchemaVersion: analysis.ReportSchemaVersion, Uses: []analysis.CandidateUse{u}}
		report.Enrich(r)
		return r.Findings[0].Status
	}
	answered := func(exposure, class, content, redaction string, gaps ...string) analysis.CandidateUse {
		u := record(analysis.Assessment{Status: "completed", QuestionVersion: logQuestionVersion, Answers: map[string]string{
			"log_exposure": exposure, "data_class": class, "content_exposure": content, "redaction": redaction}}, gaps...)
		applyLogPolicy(u, &u.Assessment)
		return u
	}
	const exposed, weak = "confirmed_data_exposure", "poor_practice"
	// Every gap kind that the policy repeats, and none.
	for _, gap := range []string{"", "log_literal_sensitivity_unresolved", "log_transform_unresolved", "input_helper_unresolved", "python_decorator_unresolved",
		"route_mount_unresolved", "work_limit", "dependency_limit", "transfer_limit"} {
		var gaps []string
		if gap != "" {
			gaps = []string{gap}
		}
		confirmed := answered("vulnerable", "credential", "yes", "no", gaps...)
		if blocked := len(confirmed.Assessment.BlockingGaps) > 0; blocked != (gap != "") {
			t.Fatalf("%q: the policy blocks %v", gap, blocked)
		}
		if free, judged := final(record(analysis.Assessment{Status: "not_run"}, gaps...)), final(confirmed); free != exposed || judged != free {
			t.Errorf("%q: %s without a model, %s with a model that confirms it", gap, free, judged)
		}
	}
	// Evidence that the policy requires itself is about the disclosure: the
	// rule requires it too, so the twins without it agree as well.
	for name, strip := range map[string]func(*analysis.CandidateUse){
		"no dependency":               func(u *analysis.CandidateUse) { u.Dependencies = nil },
		"a source the policy rejects": func(u *analysis.CandidateUse) { u.Dependencies[0].Source.Kind = "unresolved_source" },
		"no logger binding":           func(u *analysis.CandidateUse) { u.Context = nil },
	} {
		unjudged := record(analysis.Assessment{Status: "not_run"})
		strip(&unjudged)
		confirmed := record(analysis.Assessment{Status: "completed", QuestionVersion: logQuestionVersion, Answers: map[string]string{
			"log_exposure": "vulnerable", "data_class": "credential", "content_exposure": "yes", "redaction": "no"}})
		strip(&confirmed)
		applyLogPolicy(confirmed, &confirmed.Assessment)
		if len(confirmed.Assessment.BlockingGaps) != 1 {
			t.Fatalf("%s: the policy adds %+v", name, confirmed.Assessment.BlockingGaps)
		}
		if free, judged := final(unjudged), final(confirmed); free != weak || judged != free {
			t.Errorf("%s: %s without a model, %s with a model that confirms it", name, free, judged)
		}
	}
	for name, tc := range map[string]struct {
		use       analysis.CandidateUse
		raw, want string
	}{
		"protected without support":              {answered("protected", "credential", "unknown", "unknown"), "needs_evidence", weak},
		"not applicable without a data class":    {answered("not_applicable", "unknown", "unknown", "unknown"), "needs_evidence", weak},
		"vulnerable but no sensitive data":       {answered("vulnerable", "other", "yes", "no"), "needs_evidence", weak},
		"content not written and redacted":       {answered("unknown", "credential", "no", "yes"), "needs_evidence", weak},
		"could not tell":                         {answered("unknown", "unknown", "unknown", "unknown"), "needs_evidence", exposed},
		"confirmed except for the redaction":     {answered("vulnerable", "credential", "yes", "unknown"), "needs_evidence", exposed},
		"confirmed, the policy accepted it":      {answered("vulnerable", "credential", "yes", "no"), "confirmed_vulnerability", exposed},
		"protected, the policy accepted it":      {answered("protected", "credential", "no", "not_applicable"), "protected_for_claim", weak},
		"not applicable, the policy accepted it": {answered("not_applicable", "other", "unknown", "unknown"), "not_applicable", weak},
	} {
		if tc.use.Assessment.FindingStatus != tc.raw {
			t.Errorf("%s: raw status %s, want %s", name, tc.use.Assessment.FindingStatus, tc.raw)
		}
		if got := final(tc.use); got != tc.want {
			t.Errorf("%s: %s, want %s", name, got, tc.want)
		}
	}
}

// TestLogPolicyBlockers holds what a completed log assessment saves in
// blocking_gaps: the gaps of the record that the policy repeats, in the
// record's order, and then the evidence the claim misses, from its one owner
// analysis.LogEvidenceMissing. The final classification relies on that split.
func TestLogPolicyBlockers(t *testing.T) {
	at := analysis.Span{File: "handler.ts", StartLine: 7, EndLine: 7, StartByte: 70, EndByte: 79}
	repeated := []analysis.Gap{{Kind: "work_limit", Detail: "limit", At: at}, {Kind: "log_transform_unresolved", Detail: "mask", At: at}}
	gaps := []analysis.Gap{repeated[0], {Kind: "log_protocol_credential", At: at}, repeated[1], {Kind: "log_destination_unresolved", At: at}}
	logger := []analysis.Evidence{{Kind: "logger_binding", Text: "log", Span: at}}
	request := []analysis.Dependency{{Source: analysis.Evidence{Kind: "input_source", Text: "request value", Span: at}}}
	binding := analysis.Gap{Kind: "logger_binding_missing", Detail: "verified logger or request-logging binding is required"}
	source := analysis.Gap{Kind: "log_source_missing", Detail: "request, literal personal-data or verified storage source evidence is required"}
	for name, tc := range map[string]struct {
		gaps    []analysis.Gap
		context []analysis.Evidence
		deps    []analysis.Dependency
		missing []analysis.Gap
	}{
		"complete evidence":             {nil, logger, request, nil},
		"repeated gaps only":            {gaps, logger, request, nil},
		"no binding":                    {gaps, nil, request, []analysis.Gap{binding}},
		"no source":                     {gaps, logger, nil, []analysis.Gap{source}},
		"a source of an outside answer": {gaps, logger, []analysis.Dependency{{Source: analysis.Evidence{Kind: "external_response_source", Text: "answer", Span: at}}}, []analysis.Gap{source}},
		"a source that is not resolved": {gaps, logger, []analysis.Dependency{{Source: analysis.Evidence{Kind: "unresolved_source", Text: "value", Span: at}}}, []analysis.Gap{source}},
		"neither, without record gaps":  {nil, nil, nil, []analysis.Gap{binding, source}},
		"neither":                       {gaps, nil, nil, []analysis.Gap{binding, source}},
	} {
		u := analysis.CandidateUse{ID: "use:log", EntryID: "entry", Kind: "log_sink_candidate", Gaps: tc.gaps, Context: tc.context, Dependencies: tc.deps,
			Assessment: analysis.Assessment{Status: "completed", QuestionVersion: logQuestionVersion, Answers: map[string]string{
				"log_exposure": "vulnerable", "data_class": "credential", "content_exposure": "yes", "redaction": "no"}}}
		applyLogPolicy(u, &u.Assessment)
		if got := analysis.LogEvidenceMissing(u); !slices.Equal(got, tc.missing) {
			t.Errorf("%s: missing evidence %+v, want %+v", name, got, tc.missing)
		}
		var want []analysis.Gap
		if tc.gaps != nil {
			want = slices.Clone(repeated)
		}
		want = append(want, tc.missing...)
		if !slices.Equal(u.Assessment.BlockingGaps, want) {
			t.Errorf("%s: blocking gaps %+v, want %+v", name, u.Assessment.BlockingGaps, want)
		}
		if blocked := u.Assessment.FindingStatus == "needs_evidence"; blocked != (len(want) > 0) {
			t.Errorf("%s: status %s with %d blockers", name, u.Assessment.FindingStatus, len(want))
		}
	}
}
