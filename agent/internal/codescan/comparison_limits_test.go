package codescan

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestComparisonWideInvocationBudget(t *testing.T) {
	before := comparisonFixtureCapture(t, "before")
	first := before.items[0]
	const wide = 512
	const findings = 256
	inv := before.index.invocations[first.InvocationContextID]
	for n := range wide {
		proof := inv.Inputs[0]
		proof.Role, proof.Parameter = "observed.input", fmt.Sprintf("arg%d", n)
		inv.Inputs = append(inv.Inputs, proof)
	}
	before.index.invocations[inv.ID] = inv
	var template scanClaim
	for _, claim := range before.manifest.Claims {
		if claim.FindingID == first.FindingID {
			template = claim
		}
	}
	before.items = slices.Repeat([]Item{first}, findings)
	before.manifest.Claims = slices.Repeat([]scanClaim{template}, findings)
	for n := range before.items {
		before.items[n].FindingID = fmt.Sprintf("finding:manual:%d", n)
		before.items[n].WorkID = fmt.Sprintf("sc-%064x", n)
		before.manifest.Claims[n].FindingID = before.items[n].FindingID
	}
	atLimit := &budget{references: maxReferences - findings*2}
	if _, err := identities(before, atLimit); err == nil || !strings.Contains(err.Error(), "size_limit") {
		t.Fatalf("wide shared input collection was not charged before identity construction: %v", err)
	}
	b := new(budget)
	ids, err := identities(before, b)
	if err != nil || len(ids) != findings {
		t.Fatalf("shared invocation identities: %d, %v", len(ids), err)
	}
	shared := ids[0].callerFacts
	for _, id := range ids {
		if id.callerFacts != shared || shared == nil || len(id.caller) != 64 || !id.complete {
			t.Fatal("expected compact shared complete context for every original finding")
		}
	}
	if b.references <= wide*2 || b.references >= wide*3+findings*(len(before.index.uses[first.UseID].Context)+5) {
		t.Fatalf("wide shared context was not accounted once: %d derived references", b.references)
	}
	graph, err := relate(ids, nil, b, framedDigest)
	if err != nil || len(graph.left) != findings || len(graph.pairs) != 0 {
		t.Fatalf("empty opposite side changed identity accounting: %d originals and %d edges: %v", len(graph.left), len(graph.pairs), err)
	}
}

func TestComparisonGraphExpansionLimit(t *testing.T) {
	const width = 1_000
	left := slices.Repeat([]identity{{complete: true, caller: "original"}}, width)
	right := slices.Repeat([]identity{{complete: true, caller: "unrelated"}}, width)
	collision := func(...string) string { return "all-in-one" }
	b := new(budget)
	checked, err := relate(left, right, b, collision)
	if err != nil || b.references != maxReferences || len(checked.pairs) != 0 {
		t.Fatalf("one million candidate pairs must fit: %d references, %d compatible pairs, %v", b.references, len(checked.pairs), err)
	}

	matching := identity{complete: true, caller: "original"}
	small := []identity{matching, matching}
	b = &budget{references: maxReferences - 4}
	exact, err := relate(small, small, b, framedDigest)
	if err != nil || b.references != maxReferences || len(exact.pairs) != 4 {
		t.Fatalf("exact compatible expansion must fit: %d references, %d edges, %v", b.references, len(exact.pairs), err)
	}
	b = &budget{references: maxReferences - 3}
	tooMany, err := relate(small, small, b, framedDigest)
	if err == nil || !strings.Contains(err.Error(), "size_limit") || len(tooMany.pairs) != 0 {
		t.Fatalf("one compatible edge over must refuse before expansion: %d edges, %v", len(tooMany.pairs), err)
	}
}

func TestComparisonResponseLimit(t *testing.T) {
	intake := bindingDiagnostic(Hold{"after", "unbound_tree"})
	computed := Comparison{
		Schema: ComparisonSchema, Kind: "comparison", Algorithm: comparisonAlgorithm,
		Rows: []ComparisonRow{{WorkID: "sc-" + strings.Repeat("a", 64), Relation: "missing", Outcome: "held"}},
	}
	for _, independent := range []Comparison{intake, computed} {
		full, err := independent.MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		exact, err := encodeComparison(independent, len(full)+1)
		if err != nil || !bytes.Equal(exact, full) {
			t.Fatalf("receipt including trailing newline must fit at exact limit: %v", err)
		}
		partial, err := encodeComparison(independent, len(full))
		if len(partial) != 0 || err == nil || !strings.Contains(err.Error(), "size_limit") {
			t.Fatalf("one-byte-over receipt must fail atomically: %d bytes, %v", len(partial), err)
		}
	}
}

