package cli_test

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const registrationNoRowNote = "No line that names a function, such as middleware, is listed here. That proves nothing about an entry: functions handed to its object are only counted, " +
	"in objects, and the scan can miss lines."

// registrationRowNotes are the sentences of a packet with a row, pinned word for word.
var registrationRowNotes = []string{
	"Registered functions, such as middleware, are facts about lines. An entry on a line means that the line names the function for it, not that the function runs for it, and a line can " +
		"also remove a function. Which routes a function runs for is not established, with one exception: a line's placement holds for exactly the entries of " +
		"that line when its source is reader, its reach is these_entries, its runs is not cannot_tell, and the line's limits do not hold object_unresolved. An answer of a model gives no route, and no route is named as " +
		"affected. No line says that a function protects something, and an entry without a line proves nothing.",
	"To test a repair inside a registered function, find a request that runs the weak line, not only the function: read the conditions before that line in the code (the item's evidence " +
		"names those that the scan recorded and can lack one), then the registration line and the framework's own code. Where the application can run, send the same request before and " +
		"after the repair and compare the effect.",
	"One such request proves the repair for that request only: the other conditions, registration lines and callers still need their check. Finding no such request does not show that the code is " +
		"unreachable.",
}

var registrationTables = []string{"registrations", "objects", "registration_context"}

func registrationFile(parts ...string) string {
	return filepath.Join(append([]string{"..", "..", "scan", "cli", "testdata", "registrations"}, parts...)...)
}

// registrationReport is a saved capture of the scanner with registered functions.
func registrationReport(t *testing.T, name string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(registrationFile("capture", name, "findings.json"))
	if err != nil {
		t.Fatal(err)
	}
	return decodeSaved(t, raw)
}

func entryNamed(t *testing.T, report map[string]any, name string) string {
	t.Helper()
	for _, e := range tableRows(report, "entries") {
		if e["name"] == name {
			return e["id"].(string)
		}
	}
	t.Fatalf("no entry %s", name)
	return ""
}

// checkRegistrations holds what is true of the registration tables of every packet v2: all
// null together, each reference has its row, each cut list its number, and the notes say what
// the rows mean.
func (c packetV2Check) checkRegistrations() {
	c.t.Helper()
	notes := stringList(c.doc["shared_code_notes"])
	if c.doc["registrations"] == nil {
		for _, table := range []string{"packets", "cards"} {
			for _, row := range tableRows(c.doc, table) {
				if v, ok := row["registered_in"]; ok {
					c.t.Errorf("%s: registered_in %v without registrations", table, v)
				}
			}
		}
		return
	}
	want := []string{registrationNoRowNote}
	if len(tableRows(c.doc, "registrations")) > 0 {
		want = registrationRowNotes
	}
	if len(notes) < len(want) || !slices.Equal(notes[len(notes)-len(want):], want) || strings.Contains(strings.Join(notes, " "), "Middleware is not listed") {
		c.t.Errorf("the notes are %q", notes)
	}
	rows, objects, defs := rowsBy(c.doc, "registrations", "id"), rowsBy(c.doc, "objects", "id"), rowsBy(c.doc, "registration_context", "id")
	entries := func(what string, row map[string]any) {
		ids := stringList(row["entry_ids"])
		if !slices.IsSorted(ids) || len(ids)+int(row["entries_omitted"].(float64)) != int(row["entries_total"].(float64)) {
			c.t.Errorf("%s: %d entries listed, %v omitted, %v in all", what, len(ids), row["entries_omitted"], row["entries_total"])
		}
		for _, id := range ids {
			if e := c.entries[id]; e != nil && e["kind"] == "function" {
				c.t.Errorf("%s lists the function entry %s", what, id)
			}
		}
	}
	for id, row := range rows {
		entries(id, row)
		c.known("a registration", row["object_id"], objects)
		c.known("a registration", row["definition_id"], defs)
		if !slices.Contains(stringList(defs[row["definition_id"].(string)]["registration_ids"]), id) {
			c.t.Errorf("the definition of %s does not list it", id)
		}
		if p, ok := row["placement"].(map[string]any); ok && p["group"] != nil {
			c.known("a placement", p["group"].(map[string]any)["object_id"], objects)
		}
	}
	for id, row := range objects {
		entries(id, row)
		for _, h := range tableRows(row, "handed_to") {
			c.known("an object", h["object_id"], objects)
		}
	}
	for id, row := range defs {
		listed := stringList(row["registration_ids"])
		for _, r := range listed {
			c.known(id, r, rows)
		}
		if c.doc["registrations_omitted"] == 0.0 && len(rows) > 0 && slices.ContainsFunc(append(tableRows(c.doc, "packets"), tableRows(c.doc, "cards")...),
			func(p map[string]any) bool { return p["registered_in"] == id }) && len(listed) != int(row["registrations_total"].(float64)) {
			c.t.Errorf("%s lists %d of %v lines", id, len(listed), row["registrations_total"])
		}
		if len(stringList(row["work_ids"]))+int(row["records_omitted"].(float64)) != int(row["records_total"].(float64)) || sumOf(row["outcomes"]) != int(row["records_total"].(float64)) {
			c.t.Errorf("%s: its records do not add up: %v", id, row)
		}
	}
	for _, table := range []string{"packets", "cards"} {
		for _, row := range tableRows(c.doc, table) {
			v, ok := row["registered_in"]
			if !ok {
				c.t.Errorf("%s: no registered_in", table)
			}
			c.known(table, v, defs)
		}
	}
	for id, e := range c.entries {
		for _, r := range stringList(e["registration_ids"]) {
			c.known("entry "+id, r, rows)
			if !slices.Contains(stringList(rows[r]["entry_ids"]), id) {
				c.t.Errorf("entry %s and the line %s do not name each other", id, r)
			}
		}
	}
}

