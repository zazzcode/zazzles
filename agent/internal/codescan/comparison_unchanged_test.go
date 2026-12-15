package codescan

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// unchangedCaptures returns two independent captures of the same source with
// claims whose operand evidence was not recorded, as real reports often carry.
// Each use also cites helper.py, whose digest a test can change on one side.
func unchangedCaptures(t *testing.T, status, action string) (boundCapture, boundCapture) {
	t.Helper()
	left, right := comparisonFixtureCapture(t, "before"), comparisonFixtureCapture(t, "before")
	for _, side := range []*boundCapture{&left, &right} {
		for n := range side.manifest.Claims {
			d := &side.manifest.Claims[n].Descriptor
			d.Unknowns, d.Operands = []string{"operand_unrecorded"}, nil
		}
		for n := range side.items {
			side.items[n].Status, side.items[n].Action = status, action
		}
		for id, u := range side.index.uses {
			u.Context = append(slices.Clone(u.Context), helperEvidence(strings.Repeat("c", 64)))
			side.index.uses[id] = u
		}
		side.manifest.Target.Inputs = append(slices.Clone(side.manifest.Target.Inputs),
			inputObservation{Path: "helper.py", State: "read", Roles: []string{"source"}, Digest: nonempty(strings.Repeat("c", 64)), Size: new(int64(9))})
	}
	return left, right
}

func helperEvidence(sha string) evidence {
	return evidence{Kind: "helper_call", Text: "helper()", Span: span{File: "helper.py", StartLine: 1, EndLine: 1, EndByte: 8}, SHA256: sha}
}

// changeHelper records a different helper.py on the side, as an edit to a
// cited file that leaves the scanner's Finding and Use IDs unchanged.
func changeHelper(side *boundCapture) {
	sha := strings.Repeat("d", 64)
	for n, input := range side.manifest.Target.Inputs {
		if input.Path == "helper.py" {
			side.manifest.Target.Inputs[n].Digest = nonempty(sha)
		}
	}
	for id, u := range side.index.uses {
		u.Context = slices.Clone(u.Context)
		u.Context[len(u.Context)-1] = helperEvidence(sha)
		side.index.uses[id] = u
	}
}

func relateCaptures(t *testing.T, left, right boundCapture, hash func(...string) string) ([]identity, []identity, matchGraph, *budget) {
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
	g, err := relate(a, z, b, hash)
	if err != nil {
		t.Fatal(err)
	}
	g.ordered(a, z)
	return a, z, g, b
}

func relationsByWork(a, z []identity, g matchGraph) map[string]string {
	out := map[string]string{}
	for n, i := range a {
		relation := g.relation(n, a, z)
		for _, edge := range g.left[n] {
			relation += " " + g.pairs[edge] + ":" + z[edge.right].item.FindingID
		}
		out[i.item.WorkID] = relation
	}
	return out
}

func wantUnchanged(a []identity) map[string]string {
	out := map[string]string{}
	for _, i := range a {
		out[i.item.WorkID] = "matched snapshot:" + i.item.FindingID
	}
	return out
}

func TestComparisonUnchangedIdentityIncompleteClaims(t *testing.T) {
	for _, tc := range []struct{ status, action, outcome string }{
		{"protected_for_claim", "preserve", "unchanged"},
		{"confirmed_vulnerability", "repair", "open"},
		{"needs_review", "investigate", "held"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			left, right := unchangedCaptures(t, tc.status, tc.action)
			for _, hash := range []func(...string) string{framedDigest, func(...string) string { return "forced-collision" }} {
				a, z, g, b := relateCaptures(t, left, right, hash)
				for _, i := range slices.Concat(a, z) {
					if i.complete {
						t.Fatalf("fixture claim %s kept complete operand evidence", i.item.FindingID)
					}
				}
				if got, want := relationsByWork(a, z, g), wantUnchanged(a); !reflect.DeepEqual(got, want) {
					t.Fatalf("unchanged incomplete claims related as %v, want %v", got, want)
				}
				result, err := completeInventory(Comparison{}, a, z, g, compareCoverageTest(t, left, right), nil, b)
				if err != nil {
					t.Fatal(err)
				}
				for _, row := range result.Rows {
					if row.Outcome != tc.outcome || slices.Contains(row.Reasons, "relationship_ambiguous") ||
						len(row.Successors) != 1 || row.Successors[0].Basis != "snapshot" {
						t.Fatalf("unchanged row %s: outcome=%s reasons=%v successors=%+v, want %s", row.WorkID, row.Outcome, row.Reasons, row.Successors, tc.outcome)
					}
				}
				if len(result.New) != 0 || result.WholeCounts.CandidateResolved != 0 {
					t.Fatalf("unchanged capture reported additions %v or resolution %+v", result.New, result.WholeCounts)
				}
			}
		})
	}
}

