package analysis

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

type savedIndex struct {
	uses          map[string]int
	findings      map[string]int
	findingsByUse map[string]int
}

// ValidateSaved validates persisted evidence and presentation joins of a
// report of this build. Call ReadSaved for untrusted bytes so the original
// wire shape is checked too. A report of another version gets one
// OtherVersionError, and one of another shared code rule one OtherRuleError,
// before any other check of its records, so every reader gives the same
// message.
func ValidateSaved(r *AnalysisReport) error {
	if r == nil {
		return errors.New("$: no saved report")
	}
	if err := CheckReportVersion(r.Header()); err != nil {
		return err
	}
	if err := CheckSharedCodeRule(r); err != nil {
		return err
	}
	if r.Uses == nil {
		return errors.New("uses: non-null array is required")
	}
	if err := validateSavedCatalog(r.Catalog()); err != nil {
		return err
	}
	index, err := indexSavedFindings(r)
	if err != nil {
		return err
	}
	if err := r.BindUses(); err != nil {
		return errors.New("uses[].invocation_context_id: invalid entry or dispatch association")
	}
	function, formRoutes := map[string]*FunctionEntryMetadata{}, map[string]bool{}
	for _, e := range r.Entries {
		if e.Kind == FunctionEntryKind {
			function[e.ID] = e.Function
		} else if FormRoute(&e) {
			formRoutes[e.ID] = true
		}
	}
	for i, f := range r.Findings {
		if err := index.validateFinding(r, i, f); err != nil {
			return err
		}
		u := r.Uses[index.uses[f.UseID]]
		if err := validateProtectionAnswer(u.Assessment, f); err != nil {
			return fmt.Errorf("uses[%d].assessment.%w", index.uses[f.UseID], err)
		}
		m, checked := function[f.EntryID]
		if formRoutes[f.EntryID] && OriginChecked(u.Assessment) {
			// Such a record carries no uses of its handler (OriginUses), so one that an
			// answer closed is refused.
			m, checked = nil, true
		}
		if checked {
			if err := validateFunctionResult(u, f, m); err != nil {
				return fmt.Errorf("findings[%d].%w", i, err)
			}
		}
	}
	if err := index.validateClaimLinks(r); err != nil {
		return err
	}
	if err := validateSavedEvidence(r, index.uses); err != nil {
		return err
	}
	if err := r.SensitiveFields.Validate(); err != nil {
		return fmt.Errorf("sensitive_fields.%w", err)
	}
	for i, u := range r.Uses {
		if err := sensitivefields.ValidateEntries(u.SensitiveFieldEntries); err != nil {
			return fmt.Errorf("uses[%d].sensitive_field_entries: %w", i, err)
		}
	}
	if err := ValidateSettingScopes(r); err != nil {
		return err
	}
	if err := ValidateFunctions(r); err != nil {
		return err
	}
	if err := validatePackageFolders(r.PackageFolders); err != nil {
		return err
	}
	return validateSavedSharedCode(r)
}

func validatePackageFolders(folders []string) error {
	for i, folder := range folders {
		if !ValidApplicationRoot(folder) {
			return fmt.Errorf("package_folders[%d]: must be a clean relative path or \".\"", i)
		}
		if i > 0 && folders[i-1] >= folder {
			return fmt.Errorf("package_folders[%d]: must be unique and sorted", i)
		}
	}
	return nil
}

