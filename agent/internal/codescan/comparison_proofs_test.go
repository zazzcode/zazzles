package codescan

import (
	"slices"
	"strings"
	"testing"
)

func TestComparisonRepeatedArgumentSlots(t *testing.T) {
	for _, target := range []string{"input", "closure"} {
		for _, tc := range []struct {
			name       string
			after      []string
			compatible bool
		}{
			{"disjoint proven sources", []string{"C", "D"}, false},
			{"reordered equal sources", []string{"B", "A"}, true},
			{"compatible same-slot unknown", []string{"A", ""}, true},
			{"contradictory same-slot proof", []string{"C", ""}, false},
		} {
			t.Run(target+"/"+tc.name, func(t *testing.T) {
				left := proofGroupCapture(t, target, []string{"A", "B"}, false)
				right := proofGroupCapture(t, target, tc.after, true)
				assertProofCompetition(t, left, right, tc.compatible)
			})
		}
	}
}

func TestComparisonPartialProofCollections(t *testing.T) {
	for _, target := range []string{"use receiver", "conditions", "input origin", "closure origin", "invocation receiver"} {
		for _, tc := range []struct {
			name       string
			after      []string
			compatible bool
		}{
			{"compatible known subset", []string{"A", ""}, true},
			{"contradictory known member", []string{"C", ""}, false},
			{"truly missing source", []string{"", ""}, true},
		} {
			t.Run(target+"/"+tc.name, func(t *testing.T) {
				left := proofGroupCapture(t, target, []string{"A", "B"}, false)
				right := proofGroupCapture(t, target, tc.after, false)
				assertProofCompetition(t, left, right, tc.compatible)
			})
		}
	}
}

func proofGroupCapture(t *testing.T, target string, source []string, extraUnknown bool) boundCapture {
	t.Helper()
	side := partialCallerCapture(t, "", "")
	item := side.items[0]
	inv := side.index.invocations[item.InvocationContextID]
	proof := inv.Inputs[0].Origin.Evidence[0]
	proofs := make([]evidence, len(source))
	for n, name := range source {
		proofs[n] = proof
		proofs[n].Text = name
	}
	makeArgs := func() []coverageInput {
		var values []coverageInput
		for _, witness := range proofs {
			arg := inv.Inputs[0]
			arg.Role, arg.Parameter = "same_slot", "value"
			arg.Origin.Evidence = []evidence{witness}
			if witness.Text == "" {
				arg.Origin.Kind = "unknown"
			}
			values = append(values, arg)
		}
		if extraUnknown {
			arg := coverageInput{Role: "unrelated_slot", Parameter: "other"}
			arg.Origin.Kind = "unknown"
			values = append(values, arg)
		}
		return values
	}
	switch target {
	case "input":
		inv.Inputs = makeArgs()
	case "closure":
		inv.Closures = makeArgs()
	case "input origin":
		inv.Inputs[0].Origin.Evidence = proofs
	case "closure origin":
		arg := inv.Inputs[0]
		arg.Role, arg.Parameter, arg.Origin.Evidence = "capture", "value", proofs
		inv.Closures = []coverageInput{arg}
	case "invocation receiver":
		inv.Receiver.Origin.Evidence = proofs
	case "conditions":
		d := side.index.dispatch[inv.DispatchID]
		d.Conditions = proofs
		side.index.dispatch[d.ID] = d
	case "use receiver":
		use := side.index.uses[item.UseID]
		use.Context = slices.DeleteFunc(slices.Clone(use.Context), func(ev evidence) bool {
			return ev.Kind == "receiver_binding"
		})
		for _, witness := range proofs {
			witness.Kind = "receiver_binding"
			use.Context = append(use.Context, witness)
		}
		side.index.uses[use.ID] = use
	}
	side.index.invocations[inv.ID] = inv
	return side
}