// TestComparisonUnchangedIdentityStatusFlip changes only the judged status
// over unchanged cited source. The outcome follows the candidate's status and
// the informational reason records that no cited file moved.
func TestComparisonUnchangedIdentityStatusFlip(t *testing.T) {
	for _, tc := range []struct {
		before, after [2]string
		outcome       string
	}{
		{[2]string{"confirmed_vulnerability", "repair"}, [2]string{"protected_for_claim", "preserve"}, "candidate_resolved"},
		{[2]string{"protected_for_claim", "preserve"}, [2]string{"confirmed_vulnerability", "repair"}, "regressed"},
	} {
		t.Run(tc.outcome, func(t *testing.T) {
			left, right := unchangedCaptures(t, tc.before[0], tc.before[1])
			for n := range right.items {
				right.items[n].Status, right.items[n].Action = tc.after[0], tc.after[1]
			}
			a, z, g, b := relateCaptures(t, left, right, framedDigest)
			result, err := completeInventory(Comparison{}, a, z, g, compareCoverageTest(t, left, right), nil, b)
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range result.Rows {
				if row.Relation != "matched" || row.Outcome != tc.outcome || !slices.Contains(row.Reasons, "cited_source_unchanged") ||
					len(row.Successors) != 1 || !slices.Contains(row.Successors[0].Reasons, "cited_source_unchanged") {
					t.Fatalf("status flip row %s: relation=%s outcome=%s reasons=%v successors=%+v, want %s with cited_source_unchanged",
						row.WorkID, row.Relation, row.Outcome, row.Reasons, row.Successors, tc.outcome)
				}
			}
			if hasComparisonCoverageHold(result.Holds, "cited_source_unchanged") {
				t.Fatalf("informational reason became a hold: %v", result.Holds)
			}
		})
	}
}

func TestComparisonUnchangedIdentityOutranksWeakDecoy(t *testing.T) {
	left, right := unchangedCaptures(t, "confirmed_vulnerability", "repair")
	p, b := newFactPool(), new(budget)
	a, err := captureIdentities(left, b, p)
	if err != nil {
		t.Fatal(err)
	}
	z, err := captureIdentities(right, b, p)
	if err != nil {
		t.Fatal(err)
	}
	original := a[0]
	decoy := z[0]
	decoy.item.WorkID, decoy.item.FindingID, decoy.item.UseID = "work-decoy", "finding:decoy", "use:decoy"
	decoy.complete = false
	for _, tc := range []struct {
		name          string
		left, right   []identity
		want, missing map[string]string
	}{
		{"decoy candidate", []identity{original}, []identity{z[0], decoy},
			map[string]string{original.item.WorkID: "matched snapshot:" + original.item.FindingID}, nil},
		{"decoy original", []identity{original, decoy}, []identity{z[0]},
			map[string]string{original.item.WorkID: "matched snapshot:" + original.item.FindingID, "work-decoy": "missing"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !maybeCompatible(original, decoy) {
				t.Fatal("decoy must be weak-peer compatible with the original")
			}
			for _, hash := range []func(...string) string{framedDigest, func(...string) string { return "forced-collision" }} {
				for _, reverse := range []bool{false, true} {
					l, r := slices.Clone(tc.left), slices.Clone(tc.right)
					if reverse {
						slices.Reverse(l)
						slices.Reverse(r)
					}
					g, err := relate(l, r, new(budget), hash)
					if err != nil {
						t.Fatal(err)
					}
					if got := relationsByWork(l, r, g); !reflect.DeepEqual(got, tc.want) {
						t.Fatalf("decoy changed the unchanged identity: %v, want %v", got, tc.want)
					}
					for n, candidate := range r {
						if candidate.item.FindingID == decoy.item.FindingID && len(g.right[n]) != 0 {
							t.Fatalf("decoy candidate kept reverse links %v", g.right[n])
						}
					}
				}
			}
		})
	}
}

