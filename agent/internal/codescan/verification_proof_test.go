package codescan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func proofTestArtifact(t *testing.T, dir string, raw []byte) string {
	t.Helper()
	sum := sha256.Sum256(raw)
	ref := hex.EncodeToString(sum[:])
	if err := os.WriteFile(filepath.Join(dir, ref+".json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return ref
}

func proofTestRecord(t *testing.T, dir string, record any) string {
	t.Helper()
	raw, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	return proofTestArtifact(t, dir, append(raw, '\n'))
}

func TestVerificationCatalogExactArtifact(t *testing.T) {
	dir := t.TempDir()
	ref := proofTestArtifact(t, dir, []byte("exact retained evidence\n"))
	filename := filepath.Join(dir, ref+".json")
	t.Run("exact aggregate byte bound", func(t *testing.T) {
		b := &budget{bytes: maxPairBytes - int64(len("exact retained evidence\n"))}
		catalog, err := openVerificationCatalog(dir, b)
		if err != nil {
			t.Fatal(err)
		}
		defer catalog.Close()
		if ok, err := catalog.artifact(ref); err != nil || !ok || b.bytes != maxPairBytes {
			t.Fatalf("exact bound %v %v %d", ok, err, b.bytes)
		}
		if ok, err := catalog.artifact(ref); err != nil || !ok || b.bytes != maxPairBytes {
			t.Fatalf("repeated bound artifact %v %v %d", ok, err, b.bytes)
		}
	})
	t.Run("one over aggregate byte bound", func(t *testing.T) {
		b := &budget{bytes: maxPairBytes - int64(len("exact retained evidence\n")) + 1}
		catalog, err := openVerificationCatalog(dir, b)
		if err != nil {
			t.Fatal(err)
		}
		defer catalog.Close()
		if ok, err := catalog.artifact(ref); ok || err == nil || !strings.HasPrefix(err.Error(), "size_limit") {
			t.Fatalf("one-over artifact %v %v", ok, err)
		}
	})
	t.Run("one over catalog reference bound", func(t *testing.T) {
		b := &budget{references: maxReferences}
		catalog, err := openVerificationCatalog(dir, b)
		if catalog != nil {
			catalog.Close()
		}
		if err == nil || !strings.HasPrefix(err.Error(), "size_limit") {
			t.Fatalf("one-over catalog %v", err)
		}
	})
	t.Run("digest mismatch", func(t *testing.T) {
		if err := os.WriteFile(filename, []byte("substituted evidence\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		catalog, err := openVerificationCatalog(dir, new(budget))
		if err != nil {
			t.Fatal(err)
		}
		defer catalog.Close()
		if ok, err := catalog.artifact(ref); ok || err != nil {
			t.Fatalf("substituted artifact %v %v", ok, err)
		}
	})
	t.Run("symlink", func(t *testing.T) {
		if err := os.Remove(filename); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(t.TempDir(), filename); err != nil {
			t.Fatal(err)
		}
		catalog, err := openVerificationCatalog(dir, new(budget))
		if err != nil {
			t.Fatal(err)
		}
		defer catalog.Close()
		if ok, err := catalog.artifact(ref); ok || err == nil || errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unsafe artifact %v %v", ok, err)
		}
	})
}

func TestVerificationDependencyTreeAndExecution(t *testing.T) {
	beforeRef, afterRef := strings.Repeat("a", 64), strings.Repeat("b", 64)
	before := Pins{RepositoryID: nonempty("repo"), Revision: nonempty(strings.Repeat("a", 40)), Tree: nonempty(strings.Repeat("b", 40))}
	after := Pins{RepositoryID: nonempty("repo"), Revision: nonempty(strings.Repeat("c", 40)), Tree: nonempty(strings.Repeat("d", 40))}
	for _, tc := range []struct {
		name, finalTree, finalRun, workflow string
		finalScope                          []string
		auditPin, acceptancePin             string
		wantHolds                           bool
	}{
		{"complete", *after.Tree, "run-final", "combined", []string{"all_dependencies", "production"}, afterRef, afterRef, false},
		{"wrong tree", *before.Tree, "run-final", "combined", []string{"all_dependencies", "production"}, afterRef, afterRef, true},
		{"replayed execution", *after.Tree, "run-base", "combined", []string{"all_dependencies", "production"}, afterRef, afterRef, true},
		{"missing production", *after.Tree, "run-final", "combined", []string{"all_dependencies"}, afterRef, afterRef, true},
		{"reissued audit", *after.Tree, "run-final", "combined", []string{"all_dependencies", "production"}, beforeRef, afterRef, true},
		{"reissued acceptance", *after.Tree, "run-final", "combined", []string{"all_dependencies", "production"}, afterRef, beforeRef, true},
		{"explicit source only", *after.Tree, "run-final", "source_only", []string{"all_dependencies", "production"}, afterRef, afterRef, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			record := func(phase, captureRef, runID, revision, tree string, scopes []string, open []string) string {
				auditPin, acceptancePin := captureRef, captureRef
				if phase == "final" {
					auditPin, acceptancePin = tc.auditPin, tc.acceptancePin
				}
				return proofTestDependency(t, dir, phase, captureRef, auditPin, acceptancePin, runID, revision, tree, scopes, open)
			}
			baseline := record("integrated", beforeRef, "run-base", *before.Revision, *before.Tree, []string{"all_dependencies", "production"}, []string{"dependency-a"})
			candidate := record("final", afterRef, tc.finalRun, *after.Revision, tc.finalTree, tc.finalScope, []string{})
			catalog, err := openVerificationCatalog(dir, new(budget))
			if err != nil {
				t.Fatal(err)
			}
			defer catalog.Close()
			obj := verificationObjective{RepositoryID: "repo", Workflow: tc.workflow}
			result, err := verifyDependency(catalog, []string{baseline, candidate}, obj, "final", beforeRef, afterRef, before, after)
			if err != nil || (len(result.Holds) != 0) != tc.wantHolds {
				t.Fatalf("dependency proof holds %v, err %v", result.Holds, err)
			}
			if tc.workflow == "source_only" && len(result.Refs) != 0 {
				t.Fatal("source-only claimed dependency results")
			}
		})
	}
}

func TestVerificationCatalogKindsAndRecordLimit(t *testing.T) {
	t.Run("wrong kind does not invalidate matching reference", func(t *testing.T) {
		dir := t.TempDir()
		ref := proofTestRecord(t, dir, map[string]string{
			"kind": "audit_acceptance", "audit_sha256": strings.Repeat("a", 64), "capture_ref": strings.Repeat("b", 64),
			"phase": "final", "reviewer": "reviewer",
		})
		catalog, err := openVerificationCatalog(dir, new(budget))
		if err != nil {
			t.Fatal(err)
		}
		defer catalog.Close()
		if ok, err := catalog.read(ref, "behavior", new(verificationBehavior)); ok || err != nil {
			t.Fatalf("wrong-kind record resolved %v %v", ok, err)
		}
		var acceptance verificationAuditAcceptance
		if ok, err := catalog.read(ref, "audit_acceptance", &acceptance); !ok || err != nil || acceptance.Phase != "final" {
			t.Fatalf("accepted catalog reference %v %v %q", ok, err, acceptance.Phase)
		}
	})
	t.Run("oversized typed record preflights the byte limit", func(t *testing.T) {
		dir := t.TempDir()
		ref := strings.Repeat("b", 64)
		path := filepath.Join(dir, ref+".json")
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(path, maxRequest+1); err != nil {
			t.Fatal(err)
		}
		b := new(budget)
		catalog, err := openVerificationCatalog(dir, b)
		if err != nil {
			t.Fatal(err)
		}
		defer catalog.Close()
		if ok, err := catalog.read(ref, "objective", new(verificationObjective)); ok || err == nil ||
			!strings.HasPrefix(err.Error(), "size_limit:") || b.bytes != 0 {
			t.Fatalf("oversized record resolved %v %v, read %d bytes", ok, err, b.bytes)
		}
	})
	t.Run("empty attachment", func(t *testing.T) {
		dir := t.TempDir()
		ref := proofTestArtifact(t, dir, nil)
		catalog, err := openVerificationCatalog(dir, new(budget))
		if err != nil {
			t.Fatal(err)
		}
		defer catalog.Close()
		if ok, err := catalog.artifact(ref); ok || err != nil {
			t.Fatalf("empty attachment resolved %v %v", ok, err)
		}
	})
}

func TestVerificationResidualFieldsWithExpiry(t *testing.T) {
	base := verificationDisposition{
		Decision: "residual", WorkID: "sc-" + strings.Repeat("a", 64), ComparisonID: "scmp-" + strings.Repeat("b", 64),
		BeforeRef: strings.Repeat("c", 64), AfterRef: strings.Repeat("d", 64), Reviewer: "reviewer",
		BehaviorRefs: []string{}, Owner: "owner", Reason: "reason", Scope: "scope",
		ExpiresAt: "2027-01-01T00:00:00Z", ReviewTrigger: "review", TriggerCheckedAt: "2026-12-13T00:00:00Z",
	}
	if !base.valid() {
		t.Fatal("valid residual rejected")
	}
	for _, mutate := range []func(*verificationDisposition){
		func(d *verificationDisposition) { d.ReviewTrigger = "control\ncharacter" },
		func(d *verificationDisposition) { d.ReviewTrigger = strings.Repeat("a", 1025) },
		func(d *verificationDisposition) { d.TriggerCheckedAt = "invalid" },
		func(d *verificationDisposition) { d.ExpiresAt = "invalid" },
	} {
		d := base
		mutate(&d)
		if d.valid() {
			t.Errorf("invalid residual accepted: %+v", d)
		}
	}
}

func TestVerificationOptionalCatalogPins(t *testing.T) {
	capture := map[string]any{
		"kind": "capture", "repository_id": "repo", "run_id": "run", "revision": "rev", "tree": "tree",
		"findings_sha256": "findings", "manifest_sha256": "manifest", "scanner_sha256": "scanner",
		"scope_sha256": "scope", "inputs_sha256": "inputs", "objective_sha256": "objective",
	}
	for _, tc := range []struct {
		name, key string
		value     any
		want      bool
	}{
		{"omitted", "", nil, true},
		{"final", "purpose", "final", true},
		{"unknown purpose", "purpose", "repair", false},
		{"empty purpose", "purpose", "", false},
		{"null purpose", "purpose", nil, false},
		{"invalid predecessor", "prior_ref", "bad", false},
		{"empty predecessor", "prior_ref", "", false},
		{"null predecessor", "prior_ref", nil, false},
		{"review instant", "review_at", "2026-12-13T00:00:00.123456780Z", true},
		{"empty review instant", "review_at", "", false},
		{"null review instant", "review_at", nil, false},
		{"excess review precision", "review_at", "2026-12-13T00:00:00.1234567800Z", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.key != "" {
				capture[tc.key] = tc.value
				defer delete(capture, tc.key)
			}
			ref := proofTestRecord(t, dir, capture)
			catalog, err := openVerificationCatalog(dir, new(budget))
			if err != nil {
				t.Fatal(err)
			}
			defer catalog.Close()
			if ok, err := catalog.read(ref, "capture", new(verificationCapture)); err != nil || ok != tc.want {
				t.Fatalf("capture record resolved %t, want %t, err %v", ok, tc.want, err)
			}
		})
	}
}

func proofTestDependency(t *testing.T, dir, phase, captureRef, auditPin, acceptancePin, runID, revision, tree string, scopes, open []string) string {
	t.Helper()
	body := proofTestArtifact(t, dir, []byte("existing "+phase+" audit receipt"))
	auditRef := proofTestRecord(t, dir, map[string]any{
		"kind": "audit_result", "capture_ref": auditPin, "run_id": runID, "repository_id": "repo",
		"revision": revision, "tree": tree, "scopes": scopes, "open_work_ids": open, "result_sha256": body,
	})
	acceptanceRef := proofTestRecord(t, dir, map[string]any{
		"kind": "audit_acceptance", "capture_ref": acceptancePin, "audit_sha256": auditRef, "phase": phase, "reviewer": "independent-audit-reviewer",
	})
	return proofTestRecord(t, dir, map[string]any{
		"kind": "dependency", "phase": phase, "capture_ref": captureRef, "repository_id": "repo",
		"revision": revision, "tree": tree, "scopes": scopes, "open_work_ids": open,
		"reviewer": "independent-audit-reviewer", "audit_sha256": auditRef, "acceptance_sha256": acceptanceRef,
	})
}

func TestVerificationAuditRunUniquenessAcrossRetainedCaptures(t *testing.T) {
	oldRef, beforeRef, afterRef := strings.Repeat("a", 64), strings.Repeat("b", 64), strings.Repeat("c", 64)
	pin := Pins{RepositoryID: nonempty("repo"), Revision: nonempty(strings.Repeat("d", 40)), Tree: nonempty(strings.Repeat("e", 40))}
	scopes := []string{"all_dependencies", "production"}
	for _, tc := range []struct {
		name, retainedPhase, retainedRun string
		contradiction, wantReplay        bool
	}{
		{"retained integrated replay", "integrated", "candidate", false, true},
		{"retained final replay", "final", "candidate", false, true},
		{"fresh accepted candidate", "final", "old", false, false},
		{"contradictory older records", "integrated", "old", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write := func(phase, ref, run string, open []string) string {
				return proofTestDependency(t, dir, phase, ref, ref, ref, run, *pin.Revision, *pin.Tree, scopes, open)
			}
			old := write(tc.retainedPhase, oldRef, tc.retainedRun, []string{})
			before := write("integrated", beforeRef, "baseline", []string{})
			after := write("final", afterRef, "candidate", []string{})
			refs := []string{after, before, old}
			if tc.contradiction {
				refs = append(refs, write(tc.retainedPhase, oldRef, tc.retainedRun, []string{"contradicts-first"}))
			}
			catalog, err := openVerificationCatalog(dir, new(budget))
			if err != nil {
				t.Fatal(err)
			}
			defer catalog.Close()
			obj := verificationObjective{RepositoryID: "repo", Workflow: "combined"}
			req := VerificationRequest{CaptureRefs: []string{oldRef, beforeRef, afterRef}, DependencyRefs: refs}
			captures := []boundCapture{{pin: pin}, {pin: pin}, {pin: pin}}
			evidence, err := loadVerificationDependencyEvidence(catalog, req, obj, captures)
			if err != nil {
				t.Fatal(err)
			}
			oldPhase := verificationAuditPhase{oldRef, tc.retainedPhase}
			if (len(evidence.replayed) != 0) != tc.wantReplay || evidence.replayed[oldPhase] != tc.contradiction {
				t.Fatalf("unexpected replay checks %v", evidence.replayed)
			}
			result := evidence.result(obj.Workflow, "final", beforeRef, afterRef)
			if (len(result.Holds) > 0) != (tc.wantReplay && !tc.contradiction) {
				t.Fatalf("latest proof holds %v", result.Holds)
			}
		})
	}
}