func validateSavedCatalog(c EntryCatalog) error {
	index, err := c.index()
	if err != nil {
		return errors.New("entries/registrations/dispatch_bindings/callables/invocation_contexts: catalog IDs must be unique and nonempty")
	}
	for i, e := range c.Entries {
		if err := validateEntryPoint(e, index); err != nil {
			return fmt.Errorf("entries[%d]: invalid source, typed metadata or transport", i)
		}
	}
	for i, r := range c.Registrations {
		if _, ok := index.entries[r.EntryID]; !ok {
			return fmt.Errorf("registrations[%d].entry_id: unknown entry", i)
		}
		if validateEntrySource(r.Origin) != nil || validateEntryEvidence(r.DerivedFrom) != nil {
			return fmt.Errorf("registrations[%d].origin: invalid source provenance", i)
		}
	}
	for i, f := range c.Callables {
		if f.Language == "" || validateEntrySource(f.Definition) != nil {
			return fmt.Errorf("callables[%d].definition: invalid source provenance or missing language", i)
		}
	}
	for i, b := range c.DispatchBindings {
		if err := validateEntryDispatch(b, index); err != nil {
			return fmt.Errorf("dispatch_bindings[%d]: invalid registration, callable, resolution or entry association", i)
		}
	}
	for i, ctx := range c.InvocationContexts {
		if err := validateEntryInvocation(ctx, index); err != nil {
			return fmt.Errorf("invocation_contexts[%d]: invalid dispatch, entry or input association", i)
		}
	}
	return nil
}

func indexSavedFindings(r *AnalysisReport) (savedIndex, error) {
	idx := savedIndex{map[string]int{}, map[string]int{}, map[string]int{}}
	for i, u := range r.Uses {
		if _, ok := idx.uses[u.ID]; u.ID == "" || ok {
			return idx, fmt.Errorf("uses[%d].id: empty or duplicate use ID", i)
		}
		if u.Kind == "" {
			return idx, fmt.Errorf("uses[%d].kind: empty use kind", i)
		}
		idx.uses[u.ID] = i
	}
	if len(r.Findings) != len(r.Uses) {
		return idx, errors.New("findings: expected one finding per use")
	}
	for i, f := range r.Findings {
		if _, ok := idx.findings[f.ID]; f.ID == "" || ok {
			return idx, fmt.Errorf("findings[%d].id: empty or duplicate finding ID", i)
		}
		u, known := idx.uses[f.UseID]
		if _, duplicate := idx.findingsByUse[f.UseID]; !known || duplicate {
			return idx, fmt.Errorf("findings[%d].use_id: unknown or duplicate use reference", i)
		}
		if f.EntryID != r.Uses[u].EntryID {
			return idx, fmt.Errorf("findings[%d].entry_id: does not match associated use", i)
		}
		if f.InvocationContextID != r.Uses[u].InvocationContextID {
			return idx, fmt.Errorf("findings[%d].invocation_context_id: does not match associated use", i)
		}
		idx.findings[f.ID] = i
		idx.findingsByUse[f.UseID] = i
	}
	return idx, nil
}

func (idx savedIndex) validateFinding(r *AnalysisReport, i int, f Finding) error {
	u := r.Uses[idx.uses[f.UseID]]
	if err := validateSavedResult(u, f); err != nil {
		return fmt.Errorf("findings[%d].%w", i, err)
	}
	if err := ValidateStrategy(f.Strategy, u, f.Status); err != nil {
		return fmt.Errorf("findings[%d].%w", i, err)
	}
	if f.GroupedInto != "" {
		member, ok := idx.findings[f.GroupedInto]
		if !ok || member == i || r.Findings[member].GroupedInto != "" || len(f.GroupedUseIDs) != 0 {
			return fmt.Errorf("findings[%d].grouped_into: expected a different direct representative finding", i)
		}
	}
	seen := map[string]bool{}
	for j, id := range f.GroupedUseIDs {
		k, ok := idx.findingsByUse[id]
		if !ok || k == i || seen[id] || r.Findings[k].GroupedInto != f.ID {
			return fmt.Errorf("findings[%d].grouped_use_ids[%d]: invalid reciprocal member use", i, j)
		}
		seen[id] = true
	}
	return nil
}

