package scanplan_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/scanplan"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func TestWorkOfAScanPlan(t *testing.T) {
	plan, planBytes := buildFixturePlan(t)
	plansDir := t.TempDir()
	stepDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.PlanFileName), planBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	specPath := filepath.Join(stepDir, "post-login.md")
	if err := os.WriteFile(specPath, []byte("# POST /login\nSpec text v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	loginID := "entry:.:POST /login"
	var repairFID, reviewFID string
	for _, id := range findingIDsOf(plan, loginID) {
		if strings.HasPrefix(id, "F-") {
			repairFID = id
		} else {
			reviewFID = id
		}
	}

	// Refusal: unknown item.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /unknown", WorkSHA256: "", Step: scanplan.StepSpecification,
		State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/40", Tests: remediationplan.TestsNotRun,
	})

	// Step 1: open spec.
	r1 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: "", Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/post-login.md", State: remediationplan.WorkOpen,
		URL: "https://git.example/shop/pull/41", Tests: remediationplan.TestsNotRun,
	})
	if r1.State != scanplan.StateSpecification {
		t.Fatalf("after spec open: state=%q, want specification", r1.State)
	}

	// Refusals on answers: unknown finding, doubled finding, missing note, invalid by.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r1.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{{Finding: "F-999", Answer: scanplan.AnswerRepair}},
	})
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r1.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{
			{Finding: repairFID, Answer: scanplan.AnswerRepair},
			{Finding: repairFID, Answer: scanplan.AnswerNoRepair, Note: "duplicate"},
		},
	})
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r1.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{{Finding: reviewFID, Answer: scanplan.AnswerNoChange, Note: "   "}},
	})
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r1.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{{Finding: repairFID, Answer: scanplan.AnswerRepair, By: "entry:.:GET /r1"}},
	})

	// Refusal: approve while findings are unanswered and unsettled.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r1.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-04", SpecPath: specPath,
	})

	// Valid answers + open decision.
	r2 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r1.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{
			{Finding: repairFID, Answer: scanplan.AnswerRepair},
			{Finding: reviewFID, Answer: scanplan.AnswerNoChange, Note: "Validated by schema."},
		},
	})
	r3 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r2.WorkSHA256, Step: scanplan.StepDecision,
		Question: "Return 400 on non-string email?", Answer: "", Date: "", For: scanplan.DecisionForItem,
	})

	// Refusals: approve with open decision, open fix without approval.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r3.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-04", SpecPath: specPath,
	})
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r3.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-1", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/42",
		Tests: remediationplan.TestsNotRun, SpecPath: specPath,
	})

	// Planned fix -> answer decision -> approve -> merge spec -> fix open/ready/merged.
	r4 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r3.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-1", State: remediationplan.WorkPlanned, URL: remediationplan.NoAddress, Tests: remediationplan.TestsNotRun,
	})
	r5 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r4.WorkSHA256, Step: scanplan.StepDecision,
		Question: "Return 400 on non-string email?", Answer: "Yes, return 400.", Date: "2027-01-04", For: scanplan.DecisionForItem,
	})
	r6 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r5.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-04", SpecPath: specPath,
	})
	r7 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r6.WorkSHA256, Step: scanplan.StepSpecification,
		State: remediationplan.WorkMerged, URL: "https://git.example/shop/pull/41", Tests: remediationplan.TestsNotRun,
	})
	// Refusal: changing URL of already merged spec.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r7.WorkSHA256, Step: scanplan.StepSpecification,
		State: remediationplan.WorkMerged, URL: "https://git.example/shop/pull/999", Tests: remediationplan.TestsNotRun,
	})
	r8 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r7.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-1", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/42",
		Tests: remediationplan.TestsNotRun, SpecPath: specPath,
	})
	// Refusal: fix-2 merged while fix-1 is open.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r8.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-2", State: remediationplan.WorkMerged, URL: "https://git.example/shop/pull/43",
		Tests: remediationplan.TestsPassed,
	})
	r9 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r8.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-1", State: remediationplan.WorkReady, URL: "https://git.example/shop/pull/42",
		Tests: remediationplan.TestsPassed, SpecPath: specPath,
	})
	r10 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r9.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-1", State: remediationplan.WorkMerged, URL: "https://git.example/shop/pull/42",
		Tests: remediationplan.TestsPassed,
	})
	if r10.State != scanplan.StateMerged {
		t.Fatalf("after fix merged: state=%q, want merged", r10.State)
	}

	// Changing an answer AFTER fix-1 merged succeeds, clears approval, and blocks fix-2 open until re-approved!
	r10b := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r10.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{{Finding: reviewFID, Answer: scanplan.AnswerNoChange, Note: "Updated note after merge."}},
	})
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r10b.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-2", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/44",
		Tests: remediationplan.TestsNotRun, SpecPath: specPath,
	})
	// Re-approve so loginID can settle on looked below.
	r10c := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r10b.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-04", SpecPath: specPath,
	})

	// Test looked rules (missing, nothing missing, cross-item fewer, reopened fewer, foundSince).
	testLookedRules(t, plan, plansDir, stepDir, loginID, repairFID, reviewFID, specPath, r10c.WorkSHA256)
}

