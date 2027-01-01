package scanplan_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/agent/internal/scanplan"
	"github.com/zazzcode/zazzles/internal/remediationplan"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

var fixedNow = time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)

func fixedClock() time.Time { return fixedNow }

func buildFixturePlan(t *testing.T) (scanplan.Plan, []byte) {
	t.Helper()
	src := codescan.PlanSource{
		FindingsSHA256: strings.Repeat("b", 64),
		Commit:         "abc1234",
		PackageFolders: []string{"."},
		Files: []codescan.PlanFile{
			{Path: "lib/hash.ts", SHA256: scanplan.SHA256([]byte("hash-content"))},
			{Path: "routes/login.ts", SHA256: scanplan.SHA256([]byte("login-content"))},
			{Path: "routes/other.ts", SHA256: scanplan.SHA256([]byte("other-content"))},
			{Path: "routes/r1.ts", SHA256: scanplan.SHA256([]byte("r1-content"))},
			{Path: "routes/r2.ts", SHA256: scanplan.SHA256([]byte("r2-content"))},
			{Path: "routes/r3.ts", SHA256: scanplan.SHA256([]byte("r3-content"))},
			// config/app.yaml intentionally has no digest recorded.
		},
		Entries: []codescan.PlanEntry{
			{ID: "e-login", Kind: "http", Name: "POST /login", File: "routes/login.ts", Line: 10},
			{ID: "e-other", Kind: "http", Name: "GET /other", File: "routes/other.ts", Line: 10},
			{ID: "e-r1", Kind: "http", Name: "GET /r1", File: "routes/r1.ts", Line: 10},
			{ID: "e-r2", Kind: "http", Name: "GET /r2", File: "routes/r2.ts", Line: 10},
			{ID: "e-r3", Kind: "http", Name: "GET /r3", File: "routes/r3.ts", Line: 10},
		},
		Homes: []codescan.PlanHome{
			{
				Kind: scanmeaning.HomeSetting, ID: "set-app", SettingKind: string(scanmeaning.SettingApplication),
				Problems: []codescan.PlanProblem{{
					Type: "cors", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "secure-the-setting", File: "config/app.yaml", Line: 3, SinkText: "origin: *",
					ScanIDs: []string{"s-cfg"},
				}},
			},
			{
				Kind: scanmeaning.HomeCard, ID: "card-hash", FunctionID: "fn-hash", FunctionName: "hash", FunctionFile: "lib/hash.ts", FunctionLine: 5,
				Entries: []string{"e-login", "e-other"},
				Problems: []codescan.PlanProblem{{
					Type: "weak-hash", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "store-passwords-with-a-slow-hash", File: "lib/hash.ts", Line: 8, SinkText: "md5(pw)",
					ScanIDs: []string{"s-hash-1", "s-hash-2"},
					Callers: []codescan.PlanCaller{
						{EntryID: "e-login", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"},
						{EntryID: "e-other", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"},
					},
				}},
			},
			{
				Kind: scanmeaning.HomeRoute, ID: "e-login", EntryID: "e-login",
				Problems: []codescan.PlanProblem{
					{
						Type: "nosql-injection", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
						Strategy: "build-structure-in-code", File: "routes/login.ts", Line: 28, SinkText: "db.find(body)",
						ScanIDs: []string{"s-login-1"},
						Callers: []codescan.PlanCaller{{EntryID: "e-login", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
					},
					{
						Type: "nosql-injection", Worst: scanmeaning.OutcomeReview, Status: "needs_review",
						File: "routes/login.ts", Line: 40, SinkText: "db.count(q)",
						ScanIDs: []string{"s-login-r1"},
						Callers: []codescan.PlanCaller{{EntryID: "e-login", Outcome: scanmeaning.OutcomeReview, Status: "needs_review"}},
					},
				},
			},
			{
				Kind: scanmeaning.HomeRoute, ID: "e-other", EntryID: "e-other",
				Problems: []codescan.PlanProblem{{
					Type: "xss", Worst: scanmeaning.OutcomeReview, Status: "needs_review",
					File: "routes/other.ts", Line: 12, SinkText: "res.send(v)",
					ScanIDs: []string{"s-other-r1"},
					Callers: []codescan.PlanCaller{{EntryID: "e-other", Outcome: scanmeaning.OutcomeReview, Status: "needs_review"}},
				}},
			},
			{
				Kind: scanmeaning.HomeRoute, ID: "e-r1", EntryID: "e-r1",
				Problems: []codescan.PlanProblem{{
					Type: "missing-authorization", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "limit-records-to-the-caller", File: "routes/r1.ts", Line: 12, SinkText: "getById(id)",
					ScanIDs: []string{"s-r1"},
					Callers: []codescan.PlanCaller{{EntryID: "e-r1", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
				}},
			},
			{
				Kind: scanmeaning.HomeRoute, ID: "e-r2", EntryID: "e-r2",
				Problems: []codescan.PlanProblem{{
					Type: "missing-authorization", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "limit-records-to-the-caller", File: "routes/r2.ts", Line: 12, SinkText: "getById(id)",
					ScanIDs: []string{"s-r2"},
					Callers: []codescan.PlanCaller{{EntryID: "e-r2", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
				}},
			},
			{
				Kind: scanmeaning.HomeRoute, ID: "e-r3", EntryID: "e-r3",
				Problems: []codescan.PlanProblem{{
					Type: "missing-authorization", Worst: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability",
					Strategy: "limit-records-to-the-caller", File: "routes/r3.ts", Line: 12, SinkText: "getById(id)",
					ScanIDs: []string{"s-r3"},
					Callers: []codescan.PlanCaller{{EntryID: "e-r3", Outcome: scanmeaning.OutcomeConfirmed, Status: "confirmed_vulnerability"}},
				}},
			},
		},
	}
	p, err := scanplan.Build(src, "shop")
	if err != nil {
		t.Fatal(err)
	}
	b, err := scanplan.MarshalPlan(p)
	if err != nil {
		t.Fatal(err)
	}
	return p, b
}

func findingIDsOf(p scanplan.Plan, itemID string) []string {
	for _, it := range p.Items {
		if it.ID == itemID {
			out := make([]string, len(it.Findings))
			for i, f := range it.Findings {
				out[i] = f.ID
			}
			return out
		}
	}
	return nil
}

func writeStepFile(t *testing.T, dir string, req scanplan.StepRequest) string {
	t.Helper()
	b, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "step.json")
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func mustSet(t *testing.T, plansDir, stepDir string, req scanplan.StepRequest) scanplan.SetResult {
	t.Helper()
	res, err := scanplan.Set(scanplan.SetOptions{
		RequestPath: writeStepFile(t, stepDir, req),
		PlansDir:    plansDir,
		Now:         fixedClock,
	})
	if err != nil {
		t.Fatalf("Set(%s %s) failed: %v", req.Item, req.Step, err)
	}
	return res
}

func mustRefuseSet(t *testing.T, plansDir, stepDir string, req scanplan.StepRequest) *scanplan.RefusalError {
	t.Helper()
	_, err := scanplan.Set(scanplan.SetOptions{
		RequestPath: writeStepFile(t, stepDir, req),
		PlansDir:    plansDir,
		Now:         fixedClock,
	})
	if err == nil {
		t.Fatalf("Set(%s %s) succeeded, want RefusalError", req.Item, req.Step)
	}
	var ref *scanplan.RefusalError
	if !errors.As(err, &ref) {
		t.Fatalf("Set(%s %s) error = %T (%v), want *RefusalError", req.Item, req.Step, err, err)
	}
	return ref
}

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
	loginFindings := findingIDsOf(plan, loginID) // [F-..., R-...]
	var repairFID, reviewFID string
	for _, id := range loginFindings {
		if strings.HasPrefix(id, "F-") {
			repairFID = id
		} else {
			reviewFID = id
		}
	}

	// Whole item accepted through every step.
	r1 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: "", Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/post-login.md", State: remediationplan.WorkOpen,
		URL: "https://git.example/shop/pull/41", Tests: remediationplan.TestsNotRun,
	})
	if r1.State != scanplan.StateSpecification {
		t.Fatalf("after spec open: state=%q, want specification", r1.State)
	}

	// Refusal: no_change without note.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r1.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{{Finding: reviewFID, Answer: scanplan.AnswerNoChange, Note: "   "}},
	})
	// Refusal: by naming an item not in stands_on or active protection.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r1.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{{Finding: repairFID, Answer: scanplan.AnswerRepair, By: "entry:.:GET /r1"}},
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

	// Refusal: approve while decision is open.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r3.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-04", SpecPath: specPath,
	})
	// Refusal: open fix without approval.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r3.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-1", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/42",
		Tests: remediationplan.TestsNotRun, SpecPath: specPath,
	})

	// Planned fix is allowed before approval.
	r4 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r3.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-1", State: remediationplan.WorkPlanned, URL: remediationplan.NoAddress, Tests: remediationplan.TestsNotRun,
	})
	// Answer decision, then approve.
	r5 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r4.WorkSHA256, Step: scanplan.StepDecision,
		Question: "Return 400 on non-string email?", Answer: "Yes, return 400.", Date: "2027-01-04", For: scanplan.DecisionForItem,
	})
	r6 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r5.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-04", SpecPath: specPath,
	})
	if r6.State != scanplan.StateApproved {
		t.Fatalf("after approve: state=%q, want approved", r6.State)
	}

	// Merge spec, then open -> ready -> merge fix-1.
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
	if r8.State != scanplan.StateFixOpen {
		t.Fatalf("after fix open: state=%q, want fix_open", r8.State)
	}
	// Refusal: fix-2 cannot merge while fix-1 is open.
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
	if r9.State != scanplan.StateFixReady {
		t.Fatalf("after fix ready: state=%q, want fix_ready", r9.State)
	}
	r10 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r9.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-1", State: remediationplan.WorkMerged, URL: "https://git.example/shop/pull/42",
		Tests: remediationplan.TestsPassed,
	})
	if r10.State != scanplan.StateMerged {
		t.Fatalf("after fix merged: state=%q, want merged", r10.State)
	}

	// Refusal: looked when no whole scan exists yet.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r10.WorkSHA256, Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "checked",
	})

	// Test looked rules including cross-item fewer groups and found-since refusal.
	w, _, ok, err := scanplan.LoadOptionalWork(plansDir)
	if err != nil || !ok {
		t.Fatalf("load work: ok=%v err=%v", ok, err)
	}
	r1FID := findingIDsOf(plan, "entry:.:GET /r1")[0]
	r2FID := findingIDsOf(plan, "entry:.:GET /r2")[0]
	w.Scans = []scanplan.ScanRecord{
		{
			ReadAt:         "2027-01-05T09:00:00Z",
			Commit:         "def5678",
			FindingsSHA256: strings.Repeat("c", 64),
			Whole:          true,
			Files:          []scanplan.PlanFile{},
			Merged:         []scanplan.MergedFix{{Item: loginID, Unit: "fix-1"}},
			Found:          []string{},
			Missing:        []string{repairFID},
			Fewer:          []scanplan.FewerGroup{{Findings: []string{r1FID, r2FID}, Found: 1}},
			Looked:         []scanplan.LookRecord{},
			New:            []scanplan.NewFinding{},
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

	// Look on loginID succeeds and transitions item to done.
	r11 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: sha, Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "confirmed parameterized query",
	})
	if r11.State != scanplan.StateDone {
		t.Fatalf("after looked: state=%q, want done", r11.State)
	}

	// Cross-item fewer group: first item marks gone (allowed, 1 unlooked >= 1);
	// second item marking gone too leaves 0 < 1 and must be refused!
	r12 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r1", WorkSHA256: r11.WorkSHA256, Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "fixed",
	})
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r2", WorkSHA256: r12.WorkSHA256, Step: scanplan.StepLooked,
		StillThere: []string{}, Note: "cannot both be gone",
	})

	// Protection item has no findings so it can be approved without answers.
	protID := "protection:.:missing-authorization"
	rP1 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: protID, WorkSHA256: r12.WorkSHA256, Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/prot.md", State: remediationplan.WorkOpen,
		URL: "https://git.example/shop/pull/70", Tests: remediationplan.TestsNotRun,
	})
	mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: protID, WorkSHA256: rP1.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-05", SpecPath: specPath,
	})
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

	// Refused step must leave remediation-work.json byte-identical.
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

