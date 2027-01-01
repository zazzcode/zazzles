package scanplan_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
	"github.com/zazzcode/zazzles/agent/internal/scanplan"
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
		Files:          fixturePlanFiles(),
		Entries:        fixturePlanEntries(),
		Homes:          fixturePlanHomes(),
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

func fixturePlanFiles() []codescan.PlanFile {
	return []codescan.PlanFile{
		{Path: "lib/hash.ts", SHA256: scanplan.SHA256([]byte("hash-content"))},
		{Path: "routes/login.ts", SHA256: scanplan.SHA256([]byte("login-content"))},
		{Path: "routes/other.ts", SHA256: scanplan.SHA256([]byte("other-content"))},
		{Path: "routes/r1.ts", SHA256: scanplan.SHA256([]byte("r1-content"))},
		{Path: "routes/r2.ts", SHA256: scanplan.SHA256([]byte("r2-content"))},
		{Path: "routes/r3.ts", SHA256: scanplan.SHA256([]byte("r3-content"))},
	}
}

func fixturePlanEntries() []codescan.PlanEntry {
	return []codescan.PlanEntry{
		{ID: "e-login", Kind: "http", Name: "POST /login", File: "routes/login.ts", Line: 10},
		{ID: "e-other", Kind: "http", Name: "GET /other", File: "routes/other.ts", Line: 10},
		{ID: "e-r1", Kind: "http", Name: "GET /r1", File: "routes/r1.ts", Line: 10},
		{ID: "e-r2", Kind: "http", Name: "GET /r2", File: "routes/r2.ts", Line: 10},
		{ID: "e-r3", Kind: "http", Name: "GET /r3", File: "routes/r3.ts", Line: 10},
	}
}

func fixturePlanHomes() []codescan.PlanHome {
	return []codescan.PlanHome{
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
	}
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
