package cli_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
)

const accessLineNote = "The items stand on the entries for which the scan recorded a requested access line. The scan can miss an entry, and the same check can stand on further lines. " +
	"A line does not say that it protects something: each item has the saved answer of its own check, for its own claim."

var requestedLineKeys = []string{"entries_total", "entries_omitted", "entries_not_established"}

func emptyIDs(prefix string) []string {
	many := make([]string, 257)
	for n := range many {
		many[n] = fmt.Sprintf("%s%064x", prefix, n)
	}
	return many
}

// selectorTexts is the refusals that every paged selector shares, in the order of contract
// 05: the form of the selector before the capture, the capture before what it holds.
func selectorTexts(t *testing.T, key, prefix, none, unknown, known, dir, without string) []refusedSelection {
	t.Helper()
	missing := intakeRequest(filepath.Join(t.TempDir(), "none"))
	many := emptyIDs(prefix)
	_, _, broken := askSelection(t, packetRequest(missing, "work_ids", "sc-"+strings.Repeat("0", 64)))
	const one = "invalid_schema: select with exactly one of work_ids, entry_ids, card_ids, registration_ids or protection_ids"
	return []refusedSelection{
		{"two selectors", withField(packetV2Request(missing, key, many...), "card_ids", many), one},
		{"0 IDs", packetV2Request(missing, key, []string{}...), "size_limit: " + key + ": give 1 to 256 IDs"},
		{"257 IDs", packetV2Request(missing, key, many...), "size_limit: " + key + ": give 1 to 256 IDs"},
		{"unsorted", packetV2Request(missing, key, many[1], many[0]), "invalid_schema: " + key + ": IDs must be sorted and distinct"},
		{"duplicate", packetV2Request(missing, key, many[0], many[0]), "invalid_schema: " + key + ": IDs must be sorted and distinct"},
		{"broken capture", packetV2Request(missing, key, many[0]), strings.TrimSpace(broken)},
		{"none recorded", packetV2Request(intakeRequest(without), key, many[0]), "invalid_schema: " + key + ": " + none},
		{"unknown before the cursor", withField(packetV2Request(intakeRequest(dir), key, known, prefix+strings.Repeat("f", 64)), "cursor", "x"), "invalid_schema: " + key + ": unknown " + unknown + " at index 1"},
		{"no cursor of ours", withField(packetV2Request(intakeRequest(dir), key, known), "cursor", "e30"), "invalid_schema: cursor belongs to another report or selection"},
	}
}

func workOf(doc map[string]any) []string {
	out := []string{}
	for _, p := range tableRows(doc, "packets") {
		out = append(out, p["work_id"].(string))
	}
	return out
}

// TestPacketV2SelectRegistrations is 07.9 for lines that name a function: on every capture
// each line brings the records of its function, and nothing else, with every line of that
// function; a function without a record brings its context only.
func TestPacketV2SelectRegistrations(t *testing.T) {
	t.Parallel()
	idle, flawed, several := 0, 0, 0
	for _, name := range []string{"blocks", "express", "functions", "handed", "inline", "js", "next", "pages", "php", "py", "routes"} {
		report := registrationReport(t, name)
		dir := writeScanPair(t, scanJSON(t, report), nil)
		lines, defs := map[string]map[string]any{}, map[string]map[string]any{}
		entries := slices.Sorted(maps.Keys(rowsBy(report, "entries", "id")))
		for _, doc := range []map[string]any{askPacketV2(t, dir, "entry_ids", entries...), askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...)} {
			maps.Copy(lines, rowsBy(doc, "registrations", "id"))
			maps.Copy(defs, rowsBy(doc, "registration_context", "id"))
		}
		for id, line := range lines {
			doc := askPacketV2(t, dir, "registration_ids", id)
			def := defs[line["definition_id"].(string)]
			want := stringList(def["work_ids"])
			if got := workOf(doc); !slices.Equal(got, want) {
				t.Errorf("%s: the line %v selects %v, its function holds %v", name, line["site"], got, want)
			}
			row := rowsBy(doc, "registration_context", "id")[line["definition_id"].(string)]
			if row == nil || len(stringList(row["registration_ids"])) != int(def["registrations_total"].(float64)) || !slices.Contains(stringList(row["registration_ids"]), id) {
				t.Errorf("%s: the line %v comes with the function %v", name, line["site"], row)
			}
			if object := line["object_id"]; object != nil && rowsBy(doc, "objects", "id")[object.(string)] == nil {
				t.Errorf("%s: the line %v comes without its object", name, line["site"])
			}
			if len(tableRows(doc, "packets"))+len(stringList(doc["entries_without_items"])) == 0 && (len(tableRows(doc, "entries")) > 0 || doc["next_cursor"] != nil) {
				t.Errorf("%s: a line without a record brings the entries %v", name, doc["entries"])
			}
			if len(want) == 0 {
				idle++
			} else {
				flawed++
			}
			if def["registrations_total"].(float64) > 1 {
				several++
			}
		}
		// Two lines bring the records of both functions, each once.
		ids := slices.Sorted(maps.Keys(lines))
		both := map[string]bool{}
		for _, id := range ids {
			for _, w := range stringList(defs[lines[id]["definition_id"].(string)]["work_ids"]) {
				both[w] = true
			}
		}
		if got := workOf(askPacketV2(t, dir, "registration_ids", ids...)); !slices.Equal(got, slices.Sorted(maps.Keys(both))) {
			t.Errorf("%s: all %d lines select %d records, their functions hold %d", name, len(ids), len(got), len(both))
		}
	}
	if idle == 0 || flawed == 0 || several == 0 {
		t.Errorf("%d lines without a record, %d with one, %d of a function with several lines", idle, flawed, several)
	}
	report := registrationReport(t, "express")
	dir := writeScanPair(t, scanJSON(t, report), nil)
	known := tableRows(askPacketV2(t, dir, "entry_ids", entryNamed(t, report, "GET /orders")), "registrations")[0]["id"].(string)
	without := writeScanPair(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/cards"), nil)
	refusedSelections(t, selectorTexts(t, "registration_ids", "reg:v1:", "this report records no registered functions", "registration", known, dir, without))
}

