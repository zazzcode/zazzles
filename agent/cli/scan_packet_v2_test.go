package cli_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

const packetV2SchemaID = "zazzles.agent.scan-packet/v2"

func packetV2Request(capture map[string]any, key string, ids ...string) map[string]any {
	return map[string]any{"schema": packetV2SchemaID, "capture": capture, key: ids}
}

func agentSchemas(t *testing.T) *schemaSet {
	t.Helper()
	return &schemaSet{t: t, dir: filepath.Join("..", "..", "docs", "agent", "schema"), files: map[string]any{}}
}

// askPacketV2 asks for a packet v2 of an unbound capture, checks the whole
// response and returns it.
func askPacketV2(t *testing.T, dir, key string, ids ...string) map[string]any {
	t.Helper()
	return runPacketV2(t, packetV2Request(intakeRequest(dir), key, ids...), 0)
}

func runPacketV2(t *testing.T, request map[string]any, want int) map[string]any {
	t.Helper()
	code, stdout, stderr := runAgentRequest(t, []string{"scan-packet"}, request)
	if code != want || stderr != "" {
		t.Fatalf("packet v2 exit %d, want %d, stderr %q", code, want, stderr)
	}
	doc := decodeSaved(t, stdout)
	const name = "zazzles.agent.scan-packet.v2.schema.json"
	if schemas := agentSchemas(t); !schemas.valid(name, schemas.file(name), doc) {
		t.Fatalf("packet v2 does not fit its schema: %.3000s", stdout)
	}
	checkPacketV2(t, doc)
	return doc
}

func tableRows(doc map[string]any, name string) []map[string]any {
	list, _ := doc[name].([]any)
	out := make([]map[string]any, len(list))
	for n, v := range list {
		out[n] = v.(map[string]any)
	}
	return out
}

func rowsBy(doc map[string]any, table, key string) map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, row := range tableRows(doc, table) {
		out[row[key].(string)] = row
	}
	return out
}

func indexList(v any) []int {
	list, _ := v.([]any)
	out := make([]int, len(list))
	for n, x := range list {
		out[n] = int(x.(float64))
	}
	return out
}

