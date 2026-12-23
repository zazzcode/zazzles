package cli_test

import (
	"cmp"
	"maps"
	"math"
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
	c := packetV2Check{t: t, doc: doc, members: tableRows(doc, "members"), byWork: rowsBy(doc, "members", "work_id"), packets: rowsBy(doc, "packets", "work_id"),
		entries: rowsBy(doc, "entries", "id"), places: rowsBy(doc, "places", "id"), cards: rowsBy(doc, "cards", "id"),
		functions: rowsBy(doc, "functions", "id"), groups: rowsBy(doc, "setting_groups", "id")}
	c.checkOrder()
	items := c.checkWork()
	for id, p := range c.packets {
		c.checkItem(id, p, items[id])
	}
	c.checkRosters()
	c.checkCounts()
	c.checkComplete()
	c.checkProtections()
	c.checkHoldTriggers()
	c.checkRegistrations()
}

// packetV2Check is one response with its tables by ID.
type packetV2Check struct {
	t                                                          *testing.T
	doc                                                        map[string]any
	members                                                    []map[string]any
	byWork, packets, entries, places, cards, functions, groups map[string]map[string]any
}

// inRange checks one position in a table.
func (c packetV2Check) inRange(what string, v any, table string) {
	c.t.Helper()
	if n, ok := v.(float64); ok && int(n) >= len(c.doc[table].([]any)) {
		c.t.Errorf("%s points past %s: %v", what, table, n)
	}
}

// known checks one ID of a table.
func (c packetV2Check) known(what string, id any, table map[string]map[string]any) {
	c.t.Helper()
	if id != nil && table[id.(string)] == nil {
		c.t.Errorf("%s names no row of the response: %v", what, id)
	}
}

// roster checks one limited list of member positions.
func (c packetV2Check) roster(what string, row map[string]any, list, total, omitted string) {
	c.t.Helper()
	at := indexList(row[list])
	for _, n := range at {
		if n >= len(c.members) {
			c.t.Fatalf("%s points past members: %d", what, n)
		}
	}
	if !slices.IsSorted(at) || len(slices.Compact(slices.Clone(at))) != len(at) {
		c.t.Errorf("%s: %s is not ascending: %v", what, list, at)
	}
	if int(row[total].(float64)) != len(at)+int(row[omitted].(float64)) {
		c.t.Errorf("%s: %v listed and %v omitted are not %v in total", what, len(at), row[omitted], row[total])
	}
}

// checkOrder checks the order of the tables and the references of members.
func (c packetV2Check) checkOrder() {
	c.t.Helper()
	for _, table := range []string{"applications", "cards", "entries", "functions", "objects", "places", "protections", "setting_groups"} {
		if rows := tableRows(c.doc, table); !slices.IsSortedFunc(rows, func(a, b map[string]any) int { return strings.Compare(a["id"].(string), b["id"].(string)) }) {
			c.t.Errorf("%s is not sorted by ID", table)
		}
	}
	for n, m := range c.members {
		if n > 0 && c.members[n-1]["work_id"].(string) >= m["work_id"].(string) {
			c.t.Error("members are not in work ID order")
		}
		c.known("a member's entry", m["entry_id"], c.entries)
		c.inRange("a member", m["caller_definition"], "locations")
		c.inRange("a member", m["operation"], "locations")
	}
}

// checkWork returns the repair item of each work ID. Each is in exactly one,
// and only an item of packets is selected.
func (c packetV2Check) checkWork() map[string]string {
	c.t.Helper()
	for id, m := range c.byWork {
		if (c.packets[id] != nil) != (m["selected"] == true) {
			c.t.Errorf("member %s: selected is %v", id, m["selected"])
		}
		checkAnswerRow(c.t, m)
	}
	items := map[string]string{}
	for _, row := range tableRows(c.doc, "repair_order") {
		for _, w := range stringList(row["work_ids"]) {
			if items[w] != "" || c.byWork[w] == nil {
				c.t.Errorf("work ID %s is in two repair items or names no member", w)
			}
			items[w] = row["kind"].(string) + " " + row["id"].(string)
		}
		c.known("a route item", row["entry_id"], c.entries)
	}
	if len(items) != len(c.byWork) {
		c.t.Errorf("%d of %d members stand in a repair item", len(items), len(c.byWork))
	}
	return items
}

