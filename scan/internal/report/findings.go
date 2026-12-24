package report

import (
	"fmt"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// Enrich adds deterministic display records to a report of this run while
// preserving raw evidence and assessments. A saved report is read as written.
func Enrich(r *analysis.AnalysisReport) {
	prepareCounts.enrich.Add(1)
	enrichFindings(r)
	// The statuses are final here: the answer of each record's check is
	// written from them, once.
	analysis.SetProtectionAnswers(r)
	// Shared code reads the final statuses, so it runs last and changes
	// nothing else.
	r.SharedCode = analysis.SharedCode(r)
}

// enrichFindings builds every display record except the shared code list.
func enrichFindings(r *analysis.AnalysisReport) {
	r.PresentationVersion = analysis.PresentationVersion
	r.FindingTypes = append([]analysis.FindingType(nil), findingTypes...)
	for _, t := range interpreterFindingTypes {
		for _, u := range r.Uses {
			if u.Kind == "code_execution_candidate" && t.ID == "code-injection" || u.Kind == "template_injection_candidate" && t.ID == "template-injection" || u.Kind == "open_redirect_candidate" && t.ID == "open-redirect" || u.Upload != nil && t.ID == "unrestricted-upload" || u.Deserialization != nil && t.ID == "unsafe-deserialization" {
				r.FindingTypes = append(r.FindingTypes, t)
				break
			}
		}
	}
	for _, u := range r.Uses {
		if u.Kind == analysis.PollutionKind {
			r.FindingTypes = append(r.FindingTypes, pollutionFindingType)
			break
		}
	}
	r.Findings = make([]analysis.Finding, 0, len(r.Uses))
	present := map[string]bool{}
	for _, u := range r.Uses {
		f := describe(u)
		r.Findings = append(r.Findings, f)
		for _, id := range f.TypeIDs {
			present[id] = true
		}
	}
	for _, t := range append(append(append([]analysis.FindingType{}, applicationFindingTypes...), accountFindingTypes...), configurationFindingTypes...) {
		if present[t.ID] {
			r.FindingTypes = append(r.FindingTypes, t)
		}
	}
	linkJudgedSSRFFindings(r)
	groupSinks(r)
	explainOutcomes(r)
}

func describe(u analysis.CandidateUse) analysis.Finding {
	f := analysis.Finding{ID: "finding:" + u.ID, TypeIDs: findingTypeIDs(u), UseID: u.ID, EntryID: u.EntryID,
		InvocationContextID: u.InvocationContextID,
		RecordType:          "analysis", Status: "needs_review", Title: "Sensitive operation needs review",
		Summary:    "Scan recorded a possible sensitive operation. Its security behavior has not been established.",
		Validation: "Not established from the supplied evidence.", Protection: "Not established from the supplied evidence.",
		Uncertainty: "Review the evidence for the named claim. Independent findings review and runtime confirmation have not been performed.", Recommendations: guidance(u)}
	validationDetails := []string{}
	seenValidation := map[string]bool{}
	for _, g := range u.Gaps {
		detail := ""
		switch g.Kind {
		case "input_validation_absent":
			detail = "Complete enforcement of an applicable field policy was not established in this operation record. Consult any separate field-policy assessment; query binding is a different claim."
		case "input_validation_unresolved", "input_validation_middleware":
			detail = "The value reaches a call or middleware whose validation effect has not been established. Inspect the actual check and whether it runs before this use."
		case "validation_insufficient_for_sink", "validation_type_only":
			detail = "A type, conversion, or length restriction was observed. Whether it meets the field's business requirements still needs review; it does not establish query protection."
		case "sink_must_bind_free_text", "validation_free_text_bound":
			detail = "The field name suggests free text. Confirm that business policy; allowing punctuation is not by itself a validation defect."
		}
		if detail != "" && !seenValidation[g.Detail] {
			validationDetails = append(validationDetails, detail+" Evidence: "+g.Detail)
			seenValidation[g.Detail] = true
		}
	}
	if len(validationDetails) > 0 {
		f.Validation = strings.Join(validationDetails, " ")
	}
	switch u.Kind {
	case "sql_query_candidate":
		f.Title = "SQL database call needs binding review"
		f.Summary = "Scan identified a database-call pattern. Verify the driver and how it separates query structure from values."
		if constructionWithoutOrigin(u) {
			describeOriginless(&f, "SQL query text")
		} else if hasGap(u, "query_text_interpolated") {
			f.RecordType = "finding"
			f.Status = "poor_practice"
			f.Title = "A value is built into SQL query text"
			f.Summary = "Refactor the string-built query to keep values separate from SQL structure using the verified driver API. This construction is a poor-practice finding even when an exploitable injection has not been demonstrated. Field validation is a separate concern."
			if strings.Contains(u.Sink.Text, "Op.like") {
				f.RecordType = "analysis"
				f.Status = "needs_review"
				f.Title = "Interpolated database search value needs library review"
				f.Summary = "A value is inserted into a database search expression. Scan has not established its external source or whether the database library safely separates the value from SQL structure. This is not a confirmed SQL-injection finding."
			}
		}
	case "nosql_query_candidate":
		f.Title = "NoSQL database operation needs review"
		if constructionWithoutOrigin(u) {
			describeOriginless(&f, "a NoSQL $where expression")
		} else if hasGap(u, "query_text_interpolated") {
			f.RecordType = "finding"
			f.Status = "poor_practice"
			f.Title = "A value is built into a NoSQL $where expression"
			f.Summary = "Replace the concatenated or interpolated $where expression with an appropriate data-only query. This executable-string construction is a poor-practice finding even when conversions or filters may prevent exploitation. Review value types and preserve the intended query behavior."
		} else if hasGap(u, "query_document_unvalidated") {
			f.RecordType = "analysis"
			f.Status = "needs_review"
			f.Title = "NoSQL document type constraints need review"
			f.Summary = "A request value reaches a query, update, or insert document. Scan has not established the scalar type or permitted keys/operators for that slot. A structured document is not automatically unsafe; verify the driver and field constraints."
		}
	case "input_validation_candidate":
		f.Title = "Request-field validation needs review"
		f.Summary = "Scan identified a request field used by the handler. Review it against the route's actual business requirements, separately from database protection."
		if hasGap(u, "input_validation_absent") {
			f.RecordType = "analysis"
			f.Status = "needs_review"
			f.Title = "Request-field validation evidence is incomplete"
		}
	case "account_creation_candidate":
		f.Title = "Account-creation requirements need review"
		f.Summary = "Check required fields and enforcing guards before persistence. A modeled account-creation operation is not proof of a validation bypass."
	case "log_sink_candidate":
		describeLog(u, &f)
	case "xss_candidate", "xss_data_candidate":
		describeXSS(u, &f)
	case "command_execution_candidate":
		describeCommand(u, &f)
	case "path_traversal_candidate":
		describePath(u, &f)
	case "outbound_http_candidate":
		f.Title = "Outbound request needs destination review"
		f.Summary = "Scan recorded a possible outbound HTTP use. Verify the destination, request-value handling, and applicable restrictions; this is not a confirmed SSRF finding." + destinationOriginText(u.Outbound) + outboundProvenanceText(u.Outbound)
		if constantDestination(u) {
			f.Summary += " No request value reaches the destination operand; any request values reach only headers or body."
		}
	case "ssrf_candidate":
		describeSSRF(u, &f)
	}
	if (u.Kind == "sql_query_candidate" || u.Kind == "nosql_query_candidate") && len(u.Dependencies) == 0 {
		f.Uncertainty += " No direct request-field dependency was resolved for this use; external control is not established."
	}
	f.AssessmentState = assessmentState(u)
	a := u.Assessment
	if a.Status == "failed" {
		f.Uncertainty += " Semantic assessment failed: " + a.Reason
	} else if a.Status == "not_run" || a.Status == "" {
		f.Uncertainty += " Semantic assessment was not run."
		if strings.Contains(a.Reason, "analyzer not used for this run") {
			f.Uncertainty += " " + a.Reason + "."
		}
		if strings.HasPrefix(a.Reason, "validation_evidence_missing:") {
			f.Uncertainty += " No request was sent: the field-policy gate lacks required evidence, so no model answer could change this Review outcome (" + a.Reason + ")."
		}
		if strings.HasPrefix(a.Reason, "evidence_too_large:") {
			f.Uncertainty += " The evidence this claim needs is larger than the request limit, so no request was sent (" + a.Reason + ")."
		}
	}
	if n := len(a.EvidenceOmissions); n > 0 {
		f.Uncertainty += fmt.Sprintf(" To fit the request limit, %d context evidence item(s) were left out of the request and are listed in the record's evidence_omissions; the assessment did not see them.", n)
	}
	if a.Status == "completed" {
		if answer := a.Answers["validation"]; answer != "" {
			f.Validation += " Model validation answer: " + displayLabel(answer) + "."
			if u.Kind == "sql_query_candidate" || u.Kind == "nosql_query_candidate" {
				f.Validation += " This operation-level answer is not an independent field-policy finding."
			}
		}
		if u.Kind == "input_validation_candidate" && u.Completeness != nil && u.Completeness.ClaimKind == "validation" {
			f.Protection = "Field-policy enforcement: " + displayLabel(a.Protection) + ". " + a.Reason
		} else if u.Kind == "command_execution_candidate" {
			f.Protection = "Command assessment: shell syntax " + displayLabel(a.Answers["shell_syntax_protection"]) + ", executable " + displayLabel(a.Answers["executable_control"]) + ", arguments " + displayLabel(a.Answers["argument_control"]) + ", guard bypass " + displayLabel(a.Answers["guard_bypass"]) + ", coverage " + displayLabel(a.Answers["protection_coverage"]) + ". Scanner policy: " + a.Reason
		} else if u.Kind == "ssrf_candidate" {
			f.Protection = "SSRF assessment: destination control " + displayLabel(a.Answers["destination_control"]) + ", restriction " + displayLabel(a.Answers["destination_restriction"]) + ", coverage " + displayLabel(a.Answers["protection_coverage"]) + ". Scanner policy: " + a.Reason
		} else if u.Kind == "path_traversal_candidate" {
			f.Protection = "Path assessment: traversal " + displayLabel(a.Answers["path_traversal"]) + ", containment " + displayLabel(a.Answers["containment_control"]) + ", coverage " + displayLabel(a.Answers["protection_coverage"]) + ". Scanner policy: " + a.Reason
		} else if u.Kind == "xss_candidate" {
			f.Protection = "Decision XSS exposure: " + displayLabel(a.Answers["xss_exposure"]) + ". Scanner policy: " + a.Reason
		} else if u.Kind == "log_sink_candidate" {
			f.Protection += " Assessed logging exposure: " + displayLabel(a.Answers["log_exposure"]) + " (data class " + displayLabel(a.Answers["data_class"]) + ", content " + displayLabel(a.Answers["content_exposure"]) + ", redaction " + displayLabel(a.Answers["redaction"]) + "). " + a.Reason
		} else {
			f.Protection = "Assessed injection/use protection: " + displayLabel(a.Protection) + ". " + a.Reason
		}
		switch a.FindingStatus {
		case "confirmed_vulnerability":
			if u.Kind == analysis.PollutionKind && u.Pollution != nil && a.QuestionVersion == analysispacks.PollutionProtocol && len(a.BlockingGaps) == 0 {
				f.RecordType, f.Status = "finding", "confirmed_vulnerability"
			}
			if u.Kind == "xss_candidate" && a.QuestionVersion == analysispacks.XSSProtocol && len(a.BlockingGaps) == 0 && a.Answers["xss_exposure"] == "vulnerable" && u.XSS != nil && (u.XSS.Protection != "unknown" || analysispacks.UnsafeOutput(a.Resolutions) != "") {
				f.RecordType, f.Status = "finding", "confirmed_vulnerability"
				f.Title = "Cross-site scripting supported by source analysis"
				f.Summary = "A complete rendering claim and consistent XSS-specific assessment establish an unsafe source-to-sink path. This is a static judgment; independent runtime confirmation remains separate."
			}
			if u.Kind == "log_sink_candidate" && len(a.BlockingGaps) == 0 && a.Answers["log_exposure"] == "vulnerable" {
				f.RecordType = "finding"
				f.Status = "confirmed_vulnerability"
				f.Title = "Sensitive data written to logs, supported by source analysis"
				f.Summary = "The supplied source and logging-specific assessment establish that credential or personal-data content reaches log output without effective redaction. Remove it from the log or log a non-revealing fact instead."
			}
			if u.Kind == "command_execution_candidate" && u.Command != nil && a.QuestionVersion == analysispacks.CommandProtocol && len(a.BlockingGaps) == 0 {
				confirmCommand(u, &f)
			}
			if u.Kind == "path_traversal_candidate" && u.Path != nil && a.QuestionVersion == analysispacks.PathProtocol && len(a.BlockingGaps) == 0 {
				confirmPath(u, &f)
			}
			if u.Kind == "ssrf_candidate" && u.Outbound != nil && a.QuestionVersion == analysispacks.SSRFProtocol && len(a.BlockingGaps) == 0 {
				confirmSSRF(u, &f)
			}
			if u.Completeness != nil && u.Completeness.ClaimKind == "injection" && len(a.BlockingGaps) == 0 && (a.Answers["injection_protection"] == "vulnerable" || a.Answers["injection_protection"] == "insufficient") {
				f.RecordType = "finding"
				f.Status = "confirmed_vulnerability"
				f.Title = "SQL injection supported by source analysis"
				if u.Kind == "nosql_query_candidate" {
					f.Title = "NoSQL injection supported by source analysis"
				}
				f.Summary = "The supplied source and injection-specific assessment establish that request input can affect query syntax or selector structure in the stated analysis scope. Remediate the injection using the verified database API; the underlying construction-practice concern is included in this one finding."
			}
			if u.Completeness != nil && len(u.Completeness.Evidence["conditional_value"]) > 0 {
				f.Uncertainty += " Conditional value paths are present. This static vulnerability judgment is scoped to an unsafe supported path under its configuration/branch precondition, not every runtime configuration; inspect the conditional-expression evidence."
			}
		case "poor_practice":
			if u.Kind == "path_traversal_candidate" && u.Path != nil && a.QuestionVersion == analysispacks.PathProtocol && len(a.BlockingGaps) == 0 {
				confirmWeakPath(u, &f)
			}
			if u.Kind == "ssrf_candidate" && u.Outbound != nil && a.QuestionVersion == analysispacks.SSRFProtocol && len(a.BlockingGaps) == 0 {
				confirmWeakSSRF(u, &f)
			}
			if u.Kind == "input_validation_candidate" && a.QuestionVersion == analysispacks.ValidationProtocol && len(a.BlockingGaps) == 0 && a.Answers["field_requirement"] == "established" && a.Answers["enforcement_coverage"] == "complete" && a.Answers["validation"] == "insufficient" {
				f.RecordType, f.Status = "finding", "poor_practice"
				f.Title = "Declared field validation is not enforced"
				f.Summary = "A source-backed requirement for the named field is not enforced on a supported server path. This is a validation-practice defect; exploitability at a downstream operation is assessed separately."
			}
		case "supported_potential":
			if f.Status != "poor_practice" {
				f.RecordType = "analysis"
				f.Status = "supported_potential"
			}
		case "protected_for_claim":
			if u.Kind == "nosql_query_candidate" && u.APIModel != nil && u.APIModel.ID == "mongoose-path-id-objectid-v1" {
				f.Title = "ObjectId lookup preserves the URL ID as data"
				f.Summary = "The named URL parameter remains a primitive string. Under the pinned Mongoose 4.2.4 contract, findById casts it to ObjectId or raises a cast error without interpreting it as query operators. The source-backed assessment supports protection of this NoSQL-injection claim only."
				f.Uncertainty = "This protection does not establish authorization or ownership checks, valid-ID error handling, business validation or safe rendering of stored content. It assumes the declared dependency and the supplied unmodified request/schema path."
			}
			if u.Kind == "nosql_query_candidate" && u.APIModel != nil && u.APIModel.ID == "mongoose-find-by-id-objectid-v1" {
				f.Title = "ObjectId lookup keeps the constrained identifier as data"
				f.Summary = "The source, transformations and supplied controls support a constrained identifier at findById. The pinned default-ObjectId contract and consistent judgment support protection of this NoSQL-injection claim. Input acquisition is separate from sink semantics."
				f.Uncertainty = "This protection does not establish authorization, ownership, valid-ID error handling, business validation or safe stored-content rendering. Inspect the separate source/type/transfer evidence and declared dependency assumptions."
			}
			if u.Kind == "path_traversal_candidate" {
				f.Title = "File path is contained"
				f.Summary = "Source-backed containment on the same value and a consistent path assessment support protection of this file operation against traversal for the stated claim. Preserve the control; this does not assess other file operations, symbolic-link or race behavior, or authorization of the selected file."
			}
			if u.Kind == "ssrf_candidate" {
				f.Title = "Outbound destination is restricted"
				f.Summary = "A source-backed scheme and host restriction on the same value and a consistent SSRF assessment support protection of this outbound call for the stated claim. Preserve the control; this does not assess other calls, redirect targets beyond the supplied source or network policy."
			}
			if u.Kind == "command_execution_candidate" {
				f.Title = "Process operands are constrained"
				f.Summary = "Source-backed controls and a consistent command assessment support protection of every applicable facet of this process invocation for the stated claim. Preserve the controls; this does not assess other invocations."
			}
			if u.Kind == "input_validation_candidate" && u.Completeness != nil && u.Completeness.ClaimKind == "validation" {
				f.Title = "Declared field policy is enforced"
				f.Summary = "The supplied implementation and validation assessment support enforcement of the exact named field constraints. Downstream sink protection remains a separate claim."
			}
			if f.Status != "poor_practice" {
				f.RecordType = "protection"
				f.Status = "protected_for_claim"
			}
		case "not_applicable":
			if f.Status != "poor_practice" {
				f.RecordType = "analysis"
				f.Status = "not_applicable"
			}
		case "needs_evidence":
			if f.Status != "poor_practice" {
				f.Status = "needs_evidence"
			}
		}
		if f.Status == "poor_practice" && u.APIModel != nil {
			namedRuleOutcome(analysispacks.NamedOperationOutcome(u.APIModel.ID, a), &f)
		}
	}
	if f.RecordType == "protection" && (a.Status == "failed" || protectionBlocked(u)) {
		f.Status = "needs_evidence"
	}
	if f.RecordType == "protection" && f.Status != "protected_for_claim" {
		f.RecordType = "analysis"
		f.Title = "Protection evidence is inconclusive"
		f.Summary = "Some protective behavior was observed, but the complete claim remains unresolved. Review the named source, path and assessment gaps before relying on this output."
	}
	if f.RecordType == "protection" && u.Kind == "sql_query_candidate" {
		f.Title = "SQL values remain separate from query syntax"
		f.Summary = "The verified driver binding and injection assessment support data/statement separation for this operation. Field validity and authorization are separate claims."
	}
	if f.Status == "poor_practice" && u.Kind == "log_sink_candidate" {
		f.Uncertainty += " Who can read the log destination and how long it is retained have not been assessed; that does not remove this remediation task."
	} else if f.Status == "poor_practice" && u.Kind != "input_validation_candidate" {
		f.Uncertainty += " Exploitability is separate from the established construction practice; a missing or inconclusive semantic assessment does not remove this remediation task."
	}
	if a.DeduplicatedFrom != "" {
		f.Uncertainty += " Assessment derived from equivalent entry context " + a.DeduplicatedFrom + "; scanner policy was applied independently to this candidate."
	}
	if u.Deserialization != nil {
		describeDeserialization(u, &f)
	}
	if analysis.StoredDocumentOnly(u) {
		f.RecordType, f.Status = "analysis", "not_applicable"
		f.Title = "Document insert has no injection operand"
		f.Summary = "The verified insert stores document data. A later query or executable expression using stored data is a separate claim."
		f.Protection = "NoSQL syntax protection does not apply to this insert."
	}

	if u.Exposure != nil {
		describeExposure(u, &f)
	}
	if u.MassAssignment != nil {
		describeMassAssignment(u, &f)
	}
	if u.Authorization != nil {
		describeAuthorization(u, &f)
	}
	if u.Enumeration != nil || u.Recovery != nil || u.PasswordHash != nil {
		describeAccount(u, &f)
	}
	if u.Configuration != nil {
		describeConfiguration(u, &f)
	}
	if u.Code != nil || u.Redirect != nil {
		describeInterpreter(u, &f)
	}
	if u.Upload != nil {
		describeUpload(u, &f)
	}
	if u.Kind == analysis.PollutionKind {
		describePollution(&f)
	}
	describeFunctionOrigin(u, &f)
	// The last step that sets the status. The folds, counts and exports read it
	// later.
	classifyExposure(u, &f)
	// Keep an independent construction warning when the operation
	// answer leaves the input path open.
	if u.OpenCall() && (f.Status != "poor_practice" || a.FindingStatus == "confirmed_vulnerability") {
		f.Title = "Possible request-controlled operation"
		f.Summary = "The scanner found a possible input path. Review the operation and its surrounding code."
		f.Protection = a.Reason
		if a.Status == "completed" && a.QuestionVersion == analysispacks.OpenCallProtocol && a.Answers[analysispacks.OpenQuestion] == "unsafe_flow" && a.FindingStatus == "confirmed_vulnerability" && len(a.BlockingGaps) == 0 {
			f.RecordType, f.Status = "finding", "confirmed_vulnerability"
			f.Title = "Unsafe request input at " + displayLabel(strings.TrimSuffix(u.Kind, "_candidate"))
			f.Summary = a.Reason
		}
	}
	// The advice is built last, from the final record type and status: a
	// family step above can still raise a record to a finding.
	f.Recommendations = scopedGuidance(u, f)
	// The strategy is chosen last, from the same final status.
	strategy := StrategyFor(u, f.Status)
	f.Strategy = &strategy
	return f
}

// externalOriginEstablished reports a dependency whose origin is outside the
// program: a request, storage, file, fetched, browser or API-response value.
// Constant and environment origins do not count.
func externalOriginEstablished(u analysis.CandidateUse) bool {
	for _, d := range u.Dependencies {
		switch d.Source.Kind {
		case "", "constant", "environment", "environment_source", "literal_sensitive_source":
			continue
		}
		return true
	}
	return false
}

// constructionWithoutOrigin is a query built from values none of which has an
// established external origin. It presents as Review, not as a finding.
func constructionWithoutOrigin(u analysis.CandidateUse) bool {
	return (u.Kind == "sql_query_candidate" || u.Kind == "nosql_query_candidate") && hasGap(u, "query_text_interpolated") && !externalOriginEstablished(u)
}

func describeOriginless(f *analysis.Finding, target string) {
	f.RecordType, f.Status = "analysis", "needs_review"
	f.Title = "A value is built into " + target + " with no established external origin"
	f.Summary = "A value is inserted into " + target + ", but no request, storage, file or other external origin was resolved for it. Without an external origin this is not reported as a finding. Review where the value comes from; binding it is still the better construction."
}

func hasGap(u analysis.CandidateUse, kind string) bool {
	for _, g := range u.Gaps {
		if g.Kind == kind {
			return true
		}
	}
	return false
}

// Display must not inherit a safe label from an old assessment whose source claim
// still declares blockers. The raw model answer remains available for audit.
func protectionBlocked(u analysis.CandidateUse) bool {
	if len(u.Assessment.BlockingGaps) > 0 || len(analysis.UnreadAround(u)) > 0 {
		return true
	}
	if c := u.Completeness; c != nil {
		if len(c.Blockers) > 0 {
			return true
		}
		for _, role := range c.Required {
			if len(c.Evidence[role]) == 0 {
				return true
			}
		}
	}
	return false
}

// namedRuleOutcome applies the answer about a call known by its name to a poor practice
// that a scanner rule gave. The rule took the call for the operation of its contract, so it
// stands only when the model answered that it is; otherwise the record is Not applicable or
// Review, as the judge decides for its own statuses.
func namedRuleOutcome(outcome string, f *analysis.Finding) {
	switch outcome {
	case analysispacks.NamedOperationNotIt:
		f.RecordType, f.Status = "analysis", "not_applicable"
		f.Title = "The named call is not this operation"
		f.Summary = "The model answered that the code does not do what its name or form suggests, so this claim does not apply to it."
	case analysispacks.NamedOperationOpen:
		f.RecordType, f.Status = "analysis", "needs_evidence"
		f.Title = "Operation known by its name needs review"
		f.Summary = "The scanner took this code for the operation of the claim from its name or form only, and the model did not establish that it is. Check what the code does; the claim applies only if it is that operation."
	}
}
