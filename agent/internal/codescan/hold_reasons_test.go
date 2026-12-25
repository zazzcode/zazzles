package codescan

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func measuredRow(id string) coverageRow {
	return coverageRow{ID: id, Complete: true, coverageEvent: coverageEvent{State: "observed", CheckID: new("check-a"),
		EntryID: new("entry-a"), InvocationID: new("invocation-a")}}
}

func triggerCapture(rows []coverageRow, u scanUse, f scanFinding) (capture, map[string]bool) {
	measured := map[string]bool{}
	for _, row := range rows {
		measured[row.ID] = measuredCoverageRow(row)
	}
	c := capture{manifest: &manifest{Coverage: &scanCoverage{Rows: rows}},
		index: reportIndex{uses: map[string]scanUse{u.ID: u}, findings: map[string]scanFinding{f.ID: f}}}
	return c, measured
}

func TestClaimHoldTriggers(t *testing.T) {
	at := span{File: "src/handler.js", StartLine: 3, EndLine: 4, StartByte: 10, EndByte: 40}
	limitA := gap{Kind: "limit_a", Detail: "First judged limit", At: at}
	limitB := gap{Kind: "limit_b"}
	u := scanUse{ID: "use-a", Gaps: []gap{{Kind: "use_gap", Detail: "Saved use gap", At: at}}}
	u.Completeness = &struct {
		ClaimKind  string                `json:"claim_kind"`
		Blockers   []gap                 `json:"blockers"`
		Coverage   []gap                 `json:"coverage"`
		Judged     []gap                 `json:"judged_limits"`
		Resolved   []gap                 `json:"resolved_gaps"`
		Required   []string              `json:"required"`
		Evidence   map[string][]evidence `json:"evidence"`
		ModelFacts []string              `json:"model_facts"`
	}{Judged: []gap{limitA, limitB}, Resolved: []gap{limitA}}
	f := scanFinding{ID: "finding-a", UseID: "use-a", BlockingEvidence: []gap{{Kind: "blocking_kind"}}}
	failing := func(edit func(*coverageRow)) coverageRow {
		row := measuredRow("row:b")
		edit(&row)
		return row
	}
	rowMeaning := func(failed string) string {
		return "The intake and comparison count a coverage row as measured only when it is complete, records a check ID, " +
			"an entry and an invocation, and has state observed or checked_zero. This row fails: " + failed + "."
	}
	for _, tc := range []struct {
		name   string
		rows   []coverageRow
		claim  scanClaim
		want   []string
		failed []string
	}{
		{"coverage_missing", nil, scanClaim{}, []string{"coverage_missing"}, nil},
		{"measured", []coverageRow{measuredRow("row:a")}, scanClaim{Rows: []string{"row:a"}}, nil, nil},
		{"not_complete", []coverageRow{failing(func(r *coverageRow) { r.Complete = false })}, scanClaim{Rows: []string{"row:b"}}, []string{"row_unmeasured"}, []string{"not_complete"}},
		{"no_check_id", []coverageRow{failing(func(r *coverageRow) { r.CheckID = nil })}, scanClaim{Rows: []string{"row:b"}}, []string{"row_unmeasured"}, []string{"no_check_id"}},
		{"no_entry_id", []coverageRow{failing(func(r *coverageRow) { r.EntryID = nil })}, scanClaim{Rows: []string{"row:b"}}, []string{"row_unmeasured"}, []string{"no_entry_id"}},
		{"no_invocation_id", []coverageRow{failing(func(r *coverageRow) { r.InvocationID = nil })}, scanClaim{Rows: []string{"row:b"}}, []string{"row_unmeasured"}, []string{"no_invocation_id"}},
		{"state", []coverageRow{failing(func(r *coverageRow) { r.State = "excluded" })}, scanClaim{Rows: []string{"row:b"}}, []string{"row_unmeasured"}, []string{"state:excluded"}},
		{"all predicates", []coverageRow{{ID: "row:b", coverageEvent: coverageEvent{State: "unknown"}}}, scanClaim{Rows: []string{"row:b"}},
			[]string{"row_unmeasured"}, []string{"not_complete", "no_check_id", "no_entry_id", "no_invocation_id", "state:unknown"}},
		{"row order", []coverageRow{failing(func(r *coverageRow) { r.Complete = false }), {ID: "row:a"}}, scanClaim{Rows: []string{"row:a", "row:b"}},
			[]string{"row_unmeasured", "row_unmeasured"}, []string{"not_complete", "no_check_id", "no_entry_id", "no_invocation_id", "state:", "not_complete"}},
		{"gaps", []coverageRow{measuredRow("row:a")}, scanClaim{Rows: []string{"row:a"},
			Blockers: []claimRef{{"finding_blocking_evidence", 0}}, Unclassified: []claimRef{{"use_gaps", 0}}, Resolved: []claimRef{{"completeness_resolved_gaps", 0}}},
			[]string{"active_blocker", "unclassified_gap", "judged_limit_unresolved"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			use := scanUse{ID: u.ID}
			if tc.name == "gaps" {
				use = u
			}
			claim := tc.claim
			claim.FindingID, claim.UseID = f.ID, u.ID
			c, measured := triggerCapture(tc.rows, use, f)
			got := claimHoldTriggers(c, claim, measured)
			var names, failed []string
			for _, trigger := range got {
				names = append(names, trigger.Trigger)
				failed = append(failed, trigger.Failed...)
				if trigger.Trigger == "row_unmeasured" && trigger.Meaning != rowMeaning(strings.Join(trigger.Failed, ", ")) {
					t.Errorf("row meaning = %q", trigger.Meaning)
				}
			}
			if !slices.Equal(names, tc.want) || !slices.Equal(failed, tc.failed) {
				t.Errorf("triggers %v failed %v, want %v %v", names, failed, tc.want, tc.failed)
			}
			// The intake predicate and the triggers agree.
			held := len(claim.Rows) == 0 || slices.ContainsFunc(claim.Rows, func(id string) bool { return !measured[id] }) ||
				c.claimEvidenceIncomplete(claim, use)
			if held != (len(got) > 0) {
				t.Errorf("intake hold %v disagrees with %d triggers", held, len(got))
			}
			raw, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(raw), `"failed":null`) || strings.Contains(string(raw), `"reasons":null`) || strings.Contains(string(raw), `"to_verify":null`) {
				t.Errorf("empty lists must encode as []: %s", raw)
			}
		})
	}
	t.Run("gap fields", func(t *testing.T) {
		claim := scanClaim{FindingID: f.ID, UseID: u.ID, Rows: []string{"row:a"}, Blockers: []claimRef{{"finding_blocking_evidence", 0}},
			Unclassified: []claimRef{{"use_gaps", 0}}, Resolved: []claimRef{{"completeness_resolved_gaps", 0}}}
		c, measured := triggerCapture([]coverageRow{measuredRow("row:a")}, u, f)
		got := claimHoldTriggers(c, claim, measured)
		loc := &location{Path: at.File, FileID: coordinate(at).FileID, StartLine: 3, EndLine: 4}
		want := []HoldTrigger{
			{Trigger: "active_blocker", Kind: new("blocking_kind"), Ref: &Blocker{"finding_blocking_evidence", 0, "blocking_kind"},
				Meaning: "The claim has an active blocker: blocking_kind.", Failed: []string{}, Reasons: []string{}, ToVerify: []string{}},
			{Trigger: "unclassified_gap", Kind: new("use_gap"), Ref: &Blocker{"use_gaps", 0, "use_gap"}, Detail: new("Saved use gap"), At: loc,
				Meaning: "The claim lists an unclassified gap: use_gap.", Failed: []string{}, Reasons: []string{}, ToVerify: []string{}},
			{Trigger: "judged_limit_unresolved", Kind: new("limit_b"), Ref: &Blocker{"completeness_judged_limits", 1, "limit_b"},
				Meaning: "A judged limit of this claim has no matching resolved gap: limit_b.", Failed: []string{}, Reasons: []string{}, ToVerify: []string{}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("gap triggers:\n%+v\nwant\n%+v", got, want)
		}
		plain, _ := triggerCapture(nil, scanUse{ID: u.ID}, f)
		missing := claimHoldTriggers(plain, scanClaim{FindingID: f.ID, UseID: u.ID}, measured)
		raw, err := json.Marshal(missing)
		if err != nil {
			t.Fatal(err)
		}
		wantJSON := `[{"trigger":"coverage_missing","row_id":null,"state":null,"check_id":null,"failed":[],"reasons":[],"kind":null,` +
			`"ref":null,"detail":null,"at":null,"meaning":"The claim lists no coverage row.","to_verify":[]}]`
		if string(raw) != wantJSON {
			t.Errorf("coverage_missing = %s", raw)
		}
	})
	t.Run("row reasons", func(t *testing.T) {
		row := coverageRow{ID: "row:c", Reasons: []string{"entry_excluded", "coverage_completion_unrecorded", "check_completion_unrecorded", "unlisted_reason"},
			coverageEvent: coverageEvent{State: "excluded"}}
		got := rowTrigger(row)
		if !slices.Equal(got.Reasons, []string{"check_completion_unrecorded", "coverage_completion_unrecorded", "entry_excluded", "unlisted_reason"}) {
			t.Errorf("reasons = %v", got.Reasons)
		}
		want := []string{"Obtain affirmative completion for the same check and context.", "Include the omitted caller in a suitably scoped run."}
		if !slices.Equal(got.ToVerify, want) || *got.RowID != "row:c" || *got.State != "excluded" || got.CheckID != nil {
			t.Errorf("row trigger = %+v", got)
		}
	})
}

