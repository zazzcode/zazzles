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
	for _, tc := range []struct {
		name   string
		change func(*boundCapture)
		want   string
	}{
		{"same cited digests", func(*boundCapture) {}, "matched"},
		{"edited cited file", func(side *boundCapture) { changeHelper(side) }, "ambiguous"},
		{"cited digest disagrees with inventory", func(side *boundCapture) {
			for n, input := range side.manifest.Target.Inputs {
				if input.Path == "helper.py" {
					side.manifest.Target.Inputs[n].Digest = nonempty(strings.Repeat("d", 64))
				}
			}
		}, "ambiguous"},
		{"cited file not read", func(side *boundCapture) {
			side.manifest.Target.Inputs = slices.DeleteFunc(side.manifest.Target.Inputs, func(o inputObservation) bool { return o.Path == "helper.py" })
		}, "ambiguous"},
		{"cited file changed during the scan", func(side *boundCapture) {
			side.manifest.Target.Inputs = append(side.manifest.Target.Inputs, inputObservation{Path: "helper.py", State: "changed"})
		}, "ambiguous"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left, right := unchangedCaptures(t, "confirmed_vulnerability", "repair")
			tc.change(&right)
			a, z, g, _ := relateCaptures(t, left, right, framedDigest)
			for n, i := range a {
				if got := g.relation(n, a, z); got != tc.want {
					t.Fatalf("%s related as %s, want %s", i.item.FindingID, got, tc.want)
				}
			}
		})
	}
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
	} {
		t.Run(tc.name, func(t *testing.T) {
			left, right := unchangedCaptures(t, "confirmed_vulnerability", "repair")
			tc.duplicate(&left, &right)
			a, z, g, _ := relateCaptures(t, left, right, framedDigest)
			first := slices.IndexFunc(a, func(i identity) bool { return i.item.WorkID == left.items[0].WorkID })
			if got := g.relation(first, a, z); got != tc.want {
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
