package codescan

import (
	"slices"
	"strings"
	"testing"
)

func TestComparisonChangedWeakIngress(t *testing.T) {
	base, _ := comparisonIdentityPair(t)
	original := identityForRoute(t, base, "/one")
	for _, tc := range []struct {
		name       string
		ingress    ingressKey
		compatible bool
	}{
		{"same route missing method", ingressKey{Kind: "http", Route: "/one"}, true},
		{"contradictory route missing method", ingressKey{Kind: "http", Route: "/different"}, false},
		{"complementary known method", ingressKey{Kind: "http", Method: "GET"}, true},
		{"known forbidden method", ingressKey{Kind: "http", Method: "POST"}, false},
		{"unknown ingress kind", ingressKey{Kind: "unknown"}, true},
		{"unrecorded ingress", ingressKey{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			weak := original
			weak.complete = false
			weak.ingress, weak.ingressDigest = tc.ingress, framedDigest(comparisonValue(tc.ingress))
			assertObservedWeakCompetition(t, original, weak, tc.compatible)
		})
	}
}

func TestComparisonPartiallyKnownCaller(t *testing.T) {
	for _, tc := range []struct {
		name, unknown, change string
		compatible            bool
	}{
		{"unknown receiver with distinct use receiver", "receiver", "use", false},
		{"unknown receiver with equal use receiver", "receiver", "", true},
		{"unknown closure with distinct use receiver", "closure", "use", false},
		{"unknown closure with equal use receiver", "closure", "", true},
		{"unknown receiver with distinct dispatch", "receiver", "dispatch", false},
		{"unknown condition with distinct callable", "receiver", "callable", false},
		{"unknown closure with distinct invocation receiver", "closure", "invocation", false},
		{"one unknown input with distinct known input", "input", "input", false},
		{"one unknown input with equal known input", "input", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left := partialCallerCapture(t, "", "")
			right := partialCallerCapture(t, tc.unknown, tc.change)
			p, b := newFactPool(), new(budget)
			original, err := captureIdentities(left, b, p)
			if err != nil {
				t.Fatal(err)
			}
			weak, err := captureIdentities(right, b, p)
			if err != nil {
				t.Fatal(err)
			}
			if !original[0].complete || weak[0].complete {
				t.Fatal("fixture must supply one independently complete and one partially known caller")
			}
			assertObservedWeakCompetition(t, original[0], weak[0], tc.compatible)
		})
	}
}

func partialCallerCapture(t *testing.T, unknown, change string) boundCapture {
	t.Helper()
	side := comparisonFixtureCapture(t, "before")
	side.items = side.items[:1]
	item := side.items[0]
	entry := side.index.entries[item.EntryID]
	entry.InstanceID = "opaque:common-application"
	side.index.entries[entry.ID] = entry
	inv := side.index.invocations[item.InvocationContextID]
	arg := coverageInput{Role: "receiver", Parameter: "this"}
	arg.Origin.Kind = "unknown"
	known := inv.Inputs[0]
	known.Role, known.Parameter = "receiver", "this"
	inv.Receiver = &known
	switch unknown {
	case "receiver":
		inv.Receiver = &arg
	case "closure":
		arg.Role, arg.Parameter = "closure", "capture"
		inv.Closures = []coverageInput{arg}
	case "input":
		arg.Role, arg.Parameter = "extra_input", "value"
		inv.Inputs = append(slices.Clone(inv.Inputs), arg)
	}
	side.index.invocations[inv.ID] = inv
	switch change {
	case "use":
		u := side.index.uses[item.UseID]
		for n, proof := range u.Context {
			if proof.Kind == "receiver_binding" {
				u.Context[n].Text = "IndependentlyDifferentReceiver()"
			}
		}
		side.index.uses[u.ID] = u
	case "dispatch":
		d := side.index.dispatch[inv.DispatchID]
		d.Mechanism = "independently_distinct_registration"
		side.index.dispatch[d.ID] = d
	case "callable":
		d := side.index.dispatch[inv.DispatchID]
		d.Conditions = []evidence{{Kind: "unbacked_condition"}}
		side.index.dispatch[d.ID] = d
		c := side.index.callables[d.CallableID]
		c.Name = "IndependentlyDifferentCallable"
		side.index.callables[c.ID] = c
	case "invocation":
		known.Origin.Evidence = slices.Clone(known.Origin.Evidence)
		known.Origin.Evidence[0].Text = "IndependentlyDifferentInvocationReceiver()"
	case "input":
		inv.Inputs[0].Origin.Evidence = slices.Clone(inv.Inputs[0].Origin.Evidence)
		inv.Inputs[0].Origin.Evidence[0].Text = "IndependentlyDifferentInput()"
	}
	return side
}

func assertObservedWeakCompetition(t *testing.T, original, weak identity, compatible bool) {
	t.Helper()
	original.item = inventoryItem("original", "confirmed_vulnerability", "repair")
	successor := original
	successor.item = inventoryItem("successor", "protected_for_claim", "preserve")
	weak.item = inventoryItem("weaker", "confirmed_vulnerability", "repair")
	for _, hash := range []func(...string) string{framedDigest, func(...string) string { return "forced-collision" }} {
		assertWeakCandidateOutcome(t, []identity{original}, []identity{successor, weak}, compatible, hash)
	}
}