func TestComparisonReceiverDistinction(t *testing.T) {
	left := comparisonFixtureCapture(t, "before")
	right := comparisonFixtureCapture(t, "before")
	item := left.items[0]
	left.items, right.items = []Item{item}, []Item{item}
	u := right.index.uses[item.UseID]
	modified := false
	for n, proof := range u.Context {
		if proof.Kind == "receiver_binding" {
			u.Context[n].Text = "DifferentReceiver()"
			modified = true
			break
		}
	}
	if !modified {
		t.Fatal("fixture did not supply receiver evidence")
	}
	right.index.uses[item.UseID] = u
	b := new(budget)
	p := newFactPool()
	a, err := captureIdentities(left, b, p)
	if err != nil {
		t.Fatal(err)
	}
	z, err := captureIdentities(right, b, p)
	if err != nil {
		t.Fatal(err)
	}
	if !a[0].complete || !z[0].complete || a[0].ingress != z[0].ingress || sameCaller(a[0], z[0]) {
		t.Fatal("distinct receivers were merged within one typed invocation and ingress")
	}
	g, err := relate(a, z, b, func(...string) string { return "forced-collision" })
	if err != nil || len(g.pairs) != 0 {
		t.Fatalf("exact finding ID and hash collision bypassed disagreement about receiver: %d edges, %v", len(g.pairs), err)
	}
}

func TestComparisonInvocationOriginEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, kind, instance, change string
		want                         string
	}{
		{"snapshot receiver differs", "receiver", "snapshot", "text", "missing"},
		{"opaque receiver differs", "receiver", "opaque", "text", "missing"},
		{"invocation receiver differs with same use receiver", "receiver", "opaque", "text-with-use", "missing"},
		{"closure origin differs", "closure", "opaque", "text", "missing"},
		{"regular input origin differs", "input", "opaque", "text", "missing"},
		{"snapshot receiver moved", "receiver", "snapshot", "position", "moved"},
		{"opaque receiver moved", "receiver", "opaque", "position", "moved"},
		{"opaque closure moved", "closure", "opaque", "position", "moved"},
		{"invocation evidence reordered", "receiver", "snapshot", "order", "moved"},
		{"unknown receiver", "receiver", "opaque", "unknown", "ambiguous"},
		{"unknown closure", "closure", "opaque", "unknown", "ambiguous"},
		{"unbacked receiver", "receiver", "opaque", "unbacked", "ambiguous"},
		{"missing receiver evidence", "receiver", "opaque", "missing", "ambiguous"},
		{"blank receiver evidence", "receiver", "opaque", "blank", "ambiguous"},
		{"same-route related instance differs", "receiver", "opaque", "related", "missing"},
		{"same-route related instance is unknown", "receiver", "opaque", "related-unbound", "ambiguous"},
		{"missing instance", "receiver", "opaque", "no-instance", "ambiguous"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left, right := invocationEvidenceCaptures(t, tc.kind, tc.instance, tc.change)
			assertInvocationEvidenceRelation(t, left, right, tc.want)
		})
	}
}

