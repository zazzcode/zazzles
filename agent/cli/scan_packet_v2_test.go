package cli_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
)

// TestPacketV2Expand is 05.6: every packet v2 item says what packet v1 says
// of the same work ID, for each saved capture, a bound pair and the first
// and last record of a site with more records than one item shows.
func TestPacketV2Expand(t *testing.T) {
	t.Parallel()
	compare := func(t *testing.T, capture map[string]any, work []string) {
		t.Helper()
		v1 := runScanPacket(t, packetRequest(capture, "work_ids", work...), 0)
		v2 := runPacketV2(t, packetV2Request(capture, "work_ids", work...), 0)
		for n, p := range tableRows(v2, "packets") {
			want, got := scanJSON(t, tableRows(v1, "packets")[n]), scanJSON(t, expandV2(v2, p))
			if string(want) != string(got) {
				t.Errorf("item %d differs from packet v1:\n v1 %s\n v2 %s", n, want, got)
			}
		}
		for _, key := range []string{"answer_meanings", "binding", "entries_without_items", "holds", "judgment_ledger", "kind", "path_base", "pins",
			"shared_code_recorded", "unassessed"} {
			if !reflect.DeepEqual(v1[key], v2[key]) {
				t.Errorf("%s differs from packet v1", key)
			}
		}
		// Packet v2 adds what is known of registered functions (checkRegistrations).
		if notes := notesOf(v1); !slices.Equal(notes, notesOf(v2)[:len(notes)]) || v2["registrations"] == nil && len(notes) != len(notesOf(v2)) {
			t.Errorf("the notes %q do not begin with those of packet v1 %q", notesOf(v2), notes)
		}
	}
	for name, dir := range noLossCaptures(t) {
		t.Run(name, func(t *testing.T) {
			work := sortedValues(intakeWorkIDs(t, dir))
			if len(work) == 0 {
				return
			}
			compare(t, intakeRequest(dir), work[:min(len(work), 256)])
		})
	}
	t.Run("bound", func(t *testing.T) {
		before := scanFixtureBinding(t, "before")
		compare(t, before, sortedValues(intakeWorkIDs(t, before["bundle_dir"].(string))))
	})
	t.Run("site of 70", func(t *testing.T) {
		dir := writeScanPair(t, scanJSON(t, buildReport(t, nil, repeatRecords(70, builtRecord{line: 12, like: likeReview}))), nil)
		work := sortedValues(intakeWorkIDs(t, dir))
		compare(t, intakeRequest(dir), []string{work[0], work[69]})
		doc := askPacketV2(t, dir, "work_ids", work[0], work[69])
		site := tableRows(doc, "sites")[0]
		if len(tableRows(doc, "sites")) != 1 || len(indexList(site["members"])) != 70 || site["members_total"] != 70.0 || doc["context_complete"] != true {
			t.Errorf("the site row is %v, complete %v", site, doc["context_complete"])
		}
		for _, p := range tableRows(doc, "packets") {
			if p["same_operation_omitted"] != 0.0 {
				t.Errorf("same_operation_omitted is %v, not 0", p["same_operation_omitted"])
			}
		}
	})
}

// TestPacketV2SiteWithoutPlace is the limit of a site whose records no place
// lists: one page reaches the operation 70 times.
func TestPacketV2SiteWithoutPlace(t *testing.T) {
	t.Parallel()
	dir := writeScanPair(t, scanJSON(t, buildReport(t, nil, [][]builtRecord{slices.Repeat([]builtRecord{{line: 12, like: likeReview}}, 70)})), nil)
	work := sortedValues(intakeWorkIDs(t, dir))
	doc := askPacketV2(t, dir, "work_ids", work[0], work[69])
	site := tableRows(doc, "sites")[0]
	if len(tableRows(doc, "places")) != 0 || len(indexList(site["members"])) != 66 || site["members_omitted"] != 4.0 || doc["context_complete"] != false {
		t.Errorf("the site row is %v, complete %v", site, doc["context_complete"])
	}
	for n, v1 := range tableRows(runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", work[0], work[69]), 0), "packets") {
		p := tableRows(doc, "packets")[n]
		if want, got := scanJSON(t, v1), scanJSON(t, expandV2(doc, p)); p["same_operation_omitted"] != 4.0 || string(want) != string(got) {
			t.Errorf("item %d leaves out %v; packet v1 %s, v2 %s", n, p["same_operation_omitted"], want, got)
		}
	}
}

