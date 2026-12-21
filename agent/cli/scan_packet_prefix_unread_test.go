package cli_test

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestPacketShowsPrefixUnread: the packet v2 entry of a route whose path can lack a prefix
// says so, with the place of the call that hands its router over. Nothing else of the
// packet changes, and an entry without the fact has no such member.
func TestPacketShowsPrefixUnread(t *testing.T) {
	const sentence = "The path can lack a prefix: the router is handed to code that was not read."
	packet := func(fact bool) map[string]any {
		report := decodeSaved(t, functionCapture(t, "ts", false))
		for _, v := range report["entries"].([]any) {
			e := v.(map[string]any)
			if http, _ := e["http"].(map[string]any); fact && http != nil && http["path"] == "/ping" {
				var at map[string]any
				raw, _ := json.Marshal(e["location"])
				if err := json.Unmarshal(raw, &at); err != nil {
					t.Fatal(err)
				}
				at["kind"] = "router_handover"
				http["prefix_unread"] = at
			}
		}
		dir := writeScanPair(t, scanJSON(t, report), nil)
		return askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...)
	}
	with, without := packet(true), packet(false)
	shown := 0
	for _, row := range tableRows(with, "entries") {
		fact, ok := row["prefix_unread"].(map[string]any)
		if !ok {
			continue
		}
		shown++
		at := tableRows(with, "locations")[int(fact["location"].(float64))]
		if row["path"] != "/ping" || fact["text"] != sentence || at["path"] != "server.ts" {
			t.Errorf("entry %v shows %v at %v", row["path"], fact, at)
		}
	}
	if shown != 1 {
		t.Fatalf("%d entries show the fact, want 1", shown)
	}
	// The findings differ, so do their work IDs and the order of the locations; the
	// entries are the same.
	entries := func(doc map[string]any) []map[string]any {
		rows := tableRows(doc, "entries")
		for _, row := range rows {
			delete(row, "prefix_unread")
			delete(row, "registration")
		}
		return rows
	}
	if a, b := entries(with), entries(without); !reflect.DeepEqual(a, b) {
		t.Errorf("the fact changed the entries:\n%v\n%v", a, b)
	}
	if a, b := len(tableRows(with, "locations")), len(tableRows(without, "locations")); a != b && a != b+1 {
		t.Errorf("locations %d, without the fact %d", a, b)
	}
}