// checkPacketV2 holds what is true of every packet v2 response: each index
// and ID names a row, tables are sorted, totals equal the listed and the
// omitted rows, only packets are selected, each work ID is in one repair
// item, the one of its home, and derived values are those of scanmeaning.
func checkPacketV2(t *testing.T, doc map[string]any) {
	t.Helper()
	members, entries, places := tableRows(doc, "members"), rowsBy(doc, "entries", "id"), rowsBy(doc, "places", "id")
	inRange := func(what string, v any, table string) {
		if n, ok := v.(float64); ok && int(n) >= len(doc[table].([]any)) {
			t.Errorf("%s points past %s: %v", what, table, n)
		}
	}
	roster := func(what string, row map[string]any, list, total, omitted string) {
		at := indexList(row[list])
		for _, n := range at {
			if n >= len(members) {
				t.Fatalf("%s points past members: %d", what, n)
			}
		}
		if !slices.IsSorted(at) || len(slices.Compact(slices.Clone(at))) != len(at) {
			t.Errorf("%s: %s is not ascending: %v", what, list, at)
		}
		if int(row[total].(float64)) != len(at)+int(row[omitted].(float64)) {
			t.Errorf("%s: %v listed and %v omitted are not %v in total", what, len(at), row[omitted], row[total])
		}
		if row[omitted].(float64) > 0 && doc["context_complete"] == true {
			t.Errorf("%s: omitted rows beside a complete context", what)
		}
	}
	known := func(what string, id any, table map[string]map[string]any) {
		if id != nil && table[id.(string)] == nil {
			t.Errorf("%s names no row of the response: %v", what, id)
		}
	}
	for _, table := range []string{"applications", "cards", "entries", "functions", "places", "protections", "setting_groups"} {
		if rows := tableRows(doc, table); !slices.IsSortedFunc(rows, func(a, b map[string]any) int { return strings.Compare(a["id"].(string), b["id"].(string)) }) {
			t.Errorf("%s is not sorted by ID", table)
		}
	}
	byWork := map[string]map[string]any{}
	for n, m := range members {
		if n > 0 && members[n-1]["work_id"].(string) >= m["work_id"].(string) {
			t.Error("members are not in work ID order")
		}
		byWork[m["work_id"].(string)] = m
		known("a member's entry", m["entry_id"], entries)
		inRange("a member", m["caller_definition"], "locations")
		inRange("a member", m["operation"], "locations")
	}
	packets := rowsBy(doc, "packets", "work_id")
	for id, m := range byWork {
		if (packets[id] != nil) != (m["selected"] == true) {
			t.Errorf("member %s: selected is %v", id, m["selected"])
		}
		checkAnswerRow(t, m)
	}
	cards, functions, groups := rowsBy(doc, "cards", "id"), rowsBy(doc, "functions", "id"), rowsBy(doc, "setting_groups", "id")
	items := map[string]string{}
	for _, row := range tableRows(doc, "repair_order") {
		for _, w := range stringList(row["work_ids"]) {
			if items[w] != "" || byWork[w] == nil {
				t.Errorf("work ID %s is in two repair items or names no member", w)
			}
			items[w] = row["kind"].(string) + " " + row["id"].(string)
		}
		known("a route item", row["entry_id"], entries)
	}
	if len(items) != len(byWork) {
		t.Errorf("%d of %d members stand in a repair item", len(items), len(byWork))
	}
	for id, p := range packets {
		m := byWork[id]
		if m == nil {
			t.Fatalf("packet %s has no member row", id)
		}
		for _, key := range []string{"finding_id", "use_id", "entry_id", "status", "kind", "protection_answer", "answer_source", "answer_with_status", "saved_protection", "status_from_assessment"} {
			if !reflect.DeepEqual(p[key], m[key]) {
				t.Errorf("packet %s and its member row differ in %s: %v, %v", id, key, p[key], m[key])
			}
		}
		home := p["home"].(map[string]any)
		want := map[string]string{"settings": "setting", "shared": "card", "route": "route", "unknown": "route"}[home["kind"].(string)] + " " +
			cmp.Or(textOf(home["setting_id"]), textOf(home["card_id"]), textOf(home["entry_id"]))
		if items[id] != want {
			t.Errorf("packet %s has the home %s and stands in the item %s", id, want, items[id])
		}
		known("a home", home["card_id"], cards)
		known("a home", home["setting_id"], groups)
		known("a home", home["entry_id"], entries)
		known("a home", home["direct_entry_id"], entries)
		if doc["functions_recorded"] == true {
			known("a packet's function", p["function_id"], functions)
		}
		for _, v := range p["evidence"].([]any) {
			inRange("evidence", v.(map[string]any)["location"], "locations")
		}
		inRange("a site", p["site"], "sites")
		inRange("a group", p["group"].(map[string]any)["roster"], "groups")
		for _, n := range indexList(p["linked"]) {
			inRange("a link", float64(n), "members")
		}
		for _, v := range listOf(p["place_ids"]) {
			known("a packet's place", v.(map[string]any)["id"], places)
		}
		if scope, ok := p["setting_scope"].(map[string]any); ok {
			known("a setting scope", scope["application_id"], rowsBy(doc, "applications", "id"))
		}
	}
	for id, p := range places {
		roster("place "+id, p, "members", "members_total", "members_omitted")
		for _, v := range p["entries"].([]any) {
			known("a place's entry", v.(map[string]any)["entry_id"], entries)
		}
		if len(p["entries"].([]any))+int(p["entries_omitted"].(float64)) != int(p["entries_total"].(float64)) {
			t.Errorf("place %s: entries do not add up", id)
		}
	}
	for _, row := range tableRows(doc, "sites") {
		roster("site", row, "members", "members_total", "members_omitted")
	}
	for _, row := range tableRows(doc, "groups") {
		roster("group", row, "members", "members_total", "members_omitted")
		inRange("a representative", row["representative"], "members")
	}
	for id, row := range functions {
		roster("function "+id, row, "other_members", "other_total", "other_omitted")
		known("a function's card", row["card_id"], cards)
	}
	for _, table := range []string{"cards", "applications", "setting_groups"} {
		for _, row := range tableRows(doc, table) {
			listed := stringList(row["entry_ids"])
			for _, id := range listed {
				known(table, id, entries)
			}
			if total, ok := row["entries_total"].(float64); ok && int(total) != len(listed)+int(row["entries_omitted"].(float64)) {
				t.Errorf("%s %v: entries do not add up", table, row["id"])
			}
			if total, ok := row["entries_total"].(float64); ok && sumOf(row["outcomes"]) != int(total) {
				t.Errorf("%s %v: outcomes %v are not %v entries", table, row["id"], row["outcomes"], total)
			}
		}
	}
	for _, row := range tableRows(doc, "cards") {
		known("a card's function", row["function_id"], functions)
		for _, id := range stringList(row["place_ids"]) {
			known("a card's place", id, places)
		}
	}
	for _, row := range tableRows(doc, "protections") {
		if want := prefixedHash("prot:v1:", "protection", row["path"], row["sha256"], row["start_byte"], row["end_byte"]); row["id"] != want {
			t.Errorf("protection ID %v is not that of its row", row["id"])
		}
		for _, v := range row["entries"].([]any) {
			id := v.(map[string]any)["entry_id"].(string)
			if entries[id] == nil || !slices.Contains(stringList(entries[id]["access"].(map[string]any)["protection_ids"]), row["id"].(string)) {
				t.Errorf("protection %v and entry %s do not name each other", row["id"], id)
			}
		}
	}
}