// TestPacketV2RegistrationIDsFound holds why the index lists no line: every saved line whose
// function holds a record, and every access line, stands in a packet that an entry ID or a
// work ID of the report brings.
func TestPacketV2RegistrationIDsFound(t *testing.T) {
	t.Parallel()
	access := 0
	for _, name := range []string{"blocks", "express", "functions", "handed", "inline", "js", "next", "pages", "php", "py", "routes"} {
		report := registrationReport(t, name)
		dir := writeScanPair(t, scanJSON(t, report), nil)
		byWork := askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...)
		for _, d := range tableRows(byWork, "registration_context") {
			if holds := slices.ContainsFunc(tableRows(byWork, "packets"), func(p map[string]any) bool { return p["registered_in"] == d["id"] }); holds &&
				len(stringList(d["registration_ids"])) != int(d["registrations_total"].(float64)) {
				t.Errorf("%s: a packet lists %v of %v lines of %v", name, len(stringList(d["registration_ids"])), d["registrations_total"], d["name"])
			}
		}
		want := map[string]bool{}
		for _, e := range tableRows(report, "entries") {
			if a, ok := e["access"].(map[string]any); ok {
				for _, s := range tableRows(a, "sources") {
					span := s["span"].(map[string]any)
					want[prefixedHash("prot:v1:", "protection", span["file"], s["sha256"], span["start_byte"], span["end_byte"])] = true
				}
			}
		}
		access += len(want)
		doc := askPacketV2(t, dir, "entry_ids", slices.Sorted(maps.Keys(rowsBy(report, "entries", "id")))...)
		if got := rowsBy(doc, "protections", "id"); len(got) != len(want) {
			t.Errorf("%s: the entries bring %d of %d access lines", name, len(got), len(want))
		}
	}
	if access == 0 {
		t.Error("no capture has an access line")
	}
}