func TestVerificationObjectiveReviewInstantSyntax(t *testing.T) {
	baseline := strings.Repeat("a", 64)
	o := verificationObjective{
		RepositoryID: "repo", Workflow: "source_only", BaselineRef: baseline,
		ObjectiveSHA256: strings.Repeat("b", 64), ScopeSHA256: strings.Repeat("c", 64),
		CaptureRefs: []string{baseline, strings.Repeat("d", 64)}, Work: []verificationWork{},
	}
	for _, tc := range []struct {
		name, instant string
		want          bool
	}{
		{"UTC", "2026-12-13T00:00:00Z", true},
		{"offset and fraction", "2026-12-13T00:00:00.125-05:00", true},
		{"nine digits including trailing zero", "2026-12-13T00:00:00.123456780Z", true},
		{"tenth digit", "2026-12-13T00:00:00.1234567801Z", false},
		{"tenth digit zero", "2026-12-13T00:00:00.1234567800Z", false},
		{"empty", "", false},
		{"comma fraction", "2026-12-13T00:00:00,125Z", false},
		{"single digit hour", "2026-12-13T0:00:00Z", false},
		{"offset hour 24", "2026-12-13T00:00:00+24:00", false},
		{"offset minute 60", "2026-12-13T00:00:00+00:60", false},
		{"invalid date", "2026-11-31T00:00:00Z", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o.ReviewAt = tc.instant
			if valid := o.valid(); valid != tc.want {
				t.Fatalf("objective review_at %q valid %t, want %t", tc.instant, valid, tc.want)
			}
		})
	}
}

