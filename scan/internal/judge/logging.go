package judge

import (
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// logQuestionVersion is versioned separately so query assessments keep their protocol.
const logQuestionVersion = analysispacks.LoggingProtocol

var logQuestions = componentQuestions(analysispacks.LoggingQuestions())

func logChoices(name string) []map[string]string { return analysispacks.LoggingChoices(name) }

func logUse(use analysis.CandidateUse) bool { return use.Kind == "log_sink_candidate" }

// applyLogPolicy requires binding and source evidence and answers that agree with
// each other and with the scanner's own content facts before a definitive status.
func applyLogPolicy(use analysis.CandidateUse, a *analysis.Assessment) {
	if analysis.ConfiguredLog(use) {
		applyConfiguredLogPolicy(use, a)
		return
	}
	ans := a.Answers
	switch ans["log_exposure"] {
	case "vulnerable":
		a.Protection = "insufficient"
	case "protected":
		a.Protection = "sufficient"
	case "not_applicable":
		a.Protection = "not_applicable"
	default:
		a.Protection = "uncertain"
	}
	var blockers []analysis.Gap
	for _, g := range use.Gaps {
		switch g.Kind {
		case "log_literal_sensitivity_unresolved", "log_transform_unresolved", "input_helper_unresolved", "python_decorator_unresolved", "route_mount_unresolved", "work_limit", "dependency_limit", "transfer_limit":
			blockers = append(blockers, g)
		}
	}
	binding := false
	for _, e := range use.Context {
		binding = binding || e.Kind == "logger_binding"
	}
	if !binding {
		blockers = append(blockers, analysis.Gap{Kind: "logger_binding_missing", Detail: "verified logger or request-logging binding is required"})
	}
	source := false
	for _, d := range use.Dependencies {
		source = source || d.Source.Kind == "input_source" || d.Source.Kind == "literal_sensitive_source" || d.Source.Kind == "storage_source"
	}
	if !source {
		blockers = append(blockers, analysis.Gap{Kind: "log_source_missing", Detail: "request, literal personal-data or verified storage source evidence is required"})
	}
	a.BlockingGaps = blockers
	if len(blockers) > 0 {
		a.FindingStatus = "needs_evidence"
		a.Protection = "uncertain"
		a.Reason = "logging claim evidence is incomplete"
		return
	}
	sensitive := ans["data_class"] == "credential" || ans["data_class"] == "personal_data"
	nonContentOnly := hasLogGap(use, "log_non_content_only") && !hasLogGap(use, "log_protocol_credential", "log_sensitive_field_hint", "log_request_container", "log_transform_unresolved", "log_request_line_credential", "log_request_line_hint")
	switch ans["log_exposure"] {
	case "vulnerable":
		if !sensitive || ans["content_exposure"] != "yes" || (ans["redaction"] != "no" && ans["redaction"] != "not_applicable") || nonContentOnly {
			a.FindingStatus = "needs_evidence"
			a.Protection = "uncertain"
			a.Reason = "Exposure answer is not supported by consistent data-class, content and redaction answers, or contradicts the scanner's non-content facts."
			return
		}
		a.FindingStatus = "confirmed_vulnerability"
		a.Reason = "Verified logger binding and source evidence, with consistent answers that sensitive content reaches the log without redaction; this is a static judgment, not runtime confirmation."
	case "protected":
		if ans["content_exposure"] != "no" && ans["redaction"] != "yes" && ans["data_class"] != "other" {
			a.FindingStatus = "needs_evidence"
			a.Protection = "uncertain"
			a.Reason = "Protection answer is not supported by content, redaction or data-class answers."
			return
		}
		a.FindingStatus = "protected_for_claim"
		a.Reason = "Assessment supports that this emission does not expose sensitive content for the supplied claim."
	case "not_applicable":
		if ans["data_class"] != "other" {
			a.FindingStatus = "needs_evidence"
			a.Protection = "uncertain"
			a.Reason = "Not-applicable exposure requires a non-sensitive data class."
			return
		}
		a.FindingStatus = "not_applicable"
		a.Reason = "Assessment establishes that the logged data is not sensitive."
	default:
		a.FindingStatus = "needs_evidence"
		a.Reason = "Logging exposure assessment is missing or inconclusive."
	}
}

// ConfiguredDestinationRoleUnresolved identifies an unassessed configured destination.
const ConfiguredDestinationRoleUnresolved = "configured_destination_credential_role_unresolved"

func configuredDestinationOnly(u analysis.CandidateUse) (analysis.Gap, bool) {
	if !analysis.ConfiguredLog(u) {
		return analysis.Gap{}, false
	}
	hasDestination := false
	for _, d := range u.Dependencies {
		if d.Source.Kind != analysis.ConfigurationSource || len(d.Transfers) == 0 ||
			d.Transfers[len(d.Transfers)-1].Kind != "credential_role_operand" {
			continue
		}
		if analysis.ConfiguredCredentialRole(d.SinkSlot) && d.SinkSlot != analysis.ConfiguredDestination {
			return analysis.Gap{}, false
		}
		hasDestination = hasDestination || d.SinkSlot == analysis.ConfiguredDestination
	}
	if !hasDestination {
		return analysis.Gap{}, false
	}
	return analysis.Gap{
		Kind: ConfiguredDestinationRoleUnresolved, At: u.Sink.Span,
		Detail: "The configuration read reaches an outbound destination and the log. The source does not establish that the destination itself grants access.",
	}, true
}

func applyConfiguredLogPolicy(use analysis.CandidateUse, a *analysis.Assessment) {
	a.FindingStatus, a.Protection = "needs_evidence", "uncertain"
	a.Reason = "The credential role, content or redaction cannot be established consistently from the configured-value evidence."
	block := func(kind, detail string) {
		a.BlockingGaps = append(a.BlockingGaps, analysis.Gap{Kind: kind, Detail: detail, At: use.Sink.Span})
	}
	if a.QuestionVersion != analysispacks.ConfiguredLoggingProtocol {
		block("configured_log_protocol_missing", "A configured-value assessment requires the configured logging protocol")
	}
	logger, operation, binding := false, false, false
	for _, e := range use.Context {
		logger = logger || e.Kind == "logger_binding"
		operation = operation || e.Kind == "credential_role_operation"
		binding = binding || e.Kind == "sink_binding"
	}
	if !logger || !operation || !binding {
		block("configured_log_binding_missing", "The logger and credential-role operation both require verified bindings")
	}

	roles := map[analysis.Evidence]bool{}
	credentialOperands := map[analysis.Evidence]bool{}
	for _, d := range use.Dependencies {
		if d.Source.Kind != analysis.ConfigurationSource || d.Source.Span.File == "" || len(d.Transfers) == 0 {
			continue
		}
		if analysis.ConfiguredCredentialRole(d.SinkSlot) && d.Transfers[len(d.Transfers)-1].Kind == "credential_role_operand" {
			roles[d.Source] = true
			credentialOperands[d.Source] = credentialOperands[d.Source] || d.SinkSlot != analysis.ConfiguredDestination
		}
	}
	raw, provenCredentialContent, nonContent, unknown := false, false, false, false
	for _, d := range use.Dependencies {
		if !roles[d.Source] {
			continue
		}
		switch d.SinkSlot {
		case analysis.ConfiguredContent:
			raw = true
			provenCredentialContent = provenCredentialContent || credentialOperands[d.Source]
		case analysis.ConfiguredNonContent:
			nonContent = true
		case analysis.ConfiguredURLMetadata:
			unknown = unknown || credentialOperands[d.Source]
			nonContent = nonContent || !credentialOperands[d.Source]
		case analysis.ConfiguredUnknownContent:
			unknown = true
		}
	}
	if !raw && !nonContent && !unknown {
		block("configured_log_provenance_missing", "No configuration read links a recognized role operand to a logged value")
	} else if unknown && !raw {
		block("log_transform_unresolved", "A recorded transformation may preserve or remove the configured value")
	}
	if len(a.BlockingGaps) > 0 {
		return
	}
	ans := a.Answers
	switch ans["log_exposure"] {
	case "vulnerable":
		if raw && !provenCredentialContent && ans["data_class"] == "configured_secret" {
			block(ConfiguredDestinationRoleUnresolved, "The raw logged value needs source evidence of a credential-bearing operand")
		}
		if provenCredentialContent && ans["data_class"] == "configured_secret" && ans["content_exposure"] == "yes" && ans["redaction"] == "no" {
			a.FindingStatus, a.Protection = "confirmed_vulnerability", "insufficient"
			a.Reason = "The configured credential's content reaches the verified logger without effective redaction."
		}
	case "protected":
		if !raw && nonContent && ans["content_exposure"] == "no" &&
			(ans["redaction"] == "yes" || ans["redaction"] == "not_applicable") {
			a.FindingStatus, a.Protection = "protected_for_claim", "sufficient"
			a.Reason = "The evidenced projection omits the configured credential's content from this log."
		}
	case "not_applicable":
		if ans["data_class"] == "other" {
			a.FindingStatus, a.Protection = "not_applicable", "not_applicable"
			a.Reason = "The assessment found an ordinary configured value rather than a credential."
		}
	}
}

func hasLogGap(use analysis.CandidateUse, kinds ...string) bool {
	for _, g := range use.Gaps {
		for _, k := range kinds {
			if g.Kind == k {
				return true
			}
		}
	}
	return false
}
