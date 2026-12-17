package codescan

import (
	"cmp"
	"encoding/json"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestComparisonGraphCollisions(t *testing.T) {
	before, after := comparisonIdentityPair(t)
	one := identityForRoute(t, before, "/one")
	two := identityForRoute(t, before, "/two")
	collision := func(...string) string { return "forced-collision" }
	movedOne := one
	movedOne.item.FindingID = "moved-one"
	unchangedTwo := two
	duplicateTwo := two
	duplicateTwo.item.FindingID = "duplicate-two"
	candidateNew := after[0]
	candidateNew.item.FindingID = "new-other"
	candidateNew.ingress.Route = "/other"
	candidateNew.caller = "different-caller"
	left := []identity{one, two}
	right := []identity{movedOne, unchangedTwo, duplicateTwo, candidateNew}

	expected := map[string][]string{
		one.item.WorkID: {"moved-one"},
		two.item.WorkID: {"duplicate-two", unchangedTwo.item.FindingID},
	}
	for _, reverse := range []bool{false, true} {
		if reverse {
			slices.Reverse(left)
			slices.Reverse(right)
		}
		g, err := relate(left, right, new(budget), collision)
		if err != nil {
			t.Fatal(err)
		}
		g.ordered(left, right)
		for n, a := range left {
			wantRelation := "moved"
			if a.item.WorkID == two.item.WorkID {
				wantRelation = "ambiguous"
			}
			var got []string
			for _, edge := range g.left[n] {
				got = append(got, right[edge.right].item.FindingID)
			}
			if relation := g.relation(n, left, right); relation != wantRelation || !slices.Equal(got, expected[a.item.WorkID]) {
				t.Fatalf("left %q got %q %v, want %q %v", a.item.WorkID, relation, got, wantRelation, expected[a.item.WorkID])
			}
		}
		for n, candidate := range right {
			want := ""
			switch candidate.item.FindingID {
			case "moved-one":
				want = one.item.WorkID
			case "duplicate-two", unchangedTwo.item.FindingID:
				want = two.item.WorkID
			}
			edges := g.right[n]
			if want == "" && len(edges) != 0 || want != "" && (len(edges) != 1 || left[edges[0].left].item.WorkID != want) {
				t.Fatalf("wrong reverse links for %s: %v", candidate.item.FindingID, edges)
			}
		}
	}
	limited := &budget{references: maxReferences - 1}
	g, err := relate(left, right, limited, collision)
	if err == nil || !strings.Contains(err.Error(), "size_limit") || len(g.pairs) != 0 {
		t.Fatalf("candidate fan-out expanded before applying the bound: %d edges, %v", len(g.pairs), err)
	}
}

func TestComparisonReviewedGraph(t *testing.T) {
	before, after := comparisonIdentityPair(t)
	one := identityForRoute(t, before, "/one")
	protected := identityForRoute(t, after, "/one")
	remaining := one
	remaining.item.FindingID = "open-successor"
	left, right := []identity{one}, []identity{protected, remaining}
	leftPin, rightPin := comparisonTestPins(t)
	split := []matchPair{{0, 0}, {0, 1}}
	proposals, review := independentGraphReview(t, left, right, leftPin, rightPin, split, "split")
	for _, scenario := range []struct {
		name     string
		hints    []Relationship
		approval *RelationshipReview
		result   string
		invalid  bool
	}{
		{name: "unreviewed hint", hints: proposals, result: "ambiguous"},
		{name: "partial selection cannot hide a compatible successor", invalid: true},
		{name: "complete split", hints: proposals, approval: review, result: "split"},
		{name: "duplicate proposal", hints: append(slices.Clone(proposals), proposals[0]), approval: review, invalid: true},
		{name: "foreign proposal", hints: []Relationship{{one.item.WorkID, "foreign-finding", "moved", "manual-review"}}, invalid: true},
		{name: "incompatible proposal", hints: proposals, approval: mismatchedEndpoint(review), invalid: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			hints, approval := scenario.hints, scenario.approval
			if hints == nil {
				hints, approval = independentGraphReview(t, left, right, leftPin, rightPin, split[:1], "moved")
			}
			if err := graphReviewScenario(t, left, right, leftPin, rightPin, hints, approval, scenario.result); scenario.invalid != (err != nil) {
				t.Fatalf("review acceptance mismatch: %v", err)
			}
		})
	}
	t.Run("merged originals both retained and reverse role transition accepted", func(t *testing.T) {
		different := protected
		different.item.WorkID = "sc-" + strings.Repeat("e", 64)
		different.item.FindingID = "second-original"
		different.ingress.Route = "/different"
		different.caller = "different registered caller"
		different.review.EntryID = "entry:different"
		different.review.InvocationID = "invocation:different"
		mergedLeft, mergedRight := []identity{protected, different}, []identity{one}
		proposals, review := independentGraphReview(t, mergedLeft, mergedRight, rightPin, leftPin, []matchPair{{0, 0}, {1, 0}}, "merged")
		if err := graphReviewScenario(t, mergedLeft, mergedRight, rightPin, leftPin, proposals, review, "merged"); err != nil {
			t.Fatal(err)
		}
	})
}

