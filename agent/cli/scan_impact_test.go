package cli_test

import (
	"fmt"
	"maps"
	"slices"
	"testing"
)

// tenRouteReport is the example of 350.26 as the Agent reads it: ten pages
// reach one problem of the shared function at line 10, and the first page
// holds two problems of its own at lines 50 and 60. shared and local change
// the records of each.
func tenRouteReport(t *testing.T, shared, local func(use, finding map[string]any)) string {
	t.Helper()
	entries := make([][]builtRecord, 10)
	for n := range entries {
		entries[n] = []builtRecord{{line: 10, like: likeConfirmed, change: shared}}
	}
	entries[0] = append(entries[0], builtRecord{line: 50, like: likeConfirmed, change: local}, builtRecord{line: 60, like: likeConfirmed, change: local})
	return writeScanPair(t, scanJSON(t, buildReport(t, []builtFunction{{"shared", 5, 15}}, entries)), nil)
}

// homeLine is the rank, kind, worst outcome and impact of a repair row or
// an index line.
func homeLine(row map[string]any) string {
	impact := "null"
	if n, ok := row["impact_entries"].(float64); ok {
		impact = fmt.Sprint(n)
	}
	return fmt.Sprintf("%v %v %v %s", row["repair_rank"], row["kind"], row["worst"], impact)
}

func homeLines(rows []map[string]any) []string {
	var out []string
	for _, row := range rows {
		out = append(out, homeLine(row))
	}
	return out
}

// TestPacketImpactOrder is 350.26 for the Agent: the ten-route example
// gives the card rank 1 with impact 10 of ten entries and the first page's
// own problems rank 2 with impact 1, both ways round. Vulnerable and
// Exposed share one priority, so the more entries decide.
func TestPacketImpactOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		shared, local func(use, finding map[string]any)
		want          []string
	}{
		{"exposed shared", exposed, nil, []string{"1 card exposed 10", "2 route vulnerable 1"}},
		{"vulnerable shared", nil, exposed, []string{"1 card vulnerable 10", "2 route exposed 1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := tenRouteReport(t, tc.shared, tc.local)
			rows := tableRows(askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...), "repair_order")
			if got := homeLines(rows); !slices.Equal(got, tc.want) {
				t.Fatalf("repair_order is %q, want %q", got, tc.want)
			}
			if rows[0]["entries_total"] != 10.0 || rows[0]["entries_active"] != 10.0 || rows[1]["entries_total"] != 1.0 {
				t.Errorf("the card verifies %v entries, the route %v", rows[0]["entries_total"], rows[1]["entries_total"])
			}
		})
	}
}

// TestImpactPageAndIndex is 350.27 for the Agent: the index and the packet
// give every home the same rank, worst outcome and impact; a packet that
// selects only the route keeps its rank 2 (T5); selectors that overlap give
// each item once.
func TestImpactPageAndIndex(t *testing.T) {
	t.Parallel()
	dir := tenRouteReport(t, exposed, nil)
	lines := tableRows(runScanIndex(t, indexRequestOf(intakeRequest(dir), "card", "route", "setting"), 0), "lines")
	if got := homeLines(lines); !slices.Equal(got, []string{"1 card exposed 10", "2 route vulnerable 1"}) {
		t.Fatalf("the index is %q", got)
	}
	route := lines[1]
	if route["kinds"] != nil || route["name"] != nil || route["function_id"] != nil || route["problems"] != nil || route["entries_total"] != 1.0 || len(stringList(route["work_ids"])) != 2 {
		t.Errorf("the route line is %v", route)
	}
	only := tableRows(askPacketV2(t, dir, "work_ids", stringList(route["work_ids"])...), "repair_order")
	if got := homeLines(only); !slices.Equal(got, []string{"2 route vulnerable 1"}) {
		t.Errorf("a packet of the route alone gives %q", got)
	}
	card := tableRows(askPacketV2(t, dir, "card_ids", lines[0]["id"].(string)), "repair_order")
	if got := homeLines(card); !slices.Equal(got, []string{"1 card exposed 10"}) {
		t.Errorf("a packet of the card alone gives %q", got)
	}
	work := sortedValues(intakeWorkIDs(t, dir))
	both := tableRows(askPacketV2(t, dir, "work_ids", work...), "repair_order")
	if got := homeLines(both); !slices.Equal(got, homeLines(lines)) {
		t.Errorf("a packet of every work ID gives %q, the index %q", got, homeLines(lines))
	}
}

// TestImpactWire is the schema part of 350.28 (T3): impact_entries is on
// every repair row and index line, null or a count of at least one; a row
// without the key, or with zero or a negative count, does not fit. The
// writer's and the saved reader's bounds are TestWriterImpactBounds and
// TestSavedImpactBounds.
func TestImpactWire(t *testing.T) {
	t.Parallel()
	dir := tenRouteReport(t, exposed, nil)
	schemas := agentSchemas(t)
	packet := askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...)
	index := runScanIndex(t, indexRequestOf(intakeRequest(dir), "card", "route", "setting"), 0)
	for _, doc := range []struct {
		schema, table string
		v             map[string]any
	}{{"zazzles.agent.scan-packet.v2.schema.json", "repair_order", packet}, {"zazzles.agent.scan-index.v1.schema.json", "lines", index}} {
		for _, tc := range []struct {
			name  string
			value any
			fits  bool
		}{{"null", nil, true}, {"one", 1.0, true}, {"missing", "missing", false}, {"zero", 0.0, false}, {"negative", -1.0, false}, {"text", "2", false}} {
			changed := decodeSaved(t, scanJSON(t, doc.v))
			row := changed[doc.table].([]any)[1].(map[string]any)
			if tc.value == "missing" {
				delete(row, "impact_entries")
			} else {
				row["impact_entries"] = tc.value
			}
			if got := schemas.valid(doc.schema, schemas.file(doc.schema), changed); got != tc.fits {
				t.Errorf("%s: impact_entries %s fits %v", doc.schema, tc.name, got)
			}
		}
	}
	// Each work ID stands in one repair row.
	seen := map[string]int{}
	for _, row := range tableRows(packet, "repair_order") {
		for _, id := range stringList(row["work_ids"]) {
			seen[id]++
		}
	}
	if want := sortedValues(intakeWorkIDs(t, dir)); len(seen) != len(want) || slices.ContainsFunc(slices.Collect(maps.Values(seen)), func(n int) bool { return n != 1 }) {
		t.Errorf("work IDs in repair rows: %v", seen)
	}
}