func testLookedRules(t *testing.T, plan scanplan.Plan, plansDir, stepDir, loginID, repairFID, reviewFID, specPath, workSHA string) {
	t.Helper()
	// Refusal: looked when no whole scan exists yet.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: workSHA, Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "checked",
	})

	w, _, _, err := scanplan.LoadOptionalWork(plansDir)
	if err != nil {
		t.Fatal(err)
	}
	r1FID := findingIDsOf(plan, "entry:.:GET /r1")[0]
	r2FID := findingIDsOf(plan, "entry:.:GET /r2")[0]
	r3FID := findingIDsOf(plan, "entry:.:GET /r3")[0]

	w.Scans = []scanplan.ScanRecord{
		{
			ReadAt: "2027-01-05T09:00:00Z", Commit: "def5678", FindingsSHA256: strings.Repeat("c", 64), Whole: true,
			Files:  []scanplan.PlanFile{},
			Merged: []scanplan.MergedFix{{Item: loginID, Unit: "fix-1"}},
			Found:  []string{}, Missing: []string{repairFID},
			Fewer:  []scanplan.FewerGroup{{Findings: []string{r1FID, r2FID, r3FID}, Found: 1}},
			Looked: []scanplan.LookRecord{}, New: []scanplan.NewFinding{},
		},
	}
	wb, err := scanplan.MarshalWork(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.WorkFileName), wb, 0o644); err != nil {
		t.Fatal(err)
	}
	sha := scanplan.SHA256(wb)

	// Refusal: looked on an item with nothing missing in the whole scan.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /other", WorkSHA256: sha, Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "nothing missing here",
	})
	// Refusal: doubled finding in still_there.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: sha, Step: scanplan.StepLooked,
		StillThere: []string{repairFID, repairFID}, Note: "doubled",
	})

	// Valid look on loginID -> done.
	r11 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: sha, Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "confirmed parameterized query",
	})
	if r11.State != scanplan.StateDone {
		t.Fatalf("after looked: state=%q, want done", r11.State)
	}

	// Cross-item fewer group [r1, r2, r3] with found=1:
	// r1 gone, r2 gone -> allowed (r3 unlooked = 1 >= 1); r3 gone -> refused (0 < 1); r3 still_there -> allowed!
	r12 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r1", WorkSHA256: r11.WorkSHA256, Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "r1 fixed",
	})
	r13 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r2", WorkSHA256: r12.WorkSHA256, Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "r2 fixed",
	})
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r3", WorkSHA256: r13.WorkSHA256, Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "cannot all be gone",
	})
	r14 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r3", WorkSHA256: r13.WorkSHA256, Step: scanplan.StepLooked,
		StillThere: []string{r3FID}, Note: "r3 still weak",
	})

	// Whole scan 2 reopens the fewer group (found=2 > notGone=1): r1, r2, r3 all need a look again,
	// and set looked naming r1 and r3 as still_there must succeed (no wedge!).
	w, _, _, _ = scanplan.LoadOptionalWork(plansDir)
	w.Scans = append(w.Scans, scanplan.ScanRecord{
		ReadAt: "2027-01-06T09:00:00Z", Commit: "eee9999", FindingsSHA256: strings.Repeat("d", 64), Whole: true,
		Files: []scanplan.PlanFile{}, Merged: []scanplan.MergedFix{},
		Found: []string{}, Missing: []string{},
		Fewer:  []scanplan.FewerGroup{{Findings: []string{r1FID, r2FID, r3FID}, Found: 2}},
		Looked: []scanplan.LookRecord{}, New: []scanplan.NewFinding{},
	})
	wb, _ = scanplan.MarshalWork(w)
	_ = os.WriteFile(filepath.Join(plansDir, scanplan.WorkFileName), wb, 0o644)
	r15 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r1", WorkSHA256: scanplan.SHA256(wb), Step: scanplan.StepLooked,
		StillThere: []string{r1FID}, Note: "reopened r1 still there",
	})
	r16 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r3", WorkSHA256: r15.WorkSHA256, Step: scanplan.StepLooked,
		StillThere: []string{r3FID}, Note: "r3 still there",
	})
	r17 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r2", WorkSHA256: r16.WorkSHA256, Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "r2 stays gone",
	})

	// Deterministic multi-line foundSince refusal: whole scan 3 misses both login findings,
	// limited scan 4 finds both again -> looked with empty still_there returns sorted 2-line refusal!
	w, _, _, _ = scanplan.LoadOptionalWork(plansDir)
	w.Scans = append(w.Scans,
		scanplan.ScanRecord{
			ReadAt: "2027-01-07T09:00:00Z", Commit: "fff1111", FindingsSHA256: strings.Repeat("e", 64), Whole: true,
			Files: []scanplan.PlanFile{}, Merged: []scanplan.MergedFix{},
			Found: []string{repairFID}, Missing: []string{repairFID, reviewFID},
			Fewer: []scanplan.FewerGroup{}, Looked: []scanplan.LookRecord{}, New: []scanplan.NewFinding{},
		},
		scanplan.ScanRecord{
			ReadAt: "2027-01-07T10:00:00Z", Commit: "fff2222", FindingsSHA256: strings.Repeat("f", 64), Whole: false,
			Files: []scanplan.PlanFile{}, Merged: []scanplan.MergedFix{},
			Found: []string{reviewFID, repairFID}, Missing: []string{},
			Fewer: []scanplan.FewerGroup{}, Looked: []scanplan.LookRecord{}, New: []scanplan.NewFinding{},
		},
	)
	wb, _ = scanplan.MarshalWork(w)
	_ = os.WriteFile(filepath.Join(plansDir, scanplan.WorkFileName), wb, 0o644)
	ref := mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: scanplan.SHA256(wb), Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "should fail deterministically",
	})
	if len(ref.Lines) != 2 || !slices.IsSorted(ref.Lines) {
		t.Errorf("foundSince refusal = %v, want 2 sorted lines", ref.Lines)
	}

	// Protection item has no findings so it can be approved without answers.
	protID := "protection:.:missing-authorization"
	rP1 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: protID, WorkSHA256: scanplan.SHA256(wb), Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/prot.md", State: remediationplan.WorkOpen,
		URL: "https://git.example/shop/pull/70", Tests: remediationplan.TestsNotRun,
	})
	mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: protID, WorkSHA256: rP1.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-05", SpecPath: specPath,
	})
	_, _ = r14, r17
}

