package codescan

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestVerificationIndependentBehaviorProof(t *testing.T) {
	beforeRef, afterRef := strings.Repeat("a", 64), strings.Repeat("b", 64)
	before := Pins{Revision: nonempty(strings.Repeat("a", 40)), Tree: nonempty(strings.Repeat("b", 40))}
	after := Pins{Revision: nonempty(strings.Repeat("c", 40)), Tree: nonempty(strings.Repeat("d", 40))}
	workID := "sc-" + strings.Repeat("c", 64)
	caller := verificationCaller{Caller: "handler-a", Assertions: []verificationAssertion{{
		AssertionID: "normal", Expectation: "require-control", Harness: "app-test-v1", Test: "normal-call",
		Discriminating: true, BeforeResult: "baseline-observed", AfterResult: "candidate-observed",
	}}}
	work := verificationWork{WorkID: workID, Ticket: "T-1", Callers: []verificationCaller{caller}}
	for _, tc := range []struct {
		name   string
		change func(map[string]any)
		want   bool
	}{
		{name: "concrete observation", want: true},
		{name: "unrelated test", change: func(b map[string]any) { b["test"] = "unrelated" }},
		{name: "stale tree", change: func(b map[string]any) { b["after"].(map[string]any)["tree"] = *before.Tree }},
		{name: "skipped", change: func(b map[string]any) { b["after"].(map[string]any)["skips"] = 1 }},
		{name: "empty", change: func(b map[string]any) { b["after"].(map[string]any)["executions"] = 0 }},
		{name: "omitted zero", change: func(b map[string]any) { delete(b["before"].(map[string]any), "setup_exit") }},
		{name: "null zero", change: func(b map[string]any) { b["before"].(map[string]any)["teardown_exit"] = nil }},
		{name: "aliased field", change: func(b map[string]any) {
			side := b["after"].(map[string]any)
			side["Setup_Exit"] = side["setup_exit"]
			delete(side, "setup_exit")
		}},
		{name: "self-asserted pass", change: func(b map[string]any) { b["passed"] = true }},
		{name: "missing artifact", change: func(b map[string]any) { b["artifact_sha256"] = strings.Repeat("f", 64) }},
		{name: "stale run", change: func(b map[string]any) { b["after"].(map[string]any)["capture_ref"] = beforeRef }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			artifact := proofTestArtifact(t, dir, []byte("retained individual execution transcript\n"))
			observation := func(ref string, pins Pins, result string) map[string]any {
				return map[string]any{"capture_ref": ref, "revision": *pins.Revision, "tree": *pins.Tree,
					"result": result, "expected_result": result, "exit": 0, "expected_exit": 0,
					"executions": 1, "skips": 0, "setup_exit": 0, "teardown_exit": 0}
			}
			record := map[string]any{
				"kind": "behavior", "work_id": workID, "caller": caller.Caller, "assertion_id": "normal",
				"expectation": "require-control", "test": "normal-call", "harness": "app-test-v1",
				"reviewer": "independent-reviewer", "artifact_sha256": artifact,
				"before": observation(beforeRef, before, "baseline-observed"),
				"after":  observation(afterRef, after, "candidate-observed"),
			}
			if tc.change != nil {
				tc.change(record)
			}
			raw, err := json.Marshal(record)
			if err != nil {
				t.Fatal(err)
			}
			ref := proofTestArtifact(t, dir, append(raw, '\n'))
			catalog, err := openVerificationCatalog(dir, new(budget))
			if err != nil {
				t.Fatal(err)
			}
			defer catalog.Close()
			proofs, err := loadVerificationProofs(catalog, []string{ref}, nil)
			if err != nil {
				t.Fatal(err)
			}
			refs, ok := proofs.behavior(work, caller.Caller, beforeRef, afterRef, before, after)
			if ok != tc.want || ok && (len(refs) != 1 || refs[0] != ref) {
				t.Fatalf("proof covered %v with %d refs, want %v", ok, len(refs), tc.want)
			}
			if _, ok := proofs.behavior(work, "handler-absent", beforeRef, afterRef, before, after); ok {
				t.Fatal("uninventoried caller received proof")
			}
		})
	}
}