func assertProofCompetition(t *testing.T, before, after boundCapture, compatible bool) {
	t.Helper()
	p, b := newFactPool(), new(budget)
	left, err := captureIdentities(before, b, p)
	if err != nil {
		t.Fatal(err)
	}
	right, err := captureIdentities(after, b, p)
	if err != nil {
		t.Fatal(err)
	}
	if !left[0].complete || right[0].complete {
		t.Fatal("fixture must supply one complete and one incomplete caller")
	}
	assertObservedWeakCompetition(t, left[0], right[0], compatible)
}

func TestComparisonPartialOriginMetadata(t *testing.T) {
	for _, field := range []string{"role", "parameter", "origin kind", "constant", "related instance"} {
		t.Run(field, func(t *testing.T) {
			left := proofGroupCapture(t, "invocation receiver", []string{"A", "B"}, false)
			right := proofGroupCapture(t, "invocation receiver", []string{"A", ""}, false)
			for n, side := range []*boundCapture{&left, &right} {
				item := side.items[0]
				inv := side.index.invocations[item.InvocationContextID]
				switch field {
				case "role":
					if n == 1 {
						inv.Receiver.Role = "other_receiver"
					}
				case "parameter":
					if n == 1 {
						inv.Receiver.Parameter = "other_value"
					}
				case "origin kind":
					if n == 1 {
						inv.Receiver.Origin.Kind = "derived"
					}
				case "constant":
					inv.Receiver.Origin.Kind = "constant"
					value := []string{"first", "second"}[n]
					inv.Receiver.Constant = &value
				case "related instance":
					for id, entry := range side.index.entries {
						if id != item.EntryID {
							entry.InstanceID = []string{"related:first", "related:second"}[n]
							side.index.entries[id] = entry
							inv.Receiver.Origin.RelatedEntryID = id
							break
						}
					}
				}
				side.index.invocations[inv.ID] = inv
			}
			assertProofCompetition(t, left, right, false)
		})
	}
}

func TestComparisonPartialProofAssignment(t *testing.T) {
	compatible, err := matchProofSlots([][]int{{0, 1}, {0}}, 2, 2, new(budget))
	if err != nil || !compatible {
		t.Fatalf("a later constrained argument should displace a prior assignment: %t %v", compatible, err)
	}
	compatible, err = matchProofSlots([][]int{{0}, {0}}, 2, 2, new(budget))
	if err != nil || compatible {
		t.Fatalf("two known origins cannot share one assignment: %t %v", compatible, err)
	}
	p := newFactPool()
	origin := argumentOrigin{order: p.intern("test-partial-origin", []string{"known"})}
	proofs := []argumentOrigin{origin}
	const constructionAndOneVisit = 8
	exact := &budget{references: maxReferences - constructionAndOneVisit}
	compatible, err = matchPartialOrigins(proofs, proofs, 1, exact)
	if err != nil || !compatible || exact.references != maxReferences {
		t.Fatalf("exact proof expansion should fit: compatible=%t references=%d err=%v", compatible, exact.references, err)
	}
	for _, extra := range []int{1, 2} {
		oneOver := &budget{references: maxReferences - constructionAndOneVisit + extra}
		compatible, err = matchPartialOrigins(proofs, proofs, 1, oneOver)
		if err == nil || compatible || !strings.Contains(err.Error(), "size_limit") {
			t.Fatalf("over-limit proof comparison must refuse: compatible=%t err=%v", compatible, err)
		}
	}
	oversized := new(budget)
	if _, err := matchPartialOrigins(slices.Repeat(proofs, 1_001), slices.Repeat(proofs, 1_000), 1, oversized); err == nil || oversized.references != 0 || !strings.Contains(err.Error(), "size_limit") {
		t.Fatalf("oversized adjacency expanded before preflight: references=%d err=%v", oversized.references, err)
	}
}

