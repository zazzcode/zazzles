package codescan

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

type controlFacts struct {
	RelatedUse        string        `json:"related_use"`
	Operation         string        `json:"operation"`
	Type              string        `json:"type"`
	OutputContext     string        `json:"output_context"`
	Protection        string        `json:"protection"`
	OriginResolved    bool          `json:"origin_resolved"`
	ExtensionOrigin   string        `json:"extension_origin"`
	StoredName        string        `json:"stored_name"`
	DestinationServed string        `json:"destination_served"`
	Contract          string        `json:"contract_id"`
	Paths             []controlPath `json:"paths"`
	Open              []string      `json:"open"`
}
type controlPath struct {
	DecodedAfterGuard   bool     `json:"decoded_after_guard"`
	RealpathBeforeGuard bool     `json:"realpath_before_guard"`
	Transforms          []string `json:"transforms"`
	OutputContext       string   `json:"output_context"`
	Dependency          *int     `json:"dependency"`
	Protection          string   `json:"protection"`
	Operand             string   `json:"operand"`
	Controls            []int    `json:"controls"`
}

func sourceBacked(e evidence) bool {
	return e.Span.File != "" && e.Span.StartLine > 0 && e.Span.EndByte > e.Span.StartByte && isHex(e.SHA256, 64)
}

func validSavedResult(u scanUse, f scanFinding, access *entryAccess) bool {
	a := u.Assessment
	if !oneOf(a.Status, "not_run", "failed", "completed") || a.Status != f.AssessmentState ||
		a.FindingStatus != "" && !validAssessmentStatus(a.FindingStatus) || !scanmeaning.ValidRecord(f.RecordType, f.Status) {
		return false
	}
	const protected = "protected_for_claim"
	if f.Status == protected || a.FindingStatus == protected || wouldPresentProtection(u) {
		if !supportedProtection(u, access) && (f.Status == protected || a.FindingStatus == protected && f.Status != "needs_evidence" || !explicitProtectionDowngrade(u)) {
			return false
		}
	}
	const exposure = "confirmed_data_exposure"
	settled := func(status string) bool {
		return a.Status == "completed" && a.FindingStatus == status && len(a.Blocking) == 0
	}
	switch f.Status {
	case "confirmed_vulnerability", "supported_potential":
		if a.Status != "completed" || a.FindingStatus != f.Status || f.Status == "confirmed_vulnerability" && len(a.Blocking) > 0 {
			return false
		}
	case "poor_practice":
		if !settled(f.Status) && !savedPractice(u) {
			return false
		}
	case exposure:
		// The scanner alone decides which claim is a disclosure. The reader
		// requires what a repair needs: the basis of a confirmed vulnerability
		// or of a poor practice.
		if !scanmeaning.StatusFromAssessment(f.Status, a.Status, a.FindingStatus, len(a.Blocking) > 0) && !savedPractice(u) {
			return false
		}
	case "not_applicable":
		if a.FindingStatus != f.Status && !(u.Kind == "nosql_query_candidate" && contractMatches(u, "marsdb-collection-v1") &&
			u.Completeness != nil && len(u.Completeness.Evidence["sink_binding"]) > 0 && len(u.Completeness.Evidence["stored_document_operand"]) > 0) {
			return false
		}
	}
	return !settled("confirmed_vulnerability") || f.Status == a.FindingStatus || f.Status == exposure
}

func explicitProtectionDowngrade(u scanUse) bool {
	c := u.Completeness
	return len(u.Assessment.Blocking) > 0 || c != nil && (len(c.Blockers) > 0 || slices.ContainsFunc(c.Required, func(role string) bool { return len(c.Evidence[role]) == 0 }))
}

func wouldPresentProtection(u scanUse) bool {
	a := u.Assessment
	if a.Status == "failed" || a.Status == "completed" && a.FindingStatus != "" {
		return false
	}
	switch u.Kind {
	case "xss_candidate":
		return xssEligible(u) && oneOf(u.XSS.Protection, "encoded", "sanitized")
	case "log_sink_candidate":
		return nonContentLog(u, false)
	}
	return false
}

func hasGap(u scanUse, kinds ...string) bool {
	return slices.ContainsFunc(u.Gaps, func(g gap) bool { return slices.Contains(kinds, g.Kind) })
}

func xssEligible(u scanUse) bool {
	return u.XSS != nil && !hasGap(u, "render_options_unresolved") && (u.XSS.Type != "stored" || u.XSS.OriginResolved)
}

