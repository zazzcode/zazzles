package codescan

import (
	"fmt"
	"slices"
	"strings"
)

type judgmentKey struct {
	use, phase string
	ordinal    int
}
type observedRequest struct {
	sha      string
	required bool
}

// judgedFollowUpPercent is the follow-up share a judged run records: no share
// limits follow-ups, so they never outnumber the assessment requests. A judged
// run that records another share is refused like any other cap that
// contradicts the run, as the scanner's reader does.
const judgedFollowUpPercent = 100

func judgmentWireVersion(r report) string {
	for _, use := range r.Uses {
		for _, evidence := range use.Context {
			if evidence.Kind == "sql_invocation" {
				return "evidence-v9"
			}
		}
	}
	return "evidence-v8"
}

func validateJudgment(j scanJudgment, i reportIndex, r report) error {
	if j.Uses == nil || j.Attempts == nil || j.FollowUpBase == nil || len(j.Uses) != len(i.uses) ||
		j.Guidelines == nil || j.QuestionVersions == nil || j.Reasons == nil || j.ReusePolicy != "equivalent_completed_requests" {
		return referenceError("incomplete judgment ledger")
	}
	if err := validateJudgmentProvenance(j, r); err != nil {
		return err
	}
	keys := []string{"use_limit", "follow_up_percent", "concurrency", "max_retries", "request_bytes", "rpm", "tpm"}
	if len(j.Caps) != len(keys) {
		return referenceError("invalid judgment cap keys")
	}
	if share, ok := j.Caps["follow_up_percent"]; ok && oneOf(j.Stop.State, "finished", "stopped") && share != judgedFollowUpPercent {
		return referenceError(fmt.Sprintf("judgment.caps: a judged run records follow_up_percent %d", judgedFollowUpPercent))
	}
	for _, k := range keys {
		if n, ok := j.Caps[k]; !ok || n < 0 {
			return referenceError("invalid judgment cap")
		}
	}
	base := *j.FollowUpBase
	if base < 0 || base > j.Caps["use_limit"] || j.Discovery.Limit < 0 || !j.Discovery.Enabled && j.Discovery.Limit != 0 {
		return referenceError("invalid effective judgment limit")
	}
	switch j.Stop.State {
	case "disabled":
		if j.Provider != nil || j.Model != nil || j.WireVersion != nil || j.Stop.Reason != nil || len(j.Attempts) > 0 || j.Discovery.Enabled || base != 0 {
			return referenceError("disabled judgment recorded active work")
		}
		for _, n := range j.Caps {
			if n != 0 {
				return referenceError("disabled judgment recorded caps")
			}
		}
	case "finished", "stopped":
		if str(j.WireVersion) != judgmentWireVersion(r) {
			return referenceError("judgment.wire_version: differs from saved evidence")
		}
		if !oneOf(str(j.Provider), "openai", "gemini", "jev") ||
			j.Model != nil && !safeLabel(*j.Model, 256) || j.Stop.State == "finished" && j.Stop.Reason != nil ||
			j.Stop.State == "stopped" && !oneOf(str(j.Stop.Reason), "context_canceled", "provider_account_stopped", "provider_outage", "judge_stopped") {
			return referenceError("invalid configured judgment identity or stop state")
		}
	default:
		return referenceError("unknown judgment stop state")
	}
	counts := map[string]int{}
	uses := map[string]judgmentUse{}
	expected := map[judgmentKey]observedRequest{}
	slots, followCount := 0, 0
	last := ""
	only, skipped := judgmentFamilies(r.Only), judgmentFamilies(r.Skipped)
	for _, row := range j.Uses {
		u := i.uses[row.UseID]
		if u.ID == "" || row.UseID <= last || !oneOf(row.Outcome, "completed", "reused", "failed", "skipped", "not_run") {
			return referenceError("invalid judgment use")
		}
		last = row.UseID
		family := judgmentFamily(u.Kind)
		familyExcluded := skipped[family] || len(only) != 0 && !only[family]
		reason := str(row.Reason)
		if j.Stop.State != "disabled" && familyExcluded && (row.Outcome != "skipped" || reason != "family_filter") {
			return referenceError("excluded family contradicts judgment outcome")
		}
		switch row.Outcome {
		case "reused":
			if u.Assessment.DeduplicatedFrom == "" || str(row.ReusedFrom) != u.Assessment.DeduplicatedFrom || str(row.InheritedOutcome) != "completed" || row.Reason != nil {
				return referenceError("invalid judgment reuse")
			}
		case "skipped":
			if !oneOf(u.Assessment.Status, "", "not_run") || !validJudgmentGate(row.Gate, reason, j.Caps, familyExcluded) {
				return referenceError("invalid skipped judgment")
			}
		case "failed":
			if !oneOf(u.Assessment.Status, "failed", "not_run") || reason != "assessment_failed" {
				return referenceError("invalid failed judgment")
			}
		case "not_run":
			if !oneOf(u.Assessment.Status, "", "not_run") || !oneOf(reason, "judge_disabled", "judge_stopped", "not_reached") ||
				(reason == "judge_disabled") != (j.Stop.State == "disabled") ||
				(reason == "judge_stopped") != (j.Stop.State == "stopped") {
				return referenceError("invalid not-run judgment")
			}
		case "completed":
			if u.Assessment.Status != "completed" || row.Reason != nil {
				return referenceError("invalid completed judgment")
			}
		}
		a := u.Assessment
		if row.Outcome != "reused" && (row.ReusedFrom != nil || row.InheritedOutcome != nil || row.OriginDigest != nil) ||
			row.Outcome != "skipped" && row.Gate != nil || j.Stop.State == "disabled" && (row.Outcome != "not_run" || str(row.Reason) != "judge_disabled") {
			return referenceError("judgment outcome contradicts provenance")
		}
		if str(row.RequestDigest) != a.RequestDigest || str(row.QuestionVersion) != a.QuestionVersion || str(row.ReusedFrom) != a.DeduplicatedFrom ||
			u.Components == nil && row.ComponentDigest != nil || u.Components != nil && str(row.ComponentDigest) != u.Components.Digest ||
			a.Provider != "" && str(j.Provider) != a.Provider {
			return referenceError("judgment provenance differs from saved assessment")
		}
		for _, d := range []*string{row.RequestDigest, row.PrimaryDigest, row.OriginDigest, row.ComponentDigest} {
			if d != nil && !isHex(*d, 64) {
				return referenceError("invalid judgment digest")
			}
		}
		n, err := judgmentRequests(expected, row, a)
		if err != nil {
			return err
		}
		if !familyExcluded && row.Outcome != "reused" && row.Outcome != "skipped" {
			slots += n
		}
		if row.FollowUp != nil {
			followCount++
		}
		counts[row.Outcome]++
		uses[row.UseID] = row
	}
	if base > slots || followCount > base {
		return referenceError("judgment jobs exceed configured limits")
	}
	for _, row := range j.Uses {
		if row.Outcome != "reused" {
			continue
		}
		sourceID := str(row.ReusedFrom)
		prior, origin, follower := uses[sourceID], i.uses[sourceID], i.uses[row.UseID]
		a, b := follower.Assessment, origin.Assessment
		if prior.Outcome != "completed" || row.OriginDigest == nil || str(prior.PrimaryDigest) != str(row.OriginDigest) ||
			origin.ID == follower.ID || origin.Kind != follower.Kind || b.Status != "completed" || b.DeduplicatedFrom != "" ||
			a.Status != "completed" || a.Provider == "" || a.Provider != b.Provider || a.Model == "" || a.Model != b.Model ||
			a.QuestionVersion == "" || a.QuestionVersion != b.QuestionVersion {
			return referenceError("judgment reuse lacks completed origin transport")
		}
	}
	discovered := 0
	for _, p := range r.Discovery {
		if p.Provider != "" && p.Provider != str(j.Provider) {
			return referenceError("discovery provider differs from judgment")
		}
		if p.Protocol == "" {
			continue
		}
		if p.RequestDigest != "" {
			expected[judgmentKey{phase: "discovery", ordinal: discovered}] = observedRequest{p.RequestDigest, oneOf(p.Status, "completed", "failed")}
		}
		discovered++
	}
	if discovered > j.Discovery.Limit {
		return referenceError("discovery observations exceed effective limit")
	}
	observed := map[judgmentKey]int{}
	attempted := map[string]bool{}
	groups := map[string]int{}
	for _, a := range j.Attempts {
		if str(a.RequestedModel) != str(j.Model) || a.Group < 0 || a.RequestIndex < 0 ||
			a.AttemptIndex < 0 || a.AttemptIndex > j.Caps["max_retries"] || !isHex(a.Digest, 64) {
			return referenceError("invalid judgment attempt")
		}
		k := judgmentKey{str(a.UseID), a.Phase, a.RequestIndex}
		if a.Phase == "discovery" {
			if a.UseID != nil || !j.Discovery.Enabled || a.RequestIndex != 0 || a.Group >= j.Discovery.Limit {
				return referenceError("invalid discovery attempt")
			}
			k.ordinal = a.Group
		} else {
			if uses[k.use].UseID == "" {
				return referenceError("judgment attempt has no saved use")
			}
			if group, seen := groups[k.use]; seen && group != a.Group {
				return referenceError("judgment attempt changed scheduled group")
			}
			groups[k.use] = a.Group
			attempted[k.use] = true
		}
		if proof, ok := expected[k]; !ok || proof.sha != a.Digest || observed[k] != a.AttemptIndex {
			return referenceError("judgment transport disagrees with recorded request")
		}
		observed[k]++
		counts[k.phase+"_attempts"]++
		if a.AttemptIndex == 0 {
			counts[k.phase+"_requests"]++
		} else {
			counts["retries"]++
		}
	}
	for key, proof := range expected {
		if proof.required && observed[key] == 0 {
			return referenceError("recorded judgment request has no transport")
		}
	}
	for _, row := range j.Uses {
		didAttempt := attempted[row.UseID]
		if row.Outcome == "completed" && !didAttempt ||
			row.Outcome == "failed" && i.uses[row.UseID].Assessment.Status != "failed" && !didAttempt ||
			oneOf(row.Outcome, "reused", "skipped", "not_run") && didAttempt {
			return referenceError("terminal judgment contradicts transport")
		}
	}
	if base < counts["assessment_requests"]+counts["split_requests"] {
		return referenceError("judgment primary request count disagrees")
	}
	counts["attempted_uses"] = len(attempted)
	counts["transport_attempts"] = len(j.Attempts)
	required := []string{"completed", "reused", "failed", "skipped", "not_run", "attempted_uses", "transport_attempts", "retries", "assessment_attempts", "split_attempts", "follow_up_attempts", "discovery_attempts", "assessment_requests", "split_requests", "follow_up_requests", "discovery_requests"}
	if len(j.Counts) != len(required) {
		return referenceError("judgment count keys are wrong")
	}
	for _, k := range required {
		if n, ok := j.Counts[k]; !ok || n != counts[k] {
			return referenceError("judgment count mismatch")
		}
	}
	return nil
}