// TestPacketV2Registrations is 07.8 for an entry: the lines that name a function for it, with
// their placement, object and definition, and no other. The application's audit line shares
// the object only, so it is counted there and not listed.
func TestPacketV2Registrations(t *testing.T) {
	t.Parallel()
	report := registrationReport(t, "express")
	dir := writeScanPair(t, scanJSON(t, report), nil)
	orders := entryNamed(t, report, "GET /orders")
	doc := askPacketV2(t, dir, "entry_ids", orders)
	entry := rowsBy(doc, "entries", "id")[orders]
	rows, names := rowsBy(doc, "registrations", "id"), map[string]string{}
	for _, id := range stringList(entry["registration_ids"]) {
		row := rows[id]
		names[row["name"].(string)] = row["placement"].(map[string]any)["runs"].(string) + " " + row["placement"].(map[string]any)["source"].(string)
	}
	if len(names) != 2 || names["requireLogin"] != "before_the_handler reader" || names["rateLimit"] != "before_the_handler reader" {
		t.Errorf("the lines of GET /orders are %v", names)
	}
	for _, row := range rows {
		if row["name"] == "audit" {
			t.Error("a line that shares only the object is listed for the entry")
		}
	}
	if o := tableRows(doc, "objects"); len(o) != 1 || o[0]["functions_total"] != 3.0 || !slices.Contains(stringList(o[0]["entry_ids"]), orders) || o[0]["path"] != "server.js" {
		t.Errorf("the objects are %v", o)
	}
	if doc["registrations_omitted"] != 0.0 || doc["context_complete"] != true {
		t.Errorf("omitted %v, complete %v", doc["registrations_omitted"], doc["context_complete"])
	}
	// The conditions before a weak line that the scan recorded stand in the evidence of the item.
	blocks := registrationReport(t, "blocks")
	doc = askPacketV2(t, writeScanPair(t, scanJSON(t, blocks), nil), "entry_ids", entryNamed(t, blocks, "function (no name) (node/server.js:21)"))
	found := false
	for _, p := range tableRows(doc, "packets") {
		for _, e := range tableRows(p, "evidence") {
			found = found || e["kind"] == "branch_false_precondition" && p["registered_in"] != nil
		}
	}
	if !found {
		t.Error("no item in a registered function names a condition")
	}
}

// registrationCorpusCase is a case of view.json that is a capture as saved.
type registrationCorpusCase struct {
	Capture     string            `json:"capture"`
	Edits       []json.RawMessage `json:"edits"`
	Definitions []struct {
		Row struct {
			ID       string         `json:"id"`
			Path     string         `json:"path"`
			Start    float64        `json:"start_line"`
			End      float64        `json:"end_line"`
			Own      float64        `json:"entries_own_lines"`
			OnObject float64        `json:"entries_on_object"`
			Outcomes map[string]any `json:"outcomes"`
			RowIDs   []string       `json:"registration_ids"`
		} `json:"row"`
		Records   []string `json:"records"`
		Registers bool     `json:"registers"`
	} `json:"definitions"`
	In      map[string]string `json:"registered_in"`
	Objects []struct {
		ID                 string
		Entries, Functions float64
	} `json:"objects"`
}