func xssProof(u scanUse) bool {
	x := u.XSS
	return xssEligible(u) && !oneOf(x.OutputContext, "", "unknown", "mixed") && (x.Type != "cross_tier" || x.OriginResolved) &&
		oneOf(x.Protection, "encoded", "sanitized") && !slices.ContainsFunc(x.Paths, func(p savedXSSPath) bool { return !oneOf(p.Protection, "encoded", "sanitized") }) &&
		!hasGap(u, "storage_origin_unresolved", "render_protection_unresolved", "xss_context_unresolved", "work_limit", "dependency_limit", "transfer_limit", "gap_limit", "template_parse_unresolved")
}

func nonContentLog(u scanUse, backed bool) bool {
	if configuredLog(u) {
		allowed := false
		for _, d := range u.Dependencies {
			switch d.SinkSlot {
			case "log_non_content":
				allowed = allowed || !backed || d.Source.Kind == "configuration_source" && sourceBacked(d.Source)
			case "log_content", "log_url_metadata", "log_unknown_content":
				return false
			}
		}
		return allowed
	}
	return hasGap(u, "log_non_content_only") && !hasGap(u, "log_request_line_credential", "log_request_line_hint", "log_protocol_credential",
		"log_request_container", "log_sensitive_field_hint", "log_transform_unresolved") &&
		(!backed || slices.ContainsFunc(u.Dependencies, func(d struct {
			Source     evidence   `json:"source"`
			SinkSlot   string     `json:"sink_slot"`
			StorageKey string     `json:"storage_key"`
			Transfers  []evidence `json:"transfers"`
		}) bool {
			return sourceBacked(d.Source)
		}))
}

func savedPractice(u scanUse) bool {
	switch u.Kind {
	case "sql_query_candidate", "nosql_query_candidate":
		return hasGap(u, "query_text_interpolated")
	case "log_sink_candidate":
		return !configuredLog(u) && (hasGap(u, "log_protocol_credential") || hasGap(u, "log_request_line_credential") && !hasGap(u, "log_request_line_conditional"))
	case "xss_candidate":
		return xssEligible(u) && oneOf(u.XSS.Protection, "raw", "ineffective") && (u.XSS.Type != "cross_tier" || u.XSS.OriginResolved)
	case "file_upload_candidate":
		return u.Upload != nil && u.Upload.ExtensionOrigin == "client" && !serverTypes(u.Upload) && u.Completeness != nil && len(u.Completeness.Blockers) == 0
	}
	return false
}

func serverTypes(f *savedUploadFacts) bool {
	for _, c := range f.TypeControls {
		if !c.ClientControlled {
			return true
		}
	}
	return false
}

func expectedClaim(kind string) string {
	switch kind {
	case "sql_query_candidate", "nosql_query_candidate":
		return "injection"
	case "input_validation_candidate":
		return "validation"
	case "code_execution_candidate", "template_injection_candidate":
		return "code"
	case "open_redirect_candidate":
		return "redirect"
	case "file_upload_candidate":
		return "upload"
	case "prototype_write_candidate":
		return "pollution"
	case "info_exposure_candidate":
		return "exposure"
	}
	return strings.TrimSuffix(kind, "_candidate")
}