// Judgment metadata identifies the saved question and guideline evidence
// and must account for each unavailable identity explicitly.
func validateJudgmentProvenance(j scanJudgment, r report) error {
	questions := make([]string, 0, len(r.Uses)+len(r.Discovery))
	for _, u := range r.Uses {
		if v := u.Assessment.QuestionVersion; v != "" {
			questions = append(questions, v)
		}
	}
	for _, d := range r.Discovery {
		if d.Protocol != "" {
			questions = append(questions, d.Protocol)
		}
	}
	if !slices.Equal(j.QuestionVersions, canonicalSet(questions)) || len(j.Guidelines) != len(r.AnalysisGuidelines) {
		return referenceError("judgment question or guideline provenance differs from saved report")
	}
	for i, guideline := range j.Guidelines {
		saved := r.AnalysisGuidelines[i]
		if guideline.ID != saved.ID || guideline.Version != saved.Version || !slices.Equal(guideline.Languages, saved.Languages) {
			return referenceError("judgment guidelines differ from saved report")
		}
	}
	reasons := []string{"guidelines_digest_unrecorded"}
	switch {
	case j.Stop.State == "disabled":
		reasons = append(reasons, "judge_disabled")
	case j.Model == nil:
		reasons = append(reasons, "model_unrecorded")
	}
	var noQuestion, noRequest, noComponent bool
	for _, row := range j.Uses {
		noQuestion = noQuestion || row.QuestionVersion == nil
		noRequest = noRequest || row.RequestDigest == nil
		noComponent = noComponent || row.ComponentDigest == nil
	}
	for _, claim := range []struct {
		unknown bool
		reason  string
	}{
		{noQuestion, "question_version_unrecorded"},
		{noRequest, "request_digest_unrecorded"},
		{noComponent, "component_digest_unrecorded"},
	} {
		if claim.unknown {
			reasons = append(reasons, claim.reason)
		}
	}
	slices.Sort(reasons)
	if !slices.Equal(j.Reasons, reasons) {
		return referenceError("judgment metadata limits disagree with recorded rows")
	}
	return nil
}