// TestPacketV2Siblings holds v2 to every entry that packet v1 names at a
// wrapper: those that record it without a finding and those that do not
// record it. They are IDs without a row and cost no context.
func TestPacketV2Siblings(t *testing.T) {
	skipUnderRace(t)
	t.Parallel()
	entries := repeatRecords(2, builtRecord{line: 12, like: likeReview})
	for n := range 1100 {
		entries = append(entries, []builtRecord{{line: 1000 + n, like: likeReview}})
	}
	report := buildReport(t, nil, entries)
	place := decodeSaved(t, scanJSON(t, report["shared_code"].(map[string]any)["places"].([]any)[0]))
	span := builtSpan(5)
	sum := sha256.Sum256([]byte(strings.Join([]string{"wrapper", builtFile, "5100", "5160", builtSHA}, "\x00")))
	place["id"], place["role"], place["evidence_kind"], place["location"] = "place:v1:"+hex.EncodeToString(sum[:]), "wrapper", "wrapper_definition", span
	reached, siblings := place["entries"].([]any), []any{}
	for n := 2; n < 1102; n++ {
		if n < 302 {
			reached = append(reached, map[string]any{"entry_id": builtEntryID(n), "use_ids": []any{}, "statuses": []any{}, "input_source_here": nil})
		} else {
			siblings = append(siblings, builtEntryID(n))
		}
	}
	place["entries"], place["siblings_without"] = reached, siblings
	place["counts"].(map[string]any)["entries"] = len(reached)
	shared := report["shared_code"].(map[string]any)
	shared["places"] = append([]any{place}, shared["places"].([]any)...)
	dir := writeScanPair(t, scanJSON(t, report), nil)
	work := workAt(t, dir, report, 12)[0]
	v1 := rowsBy(runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", work), 0), "shared_places", "id")[place["id"].(string)]
	doc := askPacketV2(t, dir, "work_ids", work)
	v2 := rowsBy(doc, "places", "id")[place["id"].(string)]
	ids := func(row map[string]any) []string {
		out := []string{}
		for _, e := range tableRows(row, "entries") {
			out = append(out, e["entry_id"].(string))
		}
		return append(out, stringList(row["siblings_without"])...)
	}
	if v1 == nil || len(ids(v1)) != 1102 || !slices.Equal(ids(v1), ids(v2)) || v2["entries_omitted"] != 0.0 {
		t.Errorf("packet v1 names %d entries at the wrapper and v2 %d", len(ids(v1)), len(ids(v2)))
	}
	if len(tableRows(doc, "entries")) != 2 || doc["context_complete"] != true {
		t.Errorf("%d entry rows, complete %v", len(tableRows(doc, "entries")), doc["context_complete"])
	}
}

// notifyReport has the shape of a shared sender: a function with two
// operations that six pages reach, one of them with two records, and a
// local operation of one page in the same function.
func notifyReport(t *testing.T) (map[string]any, builtFunction) {
	t.Helper()
	notify := builtFunction{"notify", 10, 45}
	entries := repeatRecords(6, builtRecord{line: 18, like: likeReview}, builtRecord{line: 40, like: likeReview})
	entries[0] = append(slices.Clone(entries[0]), builtRecord{line: 25, like: likePoor}, builtRecord{line: 60, like: likeReview})
	entries[1] = []builtRecord{{line: 18, like: likeConfirmed}}
	entries[2] = []builtRecord{{line: 18, like: likeReview}, {line: 40, like: likePoor}}
	return buildReport(t, []builtFunction{notify}, entries), notify
}

// workAt is the sorted work IDs of the built records at a line.
func workAt(t *testing.T, dir string, report map[string]any, line int) []string {
	t.Helper()
	ids := intakeWorkIDs(t, dir)
	var out []string
	for _, v := range report["uses"].([]any) {
		u := v.(map[string]any)
		if u["sink"].(map[string]any)["span"].(map[string]any)["start_line"] == float64(line) {
			out = append(out, ids["finding:"+u["id"].(string)])
		}
	}
	slices.Sort(out)
	return out
}

// TestPacketV2Function is 05.1: one selected record shows its card with every
// operation of the function (07.15), every caller once and every record there, and selects nothing
// else.
func TestPacketV2Function(t *testing.T) {
	t.Parallel()
	report, notify := notifyReport(t)
	dir := writeScanPair(t, scanJSON(t, report), nil)
	selected := workAt(t, dir, report, 18)[0]
	doc := askPacketV2(t, dir, "work_ids", selected)
	if packets := tableRows(doc, "packets"); len(packets) != 1 || packets[0]["work_id"] != selected {
		t.Fatalf("the response selects %d items", len(packets))
	}
	card := tableRows(doc, "cards")
	if len(card) != 1 || card[0]["id"] != notify.cardID() || len(stringList(card[0]["entry_ids"])) != 6 {
		t.Fatalf("the card is %v", card)
	}
	if f := tableRows(doc, "functions"); len(f) != 1 || f[0]["name"] != "notify" || f[0]["card_id"] != notify.cardID() {
		t.Errorf("the function is %v", f)
	}
	lines := map[float64]int{}
	for _, p := range tableRows(doc, "places") {
		lines[doc["locations"].([]any)[int(p["location"].(float64))].(map[string]any)["start_line"].(float64)] = len(indexList(p["members"]))
	}
	if !maps.Equal(lines, map[float64]int{18: 6, 25: 1, 40: 5}) {
		t.Errorf("records by operation line are %v", lines)
	}
	if n := len(tableRows(doc, "entries")); n != 6 {
		t.Errorf("%d entries, not each of the 6 once", n)
	}
	known := sortedValues(intakeWorkIDs(t, dir))
	for _, problem := range card[0]["problems"].([]any) {
		for _, id := range stringList(problem.(map[string]any)["work_ids"]) {
			if !slices.Contains(known, id) {
				t.Errorf("work ID %s of a problem is not in the intake", id)
			}
		}
	}
	for _, text := range []string{"line protects", "route is protected"} {
		if strings.Contains(string(scanJSON(t, doc)), text) {
			t.Errorf("the response says %q", text)
		}
	}
}

// TestPacketV2LocalFunction is 05.9: a record that one entry reaches stands on
// the card of its function when that has one (07.15). One that stands on no
// card gets the function around it and the other work inside it.
func TestPacketV2LocalFunction(t *testing.T) {
	t.Parallel()
	report, notify := notifyReport(t)
	dir := writeScanPair(t, scanJSON(t, report), nil)
	doc := askPacketV2(t, dir, "work_ids", workAt(t, dir, report, 25)[0])
	p := tableRows(doc, "packets")[0]
	if home := p["home"].(map[string]any); home["kind"] != "shared" || home["card_id"] != notify.cardID() || p["function_id"] != notify.id() {
		t.Errorf("the record that one entry reaches in a card's function has the home %v and the function %v", home, p["function_id"])
	}
	if f := tableRows(doc, "functions"); len(f) != 1 || f[0]["card_id"] != notify.cardID() || f[0]["other_total"] != 0.0 || len(tableRows(doc, "cards")) != 1 {
		t.Errorf("the function row is %v", f)
	}

	// Two local operations of one page: no card, and the other one is listed.
	local := builtFunction{"local", 10, 20}
	report = buildReport(t, []builtFunction{local}, [][]builtRecord{{{line: 12, like: likeReview}, {line: 14, like: likePoor}}, {{line: 50, like: likeReview}}})
	dir = writeScanPair(t, scanJSON(t, report), nil)
	doc = askPacketV2(t, dir, "work_ids", workAt(t, dir, report, 12)[0])
	f := tableRows(doc, "functions")
	if len(f) != 1 || f[0]["card_id"] != nil || f[0]["other_total"] != 1.0 || len(tableRows(doc, "cards")) != 0 {
		t.Fatalf("the function row without a card is %v", f)
	}
	if other := tableRows(doc, "members")[indexList(f[0]["other_members"])[0]]; other["work_id"] != workAt(t, dir, report, 14)[0] || other["selected"] != false {
		t.Errorf("the other work of the function is %v", other)
	}
	doc = askPacketV2(t, dir, "work_ids", workAt(t, dir, report, 50)[0])
	if p := tableRows(doc, "packets")[0]; p["function_id"] != nil || len(tableRows(doc, "functions")) != 0 || doc["functions_recorded"] != true {
		t.Errorf("a record in no function names %v", p["function_id"])
	}

	// More other work than a roster holds is cut, and says so.
	wide := builtFunction{"wide", 100, 700}
	report = buildReport(t, []builtFunction{wide}, [][]builtRecord{distinctRecords(514)})
	dir = writeScanPair(t, scanJSON(t, report), nil)
	doc = askPacketV2(t, dir, "work_ids", workAt(t, dir, report, 100)[0])
	if f := tableRows(doc, "functions")[0]; f["other_total"] != 513.0 || f["other_omitted"] != 1.0 || doc["context_complete"] != false {
		t.Errorf("a cut function says total %v, omitted %v, complete %v", f["other_total"], f["other_omitted"], doc["context_complete"])
	}
}

// TestPacketV2Scope is 05.2: a setting keeps its own qualifier and stands in
// the item of its application or group, a single mount in its entry's item,
// an unknown reach in an item of its own and an included page's record with
// the page.
func TestPacketV2Scope(t *testing.T) {
	t.Parallel()
	dir := writeScanPair(t, settingCapture(t, "php"), nil)
	doc := askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...)
	qualifiers := map[string][]string{}
	for _, p := range tableRows(doc, "packets") {
		if scope, ok := p["setting_scope"].(map[string]any); ok {
			id := textOf(p["home"].(map[string]any)["setting_id"])
			qualifiers[id] = append(qualifiers[id], textOf(scope["qualifier"]))
		} else if p["home"].(map[string]any)["kind"] == "settings" {
			t.Errorf("a record that is no setting has the home %v", p["home"])
		}
	}
	for _, g := range tableRows(doc, "setting_groups") {
		own := slices.Clone(qualifiers[g["id"].(string)])
		slices.Sort(own)
		if !slices.Equal(slices.Compact(own), stringList(g["qualifiers"])) || int(g["records"].(float64)) != len(qualifiers[g["id"].(string)]) {
			t.Errorf("group %v lists %v of %v records, its records say %v", g["id"], g["qualifiers"], g["records"], own)
		}
	}
	if n := len(tableRows(doc, "applications")); n != 2 {
		t.Errorf("%d applications, not 2", n)
	}

	dir = writeScanPair(t, settingCapture(t, "express"), nil)
	doc = askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...)
	kinds := map[string]string{}
	for _, p := range tableRows(doc, "packets") {
		kinds[p["setting_scope"].(map[string]any)["kind"].(string)] = p["home"].(map[string]any)["kind"].(string)
	}
	if !maps.Equal(kinds, map[string]string{"application": "settings", "group": "settings", "entry": "route"}) {
		t.Errorf("homes by scope are %v", kinds)
	}

	// A selection without the carrier of a setting names no setting item.
	dir = writeScanPair(t, settingCapture(t, "php"), nil)
	for _, id := range sortedValues(intakeWorkIDs(t, dir)) {
		one := askPacketV2(t, dir, "work_ids", id)
		setting := tableRows(one, "packets")[0]["setting_scope"] != nil
		if !setting && len(tableRows(one, "setting_groups")) != 0 {
			t.Errorf("%s is no setting and brings the groups %v", id, one["setting_groups"])
		}
	}

	dir = writeScanPair(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/cards"), nil)
	doc = askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...)
	pages := 0
	for _, p := range tableRows(doc, "packets") {
		if home := p["home"].(map[string]any); home["kind"] == "route" && home["direct_entry_id"] != nil {
			pages++
		}
	}
	if pages != 2 {
		t.Errorf("%d records stand on the page that includes their file, not 2", pages)
	}
}

