package analysis

import (
	"slices"
	"strings"
)

// SavedProtectionSupported checks the support for a Protected presentation.
// It checks persisted facts without issuing a new request or applying a new
// analyzer version to the saved run.
func SavedProtectionSupported(u CandidateUse) bool {
	a := u.Assessment
	if len(a.BlockingGaps) != 0 || len(UnreadAround(u)) != 0 {
		return false
	}
	if a.Status == "not_run" {
		return a.FindingStatus == "" && len(a.PathGroups) == 0 && savedDeterministicProtection(u)
	}
	if a.Status != "completed" || a.FindingStatus != "protected_for_claim" ||
		a.Protection != "sufficient" && !(u.Kind == ConfigurationKind && a.Protection == "protected") {
		return false
	}
	return savedProtectionSupported(u) && savedProtectedPathGroups(u) && savedJudgedControls(u)
}

// XSS and logging can receive deterministic labels before applying an answer.
// Check their positive premise even when the stored finding is a Review row.
func savedWouldPresentDeterministicProtection(u CandidateUse) bool {
	a := u.Assessment
	if a.Status == "failed" || a.Status == "completed" && a.FindingStatus != "" {
		return false
	}
	switch u.Kind {
	case "xss_candidate":
		return savedXSSEligible(u) && savedRenderingProtection(u.XSS.Protection)
	case "log_sink_candidate":
		if ConfiguredLog(u) {
			return savedNonContentConfiguration(u.Dependencies, false)
		}
		return savedNonContentLog(u)
	default:
		return false
	}
}

func savedJudgedControls(u CandidateUse) bool {
	a := u.Assessment.Answers
	switch u.Kind {
	case "xss_candidate":
		return savedXSSControls(u) && a["output_context"] == u.XSS.OutputContext &&
			a["xss_exposure"] == "protected" && a["xss_all_paths_protected"] == "yes" &&
			(a["encoding_adequacy"] == "adequate" || a["sanitizer_effectiveness"] == "effective")
	case "input_validation_candidate":
		return a["validation"] == "sufficient" && a["field_requirement"] == "established" &&
			a["enforcement_coverage"] == "complete"
	case "sql_query_candidate", "nosql_query_candidate":
		return savedInjectionControls(u)
	case "authorization_candidate":
		return savedAuthorizationControls(u)
	case "path_traversal_candidate":
		return savedPathControls(u)
	case "ssrf_candidate":
		return savedSSRFControls(u)
	case "command_execution_candidate":
		return u.Command != nil && savedContractMatches(u, u.Command.ContractID) &&
			savedEvidenceRoles(u, "input_source", "sink_binding", "invoked_callable", "control_flow", "command_operands", "execution_configuration") &&
			savedCommandAnswers(a) && savedGuardedCommandPaths(u.Command.Paths, u.Context, "command_operand", "guard", "php_filter_filter_validate_url")
	case PollutionKind:
		return u.Pollution != nil && (u.Pollution.ContractID == "" || savedContractMatches(u, u.Pollution.ContractID)) &&
			len(u.Pollution.Open) == 0 && a["prototype_key_control"] == "protected" &&
			a["key_guard_bypass"] == "no_bypass" && a["protection_coverage"] == "complete" &&
			savedGuardedCommandPaths(u.Pollution.Paths, u.Context, "key_guard")
	case "code_execution_candidate", "template_injection_candidate", "open_redirect_candidate":
		return savedInterpreterControls(u)
	case DeserializationKind:
		return u.Deserialization != nil && a["deserialization_exposure"] == "protected" &&
			a["protection_coverage"] == "complete" && (a["integrity_control"] == "verified_before_decode" || a["class_restriction"] == "adequate") &&
			savedContractMatches(u, u.Deserialization.ContractID) &&
			savedGuardedCommandPaths(u.Deserialization.Paths, u.Context, "class_restriction", "deserialization_guard", "deserialization_option")
	case "file_upload_candidate":
		return savedUploadControls(u)
	case "log_sink_candidate":
		return savedJudgedLog(u)
	case "info_exposure_candidate":
		return u.Exposure != nil && (a["exposure_output"] == "benign" ||
			a["exposure_reach"] == "restricted" && len(u.Exposure.Guards) != 0)
	case "mass_assignment_candidate":
		return u.MassAssignment != nil && a["key_restriction"] == "adequate" && u.MassAssignment.HasKeyGuard(KeyAllowList)
	case ConfigurationKind:
		return u.Configuration != nil && (a["setting_effect"] == "not_in_effect" || a["weakness"] == "benign" ||
			a["mitigation"] == "adequate" && len(u.Configuration.Mitigations) != 0)
	case AccountEnumerationKind:
		return u.Enumeration != nil && (a["response_difference"] == "indistinguishable" || a["existence_disclosure"] == "does_not_disclose")
	case RecoveryDeliveryKind:
		return u.Recovery != nil && a["validation_coverage"] == "complete" && a["secret_quality"] == "adequate" &&
			(!u.Recovery.SecretBits.Known || u.Recovery.SecretBits.Bits >= 64) &&
			!(a["recipient_control"] == "account_bound" && u.Recovery.RecipientOrigin == RecipientRequestValue)
	default:
		// Also PasswordHashKind: no answer protects a password hash, see
		// passwordHashPolicy in the judge package.
		return false
	}
}

