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
// settings groups and its cards in page order.
type cardPin struct {
	Settings []cardPinRow `json:"settings"`
	Cards    []cardPinRow `json:"cards"`
}

type cardPinRow struct {
	Key           string         `json:"key"`
	ID            string         `json:"id"`
	Findings      int            `json:"findings"`
	Review        int            `json:"review"`
	Protected     int            `json:"protected"`
	NotApplicable int            `json:"not_applicable"`
	EntriesTotal  int            `json:"entries_total"`
	EntriesActive int            `json:"entries_active"`
	Kinds         map[string]int `json:"kinds"`
	UseIDs        []string       `json:"use_ids"`
	Problems      []string       `json:"problems"`
}

// TestScanIndexMatchesPage is 05.16: the index lists the settings groups and
// cards of the report page, in page order, with the page's counts and
// problem keys, and a packet shows the same problems on each card.
func TestScanIndexMatchesPage(t *testing.T) {
	root := filepath.Join("..", "..", "scan", "cli", "testdata")
	for _, tc := range []struct{ name, findings, pin string }{
		{"cards", "shared-code-capture/" + cardRuleFolder + "/cards/findings.json", "shared-code-capture/" + cardRuleFolder + "/cards/page-pin.json"},
		{"settings", "setting-scope/capture-php.json", "setting-scope/page-pin-php.json"},
		{"settings without a range", "setting-scope/capture-php-rangeless.json", "setting-scope/page-pin-php-rangeless.json"},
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
			doc := runScanIndex(t, indexRequestOf(intakeRequest(dir), "card", "setting"), 0)
			lines := tableRows(doc, "lines")
			if len(lines) != len(pin.Settings)+len(pin.Cards) || doc["lines_total"] != float64(len(lines)) || doc["next_cursor"] != nil {
				t.Fatalf("%d lines for %d settings groups and %d cards", len(lines), len(pin.Settings), len(pin.Cards))
			}
			work := intakeWorkIDs(t, dir)
			for n, row := range slices.Concat(pin.Settings, pin.Cards) {
				line := lines[n]
				id, kind := row.Key, "setting"
				if n >= len(pin.Settings) {
					id, kind = row.ID, "card"
				}
				if line["id"] != id || line["kind"] != kind || line["repair_rank"] != float64(n+1) {
					t.Errorf("line %d is %v %v of rank %v; the page has %s %s", n, line["kind"], line["id"], line["repair_rank"], kind, id)
				}
				// The page counts the three repair outcomes together, and a
				// capture of today has no exposure.
				if count := func(keys ...string) (sum int) {
					for _, key := range keys {
						sum += int(line[key].(float64))
					}
					return
				}; count("vulnerable", "exposed", "poor_practice") != row.Findings || count("exposed") != 0 || count("review") != row.Review || count("protected") != row.Protected || count("not_applicable") != row.NotApplicable {
					t.Errorf("%s: problem counts %v differ from the page's %+v", id, line, row)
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
				var keys []string
				for _, v := range line["problems"].([]any) {
					keys = append(keys, v.(map[string]any)["key"].(string))
				}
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
				if !slices.Equal(keys, row.Problems) {
					t.Errorf("%s: a packet shows the problems %v, the page %v", id, keys, row.Problems)
				}
			}
		})
	}
}

// TestScanIndexPages is 05.14: 600 cards in three pages by rank over the
// whole report, a setting line before every card, and the work ID of one
// problem selects one item with its card as context.
func TestScanIndexPages(t *testing.T) {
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
	index := runScanIndex(t, indexRequestOf(intakeRequest(other), "card", "setting"), 0)
	setting := tableRows(index, "lines")[0]
	if setting["kind"] != "setting" || setting["entries_total"] != nil || setting["entries_active"] != nil {
		t.Fatalf("the first line is %v, not a setting without a recorded reach", setting)
	}
	group := askPacketV2(t, other, "work_ids", stringList(setting["work_ids"])...)
	if row := tableRows(group, "repair_order"); len(row) != 1 || row[0]["id"] != setting["id"] || len(tableRows(group, "packets")) != len(stringList(setting["work_ids"])) {
		t.Errorf("the work IDs of a setting line give the items %v", row)
	}
	only := runScanIndex(t, indexRequestOf(intakeRequest(other), "card"), 0)
	if rows := tableRows(only, "lines"); len(rows) != 3 || rows[0]["repair_rank"] != 2.0 {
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
		{"unknown kind", indexRequestOf(intakeRequest(dir), "card", "route"), "invalid_schema: kinds: unknown kind at index 1"},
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