func listOf(v any) []any { list, _ := v.([]any); return list }

func textOf(v any) string { s, _ := v.(string); return s }

func sumOf(v any) int {
	n := 0
	for _, x := range v.(map[string]any) {
		n += int(x.(float64))
	}
	return n
}

// checkAnswerRow holds answer_with_status to scanmeaning's one function.
func checkAnswerRow(t *testing.T, row map[string]any) {
	t.Helper()
	record := map[string]string{"confirmed_vulnerability": "finding", "poor_practice": "finding", "protected_for_claim": "protection"}[row["status"].(string)]
	outcome := scanmeaning.OutcomeOf(cmp.Or(record, "analysis"), row["status"].(string))
	if _, with := scanmeaning.AnswerWords(row["protection_answer"].(string), outcome); with != row["answer_with_status"] {
		t.Errorf("%v: answer %v beside %v has answer_with_status %v", row["work_id"], row["protection_answer"], row["status"], row["answer_with_status"])
	}
}

// expandV2 writes a packet v2 item as packet v1 gives it, out of the
// response's tables.
func expandV2(doc map[string]any, p map[string]any) map[string]any {
	members, entries := tableRows(doc, "members"), rowsBy(doc, "entries", "id")
	location := func(v any) any {
		if v == nil {
			return nil
		}
		return doc["locations"].([]any)[int(v.(float64))]
	}
	out := maps.Clone(p)
	for _, key := range []string{"entry_id", "function_id", "home", "problem_key", "setting_scope", "protection_answer", "answer_source", "answer_with_status",
		"saved_protection", "place_ids", "site", "linked_omitted"} {
		delete(out, key)
	}
	caller, operation, entry := maps.Clone(p["caller"].(map[string]any)), maps.Clone(p["operation"].(map[string]any)), maps.Clone(entries[p["entry_id"].(string)])
	entry["registration"] = location(caller["registration"])
	delete(entry, "access")
	delete(entry, "registration_ids")
	delete(caller, "registration")
	caller["definition"], operation["location"] = location(caller["definition"]), location(operation["location"])
	out["entry"], out["caller"], out["operation"], out["shared_places"] = entry, caller, operation, p["place_ids"]
	for _, list := range []struct{ name, key string }{{"evidence", "location"}, {"blockers", "at"}} {
		rows := []any{}
		for _, v := range p[list.name].([]any) {
			row := maps.Clone(v.(map[string]any))
			row[list.key] = location(row[list.key])
			rows = append(rows, row)
		}
		out[list.name] = rows
	}
	pick := func(m map[string]any, keys ...string) map[string]any {
		row := map[string]any{}
		for _, key := range keys {
			row[key] = m[key]
		}
		if _, ok := row["caller_definition"]; ok {
			row["caller_definition"] = location(row["caller_definition"])
		}
		return row
	}
	group := p["group"].(map[string]any)
	inGroup := map[int]bool{}
	folded := []any{}
	if n, ok := group["roster"].(float64); ok {
		row := tableRows(doc, "groups")[int(n)]
		inGroup[int(row["representative"].(float64))] = true
		for _, at := range indexList(row["members"]) {
			inGroup[at] = true
			if group["represented_by"] == nil {
				folded = append(folded, pick(members[at], "work_id", "finding_id", "entry_id", "caller_definition", "status"))
			}
		}
	}
	out["group"] = map[string]any{"represented_by": group["represented_by"], "members": folded}
	linked := indexList(p["linked"])
	links := []any{}
	for _, at := range linked {
		links = append(links, pick(members[at], "work_id", "finding_id", "kind", "status"))
	}
	out["linked"] = links
	peers := []any{}
	if n, ok := p["site"].(float64); ok {
		for _, at := range indexList(tableRows(doc, "sites")[int(n)]["members"]) {
			if members[at]["work_id"] == p["work_id"] || len(peers) == 64 {
				continue
			}
			row := pick(members[at], "work_id", "finding_id", "entry_id", "caller_definition", "kind", "status")
			row["same_group"], row["linked"] = inGroup[at], slices.Contains(linked, at)
			peers = append(peers, row)
		}
	}
	out["same_operation"] = peers
	return out
}