func supportedProtection(u scanUse, access *entryAccess) bool {
	a := u.Assessment
	c := u.Completeness
	if a.Status == "not_run" {
		if a.FindingStatus != "" || len(a.Blocking) > 0 || len(a.PathGroups) > 0 {
			return false
		}
		if c != nil && (len(c.Blockers) > 0 || len(c.Judged) > 0 || !requiredRoles(u)) {
			return false
		}
		switch u.Kind {
		case "xss_candidate":
			return xssProof(u) && c != nil && c.ClaimKind == expectedClaim(u.Kind) && len(c.Required) > 0
		case "log_sink_candidate":
			return nonContentLog(u, true)
		}
		return false
	}
	if a.Status != "completed" || a.FindingStatus != "protected_for_claim" ||
		a.Protection != "sufficient" && !(u.Kind == "configuration_candidate" && a.Protection == "protected") ||
		len(a.Blocking) > 0 || c == nil || len(c.Required) == 0 || c.ClaimKind != expectedClaim(u.Kind) ||
		len(c.Blockers) > 0 || len(c.Judged) > 0 || !requiredRoles(u) {
		return false
	}
	groups, keys, covered := map[int]bool{}, map[string]bool{}, map[int]bool{}
	for _, g := range a.PathGroups {
		if g.Status != "completed" || g.FindingStatus != "protected_for_claim" || !oneOf(g.Protection, "", "sufficient") ||
			groups[g.Group] || keys[g.Key] {
			return false
		}
		groups[g.Group], keys[g.Key] = true, true
		for _, n := range g.Dependencies {
			if n < 0 || n >= len(u.Dependencies) || covered[n] {
				return false
			}
			covered[n] = true
		}
	}
	if len(a.PathGroups) > 0 && len(covered) != len(u.Dependencies) {
		return false
	}
	switch u.Kind {
	case "input_validation_candidate":
		return a.Answers["validation"] == "sufficient" && a.Answers["field_requirement"] == "established" && a.Answers["enforcement_coverage"] == "complete"
	case "sql_query_candidate", "nosql_query_candidate":
		return injectionProof(u)
	case "authorization_candidate":
		return authorizationProof(u, access)
	case "ssrf_candidate":
		return ssrfProof(u)
	case "open_redirect_candidate":
		return redirectProof(u)
	case "command_execution_candidate":
		return u.Command != nil && contractMatches(u, u.Command.Contract) && a.Answers["protection_coverage"] == "complete" &&
			a.Answers["guard_bypass"] != "bypass_identified" && guardedPaths(u, u.Command.Paths, "command_operand", "guard", "php_filter_filter_validate_url")
	case "prototype_write_candidate":
		return u.Pollution != nil && (u.Pollution.Contract == "" || contractMatches(u, u.Pollution.Contract)) && len(u.Pollution.Open) == 0 &&
			a.Answers["prototype_key_control"] == "protected" && a.Answers["key_guard_bypass"] == "no_bypass" &&
			a.Answers["protection_coverage"] == "complete" && guardedPaths(u, u.Pollution.Paths, "key_guard")
	case "xss_candidate":
		return xssProof(u) && a.Answers["output_context"] == u.XSS.OutputContext && a.Answers["xss_exposure"] == "protected" &&
			a.Answers["xss_all_paths_protected"] == "yes" && (a.Answers["encoding_adequacy"] == "adequate" || a.Answers["sanitizer_effectiveness"] == "effective")
	case "path_traversal_candidate":
		return pathProtection(u)
	case "file_upload_candidate":
		f := u.Upload
		if f == nil || a.Answers["protection_coverage"] != "complete" || a.Answers["execution_exposure"] == "served_executable" {
			return false
		}
		return f.DestinationServed == "no" && a.Answers["execution_exposure"] == "not_served" || f.StoredName == "server_generated" &&
			(f.ExtensionOrigin == "fixed" || oneOf(f.ExtensionOrigin, "allow_listed", "content_derived") && serverTypes(f) &&
				oneOf(a.Answers["type_restriction"], "re_encoded", "content_check", "extension_allow_list"))
	case "deserialization_candidate":
		return u.Deserialization != nil && a.Answers["deserialization_exposure"] == "protected" && a.Answers["protection_coverage"] == "complete" &&
			(a.Answers["integrity_control"] == "verified_before_decode" || a.Answers["class_restriction"] == "adequate") &&
			contractMatches(u, u.Deserialization.Contract) && guardedPaths(u, u.Deserialization.Paths, "class_restriction", "deserialization_guard", "deserialization_option")
	case "log_sink_candidate":
		if a.Answers["log_exposure"] != "protected" {
			return false
		}
		if configuredLog(u) {
			return nonContentLog(u, true) && a.Answers["content_exposure"] == "no" && oneOf(a.Answers["redaction"], "yes", "not_applicable")
		}
		return a.Answers["content_exposure"] == "no" || a.Answers["redaction"] == "yes" || a.Answers["data_class"] == "other"
	case "code_execution_candidate", "template_injection_candidate":
		f := u.Code
		return f != nil && contractMatches(u, f.Contract) && len(f.Paths) > 0 && a.Answers["protection_coverage"] == "complete" &&
			!oneOf(a.Answers["code_control"], "", "none", "data_only") && oneOf(a.Answers["code_restriction"], "allowlist_grammar", "type_conversion") &&
			(guardedPaths(u, f.Paths, "code_operand") || !slices.ContainsFunc(f.Paths, func(p controlPath) bool { return p.Protection == "unknown" }) && roleProof(u, "code_constrained_operand"))
	case "info_exposure_candidate":
		return u.Exposure != nil && (a.Answers["exposure_output"] == "benign" || a.Answers["exposure_reach"] == "restricted" && len(u.Exposure.Guards) > 0)
	case "configuration_candidate":
		return u.Configuration != nil && (a.Answers["setting_effect"] == "not_in_effect" || a.Answers["weakness"] == "benign" ||
			a.Answers["mitigation"] == "adequate" && len(u.Configuration.Mitigations) > 0)
	case "account_enumeration_candidate":
		return u.Enumeration != nil && (a.Answers["response_difference"] == "indistinguishable" || a.Answers["existence_disclosure"] == "does_not_disclose")
	case "recovery_delivery_candidate":
		return u.Recovery != nil && a.Answers["validation_coverage"] == "complete" && a.Answers["secret_quality"] == "adequate" &&
			adequateRecordedSecretBits(u.Recovery.SecretBits) && !(a.Answers["recipient_control"] == "account_bound" && u.Recovery.RecipientOrigin == "request_value")
	case "mass_assignment_candidate":
		return u.MassAssignment != nil && a.Answers["key_restriction"] == "adequate" && slices.ContainsFunc(u.MassAssignment.KeyGuards, func(e evidence) bool { return e.Kind == "key_allow_list" })
	}
	return false
}