func validJudgmentGate(gate *judgmentGate, reason string, caps map[string]int, familyExcluded bool) bool {
	if gate == nil || gate.Code != reason || familyExcluded != (reason == "family_filter") {
		return false
	}
	if oneOf(reason, "family_filter", "observation_only", "evidence_gate") {
		return gate.Basis == nil && gate.Available == nil && gate.Required == nil
	}
	if gate.Available == nil || gate.Required == nil || *gate.Available < 0 || *gate.Required <= *gate.Available {
		return false
	}
	switch str(gate.Basis) {
	case "use_slots":
		return reason == "request_cap" && *gate.Available <= int64(caps["use_limit"])
	case "request_bytes":
		return reason == "request_preflight" && *gate.Available == int64(caps["request_bytes"])
	case "tpm":
		return reason == "request_preflight" && *gate.Available > 0 && *gate.Available == int64(caps["tpm"])
	default:
		return false
	}
}

func judgmentFamilies(families []string) map[string]bool {
	set := make(map[string]bool, len(families))
	for _, family := range families {
		set[family] = true
	}
	return set
}

// Saved use kinds supply the public family selectors without depending on the
// scanner's private detector registry.
func judgmentFamily(kind string) string {
	switch kind {
	case "code_execution_candidate", "template_injection_candidate":
		return "code"
	case "prototype_write_candidate":
		return "pollution"
	case "open_redirect_candidate":
		return "redirect"
	case "file_upload_candidate":
		return "upload"
	case "log_sink_candidate":
		return "logging"
	case "outbound_http_candidate":
		return "outbound"
	case "xss_candidate", "xss_data_candidate":
		return "xss"
	case "sql_query_candidate":
		return "sql"
	case "nosql_query_candidate":
		return "nosql"
	case "command_execution_candidate":
		return "command"
	case "path_traversal_candidate":
		return "path"
	case "info_exposure_candidate":
		return "exposure"
	case "mass_assignment_candidate":
		return "mass-assignment"
	case "account_enumeration_candidate", "recovery_delivery_candidate", "password_hash_candidate":
		return "account"
	case "input_validation_candidate":
		return "input-validation"
	case "deserialization_candidate", "ssrf_candidate", "authorization_candidate", "configuration_candidate":
		return strings.TrimSuffix(kind, "_candidate")
	default:
		return ""
	}
}

