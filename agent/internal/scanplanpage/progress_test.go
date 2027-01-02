package scanplanpage_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/scanplan"
	"github.com/zazzcode/zazzles/agent/internal/scanplanpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

func buildWorkFixture(t *testing.T) (scanplan.Plan, []byte, *scanplan.Phases, *scanplan.Work) {
	t.Helper()
	plan, planBytes := buildSamplePlan(t, "juice-shop")
	planSHA := scanplan.SHA256(planBytes)

	// Pick 4 concrete items from juice-shop:
	// item0 (shared): merged fix + later unmerged fix-2 + answered decision
	// item1 (shared): merged fix alone -> "Merged, not scanned again"
	// item2 (route): open spec + open decision + finding answers (repair, no_change, left_open)
	// item3 (route): missing in last whole scan -> "To look at"
	item0 := plan.Items[0]
	item1 := plan.Items[1]
	item2 := plan.Items[3]
	item3 := plan.Items[4]

	phases := &scanplan.Phases{
		Schema:      scanplan.PhasesSchema,
		Application: plan.Application,
		PlanSHA256:  planSHA,
		Phases: []scanplan.PhaseGroup{
			{Phase: 1, Items: []string{item0.ID, item1.ID, item2.ID}},
			{Phase: 2, Items: []string{item3.ID}},
		},
	}

	var item2Answers []scanplan.FindingAnswer
	for i, f := range item2.Findings {
		switch i {
		case 0:
			item2Answers = append(item2Answers, scanplan.FindingAnswer{Finding: f.ID, Answer: scanplan.AnswerRepair, Note: "sanitize input"})
		case 1:
			item2Answers = append(item2Answers, scanplan.FindingAnswer{Finding: f.ID, Answer: scanplan.AnswerNoChange, Note: "guard in middleware"})
		default:
			item2Answers = append(item2Answers, scanplan.FindingAnswer{Finding: f.ID, Answer: scanplan.AnswerLeftOpen, Note: "waits for next release"})
		}
	}
	var item0Answers []scanplan.FindingAnswer
	for _, f := range item0.Findings {
		item0Answers = append(item0Answers, scanplan.FindingAnswer{Finding: f.ID, Answer: scanplan.AnswerRepair})
	}
	var item1Answers []scanplan.FindingAnswer
	for _, f := range item1.Findings {
		item1Answers = append(item1Answers, scanplan.FindingAnswer{Finding: f.ID, Answer: scanplan.AnswerRepair})
	}

	work := &scanplan.Work{
		Schema:     scanplan.WorkSchema,
		PlanSHA256: planSHA,
		ReadAt:     "2027-01-05T14:30:00Z",
		Items: []scanplan.WorkItem{
			{
				Item:     item0.ID,
				SpecFile: ".zazzles/specs/item-0.md",
				Spec: remediationplan.Request{
					Unit:  "spec",
					State: "merged",
					URL:   "https://git.example/juice-shop/pull/101",
					Tests: "not_run",
				},
				Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("1", 64)},
				Fixes: []remediationplan.Request{
					{Unit: "fix-1", State: "merged", URL: "https://git.example/juice-shop/pull/102", Tests: "passed"},
					{Unit: "fix-2", State: "open", URL: "https://git.example/juice-shop/pull/109", Tests: "not_run", Note: "second release hardening"},
				},
				Answers: item0Answers,
				Decisions: []scanplan.Decision{
					{Question: "Use bcrypt or scrypt?", Answer: "Use scrypt everywhere.", Date: "2027-01-04", For: scanplan.DecisionForProject},
				},
			},
			{
				Item:     item1.ID,
				SpecFile: ".zazzles/specs/item-1.md",
				Spec: remediationplan.Request{
					Unit:  "spec",
					State: "merged",
					URL:   "https://git.example/juice-shop/pull/103",
					Tests: "not_run",
				},
				Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("2", 64)},
				Fixes: []remediationplan.Request{
					{Unit: "fix-1", State: "merged", URL: "https://git.example/juice-shop/pull/104", Tests: "passed"},
				},
				Answers:   item1Answers,
				Decisions: []scanplan.Decision{},
			},
			{
				Item:     item2.ID,
				SpecFile: ".zazzles/specs/item-2.md",
				Spec: remediationplan.Request{
					Unit:  "spec",
					State: "open",
					URL:   "https://git.example/juice-shop/pull/105",
					Tests: "not_run",
				},
				Fixes:   []remediationplan.Request{{Unit: "fix-1", State: "planned", URL: "not created yet", Tests: "not_run"}},
				Answers: item2Answers,
				Decisions: []scanplan.Decision{
					{Question: "May redirect leave this origin?", Answer: "", Date: "", For: scanplan.DecisionForItem},
				},
			},
		},
		Scans: []scanplan.ScanRecord{
			{
				ReadAt:         "2027-01-05T14:00:00Z",
				Commit:         "abcdef123456",
				FindingsSHA256: strings.Repeat("9", 64),
				Whole:          true,
				Files:          []scanplan.PlanFile{},
				Merged:         []scanplan.MergedFix{{Item: item0.ID, Unit: "fix-1"}},
				Found:          []string{},
				Missing:        []string{item3.Findings[0].ID},
				Fewer:          []scanplan.FewerGroup{},
				Looked:         []scanplan.LookRecord{},
				New:            []scanplan.NewFinding{},
			},
		},
	}
	return plan, planBytes, phases, work
}

func TestMergedItemStays(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("node is not installed, and CI must run this test")
		}
		t.Skip("node is not installed")
	}
	plan, planBytes, phases, work := buildWorkFixture(t)
	dir := t.TempDir()
	pagePath, err := scanplanpage.WriteFile(dir, plan, planBytes, phases, work, scanplanpage.Options{PlansFolder: ".zazzles/plans/scan"})
	if err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	out, err := exec.Command(node, filepath.Join("testdata", "progress_test.js"), pagePath).CombinedOutput()
	if err != nil {
		t.Fatalf("progress_test.js failed: %v\n%s", err, out)
	}
}

func TestScanPlanPageAfterTheWork(t *testing.T) {
	plan, planBytes, phases, work := buildWorkFixture(t)
	html := renderHTML(t, plan, planBytes, phases, work)

	checks := []string{
		`id="remediation-work"`,
		`id="to-look-at"`,
		`To look at`,
		`id="open-decisions"`,
		`May redirect leave this origin?`,
		`Use scrypt everywhere.`,
		`project-preferences.md`,
		`Merged, not scanned again`,
		`https://git.example/juice-shop/pull/101`,
		`https://git.example/juice-shop/pull/102`,
		`https://git.example/juice-shop/pull/104`,
		`https://git.example/juice-shop/pull/105`,
		`https://git.example/juice-shop/pull/109`,
		`PR #101`,
		`PR #102`,
		`PR #105`,
		`PR #109`,
		`tests passed`,
		`Still to release`,
		`second release hardening`,
		`Shared code`,
		`Entry points`,
		`Review items`,
		`Decision required`,
		`What changed in the phases counts for the Agent at its next`,
	}
	for _, want := range checks {
		if !strings.Contains(html, want) {
			t.Errorf("rendered progress HTML missing %q", want)
		}
	}
}