func (idx savedIndex) validateClaimLinks(r *AnalysisReport) error {
	type directed struct{ from, to int }
	linked := map[directed]bool{}
	related := map[directed]bool{}
	for i, u := range r.Uses {
		if u.Kind != "authorization_candidate" || u.Authorization == nil {
			continue
		}
		if len(u.Authorization.ServerSideRequests) != 0 && !savedClaimEndpoint(u) {
			return fmt.Errorf("uses[%d].authorization.server_side_requests: incompatible authorization use", i)
		}
		for k, id := range u.Authorization.ServerSideRequests {
			j, ok := idx.uses[id]
			if !ok || related[directed{i, j}] || r.Uses[j].Kind != "ssrf_candidate" || r.Uses[j].Outbound == nil {
				return fmt.Errorf("uses[%d].authorization.server_side_requests[%d]: unknown, duplicate or incompatible SSRF use", i, k)
			}
			related[directed{i, j}] = true
			related[directed{j, i}] = true
		}
	}
	folded := map[string]bool{}
	for i, f := range r.Findings {
		u := r.Uses[idx.uses[f.UseID]]
		for _, id := range f.GroupedUseIDs {
			folded[id] = true
		}
		for j, id := range f.LinkedUseIDs {
			k, ok := idx.findingsByUse[id]
			key := directed{i, k}
			if !ok || k == i || linked[key] || !savedClaimsCompatible(u, r.Uses[idx.uses[id]]) {
				return fmt.Errorf("findings[%d].linked_use_ids[%d]: unknown, duplicate or incompatible claim use", i, j)
			}
			linked[key] = true
		}
		seen := map[string]bool{}
		for j, id := range f.RelatedFindings {
			k, ok := idx.findings[id]
			if !ok || k == i || seen[id] || !related[directed{idx.uses[u.ID], idx.uses[r.Findings[k].UseID]}] {
				return fmt.Errorf("findings[%d].related_findings[%d]: unknown, duplicate or incompatible finding", i, j)
			}
			seen[id] = true
		}
	}
	for i, f := range r.Findings {
		if f.GroupedInto != "" && !folded[f.UseID] {
			return fmt.Errorf("findings[%d].grouped_into: missing reverse member use", i)
		}
		for j, id := range f.LinkedUseIDs {
			if !linked[directed{idx.findingsByUse[id], i}] {
				return fmt.Errorf("findings[%d].linked_use_ids[%d]: missing reverse claim use", i, j)
			}
		}
	}
	return nil
}

func savedClaimsCompatible(a, b CandidateUse) bool {
	x, y := a.Sink.Span, b.Sink.Span
	if !savedClaimEndpoint(a) || !savedClaimEndpoint(b) ||
		a.InvocationContextID != b.InvocationContextID || x.File == "" || x.File != y.File || savedClaimFamily(a) == savedClaimFamily(b) {
		return false
	}
	if a.Redirect != nil && a.Redirect.RelatedUse != "" && b.Kind == "xss_candidate" && a.Redirect.RelatedUse != b.ID ||
		b.Redirect != nil && b.Redirect.RelatedUse != "" && a.Kind == "xss_candidate" && b.Redirect.RelatedUse != a.ID {
		return false
	}
	if x.StartByte == y.StartByte && x.EndByte == y.EndByte {
		return true
	}
	nestedTemplate := a.Kind == "template_injection_candidate" && a.Code != nil && b.Kind == "xss_candidate" && b.XSS != nil ||
		b.Kind == "template_injection_candidate" && b.Code != nil && a.Kind == "xss_candidate" && a.XSS != nil
	return nestedTemplate && (x.StartByte <= y.StartByte && y.EndByte <= x.EndByte || y.StartByte <= x.StartByte && x.EndByte <= y.EndByte)
}

