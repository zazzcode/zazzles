package control

import "testing"

func proof(ids ...string) *Proof {
	p := &Proof{Commit: oid("2"), Tree: oid("3"), Comparison: h("a"), Cleared: ids, Behavior: map[string]Pair{}}
	for _, id := range ids {
		p.Behavior[id] = Pair{measured(oid("1"), "200", "404"), measured(oid("2"), "200", "404")}
	}
	p.Receipt = wire(map[string]any{"qualified": true, "cleared": ids})
	p.Comparison = sum(p.Receipt)
	return p
}
func TestCombinedProof(t *testing.T) {
	s := start(baseline())
	for _, id := range []string{"a", "b"} {
		p := proposal(id)
		if id == "a" {
			p.Plan.Paths = []string{"package-lock.json"}
		}
		accept(t, s, p)
		sub := s.Items[id].Subject
		for _, k := range []string{"review", "dispatch", "observe"} {
			accept(t, s, step(k, id, sub))
		}
		v := step("verify", id, sub)
		v.Proof = proof(id)
		accept(t, s, v)
	}
	if s.Complete {
		t.Fatal("individual checks counted as combined")
	}
	a := Action{Kind: "finish", IDs: []string{"a", "b"}, Proof: proof("a")}
	deny(t, s, a)
	a.Proof = proof("a", "b")
	delete(a.Proof.Behavior, "b")
	deny(t, s, a)
	a.Proof = proof("a", "b")
	accept(t, s, a)
	if !s.Complete || s.Delivery != nil {
		t.Fatal("final result should be local")
	}
}
func TestPublicationReadback(t *testing.T) {
	p := &Packet{Destination: "org/repo", Branch: "repair", Base: "stage", BaseSHA: oid("1"), Head: oid("2"), Body: h("4"), Paths: []string{"package-lock.json"}}
	s := start(baseline())
	s.Complete = true
	s.Final = proof("a", "b")
	a := Action{Kind: "packet", IDs: []string{"a", "b"}, Packet: p}
	accept(t, s, a)
	if s.Preflight(Host{}) != "hold" {
		t.Fatal("ungranted")
	}
	a.Packet = nil
	a.Subject = s.Delivery.Subject
	a.Reason = "exact packet"
	for _, kind := range []string{"review-packet", "grant-packet"} {
		a.Kind = kind
		accept(t, s, a)
	}
	host := Host{Observed: true, Destination: p.Destination, Branch: p.Branch, Base: p.Base, BaseSHA: p.BaseSHA}
	if s.Preflight(host) != "hold" {
		t.Fatal("missing lookups treated as absent")
	}
	host.RefStatus, host.DraftStatus = "absent", "absent"
	var refs, drafts int
	for i := 0; i < 5; i++ {
		switch s.Preflight(host) {
		case "create-branch":
			refs++
			host.RefStatus = "present"
			host.Ref = p.Head
		case "create-draft":
			drafts++
			host.DraftStatus = "present"
			host.Draft = p
		case "verified-readback":
			if i < 2 {
				t.Fatal("early readback")
			}
		default:
			t.Fatal("unexpected hold")
		}
	}
	if refs != 1 || drafts != 1 {
		t.Fatal("duplicated effect")
	}
	host.Ref = ""
	if s.Preflight(host) != "hold" {
		t.Fatal("inconsistent host")
	}
}

func TestProofRequiresRecordedEvidence(t *testing.T) {
	s := start(baseline())
	s.Items["b"].Plan = proposal("b").Plan
	p := proof("b")
	p.Receipt = nil
	if s.verify(Action{IDs: []string{"b"}, Proof: p}) == nil {
		t.Fatal("absent receipt")
	}
}