func savedProtectedPathGroups(u CandidateUse) bool {
	groups := u.Assessment.PathGroups
	if len(groups) == 0 {
		return true
	}
	seen := make(map[int]bool, len(groups))
	keys := make(map[string]bool, len(groups))
	covered := make(map[int]bool, len(u.Dependencies))
	for _, group := range groups {
		if group.Status != "completed" || group.FindingStatus != "protected_for_claim" ||
			group.Protection != "" && group.Protection != "sufficient" || seen[group.Group] || keys[group.Key] {
			return false
		}
		seen[group.Group], keys[group.Key] = true, true
		for _, i := range group.Dependencies {
			if i < 0 || i >= len(u.Dependencies) || covered[i] {
				return false
			}
			covered[i] = true
		}
	}
	return len(covered) == len(u.Dependencies)
}

func savedAuthorizationControls(u CandidateUse) bool {
	f, a := u.Authorization, u.Assessment.Answers
	if f == nil || !savedEvidenceRoles(u, "subject_selection", "protected_operation", "entry_access", "control_flow") {
		return false
	}
	guard, access := a["guard_adequacy"], a["access_adequacy"]
	if guard == "none" && len(f.Guards) > 0 || guard == "adequate" && !slices.ContainsFunc(f.Guards, func(g AuthorizationGuard) bool {
		return savedSourceBacked(g.Evidence)
	}) {
		return false
	}
	if access == "adequate" {
		if u.EntryFacts == nil || u.EntryFacts.Access == nil || u.EntryFacts.Access.Authentication == AccessNone {
			return false
		}
		if guard != "adequate" && (u.EntryFacts.Access.Authentication != AccessRequired ||
			!slices.ContainsFunc(u.EntryFacts.Access.Sources, savedSourceBacked)) {
			return false
		}
	}
	return guard == "adequate" || access == "adequate" && (guard == "none" || len(f.ResponseFields) > 0)
}

func savedContractMatches(u CandidateUse, contract string) bool {
	return contract != "" && u.APIModel != nil && u.APIModel.ID == contract
}

func savedEvidenceRoles(u CandidateUse, roles ...string) bool {
	return savedRoleEvidence(u.Completeness.Evidence, roles, false)
}

func savedRoleEvidence(evidence map[string][]Evidence, roles []string, requireUnique bool) bool {
	seen := map[string]bool{}
	for _, role := range roles {
		if seen[role] {
			if requireUnique {
				return false
			}
			continue
		}
		if role == "" || !slices.ContainsFunc(evidence[role], savedSourceBacked) {
			return false
		}
		seen[role] = true
	}
	return true
}

func savedSSRFControls(u CandidateUse) bool {
	f, a := u.Outbound, u.Assessment.Answers
	if f == nil || f.DestinationOrigin != DestinationRequest || !savedContractMatches(u, f.ContractID) ||
		!savedEvidenceRoles(u, "input_source", "sink_binding", "invoked_callable", "control_flow", "destination_operand") ||
		a["destination_control"] == "" || a["destination_control"] == "none" || a["protection_coverage"] != "complete" {
		return false
	}
	if a["destination_restriction"] != "host_allowlist" && a["destination_restriction"] != "scheme_and_host_check" {
		return false
	}
	return savedGuardedCommandPaths(f.Paths, u.Context, "destination_guard", "ssrf_guard")
}