func judgmentRequests(dst map[judgmentKey]observedRequest, u judgmentUse, a assessment) (int, error) {
	if u.PrimaryGroups == nil {
		return 0, referenceError("primary judgment groups are missing")
	}
	sent := a.FollowUp != nil && a.FollowUp.Status == "sent"
	savedFollow := a.FollowUp != nil && (sent || a.FollowUp.Status == "failed" && a.FollowUp.Evidence != nil)
	if savedFollow != (u.FollowUp != nil) {
		return 0, referenceError("follow-up existence contradicts saved result")
	}
	primary := str(u.PrimaryDigest)
	if !sent && (primary != a.RequestDigest || !sameSavedGroups(u.PrimaryGroups, a)) {
		return 0, referenceError("primary judgment differs from saved request")
	}
	if u.FollowUp != nil && (primary == "" || a.Status != "completed" || u.Outcome == "reused") {
		return 0, referenceError("follow-up lacks completed primary")
	}
	var n int
	if len(u.PrimaryGroups) > 0 {
		slots, err := indexJudgmentGroups(dst, u.UseID, "split", u.PrimaryGroups, primary, a.Status == "completed", u.Outcome != "reused")
		if err != nil {
			return 0, err
		}
		n = slots
	} else if primary != "" && u.Outcome != "reused" {
		n = 1
		dst[judgmentKey{u.UseID, "assessment", 0}] = observedRequest{primary, oneOf(a.Status, "completed", "failed")}
	}
	if f := u.FollowUp; f != nil {
		sha := str(f.Digest)
		if f.Groups == nil || !oneOf(f.Status, "completed", "failed", "not_run") || sent != (f.Status == "completed") ||
			f.Digest != nil && !isHex(sha, 64) || sent && (sha != a.RequestDigest || !sameSavedGroups(f.Groups, a)) {
			return 0, referenceError("invalid follow-up judgment proof")
		}
		if len(f.Groups) > 0 {
			if _, err := indexJudgmentGroups(dst, u.UseID, "follow_up", f.Groups, sha, sent, true); err != nil {
				return 0, err
			}
		} else if sha != "" {
			dst[judgmentKey{u.UseID, "follow_up", 0}] = observedRequest{sha, f.Status != "not_run"}
		}
	}
	return n, nil
}

