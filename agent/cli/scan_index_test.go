package cli_test

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const indexSchemaID = "zazzles.agent.scan-index/v1"

func indexRequestOf(capture map[string]any, kinds ...string) map[string]any {
	return map[string]any{"schema": indexSchemaID, "capture": capture, "kinds": kinds, "cursor": nil}
}

// runScanIndex asks for one page of the index and checks it against the
// schema.
func runScanIndex(t *testing.T, request map[string]any, want int) map[string]any {
	t.Helper()
	code, stdout, stderr := runAgentRequest(t, []string{"scan-index"}, request)
	if code != want || stderr != "" {
		t.Fatalf("scan-index exit %d, want %d, stderr %q", code, want, stderr)
	}
	doc := decodeSaved(t, stdout)
	const name = "zazzles.agent.scan-index.v1.schema.json"
	if schemas := agentSchemas(t); !schemas.valid(name, schemas.file(name), doc) || !schemas.valid(name, schemas.file(name), decodeSaved(t, scanJSON(t, request))) {
		t.Fatalf("the index does not fit its schema: %.3000s", stdout)
	}
	return doc
}

// cardPin is what the scanner's report page shows for one capture: its
// settings groups and its cards in page order, and the entries with
// problems of their own, each with its repair rank.
type cardPin struct {
	Settings []cardPinRow `json:"settings"`
	Cards    []cardPinRow `json:"cards"`
	Routes   []cardPinRow `json:"routes"`
}

type cardPinRow struct {
	Key           string         `json:"key"`
	ID            string         `json:"id"`
	Rank          int            `json:"rank"`
	Worst         string         `json:"worst"`
	Impact        *int           `json:"impact_entries"`
	Vulnerable    int            `json:"vulnerable"`
	Exposed       int            `json:"exposed"`
	PoorPractice  int            `json:"poor_practice"`
	Review        int            `json:"review"`
	Protected     int            `json:"protected"`
	NotApplicable int            `json:"not_applicable"`
	EntriesTotal  int            `json:"entries_total"`
	EntriesActive int            `json:"entries_active"`
	Kinds         map[string]int `json:"kinds"`
	UseIDs        []string       `json:"use_ids"`
	Problems      []string       `json:"problems"`
}