// TestPacketV2RegistrationsOfCaptures is 07.5 and 07.8 on every capture, with the entries of
// the report also in another order: the numbers are those of the corpus, to which the page is
// held too (scan/internal/report), each row carries its saved values unchanged, and the work
// IDs of a definition are ones that the work_ids selector takes.
func TestPacketV2RegistrationsOfCaptures(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(registrationFile("view.json"))
	if err != nil {
		t.Fatal(err)
	}
	var corpus struct {
		Cases []registrationCorpusCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatal(err)
	}
	seen, kinds := 0, map[string]int{}
	for _, c := range corpus.Cases {
		if len(c.Edits) > 0 {
			continue
		}
		seen++
		for seed := range uint64(2) {
			report := registrationReport(t, c.Capture)
			if entries := report["entries"].([]any); seed > 0 {
				rand.New(rand.NewPCG(seed, seed)).Shuffle(len(entries), func(i, j int) { entries[i], entries[j] = entries[j], entries[i] })
			}
			checkRegistrationCapture(t, c, report, kinds)
		}
	}
	if seen != 11 || kinds["registered"] == 0 || kinds["shared_function"] == 0 || kinds["card of another function"] == 0 {
		t.Errorf("%d captures with the place kinds %v", seen, kinds)
	}
}

func checkRegistrationCapture(t *testing.T, c registrationCorpusCase, report map[string]any, kinds map[string]int) {
	t.Helper()
	dir := writeScanPair(t, scanJSON(t, report), nil)
	work := intakeWorkIDs(t, dir)
	byWork := askPacketV2(t, dir, "work_ids", sortedValues(work)...)
	var ids []string
	names := map[string]string{}
	for _, e := range tableRows(report, "entries") {
		ids = append(ids, e["id"].(string))
		at := e["location"].(map[string]any)["span"].(map[string]any)
		names[e["id"].(string)] = fmt.Sprint(e["kind"], e["name"], at["file"], at["start_line"])
	}
	slices.Sort(ids)
	registers := map[string]bool{}
	for _, d := range c.Definitions {
		registers[d.Row.ID] = d.Registers
	}
	for _, p := range tableRows(byWork, "packets") {
		if textOf(p["registered_in"]) != c.In[p["use_id"].(string)] {
			t.Errorf("%s: the item %v stands in %v, the corpus says %q", c.Capture, p["use_id"], p["registered_in"], c.In[p["use_id"].(string)])
		}
	}
	// A selected entry has the list of its lines, an entry that is only context has none.
	selected := map[string]bool{}
	for _, p := range tableRows(byWork, "packets") {
		selected[p["entry_id"].(string)] = true
	}
	for _, e := range tableRows(byWork, "entries") {
		if (e["registration_ids"] != nil) != selected[e["id"].(string)] {
			t.Errorf("%s: the entry %v, selected %v, has registration_ids %v", c.Capture, e["id"], selected[e["id"].(string)], e["registration_ids"])
		}
	}
	// A card stands in the definitions of its problems, of which it names the first, and is
	// called registered when one of them is, as on the page. Its function can hold them.
	onCard, inside := map[string]bool{}, map[string]map[string]bool{}
	for _, p := range tableRows(byWork, "packets") {
		card, def := textOf(p["home"].(map[string]any)["card_id"]), textOf(p["registered_in"])
		if card == "" || def == "" {
			continue
		}
		if inside[card] == nil {
			inside[card] = map[string]bool{}
		}
		inside[card][def] = true
		onCard[card] = onCard[card] || registers[def]
	}
	for _, card := range tableRows(byWork, "cards") {
		want := ""
		for _, d := range slices.Backward(c.Definitions) {
			if inside[card["id"].(string)][d.Row.ID] {
				want = d.Row.ID
			}
		}
		if textOf(card["registered_in"]) != want {
			t.Errorf("%s: the card %v stands in %v, not %q", c.Capture, card["id"], card["registered_in"], want)
		}
		if want != "" && want != card["function_id"] {
			kinds["card of another function"]++
		}
	}
	for _, row := range tableRows(byWork, "repair_order") {
		if row["kind"] != "card" {
			continue
		}
		want := "shared_function"
		if onCard[row["id"].(string)] {
			want = "registered"
		}
		if kinds[want]++; row["place_kind"] != want {
			t.Errorf("%s: the card %v is %v, on the page %s", c.Capture, row["id"], row["place_kind"], want)
		}
	}
	saved := map[string]map[string]any{}
	for _, g := range tableRows(report["shared_code"].(map[string]any), "registrations") {
		saved[fmt.Sprint(g["site_kind"], g["site"], g["definition"], g["result_handed"], g["object_id"])] = g
	}
	for _, doc := range []map[string]any{byWork, askPacketV2(t, dir, "entry_ids", ids...)} {
		defs, objects := rowsBy(doc, "registration_context", "id"), rowsBy(doc, "objects", "id")
		for _, row := range tableRows(doc, "registrations") {
			file, _, _ := strings.Cut(row["site"].(string), ":")
			g := saved[fmt.Sprint(row["site_kind"], row["site"], strings.TrimPrefix(row["definition"].(string), file+":"), row["result_handed"], row["object_id"])]
			for _, key := range []string{"name", "object_tie", "placement", "limits", "lines_left_out"} {
				if want, got := scanJSON(t, g[key]), scanJSON(t, row[key]); g == nil || string(want) != string(got) {
					t.Errorf("%s: %v has the %s %s, saved %s", c.Capture, row["site"], key, got, want)
				}
			}
		}
		for _, d := range c.Definitions {
			row := defs[d.Row.ID]
			if row == nil {
				continue
			}
			want := []string{}
			for _, f := range tableRows(report, "findings") {
				if slices.Contains(d.Records, f["use_id"].(string)) {
					want = append(want, work[f["id"].(string)])
				}
			}
			slices.Sort(want)
			if row["entries_own_lines"] != d.Row.Own || row["entries_on_object"] != d.Row.OnObject || row["registrations_total"] != float64(len(d.Row.RowIDs)) ||
				string(scanJSON(t, row["outcomes"])) != string(scanJSON(t, d.Row.Outcomes)) || !slices.Equal(stringList(row["work_ids"]), want) {
				t.Errorf("%s: the packet says %v, the corpus %+v", c.Capture, row, d)
			}
			if doc["context_complete"] == true && len(want) > 0 {
				if picked := rowsBy(askPacketV2(t, dir, "work_ids", stringList(row["work_ids"])...), "packets", "work_id"); len(picked) != len(want) {
					t.Errorf("%s: the selector takes %d of the %d work IDs of %s", c.Capture, len(picked), len(want), d.Row.ID)
				}
			}
		}
		for _, o := range c.Objects {
			row := objects[o.ID]
			if row == nil {
				continue
			}
			lines := map[string]bool{}
			for _, id := range stringList(row["entry_ids"]) {
				lines[names[id]] = true
			}
			if float64(len(lines)) != o.Entries || row["functions_total"] != o.Functions {
				t.Errorf("%s: the object %v has %d entries by name and line, the page %+v", c.Capture, row, len(lines), o)
			}
		}
	}
}