// TestPacketV2RequestedLineKept holds that the limit of 1,024 lines never cuts the line that
// a request names, also when the entry of its record is on more lines than that.
func TestPacketV2RequestedLineKept(t *testing.T) {
	t.Parallel()
	report := registrationReport(t, "express")
	orders := entryNamed(t, report, "GET /orders")
	var sink map[string]any
	for _, u := range tableRows(report, "uses") {
		if u["entry_id"] == orders {
			sink = u["sink"].(map[string]any)["span"].(map[string]any)
		}
	}
	line := func(site, definition string, entries ...any) map[string]any {
		return map[string]any{"site_kind": "value", "site": site, "name": "wide", "result_handed": false, "definition": definition, "object_id": nil,
			"object_tie": "none", "entry_ids": append([]any{}, entries...), "placement": nil, "limits": []any{}, "lines_left_out": 0}
	}
	shared := report["shared_code"].(map[string]any)
	rows := shared["registrations"].([]any)
	for n := range 1100 {
		at := 100 + n
		rows = append(rows, line(fmt.Sprintf("wide.js:%d-%d@%d-%d", at, at, at*10, at*10+5), fmt.Sprintf("%d-%d@%d-%d", 1+n/64, 1+n/64, n/64*10, n/64*10+9), orders))
	}
	start, end := int(sink["start_byte"].(float64)), int(sink["end_byte"].(float64))
	at := fmt.Sprintf("%s:%v-%v@%d-%d", sink["file"], sink["start_line"], sink["end_line"], start, end)
	shared["registrations"] = append(rows, line("zone.js:1-1@0-9", at))
	digests := shared["file_digests"].([]any)
	for _, file := range []string{"wide.js", "zone.js"} {
		digests = append(digests, map[string]any{"file": file, "sha256": strings.Repeat("a", 64)})
	}
	shared["file_digests"] = digests
	dir := writeScanPair(t, scanJSON(t, report), nil)
	id := prefixedHash("reg:v1:", "registration", "value", "zone.js", strings.Repeat("a", 64), 0, 9, sink["file"], start, end, false, nil)
	doc := askPacketV2(t, dir, "registration_ids", id)
	if got := workOf(doc); len(got) != 1 || rowsBy(doc, "registrations", "id")[id] == nil || doc["registrations_omitted"].(float64) == 0 {
		t.Errorf("the line selects %v, not one record, stands in the packet: %v, omitted %v", got, rowsBy(doc, "registrations", "id")[id] != nil, doc["registrations_omitted"])
	}
}

// accessSource is one saved access source of a built page.
func accessSource(file string, start, end int) map[string]any {
	return map[string]any{"kind": "access_middleware", "text": "require_login();", "sha256": builtPageSHA,
		"span": map[string]any{"file": file, "start_line": 2, "end_line": 2, "start_byte": start, "end_byte": end}}
}

func guardEntry(report map[string]any, entry int, sources ...any) {
	report["entries"].([]any)[entry].(map[string]any)["access"] = map[string]any{"authentication": "required", "sources": sources}
}

func accessLineID(file string, start, end int) string {
	return prefixedHash("prot:v1:", "protection", file, builtPageSHA, start, end)
}