func savedInjectionControls(u CandidateUse) bool {
	a := u.Assessment.Answers
	if u.APIModel == nil || a["injection_protection"] != "protected" {
		return false
	}
	// These wire IDs are declared by analysispacks, which depends on analysis.
	// A stored contract and question version must select the same profile.
	const (
		sqlTextContract  = "sql-text-v1"
		sqlTextProtocol  = "sql-text-operation-v1"
		documentContract = "mongodb-document-query-v1"
		documentProtocol = "document-operation-v3"
		// documentProtocolV2 is the same question set without operand facts;
		// reports saved with it stay readable.
		documentProtocolV2 = "document-operation-v2"
	)
	protocol, contract := u.Assessment.QuestionVersion, u.APIModel.ID
	switch {
	case contract == sqlTextContract || protocol == sqlTextProtocol:
		return contract == sqlTextContract && protocol == sqlTextProtocol && u.Kind == "sql_query_candidate" &&
			a["operation"] == "runs_sql" && a["request_control"] == "data_only"
	case contract == documentContract || protocol == documentProtocol || protocol == documentProtocolV2:
		return contract == documentContract && (protocol == documentProtocol || protocol == documentProtocolV2) && u.Kind == "nosql_query_candidate" &&
			a["operation"] == "database_query" && a["request_control"] == "data_only"
	}
	if u.Kind == "nosql_query_candidate" {
		for _, role := range []string{"all_paths_protected", "guard_coverage", "library_coverage", "path_coverage", "source_coverage"} {
			if a[role] != "yes" {
				return false
			}
		}
	}
	// The injection policy derives effective protection from the claim-specific
	// answer. The raw generic protection choice remains independent evidence.
	return true
}

func savedPathControls(u CandidateUse) bool {
	a, f := u.Assessment.Answers, u.Path
	if f == nil || len(f.Paths) == 0 || !savedContractMatches(u, f.ContractID) ||
		!savedEvidenceRoles(u, "input_source", "sink_binding", "invoked_callable", "control_flow", "path_operands") ||
		a["path_traversal"] != "protected" || a["protection_coverage"] != "complete" {
		return false
	}
	for _, p := range f.Paths {
		if p.Protection != "guarded" || p.DecodedAfterGuard || !savedPathContainment(u, p, a["containment_control"]) {
			return false
		}
	}
	return true
}

func savedPathContainment(u CandidateUse, p PathFlow, containment string) bool {
	if containment == "resolved_boundary" && (!p.RealpathBeforeGuard || !slices.Contains(p.Transforms, PathTransformRealpath)) {
		return false
	}
	for _, i := range p.Controls {
		if i < 0 || i >= len(u.Path.Guards) {
			continue
		}
		g := u.Path.Guards[i]
		if !EnforcingPathGuard(g.Kind) || g.Context < 0 || g.Context >= len(u.Context) ||
			!savedPathGuardEvidence(g.Kind, u.Context[g.Context]) {
			continue
		}
		switch containment {
		case "finite_allowlist":
			if g.Kind == PathGuardAllowlist {
				return true
			}
		case "lexical_boundary", "resolved_boundary":
			if g.Kind != PathGuardAllowlist {
				return true
			}
		}
	}
	return false
}

func savedPathGuardEvidence(kind string, evidence Evidence) bool {
	if !savedSourceBacked(evidence) {
		return false
	}
	if savedGuardKind(evidence.Kind) {
		return true
	}
	switch kind {
	case PathGuardFrameworkRoot:
		return evidence.Kind == "framework_root"
	case PathGuardSingleComponent:
		return evidence.Kind == "path_component_proof"
	case PathGuardComponentSanitizer:
		return slices.Contains([]string{"path_component_proof", "entry_registration", "path_operand", "call_argument_dependency", "component_sanitizer", "invoked_callable"}, evidence.Kind)
	case PathGuardLibraryEntryCheck:
		return evidence.Kind == "path_operand" || evidence.Kind == "library_contract"
	default:
		return false
	}
}