// TestPacketV2RegistrationItems is 07.8 for an item: its card is called registered only when
// a line does more than name the function, which could be a base class, and an entry that is
// only context does not say that no line names it.
func TestPacketV2RegistrationItems(t *testing.T) {
	t.Parallel()
	report := registrationReport(t, "blocks")
	find := func(report map[string]any) (doc, card map[string]any) {
		dir := writeScanPair(t, scanJSON(t, report), nil)
		for _, work := range sortedValues(intakeWorkIDs(t, dir)) {
			doc := askPacketV2(t, dir, "work_ids", work)
			for _, c := range tableRows(doc, "cards") {
				if c["registered_in"] != nil && c["entries_total"].(float64) > 1 && len(tableRows(doc, "entries")) > 1 {
					return doc, c
				}
			}
		}
		t.Fatal("no card of a registered function with two entries")
		return nil, nil
	}
	kind := func(doc, card map[string]any) any {
		return rowsBy(doc, "repair_order", "id")[card["id"].(string)]["place_kind"]
	}
	doc, card := find(report)
	entry := tableRows(doc, "packets")[0]["entry_id"]
	for _, e := range tableRows(doc, "entries") {
		if (e["registration_ids"] != nil) != (e["id"] == entry) {
			t.Errorf("the entry %v has registration_ids %v beside the selected %v", e["id"], e["registration_ids"], entry)
		}
	}
	if kind(doc, card) != "registered" {
		t.Errorf("the card is %v", kind(doc, card))
	}
	shared := report["shared_code"].(map[string]any)
	for _, g := range tableRows(shared, "registrations") {
		g["object_id"], g["object_tie"], g["placement"], g["site_kind"] = nil, "none", nil, "value"
	}
	shared["objects"] = []any{}
	if doc, card = find(report); kind(doc, card) != "shared_function" {
		t.Errorf("a function that lines only name is %v", kind(doc, card))
	}
}