func TestComparisonWeakLookupAgainstAllPairs(t *testing.T) {
	type specimen struct {
		kind, first, second, caller, receiver, component string
		complete                                         bool
	}
	specs := []specimen{
		{kind: "http", first: "/same", second: "GET", caller: "caller-a", receiver: "receiver-a", component: "one", complete: true},
		{kind: "http", first: "/same", second: "GET", caller: "caller-b", receiver: "receiver-b", component: "two", complete: true},
		{kind: "http", first: "/same", caller: "caller-a", receiver: "receiver-a"},
		{kind: "http", first: "/same", receiver: "receiver-b"},
		{kind: "http", first: "/different"},
		{kind: "http", second: "GET"},
		{kind: "http", second: "POST"},
		{kind: "graphql", first: "Field", second: "Query"},
		{kind: "graphql", first: "OtherField"},
		{kind: "graphql", second: "Mutation"},
		{kind: "grpc", first: "ServiceOne"},
		{kind: "grpc", second: "MethodOne"},
		{kind: "browser", first: "TargetOne", second: "click"},
		{kind: "browser", first: "TargetTwo"},
		{kind: "browser", second: "input"},
		{kind: "unknown", caller: "caller-a"},
		{kind: "unknown", component: "three"},
		{},
	}
	pool := newFactPool()
	built := func(items []specimen) []identity {
		out := make([]identity, len(items))
		for n, s := range items {
			key := ingressKey{Kind: s.kind}
			switch s.kind {
			case "http":
				key.Route, key.Method = s.first, s.second
			case "graphql":
				key.Field, key.Type = s.first, s.second
			case "grpc":
				key.Service, key.Method = s.first, s.second
			case "browser":
				key.Target, key.Event = s.first, s.second
			}
			id := identity{ingress: key, ingressDigest: framedDigest(comparisonValue(key)), complete: s.complete,
				caller: s.caller, callerAvailable: s.caller != "", component: s.component}
			if s.receiver != "" {
				source := pool.intern("receiver-source", []string{s.receiver})
				id.useReceiver = pool.intern("use-receiver", []string{"0"}, source)
			}
			out[n] = id
		}
		return out
	}
	// The reference deliberately considers every pair without using the
	// production index or compatibility predicates.
	compatible := func(a, b specimen) bool {
		if a.complete && b.complete {
			return false
		}
		known := func(kind string) bool { return kind != "" && kind != "unknown" }
		if known(a.kind) && known(b.kind) && a.kind != b.kind {
			return false
		}
		for _, dims := range [][2]string{{a.first, b.first}, {a.second, b.second}, {a.caller, b.caller}, {a.receiver, b.receiver}, {a.component, b.component}} {
			if dims[0] != "" && dims[1] != "" && dims[0] != dims[1] {
				return false
			}
		}
		return true
	}
	reversed := slices.Clone(specs)
	slices.Reverse(reversed)
	for _, other := range [][]specimen{specs, reversed} {
		left, right := built(specs), built(other)
		for _, hash := range []func(...string) string{framedDigest, func(...string) string { return "collision" }} {
			g, err := relate(left, right, new(budget), hash)
			if err != nil {
				t.Fatal(err)
			}
			for l, a := range specs {
				for r, b := range other {
					possible := g.pairs[matchPair{l, r}] == "possible"
					if want := compatible(a, b); possible != want {
						t.Errorf("pair %d,%d: possible=%t want %t (%+v, %+v)", l, r, possible, want, a, b)
					}
				}
			}
		}
	}
}

func TestComparisonWeakExpansionLimit(t *testing.T) {
	makeSite := func(route, component string, complete bool) identity {
		ingress := ingressKey{Kind: "http", Route: route}
		return identity{ingress: ingress, ingressDigest: framedDigest(comparisonValue(ingress)), component: component, complete: complete}
	}
	before := slices.Repeat([]identity{makeSite("/same", "a", false)}, 997)
	after := slices.Repeat([]identity{makeSite("/same", "b", true)}, 1_000)
	b := new(budget)
	g, err := relate(before, after, b, framedDigest)
	if err != nil || b.references != maxReferences || len(g.pairs) != 0 {
		t.Fatalf("exact weak lookup budget: refs=%d pairs=%d err=%v", b.references, len(g.pairs), err)
	}
	g, err = relate(before, after, &budget{references: 1}, framedDigest)
	if err == nil || !strings.Contains(err.Error(), "size_limit") || len(g.pairs) != 0 {
		t.Fatalf("one-over weak lookup must refuse before expansion: pairs=%d err=%v", len(g.pairs), err)
	}

	for n := range after {
		after[n] = makeSite("unrelated-"+string(rune(n+100)), "b", true)
	}
	b = new(budget)
	g, err = relate(before, after, b, framedDigest)
	if err != nil || b.references != 3*len(after) || len(g.pairs) != 0 {
		t.Fatalf("known distinct route anchors expanded weak fan-out: refs=%d pairs=%d err=%v", b.references, len(g.pairs), err)
	}
}
