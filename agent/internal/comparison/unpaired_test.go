package comparison

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

const unpairedRow = `{"kind":"advisory","id":"r-1","project":{"dir":".","ecosystem":"npm"},"outcome":"inconclusive","match_basis":"ambiguous",
	"subject":"leaf","reasons":["ambiguous_lineage"],
	"advisory":{"key":"GHSA-a@npm/leaf","before":{"ids":["GHSA-a"],"affected":"<2.0.0"},"after":null},
	"before":{"present":true,"units":[{"id":"c-1"},{"id":"c-2"}]},
	"after":{"present":true,"affected":[],"units":[{"id":"c-3","name":"leaf","version":"2.0.0"},{"id":"c-4","name":"leaf","version":"2.1.0"},{"id":"c-5","name":"leaf","version":"2.1.0"}]}}`

func TestUnpairedCopies(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*detailRow, intake.Versions)
		want   string // "" when the row is not explained
	}{
		{"none in the range", func(*detailRow, intake.Versions) {}, "none"},
		{"a copy of another row in the range", func(_ *detailRow, v intake.Versions) { v["npm:."]["leaf"] = []string{"1.9.0"} }, "some"},
		{"still reported beside an unreadable version", func(r *detailRow, _ intake.Versions) {
			r.Advisory.After, r.After.Units[0].Version = &advisoryFacts{Affected: "<2.0.0"}, "2.0.0-rc.1"
		}, "some"},
		{"not matched to one advisory of the changed capture", func(r *detailRow, _ intake.Versions) { r.Advisory.Key += "#before" }, "unknown"},
		{"not matched, but in the range", func(r *detailRow, v intake.Versions) {
			r.Advisory.Key += "#before"
			v["npm:."]["leaf"] = []string{"1.9.0"}
		}, "some"},
		{"in the range of the changed feed only", func(r *detailRow, _ intake.Versions) {
			r.Advisory.After = &advisoryFacts{Affected: "<2.0.5"}
		}, "some"},
		{"no range", func(r *detailRow, _ intake.Versions) { r.Advisory.Before.Affected = "" }, "unknown"},
		{"unreadable range", func(r *detailRow, _ intake.Versions) { r.Advisory.Before.Affected = "before two" }, "unknown"},
		{"copy without a version", func(r *detailRow, _ intake.Versions) { r.After.Units[0].Version = "" }, "unknown"},
		{"prerelease", func(r *detailRow, _ intake.Versions) { r.After.Units[0].Version = "2.0.0-rc.1" }, "unknown"},
		{"one in the range beside an unreadable one", func(r *detailRow, _ intake.Versions) {
			r.After.Units[0].Version, r.After.Units[1].Version = "", "1.0.0"
		}, "some"},
		{"one old and one new copy", func(r *detailRow, _ intake.Versions) {
			r.Before.Units, r.After.Units = r.Before.Units[:1], r.After.Units[:1]
		}, ""},
		{"no copy left", func(r *detailRow, _ intake.Versions) {
			r.Before.Units, r.After.Units = append(r.Before.Units, r.Before.Units[0]), nil
		}, ""},
		{"another reason", func(r *detailRow, _ intake.Versions) { r.Reasons = []string{"detection_not_comparable"} }, ""},
		{"cleared", func(r *detailRow, _ intake.Versions) { r.Outcome = "cleared" }, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var row detailRow
			if err := json.Unmarshal([]byte(unpairedRow), &row); err != nil {
				t.Fatal(err)
			}
			versions := intake.Versions{"npm:.": {"leaf": {"2.0.0", "2.1.0"}}}
			tc.change(&row, versions)
			if !row.unpairedCopies() {
				if tc.want != "" {
					t.Fatal("row not explained")
				}
				return
			}
			got := Result{unpaired: []detailRow{row}}.UnpairedCopies(versions)
			if len(got) != 1 || got[0].LockedAffected != tc.want || got[0].CopiesBefore != 2 || got[0].CopiesAfter != 3 ||
				got[0].Project != "npm:." || got[0].Name != "leaf" || !slices.Equal(got[0].AdvisoryIDs, []string{"GHSA-a"}) {
				t.Fatalf("got %+v", got)
			}
		})
	}
}
