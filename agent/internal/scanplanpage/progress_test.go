package scanplanpage_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/scanplan"
	"github.com/zazzcode/zazzles/agent/internal/scanplanpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

var scriptTagRe = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)

func stripScripts(html string) string {
	return scriptTagRe.ReplaceAllString(html, "")
}

func firstReviewOnlyItem(t *testing.T, plan scanplan.Plan) scanplan.PlanItem {
	t.Helper()
	for _, it := range plan.Items {
		if it.SuggestedPhase == 4 {
			return it
		}
	}
	t.Fatal("expected at least one Review-only item in juice-shop")
	return scanplan.PlanItem{}
}

func firstItemWithStandsOn(t *testing.T, plan scanplan.Plan) scanplan.PlanItem {
	t.Helper()
	for _, it := range plan.Items {
		if len(it.StandsOn) > 0 && len(it.Findings) > 0 {
			return it
		}
	}
	t.Fatal("expected at least one item with StandsOn in juice-shop")
	return scanplan.PlanItem{}
}

func allAnswersFor(it scanplan.PlanItem, answer, by, note string) []scanplan.FindingAnswer {
	out := make([]scanplan.FindingAnswer, len(it.Findings))
	for i, f := range it.Findings {
		out[i] = scanplan.FindingAnswer{Finding: f.ID, Answer: answer, By: by, Note: note}
	}
	return out
}

func buildWorkItems(plan scanplan.Plan, stackedItem, reviewItem scanplan.PlanItem) []scanplan.WorkItem {
	item0 := plan.Items[0] // shared, Phase 1: merged fix-1 + open fix-2 (in Phase 2) + answered project decision
	item1 := plan.Items[1] // shared, Phase 1: merged fix-1 alone -> "Merged, not scanned again"
	item2 := plan.Items[3] // route, Phase 1: open spec + planned fix + open decision + mixed answers
	item4 := plan.Items[5] // route, Phase 2 (last phase): ready spec + ready fix-1 + open fix-2 (-> Still to release) + whitespace decision
	item5 := plan.Items[6] // route, Phase 2: not_made spec + closed fix + no_repair answer

	var item2Answers []scanplan.FindingAnswer
	for i, f := range item2.Findings {
		switch i {
		case 0:
			item2Answers = append(item2Answers, scanplan.FindingAnswer{Finding: f.ID, Answer: scanplan.AnswerNoChange, Note: "guard in middleware"})
		default:
			item2Answers = append(item2Answers, scanplan.FindingAnswer{Finding: f.ID, Answer: scanplan.AnswerLeftOpen, Note: "waits for next release"})
		}
	}
	stackedAnswers := allAnswersFor(stackedItem, scanplan.AnswerRepair, stackedItem.StandsOn[0], "covered by shared fix")

	return []scanplan.WorkItem{
		{
			Item:     item0.ID,
			SpecFile: ".zazzles/specs/item-0.md",
			Spec:     remediationplan.Request{Unit: "spec", State: "merged", URL: "https://git.example/juice-shop/pull/101", Tests: "not_run"},
			Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("1", 64)},
			Fixes: []remediationplan.Request{
				{Unit: "fix-1", State: "merged", URL: "https://git.example/juice-shop/pull/102", Tests: "passed"},
				{Unit: "fix-2", State: "open", URL: "https://git.example/juice-shop/pull/109", Tests: "not_run", Note: "phase 2 follow-up"},
			},
			Answers: allAnswersFor(item0, scanplan.AnswerRepair, "", "repaired in shared helper"),
			Decisions: []scanplan.Decision{
				{Question: "Use bcrypt or scrypt?", Answer: "Use scrypt everywhere.", Date: "2027-01-04", For: scanplan.DecisionForProject},
			},
		},
		{
			Item:      item1.ID,
			SpecFile:  ".zazzles/specs/item-1.md",
			Spec:      remediationplan.Request{Unit: "spec", State: "merged", URL: "https://git.example/juice-shop/pull/103", Tests: "not_run"},
			Approved:  scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("2", 64)},
			Fixes:     []remediationplan.Request{{Unit: "fix-1", State: "merged", URL: "https://git.example/juice-shop/pull/104", Tests: "passed"}},
			Answers:   allAnswersFor(item1, scanplan.AnswerRepair, "", ""),
			Decisions: []scanplan.Decision{},
		},
		{
			Item:     item2.ID,
			SpecFile: ".zazzles/specs/item-2.md",
			Spec:     remediationplan.Request{Unit: "spec", State: "open", URL: "https://git.example/juice-shop/pull/105", Tests: "not_run"},
			Fixes:    []remediationplan.Request{{Unit: "fix-1", State: "planned", URL: "not created yet", Tests: "not_run"}},
			Answers:  item2Answers,
			Decisions: []scanplan.Decision{
				{Question: "May redirect leave this origin?", Answer: "", Date: "", For: scanplan.DecisionForItem},
			},
		},
		{
			Item:     item4.ID,
			SpecFile: ".zazzles/specs/item-4.md",
			Spec:     remediationplan.Request{Unit: "spec", State: "ready", URL: "https://git.example/juice-shop/pull/118", Tests: "passed"},
			Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("4", 64)},
			Fixes: []remediationplan.Request{
				{Unit: "fix-1", State: "ready", URL: "https://git.example/juice-shop/pull/117", Tests: "passed"},
				{Unit: "fix-2", State: "open", URL: "https://git.example/juice-shop/pull/119", Tests: "not_run", Note: "post-phase hardening"},
				{Unit: "fix-3", State: "open", URL: "https://git.example/juice-shop/pull/123", Tests: "failed", Note: "retrying flaky test"},
			},
			Answers: allAnswersFor(item4, scanplan.AnswerRepair, "", ""),
			Decisions: []scanplan.Decision{
				{Question: "Whitespace answer stays open?", Answer: "   ", Date: "", For: scanplan.DecisionForItem},
			},
		},
		{
			Item:      item5.ID,
			SpecFile:  ".zazzles/specs/item-5.md",
			Spec:      remediationplan.Request{Unit: "spec", State: "not_made", URL: "not created yet", Tests: "not_run", Note: "private design doc"},
			Approved:  scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("5", 64)},
			Fixes:     []remediationplan.Request{{Unit: "fix-1", State: "closed", URL: "https://git.example/juice-shop/pull/120", Tests: "failed", Note: "superseded"}},
			Answers:   allAnswersFor(item5, scanplan.AnswerNoRepair, "", "accepted risk"),
			Decisions: []scanplan.Decision{},
		},
		{
			Item:      stackedItem.ID,
			SpecFile:  ".zazzles/specs/stacked-item.md",
			Spec:      remediationplan.Request{Unit: "spec", State: "open", URL: "https://git.example/juice-shop/pull/122", Tests: "not_run"},
			Fixes:     []remediationplan.Request{},
			Answers:   stackedAnswers,
			Decisions: []scanplan.Decision{},
		},
		{
			Item:      reviewItem.ID,
			SpecFile:  ".zazzles/specs/review-item.md",
			Spec:      remediationplan.Request{Unit: "spec", State: "closed", URL: "https://git.example/juice-shop/pull/121", Tests: "not_run"},
			Fixes:     []remediationplan.Request{{Unit: "fix-1", State: "not_made", URL: "not created yet", Tests: "not_run", Note: "not real after review"}},
			Answers:   allAnswersFor(reviewItem, scanplan.AnswerNoChange, "", "verified protected"),
			Decisions: []scanplan.Decision{},
		},
	}
}