// TestPacketV2Access is 05.3: the recorded access of an entry with its
// sources as lines, null when none is recorded, and an entry without items.
func TestPacketV2Access(t *testing.T) {
	t.Parallel()
	report := decodeSaved(t, settingCapture(t, "php"))
	withItems := map[string]bool{}
	for _, v := range report["uses"].([]any) {
		withItems[v.(map[string]any)["entry_id"].(string)] = true
	}
	var ids, idle []string
	saved := map[string]map[string]any{}
	for _, v := range report["entries"].([]any) {
		e := v.(map[string]any)
		id := e["id"].(string)
		ids = append(ids, id)
		if !withItems[id] {
			idle = append(idle, id)
		}
		saved[id], _ = e["access"].(map[string]any)
	}
	slices.Sort(ids)
	slices.Sort(idle)
	dir := writeScanPair(t, scanJSON(t, report), nil)
	doc := askPacketV2(t, dir, "entry_ids", ids...)
	if got := stringList(doc["entries_without_items"]); !slices.Equal(got, idle) {
		t.Errorf("entries without items are %v, not %v", got, idle)
	}
	lines, seen := rowsBy(doc, "protections", "id"), 0
	for id, e := range rowsBy(doc, "entries", "id") {
		access, _ := e["access"].(map[string]any)
		if (access == nil) != (saved[id] == nil) {
			t.Fatalf("entry %s has the access %v, saved %v", id, access, saved[id])
		}
		if access == nil {
			continue
		}
		seen++
		if access["authentication"] != saved[id]["authentication"] || !slices.Equal(stringList(access["roles"]), stringList(saved[id]["roles"])) ||
			(access["roles"] == nil) != (saved[id]["roles"] == nil) || access["rejects_all"] != saved[id]["rejects_all"] {
			t.Errorf("entry %s has the access %v, saved %v", id, access, saved[id])
		}
		for _, v := range saved[id]["sources"].([]any) {
			source := v.(map[string]any)
			if span := source["span"].(map[string]any); !slices.ContainsFunc(stringList(access["protection_ids"]), func(line string) bool {
				row := lines[line]
				return row["path"] == span["file"] && row["start_byte"] == span["start_byte"] && row["end_byte"] == span["end_byte"] && row["kind"] == source["kind"]
			}) {
				t.Errorf("entry %s has no line for its source %v", id, span)
			}
		}
	}
	if seen != 7 || len(lines) == 0 {
		t.Errorf("%d entries have recorded access and %d lines stand for them", seen, len(lines))
	}

	// A refusal of every request and gaps are kept; an empty or odd value of
	// them never refuses a report that packet v1 reads.
	first := report["entries"].([]any)[slices.IndexFunc(report["entries"].([]any), func(v any) bool { return v.(map[string]any)["access"] != nil })].(map[string]any)
	first["access"].(map[string]any)["rejects_all"] = true
	first["access"].(map[string]any)["gaps"] = []any{map[string]any{"kind": "access_unresolved", "detail": "not read"}}
	dir = writeScanPair(t, scanJSON(t, report), nil)
	access := rowsBy(askPacketV2(t, dir, "entry_ids", first["id"].(string)), "entries", "id")[first["id"].(string)]["access"].(map[string]any)
	if access["rejects_all"] != true || !slices.Equal(stringList(access["gaps"]), []string{"access_unresolved"}) {
		t.Errorf("the access is %v", access)
	}
}