func TestVerificationDispositionReviewInstant(t *testing.T) {
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	work, comparison := "sc-"+strings.Repeat("c", 64), "scmp-"+strings.Repeat("d", 64)
	for _, tc := range []struct {
		name, expiry, trigger, checked, review string
		want                                   bool
	}{
		{"valid interval", "2026-12-14T00:00:00Z", "", "", "2026-12-13T00:00:00Z", true},
		{"precise offset trigger", "", "review", "2026-12-13T19:00:00.123456780-05:00", "2026-12-14T00:00:00.123456780Z", true},
		{"precise expiry", "2026-12-14T00:00:00.123456790Z", "", "", "2026-12-14T00:00:00.123456780Z", true},
		{"past trigger truncated to review", "", "review", "2026-12-14T00:00:00.1234567801Z", "2026-12-14T00:00:00.1234567809Z", false},
		{"trigger tenth digit", "", "review", "2026-12-14T00:00:00.1234567801Z", "2026-12-14T00:00:00.123456780Z", false},
		{"review tenth digit", "", "review", "2026-12-14T00:00:00.123456780Z", "2026-12-14T00:00:00.1234567801Z", false},
		{"expiry tenth digit", "2026-12-14T00:00:00.1234567901Z", "", "", "2026-12-14T00:00:00.123456780Z", false},
		{"expiry is exclusive", "2026-12-14T00:00:00Z", "", "", "2026-12-14T00:00:00Z", false},
		{"trigger checked", "", "dependency-migration", "2026-12-14T00:00:00Z", "2026-12-14T00:00:00Z", true},
		{"trigger same instant", "", "dependency-migration", "2026-12-13T19:00:00-05:00", "2026-12-14T00:00:00Z", true},
		{"trigger unchecked", "", "dependency-migration", "", "2026-12-14T00:00:00Z", false},
		{"trigger stale", "", "dependency-migration", "2026-12-13T00:00:00Z", "2026-12-14T00:00:00Z", false},
		{"trigger malformed instant", "", "dependency-migration", "2026-12-14", "2026-12-14T00:00:00Z", false},
		{"missing trigger and expiry", "", "", "", "2026-12-14T00:00:00Z", false},
		{"expired despite trigger", "2026-12-13T00:00:00Z", "later", "2026-12-14T00:00:00Z", "2026-12-14T00:00:00Z", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			record := map[string]any{
				"kind": "disposition", "decision": "residual", "work_id": work,
				"comparison_id": comparison, "before_ref": a, "after_ref": b,
				"reviewer": "independent-reviewer", "behavior_refs": []string{},
				"owner": "maintainer", "reason": "tracked risk", "scope": "caller-a",
			}
			for key, value := range map[string]string{
				"review_trigger": tc.trigger, "trigger_checked_at": tc.checked, "expires_at": tc.expiry,
			} {
				if value != "" {
					record[key] = value
				}
			}
			ref := proofTestRecord(t, dir, record)
			catalog, err := openVerificationCatalog(dir, new(budget))
			if err != nil {
				t.Fatal(err)
			}
			defer catalog.Close()
			proofs, err := loadVerificationProofs(catalog, nil, []string{ref})
			if err != nil {
				t.Fatal(err)
			}
			_, ok := proofs.disposition("residual", work, "", comparison, a, b, nil, tc.review)
			if ok != tc.want {
				t.Fatalf("residual applies %v, want %v", ok, tc.want)
			}
			if _, ok := proofs.disposition("residual", work, "", comparison, b, a, nil, tc.review); ok {
				t.Fatal("residual accepted reversed execution pins")
			}
		})
	}
}

func TestVerificationDispositionBindsExactProof(t *testing.T) {
	dir := t.TempDir()
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	work, comparison := "sc-"+strings.Repeat("c", 64), "scmp-"+strings.Repeat("d", 64)
	artifact := strings.Repeat("e", 64)
	record := map[string]any{
		"kind": "disposition", "decision": "accept_repair", "work_id": work, "caller": "caller-a",
		"comparison_id": comparison, "before_ref": a, "after_ref": b,
		"reviewer": "independent-reviewer", "behavior_refs": []string{artifact},
	}
	ref := proofTestRecord(t, dir, record)
	catalog, err := openVerificationCatalog(dir, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	defer catalog.Close()
	proofs, err := loadVerificationProofs(catalog, nil, []string{ref})
	if err != nil {
		t.Fatal(err)
	}
	review := "2026-12-14T00:00:00Z"
	got, ok := proofs.disposition("accept_repair", work, "caller-a", comparison, a, b, []string{artifact}, review)
	if !ok || got.Ref != ref {
		t.Fatalf("exact proof disposition held: %t", ok)
	}
	for _, proof := range [][]string{nil, {strings.Repeat("f", 64)}} {
		if _, ok := proofs.disposition("accept_repair", work, "caller-a", comparison, a, b, proof, review); ok {
			t.Fatal("substituted behavior accepted")
		}
	}
}

func TestVerificationBehaviorUsesExpectedProtectedOutcome(t *testing.T) {
	const beforeRef, afterRef = "protected-before", "candidate"
	before := Pins{Revision: nonempty("base"), Tree: nonempty("base-tree")}
	after := Pins{Revision: nonempty("candidate"), Tree: nonempty("candidate-tree")}
	assertion := verificationAssertion{AssertionID: "control", Expectation: "deny", Harness: "fixture", Test: "check",
		BeforeResult: "allowed", BeforeExit: 0, AfterResult: "denied", AfterExit: 1, Discriminating: true}
	work := verificationWork{WorkID: "work", Callers: []verificationCaller{{Caller: "caller", Assertions: []verificationAssertion{assertion}}}}
	proof := verificationBehavior{Ref: "behavior", Expectation: assertion.Expectation, Harness: assertion.Harness, Test: assertion.Test,
		Before: verificationExecution{CaptureRef: beforeRef, Revision: *before.Revision, Tree: *before.Tree, Executions: 1},
		After: verificationExecution{CaptureRef: afterRef, Revision: *after.Revision, Tree: *after.Tree,
			Result: "denied", ExpectedResult: "denied", Exit: 1, ExpectedExit: 1, Executions: 1},
	}
	for _, tc := range []struct {
		name, result      string
		exit              int
		repair, retention bool
	}{
		{"repair", "allowed", 0, true, false},
		{"retention", "denied", 1, false, true},
		{"wrong retained exit", "denied", 0, false, false},
		{"unrelated result", "error", 1, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			record := proof
			record.Before.Result, record.Before.ExpectedResult = tc.result, tc.result
			record.Before.Exit, record.Before.ExpectedExit = tc.exit, tc.exit
			p := verificationProofs{behaviors: map[behaviorKey]verificationBehavior{
				{work.WorkID, "caller", assertion.AssertionID, beforeRef, afterRef}: record,
			}}
			_, repair, _ := p.behaviorFor(work, "caller", beforeRef, afterRef, before, after, false)
			_, retention, _ := p.behaviorFor(work, "caller", beforeRef, afterRef, before, after, true)
			if repair != tc.repair || retention != tc.retention {
				t.Fatalf("repair=%t retention=%t, want %t and %t", repair, retention, tc.repair, tc.retention)
			}
		})
	}
}
