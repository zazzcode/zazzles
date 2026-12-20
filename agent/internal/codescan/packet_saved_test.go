package codescan

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// savedV2Response asks for a packet v2 of the cards capture with the given
// work IDs, or every work ID, and returns the response decoded.
func savedV2Response(t *testing.T, pick func(work []string) []string) map[string]any {
	t.Helper()
	findings := readTestFile(t, cardCaptureRoot, cardRule, "cards", "findings.json")
	c, _ := loadTestCapture(t, findings)
	var work []string
	for _, item := range c.items {
		work = append(work, item.WorkID)
	}
	slices.Sort(work)
	if pick != nil {
		work = pick(work)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "findings.json"), findings, 0o600); err != nil {
		t.Fatal(err)
	}
	request := map[string]any{"schema": packetSchemaV2, "capture": map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": dir},
		"work_ids": work}
	raw, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "request.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code, err := RunPacket(path, &out); code != 0 || err != nil {
		t.Fatalf("packet v2: exit %d, %v", code, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// saveDoc writes a response as an agent saves it and returns its path.
func saveDoc(t *testing.T, doc map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "packet.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func repairRows(doc map[string]any) []map[string]any {
	var rows []map[string]any
	for _, v := range doc["repair_order"].([]any) {
		rows = append(rows, v.(map[string]any))
	}
	return rows
}

// TestSavedImpactBounds is 350.30 on a saved packet v2 response. Planning
// reads rank, worst and impact of every row and refuses an older response
// without impact_entries, which the review log still reads. Some rows
// without it, each bad value, rows out of rank order, a work ID in two rows
// and a member or item without its row are refused by both readers; a
// partial response may skip ranks.
func TestSavedImpactBounds(t *testing.T) {
	fresh := savedV2Response(t, nil)
	rows, err := ReadSavedRepairOrder(saveDoc(t, fresh))
	if err != nil || len(rows) != len(repairRows(fresh)) {
		t.Fatalf("a fresh response gives %d rows, %v", len(rows), err)
	}
	var repair, other int = -1, -1
	for n, r := range rows {
		if r.Rank != n+1 {
			t.Errorf("row %d has the rank %d in a full selection", n, r.Rank)
		}
		switch {
		case r.ImpactEntries != nil && *r.EntriesActive > 1 && repair < 0:
			repair = n
		case r.ImpactEntries == nil && r.EntriesTotal != nil && *r.EntriesTotal > 0 && other < 0:
			other = n
		}
	}
	if repair < 0 || other < 0 {
		t.Fatalf("the capture has no repair row with an impact above 1 or no row without repair work: %+v", rows)
	}

	change := func(edit func(doc map[string]any)) string {
		doc := savedV2Response(t, nil)
		edit(doc)
		return saveDoc(t, doc)
	}
	older := change(func(doc map[string]any) {
		for _, r := range repairRows(doc) {
			delete(r, "impact_entries")
		}
	})
	if items, err := ReadSavedPacket(older, nil); err != nil || len(items) != len(fresh["packets"].([]any)) {
		t.Errorf("the review log cannot read an older response: %d items, %v", len(items), err)
	}
	if _, err := ReadSavedRepairOrder(older); err == nil || !strings.Contains(err.Error(), "this saved packet has no impact_entries; request scan-packet again from its bound capture") {
		t.Errorf("planning reads an older response: %v", err)
	}

	set := func(row int, v any) func(doc map[string]any) {
		return func(doc map[string]any) { repairRows(doc)[row]["impact_entries"] = v }
	}
	active := int((repairRows(fresh)[repair]["entries_active"]).(float64))
	for _, tc := range []struct {
		name string
		edit func(doc map[string]any)
		want string
	}{
		{"absent on one row", func(doc map[string]any) { delete(repairRows(doc)[repair], "impact_entries") }, errSavedImpact.Error()},
		{"a string", set(repair, "2"), errSavedImpact.Error()},
		{"a fraction", set(repair, 1.5), errSavedImpact.Error()},
		{"negative", set(repair, -1), errSavedImpact.Error()},
		{"zero", set(repair, 0), errSavedImpact.Error()},
		{"above the active entries", set(repair, active+1), errSavedImpact.Error()},
		{"null on a repair of recorded reach", set(repair, nil), errSavedImpact.Error()},
		{"an impact without repair work", set(other, 1), errSavedImpact.Error()},
		{"rows out of rank order", func(doc map[string]any) {
			list := doc["repair_order"].([]any)
			list[0], list[1] = list[1], list[0]
		}, "invalid_schema: saved repair rows are not in ascending rank order"},
		{"a zero rank", func(doc map[string]any) { repairRows(doc)[0]["repair_rank"] = 0 }, "invalid_schema: a saved repair row is invalid"},
		{"an unknown outcome", func(doc map[string]any) { repairRows(doc)[0]["worst"] = "confirmed" }, "invalid_schema: a saved repair row is invalid"},
		{"a work ID in two rows", func(doc map[string]any) {
			list := repairRows(doc)
			list[1]["work_ids"] = append(list[1]["work_ids"].([]any), list[0]["work_ids"].([]any)[0])
		}, "invalid_schema: a work ID stands in two saved repair rows"},
		{"a member without its row", func(doc map[string]any) {
			list := repairRows(doc)
			list[len(list)-1]["work_ids"] = list[len(list)-1]["work_ids"].([]any)[1:]
		}, "stands in no repair row"},
		{"an item whose home is another row", func(doc map[string]any) {
			item := doc["packets"].([]any)[0].(map[string]any)
			for _, r := range repairRows(doc) {
				if r["kind"] == "card" && !slices.Contains(r["work_ids"].([]any), item["work_id"]) {
					item["home"] = map[string]any{"kind": "shared", "card_id": r["id"]}
					return
				}
			}
		}, "invalid_schema: a saved packet item's home is not its repair row"},
	} {
		path := change(tc.edit)
		if _, err := ReadSavedRepairOrder(path); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: planning gives %v", tc.name, err)
		}
		if _, err := ReadSavedPacket(path, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: the review log gives %v", tc.name, err)
		}
	}

	// A partial response keeps the ranks of the whole report and may skip.
	partial := savedV2Response(t, func(work []string) []string {
		var keep []string
		for _, r := range repairRows(fresh) {
			if n := int(r["repair_rank"].(float64)); n == 2 || n == len(rows) {
				keep = append(keep, r["work_ids"].([]any)[0].(string))
			}
		}
		slices.Sort(keep)
		return keep
	})
	got, err := ReadSavedRepairOrder(saveDoc(t, partial))
	if err != nil || len(got) != 2 || got[0].Rank != 2 || got[1].Rank != len(rows) {
		t.Errorf("a partial response gives %+v, %v", got, err)
	}
	for _, r := range got {
		full := rows[r.Rank-1]
		if r.Kind != full.Kind || r.ID != full.ID || r.Worst != full.Worst || !equalInt(r.ImpactEntries, full.ImpactEntries) {
			t.Errorf("rank %d in a partial response is %+v, in the full one %+v", r.Rank, r, full)
		}
	}
}

func equalInt(a, b *int) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// TestWriterImpactBounds is the writer's side of the validation boundary:
// an item whose impact breaks the bound is refused before any response.
func TestWriterImpactBounds(t *testing.T) {
	c, prose := loadTestCapture(t, readTestFile(t, cardCaptureRoot, cardRule, "cards", "findings.json"))
	h := mustHomeIndex(t, c, prose)
	for n := range h.repair {
		it := h.repair[n]
		if err := it.checkImpact(); err != nil {
			t.Fatalf("item %s %s: %v", it.kind, it.id, err)
		}
		active, total := it.reach()
		for _, v := range []int{0, -1, 1 + max(len(it.entries), it.active)} {
			bad := it
			bad.impact = &v
			if bad.checkImpact() == nil {
				t.Errorf("item %s %s (worst %s, %v of %v entries) takes the impact %d", it.kind, it.id, it.worst.Key(), active, total, v)
			}
		}
		if it.impact != nil {
			bad := it
			bad.impact = nil
			if bad.checkImpact() == nil {
				t.Errorf("repair item %s %s takes a null impact", it.kind, it.id)
			}
		}
	}
}
