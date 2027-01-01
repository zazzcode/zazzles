package scanplan_test

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/scanplan"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func TestHowAFindingIsSettled(t *testing.T) {
	plan, planBytes := buildFixturePlan(t)
	sha := scanplan.SHA256(planBytes)

	hashID := "function:.:lib/hash.ts:hash"
	hashFID := findingIDsOf(plan, hashID)[0]

	loginID := "entry:.:POST /login"
	var loginF, loginR string
	for _, id := range findingIDsOf(plan, loginID) {
		if strings.HasPrefix(id, "F-") {
			loginF = id
		} else {
			loginR = id
		}
	}

	otherID := "entry:.:GET /other"
	otherR := findingIDsOf(plan, otherID)[0]

	protID := "protection:.:missing-authorization"
	r1ID, r2ID := "entry:.:GET /r1", "entry:.:GET /r2"
	r1F, r2F := findingIDsOf(plan, r1ID)[0], findingIDsOf(plan, r2ID)[0]

	phases := &scanplan.Phases{
		Schema: scanplan.PhasesSchema, Application: "shop", PlanSHA256: sha,
		Phases: []scanplan.PhaseGroup{
			{Phase: 1, Items: []string{hashID, protID}},
			{Phase: 2, Items: []string{loginID, otherID, r1ID, r2ID}},
		},
	}

	t.Run("merged fix without scan is not repaired; not_real needs approval+merge; review never settles repair", func(t *testing.T) {
		w := scanplan.EmptyWork(planBytes, fixedNow)
		w.Items = []scanplan.WorkItem{
			{
				Item:     loginID,
				SpecFile: ".zazzles/specs/login.md",
				Spec:     remediationplan.Request{Unit: "spec", State: remediationplan.WorkOpen, URL: "https://git.example/s/pull/1", Tests: remediationplan.TestsNotRun},
				Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("a", 64)},
				Fixes:    []remediationplan.Request{{Unit: "fix-1", State: remediationplan.WorkMerged, URL: "https://git.example/s/pull/2", Tests: remediationplan.TestsPassed}},
				Answers: []scanplan.FindingAnswer{
					{Finding: loginF, Answer: scanplan.AnswerRepair},
					{Finding: loginR, Answer: scanplan.AnswerNoChange, Note: "safe"},
				},
				Decisions: []scanplan.Decision{},
			},
			{
				Item:      r2ID,
				SpecFile:  ".zazzles/specs/r2.md",
				Spec:      remediationplan.Request{Unit: "spec", State: remediationplan.WorkOpen, URL: "https://git.example/s/pull/3", Tests: remediationplan.TestsNotRun},
				Fixes:     []remediationplan.Request{},
				Answers:   []scanplan.FindingAnswer{{Finding: r2F, Answer: scanplan.AnswerNoRepair, Note: "accepted risk"}},
				Decisions: []scanplan.Decision{},
			},
		}
		st := scanplan.ComputeState(plan, phases, w)
		if st.FindingSettlement[loginF] != "" {
			t.Errorf("loginF settled as %q without scan, want empty", st.FindingSettlement[loginF])
		}
		// Spec is still open -> not_real does NOT count yet.
		if st.FindingSettlement[loginR] != "" {
			t.Errorf("loginR settled as %q while spec open, want empty", st.FindingSettlement[loginR])
		}
		// no_repair settles immediately.
		if st.FindingSettlement[r2F] != scanplan.SettledNoRepair {
			t.Errorf("r2F settled as %q, want no_repair", st.FindingSettlement[r2F])
		}

		// Spec is merged WITHOUT approval -> not_real must NOT count yet!
		w.Items[0].Approved = scanplan.Approval{}
		w.Items[0].Spec.State = remediationplan.WorkMerged
		st = scanplan.ComputeState(plan, phases, w)
		if st.FindingSettlement[loginR] != "" {
			t.Errorf("loginR settled as %q without approval, want empty", st.FindingSettlement[loginR])
		}
		// Private spec (not_made) WITHOUT approval -> not_real must NOT count yet!
		w.Items[0].Spec = remediationplan.Request{Unit: "spec", State: remediationplan.WorkNotMade, URL: remediationplan.NoAddress, Tests: remediationplan.TestsNotRun, Note: "private"}
		st = scanplan.ComputeState(plan, phases, w)
		if st.FindingSettlement[loginR] != "" {
			t.Errorf("loginR settled as %q on unapproved private spec, want empty", st.FindingSettlement[loginR])
		}

		// With approval + merged spec -> loginR becomes not_real, while loginF (same weakness type!) stays unsettled.
		w.Items[0].Approved = scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("a", 64)}
		w.Items[0].Spec = remediationplan.Request{Unit: "spec", State: remediationplan.WorkMerged, URL: "https://git.example/s/pull/1", Tests: remediationplan.TestsNotRun}
		st = scanplan.ComputeState(plan, phases, w)
		if st.FindingSettlement[loginR] != scanplan.SettledNotReal {
			t.Errorf("loginR settled as %q after spec approved+merged, want not_real", st.FindingSettlement[loginR])
		}
		if st.FindingSettlement[loginF] != "" {
			t.Errorf("answered review item settled repair finding loginF as %q", st.FindingSettlement[loginF])
		}
	})

	t.Run("covered routes (with and without by), shared clearing, second try, closed later fix, limited scan in between", func(t *testing.T) {
		w := scanplan.EmptyWork(planBytes, fixedNow)
		w.Items = []scanplan.WorkItem{
			// Shared function hash: fix-1 merged+scanned, then fix-2 opened and closed later.
			{
				Item:     hashID,
				SpecFile: ".zazzles/specs/hash.md",
				Spec:     remediationplan.Request{Unit: "spec", State: remediationplan.WorkMerged, URL: "https://git.example/s/pull/10", Tests: remediationplan.TestsNotRun},
				Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("a", 64)},
				Fixes: []remediationplan.Request{
					{Unit: "fix-1", State: remediationplan.WorkMerged, URL: "https://git.example/s/pull/11", Tests: remediationplan.TestsPassed},
					{Unit: "fix-2", State: remediationplan.WorkClosed, URL: "https://git.example/s/pull/12", Tests: remediationplan.TestsNotRun, Note: "dropped"},
				},
				Answers:   []scanplan.FindingAnswer{{Finding: hashFID, Answer: scanplan.AnswerRepair}},
				Decisions: []scanplan.Decision{},
			},
			// Protection item: fix-1 merged+scanned.
			{
				Item:     protID,
				SpecFile: ".zazzles/specs/prot.md",
				Spec:     remediationplan.Request{Unit: "spec", State: remediationplan.WorkMerged, URL: "https://git.example/s/pull/20", Tests: remediationplan.TestsNotRun},
				Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("b", 64)},
				Fixes:    []remediationplan.Request{{Unit: "fix-1", State: remediationplan.WorkMerged, URL: "https://git.example/s/pull/21", Tests: remediationplan.TestsPassed}},
				Answers:  []scanplan.FindingAnswer{}, Decisions: []scanplan.Decision{},
			},
			// Covered route r1 WITH answer by=protID (no fix of its own).
			{
				Item:      r1ID,
				SpecFile:  ".zazzles/specs/r1.md",
				Spec:      remediationplan.Request{Unit: "spec", State: remediationplan.WorkMerged, URL: "https://git.example/s/pull/30", Tests: remediationplan.TestsNotRun},
				Approved:  scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("c", 64)},
				Fixes:     []remediationplan.Request{},
				Answers:   []scanplan.FindingAnswer{{Finding: r1F, Answer: scanplan.AnswerRepair, By: protID}},
				Decisions: []scanplan.Decision{},
			},
			// Covered route r2 WITHOUT any work item/answer (cleared by protID).
			// Route otherID WITHOUT any work item/answer (cleared by hashID).
		}
		// Whole scan s1 misses hashFID, otherR, r1F, r2F; then a limited scan s2 comes in between;
		// looks on s1 settle everything missing!
		w.Scans = []scanplan.ScanRecord{
			{
				ReadAt: "2027-01-05T09:00:00Z", Commit: "c1", FindingsSHA256: strings.Repeat("1", 64), Whole: true,
				Files:  []scanplan.PlanFile{},
				Merged: []scanplan.MergedFix{{Item: hashID, Unit: "fix-1"}, {Item: protID, Unit: "fix-1"}},
				Found:  []string{}, Missing: []string{hashFID, otherR, r1F, r2F}, Fewer: []scanplan.FewerGroup{},
				Looked: []scanplan.LookRecord{
					{Item: hashID, StillThere: []string{}, Note: "gone"},
					{Item: otherID, StillThere: []string{}, Note: "cleared"},
					{Item: r1ID, StillThere: []string{}, Note: "protected"},
					{Item: r2ID, StillThere: []string{}, Note: "cleared"},
				},
				New: []scanplan.NewFinding{},
			},
			{
				ReadAt: "2027-01-06T09:00:00Z", Commit: "c2", FindingsSHA256: strings.Repeat("2", 64), Whole: false,
				Files: []scanplan.PlanFile{}, Merged: []scanplan.MergedFix{},
				Found: []string{loginF}, Missing: []string{}, Fewer: []scanplan.FewerGroup{}, Looked: []scanplan.LookRecord{}, New: []scanplan.NewFinding{},
			},
		}

		st := scanplan.ComputeState(plan, phases, w)
		if st.FindingSettlement[hashFID] != scanplan.SettledRepaired || st.ItemState[hashID] != scanplan.StateDone {
			t.Errorf("hash: settlement=%q state=%q, want repaired/done (closed fix-2 holds nothing open)", st.FindingSettlement[hashFID], st.ItemState[hashID])
		}
		if st.FindingSettlement[otherR] != scanplan.SettledCleared || st.ItemState[otherID] != scanplan.StateDone {
			t.Errorf("other (cleared by hash): settlement=%q state=%q, want cleared/done", st.FindingSettlement[otherR], st.ItemState[otherID])
		}
		if st.FindingSettlement[r1F] != scanplan.SettledRepaired || st.ItemState[r1ID] != scanplan.StateDone {
			t.Errorf("r1 (with by=protID): settlement=%q state=%q, want repaired/done", st.FindingSettlement[r1F], st.ItemState[r1ID])
		}
		if st.FindingSettlement[r2F] != scanplan.SettledCleared || st.ItemState[r2ID] != scanplan.StateDone {
			t.Errorf("r2 (without answer): settlement=%q state=%q, want cleared/done", st.FindingSettlement[r2F], st.ItemState[r2ID])
		}
		if st.ItemState[protID] != scanplan.StateDone {
			t.Errorf("protID state=%q, want done", st.ItemState[protID])
		}

		// A second try fix-2 merged on hash needs a whole scan of its own:
		// hash becomes merged (not done), while hashFID and cleared route otherID stay settled/done!
		w.Items[0].Fixes[1].State = remediationplan.WorkMerged
		w.Items[0].Fixes[1].Tests = remediationplan.TestsPassed
		st2 := scanplan.ComputeState(plan, phases, w)
		if st2.ItemState[hashID] != scanplan.StateMerged {
			t.Errorf("hash with unscanned merged fix-2: state=%q, want merged", st2.ItemState[hashID])
		}
		if st2.FindingSettlement[hashFID] != scanplan.SettledRepaired {
			t.Errorf("second try reopened settled finding hashFID: %q", st2.FindingSettlement[hashFID])
		}
		if st2.ItemState[otherID] != scanplan.StateDone {
			t.Errorf("route cleared by shared code did not stay done during second try: %q", st2.ItemState[otherID])
		}
	})

	t.Run("fewer group with found == notGone needs no look", func(t *testing.T) {
		w := scanplan.EmptyWork(planBytes, fixedNow)
		w.Scans = []scanplan.ScanRecord{
			{
				ReadAt: "2027-01-05T09:00:00Z", Commit: "c1", FindingsSHA256: strings.Repeat("1", 64), Whole: true,
				Files: []scanplan.PlanFile{}, Merged: []scanplan.MergedFix{},
				Found: []string{}, Missing: []string{r1F}, Fewer: []scanplan.FewerGroup{},
				Looked: []scanplan.LookRecord{{Item: r1ID, StillThere: []string{}, Note: "r1 gone"}},
				New:    []scanplan.NewFinding{},
			},
			{
				ReadAt: "2027-01-06T09:00:00Z", Commit: "c2", FindingsSHA256: strings.Repeat("2", 64), Whole: true,
				Files: []scanplan.PlanFile{}, Merged: []scanplan.MergedFix{},
				Found: []string{}, Missing: []string{},
				Fewer:  []scanplan.FewerGroup{{Findings: []string{r1F, r2F}, Found: 1}},
				Looked: []scanplan.LookRecord{}, New: []scanplan.NewFinding{},
			},
		}
		st := scanplan.ComputeState(plan, phases, w)
		if len(st.NeedsLook) != 0 {
			t.Errorf("fewer with found==notGone should need no look, got %v", st.NeedsLook)
		}
	})
}