func graphReviewScenario(t *testing.T, left, right []identity, leftPin, rightPin Pins, hints []Relationship, review *RelationshipReview, want string) error {
	t.Helper()
	if err := validateReviewShape(hints, review); err != nil {
		return err
	}
	b := new(budget)
	g, err := relate(left, right, b, framedDigest)
	if err != nil {
		t.Fatal(err)
	}
	hints, review = sortedRelationships(RequestPair{Relationships: hints, RelationshipReview: review})
	if err := applyRelationships(&g, left, right, leftPin, rightPin, hints, review, b); err != nil {
		return err
	}
	for n := range left {
		if got := g.relation(n, left, right); got != want {
			t.Fatalf("original %d got relation %s, want %s", n, got, want)
		}
	}
	for n := range right {
		if len(g.right[n]) == 0 {
			t.Fatalf("candidate %d lost its reverse edges", n)
		}
	}
	return nil
}

func independentGraphReview(t *testing.T, left, right []identity, leftPin, rightPin Pins, pairs []matchPair, kind string) ([]Relationship, *RelationshipReview) {
	t.Helper()
	var proposals []Relationship
	record := &RelationshipReview{ReviewRef: "manual-review", Reviewer: "independent-reviewer", Decision: "approved", Before: leftPin, After: rightPin}
	for _, p := range pairs {
		a, z := left[p.left], right[p.right]
		proposals = append(proposals, Relationship{a.item.WorkID, z.item.FindingID, kind, "manual-review"})
		record.Edges = append(record.Edges, ReviewedRelation{a.item.WorkID, z.item.FindingID, kind, a.review, z.review})
	}
	slices.SortFunc(record.Edges, func(a, b ReviewedRelation) int {
		return cmp.Or(cmp.Compare(a.WorkID, b.WorkID), cmp.Compare(a.FindingID, b.FindingID))
	})
	record.EdgeSetSHA256 = reviewedDigest(leftPin, rightPin, record.Edges)
	slices.Reverse(record.Edges)
	slices.Reverse(proposals)
	return proposals, record
}

func mismatchedEndpoint(review *RelationshipReview) *RelationshipReview {
	copy := *review
	copy.Edges = slices.Clone(review.Edges)
	copy.Edges[0].After.OperationKind = "other_operation"
	return &copy
}

func comparisonIdentityPair(t *testing.T) ([]identity, []identity) {
	t.Helper()
	left := comparisonFixtureCapture(t, "before")
	right := comparisonFixtureCapture(t, "after")
	b := new(budget)
	ids := func(c boundCapture) []identity {
		result, err := identities(c, b)
		if err != nil {
			t.Fatal(err)
		}
		for _, identity := range result {
			if !identity.complete {
				t.Fatalf("frozen fixture lacked typed identity for %s", identity.item.FindingID)
			}
		}
		return result
	}
	return ids(left), ids(right)
}