func TestEntryHasOneRule(t *testing.T) {
	plan, planBytes := buildFixturePlan(t)
	cases := []remediationplan.Request{
		{Unit: "spec", State: remediationplan.WorkNotMade, URL: remediationplan.NoAddress, Tests: remediationplan.TestsNotRun, Note: ""},
		{Unit: "spec", State: remediationplan.WorkOpen, URL: "http://insecure.example/pull/1", Tests: remediationplan.TestsNotRun},
		{Unit: "spec", State: remediationplan.WorkReady, URL: "https://git.example/shop/pull/1", Tests: remediationplan.TestsFailed},
		{Unit: "spec", State: remediationplan.WorkPlanned, URL: "https://git.example/shop/pull/1", Tests: remediationplan.TestsNotRun},
	}
	for _, bad := range cases {
		auditMsg := bad.Problem()
		if auditMsg == "" {
			t.Fatalf("expected Audit to refuse %+v", bad)
		}
		w := scanplan.EmptyWork(planBytes, fixedNow)
		w.Items = []scanplan.WorkItem{{
			Item:     "entry:.:POST /login",
			Spec:     bad,
			Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("a", 64)},
			Fixes:    []remediationplan.Request{}, Answers: []scanplan.FindingAnswer{}, Decisions: []scanplan.Decision{},
		}}
		errs := scanplan.ValidateWork(plan, planBytes, nil, w)
		found := false
		for _, e := range errs {
			if strings.Contains(e, auditMsg) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("scanplan refusal %v did not contain Audit words %q", errs, auditMsg)
		}
	}
}