// A saved cross-claim edge needs the payload for the claimed operation. Other
// analyzer metadata remains independent from claim identity.
func savedClaimEndpoint(u CandidateUse) bool {
	count := 0
	for _, present := range []bool{u.XSS != nil, u.Command != nil, u.Path != nil, u.Pollution != nil,
		u.Code != nil, u.Redirect != nil, u.Deserialization != nil, u.Upload != nil, u.Outbound != nil,
		u.Exposure != nil, u.MassAssignment != nil, u.Authorization != nil, u.Enumeration != nil,
		u.Recovery != nil, u.PasswordHash != nil, u.Configuration != nil} {
		if present {
			count++
		}
	}
	if u.Completeness != nil && u.Completeness.ClaimKind != "" &&
		u.Completeness.ClaimKind != savedCompletenessClaim(u.Kind) {
		return false
	}
	switch u.Kind {
	case "sql_query_candidate", "nosql_query_candidate", "input_validation_candidate", "log_sink_candidate", "account_creation_candidate":
		return count == 0
	}
	if count != 1 {
		return false
	}
	switch u.Kind {
	case "xss_candidate", "xss_data_candidate":
		return u.XSS != nil
	case "command_execution_candidate":
		return u.Command != nil
	case "path_traversal_candidate":
		return u.Path != nil
	case PollutionKind:
		return u.Pollution != nil
	case "code_execution_candidate", "template_injection_candidate":
		return u.Code != nil
	case "open_redirect_candidate":
		return u.Redirect != nil
	case DeserializationKind:
		return u.Deserialization != nil
	case "file_upload_candidate":
		return u.Upload != nil
	case "outbound_http_candidate", "ssrf_candidate":
		return u.Outbound != nil
	case "info_exposure_candidate":
		return u.Exposure != nil
	case "mass_assignment_candidate":
		return u.MassAssignment != nil
	case "authorization_candidate":
		return u.Authorization != nil
	case AccountEnumerationKind:
		return u.Enumeration != nil
	case RecoveryDeliveryKind:
		return u.Recovery != nil
	case PasswordHashKind:
		return u.PasswordHash != nil
	case ConfigurationKind:
		return u.Configuration != nil
	}
	return false
}

func savedCompletenessClaim(kind string) string {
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
	case PollutionKind:
		return "pollution"
	case "info_exposure_candidate":
		return "exposure"
	default:
		return strings.TrimSuffix(kind, "_candidate")
	}
}

func savedClaimFamily(u CandidateUse) string {
	switch {
	case u.Kind == DeserializationKind:
		return "deserialization"
	case u.Redirect != nil:
		return "redirect"
	case u.Kind == "template_injection_candidate":
		return "template"
	case u.Code != nil:
		return "code"
	case u.Kind == "outbound_http_candidate", u.Kind == "ssrf_candidate":
		return "outbound"
	default:
		return u.Kind
	}
}

// validateProtectionAnswer checks a saved answer of the record's check: it is
// optional, and when present it is the one that scanmeaning.ProtectionAnswer
// gives for the assessment and the outcome of the use's own finding. The wire
// reader refuses null, and an empty string with the same words as a wrong
// answer.
func validateProtectionAnswer(a Assessment, f Finding) error {
	if a.ProtectionAnswer == "" {
		return nil
	}
	if want, _ := scanmeaning.ProtectionAnswer(a.Status, a.Protection, OutcomeOf(f)); a.ProtectionAnswer != want {
		return errors.New("protection_answer: " + protectionAnswerDiffers)
	}
	return nil
}

// protectionAnswerDiffers is the refusal of a saved answer that is not the
// one its assessment gives, an empty one included (the wire reader).
const protectionAnswerDiffers = "differs from the saved assessment; scan the project again"

// SetProtectionAnswers writes the answer of each record's check on its
// assessment, from the final status of the use's own finding. It runs once
// the statuses are final and overwrites, so a second run gives the same
// answers. It is the only writer of Assessment.ProtectionAnswer.
func SetProtectionAnswers(r *AnalysisReport) {
	uses := make(map[string]int, len(r.Uses))
	for i, u := range r.Uses {
		uses[u.ID] = i
	}
	for _, f := range r.Findings {
		if i, ok := uses[f.UseID]; ok {
			a := &r.Uses[i].Assessment
			a.ProtectionAnswer, _ = scanmeaning.ProtectionAnswer(a.Status, a.Protection, OutcomeOf(f))
		}
	}
}

