package cli_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
)

// saveBytes writes a response as an agent saves it.
func saveBytes(t *testing.T, raw []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "packet.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestReviewPacketVersions is 05.8: the review log reads the same items out
// of both packet versions and refuses a v2 response whose items and tables
// do not agree. Context is never an item.
func TestReviewPacketVersions(t *testing.T) {
	t.Parallel()
	ask := func(capture map[string]any, version string, ids ...string) []byte {
		request := packetRequest(capture, "work_ids", ids...)
		request["schema"] = "zazzles.agent.scan-packet/" + version
		code, stdout, stderr := runAgentRequest(t, []string{"scan-packet"}, request)
		if code != 0 {
			t.Fatalf("packet %s: exit %d, %s", version, code, stderr)
		}
		return stdout
	}
	for name, dir := range noLossCaptures(t) {
		work := sortedValues(intakeWorkIDs(t, dir))
		if len(work) == 0 {
			continue
		}
		work = work[:min(len(work), 256)]
		one, err := codescan.ReadSavedPacket(saveBytes(t, ask(intakeRequest(dir), "v1", work...)), nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		two, err := codescan.ReadSavedPacket(saveBytes(t, ask(intakeRequest(dir), "v2", work...)), nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(one, two) {
			t.Errorf("%s: the review log copies other fields out of packet v2", name)
		}
	}

	capture := intakeRequest(writeScanPair(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/cards"), nil))
	work := sortedValues(intakeWorkIDs(t, capture["bundle_dir"].(string)))
	app := synthApp(t, map[string]string{"src/app.js": "one\n", "lib/store.php": "two\n"})
	for _, version := range []string{"v1", "v2"} {
		dir := newReviewLog(t, "first_log")
		packet := saveBytes(t, ask(capture, version, work[1], work[2]))
		runReview(t, 0, "check", dir, map[string]any{"packet": packet, "work_ids": []string{work[1]}, "application": app})
		runReview(t, 0, "start", dir, startRequest(packet, app, work[1]))
		runReview(t, 0, "finish", dir, finishRequest(packet, "passed", work[1]))
		runReview(t, 0, "record", dir, map[string]any{"packet": packet, "work_ids": []string{work[1]}, "application": app, "outcome": safeOutcome("repaired"), "by": engineer})
		if text := reportText(t, dir, packet); !strings.Contains(text, work[1]) {
			t.Errorf("packet %s: the report does not name the item", version)
		}
	}

	// Two callers of one operation: the second is context, and no request of
	// the log takes it. The order of the work IDs follows the bytes of the
	// capture, so the item is the first one with such a caller and with a
	// judged answer of its own, which the cases below take away.
	var saved []byte
	var context string
	for _, id := range work {
		saved = ask(capture, "v2", id)
		caller, judged := "", false
		for _, m := range tableRows(decodeSaved(t, saved), "members") {
			if m["selected"] == false {
				caller = m["work_id"].(string)
			} else {
				judged = m["protection_answer"] != "not_judged"
			}
		}
		if caller != "" && judged {
			context = caller
			break
		}
	}
	if _, err := codescan.ReadSavedPacket(saveBytes(t, saved), []string{context}); context == "" || err == nil || !strings.Contains(err.Error(), "work ID not in saved packet") {
		t.Errorf("a context member %q is taken as an item: %v", context, err)
	}

	access := writeScanPair(t, settingCapture(t, "php"), nil)
	whole := ask(intakeRequest(access), "v2", sortedValues(intakeWorkIDs(t, access))...)
	first := func(doc map[string]any, table string) map[string]any { return doc[table].([]any)[0].(map[string]any) }
	unselected := func(doc map[string]any) map[string]any {
		for _, m := range tableRows(doc, "members") {
			if m["selected"] == false {
				return m
			}
		}
		t.Fatal("no member is context")
		return nil
	}
	for _, tc := range []struct {
		name    string
		raw     []byte
		change  func(doc map[string]any)
		message string
	}{
		{"dangling entry", saved, func(d map[string]any) { first(d, "packets")["entry_id"] = "entry:v1:missing" }, "names an entry that it does not hold"},
		{"dangling member entry", saved, func(d map[string]any) { unselected(d)["entry_id"] = "entry:v1:missing" }, "names an entry that it does not hold"},
		{"entry of another item", saved, func(d map[string]any) { first(d, "packets")["entry_id"] = unselected(d)["entry_id"] }, "item and its member row differ"},
		{"duplicate entry", saved, func(d map[string]any) { d["entries"] = append(d["entries"].([]any), first(d, "entries")) }, "duplicate or empty entry ID"},
		{"duplicate item", saved, func(d map[string]any) { d["packets"] = append(d["packets"].([]any), first(d, "packets")) }, "duplicate work ID"},
		{"duplicate member", saved, func(d map[string]any) { d["members"] = append(d["members"].([]any), first(d, "members")) }, "duplicate work ID"},
		{"item marked as context", saved, func(d map[string]any) {
			for _, m := range tableRows(d, "members") {
				m["selected"] = false
			}
		}, "item and its member row differ"},
		{"context marked as selected", saved, func(d map[string]any) { unselected(d)["selected"] = true }, "selects a member without its item"},
		{"dangling location", saved, func(d map[string]any) { first(d, "packets")["operation"].(map[string]any)["location"] = 9999 }, "names a location that it does not hold"},
		{"changed answer", saved, func(d map[string]any) { first(d, "packets")["answer_source"] = "without_model_request" }, "check answer differs"},
		{"changed answer of the item's own row", saved, func(d map[string]any) {
			for _, m := range tableRows(d, "members") {
				if m["selected"] == true {
					m["protection_answer"], m["answer_source"], m["answer_with_status"] = "not_judged", nil, false
				}
			}
		}, "check answer differs"},
		{"changed saved word of the item's own row", saved, func(d map[string]any) {
			for _, m := range tableRows(d, "members") {
				if m["selected"] == true {
					m["saved_protection"] = "partly"
				}
			}
		}, "check answer differs"},
		{"changed words", saved, func(d map[string]any) {
			unselected(d)["answer_with_status"] = unselected(d)["answer_with_status"] != true
		}, "check answer differs"},
		{"changed offset", whole, func(d map[string]any) {
			first(d, "protections")["start_byte"] = first(d, "protections")["start_byte"].(float64) + 1
		}, "protection ID differs"},
		{"no hold_triggers", saved, func(d map[string]any) { delete(d, "hold_triggers") },
			"invalid_schema: this saved packet has no hold_triggers; request scan-packet again from its bound capture"},
		{"dangling hold trigger", saved, func(d map[string]any) { heldItem(d, 1) }, "invalid_schema: a saved hold names a trigger that the packet does not hold"},
		{"unused hold trigger", saved, func(d map[string]any) {
			heldItem(d, 0)
			d["hold_triggers"] = append(d["hold_triggers"].([]any), holdTrigger("row_unmeasured"))
		}, "invalid_schema: a saved hold trigger belongs to no hold"},
		{"repeated hold trigger", saved, func(d map[string]any) {
			heldItem(d, 0, 1)
			d["hold_triggers"] = append(d["hold_triggers"].([]any), holdTrigger("coverage_missing"))
		}, "invalid_schema: a hold trigger stands twice in the saved packet"},
		{"incomplete hold trigger", saved, func(d map[string]any) {
			heldItem(d, 0)
			delete(d["hold_triggers"].([]any)[0].(map[string]any), "to_verify")
		}, "invalid_schema: a saved hold trigger is incomplete"},
		{"another version", saved, func(d map[string]any) { d["schema"] = "zazzles.agent.scan-packet/v3" }, "invalid_schema: "},
		{"the index", saved, func(d map[string]any) { d["schema"], d["kind"] = indexSchemaID, "index" }, "invalid_schema: "},
	} {
		doc := decodeSaved(t, tc.raw)
		tc.change(doc)
		if _, err := codescan.ReadSavedPacket(saveBytes(t, scanJSON(t, doc)), nil); err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.message)
		}
	}

	// A held item: its hold names one row of hold_triggers, which both
	// readers take.
	held := decodeSaved(t, saved)
	heldItem(held, 0)
	if _, err := codescan.ReadSavedPacket(saveBytes(t, scanJSON(t, held)), nil); err != nil {
		t.Errorf("a held item is refused: %v", err)
	}

	// A word this build does not know is kept and read as not judged.
	partly := builtRecord{line: 12, like: likeConfirmed, change: func(use, _ map[string]any) { use["assessment"].(map[string]any)["protection"] = "partly" }}
	odd := writeScanPair(t, scanJSON(t, buildReport(t, nil, [][]builtRecord{{partly}})), nil)
	if _, err := codescan.ReadSavedPacket(saveBytes(t, ask(intakeRequest(odd), "v2", sortedValues(intakeWorkIDs(t, odd))...)), nil); err != nil {
		t.Errorf("an unknown saved word is refused: %v", err)
	}
}

// holdTrigger is a complete trigger row of hold_triggers.
func holdTrigger(name string) map[string]any {
	return map[string]any{"trigger": name, "row_id": nil, "state": nil, "check_id": nil, "failed": []any{}, "reasons": []any{}, "kind": nil,
		"ref": nil, "detail": nil, "at": nil, "meaning": "The claim lists no coverage row.", "to_verify": []any{}}
}

// heldItem holds the first item of a saved response by one trigger row,
// named at the given positions.
func heldItem(doc map[string]any, positions ...int) {
	item := doc["packets"].([]any)[0].(map[string]any)
	at := []any{}
	for _, n := range positions {
		at = append(at, n)
	}
	item["holds"] = []any{map[string]any{"subject": item["work_id"], "reason": "coverage_incomplete", "triggers": at}}
	doc["hold_triggers"] = []any{holdTrigger("coverage_missing")}
}