func TestPlanStaysThroughTheWork(t *testing.T) {
	plan, planBytes := buildFixturePlan(t)
	plansDir := t.TempDir()
	stepDir := t.TempDir()
	planPath := filepath.Join(plansDir, scanplan.PlanFileName)
	if err := os.WriteFile(planPath, planBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	specPath := filepath.Join(stepDir, "spec.md")
	if err := os.WriteFile(specPath, []byte("# Spec\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	itemID := "entry:.:GET /r1"
	fid := findingIDsOf(plan, itemID)[0]

	r1 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: itemID, WorkSHA256: "", Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/r1.md", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/10", Tests: remediationplan.TestsNotRun,
	})
	r2 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: itemID, WorkSHA256: r1.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{{Finding: fid, Answer: scanplan.AnswerRepair}},
	})
	mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: itemID, WorkSHA256: r2.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-04", SpecPath: specPath,
	})

	afterBytes, err := os.ReadFile(planPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(planBytes, afterBytes) {
		t.Fatal("remediation-plan.json bytes changed during work steps")
	}
}

func TestSetIsWholeOrNothing(t *testing.T) {
	_, planBytes := buildFixturePlan(t)
	plansDir := t.TempDir()
	stepDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.PlanFileName), planBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	r1 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r1", WorkSHA256: "", Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/r1.md", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/11", Tests: remediationplan.TestsNotRun,
	})
	beforeBytes, err := os.ReadFile(filepath.Join(plansDir, scanplan.WorkFileName))
	if err != nil {
		t.Fatal(err)
	}
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r1", WorkSHA256: r1.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-1", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/12", Tests: remediationplan.TestsNotRun,
	})
	afterBytes, err := os.ReadFile(filepath.Join(plansDir, scanplan.WorkFileName))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(beforeBytes, afterBytes) {
		t.Fatal("refused set modified remediation-work.json")
	}
}

func TestSetNeedsTheLastState(t *testing.T) {
	_, planBytes := buildFixturePlan(t)
	plansDir := t.TempDir()
	stepDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.PlanFileName), planBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r1", WorkSHA256: "", Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/r1.md", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/60", Tests: remediationplan.TestsNotRun,
	})
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r2", WorkSHA256: "", Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/r2.md", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/61", Tests: remediationplan.TestsNotRun,
	})
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r2", WorkSHA256: strings.Repeat("f", 64), Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/r2.md", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/61", Tests: remediationplan.TestsNotRun,
	})
}

func TestDecodeWorkRejectsNullNestedArrays(t *testing.T) {
	bad := []string{
		`{"schema":"zazzles.scan.plan-work/v1","plan_sha256":"` + strings.Repeat("a", 64) + `","read_at":"2027-01-04T09:00:00Z","items":[{"item":"x","spec_file":"","spec":{"unit":"spec","state":"planned","url":"not created yet","tests":"not_run","note":""},"approved":{"date":"","spec_sha256":""},"fixes":null,"answers":[],"decisions":[]}],"scans":[]}`,
		`{"schema":"zazzles.scan.plan-work/v1","plan_sha256":"` + strings.Repeat("a", 64) + `","read_at":"2027-01-04T09:00:00Z","items":[{"item":"x","spec_file":"","spec":{"unit":"spec","state":"planned","url":"not created yet","tests":"not_run","note":""},"approved":{"date":"","spec_sha256":""},"fixes":[],"answers":[]}],"scans":[]}`,
	}
	for i, raw := range bad {
		if _, err := scanplan.DecodeWork([]byte(raw)); err == nil {
			t.Errorf("case %d: DecodeWork accepted missing/null nested array", i)
		}
	}
}