// TestPacketV2Expand is 05.6: every packet v2 item says what packet v1 says
// of the same work ID, for each saved capture, a bound pair and the first
// and last record of a site with more records than one item shows.
func TestPacketV2Expand(t *testing.T) {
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
			"shared_code_notes", "shared_code_recorded", "unassessed"} {
			if !reflect.DeepEqual(v1[key], v2[key]) {
				t.Errorf("%s differs from packet v1", key)
			}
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
		if len(tableRows(doc, "sites")) != 1 || len(indexList(site["members"])) != 66 || site["members_total"] != 70.0 {
			t.Errorf("the site row is %v", site)
		}
		for _, p := range tableRows(doc, "packets") {
			if p["same_operation_omitted"] != 5.0 {
				t.Errorf("same_operation_omitted is %v, not 5", p["same_operation_omitted"])
			}
		}
	})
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

// TestPacketV2Function is 05.1: one selected record shows its card with both
// operations, every caller once and every record there, and selects nothing
// else.
func TestPacketV2Function(t *testing.T) {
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
	if !maps.Equal(lines, map[float64]int{18: 6, 40: 5}) {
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

// TestPacketV2LocalFunction is 05.9: a record that stands on no card keeps
// its caller and home and gets the function around it, with the function's
// card when it has one and the other work inside it.
func TestPacketV2LocalFunction(t *testing.T) {
	report, notify := notifyReport(t)
	dir := writeScanPair(t, scanJSON(t, report), nil)
	doc := askPacketV2(t, dir, "work_ids", workAt(t, dir, report, 25)[0])
	p := tableRows(doc, "packets")[0]
	if home := p["home"].(map[string]any); home["kind"] != "route" || home["entry_id"] != builtEntryID(0) || p["function_id"] != notify.id() {
		t.Errorf("the local record has the home %v and the function %v", home, p["function_id"])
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
	for _, key := range []string{"registrations", "objects", "registration_context"} {
		odd := maps.Clone(v2)
		if v, ok := odd[key]; !ok || v != nil {
			t.Errorf("%s is %v, not null", key, v)
		}
		if odd[key] = []any{}; schemas.valid(two, schemas.file(two), odd) {
			t.Errorf("the schema takes a value for %s", key)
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
// its values, and a large card comes in pages.
func TestPacketV2SelectCards(t *testing.T) {
	report, notify := notifyReport(t)
	raw := scanJSON(t, report)
	dir := writeScanPair(t, raw, nil)
	work := slices.Concat(workAt(t, dir, report, 18), workAt(t, dir, report, 40))
	slices.Sort(work)
	ask := func(request map[string]any) (int, string, string) {
		code, stdout, stderr := runAgentRequest(t, []string{"scan-packet"}, request)
		return code, string(stdout), stderr
	}
	_, byCard, _ := ask(packetV2Request(intakeRequest(dir), "card_ids", notify.cardID()))
	_, byWork, _ := ask(packetV2Request(intakeRequest(dir), "work_ids", work...))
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
		if doc["next_cursor"] == nil {
			break
		}
		foreign = doc["next_cursor"].(string)
		request["cursor"] = foreign
	}
	if !slices.Equal(pages, []int{256, 256, 88}) || !slices.Equal(all, sortedValues(intakeWorkIDs(t, big))) {
		t.Errorf("pages of %v items, %d in all", pages, len(all))
	}

	many := make([]string, 257)
	for n := range many {
		many[n] = fmt.Sprintf("card:v1:%064x", n)
	}
	missing := intakeRequest(filepath.Join(t.TempDir(), "none"))
	_, _, broken := ask(packetRequest(missing, "work_ids", work[0]))
	plain := decodeSaved(t, raw)
	delete(plain, "shared_code")
	without := writeScanPair(t, scanJSON(t, plain), nil)
	with := func(request map[string]any, key string, v any) map[string]any {
		request[key] = v
		return request
	}
	wide := buildReport(t, nil, [][]builtRecord{distinctRecords(257)})
	widePair := writeScanPair(t, scanJSON(t, wide), nil)
	for _, tc := range []struct {
		name    string
		request map[string]any
		message string
	}{
		{"two selectors", with(packetV2Request(missing, "card_ids", many...), "work_ids", work), "invalid_schema: select with exactly one of work_ids, entry_ids or card_ids"},
		{"no selector", map[string]any{"schema": packetV2SchemaID, "capture": intakeRequest(dir)}, "invalid_schema: select with exactly one of work_ids, entry_ids or card_ids"},
		{"0 IDs", packetV2Request(missing, "card_ids", []string{}...), "size_limit: card_ids: give 1 to 256 IDs"},
		{"257 IDs", packetV2Request(missing, "card_ids", many...), "size_limit: card_ids: give 1 to 256 IDs"},
		{"unsorted", packetV2Request(missing, "card_ids", many[1], many[0]), "invalid_schema: card_ids: IDs must be sorted and distinct"},
		{"duplicate", packetV2Request(missing, "card_ids", many[0], many[0]), "invalid_schema: card_ids: IDs must be sorted and distinct"},
		{"broken capture", packetV2Request(missing, "card_ids", many[0]), strings.TrimSpace(broken)},
		{"no cards", packetV2Request(intakeRequest(without), "card_ids", many[0]), "invalid_schema: card_ids: this report records no cards for this build"},
		{"unknown card", packetV2Request(intakeRequest(cards), "card_ids", ids[0], ids[1], ids[2], "card:v1:"+strings.Repeat("f", 64)), "invalid_schema: card_ids: unknown card at index 3"},
		{"unknown card before the cursor", with(packetV2Request(intakeRequest(cards), "card_ids", many[0]), "cursor", "x"), "invalid_schema: card_ids: unknown card at index 0"},
		{"cursor of another report", with(packetV2Request(intakeRequest(dir), "card_ids", notify.cardID()), "cursor", foreign), "invalid_schema: cursor belongs to another report or selection"},
		{"no cursor of ours", with(packetV2Request(intakeRequest(big), "card_ids", notify.cardID()), "cursor", "e30"), "invalid_schema: cursor belongs to another report or selection"},
		{"unknown work ID", packetV2Request(intakeRequest(dir), "work_ids", "sc-"+strings.Repeat("0", 64)), "invalid_schema: work_ids: unknown work item at index 0"},
		{"unknown entry", packetV2Request(intakeRequest(dir), "entry_ids", "entry:v1:missing"), "invalid_schema: entry_ids: unknown entry at index 0"},
		{"entry of 257 items", packetV2Request(intakeRequest(widePair), "entry_ids", builtEntryID(0)), "size_limit: entry_ids: the selection holds 257 items; at most 256 can be selected"},
		{"cursor with work IDs", with(packetV2Request(intakeRequest(dir), "work_ids", work[0]), "cursor", foreign), "invalid_schema: cursor: only card_ids, registration_ids, protection_ids and gap_ids are paged"},
		{"unknown key", with(packetV2Request(intakeRequest(dir), "work_ids", work[0]), "gap_ids", many[:1]), "invalid_schema: request fields or types are invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := ask(tc.request)
			if code != 1 || stdout != "" || !strings.Contains(stderr, tc.message) {
				t.Errorf("exit %d, stdout %d bytes, stderr %q; want %q", code, len(stdout), stderr, tc.message)
			}
			for _, key := range []string{"card_ids", "work_ids", "entry_ids", "cursor"} {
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