// TestScanIndexMatchesPage is 05.16 with 350.27: the index lists the
// settings groups, cards and routes of the report page with the page's
// repair rank, worst outcome, impact, counts and problem keys, and a packet
// shows the same problems on each card. The old request of two kinds gives
// the same lines with the same ranks, which then skip the routes.
func TestScanIndexMatchesPage(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "scan", "cli", "testdata")
	for _, tc := range []struct{ name, findings, pin string }{
		{"cards", "shared-code-capture/" + cardRuleFolder + "/cards/findings.json", "shared-code-capture/" + cardRuleFolder + "/cards/page-pin.json"},
		{"settings", "setting-scope/capture-php.json", "setting-scope/page-pin-php.json"},
		{"settings without a range", "setting-scope/capture-php-rangeless.json", "setting-scope/page-pin-php-rangeless.json"},
		{"settings to repair", "setting-scope/capture-php-repair.json", "setting-scope/page-pin-php-repair.json"},
		{"data exposure", "data-exposure/judged/findings.json", "data-exposure/judged/page-pin.json"},
		{"one card per function", "registrations/capture/functions/findings.json", "registrations/capture/functions/page-pin.json"},
		{"one card per function without a name", "registrations/capture/inline/findings.json", "registrations/capture/inline/page-pin.json"},
		{"one card per function with its callbacks", "registrations/capture/blocks/findings.json", "registrations/capture/blocks/page-pin.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			findings, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(tc.findings)))
			if err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(tc.pin)))
			if err != nil {
				t.Fatal(err)
			}
			var pin cardPin
			if err := json.Unmarshal(raw, &pin); err != nil {
				t.Fatal(err)
			}
			dir := writeScanPair(t, findings, nil)
			doc := runScanIndex(t, indexRequestOf(intakeRequest(dir), "card", "route", "setting"), 0)
			lines := tableRows(doc, "lines")
			if len(lines) != len(pin.Settings)+len(pin.Cards)+len(pin.Routes) || doc["lines_total"] != float64(len(lines)) || doc["next_cursor"] != nil {
				t.Fatalf("%d lines for %d settings groups, %d cards and %d routes", len(lines), len(pin.Settings), len(pin.Cards), len(pin.Routes))
			}
			byRank := map[int]map[string]any{}
			for n, line := range lines {
				if line["repair_rank"] != float64(n+1) {
					t.Errorf("line %d has the rank %v", n, line["repair_rank"])
				}
				byRank[n+1] = line
			}
			two := tableRows(runScanIndex(t, indexRequestOf(intakeRequest(dir), "card", "setting"), 0), "lines")
			if len(two) != len(pin.Settings)+len(pin.Cards) {
				t.Errorf("two kinds give %d lines", len(two))
			}
			for _, line := range two {
				if full := byRank[int(line["repair_rank"].(float64))]; full == nil || full["id"] != line["id"] {
					t.Errorf("two kinds give %v the rank %v, three kinds %v", line["id"], line["repair_rank"], full["id"])
				}
			}
			work := intakeWorkIDs(t, dir)
			for n, row := range slices.Concat(pin.Settings, pin.Cards, pin.Routes) {
				line := byRank[row.Rank]
				id, kind := row.Key, "setting"
				if n >= len(pin.Settings)+len(pin.Cards) {
					id, kind = row.ID, "route"
				} else if n >= len(pin.Settings) {
					id, kind = row.ID, "card"
				}
				if line == nil || line["id"] != id || line["kind"] != kind || line["worst"] != row.Worst || !sameImpact(line["impact_entries"], row.Impact) {
					t.Errorf("rank %d is %v %v (worst %v, impact %v); the page has %s %s %s %v", row.Rank, line["kind"], line["id"], line["worst"], line["impact_entries"], kind, id, row.Worst, row.Impact)
					continue
				}
				if kind == "route" {
					continue
				}
				for key, want := range map[string]int{"vulnerable": row.Vulnerable, "exposed": row.Exposed, "poor_practice": row.PoorPractice,
					"review": row.Review, "protected": row.Protected, "not_applicable": row.NotApplicable} {
					if line[key] != float64(want) {
						t.Errorf("%s: %v problems %s; the page has %d", id, line[key], key, want)
					}
				}
				if kind == "setting" {
					var want []string
					for _, use := range row.UseIDs {
						want = append(want, work["finding:"+use])
					}
					slices.Sort(want)
					if !slices.Equal(stringList(line["work_ids"]), want) {
						t.Errorf("%s lists other records than the page", id)
					}
					continue
				}
				// The pin lists the keys of a card sorted, a line in display order.
				var keys []string
				for _, v := range line["problems"].([]any) {
					keys = append(keys, v.(map[string]any)["key"].(string))
				}
				slices.Sort(keys)
				if line["entries_total"] != float64(row.EntriesTotal) || line["entries_active"] != float64(row.EntriesActive) || !slices.Equal(keys, row.Problems) {
					t.Errorf("%s: %v of %v entries and problems %v; the page has %+v", id, line["entries_active"], line["entries_total"], keys, row)
				}
				if line["kinds"] != nil && !maps.Equal(outcomesOf(line["kinds"]), row.Kinds) {
					t.Errorf("%s: entry kinds %v, the page has %v", id, line["kinds"], row.Kinds)
				}
				card := rowsBy(askPacketV2(t, dir, "card_ids", id), "cards", "id")[id]
				keys = nil
				for _, v := range card["problems"].([]any) {
					keys = append(keys, v.(map[string]any)["key"].(string))
				}
				slices.Sort(keys)
				if !slices.Equal(keys, row.Problems) {
					t.Errorf("%s: a packet shows the problems %v, the page %v", id, keys, row.Problems)
				}
			}
		})
	}
}

// sameImpact compares impact_entries of a response with a pin.
func sameImpact(got any, want *int) bool {
	if want == nil {
		return got == nil
	}
	return got == float64(*want)
}

