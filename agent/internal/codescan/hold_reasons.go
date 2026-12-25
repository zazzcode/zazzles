package codescan

import (
	"fmt"
	"slices"
	"strings"
)

// HoldTrigger names one saved condition that makes the intake hold a claim
// or a coverage row. Every text describes the saved fields it is attached to.
type HoldTrigger struct {
	Trigger  string    `json:"trigger"`
	RowID    *string   `json:"row_id"`
	State    *string   `json:"state"`
	CheckID  *string   `json:"check_id"`
	Failed   []string  `json:"failed"`
	Reasons  []string  `json:"reasons"`
	Kind     *string   `json:"kind"`
	Ref      *Blocker  `json:"ref"`
	Detail   *string   `json:"detail"`
	At       *location `json:"at"`
	Meaning  string    `json:"meaning"`
	ToVerify []string  `json:"to_verify"`
}

const rowUnmeasuredMeaning = "The intake and comparison count a coverage row as measured only when it is complete, records a check ID, " +
	"an entry and an invocation, and has state observed or checked_zero. This row fails: %s."

// The saved-findings row table, quoted cell by cell.
var rowReasonToVerify = map[string]string{
	"check_completion_unrecorded":    "Obtain affirmative completion for the same check and context.",
	"coverage_completion_unrecorded": "Obtain affirmative completion for the same check and context.",
	"selector_unmatched":             "Verify the declaration and inventory, then resolve the intended registration.",
	"entry_excluded":                 "Include the omitted caller in a suitably scoped run.",
	"partial_analysis":               "Java coverage is partial. Check unsupported entry and call forms separately.",
	"syntax_only":                    "Only syntax was recorded. Obtain analyzer coverage separately.",
	"runner_unsupported":             "Obtain coverage for that surface with a separately verified runner.",
	"check_failed":                   "Resolve the failure and repeat the check.",
	"dispatch_unresolved":            "Establish the dispatch binding, exact caller and operation.",
	"operation_unresolved":           "Establish the dispatch binding, exact caller and operation.",
	"component_unrecorded":           "Establish the comparable component or a safe declared check identity.",
	"check_id_redacted":              "Establish the comparable component or a safe declared check identity.",
}

var claimTriggerMeaning = map[string]string{
	"coverage_missing":        "The claim lists no coverage row.",
	"active_blocker":          "The claim has an active blocker: %s.",
	"unclassified_gap":        "The claim lists an unclassified gap: %s.",
	"judged_limit_unresolved": "A judged limit of this claim has no matching resolved gap: %s.",
}

// Recast from the Agent guide's exit section for capture-level holds.
var captureHoldToVerify = map[string]string{
	"pin_mismatch":       "Compare independently retained pins.",
	"unbound_tree":       "Establish the clean immutable source.",
	"inputs_changed":     "Reacquire authorized inputs.",
	"scope_unknown":      "Recover the approved selection.",
	"profile_incomplete": "Obtain a full coverage-profile run.",
	"manifest_missing":   "The bundle has no run manifest; coverage and judgment records are unavailable.",
}

// The saved-findings judgment-reason table, quoted cell by cell.
var judgmentReasonToVerify = map[string]string{
	"judge_disabled":    "Review structural evidence or obtain a separately authorized judged run.",
	"family_filter":     "Include the intended family in the effective judgment policy.",
	"evidence_gate":     "Resolve the recorded missing evidence for the same use.",
	"observation_only":  "Review the observation and determine whether equivalent judgment coverage is available.",
	"request_cap":       "A limited test run left this use unjudged; scan the same entry again without a limit.",
	"request_preflight": "Check request eligibility and configured limits.",
	"assessment_failed": "Resolve the recorded failure before comparing judgment outcomes.",
	"not_reached":       "Check the stop state and establish coverage for the affected use.",
	"judge_stopped":     "Check the stop state and establish coverage for the affected use.",
}

var judgmentMeaning = map[[2]string]string{
	{"skipped", "family_filter"}:     "The run's family selection excluded this use; no request was sent.",
	{"skipped", "evidence_gate"}:     "The scheduler settled this use at its evidence gate; no request was sent.",
	{"skipped", "observation_only"}:  "The use is an observation the scheduler does not send for assessment.",
	{"not_run", "judge_disabled"}:    "Judgment was disabled for this run.",
	{"not_run", "judge_stopped"}:     "The run's judgment stopped before this use.",
	{"not_run", "not_reached"}:       "No request was sent for this use, and the run records no gate, failure or stop for it.",
	{"failed", "assessment_failed"}:  "The assessment for this use is recorded as failed; no completed result was saved.",
	{"skipped", "request_cap"}:       "The use limit was reached before this use (available %d, required %d use slots).",
	{"skipped", "request_preflight"}: "The request for this use failed the %s preflight (available %d, required %d).",
}

const partialJudgmentMeaning = "The assessment completed, but a split group or follow-up of this use or its reuse origin did not complete."