func requiredRoles(u scanUse) bool {
	c := u.Completeness
	roles := map[string]bool{}
	for _, role := range c.Required {
		if role == "" || roles[role] || !slices.ContainsFunc(c.Evidence[role], sourceBacked) {
			return false
		}
		roles[role] = true
	}
	if u.Components != nil {
		for _, role := range u.Components.Required {
			if !roles[role] && !slices.ContainsFunc(c.Evidence[role], sourceBacked) {
				return false
			}
			roles[role] = true
		}
	}
	return true
}

func pathProtection(u scanUse) bool {
	a, f := u.Assessment.Answers, u.Path
	if f == nil || len(f.Paths) == 0 || !contractMatches(u, f.Contract) ||
		!roleProof(u, "input_source", "sink_binding", "invoked_callable", "control_flow", "path_operands") ||
		a["path_traversal"] != "protected" || a["protection_coverage"] != "complete" {
		return false
	}
	mode := a["containment_control"]
	for _, p := range f.Paths {
		if p.Protection != "guarded" || p.DecodedAfterGuard || mode == "resolved_boundary" && (!p.RealpathBeforeGuard || !slices.Contains(p.Transforms, "realpath")) {
			return false
		}
		valid := false
		for _, n := range p.Controls {
			if n < 0 || n >= len(f.Guards) {
				continue
			}
			g := f.Guards[n]
			if !oneOf(g.Kind, "allowlist", "prefix_boundary", "relative", "commonpath", "single_component", "component_sanitizer", "framework_root", "library_entry_check") ||
				g.Context == nil || *g.Context < 0 || *g.Context >= len(u.Context) || !sourceBacked(u.Context[*g.Context]) {
				continue
			}
			e := u.Context[*g.Context].Kind
			if !oneOf(strings.TrimPrefix(e, "ssrf_"), "terminating_guard", "enclosing_guard", "guard_test", "branch_precondition", "branch_false_precondition", "branch_true_precondition") &&
				!(g.Kind == "framework_root" && e == "framework_root" || g.Kind == "single_component" && e == "path_component_proof" ||
					g.Kind == "component_sanitizer" && oneOf(e, "path_component_proof", "entry_registration", "path_operand", "call_argument_dependency", "component_sanitizer", "invoked_callable") ||
					g.Kind == "library_entry_check" && oneOf(e, "path_operand", "library_contract")) {
				continue
			}
			valid = valid || mode == "finite_allowlist" && g.Kind == "allowlist" || oneOf(mode, "lexical_boundary", "resolved_boundary") && g.Kind != "allowlist"
		}
		if !valid {
			return false
		}
	}
	return true
}

func documentProtocol(version string) bool {
	return version == "document-operation-v2" || version == "document-operation-v3"
}