// TestScanIndexPages is 05.14: 600 cards in three pages by rank over the
// whole report, a setting line before every card, and the work ID of one
// problem selects one item with its card as context.
func TestScanIndexPages(t *testing.T) {
	skipUnderRace(t)
	t.Parallel()
	first := make([]builtRecord, 600)
	second := make([]builtRecord, 600)
	for n := range first {
		first[n], second[n] = builtRecord{line: 10 + n, like: likeReview}, builtRecord{line: 10 + n, like: likeReview}
	}
	first[300].like, second[301].like = likeConfirmed, likePoor
	report := buildReport(t, nil, [][]builtRecord{first, second})
	dir := writeScanPair(t, scanJSON(t, report), nil)
	request := indexRequestOf(intakeRequest(dir), "card", "setting")
	var pages []int
	var lines []map[string]any
	cursor := ""
	for {
		doc := runScanIndex(t, request, 0)
		pages, lines = append(pages, len(tableRows(doc, "lines"))), append(lines, tableRows(doc, "lines")...)
		if doc["lines_total"] != 600.0 || doc["packets"] != nil {
			t.Errorf("a page says %v lines in all", doc["lines_total"])
		}
		if doc["next_cursor"] == nil {
			break
		}
		cursor = doc["next_cursor"].(string)
		request["cursor"] = cursor
	}
	if !slices.Equal(pages, []int{256, 256, 88}) {
		t.Errorf("pages have %v lines", pages)
	}
	seen := map[string]bool{}
	for n, line := range lines {
		seen[line["id"].(string)] = true
		if line["repair_rank"] != float64(n+1) || line["entries_total"] == nil {
			t.Errorf("line %d has the rank %v and %v entries", n, line["repair_rank"], line["entries_total"])
		}
	}
	if len(seen) != 600 {
		t.Errorf("%d different cards", len(seen))
	}
	if top := lines[0]; top["worst"] != "vulnerable" || top["vulnerable"] != 1.0 || top["poor_practice"] != 0.0 || top["start_line"] != 310.0 || !slices.Equal(stringList(top["types"]), []string{"sql-injection"}) {
		t.Errorf("the first line is %v", top)
	}
	if next := lines[1]; next["worst"] != "poor_practice" || next["poor_practice"] != 1.0 || next["vulnerable"] != 0.0 {
		t.Errorf("the second line is %v", next)
	}
	problem := lines[0]["problems"].([]any)[0].(map[string]any)
	doc := askPacketV2(t, dir, "work_ids", problem["work_id"].(string))
	if len(tableRows(doc, "packets")) != 1 || len(tableRows(doc, "cards")) != 1 || tableRows(doc, "cards")[0]["id"] != lines[0]["id"] || len(tableRows(doc, "members")) != 2 {
		t.Errorf("the work ID of a problem gives %d items, %d cards and %d members", len(tableRows(doc, "packets")), len(tableRows(doc, "cards")), len(tableRows(doc, "members")))
	}

	other := writeScanPair(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/cards"), nil)
	with := func(request map[string]any, key string, v any) map[string]any {
		request[key] = v
		return request
	}
	for _, tc := range []struct {
		name    string
		request map[string]any
		message string
	}{
		{"cursor of another report", with(indexRequestOf(intakeRequest(other), "card", "setting"), "cursor", cursor), "invalid_schema: cursor belongs to another report or selection"},
		{"cursor of other kinds", with(indexRequestOf(intakeRequest(dir), "card"), "cursor", cursor), "invalid_schema: cursor belongs to another report or selection"},
		{"no kinds", indexRequestOf(intakeRequest(dir), []string{}...), "invalid_schema: kinds: give sorted and distinct kinds"},
		{"unsorted kinds", indexRequestOf(intakeRequest(dir), "setting", "card"), "invalid_schema: kinds: give sorted and distinct kinds"},
		{"unknown kind", indexRequestOf(intakeRequest(dir), "card", "widget"), "invalid_schema: kinds: unknown kind at index 1"},
		{"four kinds", indexRequestOf(intakeRequest(dir), "card", "route", "setting", "widget"), "invalid_schema"},
		{"another schema", with(indexRequestOf(intakeRequest(dir), "card"), "schema", "zazzles.agent.scan-index/v2"), "invalid_schema: invalid index request"},
	} {
		if code, stdout, stderr := runAgentRequest(t, []string{"scan-index"}, tc.request); code != 1 || len(stdout) != 0 || !strings.Contains(stderr, tc.message) {
			t.Errorf("%s: exit %d, %d bytes, stderr %q", tc.name, code, len(stdout), stderr)
		}
	}
	for _, tc := range otherVersionCases(t) {
		dir := writeScanPair(t, tc.findings, tc.manifest)
		if code, stdout, stderr := runAgentRequest(t, []string{"scan-index"}, indexRequestOf(intakeRequest(dir), "card")); code != 1 || len(stdout) != 0 || !strings.Contains(stderr, tc.message) {
			t.Errorf("%s: exit %d, %d bytes, stderr %q", tc.name, code, len(stdout), stderr)
		}
	}
}

// TestScanIndexSmallCapture is the part of 05.14 that needs no large report, so it
// also runs under the race detector: the setting line of the cards capture, cards
// alone, a report without cards and a held capture.
func TestScanIndexSmallCapture(t *testing.T) {
	t.Parallel()
	other := writeScanPair(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/cards"), nil)
	// The Review setting group of that capture ranks after the two cards to
	// repair (350.26), and its reach is not recorded.
	index := runScanIndex(t, indexRequestOf(intakeRequest(other), "card", "setting"), 0)
	setting := tableRows(index, "lines")[2]
	if setting["kind"] != "setting" || setting["repair_rank"] != 4.0 || setting["entries_total"] != nil || setting["entries_active"] != nil || setting["impact_entries"] != nil {
		t.Fatalf("the third line is %v, not a setting without a recorded reach", setting)
	}
	group := askPacketV2(t, other, "work_ids", stringList(setting["work_ids"])...)
	if row := tableRows(group, "repair_order"); len(row) != 1 || row[0]["id"] != setting["id"] || len(tableRows(group, "packets")) != len(stringList(setting["work_ids"])) {
		t.Errorf("the work IDs of a setting line give the items %v", row)
	}
	only := runScanIndex(t, indexRequestOf(intakeRequest(other), "card"), 0)
	if rows := tableRows(only, "lines"); len(rows) != 3 || rows[0]["repair_rank"] != 1.0 || rows[2]["repair_rank"] != 5.0 {
		t.Errorf("cards alone are %d lines and begin at rank %v", len(rows), rows[0]["repair_rank"])
	}

	plain := decodeSaved(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/cards"))
	delete(plain, "shared_code")
	without := writeScanPair(t, scanJSON(t, plain), nil)
	if doc := runScanIndex(t, indexRequestOf(intakeRequest(without), "card", "setting"), 0); doc["cards_recorded"] != false || len(tableRows(doc, "lines")) != 1 {
		t.Errorf("a report without cards gives cards_recorded %v and %d lines", doc["cards_recorded"], len(tableRows(doc, "lines")))
	}
	held := scanFixtureBinding(t, "before")
	held["repository_id"] = "other-repository"
	if doc := runScanIndex(t, indexRequestOf(held, "card", "setting"), 2); doc["binding"] != "held" {
		t.Errorf("a held capture answers %v", doc["binding"])
	}
}

// TestIndexRouteHomes is 350.30 for the index: every home is found from
// the intake and the paged index without preselection. 257 pages with
// problems of their own and one shared card give 258 lines in two pages, a
// Vulnerable route before the Poor practice card and Review after them;
// the route kind alone keeps the ranks of the whole report (T5, T7); a
// route of 300 records lists every one; the work IDs of the route lines
// and the card's problems are the intake, each once (T8); the second page
// alone shows that a page is missing; a cursor of other kinds is refused;
// without cards every route is still listed.
func TestIndexRouteHomes(t *testing.T) {
	skipUnderRace(t)
	t.Parallel()
	entries := make([][]builtRecord, 257)
	for n := range entries {
		entries[n] = []builtRecord{{line: 1000 + n, like: likeReview}}
	}
	entries[0] = append(entries[0], builtRecord{line: 900, like: likeConfirmed})
	entries[1] = append(entries[1], builtRecord{line: 10, like: likePoor})
	entries[2] = append(entries[2], builtRecord{line: 10, like: likePoor})
	for n := range 300 {
		entries[256] = append(entries[256], builtRecord{line: 2000 + n, like: likeReview})
	}
	report := buildReport(t, nil, entries)
	dir := writeScanPair(t, scanJSON(t, report), nil)
	pageAll := func(request map[string]any) ([]map[string]any, []int, string) {
		var lines []map[string]any
		var pages []int
		first := ""
		for {
			doc := runScanIndex(t, request, 0)
			rows := tableRows(doc, "lines")
			lines, pages = append(lines, rows...), append(pages, len(rows))
			if doc["next_cursor"] == nil {
				return lines, pages, first
			}
			if first == "" {
				first = doc["next_cursor"].(string)
			}
			request["cursor"] = doc["next_cursor"]
		}
	}
	all, pages, cursor := pageAll(indexRequestOf(intakeRequest(dir), "card", "route", "setting"))
	if !slices.Equal(pages, []int{256, 2}) || len(all) != 258 {
		t.Fatalf("pages of %v lines", pages)
	}
	rank := map[string]float64{}
	for n, line := range all {
		rank[line["id"].(string)] = line["repair_rank"].(float64)
		if line["repair_rank"] != float64(n+1) {
			t.Errorf("line %d has the rank %v", n, line["repair_rank"])
		}
	}
	if got := homeLines(all[:3]); got[0] != "1 route vulnerable 1" || got[1] != "2 card poor_practice 2" || all[2]["worst"] != "review" || all[2]["impact_entries"] != nil {
		t.Errorf("the first lines are %q", got)
	}
	routes, pages, _ := pageAll(indexRequestOf(intakeRequest(dir), "route"))
	if !slices.Equal(pages, []int{256, 1}) || routes[1]["repair_rank"] != 3.0 {
		t.Errorf("routes alone are pages of %v lines, the second of rank %v", pages, routes[1]["repair_rank"])
	}
	for _, line := range routes {
		if rank[line["id"].(string)] != line["repair_rank"] {
			t.Errorf("route %v has the rank %v alone and %v with all kinds", line["id"], line["repair_rank"], rank[line["id"].(string)])
		}
	}
	two, _, _ := pageAll(indexRequestOf(intakeRequest(dir), "card", "setting"))
	if len(two) != 1 || two[0]["repair_rank"] != 2.0 {
		t.Errorf("the two old kinds give %v", homeLines(two))
	}
	// Every work ID once: route lines list theirs, a card's packet its
	// members'.
	seen := map[string]int{}
	for _, line := range all {
		ids := stringList(line["work_ids"])
		if line["kind"] == "card" {
			for _, m := range tableRows(askPacketV2(t, dir, "card_ids", line["id"].(string)), "members") {
				ids = append(ids, m["work_id"].(string))
			}
		}
		if line["entries_total"] == 1.0 && len(ids) == 301 && !slices.IsSorted(ids) {
			t.Error("the work IDs of the long route are not in order")
		}
		for _, id := range ids {
			seen[id]++
		}
	}
	work := intakeWorkIDs(t, dir)
	if len(seen) != len(work) || slices.ContainsFunc(slices.Collect(maps.Values(seen)), func(n int) bool { return n != 1 }) {
		t.Errorf("the index lists %d work IDs, the intake %d", len(seen), len(work))
	}
	if !slices.ContainsFunc(all, func(line map[string]any) bool { return len(stringList(line["work_ids"])) == 301 }) {
		t.Error("no route lists its 301 records")
	}
	// A reader that lost the first page sees it: the second page alone
	// states the lines of the whole index and does not start at rank 1.
	second := indexRequestOf(intakeRequest(dir), "card", "route", "setting")
	second["cursor"] = cursor
	if doc := runScanIndex(t, second, 0); doc["lines_total"] != 258.0 || len(tableRows(doc, "lines")) != 2 || tableRows(doc, "lines")[0]["repair_rank"] != 257.0 {
		t.Errorf("the second page alone: %v lines in all, %d here, the first of rank %v", doc["lines_total"], len(tableRows(doc, "lines")), tableRows(doc, "lines")[0]["repair_rank"])
	}
	stale := indexRequestOf(intakeRequest(dir), "route")
	stale["cursor"] = cursor
	if code, stdout, stderr := runAgentRequest(t, []string{"scan-index"}, stale); code != 1 || len(stdout) != 0 || !strings.Contains(stderr, "invalid_schema: cursor belongs to another report or selection") {
		t.Errorf("a cursor of other kinds: exit %d, stderr %q", code, stderr)
	}
	plain := decodeSaved(t, scanJSON(t, report))
	delete(plain, "shared_code")
	without := writeScanPair(t, scanJSON(t, plain), nil)
	doc := runScanIndex(t, indexRequestOf(intakeRequest(without), "route"), 0)
	if doc["cards_recorded"] != false || doc["lines_total"] != 257.0 {
		t.Errorf("without cards: cards_recorded %v, %v route lines", doc["cards_recorded"], doc["lines_total"])
	}
}