// claimHoldTriggers lists why the intake holds a claim. It is empty exactly
// when the intake records no per-work-ID coverage_incomplete hold.
func claimHoldTriggers(c capture, claim scanClaim, measured map[string]bool) []HoldTrigger {
	triggers := []HoldTrigger{}
	if len(claim.Rows) == 0 {
		triggers = append(triggers, claimTrigger("coverage_missing", "", nil, gap{}))
	}
	rows := slices.Clone(claim.Rows)
	slices.Sort(rows)
	for _, id := range rows {
		if !measured[id] {
			triggers = append(triggers, rowTrigger(c.coverageRow(id)))
		}
	}
	u, f := c.index.uses[claim.UseID], c.index.findings[claim.FindingID]
	for _, set := range []struct {
		trigger string
		refs    []claimRef
	}{{"active_blocker", claim.Blockers}, {"unclassified_gap", claim.Unclassified}} {
		for _, ref := range set.refs {
			g, _ := claimGap(c.report, u, f, ref)
			triggers = append(triggers, claimTrigger(set.trigger, ref.Ledger, &ref.Index, g))
		}
	}
	if u.Completeness == nil || len(u.Completeness.Judged) == 0 {
		return triggers
	}
	resolved := make(map[gap]bool, len(claim.Resolved))
	for _, ref := range claim.Resolved {
		if g, ok := claimGap(c.report, u, f, ref); ok {
			resolved[g] = true
		}
	}
	for n, g := range u.Completeness.Judged {
		if !resolved[g] {
			triggers = append(triggers, claimTrigger("judged_limit_unresolved", "completeness_judged_limits", &n, g))
		}
	}
	return triggers
}

func (c capture) coverageRow(id string) coverageRow {
	if c.manifest != nil && c.manifest.Coverage != nil {
		for _, row := range c.manifest.Coverage.Rows {
			if row.ID == id {
				return row
			}
		}
	}
	return coverageRow{ID: id}
}

func claimTrigger(name, ledger string, index *int, g gap) HoldTrigger {
	t := HoldTrigger{Trigger: name, Failed: []string{}, Reasons: []string{}, ToVerify: []string{}, Meaning: claimTriggerMeaning[name]}
	if index == nil {
		return t
	}
	t.Kind = &g.Kind
	t.Ref = &Blocker{Ledger: ledger, Index: *index, Kind: g.Kind}
	t.Detail = nonempty(g.Detail)
	t.At = spanLocation(g.At, "")
	t.Meaning = fmt.Sprintf(t.Meaning, g.Kind)
	return t
}

// rowTrigger explains a coverage row that measuredCoverageRow rejects.
func rowTrigger(row coverageRow) HoldTrigger {
	t := HoldTrigger{Trigger: "row_unmeasured", RowID: nonempty(row.ID), State: nonempty(row.State), CheckID: row.CheckID,
		Failed: []string{}, Reasons: slices.Sorted(slices.Values(row.Reasons)), ToVerify: []string{}}
	if t.Reasons == nil {
		t.Reasons = []string{}
	}
	for _, test := range []struct {
		failed bool
		value  string
	}{
		{!row.Complete, "not_complete"},
		{row.CheckID == nil, "no_check_id"},
		{row.EntryID == nil, "no_entry_id"},
		{row.InvocationID == nil, "no_invocation_id"},
		{!oneOf(row.State, "observed", "checked_zero"), "state:" + row.State},
	} {
		if test.failed {
			t.Failed = append(t.Failed, test.value)
		}
	}
	for _, reason := range t.Reasons {
		if text, ok := rowReasonToVerify[reason]; ok && !slices.Contains(t.ToVerify, text) {
			t.ToVerify = append(t.ToVerify, text)
		}
	}
	t.Meaning = fmt.Sprintf(rowUnmeasuredMeaning, strings.Join(t.Failed, ", "))
	return t
}

// packetJudgment keeps the --evidence row unchanged and adds whether the use
// was assessed and what its saved outcome records.
type packetJudgment struct {
	intakeJudgment
	Assessed bool    `json:"assessed"`
	Meaning  *string `json:"meaning"`
	ToVerify *string `json:"to_verify"`
}

func judgmentView(row *intakeJudgment) *packetJudgment {
	if row == nil {
		return nil
	}
	v := &packetJudgment{intakeJudgment: *row, Assessed: oneOf(row.Outcome, "completed", "reused")}
	if v.Assessed {
		if !row.ExecutionComplete {
			v.Meaning = nonempty(partialJudgmentMeaning)
		}
		return v
	}
	reason := str(row.Reason)
	if text, ok := judgmentReasonToVerify[reason]; ok {
		v.ToVerify = &text
	}
	text, ok := judgmentMeaning[[2]string{row.Outcome, reason}]
	if !ok {
		return v
	}
	switch reason {
	case "request_cap", "request_preflight":
		g := row.Gate
		if g == nil || g.Available == nil || g.Required == nil || reason == "request_preflight" && g.Basis == nil {
			return v
		}
		if reason == "request_cap" {
			text = fmt.Sprintf(text, *g.Available, *g.Required)
		} else {
			text = fmt.Sprintf(text, *g.Basis, *g.Available, *g.Required)
		}
	}
	v.Meaning = &text
	return v
}