// TestPacketV2RegistrationCard is the function follow, which no line registers around two
// callbacks that a line does: its card names the first, both are listed with their lines, and
// it is registered also when only the second is more than named.
func TestPacketV2RegistrationCard(t *testing.T) {
	t.Parallel()
	report := registrationReport(t, "routes")
	entry := entryNamed(t, report, "GET /follow")
	check := func(what string) {
		dir := writeScanPair(t, scanJSON(t, report), nil)
		doc := askPacketV2(t, dir, "entry_ids", entry)
		cards, defs := tableRows(doc, "cards"), tableRows(doc, "registration_context")
		if len(cards) != 1 || len(defs) != 2 {
			t.Fatalf("%s: %d cards, %d functions", what, len(cards), len(defs))
		}
		if defs[0]["start_line"].(float64) > defs[1]["start_line"].(float64) || cards[0]["registered_in"] != defs[0]["id"] || cards[0]["function_id"] == defs[0]["id"] {
			t.Errorf("%s: the card %v stands in %v of %v", what, cards[0]["function_id"], cards[0]["registered_in"], defs)
		}
		if kind := rowsBy(doc, "repair_order", "id")[cards[0]["id"].(string)]["place_kind"]; kind != "registered" {
			t.Errorf("%s: the card is %v", what, kind)
		}
		for _, p := range tableRows(doc, "packets") {
			if n := len(tableRows(askPacketV2(t, dir, "work_ids", p["work_id"].(string)), "registration_context")); n != 2 {
				t.Errorf("%s: the packet of one item lists %d functions of its card", what, n)
			}
		}
	}
	check("two callbacks")
	first := tableRows(report["shared_code"].(map[string]any), "registrations")
	n := slices.IndexFunc(first, func(g map[string]any) bool { return g["name"] == nil })
	first[n]["object_id"], first[n]["object_tie"], first[n]["placement"], first[n]["site_kind"] = nil, "none", nil, "value"
	check("the first only named")
}

// TestPacketV2RegistrationObjects lists the objects that an entry's object is handed to, and
// those that these are handed to.
func TestPacketV2RegistrationObjects(t *testing.T) {
	t.Parallel()
	report := registrationReport(t, "inline")
	objects := tableRows(report["shared_code"].(map[string]any), "objects")
	const line = "node/server.js:12-12@0-9"
	hand := func(to map[string]any) []any { return []any{map[string]any{"object_id": to["id"], "line": line}} }
	objects[0]["handed_to"], objects[1]["handed_to"], objects[2]["handed_to"] = hand(objects[1]), hand(objects[2]), hand(objects[0])
	doc := askPacketV2(t, writeScanPair(t, scanJSON(t, report), nil), "entry_ids", stringList(objects[0]["entry_ids"])[0])
	rows := rowsBy(doc, "objects", "id")
	for _, o := range objects[:3] {
		if rows[o["id"].(string)] == nil {
			t.Errorf("the object %v is not listed", o["id"])
		}
	}
	if len(rows) != 3 {
		t.Errorf("%d objects, not 3", len(rows))
	}
}