func TestVerificationCatalogLookupBudget(t *testing.T) {
	dir := t.TempDir()
	typed := proofTestRecord(t, dir, map[string]string{
		"kind": "audit_acceptance", "audit_sha256": strings.Repeat("a", 64), "capture_ref": strings.Repeat("b", 64),
		"phase": "final", "reviewer": "reviewer",
	})
	opaque := proofTestArtifact(t, dir, []byte("opaque"))
	missing := strings.Repeat("c", 64)
	for _, tc := range []struct {
		name, ref string
		typed     bool
		want      bool
	}{
		{"cached record", typed, true, true},
		{"cached artifact", opaque, false, true},
		{"missing record", missing, true, false},
		{"missing artifact", missing, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := new(budget)
			c, err := openVerificationCatalog(dir, b)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			lookup := func() (bool, error) {
				if tc.typed {
					return c.read(tc.ref, "audit_acceptance", new(verificationAuditAcceptance))
				}
				return c.artifact(tc.ref)
			}
			if ok, err := lookup(); err != nil || ok != tc.want {
				t.Fatalf("initial lookup = %v, %v, want %v", ok, err, tc.want)
			}
			b.references = maxReferences - 1
			if ok, err := lookup(); err != nil || ok != tc.want || b.references != maxReferences {
				t.Errorf("exact-fit lookup = %v, %v, charge %d, want %v and %d", ok, err, b.references, tc.want, maxReferences)
			}
			if ok, err := lookup(); ok || err == nil || !strings.HasPrefix(err.Error(), "size_limit:") {
				t.Errorf("one-over lookup = %v, %v, want size_limit", ok, err)
			}
		})
	}
}

