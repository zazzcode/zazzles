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

func TestTheNextPlan(t *testing.T) {
	// Use nodejs-goof (multiple items & findings) so we can verify:
	//  - a finding marked still_there IS carried (carried: true)
	//  - an unlooked finding IS carried (carried: true)
	//  - a finding marked gone (via looked) is NOT carried
	//  - a finding settled via no_repair is NOT carried
	//  - a finding present in the new scan is NOT duplicated with carried: true
	//  - newPlan.EntryPoints and newPlan.Parts reflect carried items cleanly
	sample := sampleFindingsPath(t, "nodejs-goof")
	target := t.TempDir()

	res1, err := scanplan.Make(scanplan.MakeOptions{FindingsPath: sample, TargetDir: target, Name: "nodejs-goof"})
	if err != nil {
		t.Fatal(err)
	}
	plansDir := filepath.Dir(res1.Path)
	oldPlan, oldPlanBytes, err := scanplan.LoadPlan(plansDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(oldPlan.Items) < 4 {
		t.Fatalf("expected at least 4 items in nodejs-goof, got %d", len(oldPlan.Items))
	}
	stillItem, goneItem, noRepItem, unlookedItem := oldPlan.Items[0], oldPlan.Items[1], oldPlan.Items[2], oldPlan.Items[3]
	stillF := stillItem.Findings[0]
	goneF := goneItem.Findings[0]
	noRepF := noRepItem.Findings[0]
	unlookedF := unlookedItem.Findings[0]

	phases := scanplan.Phases{
		Schema: scanplan.PhasesSchema, Application: "nodejs-goof", PlanSHA256: scanplan.SHA256(oldPlanBytes),
		Phases: []scanplan.PhaseGroup{{Phase: 1, Items: []string{stillItem.ID, goneItem.ID, noRepItem.ID, unlookedItem.ID}}},
	}
	pb, _ := scanplan.MarshalPhases(phases)
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.PhasesFileName), pb, 0o644); err != nil {
		t.Fatal(err)
	}

	// Open fix -> MakeReplace must refuse.
	w := scanplan.EmptyWork(oldPlanBytes, fixedNow)
	w.Items = []scanplan.WorkItem{
		{
			Item: stillItem.ID, SpecFile: ".zazzles/specs/a.md",
			Spec:      remediationplan.Request{Unit: "spec", State: remediationplan.WorkMerged, URL: "https://git.example/g/pull/1", Tests: remediationplan.TestsNotRun},
			Approved:  scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("a", 64)},
			Fixes:     []remediationplan.Request{{Unit: "fix-1", State: remediationplan.WorkOpen, URL: "https://git.example/g/pull/2", Tests: remediationplan.TestsNotRun}},
			Answers:   []scanplan.FindingAnswer{{Finding: stillF.ID, Answer: scanplan.AnswerRepair}},
			Decisions: []scanplan.Decision{},
		},
		{
			Item: noRepItem.ID, SpecFile: ".zazzles/specs/b.md",
			Spec:      remediationplan.Request{Unit: "spec", State: remediationplan.WorkMerged, URL: "https://git.example/g/pull/3", Tests: remediationplan.TestsNotRun},
			Approved:  scanplan.Approval{Date: "2027-01-04", SpecSHA256: strings.Repeat("b", 64)},
			Fixes:     []remediationplan.Request{},
			Answers:   []scanplan.FindingAnswer{{Finding: noRepF.ID, Answer: scanplan.AnswerNoRepair, Note: "accepted risk"}},
			Decisions: []scanplan.Decision{},
		},
	}
	wb, _ := scanplan.MarshalWork(w)
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.WorkFileName), wb, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := scanplan.MakeReplace(scanplan.MakeOptions{FindingsPath: sample, TargetDir: target, Name: "nodejs-goof"}, fixedNow); err == nil {
		t.Fatal("MakeReplace succeeded while a fix is open, want refusal")
	}

	// Merge fix-1 + record whole scan where stillF is still_there, goneF is gone (looked empty), unlookedF is missing & unlooked.
	w.Items[0].Fixes[0].State = remediationplan.WorkMerged
	w.Items[0].Fixes[0].Tests = remediationplan.TestsPassed
	w.Scans = []scanplan.ScanRecord{{
		ReadAt: "2027-01-05T09:00:00Z", Commit: "bbb2222", FindingsSHA256: strings.Repeat("e", 64), Whole: true,
		Files: []scanplan.PlanFile{}, Merged: []scanplan.MergedFix{{Item: stillItem.ID, Unit: "fix-1"}},
		Found: []string{}, Missing: []string{stillF.ID, goneF.ID, unlookedF.ID}, Fewer: []scanplan.FewerGroup{},
		Looked: []scanplan.LookRecord{
			{Item: stillItem.ID, StillThere: []string{stillF.ID}, Note: "moved into helper"},
			{Item: goneItem.ID, StillThere: []string{}, Note: "verified fixed"},
		},
		New: []scanplan.NewFinding{},
	}}
	wb, _ = scanplan.MarshalWork(w)
	if err := os.WriteFile(filepath.Join(plansDir, scanplan.WorkFileName), wb, 0o644); err != nil {
		t.Fatal(err)
	}

	// First test replacing with the SAME scan -> findings present in the new scan must NOT be duplicated as carried!
	sameDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(sameDir, scanplan.PlanFileName), oldPlanBytes, 0o644)
	_ = os.WriteFile(filepath.Join(sameDir, scanplan.WorkFileName), wb, 0o644)
	if _, err := scanplan.MakeReplace(scanplan.MakeOptions{FindingsPath: sample, PlansDir: sameDir, Name: "nodejs-goof"}, fixedNow); err != nil {
		t.Fatalf("MakeReplace with same scan failed: %v", err)
	}
	sameNext, _, err := scanplan.LoadPlan(sameDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range sameNext.Items {
		for _, f := range it.Findings {
			if f.Carried {
				t.Errorf("finding %s (%s:%d) present in new scan was wrongly duplicated as carried", f.ID, f.File, f.Line)
			}
		}
	}

	// Now replace with a different real scan (python-insecure-app) that misses all nodejs-goof findings.
	otherSample := sampleFindingsPath(t, "python-insecure-app")
	if _, err := scanplan.MakeReplace(scanplan.MakeOptions{FindingsPath: otherSample, TargetDir: target, Name: "nodejs-goof"}, fixedNow); err != nil {
		t.Fatalf("MakeReplace failed: %v", err)
	}

	// All three old files archived together in done/2027-01-04/.
	archiveDir := filepath.Join(plansDir, "done", "2027-01-04")
	for _, name := range []string{scanplan.PlanFileName, scanplan.PhasesFileName, scanplan.WorkFileName} {
		if _, err := os.Stat(filepath.Join(archiveDir, name)); err != nil {
			t.Errorf("expected archived %s in %s: %v", name, archiveDir, err)
		}
	}

	nextPlan, _, err := scanplan.LoadPlan(plansDir)
	if err != nil {
		t.Fatal(err)
	}
	hasCarried := func(want scanplan.PlanFinding) bool {
		for _, it := range nextPlan.Items {
			for _, f := range it.Findings {
				if f.Carried && f.File == want.File && f.Type == want.Type && f.CodeSHA256 == want.CodeSHA256 {
					return true
				}
			}
		}
		return false
	}
	if !hasCarried(stillF) {
		t.Errorf("expected still_there finding %s (%s) to be carried", stillF.ID, stillF.File)
	}
	if !hasCarried(unlookedF) {
		t.Errorf("expected unlooked finding %s (%s) to be carried", unlookedF.ID, unlookedF.File)
	}
	if hasCarried(goneF) {
		t.Errorf("gone finding %s (%s) must NOT be carried", goneF.ID, goneF.File)
	}
	if hasCarried(noRepF) {
		t.Errorf("settled no_repair finding %s (%s) must NOT be carried", noRepF.ID, noRepF.File)
	}

	// Verify EntryPoints and Parts stay consistent with carried items.
	partIDs := map[string]bool{}
	for _, p := range nextPlan.Parts {
		partIDs[p.ID] = true
	}
	epItems := map[string]bool{}
	for _, ep := range nextPlan.EntryPoints {
		for _, id := range ep.Items {
			epItems[id] = true
		}
	}
	for _, it := range nextPlan.Items {
		if !partIDs[it.Part] {
			t.Errorf("carried item %q references part %q missing from plan.Parts", it.ID, it.Part)
		}
		if it.Kind == scanplan.KindEntry && slices.ContainsFunc(it.Findings, func(f scanplan.PlanFinding) bool { return f.Carried }) {
			if !epItems[it.ID] {
				t.Errorf("carried entry item %q missing from plan.EntryPoints[].Items", it.ID)
			}
		}
	}

	// Explicit --plans and --name succeed even when TargetDir points through a symlink.
	t.Run("explicit --plans and --name ignore symlinked TargetDir", func(t *testing.T) {
		base := t.TempDir()
		realTarget := filepath.Join(base, "real-app")
		linkTarget := filepath.Join(base, "link-app")
		explicitPlans := filepath.Join(base, "plans")
		_ = os.MkdirAll(realTarget, 0o755)
		_ = os.Symlink(realTarget, linkTarget)
		if _, err := scanplan.Make(scanplan.MakeOptions{FindingsPath: otherSample, PlansDir: explicitPlans, Name: "app"}); err != nil {
			t.Fatal(err)
		}
		if _, err := scanplan.MakeReplace(scanplan.MakeOptions{FindingsPath: otherSample, TargetDir: linkTarget, PlansDir: explicitPlans, Name: "app"}, fixedNow); err != nil {
			t.Fatalf("MakeReplace with explicit --plans/--name failed on symlinked TargetDir: %v", err)
		}
	})

	t.Run("carried supported_potential and cross-part shared function preserve Part, Kind, and Worst=review", func(t *testing.T) {
		plansDir := t.TempDir()
		oldPlan := scanplan.Plan{
			Schema:      scanplan.PlanSchema,
			Algorithm:   scanplan.PlanAlgorithm,
			Application: "multi",
			Scan:        scanplan.ScanInfo{FindingsSHA256: strings.Repeat("a", 64), PartsRecorded: true},
			Parts: []scanplan.PlanPart{
				{ID: ".", Folder: ".", Side: scanplan.SideServer, Name: "Backend (.)"},
				{ID: "api", Folder: "api", Side: scanplan.SideServer, Name: "api"},
			},
			EntryPoints: []scanplan.PlanEntryPoint{
				{Name: "Mutation.create", Kind: "graphql", Part: "api", Worst: scanplan.WorstReview, Items: []string{"function:.:shared/db.ts:run"}},
			},
			Items: []scanplan.PlanItem{
				{
					ID: "function:.:shared/db.ts:run", Number: 1, Kind: scanplan.KindFunction, Shared: true, Part: ".", Name: "run",
					Findings: []scanplan.PlanFinding{{
						ID: "R-1", ScanIDs: []string{"s1"}, Type: "sql-injection", Status: "supported_potential",
						Strategy: "bind-values", File: "shared/db.ts", Line: 10, Function: "run",
						CodeSHA256:  scanplan.CodeSHA256("db.exec(q)"),
						EntryPoints: []scanplan.FindingEntryPoint{{Name: "Mutation.create", Status: "supported_potential"}},
					}},
					AlsoFor: []string{}, Covers: []string{}, StandsOn: []string{}, SameFunction: []string{},
					SuggestedPhase: 4, Rework: scanplan.ReworkNotKnown,
				},
			},
			Files: []scanplan.PlanFile{{Path: "shared/db.ts", SHA256: strings.Repeat("b", 64)}},
		}
		ob, err := scanplan.MarshalPlan(oldPlan)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(plansDir, scanplan.PlanFileName), ob, 0o644); err != nil {
			t.Fatal(err)
		}

		if _, err := scanplan.MakeReplace(scanplan.MakeOptions{FindingsPath: otherSample, PlansDir: plansDir, Name: "multi"}, fixedNow); err != nil {
			t.Fatalf("MakeReplace failed: %v", err)
		}
		next, _, err := scanplan.LoadPlan(plansDir)
		if err != nil {
			t.Fatal(err)
		}
		hasAPIPart := false
		for _, p := range next.Parts {
			if p.ID == "api" {
				hasAPIPart = true
			}
		}
		if !hasAPIPart {
			t.Errorf("expected part \"api\" preserved in plan.Parts, got %+v", next.Parts)
		}
		foundGQL := false
		for _, ep := range next.EntryPoints {
			if ep.Name == "Mutation.create" {
				if ep.Part != "api" || ep.Kind != "graphql" || ep.Worst != scanplan.WorstReview {
					t.Errorf("carried cross-part entry point = %+v, want part=api kind=graphql worst=review", ep)
				}
				foundGQL = true
			}
		}
		if !foundGQL {
			t.Errorf("carried entry point Mutation.create missing from plan.EntryPoints: %+v", next.EntryPoints)
		}
	})

	t.Run("carried application setting never enters plan.EntryPoints", func(t *testing.T) {
		tsSample := sampleFindingsPath(t, "vulnerable-typescript-app")
		plansDir := t.TempDir()
		if _, err := scanplan.Make(scanplan.MakeOptions{FindingsPath: tsSample, PlansDir: plansDir, Name: "vulnerable-typescript-app"}); err != nil {
			t.Fatal(err)
		}
		before, _, err := scanplan.LoadPlan(plansDir)
		if err != nil {
			t.Fatal(err)
		}
		for _, ep := range before.EntryPoints {
			if slices.Contains(ep.Items, "setting:.:application") {
				t.Fatalf("precondition failed: setting:.:application in initial EntryPoints %+v", ep)
			}
		}

		// Replace with python-insecure-app (misses vulnerable-typescript-app's setting:.:application).
		if _, err := scanplan.MakeReplace(scanplan.MakeOptions{FindingsPath: otherSample, PlansDir: plansDir, Name: "vulnerable-typescript-app"}, fixedNow); err != nil {
			t.Fatalf("MakeReplace failed: %v", err)
		}
		next, _, err := scanplan.LoadPlan(plansDir)
		if err != nil {
			t.Fatal(err)
		}
		hasCarriedSetting := false
		for _, it := range next.Items {
			if it.ID == "setting:.:application" {
				hasCarriedSetting = true
			}
		}
		if !hasCarriedSetting {
			t.Fatal("expected setting:.:application to be carried into next.Items")
		}
		for _, ep := range next.EntryPoints {
			if slices.Contains(ep.Items, "setting:.:application") {
				t.Errorf("carried application setting wrongly added to EntryPoints: %+v", ep)
			}
			if ep.Name == "USE /" && ep.Worst != scanplan.WorstNone {
				t.Errorf("USE / wrongly elevated by carried application setting: %+v", ep)
			}
		}
	})
}