func savedCommandAnswers(a map[string]string) bool {
	if a["protection_coverage"] != "complete" || a["guard_bypass"] == "bypass_identified" {
		return false
	}
	covered := false
	for _, facet := range []string{"shell_syntax_protection", "executable_control", "argument_control"} {
		switch a[facet] {
		case "protected", "constrained":
			covered = true
		case "not_applicable":
		default:
			return false
		}
	}
	return covered
}

func savedGuardedCommandPaths(paths []CommandPath, context []Evidence, operationKinds ...string) bool {
	if len(paths) == 0 {
		return false
	}
	keyGuard := slices.Contains(operationKinds, "key_guard")
	for _, p := range paths {
		if p.Protection != "guarded" || len(p.Controls) == 0 {
			return false
		}
		for _, i := range p.Controls {
			if i < 0 || i >= len(context) || !savedSourceBacked(context[i]) {
				return false
			}
			kind := context[i].Kind
			if !slices.Contains(operationKinds, kind) && (keyGuard || !savedGuardKind(kind)) {
				return false
			}
		}
	}
	return true
}

func savedGuardKind(kind string) bool {
	switch strings.TrimPrefix(kind, "ssrf_") {
	case "terminating_guard", "enclosing_guard", "guard_test", "branch_precondition", "branch_false_precondition", "branch_true_precondition":
		return true
	default:
		return false
	}
}

func savedInterpreterControls(u CandidateUse) bool {
	a := u.Assessment.Answers
	if a["protection_coverage"] != "complete" {
		return false
	}
	if u.Redirect != nil && u.Kind == "open_redirect_candidate" {
		if !savedContractMatches(u, u.Redirect.ContractID) || a["destination_control"] == "" || a["destination_control"] == "none" || a["destination_control"] == "fixed_origin" ||
			!savedGuardedCommandPaths(u.Redirect.Paths, u.Context, "redirect_operand") {
			return false
		}
		switch a["destination_restriction"] {
		case "host_allowlist":
			return true
		case "same_site_relative", "parsed_origin_check":
			return !slices.ContainsFunc(u.Completeness.ModelFacts, func(fact string) bool {
				return fact == "redirect_predicate_bypass" || strings.HasPrefix(fact, "redirect_predicate_bypass:")
			})
		}
		return false
	}
	if u.Code == nil || !savedContractMatches(u, u.Code.ContractID) || len(u.Code.Paths) == 0 || a["code_control"] == "" || a["code_control"] == "none" ||
		a["code_control"] == "data_only" || (a["code_restriction"] != "allowlist_grammar" && a["code_restriction"] != "type_conversion") {
		return false
	}
	return savedGuardedCommandPaths(u.Code.Paths, u.Context, "code_operand") ||
		!slices.ContainsFunc(u.Code.Paths, func(p CommandPath) bool { return p.Protection == "unknown" }) &&
			slices.ContainsFunc(u.Completeness.Evidence["code_constrained_operand"], savedSourceBacked)
}

func savedUploadControls(u CandidateUse) bool {
	a, f := u.Assessment.Answers, u.Upload
	if f == nil || a["protection_coverage"] != "complete" || a["execution_exposure"] == "served_executable" {
		return false
	}
	if f.DestinationServed == "no" && a["execution_exposure"] == "not_served" {
		return true
	}
	if f.StoredName != "server_generated" {
		return false
	}
	if f.ExtensionOrigin == "fixed" {
		return true
	}
	restriction := a["type_restriction"]
	return (f.ExtensionOrigin == "allow_listed" || f.ExtensionOrigin == "content_derived") &&
		f.ServerTypeControl() && (restriction == "re_encoded" || restriction == "content_check" || restriction == "extension_allow_list")
}

func savedJudgedLog(u CandidateUse) bool {
	a := u.Assessment.Answers
	if a["log_exposure"] != "protected" {
		return false
	}
	if ConfiguredLog(u) {
		return savedNonContentConfiguration(u.Dependencies, true) && a["content_exposure"] == "no" &&
			(a["redaction"] == "yes" || a["redaction"] == "not_applicable")
	}
	return a["content_exposure"] == "no" || a["redaction"] == "yes" || a["data_class"] == "other"
}
