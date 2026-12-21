package cli_test

import (
	"maps"
	"strings"
	"testing"
)

// heldCaptures is the saved captures of the suite whose items are held: both
// pinned data-exposure reports and each claim-coverage edit of the reference
// pair.
func heldCaptures(t *testing.T) map[string]string {
	t.Helper()
	dirs := map[string]string{"data-exposure/free": exposurePair(t, "free", exposureCase{}), "data-exposure/judged": exposurePair(t, "judged", exposureCase{})}
	for _, name := range []string{"blocker", "unclassified", "unresolved limit", "resolved limit", "unmeasured row only", "measured control"} {
		dirs["coverage/"+name], _ = coverageCase(t, name)
	}
	return dirs
}

// TestHoldTriggerExpand is 363.1 on held captures: each v2 item with its
// trigger positions resolved is the packet v1 item of the same work ID,
// holds included, and the data-exposure reports, whose items share
// triggers, store fewer rows than their items name.
func TestHoldTriggerExpand(t *testing.T) {
	t.Parallel()
	for name, dir := range heldCaptures(t) {
		t.Run(name, func(t *testing.T) {
			work := sortedValues(intakeWorkIDs(t, dir))
			v1 := runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", work...), 0)
			v2 := runPacketV2(t, packetV2Request(intakeRequest(dir), "work_ids", work...), 0)
			occurrences := 0
			for n, p := range tableRows(v2, "packets") {
				want, got := scanJSON(t, tableRows(v1, "packets")[n]), scanJSON(t, expandV2(v2, p))
				if string(want) != string(got) {
					t.Errorf("item %d differs from packet v1:\n v1 %s\n v2 %s", n, want, got)
				}
				for _, h := range p["holds"].([]any) {
					occurrences += len(h.(map[string]any)["triggers"].([]any))
				}
			}
			distinct := len(v2["hold_triggers"].([]any))
			if strings.HasPrefix(name, "data-exposure/") && (distinct == 0 || occurrences <= distinct) {
				t.Errorf("%d occurrences of %d distinct triggers; the report's items share triggers", occurrences, distinct)
			}
			t.Logf("%s: %d items, %d trigger occurrences, %d distinct", name, len(work), occurrences, distinct)
		})
	}
}

// TestHoldTriggerSchema is 363.5: the schema takes a response with the
// table and rejects one in the older form (trigger objects on the item and
// no table), one without hold_triggers, an item with a trigger object beside
// the table, a position that is negative, a fraction or a string, and a
// hold whose reason is none of packet v1's.
func TestHoldTriggerSchema(t *testing.T) {
	t.Parallel()
	dir := exposurePair(t, "free", exposureCase{})
	fresh := runPacketV2(t, packetV2Request(intakeRequest(dir), "work_ids", sortedValues(intakeWorkIDs(t, dir))...), 0)
	const name = "zazzles.agent.scan-packet.v2.schema.json"
	schemas := agentSchemas(t)
	firstHold := func(doc map[string]any) map[string]any {
		for _, p := range tableRows(doc, "packets") {
			if holds := p["holds"].([]any); len(holds) > 0 {
				return holds[0].(map[string]any)
			}
		}
		t.Fatal("no item is held")
		return nil
	}
	for _, tc := range []struct {
		name   string
		change func(doc map[string]any)
	}{
		{"the older form", func(doc map[string]any) {
			for _, p := range tableRows(doc, "packets") {
				p["holds"] = expandV2(doc, p)["holds"]
			}
			delete(doc, "hold_triggers")
		}},
		{"no hold_triggers", func(doc map[string]any) { delete(doc, "hold_triggers") }},
		{"null hold_triggers", func(doc map[string]any) { doc["hold_triggers"] = nil }},
		{"a trigger object beside the table", func(doc map[string]any) {
			hold := firstHold(doc)
			hold["triggers"] = []any{doc["hold_triggers"].([]any)[0]}
		}},
		{"a negative position", func(doc map[string]any) { firstHold(doc)["triggers"] = []any{-1.0} }},
		{"a fractional position", func(doc map[string]any) { firstHold(doc)["triggers"] = []any{0.5} }},
		{"a position as a string", func(doc map[string]any) { firstHold(doc)["triggers"] = []any{"0"} }},
		{"a table row that is no trigger", func(doc map[string]any) { doc["hold_triggers"].([]any)[0] = 0.0 }},
		{"a hold with an unknown reason", func(doc map[string]any) { firstHold(doc)["reason"] = "no_such_reason" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := decodeSaved(t, scanJSON(t, fresh))
			tc.change(doc)
			if schemas.valid(name, schemas.file(name), doc) {
				t.Error("the schema takes it")
			}
		})
	}
	if doc := maps.Clone(fresh); !schemas.valid(name, schemas.file(name), doc) {
		t.Error("the schema refuses a fresh response")
	}
}