func TestPhasesAreChecked(t *testing.T) {
	plan, planBytes := buildFixturePlan(t)
	goodSHA := scanplan.SHA256(planBytes)

	t.Run("phases of another plan refused", func(t *testing.T) {
		errs := scanplan.CheckPhases(plan, planBytes, scanplan.Phases{
			Schema: scanplan.PhasesSchema, Application: "shop", PlanSHA256: strings.Repeat("0", 64),
			Phases: []scanplan.PhaseGroup{{Phase: 1, Items: []string{"entry:.:GET /r1"}}},
		})
		if len(errs) == 0 {
			t.Fatal("expected refusal for wrong plan_sha256")
		}
	})

	t.Run("unknown item refused", func(t *testing.T) {
		errs := scanplan.CheckPhases(plan, planBytes, scanplan.Phases{
			Schema: scanplan.PhasesSchema, Application: "shop", PlanSHA256: goodSHA,
			Phases: []scanplan.PhaseGroup{{Phase: 1, Items: []string{"entry:.:GET /does-not-exist"}}},
		})
		if len(errs) == 0 {
			t.Fatal("expected refusal for unknown item")
		}
	})

	t.Run("item in two phases refused", func(t *testing.T) {
		errs := scanplan.CheckPhases(plan, planBytes, scanplan.Phases{
			Schema: scanplan.PhasesSchema, Application: "shop", PlanSHA256: goodSHA,
			Phases: []scanplan.PhaseGroup{
				{Phase: 1, Items: []string{"entry:.:GET /r1"}},
				{Phase: 2, Items: []string{"entry:.:GET /r1"}},
			},
		})
		if len(errs) == 0 {
			t.Fatal("expected refusal for item in two phases")
		}
	})
}

