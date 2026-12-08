package digest

import (
	"maps"
	"slices"
	"testing"
)

// TestCopyStatesMatchRecords checks that the per-copy dispositions Build reports agree with the
// records: each row clears the copies it counts, each residual line leaves the copies it
// counts, and every affected copy has one disposition.
func TestCopyStatesMatchRecords(t *testing.T) {
	for name, f := range map[string]*fixture{"two-controllers": twoControllers(t), "partial-unknown": partialUnknown(t)} {
		t.Run(name, func(t *testing.T) {
			res := built(t, f.input())
			clears, lines := map[string]int{}, map[string]int{}
			for _, c := range res.Copies {
				switch {
				case c.ClearedBy != "" && c.Line == "":
					clears[c.ClearedBy]++
				case c.ClearedBy == "" && c.Line != "":
					lines[c.Line]++
				default:
					t.Errorf("copy %s has no single disposition: %+v", c.ID, c)
				}
			}
			wantClears, wantLines := map[string]int{}, map[string]int{}
			for _, r := range res.Records {
				if r.Order != nil && r.Clears != nil && r.Clears.Copies > 0 {
					wantClears[r.ID] = r.Clears.Copies
				}
				for _, cause := range r.Residual {
					wantLines[cause.ID] = cause.Copies
				}
				if r.Kind == KindResidual {
					wantLines[r.ID] = r.Affected.Copies
				}
			}
			if !maps.Equal(clears, wantClears) || !maps.Equal(lines, wantLines) {
				t.Fatalf("clears %v want %v; lines %v want %v", clears, wantClears, lines, wantLines)
			}
		})
	}
}

// TestParseTotalsRoundTrip checks that the totals read back from a rendered digest.md equal
// the header's.
func TestParseTotalsRoundTrip(t *testing.T) {
	for name, f := range map[string]*fixture{"two-controllers": twoControllers(t), "partial-unknown": partialUnknown(t)} {
		t.Run(name, func(t *testing.T) {
			res := built(t, f.input())
			markdown, _ := Render(res.Header, res.Records)
			got, err := ParseTotals(markdown)
			if err != nil {
				t.Fatal(err)
			}
			want := res.Header.Totals()
			if !maps.Equal(got.ByScope, want.ByScope) || !maps.Equal(got.ByBand, want.ByBand) || got.UnknownStatus != want.UnknownStatus ||
				got.Partial != want.Partial || got.NotComputed != want.NotComputed || !slices.Equal(got.Limits, want.Limits) {
				t.Fatalf("parsed %+v, header %+v", got, want)
			}
			if name == "partial-unknown" && (want.UnknownStatus == 0 && !want.Partial) {
				t.Fatal("partial-unknown fixture states neither partial nor unknown copies")
			}
		})
	}
	if _, err := ParseTotals([]byte("not a digest\n")); err == nil {
		t.Fatal("a file without the title line was read as a digest")
	}
}