// savedAssessmentStatusValid accepts the words of a raw assessment
// (scanmeaning.AssessmentStatus). They are not the final statuses: an
// assessment never says confirmed_data_exposure.
func savedAssessmentStatusValid(status string) bool { return scanmeaning.AssessmentStatus(status) }

func savedAssessmentStateValid(state string) bool {
	return state == "not_run" || state == "failed" || state == "completed"
}

func validateSavedResult(u CandidateUse, f Finding) error {
	a := u.Assessment
	if !savedAssessmentStateValid(a.Status) {
		return errors.New("assessment_state: unsupported assessment status")
	}
	if a.Status != f.AssessmentState || a.FindingStatus != "" && !savedAssessmentStatusValid(a.FindingStatus) {
		return errors.New("assessment_state: incompatible raw assessment state")
	}
	if _, _, ok := scanmeaning.FinalStatus(f.Status); !ok {
		return errors.New("status: unsupported finding status")
	}
	if !scanmeaning.ValidRecord(f.RecordType, f.Status) {
		return errors.New("record_type: incompatible presented status")
	}
	// The rules are scanmeaning's; the facts are this reader's own proofs.
	// The scanner alone decides which claim is a disclosure: the reader
	// requires what a repair needs.
	basis := scanmeaning.Basis{SavedStatus: a.Status, SavedFindingStatus: a.FindingStatus, Blocked: len(a.BlockingGaps) > 0,
		Practice: savedDeterministicPractice(u), RuledOut: StoredDocumentOnly(u)}
	facts := scanmeaning.ProtectionFacts{Supported: SavedProtectionSupported(u), WouldPresent: savedWouldPresentDeterministicProtection(u),
		Downgraded: savedExplicitProtectionDowngrade(u)}
	if !scanmeaning.ProtectedClaimHolds(f.Status, basis, facts) {
		return errors.New("status: protection needs supported control evidence without unresolved blockers; if an earlier version wrote this report, scan the project again")
	}
	return finalSupportError(scanmeaning.FinalSupport(f.Status, basis))
}

// finalSupportError is the message for an answer of scanmeaning.FinalSupport,
// nil for Supported alone. An answer that this build does not name is
// refused too, with the general message.
func finalSupportError(s scanmeaning.Support) error {
	switch s {
	case scanmeaning.Supported:
		return nil
	case scanmeaning.UnsupportedByAssessment:
		return errors.New("status: presented result is unsupported by its assessment")
	case scanmeaning.NoPracticeBasis:
		return errors.New("status: poor practice requires a recorded practice basis")
	case scanmeaning.NoExposureBasis:
		return errors.New("status: a confirmed data exposure requires a completed confirmation or a recorded practice basis")
	case scanmeaning.NoRuledOutBasis:
		return errors.New("status: not-applicable result has no recorded basis")
	case scanmeaning.ConflictsWithConfirmation:
		return errors.New("status: presented result conflicts with completed confirmation")
	default:
		return errors.New("status: presented result is not supported by its assessment; scan the project again")
	}
}

// A protected raw response can remain evidence even when explicit missing
// inputs caused the writer to withhold a protected presented result.
func savedExplicitProtectionDowngrade(u CandidateUse) bool {
	if len(u.Assessment.BlockingGaps) != 0 {
		return true
	}
	c := u.Completeness
	if c == nil {
		return false
	}
	if len(c.Blockers) != 0 {
		return true
	}
	for _, role := range c.Required {
		if len(c.Evidence[role]) == 0 {
			return true
		}
	}
	return false
}

func savedXSSControls(u CandidateUse) bool {
	if !savedXSSEligible(u) || u.XSS.OutputContext == "" || u.XSS.OutputContext == "mixed" ||
		u.XSS.OutputContext == "unknown" || (u.XSS.Type == "cross_tier" && !u.XSS.OriginResolved) ||
		!savedRenderingProtection(u.XSS.Protection) || slices.ContainsFunc(u.XSS.Paths, func(p XSSPath) bool {
		return !savedRenderingProtection(p.Protection)
	}) {
		return false
	}
	for _, g := range u.Gaps {
		switch g.Kind {
		case "storage_origin_unresolved", "render_protection_unresolved", "xss_context_unresolved",
			"work_limit", "dependency_limit", "transfer_limit", "gap_limit", "template_parse_unresolved":
			return false
		}
	}
	return true
}