func TestComparisonIncompleteRelatedEntryEvidence(t *testing.T) {
	for _, tc := range []struct {
		name       string
		change     func(*entry)
		compatible bool
	}{
		{"different opaque instance", func(e *entry) { e.InstanceID = "related:different" }, false},
		{"different known route", func(e *entry) { e.HTTP.Path = "/different" }, false},
		{"different source origin", func(e *entry) { e.Location.Text = "independently different registration" }, false},
		{"different opaque instance with no source text", func(e *entry) {
			e.InstanceID, e.Location.Text = "related:different", ""
		}, false},
		{"equal known facts", func(*entry) {}, true},
		{"instance absent", func(e *entry) { e.InstanceID = "" }, true},
		{"source text absent", func(e *entry) { e.Location.Text = "" }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left := proofGroupCapture(t, "invocation receiver", []string{"A", "B"}, false)
			right := proofGroupCapture(t, "invocation receiver", []string{"A", "B"}, false)
			for n, side := range []*boundCapture{&left, &right} {
				item := side.items[0]
				inv := side.index.invocations[item.InvocationContextID]
				for id, e := range side.index.entries {
					if id == item.EntryID {
						continue
					}
					e.InstanceID = "related:original"
					if n == 1 {
						http := *e.HTTP
						e.HTTP = &http
						e.HTTP.Method = ""
						tc.change(&e)
					}
					side.index.entries[id] = e
					inv.Receiver.Origin.RelatedEntryID = id
				}
				side.index.invocations[inv.ID] = inv
			}
			assertProofCompetition(t, left, right, tc.compatible)
		})
	}
}

func TestComparisonBlankProofCapacity(t *testing.T) {
	for _, target := range []string{"input", "closure", "input origin", "closure origin", "invocation receiver", "conditions", "use receiver"} {
		for _, tc := range []struct {
			name       string
			after      []string
			compatible bool
		}{
			{"one blank cannot cover two known proofs", []string{""}, false},
			{"two blanks can cover two known proofs", []string{"", ""}, true},
			{"genuinely absent proof group", nil, true},
		} {
			t.Run(target+"/"+tc.name, func(t *testing.T) {
				left := proofGroupCapture(t, target, []string{"A", "B"}, false)
				right := proofGroupCapture(t, target, tc.after, true)
				if tc.after == nil && (target == "conditions" || target == "use receiver") {
					item := right.items[0]
					inv := right.index.invocations[item.InvocationContextID]
					inv.Receiver.Origin.Kind, inv.Receiver.Origin.Evidence = "unknown", nil
					right.index.invocations[inv.ID] = inv
				}
				assertProofCompetition(t, left, right, tc.compatible)
			})
		}
	}
}

func TestComparisonWhitespaceDispatchProof(t *testing.T) {
	for _, tc := range []struct {
		target     string
		compatible bool
	}{
		{"conditions", true},
		{"single whitespace condition", false},
		{"registration", true},
		{"callable", true},
		{"known conflicting callable name", false},
	} {
		t.Run(tc.target, func(t *testing.T) {
			left := proofGroupCapture(t, "conditions", []string{"A", "B"}, false)
			right := proofGroupCapture(t, "conditions", []string{"A", "B"}, false)
			for n, side := range []*boundCapture{&left, &right} {
				item := side.items[0]
				inv := side.index.invocations[item.InvocationContextID]
				d := side.index.dispatch[inv.DispatchID]
				c := side.index.callables[d.CallableID]
				c.Name = "named_handler"
				if n == 1 {
					switch tc.target {
					case "conditions":
						d.Conditions[1].Text = " \t"
						side.index.dispatch[d.ID] = d
					case "single whitespace condition":
						d.Conditions[0].Text = " \t"
						d.Conditions = d.Conditions[:1]
						side.index.dispatch[d.ID] = d
					case "registration":
						reg := side.index.registrations[d.RegistrationID]
						reg.Origin.Text = " \t"
						side.index.registrations[d.RegistrationID] = reg
					case "callable":
						c.Definition.Text = " \t"
					case "known conflicting callable name":
						c.Name, c.Definition.Text = "different_handler", " \t"
					}
				}
				side.index.callables[c.ID] = c
			}
			assertProofCompetition(t, left, right, tc.compatible)
		})
	}
}