// checkItem checks one selected item against its member row, its repair item
// and the tables it points into.
func (c packetV2Check) checkItem(id string, p map[string]any, item string) {
	c.t.Helper()
	m := c.byWork[id]
	if m == nil {
		c.t.Fatalf("packet %s has no member row", id)
	}
	for _, key := range []string{"finding_id", "use_id", "entry_id", "status", "kind", "protection_answer", "answer_source", "answer_with_status", "saved_protection", "status_from_assessment"} {
		if !reflect.DeepEqual(p[key], m[key]) {
			c.t.Errorf("packet %s and its member row differ in %s: %v, %v", id, key, p[key], m[key])
		}
	}
	home := p["home"].(map[string]any)
	want := map[string]string{"settings": "setting", "shared": "card", "route": "route", "unknown": "route"}[home["kind"].(string)] + " " +
		cmp.Or(textOf(home["setting_id"]), textOf(home["card_id"]), textOf(home["entry_id"]))
	if item != want {
		c.t.Errorf("packet %s has the home %s and stands in the item %s", id, want, item)
	}
	c.known("a home", home["card_id"], c.cards)
	c.known("a home", home["setting_id"], c.groups)
	c.known("a home", home["entry_id"], c.entries)
	c.known("a home", home["direct_entry_id"], c.entries)
	if c.doc["functions_recorded"] == true {
		c.known("a packet's function", p["function_id"], c.functions)
	}
	for _, v := range p["evidence"].([]any) {
		c.inRange("evidence", v.(map[string]any)["location"], "locations")
	}
	c.inRange("a site", p["site"], "sites")
	c.inRange("a group", p["group"].(map[string]any)["roster"], "groups")
	for _, n := range indexList(p["linked"]) {
		c.inRange("a link", float64(n), "members")
	}
	for _, v := range listOf(p["place_ids"]) {
		c.known("a packet's place", v.(map[string]any)["id"], c.places)
	}
	if scope, ok := p["setting_scope"].(map[string]any); ok {
		c.known("a setting scope", scope["application_id"], rowsBy(c.doc, "applications", "id"))
	}
}

// checkRosters checks every limited list of members and entries.
func (c packetV2Check) checkRosters() {
	c.t.Helper()
	for id, p := range c.places {
		c.roster("place "+id, p, "members", "members_total", "members_omitted")
		if len(p["entries"].([]any))+int(p["entries_omitted"].(float64)) != int(p["entries_total"].(float64)) {
			c.t.Errorf("place %s: entries do not add up", id)
		}
	}
	for _, row := range tableRows(c.doc, "sites") {
		c.roster("site", row, "members", "members_total", "members_omitted")
	}
	for _, row := range tableRows(c.doc, "groups") {
		c.roster("group", row, "members", "members_total", "members_omitted")
		c.inRange("a representative", row["representative"], "members")
	}
	for id, row := range c.functions {
		c.roster("function "+id, row, "other_members", "other_total", "other_omitted")
		c.known("a function's card", row["card_id"], c.cards)
	}
}

// checkCounts checks the counts that cover the whole report.
func (c packetV2Check) checkCounts() {
	c.t.Helper()
	for _, table := range []string{"cards", "applications", "setting_groups"} {
		for _, row := range tableRows(c.doc, table) {
			listed := stringList(row["entry_ids"])
			for _, id := range listed {
				c.known(table, id, c.entries)
			}
			if total, ok := row["entries_total"].(float64); ok && int(total) != len(listed)+int(row["entries_omitted"].(float64)) {
				c.t.Errorf("%s %v: entries do not add up", table, row["id"])
			}
			if total, ok := row["entries_total"].(float64); ok && sumOf(row["outcomes"]) != int(total) {
				c.t.Errorf("%s %v: outcomes %v are not %v entries", table, row["id"], row["outcomes"], total)
			}
		}
	}
	for _, row := range tableRows(c.doc, "cards") {
		c.known("a card's function", row["function_id"], c.functions)
		for _, id := range stringList(row["place_ids"]) {
			c.known("a card's place", id, c.places)
		}
	}
}

