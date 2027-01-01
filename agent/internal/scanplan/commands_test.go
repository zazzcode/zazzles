package scanplan_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/scanplan"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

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
	r2SpecOutside := filepath.Join(otherCheckout, "r2.md")
	if err := os.WriteFile(r2SpecOutside, []byte("# GET /r2 v1\n"), 0o644); err != nil {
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

	// Approve r1 (spec in another checkout) and r2 (non-local absolute spec_file path).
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

	r2ID := "entry:.:GET /r2"
	r = mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: r2ID, WorkSHA256: r.WorkSHA256, Step: scanplan.StepSpecification,
		SpecFile: "../outside/r2.md", State: remediationplan.WorkNotMade, URL: remediationplan.NoAddress, Tests: remediationplan.TestsNotRun, Note: "private docs",
	})
	r = mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: r2ID, WorkSHA256: r.WorkSHA256, Step: scanplan.StepAnswers,
		Answers: []scanplan.FindingAnswer{{Finding: findingIDsOf(plan, r2ID)[0], Answer: scanplan.AnswerRepair}},
	})
	r = mustSet(t, plansDir, stepDir, scanplan.StepRequest{
		Schema: scanplan.StepSchema, Item: r2ID, WorkSHA256: r.WorkSHA256, Step: scanplan.StepApprove,
		Date: "2027-01-04", SpecPath: r2SpecOutside,
	})

	// Modify loginSpec after approval -> changed_spec for login, not_here for r1 and r2.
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
	if !slices.Equal(chk.NotHere, []string{r1ID, r2ID}) {
		t.Errorf("NotHere = %v, want [%s %s]", chk.NotHere, r1ID, r2ID)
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

func TestShowPhaseAndItemFilter(t *testing.T) {
	_, planBytes := buildFixturePlan(t)
	plansDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.PlanFileName), planBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	ph := scanplan.Phases{
		Schema: scanplan.PhasesSchema, Application: "shop", PlanSHA256: scanplan.SHA256(planBytes),
		Phases: []scanplan.PhaseGroup{
			{Phase: 1, Items: []string{"entry:.:GET /r1"}},
			{Phase: 2, Items: []string{"entry:.:GET /r2"}},
		},
	}
	pb, _ := scanplan.MarshalPhases(ph)
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.PhasesFileName), pb, 0o644); err != nil {
		t.Fatal(err)
	}

	// Valid item in phase 2 filtered with --phase 1 must succeed with 0 item lines (not exit 3 unknown item).
	res, err := scanplan.Show(scanplan.ShowOptions{PlansDir: plansDir, Phase: "1", Item: "entry:.:GET /r2"})
	if err != nil {
		t.Fatalf("Show(--phase 1 --item phase2-item) failed: %v", err)
	}
	if len(res.Items) != 0 {
		t.Errorf("got %d items, want 0", len(res.Items))
	}
}