func sameSavedGroups(gs []judgmentPathGroup, a assessment) bool {
	if len(gs) != len(a.PathGroups) {
		return false
	}
	for i, g := range gs {
		p := a.PathGroups[i]
		if g.Group != p.Group || str(g.Digest) != p.RequestDigest || g.Status != p.Status {
			return false
		}
	}
	return true
}

func indexJudgmentGroups(dst map[judgmentKey]observedRequest, use, phase string, groups []judgmentPathGroup, aggregate string, completed, transport bool) (int, error) {
	digests := make([]string, len(groups))
	slots := 0
	sawComplete := false
	for i, g := range groups {
		sha := str(g.Digest)
		if g.Group != i || !oneOf(g.Status, "completed", "failed", "not_run") || g.Digest != nil && !isHex(sha, 64) ||
			g.Status == "completed" && sha == "" {
			return 0, referenceError("invalid judgment group proof")
		}
		sawComplete = sawComplete || g.Status == "completed"
		digests[i] = sha
		if sha != "" {
			slots++
			if transport {
				dst[judgmentKey{use, phase, i}] = observedRequest{sha, g.Status != "not_run"}
			}
		}
	}
	// The aggregate digest covers every group.
	want := digest([]byte("path-groups:" + strings.Join(digests, ",")))
	if completed != sawComplete || aggregate != want {
		return 0, referenceError("judgment group aggregate disagrees")
	}
	return slots, nil
}
