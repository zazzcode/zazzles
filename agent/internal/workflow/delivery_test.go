package workflow

import "testing"

func TestDraftDeliveryRecovery(t *testing.T) {
	s := fixture(t)
	base, head := "0123456789012345678901234567890123456789", "fedcba0987654321098765432109876543210987"
	intent := DraftIntent{DraftPayload: DraftPayload{Repository: "fixture/project", BaseRef: "stage", Base: base, Branch: "repair/parser", Head: head,
		Body: testDigest("reviewed draft"), Title: "Repair parser", Files: []string{"worker/lock"}}, Findings: []string{"parser"}}
	pin := intent.digest()
	proof := DraftPackageProof{Base: base, Head: head, BaseTree: base, HeadTree: head, Paths: intent.Files}
	proof.PayloadSHA256, proof.PathsSHA256 = proof.digests(intent.DraftPayload)
	review := DraftReview{Intent: intent, Package: proof, Verdict: "ready", Evidence: testDigest("review")}
	s.deny("reviewer", "draft-review", "", review, "verified")
	s.state.Items["parser"].Disposition = "verified"
	s.state.Items["parser"].Candidate = DigestRevision(head)
	mismatch := review
	mismatch.Package.Base = head
	if err := s.state.reviewDraft(mismatch); err == nil {
		t.Fatal("draft review accepted a foreign packaged diff")
	}
	if err := s.state.reviewDraft(review); err != nil {
		t.Fatal(err)
	}
	observed := HostObservation{Repository: intent.Repository, BaseRef: intent.BaseRef, Base: intent.Base, BranchRef: intent.Branch,
		Branch: "absent", Draft: "absent"}
	if decision := s.state.DraftNext(pin, observed); decision.Action != "hold" {
		t.Fatal("draft review granted publication")
	}
	if err := s.state.approveDraft(DraftApproval{Digest: pin, Evidence: testDigest("operator authorization")}); err != nil {
		t.Fatal(err)
	}
	if decision := s.state.DraftNext(pin, observed); decision.Action != "create_branch" {
		t.Fatalf("%+v", decision)
	}
	inconsistent := observed
	inconsistent.IsDraft = true
	if decision := s.state.DraftNext(pin, inconsistent); decision.Action != "hold" {
		t.Fatal("contradictory host observation permitted branch creation")
	}
	// The reply is lost after the provider created the branch.
	observed.Branch, observed.BranchHead = "found", head
	if decision := s.state.DraftNext(pin, observed); decision.Action != "create_draft" {
		t.Fatalf("%+v", decision)
	}
	// The reply is lost after draft creation too. The next inspection verifies exact readback.
	copy := intent.DraftPayload
	observed.Draft, observed.OpenDraft, observed.IsDraft = "found", &copy, true
	if decision := s.state.DraftNext(pin, observed); decision.Action != "verified" {
		t.Fatalf("%+v", decision)
	}
	copy.Body = testDigest("unexpected edit")
	if decision := s.state.DraftNext(pin, observed); decision.Action != "hold" {
		t.Fatal("edited hosted body was accepted")
	}
	observed.OpenDraft = nil
	observed.Draft = "unknown"
	if decision := s.state.DraftNext(pin, observed); decision.Action != "hold" {
		t.Fatal("failed lookup permitted a new draft")
	}
}
