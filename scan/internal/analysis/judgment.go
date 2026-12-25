package analysis

import (
	"cmp"
	"fmt"
	"slices"
)

// Judgment records scheduler outcomes and actual transport calls separately
// from the model answers in the saved report.
type Judgment struct {
	Provider             *string           `json:"provider"`
	Model                *string           `json:"model"`
	WireVersion          *string           `json:"wire_version"`
	QuestionVersions     []string          `json:"question_versions"`
	Guidelines           []GuidelinesRef   `json:"guidelines"`
	ReusePolicy          string            `json:"reuse_policy"`
	FollowUpBaseRequests int               `json:"follow_up_base_requests"`
	Caps                 JudgmentCaps      `json:"caps"`
	Discovery            JudgmentDiscovery `json:"discovery"`
	Stop                 JudgmentStop      `json:"stop"`
	Uses                 []JudgmentUse     `json:"uses"`
	Attempts             []JudgmentAttempt `json:"attempts"`
	Counts               JudgmentCounts    `json:"counts"`
	Reasons              []string          `json:"reasons"`
}

const (
	JudgmentReusePolicy = "equivalent_completed_requests"
	JudgmentWireVersion = "evidence-v8"
)

// JudgmentWireVersionFor identifies the evidence of a judged run. One use
// with an explicit SQL invocation changes the identity of the whole run.
func JudgmentWireVersionFor(report *AnalysisReport) string {
	for _, use := range report.Uses {
		for _, evidence := range use.Context {
			if evidence.Kind == "sql_invocation" {
				return "evidence-v9"
			}
		}
	}
	return JudgmentWireVersion
}

// JudgedFollowUpPercent is the follow-up share a judged run records: no share
// limits follow-ups, so every record that qualifies gets its one follow-up. A
// judged run that records another share is refused like any other cap that
// contradicts the run. The Agent's reader has the same check.
const JudgedFollowUpPercent = 100

type JudgmentCaps struct {
	UseLimit        int   `json:"use_limit"`
	FollowUpPercent int   `json:"follow_up_percent"`
	Concurrency     int   `json:"concurrency"`
	MaxRetries      int   `json:"max_retries"`
	RequestBytes    int   `json:"request_bytes"`
	RPM             int   `json:"rpm"`
	TPM             int64 `json:"tpm"`
}

type JudgmentDiscovery struct {
	Enabled bool `json:"enabled"`
	Limit   int  `json:"limit"`
}

type JudgmentStop struct {
	State  string  `json:"state"`
	Reason *string `json:"reason"`
}

type JudgmentUse struct {
	UseID                string              `json:"use_id"`
	Outcome              string              `json:"outcome"`
	Reason               *string             `json:"reason"`
	Gate                 *JudgmentGate       `json:"gate"`
	ReusedFrom           *string             `json:"reused_from"`
	InheritedOutcome     *string             `json:"inherited_outcome"`
	RequestSHA256        *string             `json:"request_sha256"`
	PrimaryRequestSHA256 *string             `json:"primary_request_sha256"`
	FollowUp             *JudgmentFollowUp   `json:"follow_up"`
	PrimaryPathGroups    []JudgmentPathGroup `json:"primary_path_groups"`
	OriginRequestSHA256  *string             `json:"origin_request_sha256"`
	QuestionVersion      *string             `json:"question_version"`
	ComponentSHA256      *string             `json:"component_sha256"`
}

type JudgmentFollowUp struct {
	Status        string              `json:"status"`
	RequestSHA256 *string             `json:"request_sha256"`
	PathGroups    []JudgmentPathGroup `json:"path_groups"`
}

type JudgmentGate struct {
	Code      string  `json:"code"`
	Basis     *string `json:"basis"`
	Available *int64  `json:"available"`
	Required  *int64  `json:"required"`
}

type JudgmentPathGroup struct {
	Group         int     `json:"group"`
	RequestSHA256 *string `json:"request_sha256"`
	Status        string  `json:"status"`
}

type JudgmentAttempt struct {
	Group          int     `json:"group"`
	UseID          *string `json:"use_id"`
	Phase          string  `json:"phase"`
	RequestIndex   int     `json:"request_index"`
	AttemptIndex   int     `json:"attempt_index"`
	RequestSHA256  string  `json:"request_sha256"`
	RequestedModel *string `json:"requested_model"`
}