func TestVerificationNestedAuditReferenceBudget(t *testing.T) {
	const resolutionCost = 14 // Two four-lookup paths, two scopes per wrapper, two scopes on the first Audit result read.
	dir := t.TempDir()
	captureRef := strings.Repeat("a", 64)
	pin := Pins{RepositoryID: nonempty("repo"), Revision: nonempty(strings.Repeat("b", 40)), Tree: nonempty(strings.Repeat("c", 40))}
	ref := proofTestDependency(t, dir, "integrated", captureRef, captureRef, captureRef, "audit-run", *pin.Revision, *pin.Tree,
		[]string{"all_dependencies", "production"}, []string{})
	raw, err := os.ReadFile(filepath.Join(dir, ref+".json"))
	if err != nil {
		t.Fatal(err)
	}
	// Distinct wrapper digests resolve a shared result, acceptance and artifact.
	second := proofTestArtifact(t, dir, append(raw, '\n'))
	req := VerificationRequest{CaptureRefs: []string{captureRef}, DependencyRefs: []string{ref, second}}
	obj := verificationObjective{RepositoryID: "repo", Workflow: "combined"}
	for _, remaining := range []int{resolutionCost, resolutionCost - 1} {
		t.Run(fmt.Sprint(remaining), func(t *testing.T) {
			b := new(budget)
			c, err := openVerificationCatalog(dir, b)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			b.references = maxReferences - remaining
			evidence, err := loadVerificationDependencyEvidence(c, req, obj, []boundCapture{{pin: pin}})
			if remaining == resolutionCost {
				for range 2 {
					result := evidence.result("combined", "batch", captureRef, "")
					if len(result.Holds) != 1 || result.Holds[0].Reason != "integrated_dependency_handoff_required" {
						t.Fatalf("ambiguous wrappers selected an Audit proof: %v", result)
					}
				}
				if err != nil || b.references != maxReferences {
					t.Fatalf("exact-fit nested resolution = %v, charge %d, want %d", err, b.references, maxReferences)
				}
			} else if err == nil || !strings.HasPrefix(err.Error(), "size_limit:") {
				t.Fatalf("one-over nested resolution = %v, want size_limit", err)
			}
		})
	}
}

func verifyDependency(c *verificationCatalog, refs []string, objective verificationObjective, mode, beforeRef, afterRef string, before, after Pins) (verificationDependencyResult, error) {
	req := VerificationRequest{CaptureRefs: []string{beforeRef, afterRef}, DependencyRefs: refs}
	evidence, err := loadVerificationDependencyEvidence(c, req, objective, []boundCapture{{pin: before}, {pin: after}})
	return evidence.result(objective.Workflow, mode, beforeRef, afterRef), err
}