// TestPacketV2RegistrationObjectKept lists the object that a placement names for its group
// beside the line's own, with the numbers that the report saved for it.
func TestPacketV2RegistrationObjectKept(t *testing.T) {
	t.Parallel()
	report := registrationReport(t, "inline")
	shared := report["shared_code"].(map[string]any)
	row, other := tableRows(shared, "registrations")[1], tableRows(shared, "objects")[3]
	if row["object_id"] == other["id"] {
		t.Fatal("the line stands on the other object")
	}
	row["placement"] = map[string]any{"source": "model", "runs": "before_the_handler", "reach": "group", "order": nil,
		"group": map[string]any{"by": "named_object", "object_id": other["id"], "path": nil, "kind": "http"}}
	want := map[string]any{"entries_left_out": 3.0, "entries_outside_selection": 4.0, "unresolved_values": 5.0}
	for key, n := range want {
		other[key] = n
	}
	doc := askPacketV2(t, writeScanPair(t, scanJSON(t, report), nil), "entry_ids", stringList(row["entry_ids"])[0])
	got := rowsBy(doc, "objects", "id")[other["id"].(string)]
	for key, n := range want {
		if got[key] != n {
			t.Errorf("the object of the group has %s %v, saved %v", key, got[key], n)
		}
	}
}

// TestPacketV2RegistrationRowKept is the condition on the context rows, which hold no limits:
// each line carries its own limits, lines_left_out and placement as saved.
func TestPacketV2RegistrationRowKept(t *testing.T) {
	t.Parallel()
	report := registrationReport(t, "express")
	orders := entryNamed(t, report, "GET /orders")
	placement := map[string]any{"source": "model", "runs": "cannot_tell", "reach": "cannot_tell", "group": nil, "order": nil}
	for _, g := range tableRows(report["shared_code"].(map[string]any), "registrations") {
		if g["name"] == "requireLogin" {
			g["limits"], g["lines_left_out"], g["placement"] = []any{"conditional", "lines_left_out", "object_unresolved"}, 3, placement
		}
	}
	for _, row := range tableRows(askPacketV2(t, writeScanPair(t, scanJSON(t, report), nil), "entry_ids", orders), "registrations") {
		if row["name"] != "requireLogin" {
			continue
		}
		if !slices.Equal(stringList(row["limits"]), []string{"conditional", "lines_left_out", "object_unresolved"}) || row["lines_left_out"] != 3.0 ||
			string(scanJSON(t, row["placement"])) != string(scanJSON(t, placement)) {
			t.Errorf("the row does not hold what the report saved: %v", row)
		}
		return
	}
	t.Error("no row of requireLogin")
}

// TestPacketV2RegistrationLimits holds the numbers of what a packet leaves out: entries past
// 128 on an object, where the selected one is always listed, and past 4096 in all lines and
// objects, which leave the context complete, and lines past 1024, which do not.
func TestPacketV2RegistrationLimits(t *testing.T) {
	t.Parallel()
	report := registrationReport(t, "express")
	shared := report["shared_code"].(map[string]any)
	orders := entryNamed(t, report, "GET /orders")
	var object map[string]any
	for _, o := range tableRows(shared, "objects") {
		if slices.Contains(stringList(o["entry_ids"]), orders) {
			object = o
		}
	}
	entries := report["entries"].([]any)
	var like map[string]any
	for _, e := range tableRows(report, "entries") {
		if e["id"] == orders {
			like = e
		}
	}
	on := stringList(object["entry_ids"])
	last := ""
	for n := range 200 {
		copied := decodeSaved(t, scanJSON(t, like))
		last = "entry:v1:f" + fmt.Sprintf("%063x", n)
		copied["id"], copied["name"] = last, fmt.Sprintf("GET /orders/%d", n)
		copied["http"].(map[string]any)["path"] = fmt.Sprintf("/orders/%d", n)
		entries, on = append(entries, copied), append(on, last)
	}
	slices.Sort(on)
	report["entries"], object["entry_ids"] = entries, on
	doc := askPacketV2(t, writeScanPair(t, scanJSON(t, report), nil), "entry_ids", last)
	row := rowsBy(doc, "objects", "id")[object["id"].(string)]
	if listed := stringList(row["entry_ids"]); len(listed) != 129 || !slices.Contains(listed, last) || row["entries_total"] != float64(len(on)) || doc["context_complete"] != true {
		t.Errorf("%d entries listed of %v, omitted %v, complete %v", len(listed), row["entries_total"], row["entries_omitted"], doc["context_complete"])
	}

	// wide are n further lines that name a function for the given entries.
	wide := func(shared map[string]any, n int, entries ...string) {
		rows := shared["registrations"].([]any)
		for n := range n {
			at := 100 + n
			rows = append(rows, map[string]any{"site_kind": "value", "site": fmt.Sprintf("wide.js:%d-%d@%d-%d", at, at, at*10, at*10+5), "name": "wide", "result_handed": false,
				"definition": fmt.Sprintf("%d-%d@%d-%d", 1+n/64, 1+n/64, n/64*10, n/64*10+9), "object_id": nil, "object_tie": "none", "entry_ids": entries, "placement": nil, "limits": []any{}, "lines_left_out": 0})
		}
		shared["registrations"] = rows
		shared["file_digests"] = append(shared["file_digests"].([]any), map[string]any{"file": "wide.js", "sha256": strings.Repeat("a", 64)})
	}
	wide(shared, 40, on...)
	doc = askPacketV2(t, writeScanPair(t, scanJSON(t, report), nil), "entry_ids", last)
	others := 0
	for _, table := range []string{"registrations", "objects"} {
		for _, row := range tableRows(doc, table) {
			for _, id := range stringList(row["entry_ids"]) {
				if id != last {
					others++
				}
			}
		}
	}
	if others != 4096 || doc["context_complete"] != true {
		t.Errorf("%d further entries, complete %v", others, doc["context_complete"])
	}

	report = registrationReport(t, "express")
	wide(report["shared_code"].(map[string]any), 1100, orders)
	doc = askPacketV2(t, writeScanPair(t, scanJSON(t, report), nil), "entry_ids", orders)
	if got := len(tableRows(doc, "registrations")); got != 1024 || doc["registrations_omitted"] != 78.0 || doc["context_complete"] != false {
		t.Errorf("%d lines, omitted %v, complete %v", got, doc["registrations_omitted"], doc["context_complete"])
	}
}