// TestPacketVersions is 05.4: each version answers only in its own form,
// both refuse a report of another version with the one message, and a report
// without cards or functions says so.
func TestPacketVersions(t *testing.T) {
	t.Parallel()
	schemas := agentSchemas(t)
	const one, two = "zazzles.agent.scan-packet.v1.schema.json", "zazzles.agent.scan-packet.v2.schema.json"
	dir := writeScanPair(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/js"), nil)
	work := sortedValues(intakeWorkIDs(t, dir))
	v1, v2 := runScanPacket(t, packetRequest(intakeRequest(dir), "work_ids", work...), 0), askPacketV2(t, dir, "work_ids", work...)
	bound := scanFixtureBinding(t, "before")
	requests := []map[string]any{
		decodeSaved(t, scanJSON(t, packetRequest(bound, "work_ids", work...))), decodeSaved(t, scanJSON(t, packetV2Request(bound, "work_ids", work...)))}
	for n, name := range []string{one, two} {
		for k, doc := range []map[string]any{v1, v2} {
			if schemas.valid(name, schemas.file(name), doc) != (n == k) {
				t.Errorf("%s takes the response of version %d: %v", name, k+1, n != k)
			}
			if schemas.valid(name, schemas.file(name), requests[k]) != (n == k) {
				t.Errorf("%s takes the request of version %d: %v", name, k+1, n != k)
			}
		}
	}
	for _, path := range [][]string{{}, {"packets"}, {"members"}, {"entries"}, {"places"}, {"cards"}, {"repair_order"}} {
		odd := decodeSaved(t, scanJSON(t, v2))
		at := odd
		for _, key := range path {
			at = at[key].([]any)[0].(map[string]any)
		}
		at["stray"] = true
		if schemas.valid(two, schemas.file(two), odd) {
			t.Errorf("the schema takes a stray key at %v", path)
		}
	}
	for _, key := range []string{"registrations", "registrations_omitted", "objects", "registration_context"} {
		odd := maps.Clone(v2)
		if v, ok := odd[key]; !ok || v != nil {
			t.Errorf("%s is %v, not null", key, v)
		}
		if odd[key] = []any{}; key == "registrations_omitted" {
			odd[key] = 0
		}
		if schemas.valid(two, schemas.file(two), decodeSaved(t, scanJSON(t, odd))) {
			t.Errorf("the schema takes a value for %s alone", key)
		}
	}
	odd := decodeSaved(t, scanJSON(t, v2))
	odd["repair_order"].([]any)[0].(map[string]any)["kind"] = "route_gap"
	if schemas.valid(two, schemas.file(two), odd) {
		t.Error("the schema takes the item kind route_gap")
	}

	for _, tc := range otherVersionCases(t) {
		dir := writeScanPair(t, tc.findings, tc.manifest)
		for _, request := range []map[string]any{packetRequest(intakeRequest(dir), "work_ids", work[0]), packetV2Request(intakeRequest(dir), "work_ids", work[0])} {
			if code, stdout, stderr := runAgentRequest(t, []string{"scan-packet"}, request); code != 1 || len(stdout) != 0 || !strings.Contains(stderr, tc.message) {
				t.Errorf("%s, %v: exit %d, stdout %d bytes, stderr %q", tc.name, request["schema"], code, len(stdout), stderr)
			}
		}
	}

	report := decodeSaved(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/cards"))
	delete(report, "shared_code")
	delete(report, "functions")
	for _, v := range report["uses"].([]any) {
		delete(v.(map[string]any), "function_id")
	}
	dir = writeScanPair(t, scanJSON(t, report), nil)
	doc := askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...)
	for key, want := range map[string]any{"cards_recorded": false, "functions_recorded": false, "shared_code_recorded": false, "cards": nil, "functions": nil, "places": nil} {
		if doc[key] != want {
			t.Errorf("%s is %v on a report without cards and functions", key, doc[key])
		}
	}
	homes := map[string]int{}
	for _, p := range tableRows(doc, "packets") {
		home := p["home"].(map[string]any)
		homes[home["kind"].(string)]++
		if home["kind"] == "unknown" && (home["reason"] != "cards_not_recorded" || home["entry_id"] != p["entry_id"]) {
			t.Errorf("an unknown home is %v", home)
		}
	}
	if !maps.Equal(homes, map[string]int{"unknown": 13, "settings": 2}) {
		t.Errorf("homes without cards are %v", homes)
	}
}

// TestPacketV2SelectCards is 05.13: a selection by card gives what the same
// work IDs give, every wrong request fails at its own step without repeating
// its values. TestPacketV2SelectPages holds the pages of a large card.
func TestPacketV2SelectCards(t *testing.T) {
	t.Parallel()
	report, notify := notifyReport(t)
	raw := scanJSON(t, report)
	dir := writeScanPair(t, raw, nil)
	work := slices.Concat(workAt(t, dir, report, 18), workAt(t, dir, report, 25), workAt(t, dir, report, 40))
	slices.Sort(work)
	_, byCard, _ := askSelection(t, packetV2Request(intakeRequest(dir), "card_ids", notify.cardID()))
	_, byWork, _ := askSelection(t, packetV2Request(intakeRequest(dir), "work_ids", work...))
	if byCard != byWork || byCard == "" {
		t.Error("a selection by card differs from that of its work IDs")
	}
	cards := writeScanPair(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/cards"), nil)
	var ids []string
	for _, v := range decodeSaved(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/cards"))["shared_code"].(map[string]any)["cards"].([]any) {
		ids = append(ids, v.(map[string]any)["id"].(string))
	}
	if doc := askPacketV2(t, cards, "card_ids", ids[:2]...); len(tableRows(doc, "cards")) != 2 || len(tableRows(doc, "packets")) != 8 {
		t.Errorf("two cards give %d cards and %d items", len(tableRows(doc, "cards")), len(tableRows(doc, "packets")))
	}

	many := manyCardIDs()
	missing := intakeRequest(filepath.Join(t.TempDir(), "none"))
	_, _, broken := askSelection(t, packetRequest(missing, "work_ids", work[0]))
	plain := decodeSaved(t, raw)
	delete(plain, "shared_code")
	without := writeScanPair(t, scanJSON(t, plain), nil)
	refusedSelections(t, []refusedSelection{
		{"two selectors", withField(packetV2Request(missing, "card_ids", many...), "work_ids", work), "invalid_schema: select with exactly one of work_ids, entry_ids, card_ids, registration_ids or protection_ids"},
		{"no selector", map[string]any{"schema": packetV2SchemaID, "capture": intakeRequest(dir)}, "invalid_schema: select with exactly one of work_ids, entry_ids, card_ids, registration_ids or protection_ids"},
		{"0 IDs", packetV2Request(missing, "card_ids", []string{}...), "size_limit: card_ids: give 1 to 256 IDs"},
		{"257 IDs", packetV2Request(missing, "card_ids", many...), "size_limit: card_ids: give 1 to 256 IDs"},
		{"unsorted", packetV2Request(missing, "card_ids", many[1], many[0]), "invalid_schema: card_ids: IDs must be sorted and distinct"},
		{"duplicate", packetV2Request(missing, "card_ids", many[0], many[0]), "invalid_schema: card_ids: IDs must be sorted and distinct"},
		{"broken capture", packetV2Request(missing, "card_ids", many[0]), strings.TrimSpace(broken)},
		{"no cards", packetV2Request(intakeRequest(without), "card_ids", many[0]), "invalid_schema: card_ids: this report records no cards for this build"},
		{"unknown card", packetV2Request(intakeRequest(cards), "card_ids", ids[0], ids[1], ids[2], "card:v1:"+strings.Repeat("f", 64)), "invalid_schema: card_ids: unknown card at index 3"},
		{"unknown card before the cursor", withField(packetV2Request(intakeRequest(cards), "card_ids", many[0]), "cursor", "x"), "invalid_schema: card_ids: unknown card at index 0"},
		{"unknown work ID", packetV2Request(intakeRequest(dir), "work_ids", "sc-"+strings.Repeat("0", 64)), "invalid_schema: work_ids: unknown work item at index 0"},
		{"unknown entry", packetV2Request(intakeRequest(dir), "entry_ids", "entry:v1:missing"), "invalid_schema: entry_ids: unknown entry at index 0"},
		{"unknown key", withField(packetV2Request(intakeRequest(dir), "work_ids", work[0]), "gap_ids", many[:1]), "invalid_schema: request fields or types are invalid"},
	})
}

// TestPacketV2SelectPages is the part of the selection by card that needs a
// large report: a card of 600 items in three pages, each of which the saved
// reader takes with its repair rows (review pass 2 of 350 P1), the refusals
// that need a cursor of such a report, and an entry of 257 items.
func TestPacketV2SelectPages(t *testing.T) {
	skipUnderRace(t)
	t.Parallel()
	report, notify := notifyReport(t)
	dir := writeScanPair(t, scanJSON(t, report), nil)
	work := slices.Concat(workAt(t, dir, report, 18), workAt(t, dir, report, 40))
	slices.Sort(work)
	big := writeScanPair(t, scanJSON(t, buildReport(t, []builtFunction{notify}, repeatRecords(600, builtRecord{line: 18, like: likeReview}))), nil)
	var pages []int
	var all []string
	request := packetV2Request(intakeRequest(big), "card_ids", notify.cardID())
	foreign := ""
	for {
		doc := runPacketV2(t, request, 0)
		pages = append(pages, len(tableRows(doc, "packets")))
		for _, p := range tableRows(doc, "packets") {
			all = append(all, p["work_id"].(string))
		}
		if tableRows(doc, "cards")[0]["entries_total"] != 600.0 {
			t.Error("a page counts only its own entries")
		}
		saved := saveBytes(t, scanJSON(t, doc))
		if rows, err := codescan.ReadSavedRepairOrder(saved); err != nil || len(rows) != len(tableRows(doc, "repair_order")) {
			t.Errorf("the saved reader gives %d repair rows of a page, %v", len(rows), err)
		}
		if items, err := codescan.ReadSavedPacket(saved, nil); err != nil || len(items) != len(tableRows(doc, "packets")) {
			t.Errorf("the saved reader gives %d items of a page, %v", len(items), err)
		}
		if doc["next_cursor"] == nil {
			break
		}
		foreign = doc["next_cursor"].(string)
		request["cursor"] = foreign
	}
	if !slices.Equal(pages, []int{256, 256, 88}) || !slices.Equal(all, sortedValues(intakeWorkIDs(t, big))) {
		t.Errorf("pages of %v items, %d in all", pages, len(all))
	}
	widePair := writeScanPair(t, scanJSON(t, buildReport(t, nil, [][]builtRecord{distinctRecords(257)})), nil)
	refusedSelections(t, []refusedSelection{
		{"cursor of another report", withField(packetV2Request(intakeRequest(dir), "card_ids", notify.cardID()), "cursor", foreign), "invalid_schema: cursor belongs to another report or selection"},
		{"no cursor of ours", withField(packetV2Request(intakeRequest(big), "card_ids", notify.cardID()), "cursor", "e30"), "invalid_schema: cursor belongs to another report or selection"},
		{"entry of 257 items", packetV2Request(intakeRequest(widePair), "entry_ids", builtEntryID(0)), "size_limit: entry_ids: the selection holds 257 items; at most 256 can be selected"},
		{"cursor with work IDs", withField(packetV2Request(intakeRequest(dir), "work_ids", work[0]), "cursor", foreign), "invalid_schema: cursor: only card_ids, registration_ids and protection_ids are paged"},
	})
}

// refusedSelection is one scan-packet request that must be refused with a
// message.
type refusedSelection struct {
	name    string
	request map[string]any
	message string
}

func askSelection(t *testing.T, request map[string]any) (int, string, string) {
	t.Helper()
	code, stdout, stderr := runAgentRequest(t, []string{"scan-packet"}, request)
	return code, string(stdout), stderr
}

func withField(request map[string]any, key string, v any) map[string]any {
	request[key] = v
	return request
}

// manyCardIDs is 257 sorted card IDs that no report holds.
func manyCardIDs() []string {
	many := make([]string, 257)
	for n := range many {
		many[n] = fmt.Sprintf("card:v1:%064x", n)
	}
	return many
}

// refusedSelections holds each request to exit 1, empty output and its
// message, which repeats no value of the request.
func refusedSelections(t *testing.T, cases []refusedSelection) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := askSelection(t, tc.request)
			if code != 1 || stdout != "" || !strings.Contains(stderr, tc.message) {
				t.Errorf("exit %d, stdout %d bytes, stderr %q; want %q", code, len(stdout), stderr, tc.message)
			}
			for _, key := range []string{"card_ids", "work_ids", "entry_ids", "registration_ids", "protection_ids", "cursor"} {
				raw, _ := json.Marshal(tc.request[key])
				var values []string
				if json.Unmarshal(raw, &values) != nil {
					values = []string{textOf(tc.request[key])}
				}
				for _, v := range values {
					if len(v) > 2 && strings.Contains(stderr, v) {
						t.Errorf("stderr repeats a value of the request: %q", stderr)
					}
				}
			}
		})
	}
}

// distinctRecords is n records of one page, each at an operation of its own.
func distinctRecords(n int) []builtRecord {
	records := make([]builtRecord, n)
	for k := range records {
		records[k] = builtRecord{line: 100 + k, like: likeReview}
	}
	return records
}