func TestChangedSourceIsNamed(t *testing.T) {
	_, planBytes := buildFixturePlan(t)
	plansDir := t.TempDir()
	srcDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.PlanFileName), planBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	writeSource := func(rel, content string) {
		full := filepath.Join(srcDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeSource("lib/hash.ts", "hash-content")
	writeSource("routes/login.ts", "MODIFIED-login-content")
	writeSource("routes/other.ts", "other-content")
	writeSource("routes/r1.ts", "r1-content")
	writeSource("routes/r2.ts", "r2-content")
	writeSource("routes/r3.ts", "r3-content")
	writeSource("config/app.yaml", "origin: *")

	res, err := scanplan.Check(scanplan.CheckOptions{PlansDir: plansDir, SourceDir: srcDir})
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if !slices.Equal(res.ChangedSource, []string{"entry:.:POST /login"}) {
		t.Errorf("ChangedSource = %v, want [entry:.:POST /login]", res.ChangedSource)
	}
	if !slices.Equal(res.NoDigest, []string{"setting:.:application"}) {
		t.Errorf("NoDigest = %v, want [setting:.:application]", res.NoDigest)
	}
}

func TestYesCountsForOneText(t *testing.T) {
	plan, planBytes := buildFixturePlan(t)
	plansDir := t.TempDir()
	srcDir := t.TempDir()
	otherCheckout := t.TempDir()
	stepDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.PlanFileName), planBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	// Put spec in srcDir for login, and in otherCheckout (not in srcDir) for r1.
	loginSpec := filepath.Join(srcDir, ".zazzles", "specs", "post-login.md")
	if err := os.MkdirAll(filepath.Dir(loginSpec), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(loginSpec, []byte("# POST /login v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r1SpecOther := filepath.Join(otherCheckout, "r1.md")
	if err := os.WriteFile(r1SpecOther, []byte("# GET /r1 v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	loginID := "entry:.:POST /login"
	var loginF, loginR string
	for _, id := range findingIDsOf(plan, loginID) {
		if strings.HasPrefix(id, "F-") {
			loginF = id
		} else {
			loginR = id
		}
	}

	// Approve login with v1 spec.
	r := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: "", Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/post-login.md", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/51", Tests: remediationplan.TestsNotRun,
	})
	r = mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{
			{Finding: loginF, Answer: scanplan.AnswerRepair},
			{Finding: loginR, Answer: scanplan.AnswerNoChange, Note: "safe"},
		},
	})
	r = mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-04", SpecPath: loginSpec,
	})

	// Approve r1 using spec in another checkout (not present in srcDir).
	r1ID := "entry:.:GET /r1"
	r = mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: r1ID, WorkSHA256: r.WorkSHA256, Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/r1.md", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/52", Tests: remediationplan.TestsNotRun,
	})
	r = mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: r1ID, WorkSHA256: r.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{{Finding: findingIDsOf(plan, r1ID)[0], Answer: scanplan.AnswerRepair}},
	})
	r = mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: r1ID, WorkSHA256: r.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-04", SpecPath: r1SpecOther,
	})

	// Modify loginSpec after approval -> check --source reports changed_spec for login
	// and not_here for r1 (never changed_spec for r1), and fix cannot become ready!
	if err := os.WriteFile(loginSpec, []byte("# POST /login v2 EDITED\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	chk, err := scanplan.Check(scanplan.CheckOptions{PlansDir: plansDir, SourceDir: srcDir})
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if !slices.Equal(chk.ChangedSpec, []string{loginID}) {
		t.Errorf("ChangedSpec = %v, want [%s]", chk.ChangedSpec, loginID)
	}
	if !slices.Equal(chk.NotHere, []string{r1ID}) {
		t.Errorf("NotHere = %v, want [%s]", chk.NotHere, r1ID)
	}
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: loginID, WorkSHA256: r.WorkSHA256, Step: scanplan.StepFix,
		Unit: "fix-1", State: remediationplan.WorkReady, URL: "https://git.example/shop/pull/53",
		Tests: remediationplan.TestsPassed, SpecPath: loginSpec,
	})

	// Changing an answer after approval clears approval, so spec with test cannot become ready without a new yes.
	r = mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: r1ID, WorkSHA256: r.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{{Finding: findingIDsOf(plan, r1ID)[0], Answer: scanplan.AnswerNoChange, Note: "changed mind"}},
	})
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: r1ID, WorkSHA256: r.WorkSHA256, Step: scanplan.StepSpecification,
		State: remediationplan.WorkReady, URL: "https://git.example/shop/pull/52", Tests: remediationplan.TestsPassed,
	})
}