type JudgmentCounts struct {
	Completed          int `json:"completed"`
	Reused             int `json:"reused"`
	Skipped            int `json:"skipped"`
	Failed             int `json:"failed"`
	NotRun             int `json:"not_run"`
	AttemptedUses      int `json:"attempted_uses"`
	TransportAttempts  int `json:"transport_attempts"`
	Retries            int `json:"retries"`
	AssessmentAttempts int `json:"assessment_attempts"`
	SplitAttempts      int `json:"split_attempts"`
	FollowUpAttempts   int `json:"follow_up_attempts"`
	DiscoveryAttempts  int `json:"discovery_attempts"`
	AssessmentRequests int `json:"assessment_requests"`
	SplitRequests      int `json:"split_requests"`
	FollowUpRequests   int `json:"follow_up_requests"`
	DiscoveryRequests  int `json:"discovery_requests"`
}

func CompareJudgmentAttempts(a, b JudgmentAttempt) int {
	for _, order := range [...]int{cmp.Compare(a.Group, b.Group), cmp.Compare(inputString(a.UseID), inputString(b.UseID)),
		cmp.Compare(a.Phase, b.Phase), cmp.Compare(a.RequestIndex, b.RequestIndex), cmp.Compare(a.AttemptIndex, b.AttemptIndex)} {
		if order != 0 {
			return order
		}
	}
	return 0
}