// checkComplete holds context_complete to the omitted counts of every list. The entries of a
// line, also an access line, and of an object have only their own number.
func (c packetV2Check) checkComplete() {
	c.t.Helper()
	cut, _ := c.doc["registrations_omitted"].(float64)
	idle, _ := c.doc["entries_without_items_omitted"].(float64)
	cut += idle
	for _, table := range []string{"packets", "places", "sites", "groups", "functions", "cards", "applications", "setting_groups", "registration_context"} {
		for _, row := range tableRows(c.doc, table) {
			for key, v := range row {
				if n, ok := v.(float64); ok && strings.HasSuffix(key, "omitted") {
					cut += n
				}
			}
		}
	}
	for _, row := range tableRows(c.doc, "groups") {
		if row["representative"] == nil {
			cut++
		}
	}
	if (cut == 0) != (c.doc["context_complete"] == true) {
		c.t.Errorf("context_complete is %v beside %v omitted rows", c.doc["context_complete"], cut)
	}
}

// checkProtections recomputes each line's ID and checks that the line and
// its entries name each other.
func (c packetV2Check) checkProtections() {
	c.t.Helper()
	for _, row := range tableRows(c.doc, "protections") {
		if want := prefixedHash("prot:v1:", "protection", row["path"], row["sha256"], row["start_byte"], row["end_byte"]); row["id"] != want {
			c.t.Errorf("protection ID %v is not that of its row", row["id"])
		}
		if total, ok := row["entries_total"].(float64); ok && int(total) != len(row["entries"].([]any))+int(row["entries_omitted"].(float64)) {
			c.t.Errorf("protection %v: its entries do not add up", row["id"])
		}
		for _, v := range row["entries"].([]any) {
			id := v.(map[string]any)["entry_id"].(string)
			if c.entries[id] == nil || !slices.Contains(stringList(c.entries[id]["access"].(map[string]any)["protection_ids"]), row["id"].(string)) {
				c.t.Errorf("protection %v and entry %s do not name each other", row["id"], id)
			}
		}
	}
}

// checkHoldTriggers holds the one table of hold triggers (issue 363): it is
// always a list, every position of a hold names one of its rows, the rows
// stand in order of first use (items in response order, each item's holds
// and triggers in their order), every row is named and no two are equal.
func (c packetV2Check) checkHoldTriggers() {
	c.t.Helper()
	rows, ok := c.doc["hold_triggers"].([]any)
	if !ok {
		c.t.Fatalf("hold_triggers is %v, not a list", c.doc["hold_triggers"])
	}
	next := 0
	for _, p := range tableRows(c.doc, "packets") {
		for _, v := range p["holds"].([]any) {
			for _, x := range v.(map[string]any)["triggers"].([]any) {
				n, ok := x.(float64)
				if !ok || n != math.Trunc(n) || n < 0 || int(n) >= len(rows) {
					c.t.Fatalf("a hold of %v names %v, which is no row of hold_triggers", p["work_id"], x)
				}
				switch {
				case int(n) > next:
					c.t.Errorf("hold_triggers is not in order of first use: %v names row %v before row %d", p["work_id"], n, next)
				case int(n) == next:
					next++
				}
			}
		}
	}
	if next != len(rows) {
		c.t.Errorf("%d of %d hold triggers are named by a hold", next, len(rows))
	}
	seen := map[string]bool{}
	for _, row := range rows {
		key := string(scanJSON(c.t, row))
		if seen[key] {
			c.t.Errorf("a hold trigger stands twice: %s", key)
		}
		seen[key] = true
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
// response's tables: each hold's trigger positions become the rows of
// hold_triggers they name.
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
		"saved_protection", "place_ids", "site", "linked_omitted", "registered_in"} {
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
		// Packet v1 counts from the peers it shows, at most 64 of them.
		out["same_operation_omitted"] = tableRows(doc, "sites")[int(n)]["members_total"].(float64) - 1 - float64(len(peers))
	}
	out["same_operation"] = peers
	triggers, holds := listOf(doc["hold_triggers"]), []any{}
	for _, v := range p["holds"].([]any) {
		hold := maps.Clone(v.(map[string]any))
		rows := []any{}
		for _, at := range indexList(hold["triggers"]) {
			rows = append(rows, triggers[at])
		}
		hold["triggers"] = rows
		holds = append(holds, hold)
	}
	out["holds"] = holds
	return out
}