func TestComparisonUnchangedIdentityRequiresUnchangedCitedSource(t *testing.T) {
	sha := func(c byte) string { return strings.Repeat(string(c), 64) }
	for _, tc := range []struct {
		name         string
		setup        func(*boundCapture)
		before, edit func(*boundCapture)
		want         string
	}{
		{"same cited digests", nil, nil, nil, "matched"},
		{"edited cited file", nil, nil, changeHelper, "ambiguous"},
		{"edited cited file on the original side", nil, changeHelper, nil, "ambiguous"},
		{"cited digest disagrees with inventory", nil, nil, func(side *boundCapture) {
			setInput(side, "helper.py", sha('d'))
		}, "ambiguous"},
		{"cited file not read", nil, nil, func(side *boundCapture) {
			side.manifest.Target.Inputs = slices.DeleteFunc(side.manifest.Target.Inputs, func(o inputObservation) bool { return o.Path == "helper.py" })
		}, "ambiguous"},
		{"cited file changed during the scan", nil, nil, func(side *boundCapture) {
			side.manifest.Target.Inputs = append(side.manifest.Target.Inputs, inputObservation{Path: "helper.py", State: "changed"})
		}, "ambiguous"},
		{"unchanged related entry", citeThroughRelatedEntry, nil, nil, "matched"},
		{"edited file cited only by a related entry", citeThroughRelatedEntry, nil, func(side *boundCapture) {
			citeRelatedEntry(side, sha('f'))
		}, "ambiguous"},
		{"edited related entry on the original side", citeThroughRelatedEntry, func(side *boundCapture) {
			citeRelatedEntry(side, sha('f'))
		}, nil, "ambiguous"},
		{"unchanged grouped use", citeThroughGroupedUse(false), nil, nil, "matched"},
		{"edited file cited only by a grouped use", citeThroughGroupedUse(false), nil, func(side *boundCapture) {
			citeOtherUse(side, sha('f'))
		}, "ambiguous"},
		{"unchanged linked use", citeThroughGroupedUse(true), nil, nil, "matched"},
		{"edited file cited only by a linked use", citeThroughGroupedUse(true), nil, func(side *boundCapture) {
			citeOtherUse(side, sha('f'))
		}, "ambiguous"},
		{"unchanged check match", citeThroughCheckMatch(false), nil, nil, "matched"},
		{"edited file cited only by a check match on the invocation", citeThroughCheckMatch(false), nil, func(side *boundCapture) {
			setInput(side, "check.py", sha('f'))
			setCheckEvidence(side, sha('f'))
		}, "ambiguous"},
		{"unchanged logging witness", citeThroughCheckMatch(true), nil, nil, "matched"},
		{"edited file cited only by a logging witness for the use", citeThroughCheckMatch(true), nil, func(side *boundCapture) {
			setInput(side, "check.py", sha('f'))
			setCheckEvidence(side, sha('f'))
		}, "ambiguous"},
		{"edited file named only by a selector registration file", citeThroughCheckMatch(true), nil, func(side *boundCapture) {
			setInput(side, "selector.py", sha('f'))
		}, "ambiguous"},
		{"unchanged inventoried source path", nameSourcePath("route.py"), nil, nil, "matched"},
		{"edited file named only by an inventoried source path", nameSourcePath("route.py"), nil, func(side *boundCapture) {
			setInput(side, "route.py", sha('f'))
		}, "ambiguous"},
		{"route source path outside the inventory", nameSourcePath("/route/one"), nil, nil, "matched"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left, right := unchangedCaptures(t, "confirmed_vulnerability", "repair")
			for _, step := range []struct {
				change func(*boundCapture)
				sides  []*boundCapture
			}{{tc.setup, []*boundCapture{&left, &right}}, {tc.before, []*boundCapture{&left}}, {tc.edit, []*boundCapture{&right}}} {
				for _, side := range step.sides {
					if step.change != nil {
						step.change(side)
					}
				}
			}
			a, z, g, _ := relateCaptures(t, left, right, framedDigest)
			for n, i := range a {
				if got := g.relation(n, a, z); got != tc.want {
					t.Fatalf("%s related as %s, want %s", i.item.FindingID, got, tc.want)
				}
			}
		})
	}
}

func setInput(side *boundCapture, path, sha string) {
	for n, input := range side.manifest.Target.Inputs {
		if input.Path == path {
			side.manifest.Target.Inputs[n].Digest = nonempty(sha)
			return
		}
	}
	side.manifest.Target.Inputs = append(side.manifest.Target.Inputs,
		inputObservation{Path: path, State: "read", Roles: []string{"source"}, Digest: nonempty(sha), Size: new(int64(5))})
}

func relatedEvidence(sha string) evidence {
	return evidence{Kind: "entry_registration", Text: "route", Span: span{File: "related.py", StartLine: 1, EndLine: 1, EndByte: 5}, SHA256: sha}
}