func JudgmentQuestionVersions(report *AnalysisReport) []string {
	out := []string{}
	for _, u := range report.Uses {
		if q := u.Assessment.QuestionVersion; q != "" {
			out = append(out, q)
		}
	}
	for _, p := range report.Discovery {
		if p.Protocol != "" {
			out = append(out, p.Protocol)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func CountJudgment(uses []JudgmentUse, attempts []JudgmentAttempt) JudgmentCounts {
	count := JudgmentCounts{TransportAttempts: len(attempts)}
	for _, u := range uses {
		switch u.Outcome {
		case "completed":
			count.Completed++
		case "reused":
			count.Reused++
		case "skipped":
			count.Skipped++
		case "failed":
			count.Failed++
		case "not_run":
			count.NotRun++
		}
	}
	attempted := map[string]bool{}
	for _, a := range attempts {
		if a.UseID != nil {
			attempted[*a.UseID] = true
		}
		request := 0
		if a.AttemptIndex == 0 {
			request = 1
		} else {
			count.Retries++
		}
		switch a.Phase {
		case "assessment":
			count.AssessmentAttempts++
			count.AssessmentRequests += request
		case "split":
			count.SplitAttempts++
			count.SplitRequests += request
		case "follow_up":
			count.FollowUpAttempts++
			count.FollowUpRequests += request
		case "discovery":
			count.DiscoveryAttempts++
			count.DiscoveryRequests += request
		}
	}
	count.AttemptedUses = len(attempted)
	return count
}

// ValidateJudgment reconciles the projection with the saved evidence and
// rejects invented terminal rows, reuse origins and transport counts.
func ValidateJudgment(j *Judgment, report *AnalysisReport, familyForKind func(string) string) error {
	if j == nil || report == nil || j.Uses == nil || j.Attempts == nil || j.Reasons == nil ||
		j.Guidelines == nil || j.QuestionVersions == nil || j.ReusePolicy != JudgmentReusePolicy {
		return fmt.Errorf("judgment: expected a complete accounting object")
	}
	if err := validateJudgmentConfiguration(j, report); err != nil {
		return err
	}
	byUse := make(map[string]CandidateUse, len(report.Uses))
	for _, u := range report.Uses {
		byUse[u.ID] = u
	}
	if len(j.Uses) != len(byUse) {
		return fmt.Errorf("judgment.uses: terminal rows must cover every saved use")
	}
	rows := make(map[string]JudgmentUse, len(j.Uses))
	followUps := 0
	for i, row := range j.Uses {
		if _, ok := byUse[row.UseID]; !ok || i > 0 && j.Uses[i-1].UseID >= row.UseID {
			return fmt.Errorf("judgment.uses[%d]: unknown or unordered use", i)
		}
		rows[row.UseID] = row
		if row.FollowUp != nil {
			followUps++
		}
	}
	if followUps > j.FollowUpBaseRequests {
		return fmt.Errorf("judgment.uses: follow-up jobs outnumber the assessment requests")
	}
	attempted, err := validateJudgmentAttempts(j, byUse, report.Discovery)
	if err != nil {
		return err
	}
	only := judgmentFamilySet(report.OnlyFamilies)
	skipped := judgmentFamilySet(report.SkippedFamilies)
	primarySlots := 0
	for i, row := range j.Uses {
		u := byUse[row.UseID]
		family := familyForKind(u.Kind)
		excluded := skipped[family] || len(only) > 0 && !only[family]
		if err := validateJudgmentUse(j, row, u, byUse, rows, excluded, attempted[row.UseID]); err != nil {
			return fmt.Errorf("judgment.uses[%d]: %w", i, err)
		}
		if !excluded && row.Outcome != "skipped" && row.Outcome != "reused" {
			// Some requests consume a scheduler slot without reaching transport.
			primarySlots += judgmentPrimarySlots(row)
		}
	}
	count := CountJudgment(j.Uses, j.Attempts)
	if j.Counts != count || count.AssessmentRequests+count.SplitRequests > j.FollowUpBaseRequests || j.FollowUpBaseRequests > primarySlots ||
		count.DiscoveryRequests > j.Discovery.Limit || !j.Discovery.Enabled && count.DiscoveryAttempts != 0 {
		return fmt.Errorf("judgment.counts: totals contradict the ledger or configured caps")
	}
	return nil
}

func validateJudgmentConfiguration(j *Judgment, report *AnalysisReport) error {
	caps := j.Caps
	if (j.Stop.State == "finished" || j.Stop.State == "stopped") && caps.FollowUpPercent != JudgedFollowUpPercent {
		return fmt.Errorf("judgment.caps: a judged run records follow_up_percent %d", JudgedFollowUpPercent)
	}
	if !j.Discovery.Enabled && j.Discovery.Limit != 0 {
		return fmt.Errorf("judgment.discovery: disabled discovery has an effective cap")
	}
	if j.FollowUpBaseRequests < 0 || j.FollowUpBaseRequests > caps.UseLimit || caps.UseLimit < 0 || caps.Concurrency < 0 ||
		caps.MaxRetries < 0 || caps.RequestBytes < 0 || caps.RPM < 0 || caps.TPM < 0 || j.Discovery.Limit < 0 {
		return fmt.Errorf("judgment.caps: invalid configured limit")
	}
	switch j.Stop.State {
	case "disabled":
		if j.Stop.Reason != nil || j.Provider != nil || j.Model != nil || j.WireVersion != nil || len(j.Attempts) != 0 ||
			j.Discovery.Enabled || j.FollowUpBaseRequests != 0 || caps != (JudgmentCaps{}) {
			return fmt.Errorf("judgment.stop: disabled recorder has configured or attempted work")
		}
	case "finished", "stopped":
		if inputString(j.WireVersion) != JudgmentWireVersionFor(report) {
			return fmt.Errorf("judgment.wire_version: differs from saved evidence")
		}
		if j.Provider == nil || !slices.Contains([]string{"openai", "gemini", "jev"}, *j.Provider) ||
			j.Model != nil && !SafeInputLabel(*j.Model, 256) {
			return fmt.Errorf("judgment.provider: invalid configured identity")
		}
		if j.Stop.State == "finished" && j.Stop.Reason != nil || j.Stop.State == "stopped" &&
			!slices.Contains([]string{"context_canceled", "provider_account_stopped", "provider_outage", "judge_stopped"}, inputString(j.Stop.Reason)) {
			return fmt.Errorf("judgment.stop: contradictory stop state")
		}
	default:
		return fmt.Errorf("judgment.stop: unsupported state")
	}
	provider := inputString(j.Provider)
	for _, u := range report.Uses {
		if u.Assessment.Provider != "" && u.Assessment.Provider != provider {
			return fmt.Errorf("judgment.provider: differs from saved assessment")
		}
	}
	for _, proposal := range report.Discovery {
		if proposal.Provider != "" && proposal.Provider != provider {
			return fmt.Errorf("judgment.provider: differs from saved discovery")
		}
	}
	if !slices.Equal(j.QuestionVersions, JudgmentQuestionVersions(report)) || len(j.Guidelines) != len(report.AnalysisGuidelines) {
		return fmt.Errorf("judgment: question or guideline provenance differs from the saved report")
	}
	for i, ref := range j.Guidelines {
		saved := report.AnalysisGuidelines[i]
		if ref.ID != saved.ID || ref.Version != saved.Version || !slices.Equal(ref.Languages, saved.Languages) {
			return fmt.Errorf("judgment.guidelines[%d]: differs from the saved report", i)
		}
	}
	if !slices.Equal(j.Reasons, JudgmentReasons(j)) {
		return fmt.Errorf("judgment.reasons: absent metadata must retain its exact limiting reasons")
	}
	return nil
}

// JudgmentReasons identifies metadata not available to this projection.
func JudgmentReasons(j *Judgment) []string {
	reasons := []string{"guidelines_digest_unrecorded"}
	if j.Stop.State == "disabled" {
		reasons = append(reasons, "judge_disabled")
	} else if j.Model == nil {
		reasons = append(reasons, "model_unrecorded")
	}
	for _, test := range []struct {
		reason  string
		missing func(JudgmentUse) bool
	}{
		{"question_version_unrecorded", func(u JudgmentUse) bool { return u.QuestionVersion == nil }},
		{"request_digest_unrecorded", func(u JudgmentUse) bool { return u.RequestSHA256 == nil }},
		{"component_digest_unrecorded", func(u JudgmentUse) bool { return u.ComponentSHA256 == nil }},
	} {
		if slices.ContainsFunc(j.Uses, test.missing) {
			reasons = append(reasons, test.reason)
		}
	}
	slices.Sort(reasons)
	return reasons
}

func validateJudgmentUse(j *Judgment, row JudgmentUse, u CandidateUse, uses map[string]CandidateUse, rows map[string]JudgmentUse, familyExcluded, attempted bool) error {
	a := u.Assessment
	componentDigest := ""
	if u.Components != nil {
		componentDigest = u.Components.Digest
	}
	if inputString(row.RequestSHA256) != a.RequestDigest || inputString(row.QuestionVersion) != a.QuestionVersion ||
		inputString(row.ComponentSHA256) != componentDigest || inputString(row.ReusedFrom) != a.DeduplicatedFrom {
		return fmt.Errorf("recorded assessment provenance differs from the saved use")
	}
	for _, digest := range []*string{row.RequestSHA256, row.OriginRequestSHA256, row.ComponentSHA256, row.PrimaryRequestSHA256} {
		if digest != nil && !validSavedDigest(*digest) {
			return fmt.Errorf("invalid recorded digest")
		}
	}
	reason := inputString(row.Reason)
	if j.Stop.State == "disabled" && row.Outcome != "not_run" {
		return fmt.Errorf("disabled judge has a terminal decision")
	}
	if row.Outcome != "skipped" && row.Gate != nil {
		return fmt.Errorf("non-skipped use claims a skip gate")
	}
	if j.Stop.State != "disabled" && familyExcluded && (row.Outcome != "skipped" || reason != "family_filter") {
		return fmt.Errorf("excluded family contradicts terminal gate")
	}
	if row.Outcome != "reused" && (row.InheritedOutcome != nil || row.OriginRequestSHA256 != nil || row.ReusedFrom != nil) {
		return fmt.Errorf("non-reused use claims an origin")
	}
	switch row.Outcome {
	case "completed":
		if a.Status == "completed" && row.Reason == nil && attempted {
			return nil
		}
	case "reused":
		origin, found := uses[a.DeduplicatedFrom]
		primary := rows[a.DeduplicatedFrom].PrimaryRequestSHA256
		if found && origin.ID != u.ID && origin.Kind == u.Kind && origin.Assessment.Status == "completed" &&
			origin.Assessment.DeduplicatedFrom == "" && rows[origin.ID].Outcome == "completed" &&
			a.Status == "completed" && a.Provider != "" && a.Provider == origin.Assessment.Provider &&
			a.Model != "" && a.Model == origin.Assessment.Model && a.QuestionVersion != "" && a.QuestionVersion == origin.Assessment.QuestionVersion &&
			row.Reason == nil && !attempted && inputString(row.InheritedOutcome) == "completed" &&
			row.OriginRequestSHA256 != nil && inputString(row.OriginRequestSHA256) == inputString(primary) {
			return nil
		}
	case "skipped":
		if (a.Status == "not_run" || a.Status == "") && !attempted &&
			judgmentGateMatches(row.Gate, reason, j.Caps, familyExcluded) {
			return nil
		}
	case "failed":
		if (a.Status == "failed" || attempted && a.Status == "not_run") && reason == "assessment_failed" {
			return nil
		}
	case "not_run":
		if (a.Status == "not_run" || a.Status == "") && !attempted &&
			slices.Contains([]string{"judge_disabled", "not_reached", "judge_stopped"}, reason) &&
			(reason == "judge_disabled") == (j.Stop.State == "disabled") &&
			(reason == "judge_stopped") == (j.Stop.State == "stopped") {
			return nil
		}
	}
	return fmt.Errorf("terminal outcome contradicts the recorded assessment")
}

func judgmentFamilySet(families []string) map[string]bool {
	set := make(map[string]bool)
	for _, family := range families {
		set[family] = true
	}
	return set
}

func judgmentGateMatches(gate *JudgmentGate, reason string, caps JudgmentCaps, familyExcluded bool) bool {
	if gate == nil || gate.Code != reason || familyExcluded != (reason == "family_filter") {
		return false
	}
	switch reason {
	case "family_filter", "observation_only", "evidence_gate":
		return gate.Basis == nil && gate.Available == nil && gate.Required == nil
	case "request_cap", "request_preflight":
		if gate.Available == nil || gate.Required == nil || *gate.Available < 0 || *gate.Required <= *gate.Available {
			return false
		}
		switch inputString(gate.Basis) {
		case "use_slots":
			return reason == "request_cap" && *gate.Available <= int64(caps.UseLimit)
		case "request_bytes":
			return reason == "request_preflight" && *gate.Available == int64(caps.RequestBytes)
		case "tpm":
			return reason == "request_preflight" && *gate.Available > 0 && *gate.Available == caps.TPM
		}
	}
	return false
}