func TestSetNeedsTheLastState(t *testing.T) {
	_, planBytes := buildFixturePlan(t)
	plansDir := t.TempDir()
	stepDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.PlanFileName), planBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	r1 := mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r1", WorkSHA256: "", Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/r1.md", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/60", Tests: remediationplan.TestsNotRun,
	})
	// Reusing old empty work_sha256 must be refused.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r2", WorkSHA256: "", Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/r2.md", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/61", Tests: remediationplan.TestsNotRun,
	})
	// Wrong non-empty work_sha256 must also be refused.
	mustRefuseSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: "entry:.:GET /r2", WorkSHA256: strings.Repeat("f", 64), Step: scanplan.StepSpecification,
		SpecFile: ".zazzles/specs/r2.md", State: remediationplan.WorkOpen, URL: "https://git.example/shop/pull/61", Tests: remediationplan.TestsNotRun,
	})
	_ = r1
}

func TestTheNextPlan(t *testing.T) {
	sample := sampleFindingsPath(t, "python-insecure-app")
	target := t.TempDir()

	// Create initial plan from sample.
	res1, err := scanplan.Make(scanplan.MakeOptions{FindingsPath: sample, TargetDir: target, Name: "python-insecure-app"})
	if err != nil {
		t.Fatal(err)
	}
	plansDir := filepath.Dir(res1.Path)
	oldPlan, oldPlanBytes, err := scanplan.LoadPlan(plansDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(oldPlan.Items) == 0 || len(oldPlan.Items[0].Findings) == 0 {
		t.Fatalf("unexpected empty sample plan")
	}
	firstItem := oldPlan.Items[0]
	firstFinding := firstItem.Findings[0]

	// Save phases and work with an open fix -> make --replace must refuse!
	phases := scanplan.Phases{
		Schema: scanplan.PhasesSchema, Application: "python-insecure-app", PlanSHA256: scanplan.SHA256(oldPlanBytes),
		Phases: []scanplan.PhaseGroup{{Phase: 1, Items: []string{firstItem.ID}}},
	}
	pb, _ := scanplan.MarshalPhases(phases)
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.PhasesFileName), pb, 0o644); err != nil {
		t.Fatal(err)
	}
	w := scanplan.EmptyWork(oldPlanBytes, fixedNow)
	w.Items = []scanplan.WorkItem{{
		Item:      firstItem.ID,
		SpecFile:  ".zazzles/specs/first.md",
		Spec:      remediationplan.Request{Unit: "spec", State: remediationplan.WorkMerged, URL: "https://git.example/p/pull/1", Tests: remediationplan.TestsNotRun},
		Approved:  scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("a", 64)},
		Fixes:     []remediationplan.Request{{Unit: "fix-1", State: remediationplan.WorkOpen, URL: "https://git.example/p/pull/2", Tests: remediationplan.TestsNotRun}},
		Answers:   []scanplan.FindingAnswer{{Finding: firstFinding.ID, Answer: scanplan.AnswerRepair}},
		Decisions: []scanplan.Decision{},
	}}
	wb, _ := scanplan.MarshalWork(w)
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.WorkFileName), wb, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := scanplan.MakeReplace(scanplan.MakeOptions{FindingsPath: sample, TargetDir: target, Name: "python-insecure-app"}, fixedNow); err == nil {
		t.Fatal("MakeReplace succeeded while a fix is open, want refusal")
	}

	// Mark fix-1 merged + add a whole scan where firstFinding was missing and Agent marked it still_there.
	// Use a different real sample scan as the replacement scan so the new scan misses firstFinding!
	w.Items[0].Fixes[0].State = remediationplan.WorkMerged
	w.Items[0].Fixes[0].Tests = remediationplan.TestsPassed
	w.Scans = []scanplan.ScanRecord{{
		ReadAt: "2027-01-05T09:00:00Z", Commit: "bbb2222", FindingsSHA256: strings.Repeat("e", 64), Whole: true,
		Files: []scanplan.PlanFile{}, Merged: []scanplan.MergedFix{{Item: firstItem.ID, Unit: "fix-1"}},
		Found: []string{}, Missing: []string{firstFinding.ID}, Fewer: []scanplan.FewerGroup{},
		Looked: []scanplan.LookRecord{{Item: firstItem.ID, StillThere: []string{firstFinding.ID}, Note: "moved into helper"}},
		New:    []scanplan.NewFinding{},
	}}
	wb, _ = scanplan.MarshalWork(w)
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.WorkFileName), wb, 0o644); err != nil {
		t.Fatal(err)
	}

	otherSample := sampleFindingsPath(t, "vulnerable-typescript-app")
	if _, err := scanplan.MakeReplace(scanplan.MakeOptions{FindingsPath: otherSample, TargetDir: target, Name: "python-insecure-app"}, fixedNow); err != nil {
		t.Fatalf("MakeReplace failed: %v", err)
	}

	// Verify all three old files moved together into done/2027-01-04/.
	archiveDir := filepath.Join(plansDir, "done", "2027-01-04")
	for _, name := range []string{scanplan.PlanFileName, scanplan.PhasesFileName, scanplan.WorkFileName} {
		if _, err := os.Stat(filepath.Join(archiveDir, name)); err != nil {
			t.Errorf("expected archived %s in %s: %v", name, archiveDir, err)
		}
	}
	// Verify the new plan carried over the still_there finding (and any unlooked findings) with Carried=true!
	nextPlan, _, err := scanplan.LoadPlan(plansDir)
	if err != nil {
		t.Fatal(err)
	}
	carriedCount := 0
	for _, it := range nextPlan.Items {
		for _, f := range it.Findings {
			if f.Carried {
				carriedCount++
			}
		}
	}
	if carriedCount == 0 {
		t.Fatal("expected MakeReplace to carry over un-gone findings with carried=true")
	}
}