// citeThroughRelatedEntry gives every invocation an input whose origin is a
// related entry registered in related.py, which nothing else cites.
func citeThroughRelatedEntry(side *boundCapture) {
	side.index.entries["entry:related"] = entry{ID: "entry:related", Kind: "unknown", Location: relatedEvidence(strings.Repeat("e", 64))}
	for id, inv := range side.index.invocations {
		input := coverageInput{Role: "body", Parameter: "related"}
		input.Origin.Kind, input.Origin.RelatedEntryID = "external", "entry:related"
		inv.Inputs = append(slices.Clone(inv.Inputs), input)
		side.index.invocations[id] = inv
	}
	setInput(side, "related.py", strings.Repeat("e", 64))
}

func citeRelatedEntry(side *boundCapture, sha string) {
	side.index.entries["entry:related"] = entry{ID: "entry:related", Kind: "unknown", Location: relatedEvidence(sha)}
	setInput(side, "related.py", sha)
}

func otherUseEvidence(sha string) evidence {
	return evidence{Kind: "sink", Text: "run()", Span: span{File: "grouped.py", StartLine: 1, EndLine: 1, EndByte: 5}, SHA256: sha}
}

// citeThroughGroupedUse groups or links every finding with a use whose sink
// is in grouped.py, which nothing else cites.
func citeThroughGroupedUse(linked bool) func(*boundCapture) {
	return func(side *boundCapture) {
		side.index.uses["use:grouped"] = scanUse{ID: "use:grouped", Sink: otherUseEvidence(strings.Repeat("e", 64))}
		for _, item := range side.items {
			f := side.index.findings[item.FindingID]
			if linked {
				f.LinkedUseIDs = []string{"use:grouped"}
			} else {
				f.GroupedUseIDs = []string{"use:grouped"}
			}
			side.index.findings[item.FindingID] = f
		}
		setInput(side, "grouped.py", strings.Repeat("e", 64))
	}
}

func citeOtherUse(side *boundCapture, sha string) {
	side.index.uses["use:grouped"] = scanUse{ID: "use:grouped", Sink: otherUseEvidence(sha)}
	setInput(side, "grouped.py", sha)
}

func TestComparisonUnchangedIdentityRequiresUniqueIDs(t *testing.T) {
	for _, tc := range []struct {
		name      string
		duplicate func(left, right *boundCapture)
		want      string
	}{
		{"unique IDs", func(_, _ *boundCapture) {}, "matched"},
		{"duplicate Use ID among candidates", func(_, right *boundCapture) {
			copy := right.items[0]
			copy.WorkID, copy.FindingID = "work-copy", "finding:copy"
			right.items = append(right.items, copy)
		}, "ambiguous"},
		{"duplicate Finding ID among originals", func(left, _ *boundCapture) {
			copy := left.items[0]
			copy.WorkID, copy.UseID = "work-copy", left.items[1].UseID
			left.items = append(left.items, copy)
		}, "ambiguous"},
		{"empty Finding ID", func(left, right *boundCapture) {
			left.items[0].FindingID, right.items[0].FindingID = "", ""
		}, "not matched"},
		{"empty Use ID", func(left, right *boundCapture) {
			for _, side := range []*boundCapture{left, right} {
				id := side.items[0].UseID
				side.index.uses[""] = side.index.uses[id]
				side.items[0].UseID = ""
			}
		}, "not matched"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left, right := unchangedCaptures(t, "confirmed_vulnerability", "repair")
			tc.duplicate(&left, &right)
			a, z, g, _ := relateCaptures(t, left, right, framedDigest)
			first := slices.IndexFunc(a, func(i identity) bool { return i.item.WorkID == left.items[0].WorkID })
			got := g.relation(first, a, z)
			if tc.want == "not matched" && got != "matched" && !slices.ContainsFunc(g.left[first], func(e matchPair) bool { return g.pairs[e] == "snapshot" }) {
				return
			}
			if got != tc.want {
				t.Fatalf("%s related as %s, want %s", a[first].item.FindingID, got, tc.want)
			}
		})
	}
}