// docTable reads a two-column Markdown table whose first column lists
// backticked keys, keyed by each key.
func docTable(t *testing.T, doc, header string) map[string]string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, header)
	if !ok {
		t.Fatalf("missing table %q", header)
	}
	rest, _, _ = strings.Cut(rest, "\n\n")
	cells := map[string]string{}
	for _, line := range strings.Split(rest, "\n")[2:] {
		parts := strings.Split(strings.Trim(line, "|"), "|")
		if len(parts) != 2 {
			t.Fatalf("unexpected table row %q", line)
		}
		for _, key := range strings.Split(parts[0], ",") {
			cells[strings.Trim(strings.TrimSpace(key), "`")] = strings.TrimSpace(parts[1])
		}
	}
	return cells
}

func TestHoldTextsMatchDocs(t *testing.T) {
	findings, err := os.ReadFile("../../../docs/scan/findings-schema.md")
	if err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile("../../../docs/agent/code-scan-evidence.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := docTable(t, string(findings), "| Row reason | What to verify for a comparison |")
	judgments := docTable(t, string(findings), "| Judgment reason | What to verify |")
	if len(rowReasonToVerify) != 11 {
		t.Errorf("row reason table has %d entries, want 11", len(rowReasonToVerify))
	}
	for reason, text := range rowReasonToVerify {
		if rows[reason] != text {
			t.Errorf("row reason %s: %q, document %q", reason, text, rows[reason])
		}
	}
	for reason, text := range judgmentReasonToVerify {
		if judgments[reason] != text {
			t.Errorf("judgment reason %s: %q, document %q", reason, text, judgments[reason])
		}
	}
	for key := range judgmentMeaning {
		if _, ok := judgments[key[1]]; !ok {
			t.Errorf("judgment reason %s is not in the saved-findings table", key[1])
		}
		if _, ok := judgmentReasonToVerify[key[1]]; !ok {
			t.Errorf("judgment reason %s has no to_verify text", key[1])
		}
	}
	for reason := range captureHoldToVerify {
		if !strings.Contains(string(guide), "`"+reason+"`") {
			t.Errorf("capture hold %s is not in the Agent guide", reason)
		}
	}
}