func buildWorkFixture(t *testing.T) (scanplan.Plan, []byte, *scanplan.Phases, *scanplan.Work) {
	t.Helper()
	plan, planBytes := buildSamplePlan(t, "juice-shop")
	planSHA := scanplan.SHA256(planBytes)
	stackedItem := firstItemWithStandsOn(t, plan)
	reviewItem := firstReviewOnlyItem(t, plan)

	phase2 := []string{plan.Items[4].ID, plan.Items[5].ID, plan.Items[6].ID, reviewItem.ID}
	if stackedItem.ID != plan.Items[0].ID && stackedItem.ID != plan.Items[1].ID && stackedItem.ID != plan.Items[3].ID &&
		stackedItem.ID != plan.Items[4].ID && stackedItem.ID != plan.Items[5].ID && stackedItem.ID != plan.Items[6].ID && stackedItem.ID != reviewItem.ID {
		phase2 = append(phase2, stackedItem.ID)
	}
	phases := &scanplan.Phases{
		Schema:      scanplan.PhasesSchema,
		Application: plan.Application,
		PlanSHA256:  planSHA,
		Phases: []scanplan.PhaseGroup{
			{Phase: 1, Items: []string{plan.Items[0].ID, plan.Items[1].ID, plan.Items[3].ID}},
			{Phase: 2, Items: phase2},
		},
	}
	work := &scanplan.Work{
		Schema:     scanplan.WorkSchema,
		PlanSHA256: planSHA,
		ReadAt:     "2027-01-05T14:30:00Z",
		Items:      buildWorkItems(plan, stackedItem, reviewItem),
		Scans: []scanplan.ScanRecord{
			{
				ReadAt:         "2027-01-05T14:00:00Z",
				Commit:         "abcdef123456",
				FindingsSHA256: strings.Repeat("9", 64),
				Whole:          true,
				Files:          []scanplan.PlanFile{},
				Merged:         []scanplan.MergedFix{{Item: plan.Items[0].ID, Unit: "fix-1"}},
				Found:          []string{},
				Missing:        []string{plan.Items[4].Findings[0].ID},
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
	fullHTML := renderHTML(t, plan, planBytes, phases, work)
	if !strings.Contains(fullHTML, `id="remediation-work"`) {
		t.Fatal("missing embedded read-only #remediation-work copy")
	}

	// Assert exclusively against visible markup outside <script> tags.
	visible := stripScripts(fullHTML)
	checks := []string{
		`id="to-look-at"`,
		`To look at`,
		`id="open-decisions"`,
		`May redirect leave this origin?`,
		`Whitespace answer stays open?`,
		`Use scrypt everywhere.`,
		`project-preferences.md`,
		`Merged, not scanned again`,
		// Every PR state across spec and fix PRs
		`>planned<`,
		`>open<`,
		`>ready for your decision<`,
		`>merged<`,
		`>closed<`,
		`>not made<`,
		// PR links and test states
		`href="https://git.example/juice-shop/pull/101"`,
		`href="https://git.example/juice-shop/pull/102"`,
		`href="https://git.example/juice-shop/pull/105"`,
		`href="https://git.example/juice-shop/pull/117"`,
		`href="https://git.example/juice-shop/pull/118"`,
		`href="https://git.example/juice-shop/pull/119"`,
		`href="https://git.example/juice-shop/pull/120"`,
		`href="https://git.example/juice-shop/pull/121"`,
		`tests passed`,
		`tests failed`,
		// Every finding answer form
		`Repair via `,
		`No change (not real)`,
		`No repair`,
		`Left open`,
		`Repair`,
		// Still to release (only last-phase fix-2 PR #119, NOT phase-1 fix-2 PR #109)
		`id="static-still-to-release"`,
		`post-phase hardening`,
		// Per-part progress and guidance
		`Shared code`,
		`Entry points`,
		`Review items`,
		`Decision required`,
		`What changed in the phases counts for the Agent at its next`,
	}
	for _, want := range checks {
		if !strings.Contains(visible, want) {
			t.Errorf("visible rendered HTML (outside <script>) missing %q", want)
		}
	}

	// Whitespace-only decision answer must NOT be rendered as Decided.
	if strings.Contains(visible, `Decided`) && strings.Contains(visible, `Whitespace answer stays open? —`) {
		t.Error("whitespace-only decision answer was wrongly rendered as Decided")
	}
	// Static Still to release must not render green "tests not run" badge or duplicate Phase 1 fix-2.
	stillIdx := strings.Index(visible, `id="static-still-to-release"`)
	if stillIdx < 0 {
		t.Fatal("missing #static-still-to-release")
	}
	stillSec := visible[stillIdx : stillIdx+strings.Index(visible[stillIdx:], `</section>`)]
	if strings.Contains(stillSec, `tests not run`) {
		t.Errorf("static Still to release wrongly rendered 'tests not run' badge: %s", stillSec)
	}
	if strings.Contains(stillSec, `PR #109`) {
		t.Errorf("Phase 1 later fix PR #109 wrongly duplicated into static Still to release: %s", stillSec)
	}
	if !strings.Contains(stillSec, `PR #119`) {
		t.Errorf("last-phase later fix PR #119 missing from static Still to release: %s", stillSec)
	}
	if !strings.Contains(stillSec, `class="tag tests failed"`) {
		t.Errorf("failed later fix in static Still to release missing 'tag tests failed' class: %s", stillSec)
	}
}

func TestPartEntryPointProgress(t *testing.T) {
	plan := scanplan.Plan{
		Schema:      scanplan.PlanSchema,
		Algorithm:   scanplan.PlanAlgorithm,
		Application: "ep-progress",
		Scan:        scanplan.ScanInfo{FindingsSHA256: strings.Repeat("a", 64), PartsRecorded: true},
		Parts:       []scanplan.PlanPart{{ID: ".", Folder: ".", Side: scanplan.SideServer, Name: "Backend"}},
		EntryPoints: []scanplan.PlanEntryPoint{
			{Name: "GET /shared-only", Kind: "http", Part: ".", Worst: scanplan.WorstConfirmed, Items: []string{"function:.:shared.js:helper"}},
			{Name: "GET /both", Kind: "http", Part: ".", Worst: scanplan.WorstConfirmed, Items: []string{"function:.:shared2.js:helper2", "entry:.:GET /both"}},
			{Name: "GET /clean", Kind: "http", Part: ".", Worst: scanplan.WorstNone, Items: []string{}},
		},
		Items: []scanplan.PlanItem{
			{
				ID: "function:.:shared.js:helper", Number: 1, Kind: scanplan.KindFunction, Shared: true, Part: ".", Name: "helper",
				SuggestedPhase: 1, Rework: scanplan.ReworkNoneExpected,
				Findings: []scanplan.PlanFinding{{ID: "F-1", ScanIDs: []string{"s-1"}, Type: "sqli", Status: "vulnerable", Strategy: "bind-values", File: "shared.js", Line: 10, Function: "helper", CodeSHA256: strings.Repeat("1", 64)}},
				AlsoFor:  []string{}, Covers: []string{}, StandsOn: []string{}, SameFunction: []string{},
			},
			{
				ID: "function:.:shared2.js:helper2", Number: 2, Kind: scanplan.KindFunction, Shared: true, Part: ".", Name: "helper2",
				SuggestedPhase: 1, Rework: scanplan.ReworkNoneExpected,
				Findings: []scanplan.PlanFinding{{ID: "F-2", ScanIDs: []string{"s-2"}, Type: "xss", Status: "vulnerable", Strategy: "encode", File: "shared2.js", Line: 20, Function: "helper2", CodeSHA256: strings.Repeat("2", 64)}},
				AlsoFor:  []string{}, Covers: []string{}, StandsOn: []string{}, SameFunction: []string{},
			},
			{
				ID: "entry:.:GET /both", Number: 3, Kind: scanplan.KindEntry, Part: ".", Name: "GET /both",
				SuggestedPhase: 2, Rework: scanplan.ReworkNoneExpected,
				Findings: []scanplan.PlanFinding{{ID: "F-3", ScanIDs: []string{"s-3"}, Type: "sqli", Status: "vulnerable", Strategy: "bind-values", File: "routes.js", Line: 30, Function: "both", CodeSHA256: strings.Repeat("3", 64)}},
				AlsoFor:  []string{}, Covers: []string{}, StandsOn: []string{"function:.:shared2.js:helper2"}, SameFunction: []string{},
			},
		},
		Files: []scanplan.PlanFile{{Path: "shared.js"}, {Path: "shared2.js"}, {Path: "routes.js"}},
	}
	planBytes, err := scanplan.MarshalPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	planSHA := scanplan.SHA256(planBytes)
	// helper (F-1) is done -> GET /shared-only is DONE.
	// GET /both's own item (F-3) is done, but helper2 (F-2) is NOT done -> GET /both stays NOT DONE.
	work := &scanplan.Work{
		Schema:     scanplan.WorkSchema,
		PlanSHA256: planSHA,
		ReadAt:     "2027-01-05T14:30:00Z",
		Items: []scanplan.WorkItem{
			{
				Item: "function:.:shared.js:helper", SpecFile: ".zazzles/specs/h1.md",
				Spec:     remediationplan.Request{Unit: "spec", State: "merged", URL: "https://git.example/app/pull/1", Tests: "not_run"},
				Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("a", 64)},
				Fixes:    []remediationplan.Request{{Unit: "fix-1", State: "merged", URL: "https://git.example/app/pull/2", Tests: "passed"}},
				Answers:  []scanplan.FindingAnswer{{Finding: "F-1", Answer: scanplan.AnswerRepair}},
			},
			{
				Item: "entry:.:GET /both", SpecFile: ".zazzles/specs/both.md",
				Spec:     remediationplan.Request{Unit: "spec", State: "merged", URL: "https://git.example/app/pull/3", Tests: "not_run"},
				Approved: scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("b", 64)},
				Fixes:    []remediationplan.Request{{Unit: "fix-1", State: "merged", URL: "https://git.example/app/pull/4", Tests: "passed"}},
				Answers:  []scanplan.FindingAnswer{{Finding: "F-3", Answer: scanplan.AnswerRepair}},
			},
		},
		Scans: []scanplan.ScanRecord{
			{
				ReadAt: "2027-01-05T14:00:00Z", Commit: "abc123", FindingsSHA256: strings.Repeat("9", 64), Whole: true,
				Files:   []scanplan.PlanFile{},
				Merged:  []scanplan.MergedFix{{Item: "function:.:shared.js:helper", Unit: "fix-1"}, {Item: "entry:.:GET /both", Unit: "fix-1"}},
				Found:   []string{"F-2"},
				Missing: []string{"F-1", "F-3"},
				Fewer:   []scanplan.FewerGroup{},
				Looked:  []scanplan.LookRecord{{Item: "function:.:shared.js:helper", StillThere: []string{}}, {Item: "entry:.:GET /both", StillThere: []string{}}},
				New:     []scanplan.NewFinding{},
			},
		},
	}

	visible := stripScripts(renderHTML(t, plan, planBytes, nil, work))
	// Shared code: 1 of 2 done; Entry points: 1 of 2 done (shared-only done; both not done because helper2 open; clean excluded).
	want := "Shared code 1 of 2 done · Entry points 1 of 2 done"
	if !strings.Contains(visible, want) {
		t.Fatalf("expected %q in rendered progress line, got:\n%s", want, visible)
	}
}