func TestComparisonUnchangedIdentityChangedOperationStaysMissing(t *testing.T) {
	left, right := unchangedCaptures(t, "confirmed_vulnerability", "repair")
	changed := left.items[1]
	// The changed operation alone cites other.py, which the edit rewrote.
	citeOther := func(side *boundCapture, useID, sha string) {
		u := side.index.uses[changed.UseID]
		delete(side.index.uses, changed.UseID)
		u.ID, u.Context = useID, slices.Clone(u.Context)
		u.Context[len(u.Context)-1] = evidence{Kind: "helper_call", Text: "other()", Span: span{File: "other.py", StartLine: 1, EndLine: 1, EndByte: 7}, SHA256: sha}
		side.index.uses[useID] = u
		side.manifest.Target.Inputs = append(side.manifest.Target.Inputs,
			inputObservation{Path: "other.py", State: "read", Roles: []string{"source"}, Digest: nonempty(sha), Size: new(int64(7))})
	}
	citeOther(&left, changed.UseID, strings.Repeat("e", 64))
	citeOther(&right, "use:changed", strings.Repeat("f", 64))
	for n := range right.manifest.Claims {
		claim := &right.manifest.Claims[n]
		if claim.FindingID == changed.FindingID {
			claim.FindingID, claim.UseID = "finding:changed", "use:changed"
			claim.Descriptor.Operation.Name = nonempty("changed_operation")
		}
	}
	for n := range right.manifest.Judgment.Uses {
		if right.manifest.Judgment.Uses[n].UseID == changed.UseID {
			right.manifest.Judgment.Uses[n].UseID = "use:changed"
		}
	}
	right.items[1].FindingID, right.items[1].UseID, right.items[1].WorkID = "finding:changed", "use:changed", "work-changed"
	a, z, g, b := relateCaptures(t, left, right, framedDigest)
	want := map[string]string{
		left.items[0].WorkID: "matched snapshot:" + left.items[0].FindingID,
		changed.WorkID:       "missing",
	}
	if got := relationsByWork(a, z, g); !reflect.DeepEqual(got, want) {
		t.Fatalf("changed operation related as %v, want %v", got, want)
	}
	result, err := completeInventory(Comparison{}, a, z, g, compareCoverageTest(t, left, right), nil, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.New) != 1 || result.New[0].FindingID != "finding:changed" {
		t.Fatalf("changed operation addition = %+v, want finding:changed", result.New)
	}
	for _, row := range result.Rows {
		if slices.Contains(row.Reasons, "relationship_ambiguous") {
			t.Fatalf("row %s stayed ambiguous: %+v", row.WorkID, row)
		}
	}
}

// TestComparisonUnchangedIdentityOutranksLogicalDuplicate keeps two identical
// complete operations at different offsets in unchanged source. Each one's
// unchanged identity distinguishes it from the other's logical equivalence.
func TestComparisonUnchangedIdentityOutranksLogicalDuplicate(t *testing.T) {
	left, right := comparisonFixtureCapture(t, "before"), comparisonFixtureCapture(t, "before")
	for _, side := range []*boundCapture{&left, &right} {
		original := side.items[0]
		u := side.index.uses[original.UseID]
		u.ID = "use:duplicate"
		u.Sink.Span.StartByte++
		side.index.uses[u.ID] = u
		for _, claim := range side.manifest.Claims {
			if claim.FindingID == original.FindingID {
				claim.FindingID, claim.UseID = "finding:duplicate", u.ID
				side.manifest.Claims = append(side.manifest.Claims, claim)
				break
			}
		}
		duplicate := original
		duplicate.WorkID, duplicate.FindingID, duplicate.UseID = "work-duplicate", "finding:duplicate", u.ID
		side.items = append(side.items, duplicate)
	}
	for _, hash := range []func(...string) string{framedDigest, func(...string) string { return "forced-collision" }} {
		a, z, g, _ := relateCaptures(t, left, right, hash)
		for _, i := range a {
			if !i.complete {
				t.Fatalf("fixture claim %s lost complete evidence", i.item.FindingID)
			}
		}
		if got, want := relationsByWork(a, z, g), wantUnchanged(a); !reflect.DeepEqual(got, want) {
			t.Fatalf("unchanged duplicate operations related as %v, want %v", got, want)
		}
	}
}

// citeThroughCheckMatch records a logging check match whose call is in
// check.py and whose selector names selector.py, neither cited elsewhere. It
// is keyed by the invocation or, for a witness, by the use alone.
func citeThroughCheckMatch(byUse bool) func(*boundCapture) {
	return func(side *boundCapture) {
		side.report.CheckMatches = nil
		for _, item := range side.items {
			match := checkMatch{CheckID: "logging-check", EntryID: item.EntryID, InvocationID: item.InvocationContextID,
				Logging: &loggingWitness{Selector: loggingSelector{Kind: "http", RegistrationFile: "selector.py"},
					Operation: &loggingOperation{Call: checkEvidence(strings.Repeat("e", 64))}}}
			if byUse {
				match.InvocationID, match.Logging.UseID = "", item.UseID
			}
			side.report.CheckMatches = append(side.report.CheckMatches, match)
		}
		setInput(side, "check.py", strings.Repeat("e", 64))
		setInput(side, "selector.py", strings.Repeat("e", 64))
	}
}