// TestPacketV2SelectProtections is 07.9 for an access line: the records of the entries for
// which it is recorded, each with its own saved answer, and of no other entry. An entry whose
// source has no range is counted, not selected.
func TestPacketV2SelectProtections(t *testing.T) {
	t.Parallel()
	login, other := accessSource("auth.php", 30, 50), accessSource("auth.php", 60, 80)
	refused := func(use, _ map[string]any) { use["assessment"].(map[string]any)["protection"] = "insufficient" }
	report := buildReport(t, nil, [][]builtRecord{
		{{line: 100, like: likeProtected}, {line: 100, like: likeOutput, change: refused}}, // behind the login line
		{{line: 110, like: likeReview}},    // behind the other line
		{{line: 120, like: likeConfirmed}}, // no access recorded
		{{line: 130, like: likeReview}},    // a source without a range
		{{line: 140, like: likeReview}},    // behind both lines, and a source without a range
	})
	guardEntry(report, 0, login)
	guardEntry(report, 1, other)
	unlocated := accessSource("auth.php", 0, 0)
	guardEntry(report, 3, unlocated)
	guardEntry(report, 4, login, other, unlocated)
	// One more page behind the login line has no record.
	idle := decodeSaved(t, scanJSON(t, report["entries"].([]any)[0]))
	idle["id"] = builtEntryID(9)
	report["entries"] = append(report["entries"].([]any), idle)
	dir := writeScanPair(t, scanJSON(t, report), nil)
	line, second := accessLineID("auth.php", 30, 50), accessLineID("auth.php", 60, 80)

	doc := askPacketV2(t, dir, "protection_ids", line)
	answers := map[string]any{}
	for _, p := range tableRows(doc, "packets") {
		answers[p["use_id"].(string)] = p["protection_answer"]
	}
	if want := map[string]any{builtUseID(0, 0): "protects", builtUseID(0, 1): "does_not_protect", builtUseID(4, 0): "not_judged"}; !maps.Equal(answers, want) {
		t.Errorf("the line selects %v, not %v", answers, want)
	}
	if got := stringList(doc["entries_without_items"]); !slices.Equal(got, []string{builtEntryID(9)}) {
		t.Errorf("entries without items are %v", got)
	}
	rows := rowsBy(doc, "protections", "id")
	row := rows[line]
	if row["entries_total"] != 3.0 || row["entries_omitted"] != 0.0 || row["entries_not_established"] != 1.0 || len(tableRows(row, "entries")) != 3 || doc["context_complete"] != true {
		t.Errorf("the line is %v, complete %v", row, doc["context_complete"])
	}
	for _, e := range tableRows(row, "entries") {
		if e["runs"] != "runs_here" {
			t.Errorf("an entry of the line is %v", e)
		}
	}
	if !slices.Contains(notesOf(doc), accessLineNote) {
		t.Errorf("the notes are %q", notesOf(doc))
	}
	// The other line stands on a selected entry and was not asked for: it has no totals.
	for _, key := range requestedLineKeys {
		if _, ok := rows[second][key]; ok || rows[second] == nil {
			t.Errorf("the line that was not requested is %v", rows[second])
		}
	}
	if both := askPacketV2(t, dir, "protection_ids", slices.Sorted(slices.Values([]string{line, second}))...); len(tableRows(both, "packets")) != 4 {
		t.Errorf("two lines select %d records, not 4", len(tableRows(both, "packets")))
	}
	// No other selector says anything of this.
	byEntry := askPacketV2(t, dir, "entry_ids", builtEntryID(0))
	for _, key := range requestedLineKeys {
		if _, ok := rowsBy(byEntry, "protections", "id")[line][key]; ok || slices.Contains(notesOf(byEntry), accessLineNote) {
			t.Errorf("a selection by entry has %s or the note", key)
		}
	}
	// A line with 300 entries that have no record: the response names 256 and counts the others.
	for n := range 300 {
		wide := decodeSaved(t, scanJSON(t, idle))
		wide["id"] = builtEntryID(1000 + n)
		wide["access"].(map[string]any)["sources"] = []any{accessSource("auth.php", 90, 99)}
		report["entries"] = append(report["entries"].([]any), wide)
	}
	third := accessLineID("auth.php", 90, 99)
	doc = askPacketV2(t, writeScanPair(t, scanJSON(t, report), nil), "protection_ids", third)
	if row := rowsBy(doc, "protections", "id")[third]; row["entries_total"] != 300.0 || row["entries_omitted"] != 44.0 || doc["entries_without_items_omitted"] != 44.0 || doc["context_complete"] != false {
		t.Errorf("of 300 entries %v are omitted, %v without items, complete %v", row["entries_omitted"], doc["entries_without_items_omitted"], doc["context_complete"])
	}
	without := writeScanPair(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/cards"), nil)
	refusedSelections(t, selectorTexts(t, "protection_ids", "prot:v1:", "this report records no access lines", "access line", min(line, second), dir, without))
}

// TestPacketV2SelectLineKept is a requested access line whose entries have no record and stand
// behind the cut of entries_without_items: it keeps its row, with one of its entries, and the
// response says how many entries it does not name. Also as many lines as a request can hold.
func TestPacketV2SelectLineKept(t *testing.T) {
	t.Parallel()
	report := buildReport(t, nil, [][]builtRecord{{{line: 100, like: likeReview}}})
	first := report["entries"].([]any)[0]
	idle := func(id, at int) string {
		entry := decodeSaved(t, scanJSON(t, first))
		entry["id"] = builtEntryID(id)
		entry["access"] = map[string]any{"authentication": "required", "sources": []any{accessSource("auth.php", at, at+5)}}
		report["entries"] = append(report["entries"].([]any), entry)
		return accessLineID("auth.php", at, at+5)
	}
	var wide string
	for n := range 256 {
		wide = idle(1000+n, 10)
	}
	lines := []string{wide}
	for n := range 255 {
		lines = append(lines, idle(2000+n, 100+10*n))
	}
	dir := writeScanPair(t, scanJSON(t, report), nil)
	for _, asked := range [][]string{lines[:2], lines} {
		doc := askPacketV2(t, dir, "protection_ids", slices.Sorted(slices.Values(asked))...)
		rows, others := rowsBy(doc, "protections", "id"), float64(len(asked)-1)
		for _, line := range asked[1:] {
			if row := rows[line]; row == nil || row["entries_total"] != 1.0 || row["entries_omitted"] != 0.0 {
				t.Fatalf("%d lines: a requested line is %v", len(asked), row)
			}
		}
		if row := rows[wide]; row == nil || row["entries_total"] != 256.0 || row["entries_omitted"] != others {
			t.Errorf("%d lines: the line on 256 entries is %v omitted", len(asked), row["entries_omitted"])
		}
		if named := len(stringList(doc["entries_without_items"])); named != 256 || doc["entries_without_items_omitted"] != others || doc["context_complete"] != false {
			t.Errorf("%d lines: %d entries named, %v omitted, complete %v", len(asked), named, doc["entries_without_items_omitted"], doc["context_complete"])
		}
	}
	// Every other selection names each entry, and has no such number.
	if _, ok := askPacketV2(t, dir, "entry_ids", builtEntryID(1000))["entries_without_items_omitted"]; ok {
		t.Error("a selection by entry counts entries without items")
	}
}

// selectionPages asks for every page of a selection and returns their sizes, the records and
// the documents.
func selectionPages(t *testing.T, dir, key, id string) (sizes []int, work []string, docs []map[string]any) {
	t.Helper()
	request := packetV2Request(intakeRequest(dir), key, id)
	for {
		doc := runPacketV2(t, request, 0)
		if items, err := codescan.ReadSavedPacket(saveBytes(t, scanJSON(t, doc)), nil); err != nil || len(items) != len(tableRows(doc, "packets")) {
			t.Errorf("the saved reader gives %d items of a page, %v", len(items), err)
		}
		sizes, work, docs = append(sizes, len(tableRows(doc, "packets"))), append(work, workOf(doc)...), append(docs, doc)
		if doc["next_cursor"] == nil {
			return sizes, work, docs
		}
		request["cursor"] = doc["next_cursor"]
	}
}

// TestPacketV2SelectLinePages is the part of 07.9 that needs a large report: 600 records of a
// line in three pages, which together hold each record once, with the cursor of one selector
// refused for the other, and more entries without a record than one response names.
func TestPacketV2SelectLinePages(t *testing.T) {
	skipUnderRace(t)
	t.Parallel()
	report := buildReport(t, nil, repeatRecords(600, builtRecord{line: 18, like: likeReview}))
	for n := range 600 {
		guardEntry(report, n, accessSource("auth.php", 30, 50))
	}
	for n := range 300 {
		idle := decodeSaved(t, scanJSON(t, report["entries"].([]any)[0]))
		idle["id"] = builtEntryID(1000 + n)
		report["entries"] = append(report["entries"].([]any), idle)
	}
	shared := report["shared_code"].(map[string]any)
	shared["registrations"] = []any{map[string]any{"site_kind": "value", "site": builtFile + ":60-60@60000-60010", "name": "wide", "result_handed": false,
		"definition": "10-20@10000-21000", "object_id": nil, "object_tie": "none", "entry_ids": []any{}, "placement": nil, "limits": []any{}, "lines_left_out": 0}}
	dir := writeScanPair(t, scanJSON(t, report), nil)
	all := sortedValues(intakeWorkIDs(t, dir))
	registration := tableRows(askPacketV2(t, dir, "work_ids", all[0]), "registrations")[0]["id"].(string)
	line := accessLineID("auth.php", 30, 50)
	cursors := map[string]any{}
	for key, id := range map[string]string{"registration_ids": registration, "protection_ids": line} {
		sizes, work, docs := selectionPages(t, dir, key, id)
		if !slices.Equal(sizes, []int{256, 256, 88}) || !slices.Equal(work, all) {
			t.Errorf("%s: pages of %v items, %d in all", key, sizes, len(work))
		}
		cursors[key] = docs[0]["next_cursor"]
		for n, doc := range docs {
			if key == "registration_ids" {
				if len(tableRows(doc, "registrations")) != 1 {
					t.Errorf("page %d lacks the requested line", n)
				}
				continue
			}
			want := 0
			if n == 0 {
				want = 256
			}
			if got := len(stringList(doc["entries_without_items"])); got != want {
				t.Errorf("page %d names %d entries without items, not %d", n, got, want)
			}
			if doc["entries_without_items_omitted"] != 44.0 {
				t.Errorf("page %d says that %v entries without items are on no page", n, doc["entries_without_items_omitted"])
			}
			row := rowsBy(doc, "protections", "id")[line]
			if row["entries_total"] != 900.0 || row["entries_omitted"] != float64(900-len(tableRows(row, "entries"))) || doc["context_complete"] != false {
				raw, _ := json.Marshal([]any{row["entries_total"], row["entries_omitted"], doc["context_complete"]})
				t.Errorf("page %d says %s of the line", n, raw)
			}
		}
	}
	refusedSelections(t, []refusedSelection{
		{"cursor of another selector", withField(packetV2Request(intakeRequest(dir), "protection_ids", line), "cursor", cursors["registration_ids"]), "invalid_schema: cursor belongs to another report or selection"},
		{"cursor with entry IDs", withField(packetV2Request(intakeRequest(dir), "entry_ids", builtEntryID(0)), "cursor", cursors["protection_ids"]),
			"invalid_schema: cursor: only card_ids, registration_ids and protection_ids are paged"},
	})
}