func savedRenderingProtection(protection string) bool {
	return protection == "encoded" || protection == "sanitized"
}

func savedHasGap(u CandidateUse, kind string) bool {
	return slices.ContainsFunc(u.Gaps, func(g Gap) bool { return g.Kind == kind })
}

func savedXSSEligible(u CandidateUse) bool {
	return u.Kind == "xss_candidate" && u.XSS != nil && !savedHasGap(u, "render_options_unresolved") &&
		(u.XSS.Type != "stored" || u.XSS.OriginResolved)
}

func savedDeterministicPractice(u CandidateUse) bool {
	switch u.Kind {
	case "sql_query_candidate", "nosql_query_candidate":
		return savedHasGap(u, "query_text_interpolated")
	case "log_sink_candidate":
		return !ConfiguredLog(u) && (savedHasGap(u, "log_protocol_credential") ||
			savedHasGap(u, "log_request_line_credential") && !savedHasGap(u, "log_request_line_conditional"))
	case "xss_candidate":
		return savedXSSEligible(u) && (u.XSS.Protection == "raw" || u.XSS.Protection == "ineffective") &&
			(u.XSS.Type != "cross_tier" || u.XSS.OriginResolved)
	case "file_upload_candidate":
		return u.Upload != nil && u.Upload.ExtensionOrigin == "client" && !u.Upload.ServerTypeControl() &&
			u.Completeness != nil && len(u.Completeness.Blockers) == 0
	}
	return false
}

func savedDeterministicProtection(u CandidateUse) bool {
	c := u.Completeness
	if c != nil && (len(c.Blockers) > 0 || len(c.Judged) > 0 || !savedRequiredControls(c)) {
		return false
	}
	switch u.Kind {
	case "xss_candidate":
		return savedXSSControls(u) && savedProtectionSupported(u)
	case "log_sink_candidate":
		if ConfiguredLog(u) {
			return savedNonContentConfiguration(u.Dependencies, true)
		}
		return savedNonContentLog(u) && slices.ContainsFunc(u.Dependencies, func(d Dependency) bool {
			return savedSourceBacked(d.Source)
		})
	}
	return false
}

func savedNonContentLog(u CandidateUse) bool {
	for _, kind := range []string{"log_request_line_credential", "log_request_line_hint", "log_protocol_credential",
		"log_request_container", "log_sensitive_field_hint", "log_transform_unresolved"} {
		if savedHasGap(u, kind) {
			return false
		}
	}
	return savedHasGap(u, "log_non_content_only")
}

func savedNonContentConfiguration(deps []Dependency, sourceRequired bool) bool {
	nonContent := false
	for _, d := range deps {
		switch d.SinkSlot {
		case ConfiguredNonContent:
			nonContent = nonContent || !sourceRequired || d.Source.Kind == ConfigurationSource && savedSourceBacked(d.Source)
		case ConfiguredContent, ConfiguredURLMetadata, ConfiguredUnknownContent:
			return false
		}
	}
	return nonContent
}

func savedSourceBacked(e Evidence) bool {
	return e.Span.File != "" && validSavedDigest(e.SHA256) && e.Span.StartLine > 0 &&
		e.Span.EndByte > e.Span.StartByte
}

func savedRequiredControls(c *Completeness) bool {
	return savedRoleEvidence(c.Evidence, c.Required, true)
}

func savedProtectionSupported(u CandidateUse) bool {
	c := u.Completeness
	return c != nil && c.ClaimKind != "" && c.ClaimKind == savedCompletenessClaim(u.Kind) &&
		len(c.Required) != 0 && len(c.Blockers) == 0 && len(c.Judged) == 0 && savedRequiredControls(c) &&
		(u.Components == nil || savedEvidenceRoles(u, u.Components.Required...))
}