// TestPacketV2RegistrationNotices is 07.11: a report without registered functions keeps the
// sentence that middleware is not listed, in both versions; with them, v1 says nothing of it
// and v2 speaks also when it holds no line.
func TestPacketV2RegistrationNotices(t *testing.T) {
	t.Parallel()
	report := registrationReport(t, "js")
	dir := writeScanPair(t, scanJSON(t, report), nil)
	bare := registrationReport(t, "js")
	shared := bare["shared_code"].(map[string]any)
	shared["registrations"], shared["objects"], shared["file_digests"], shared["untied_left_out"], shared["untied_without_object"] = []any{}, []any{}, []any{}, 0, 0
	without := writeScanPair(t, scanJSON(t, bare), nil)
	silent := entryNamed(t, registrationReport(t, "handed"), "GET /c")
	for _, tc := range []struct {
		name, dir, entry string
		listed           bool
		last             []string
	}{
		{"no registered function", without, entryNamed(t, bare, "function pay (handlers.ts:9)"), true, nil},
		{"rows", dir, entryNamed(t, report, "function pay (handlers.ts:9)"), false, registrationRowNotes},
		{"no row", writeScanPair(t, scanJSON(t, withoutRowsOf(t, "handed", silent)), nil), silent, false, []string{registrationNoRowNote}},
	} {
		v1 := notesOf(runScanPacket(t, packetRequest(intakeRequest(tc.dir), "entry_ids", tc.entry), 0))
		doc := askPacketV2(t, tc.dir, "entry_ids", tc.entry)
		if slices.Contains(v1, sharedMiddlewareNote) != tc.listed || !slices.Equal(notesOf(doc), append(slices.Clone(v1), tc.last...)) {
			t.Errorf("%s: v1 says %q, v2 %q", tc.name, v1, notesOf(doc))
		}
		for _, table := range registrationTables {
			if (doc[table] == nil) != tc.listed {
				t.Errorf("%s: %s is %v", tc.name, table, doc[table])
			}
		}
	}
}

// withoutRowsOf is a capture whose lines do not name one entry, nor register a function
// around its records.
func withoutRowsOf(t *testing.T, capture, entry string) map[string]any {
	t.Helper()
	report := registrationReport(t, capture)
	shared := report["shared_code"].(map[string]any)
	for _, g := range tableRows(shared, "registrations") {
		g["entry_ids"] = slices.DeleteFunc(g["entry_ids"].([]any), func(id any) bool { return id == entry })
	}
	return report
}