func checkEvidence(sha string) evidence {
	return evidence{Kind: "log_call", Text: "log()", Span: span{File: "check.py", StartLine: 1, EndLine: 1, EndByte: 5}, SHA256: sha}
}

func setCheckEvidence(side *boundCapture, sha string) {
	for n := range side.report.CheckMatches {
		side.report.CheckMatches[n].Logging.Operation.Call = checkEvidence(sha)
	}
}

// nameSourcePath sets the HTTP source path of every entry. A path is read
// into the inventory only when it does not look like a route.
func nameSourcePath(path string) func(*boundCapture) {
	return func(side *boundCapture) {
		for id, e := range side.index.entries {
			if e.HTTP == nil {
				continue
			}
			http := *e.HTTP
			http.SourcePath = path
			e.HTTP = &http
			side.index.entries[id] = e
		}
		if !strings.HasPrefix(path, "/") {
			setInput(side, path, strings.Repeat("e", 64))
		}
	}
}

// TestComparisonUnchangedIdentityFlipIsNotHistoryHold feeds a status-flip row
// from an unchanged identity to the history chain, which must not turn its
// informational reason into a hold.
func TestComparisonUnchangedIdentityFlipIsNotHistoryHold(t *testing.T) {
	left, right := unchangedCaptures(t, "confirmed_vulnerability", "repair")
	for n := range right.items {
		right.items[n].Status, right.items[n].Action = "protected_for_claim", "preserve"
	}
	a, z, g, b := relateCaptures(t, left, right, framedDigest)
	result, err := completeInventory(Comparison{}, a, z, g, compareCoverageTest(t, left, right), nil, b)
	if err != nil {
		t.Fatal(err)
	}
	row := result.Rows[0]
	if !slices.Contains(row.Reasons, "cited_source_unchanged") {
		t.Fatalf("fixture row lacks the informational reason: %+v", row)
	}
	pair := testHistoryComparison("pair", []ComparisonRow{row}, right.items...)
	h := verificationChain{budget: new(budget)}
	obs := historyObservation("after", Pins{})
	if err := h.addObservationEdges(&obs, historyRelation{row, pair, 0}, map[string]bool{}); err != nil {
		t.Fatal(err)
	}
	if hasComparisonCoverageHold(obs.Holds, "cited_source_unchanged") {
		t.Fatalf("history turned the informational reason into a hold: %v", obs.Holds)
	}
}

// TestOperandRolesUnchanged: the unchanged-identity rule accepts equal roles
// and roles that exactly one side did not record, and nothing else.
func TestOperandRolesUnchanged(t *testing.T) {
	side := func(unknowns []string, roles ...[]string) identity {
		var operands []descriptorOperand
		for n, r := range roles {
			operands = append(operands, descriptorOperand{DependencyIndex: n, Roles: r})
		}
		i := identity{roles: comparisonValue(operands), unknowns: unknowns}
		i.review.Operands = operands
		return i
	}
	none, filter, update := []string{}, []string{"filter"}, []string{"update"}
	unrecorded := []string{"operand_unrecorded"}
	for _, tc := range []struct {
		name string
		a, z identity
		want bool
	}{
		{"equal roles", side(nil, filter), side(nil, filter), true},
		{"recorded on one side only", side(unrecorded, none), side(nil, filter), true},
		{"recorded on the other side only", side(nil, filter), side(unrecorded, none), true},
		{"one-sided per dependency", side(unrecorded, none, update), side(nil, filter, update), true},
		{"different recorded roles", side(nil, filter), side(nil, update), false},
		{"one recorded role set differs", side(unrecorded, none, filter), side(nil, filter, update), false},
		{"different dependency count", side(unrecorded, none), side(nil, filter, filter), false},
		{"other unknown differs", side([]string{"caller_unrecorded", "operand_unrecorded"}, none), side(nil, filter), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := operandRolesUnchanged(tc.a, tc.z); got != tc.want {
				t.Fatalf("operandRolesUnchanged = %v, want %v", got, tc.want)
			}
		})
	}
}