func injectionProof(u scanUse) bool {
	a := u.Assessment.Answers
	if u.APIModel == nil || a["injection_protection"] != "protected" {
		return false
	}
	contract, protocol := u.APIModel.ID, u.Assessment.QuestionVersion
	switch {
	case contract == "sql-text-v1" || protocol == "sql-text-operation-v1":
		return u.Kind == "sql_query_candidate" && contract == "sql-text-v1" && protocol == "sql-text-operation-v1" && a["operation"] == "runs_sql" && a["request_control"] == "data_only"
	case contract == "mongodb-document-query-v1" || documentProtocol(protocol):
		// v3 adds scanner observations to the v2 question set. Both are valid saved protocols.
		return u.Kind == "nosql_query_candidate" && contract == "mongodb-document-query-v1" && documentProtocol(protocol) && a["operation"] == "database_query" && a["request_control"] == "data_only"
	case u.Kind == "nosql_query_candidate":
		for _, key := range []string{"all_paths_protected", "guard_coverage", "library_coverage", "path_coverage", "source_coverage"} {
			if a[key] != "yes" {
				return false
			}
		}
	}
	return true
}

func authorizationProof(u scanUse, entry *entryAccess) bool {
	f, a := u.Authorization, u.Assessment.Answers
	if f == nil || !roleProof(u, "subject_selection", "protected_operation", "entry_access", "control_flow") {
		return false
	}
	guard, access := a["guard_adequacy"], a["access_adequacy"]
	if guard == "none" && len(f.Guards) > 0 {
		return false
	}
	if guard == "adequate" {
		found := false
		for _, g := range f.Guards {
			if sourceBacked(g.Evidence) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if access == "adequate" {
		if entry == nil || entry.Authentication == "none" {
			return false
		}
		if guard != "adequate" && (entry.Authentication != "required" || !slices.ContainsFunc(entry.Sources, sourceBacked)) {
			return false
		}
	}
	return guard == "adequate" || access == "adequate" && (guard == "none" || len(f.ResponseFields) > 0)
}

func ssrfProof(u scanUse) bool {
	facts := u.Outbound
	a := u.Assessment.Answers
	return facts != nil && facts.Origin == "request" && contractMatches(u, facts.Contract) &&
		roleProof(u, "input_source", "sink_binding", "invoked_callable", "control_flow", "destination_operand") &&
		!oneOf(a["destination_control"], "", "none") && a["protection_coverage"] == "complete" &&
		oneOf(a["destination_restriction"], "host_allowlist", "scheme_and_host_check") && guardedPaths(u, facts.Paths, "destination_guard", "ssrf_guard")
}

func redirectProof(u scanUse) bool {
	f, a := u.Redirect, u.Assessment.Answers
	if f == nil || !contractMatches(u, f.Contract) || a["protection_coverage"] != "complete" ||
		oneOf(a["destination_control"], "", "none", "fixed_origin") || !guardedPaths(u, f.Paths, "redirect_operand") {
		return false
	}
	switch a["destination_restriction"] {
	case "host_allowlist":
		return true
	case "same_site_relative", "parsed_origin_check":
		for _, fact := range u.Completeness.ModelFacts {
			if fact == "redirect_predicate_bypass" || strings.HasPrefix(fact, "redirect_predicate_bypass:") {
				return false
			}
		}
		return true
	}
	return false
}

func contractMatches(u scanUse, id string) bool {
	return id != "" && u.APIModel != nil && u.APIModel.ID == id
}

func roleProof(u scanUse, roles ...string) bool {
	for _, role := range roles {
		if !slices.ContainsFunc(u.Completeness.Evidence[role], sourceBacked) {
			return false
		}
	}
	return true
}

func guardedPaths(u scanUse, paths []controlPath, roles ...string) bool {
	if len(paths) == 0 {
		return false
	}
	for _, p := range paths {
		if p.Protection != "guarded" || len(p.Controls) == 0 || p.Dependency == nil || *p.Dependency < 0 || *p.Dependency >= len(u.Dependencies) {
			return false
		}
		for _, index := range p.Controls {
			if index < 0 || index >= len(u.Context) || !sourceBacked(u.Context[index]) {
				return false
			}
			kind := u.Context[index].Kind
			if slices.Contains(roles, kind) {
				continue
			}
			if slices.Contains(roles, "key_guard") || !oneOf(strings.TrimPrefix(kind, "ssrf_"), "terminating_guard", "enclosing_guard", "guard_test", "branch_precondition", "branch_false_precondition", "branch_true_precondition") {
				return false
			}
		}
	}
	return true
}

func adequateRecordedSecretBits(raw json.RawMessage) bool {
	if len(raw) == 0 || string(raw) == `"unknown"` {
		return true
	}
	var bits float64
	return json.Unmarshal(raw, &bits) == nil && bits >= 64
}