func invocationEvidenceCaptures(t *testing.T, kind, form, change string) (boundCapture, boundCapture) {
	t.Helper()
	left, right := comparisonFixtureCapture(t, "before"), comparisonFixtureCapture(t, "before")
	for n, capture := range []*boundCapture{&left, &right} {
		item := capture.items[0]
		capture.items = []Item{item}
		u := capture.index.uses[item.UseID]
		without := make([]evidence, 0, len(u.Context))
		var anchor evidence
		for _, e := range u.Context {
			if e.Kind == "receiver_binding" {
				anchor = e
			} else {
				without = append(without, e)
			}
		}
		if anchor.Text == "" {
			t.Fatal("fixture lacks a source-backed receiver")
		}
		if change != "text-with-use" {
			u.Context = without
		}
		capture.index.uses[item.UseID] = u
		entry := capture.index.entries[item.EntryID]
		if form == "opaque" {
			entry.InstanceID = "application:primary"
		}
		inv := capture.index.invocations[item.InvocationContextID]
		origin := coverageInput{Role: kind, Parameter: "retained", Constant: nil}
		origin.Origin.Kind = "derived"
		origin.Origin.Evidence = []evidence{anchor}
		if change == "order" {
			also := anchor
			also.Text = "secondary provenance"
			origin.Origin.Evidence = append(origin.Origin.Evidence, also)
		}
		if change == "related" || change == "related-unbound" {
			for id, related := range capture.index.entries {
				if id == entry.ID {
					continue
				}
				related.InstanceID = "related:one"
				if n == 1 && change == "related" {
					related.InstanceID = "related:two"
				}
				if n == 1 && change == "related-unbound" {
					related.InstanceID = ""
				}
				capture.index.entries[id] = related
				origin.Origin.RelatedEntryID = id
				break
			}
		}
		if n == 1 {
			switch change {
			case "text", "text-with-use":
				origin.Origin.Evidence[0].Text = "differentReceiver"
			case "position":
				shifted := &origin.Origin.Evidence[0]
				shifted.Span.StartLine += 7
				shifted.Span.EndLine += 7
				shifted.Span.StartByte += 29
				shifted.Span.EndByte += 29
				shifted.SHA256 = strings.Repeat("c", 64)
				if form == "snapshot" {
					entry.InstanceID = anchor.Span.File + ":" + shifted.SHA256 + ":flask"
					entry.Location.SHA256 = shifted.SHA256
					entry.Location.Span.StartLine += 7
					entry.Location.Span.EndLine += 7
					entry.Location.Span.StartByte += 29
					entry.Location.Span.EndByte += 29
				}
			case "unknown":
				origin.Origin.Kind = "unknown"
			case "unbacked":
				origin.Origin.Evidence[0].SHA256 = ""
			case "order":
				slices.Reverse(origin.Origin.Evidence)
			case "blank":
				origin.Origin.Evidence[0].Text = " 	"
			case "missing":
				origin.Origin.Evidence = nil
			case "no-instance":
				entry.InstanceID = ""
			}
		}
		switch kind {
		case "receiver":
			inv.Receiver = &origin
		case "closure":
			inv.Closures = []coverageInput{origin}
		case "input":
			inv.Inputs = []coverageInput{origin}
		}
		capture.index.entries[entry.ID] = entry
		capture.index.invocations[inv.ID] = inv
	}
	right.items[0].FindingID = "finding:shifted-invocation"
	right.manifest.Claims = []scanClaim{fixtureClaimFor(t, right, left.items[0].FindingID)}
	right.manifest.Claims[0].FindingID = right.items[0].FindingID
	return left, right
}

func fixtureClaimFor(t *testing.T, c boundCapture, finding string) scanClaim {
	t.Helper()
	for _, claim := range c.manifest.Claims {
		if claim.FindingID == finding {
			return claim
		}
	}
	t.Fatalf("fixture lacks claim %s", finding)
	return scanClaim{}
}

func assertInvocationEvidenceRelation(t *testing.T, left, right boundCapture, want string) {
	t.Helper()
	p, b := newFactPool(), new(budget)
	a, err := captureIdentities(left, b, p)
	if err != nil {
		t.Fatal(err)
	}
	z, err := captureIdentities(right, b, p)
	if err != nil {
		t.Fatal(err)
	}
	for _, hash := range []func(...string) string{framedDigest, func(...string) string { return "forced-collision" }} {
		g, err := relate(a, z, b, hash)
		if err != nil {
			t.Fatal(err)
		}
		if got := g.relation(0, a, z); got != want {
			t.Errorf("receiver/closure provenance yielded %s, want %s", got, want)
		}
	}
}