func comparisonFixtureCapture(t *testing.T, phase string) boundCapture {
	t.Helper()
	path := filepath.Join("..", "..", "..", "scan", "testdata", "remediation", "shared-helper", "reference", phase)
	c, err := loadCapture(path, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	pin := c.pins()
	pin.RunID, pin.ObjectiveSHA256 = nonempty("test-"+phase), nonempty(strings.Repeat("a", 64))
	return boundCapture{capture: c, pin: pin, carry: []CarryResult{}}
}

func comparisonTestPins(t *testing.T) (Pins, Pins) {
	t.Helper()
	return comparisonFixtureCapture(t, "before").pin, comparisonFixtureCapture(t, "after").pin
}

func identityForRoute(t *testing.T, items []identity, route string) identity {
	t.Helper()
	for _, item := range items {
		if item.ingress.Route == route {
			return item
		}
	}
	t.Fatalf("no independently labeled %s route", route)
	return identity{}
}

func TestComparisonReceiptReorder(t *testing.T) {
	before := comparisonFixtureCapture(t, "before")
	after := comparisonFixtureCapture(t, "after")
	req := RequestPair{Schema: ComparisonSchema}
	first, err := reconcile(req, before, after, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	before.items = slices.Clone(before.items)
	slices.Reverse(before.items)
	repeat, err := reconcile(req, before, after, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	a, errA := first.MarshalJSON()
	z, errZ := repeat.MarshalJSON()
	if errA != nil || errZ != nil || !reflect.DeepEqual(a, z) {
		t.Fatalf("reordered findings changed the receipt: %v, %v", errA, errZ)
	}
}

func TestComparisonReviewedSplitOutcome(t *testing.T) {
	before, after := comparisonIdentityPair(t)
	a := identityForRoute(t, before, "/one")
	protected := identityForRoute(t, after, "/one")
	remaining := a
	remaining.item.FindingID = "open-successor"
	left, right := []identity{a}, []identity{protected, remaining}
	old := comparisonFixtureCapture(t, "before")
	current := comparisonFixtureCapture(t, "after")
	proposals, review := independentGraphReview(t, left, right, old.pin, current.pin, []matchPair{{0, 0}, {0, 1}}, "split")
	proposals, review = sortedRelationships(RequestPair{Relationships: proposals, RelationshipReview: review})
	b := new(budget)
	g, err := relate(left, right, b, framedDigest)
	if err != nil {
		t.Fatal(err)
	}
	if err := applyRelationships(&g, left, right, old.pin, current.pin, proposals, review, b); err != nil {
		t.Fatal(err)
	}
	c, err := compareCoverage(old, current, b)
	if err != nil {
		t.Fatal(err)
	}
	g.ordered(left, right)
	row, holds, err := compareRow(0, left, right, g, c, true, b)
	if err != nil {
		t.Fatal(err)
	}
	outcomes := map[string]string{}
	for _, s := range row.Successors {
		outcomes[s.FindingID] = s.Outcome
	}
	if row.Outcome != "open" || row.Relation != "split" || len(holds) == 0 ||
		!reflect.DeepEqual(outcomes, map[string]string{protected.item.FindingID: "candidate_resolved", remaining.item.FindingID: "open"}) {
		t.Fatalf("partial split outcome = %s, relation = %s, successors = %v, holds = %v", row.Outcome, row.Relation, outcomes, holds)
	}
}

func TestComparisonTypedIngress(t *testing.T) {
	var http entry
	types := []string{
		`{"kind":"http","http":{"method":"get","path":"/users/:id"}}`,
		`{"kind":"http","http":{"method":"get","path":"/Users/:id"}}`,
		`{"kind":"http","http":{"method":"post","path":"/users/:id"}}`,
		`{"kind":"graphql","graphql":{"operation":"query","type":"User","field":"Name"}}`,
		`{"kind":"graphql","graphql":{"operation":"query","type":"User","field":"name"}}`,
		`{"kind":"grpc","grpc":{"package":"storage","service":"Object","method":"Save"}}`,
		`{"kind":"grpc","grpc":{"package":"other","service":"Object","method":"Save"}}`,
		`{"kind":"browser","browser":{"category":"event","event":"input","target":"form#search"}}`,
		`{"kind":"browser","browser":{"category":"event","event":"input","target":"form#filter"}}`,
		`{"kind":"function","location":{"span":{"file":"worker.js"}},"function":{"name":"resize"}}`,
		`{"kind":"function","location":{"span":{"file":"worker.js"}},"function":{"name":"Jobs.resize"}}`,
		`{"kind":"function","location":{"span":{"file":"other.js"}},"function":{"name":"resize"}}`,
	}
	keys := map[ingressKey]bool{}
	for _, data := range types {
		var e entry
		if err := json.Unmarshal([]byte(data), &e); err != nil {
			t.Fatal(err)
		}
		key, ok := typedIngress(e)
		if !ok || keys[key] {
			t.Fatalf("typed discriminator lost for %s", data)
		}
		keys[key] = true
		if e.Kind == "http" {
			http = e
		}
	}
	http.HTTP.Method = ""
	if key, ok := typedIngress(http); ok || key.Route != http.HTTP.Path {
		t.Fatal("HTTP ingress without method must stay incomplete and retain its known route")
	}
	unnamed := entry{Kind: "function", Function: &savedFunction{Name: noFunctionName}}
	unnamed.Location.Span.File = "worker.js"
	if key, ok := typedIngress(unnamed); ok || key.Source != "worker.js" {
		t.Fatal("a function without a name must stay incomplete and retain its file")
	}
}

func TestComparisonUnreviewedNaturalEdge(t *testing.T) {
	before, _ := comparisonIdentityPair(t)
	left := []identity{identityForRoute(t, before, "/one")}
	right := slices.Clone(left)
	for _, kind := range []string{"moved", "split", "merged"} {
		t.Run(kind, func(t *testing.T) {
			b := new(budget)
			g, err := relate(left, right, b, framedDigest)
			if err != nil {
				t.Fatal(err)
			}
			proposal := Relationship{left[0].item.WorkID, right[0].item.FindingID, kind, "unbound-review"}
			if err := applyRelationships(&g, left, right, Pins{}, Pins{}, []Relationship{proposal}, nil, b); err != nil {
				t.Fatal(err)
			}
			pair := matchPair{0, 0}
			if got := g.relation(0, left, right); got != "ambiguous" || g.pairs[pair] != "possible" ||
				!slices.Equal(g.left[0], []matchPair{pair}) || !slices.Equal(g.right[0], []matchPair{pair}) {
				t.Fatalf("unreviewed %s advanced as %s with basis %q; want one reciprocal possible edge", kind, got, g.pairs[pair])
			}
		})
	}
}

func TestComparisonInvalidReviewOrdering(t *testing.T) {
	before, _ := comparisonIdentityPair(t)
	a := identityForRoute(t, before, "/one")
	z := identityForRoute(t, before, "/two")
	a.item.WorkID = "sc-" + strings.Repeat("a", 64)
	z.item.WorkID = "sc-" + strings.Repeat("f", 64)
	left := []identity{a, z}
	right := []identity{a, a, z, z}
	for n := range right {
		right[n].item.FindingID = "finding:review:" + string(rune('a'+n))
	}
	leftPin, rightPin := comparisonTestPins(t)
	hints, review := independentGraphReview(t, left, right, leftPin, rightPin, []matchPair{{0, 0}, {1, 2}}, "moved")
	for n := range hints {
		if hints[n].WorkID == a.item.WorkID {
			hints[n].Kind = "split"
		}
	}
	for n := range review.Edges {
		if review.Edges[n].WorkID == a.item.WorkID {
			review.Edges[n].Kind = "split"
		}
	}
	hints, review = sortedRelationships(RequestPair{Relationships: hints, RelationshipReview: review})
	review.EdgeSetSHA256 = reviewedDigest(leftPin, rightPin, review.Edges)
	for range 48 {
		b := new(budget)
		g, err := relate(left, right, b, framedDigest)
		if err != nil {
			t.Fatal(err)
		}
		err = applyRelationships(&g, left, right, leftPin, rightPin, hints, review, b)
		if err == nil || err.Error() != "invalid_reference: reviewed edge set omits compatible relationships" {
			t.Fatalf("diagnostic precedence changed from the first canonical group: %v", err)
		}
	}
}

func TestComparisonDigestNestedJSON(t *testing.T) {
	const pinJSON = `{"findings_sha256":"","inputs_sha256":null,"manifest_sha256":null,"objective_sha256":null,"repository_id":null,"revision":null,"run_id":null,"scanner_sha256":null,"scope_sha256":null,"tree":null}`
	t.Run("required mapping digest", func(t *testing.T) {
		want := framedDigest("scan-relationship-edges/v1", pinJSON, pinJSON, "[]")
		if got := reviewedDigest(Pins{}, Pins{}, []ReviewedRelation{}); got != want {
			t.Errorf("review digest = %q, want %q for nested values without LF", got, want)
		}
	})
	t.Run("required receipt digest", func(t *testing.T) {
		want := "scmp-" + framedDigest(ComparisonSchema, comparisonAlgorithm, pinJSON, pinJSON,
			"[]", "[]", "null", framedDigest("scan-comparison-carry/v1"), framedDigest("scan-comparison-carry/v1"))
		if got := comparisonID(RequestPair{}, boundCapture{}, boundCapture{}, []Relationship{}, nil); got != want {
			t.Errorf("comparison ID = %q, want %q for nested values without LF", got, want)
		}
	})
	t.Run("required carry digest", func(t *testing.T) {
		const reference = `{"finding_id":"finding-1","origin":` + pinJSON + `,"state":"pending","ticket_ref":null,"work_id":"work-1"}`
		want := framedDigest("scan-comparison-carry/v1", framedDigest(reference))
		if got := comparisonCarryDigest([]CarryResult{{FindingID: "finding-1", WorkID: "work-1", State: "pending"}}); got != want {
			t.Errorf("carry digest = %q, want %q for nested value without LF", got, want)
		}
	})
	t.Run("graph operation identity", func(t *testing.T) {
		operation := operationKey{Kind: "f<>&\u2028\u2029"}
		fingerprint(identity{operation: operation}, func(fields ...string) string {
			const want = `{"APIModel":"","Binding":"","Context":"","Contract":"","Kind":"f<>&\u2028\u2029","Name":""}`
			if fields[8] != want {
				t.Errorf("nested graph operation = %q, want %q", fields[8], want)
			}
			return ""
		})
	})
	t.Run("graph operand identity", func(t *testing.T) {
		before, _ := comparisonIdentityPair(t)
		one := identityForRoute(t, before, "/one")
		const want = `[{"dependency_index":0,"roles":["sql_text"]}]`
		if one.roles != want {
			t.Errorf("nested graph operands = %q, want %q", one.roles, want)
		}
	})
}

func TestComparisonWeakCandidateCompatibility(t *testing.T) {
	beforeFixture, _ := comparisonIdentityPair(t)
	baseline := identityForRoute(t, beforeFixture, "/one")
	for _, tc := range []struct {
		name       string
		change     func(*identity)
		compatible bool
	}{
		{"component", func(weak *identity) { weak.component = "distinct.pack" }, false},
		{"operation name", func(weak *identity) { weak.operation.Name = "different_operation" }, false},
		{"operation context", func(weak *identity) { weak.operation.Context = "different_context" }, false},
		{"binding", func(weak *identity) { weak.operation.Binding = "different_binding" }, false},
		{"operands", func(weak *identity) {
			weak.review.Operands = []descriptorOperand{{DependencyIndex: 0, Roles: []string{"different_role"}}}
			weak.roles = comparisonValue(weak.review.Operands)
		}, false},
		{"unknown operand", nil, true},
		{"SQL role transition", func(weak *identity) {
			weak.review.Operands = []descriptorOperand{{DependencyIndex: 0, Roles: []string{"sql_parameters"}}}
			weak.roles = comparisonValue(weak.review.Operands)
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := baseline
			original.item = inventoryItem("original", "confirmed_vulnerability", "repair")
			original.operation.Name, original.operation.Context, original.operation.Binding = "known_operation", "known_context", "known_binding"
			successor := original
			successor.item = inventoryItem("successor", "protected_for_claim", "preserve")
			weak := original
			weak.item = inventoryItem("weaker", "confirmed_vulnerability", "repair")
			weak.complete, weak.review.Operands, weak.roles = false, nil, "null"
			if tc.change != nil {
				tc.change(&weak)
			}
			left, right := []identity{original}, []identity{successor, weak}
			for _, hash := range []func(...string) string{framedDigest, func(...string) string { return "forced-collision" }} {
				assertWeakCandidateOutcome(t, left, right, tc.compatible, hash)
			}
		})
	}
}

func assertWeakCandidateOutcome(t *testing.T, left, right []identity, compatible bool, hash func(...string) string) {
	t.Helper()
	b := new(budget)
	graph, err := relate(left, right, b, hash)
	if err != nil {
		t.Fatal(err)
	}
	reverse, err := relate(right, left, new(budget), hash)
	if err != nil {
		t.Fatal(err)
	}
	wantLinks := 1
	wantOutcome, wantRelation, wantNew := "candidate_resolved", "moved", 1
	if compatible {
		wantLinks++
		wantOutcome, wantRelation, wantNew = "held", "ambiguous", 0
	}
	if len(graph.left[0]) != wantLinks || len(graph.right[0]) != 1 || len(graph.right[1]) != wantLinks-1 {
		t.Errorf("forward and reverse candidate edges = %v / %v, want %d reciprocal links", graph.left, graph.right, wantLinks)
	}
	if len(reverse.right[0]) != wantLinks || len(reverse.left[0]) != 1 || len(reverse.left[1]) != wantLinks-1 {
		t.Errorf("swapped forward and reverse candidate edges = %v / %v, want %d reciprocal links", reverse.left, reverse.right, wantLinks)
	}
	l := comparisonInventoryCapture(left[0].item)
	r := comparisonInventoryCapture(right[0].item, right[1].item)
	coverage := compareCoverageTest(t, l, r)
	result, err := completeInventory(Comparison{}, left, right, graph, coverage, nil, b)
	if err != nil {
		t.Fatal(err)
	}
	row := result.Rows[0]
	if row.Relation != wantRelation || row.Outcome != wantOutcome || result.WholeCounts.New != wantNew ||
		result.WholeCounts.ActionableNew != wantNew || len(result.New) != wantNew {
		t.Errorf("relation=%s outcome=%s additions=%v whole=%+v, want %s/%s and %d actionable additions",
			row.Relation, row.Outcome, result.New, result.WholeCounts, wantRelation, wantOutcome, wantNew)
	}
}

func TestComparisonWeakExactIDTypedIngress(t *testing.T) {
	before, _ := comparisonIdentityPair(t)
	original := identityForRoute(t, before, "/one")
	for _, tc := range []struct {
		name, route, kind string
		want              string
	}{
		{"known contradictory route", "/different", "http", "missing"},
		{"unchanged route with unknown method", "/one", "http", "ambiguous"},
		{"explicitly unknown entry", "", "unknown", "ambiguous"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			weak := original
			weak.complete, weak.callerAvailable, weak.caller, weak.callerFacts = false, false, "", nil
			weak.ingress = ingressKey{Kind: tc.kind, Route: tc.route}
			weak.ingressDigest = "partial-ingress"
			for _, hash := range []func(...string) string{framedDigest, func(...string) string { return "forced-collision" }} {
				for _, pair := range [][2]identity{{original, weak}, {weak, original}} {
					left, right := []identity{pair[0]}, []identity{pair[1]}
					edges, err := relate(left, right, new(budget), hash)
					if err != nil {
						t.Fatal(err)
					}
					if relation := edges.relation(0, left, right); relation != tc.want {
						t.Errorf("weak exact ID advanced with contradictory facts: relation=%s, want %s", relation, tc.want)
					}
				}
			}
		})
	}
}

func TestComparisonWeakKnownInstance(t *testing.T) {
	for _, tc := range []struct{ candidate, want string }{
		{"application:separate", "missing"},
		{"application:original", "ambiguous"},
	} {
		t.Run(tc.candidate, func(t *testing.T) {
			left := comparisonFixtureCapture(t, "before")
			right := comparisonFixtureCapture(t, "before")
			for n, side := range []*boundCapture{&left, &right} {
				side.items = side.items[:1]
				item := side.items[0]
				entry := side.index.entries[item.EntryID]
				entry.InstanceID = "application:original"
				if n == 1 {
					entry.InstanceID = tc.candidate
					inv := side.index.invocations[item.InvocationContextID]
					receiver := coverageInput{Role: "receiver", Parameter: "this"}
					receiver.Origin.Kind = "unknown"
					inv.Receiver = &receiver
					side.index.invocations[inv.ID] = inv
				}
				side.index.entries[entry.ID] = entry
			}
			assertInvocationEvidenceRelation(t, left, right, tc.want)
			assertInvocationEvidenceRelation(t, right, left, tc.want)
		})
	}
}

func TestComparisonDirectRequestValidation(t *testing.T) {
	side := comparisonFixtureCapture(t, "before")
	pin := side.pin
	missing := filepath.Join(t.TempDir(), "missing")
	base := Request{
		Schema: Schema, Mode: "bind", Repository: missing, BundleDir: missing, RepositoryID: str(pin.RepositoryID),
		Revision: str(pin.Revision), Tree: str(pin.Tree), RunID: str(pin.RunID), FindingsSHA256: pin.FindingsSHA256,
		ManifestSHA256: str(pin.ManifestSHA256), ScopeSHA256: str(pin.ScopeSHA256), ScannerSHA256: str(pin.ScannerSHA256),
		InputsSHA256: str(pin.InputsSHA256), ObjectiveSHA256: str(pin.ObjectiveSHA256), ExpectedScope: &side.manifest.Scope.Applied,
	}
	if result, err := Compare(RequestPair{Schema: ComparisonSchema, Before: base, After: base}); err != nil ||
		!result.diagnostic || !hasComparisonCoverageHold(result.Holds, "capture_unavailable") {
		t.Fatalf("valid request should reach binding: %v, %v", result.Holds, err)
	}
	for _, tc := range []struct {
		name   string
		change func(*RequestPair)
	}{
		{"empty selection", func(p *RequestPair) { p.WorkIDs = []string{} }},
		{"duplicate selection", func(p *RequestPair) { p.WorkIDs = []string{side.items[0].WorkID, side.items[0].WorkID} }},
		{"malformed nested binding", func(p *RequestPair) { p.After.ExpectedScope = nil }},
		{"malformed nested mode", func(p *RequestPair) { p.After.Mode = "inspect" }},
		{"incomplete review", func(p *RequestPair) { p.RelationshipReview = &RelationshipReview{} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := RequestPair{Schema: ComparisonSchema, Before: base, After: base}
			tc.change(&req)
			b := new(budget)
			if result, err := compare(req, b); err == nil || result.diagnostic || b.captures != 0 {
				t.Fatalf("invalid request read captures or returned diagnostic JSON: captures=%d err=%v holds=%v", b.captures, err, result.Holds)
			}
			if _, err := Compare(req); err == nil {
				t.Fatal("public direct comparison accepted invalid semantics")
			}
		})
	}
}