func TestStateOfAnItem(t *testing.T) {
	plan, planBytes := buildFixturePlan(t)
	sha := scanplan.SHA256(planBytes)
	protID := "protection:.:missing-authorization"
	r1ID, r2ID, r3ID := "entry:.:GET /r1", "entry:.:GET /r2", "entry:.:GET /r3"
	r1F, r2F, r3F := findingIDsOf(plan, r1ID)[0], findingIDsOf(plan, r2ID)[0], findingIDsOf(plan, r3ID)[0]
	otherID := "entry:.:GET /other"
	otherR := findingIDsOf(plan, otherID)[0]
	loginID := "entry:.:POST /login"
	loginFindings := findingIDsOf(plan, loginID)

	phases := &scanplan.Phases{
		Schema: scanplan.PhasesSchema, Application: "shop", PlanSHA256: sha,
		Phases: []scanplan.PhaseGroup{
			{Phase: 1, Items: []string{protID}},
			{Phase: 2, Items: []string{r1ID, r2ID, r3ID, otherID, loginID}},
		},
	}

	w := scanplan.EmptyWork(planBytes, fixedNow)
	// 1. not_started (r3ID has no entry)
	// 2. specification (r2ID has open spec, no approval)
	// 3. approved (otherID: review-only + private spec + planned test fix -> NOT done!)
	// 4. specification_ready (loginID: approved + spec ready with passing test)
	w.Items = []scanplan.WorkItem{
		{
			Item:     r2ID,
			SpecFile: ".zazzles/specs/r2.md",
			Spec:     remediationplan.Request{Unit: "spec", State: remediationplan.WorkOpen, URL: "https://git.example/s/pull/1", Tests: remediationplan.TestsNotRun},
			Fixes:    []remediationplan.Request{}, Answers: []scanplan.FindingAnswer{}, Decisions: []scanplan.Decision{},
		},
		{
			Item:      otherID,
			SpecFile:  "",
			Spec:      remediationplan.Request{Unit: "spec", State: remediationplan.WorkNotMade, URL: remediationplan.NoAddress, Tests: remediationplan.TestsNotRun, Note: "private wiki"},
			Approved:  scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("a", 64)},
			Fixes:     []remediationplan.Request{{Unit: "fix-1", State: remediationplan.WorkPlanned, URL: remediationplan.NoAddress, Tests: remediationplan.TestsNotRun}},
			Answers:   []scanplan.FindingAnswer{{Finding: otherR, Answer: scanplan.AnswerNoChange, Note: "protected"}},
			Decisions: []scanplan.Decision{},
		},
		{
			Item:     loginID,
			SpecFile: ".zazzles/specs/login.md",
			Spec:     remediationplan.Request{Unit: "spec", State: remediationplan.WorkReady, URL: "https://git.example/s/pull/2", Tests: remediationplan.TestsPassed},
			Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("b", 64)},
			Fixes:    []remediationplan.Request{},
			Answers: []scanplan.FindingAnswer{
				{Finding: loginFindings[0], Answer: scanplan.AnswerNoChange, Note: "safe"},
				{Finding: loginFindings[1], Answer: scanplan.AnswerNoChange, Note: "safe"},
			},
			Decisions: []scanplan.Decision{},
		},
		// Covered route r1 without a fix of its own, pointing by=protID.
		{
			Item:      r1ID,
			SpecFile:  ".zazzles/specs/r1.md",
			Spec:      remediationplan.Request{Unit: "spec", State: remediationplan.WorkMerged, URL: "https://git.example/s/pull/3", Tests: remediationplan.TestsNotRun},
			Approved:  scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("c", 64)},
			Fixes:     []remediationplan.Request{},
			Answers:   []scanplan.FindingAnswer{{Finding: r1F, Answer: scanplan.AnswerRepair, By: protID}},
			Decisions: []scanplan.Decision{},
		},
		{
			Item:     protID,
			SpecFile: ".zazzles/specs/prot.md",
			Spec:     remediationplan.Request{Unit: "spec", State: remediationplan.WorkMerged, URL: "https://git.example/s/pull/4", Tests: remediationplan.TestsNotRun},
			Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("d", 64)},
			Fixes:    []remediationplan.Request{{Unit: "fix-1", State: remediationplan.WorkMerged, URL: "https://git.example/s/pull/5", Tests: remediationplan.TestsPassed}},
			Answers:  []scanplan.FindingAnswer{}, Decisions: []scanplan.Decision{},
		},
	}

	st := scanplan.ComputeState(plan, phases, w)
	want := map[string]string{
		r3ID:    scanplan.StateNotStarted,
		r2ID:    scanplan.StateSpecification,
		otherID: scanplan.StateApproved, // private spec + planned test fix -> NOT done!
		loginID: scanplan.StateSpecificationReady,
		r1ID:    scanplan.StateMerged, // covered route before scan of protID!
		protID:  scanplan.StateMerged,
	}
	for id, wantState := range want {
		if got := st.ItemState[id]; got != wantState {
			t.Errorf("initial %s: state=%q, want %q", id, got, wantState)
		}
	}

	// Remove planned test fix on private-spec otherID -> goes straight to done!
	w.Items[1].Fixes = []remediationplan.Request{}
	st = scanplan.ComputeState(plan, phases, w)
	if got := st.ItemState[otherID]; got != scanplan.StateDone {
		t.Errorf("private-spec otherID with no fixes: state=%q, want done", got)
	}

	// Whole scan names protID fix-1 and STILL finds r1F -> r1ID becomes look!
	// Also test limited scan of another route alone + still_there -> look.
	w.Scans = []scanplan.ScanRecord{
		{
			ReadAt: "2027-01-05T09:00:00Z", Commit: "c1", FindingsSHA256: strings.Repeat("1", 64), Whole: true,
			Files: []scanplan.PlanFile{}, Merged: []scanplan.MergedFix{{Item: protID, Unit: "fix-1"}},
			Found: []string{r1F}, Missing: []string{}, Fewer: []scanplan.FewerGroup{}, Looked: []scanplan.LookRecord{}, New: []scanplan.NewFinding{},
		},
		{
			ReadAt: "2027-01-05T10:00:00Z", Commit: "c2", FindingsSHA256: strings.Repeat("2", 64), Whole: false,
			Files: []scanplan.PlanFile{}, Merged: []scanplan.MergedFix{},
			Found: []string{r3F}, Missing: []string{}, Fewer: []scanplan.FewerGroup{}, Looked: []scanplan.LookRecord{}, New: []scanplan.NewFinding{},
		},
	}
	st = scanplan.ComputeState(plan, phases, w)
	if got := st.ItemState[r1ID]; got != scanplan.StateLook {
		t.Errorf("covered route r1ID after whole scan still finding it: state=%q, want look", got)
	}

	// Test fix_open, fix_ready, next_fix, look (via still_there), and left_open.
	w.Items[0].Approved = scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("e", 64)}
	w.Items[0].Spec.State = remediationplan.WorkMerged
	w.Items[0].Answers = []scanplan.FindingAnswer{{Finding: r2F, Answer: scanplan.AnswerRepair}}
	w.Items[0].Fixes = []remediationplan.Request{{Unit: "fix-1", State: remediationplan.WorkOpen, URL: "https://git.example/s/pull/6", Tests: remediationplan.TestsNotRun}}
	if got := scanplan.ComputeState(plan, phases, w).ItemState[r2ID]; got != scanplan.StateFixOpen {
		t.Errorf("r2ID fix_open: got %q", got)
	}
	w.Items[0].Fixes[0].State = remediationplan.WorkReady
	w.Items[0].Fixes[0].Tests = remediationplan.TestsPassed
	if got := scanplan.ComputeState(plan, phases, w).ItemState[r2ID]; got != scanplan.StateFixReady {
		t.Errorf("r2ID fix_ready: got %q", got)
	}
	w.Items[0].Fixes[0].State = remediationplan.WorkMerged
	w.Items[0].Fixes = append(w.Items[0].Fixes, remediationplan.Request{Unit: "fix-2", State: remediationplan.WorkPlanned, URL: remediationplan.NoAddress, Tests: remediationplan.TestsNotRun})
	if got := scanplan.ComputeState(plan, phases, w).ItemState[r2ID]; got != scanplan.StateNextFix {
		t.Errorf("r2ID next_fix: got %q", got)
	}

	// r2ID fix-1 merged + scanned + marked still_there -> look!
	w.Items[0].Fixes = w.Items[0].Fixes[:1]
	w.Scans[0].Merged = append(w.Scans[0].Merged, scanplan.MergedFix{Item: r2ID, Unit: "fix-1"})
	w.Scans[0].Missing = append(w.Scans[0].Missing, r2F)
	w.Scans[0].Looked = append(w.Scans[0].Looked, scanplan.LookRecord{Item: r2ID, StillThere: []string{r2F}, Note: "still weak"})
	if got := scanplan.ComputeState(plan, phases, w).ItemState[r2ID]; got != scanplan.StateLook {
		t.Errorf("r2ID after still_there: got %q, want look", got)
	}

	// left_open state.
	w.Items = append(w.Items, scanplan.WorkItem{
		Item:      r3ID,
		SpecFile:  ".zazzles/specs/r3.md",
		Spec:      remediationplan.Request{Unit: "spec", State: remediationplan.WorkMerged, URL: "https://git.example/s/pull/7", Tests: remediationplan.TestsNotRun},
		Approved:  scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("f", 64)},
		Fixes:     []remediationplan.Request{},
		Answers:   []scanplan.FindingAnswer{{Finding: r3F, Answer: scanplan.AnswerLeftOpen, Note: "waits for v2 auth"}},
		Decisions: []scanplan.Decision{},
	})
	if got := scanplan.ComputeState(plan, phases, w).ItemState[r3ID]; got != scanplan.StateLeftOpen {
		t.Errorf("r3ID left_open: got %q, want left_open", got)
	}
}