func TestComparisonOpaqueUseReceiver(t *testing.T) {
	for _, variant := range []struct{ name, want string }{
		{"different", "missing"}, {"equivalent", "matched"}, {"unbacked", "ambiguous"},
	} {
		t.Run(variant.name, func(t *testing.T) {
			left, right := comparisonFixtureCapture(t, "before"), comparisonFixtureCapture(t, "before")
			for n, capture := range []*boundCapture{&left, &right} {
				capture.items = capture.items[:1]
				item := capture.items[0]
				entry := capture.index.entries[item.EntryID]
				entry.InstanceID = "application:primary"
				capture.index.entries[entry.ID] = entry
				u := capture.index.uses[item.UseID]
				for k, proof := range u.Context {
					if proof.Kind != "receiver_binding" || n == 0 {
						continue
					}
					switch variant.name {
					case "different":
						u.Context[k].Text = "differentReceiver"
					case "equivalent":
						u.Context[k].Span.StartLine++
						u.Context[k].Span.EndLine++
					case "unbacked":
						u.Context[k].SHA256 = ""
					}
				}
				capture.index.uses[u.ID] = u
			}
			assertInvocationEvidenceRelation(t, left, right, variant.want)
		})
	}
}

func TestComparisonInvocationOriginLimit(t *testing.T) {
	side := comparisonFixtureCapture(t, "before")
	item := side.items[0]
	i := side.index
	inv := i.invocations[item.InvocationContextID]
	d := i.dispatch[inv.DispatchID]
	r, c := i.registrations[d.RegistrationID], i.callables[d.CallableID]
	receiver := inv.Inputs[0]
	const wide = 1_024
	receiver.Origin.Evidence = slices.Repeat(receiver.Origin.Evidence[:1], wide)
	inv.Inputs, inv.Closures, inv.Receiver = nil, nil, &receiver
	const invocationAndBinding = 2
	required := 1 + len(d.Conditions) + invocationAndBinding + wide
	for _, extra := range []int{0, 1} {
		p := newFactPool()
		b := &budget{references: maxReferences - required + extra}
		builder := newIdentityBuilder(i, b, p)
		fact, err := builder.invocationContext(r, d, c, inv)
		if extra == 0 {
			if err != nil || fact == nil || fact.complete == nil || b.references != maxReferences {
				t.Fatalf("exact origin reference limit should fit: %d references, %v", b.references, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), "size_limit") || fact != nil {
			t.Fatalf("one extra origin reference should refuse before construction: %v", err)
		}
		for _, bucket := range p.buckets {
			for _, interned := range bucket {
				if interned.kind == "argument" || interned.kind == "invocation" {
					t.Fatal("over-limit origin allocated invocation evidence")
				}
			}
		}
	}
}

func TestComparisonUnwitnessedInstanceIDs(t *testing.T) {
	for _, tc := range []struct {
		name, provenance, path string
		missingHash, equal     bool
	}{
		{name: "invocation receiver opaque path", provenance: "receiver", path: "application"},
		{name: "use receiver opaque path", provenance: "use", path: "application"},
		{name: "related origin opaque path", provenance: "related", path: "application"},
		{name: "invocation receiver wrong hash", provenance: "receiver", path: "app.py"},
		{name: "invocation receiver missing hash", provenance: "receiver", path: "app.py", missingHash: true},
		{name: "invocation receiver unchanged opaque", provenance: "receiver", path: "application", equal: true},
		{name: "related origin unchanged opaque", provenance: "related", path: "application", equal: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left, right := comparisonFixtureCapture(t, "before"), comparisonFixtureCapture(t, "before")
			left.items, right.items = left.items[:1], right.items[:1]
			want := "missing"
			switch tc.provenance {
			case "receiver":
				left, right = invocationEvidenceCaptures(t, "receiver", "opaque", "")
			case "related":
				left, right = invocationEvidenceCaptures(t, "receiver", "opaque", "related")
			}
			if tc.equal {
				want = "moved"
			}
			for n, capture := range []*boundCapture{&left, &right} {
				item := capture.items[0]
				entry := capture.index.entries[item.EntryID]
				if tc.provenance == "related" {
					inv := capture.index.invocations[item.InvocationContextID]
					entry = capture.index.entries[inv.Receiver.Origin.RelatedEntryID]
				}
				char := "a"
				if n == 1 && !tc.equal {
					char = "b"
				}
				entry.InstanceID = tc.path + ":" + strings.Repeat(char, 64) + ":primary"
				if tc.missingHash {
					entry.Location.SHA256 = ""
				}
				capture.index.entries[entry.ID] = entry
			}
			assertInvocationEvidenceRelation(t, left, right, want)
		})
	}
}
