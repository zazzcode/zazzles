package cli_test

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// cardRuleFolder is the folder of the captures with the cards of this build.
const cardRuleFolder = "rule3"

// The records of the cards capture that a built report copies, by the last
// digits of their use ID: one for each saved outcome.
const (
	likeConfirmed  = "95bc0c" // judged insufficient, Confirmed vulnerability
	likePoor       = "323cee" // judged sufficient, Poor practice by a scanner rule
	likeReview     = "7266e2" // not judged, Review
	likeProtected  = "dc2128" // judged sufficient, Protected
	likeOutput     = "2e68ac" // reflected output, Poor practice by a scanner rule
	builtFile      = "lib/store.php"
	builtSHA       = "c7cf7bee3b732008ed0955e65547dbbc6f48bb75ff1bfb5d8aa4343fba8c1c2d"
	builtPageSHA   = "a821761088c7de2168f282f336c5bea80fceb131f424c62cff02cc2debe89210"
	builtLineBytes = 1000
)

// skipUnderRace skips a test that only builds and measures a large built report when
// the race detector is on. Such a test starts no goroutines, and neither does the
// code it reaches: a request for a saved Code Scan report is read, checked and
// answered on the calling goroutine. The same commands are raced on small reports by
// the tests of this package that run in parallel, so the detector only multiplies the
// cost of decoding a large report. CI runs every test that calls this again without
// -race; see tools/testselect. A test that calls it must be a top-level TestXxx function.
func skipUnderRace(t *testing.T) {
	t.Helper()
	if raceDetector {
		t.Skip("builds and measures a large report with no goroutines; CI runs it without -race")
	}
}

// builtRecord is one record of a built report: the line of its operation in
// lib/store.php, the captured record it copies, and an optional change.
type builtRecord struct {
	line   int
	like   string
	change func(use, finding map[string]any)
}

// exposed gives a built record the final status confirmed_data_exposure.
func exposed(_, finding map[string]any) { finding["status"] = "confirmed_data_exposure" }

// builtFunction is a function of lib/store.php by its first and last line.
type builtFunction struct {
	name        string
	first, last int
}

func prefixedHash(prefix string, parts ...any) string {
	raw, _ := json.Marshal(parts)
	sum := sha256.Sum256(raw)
	return prefix + hex.EncodeToString(sum[:])
}

func builtEntryID(n int) string { return fmt.Sprintf("entry:v1:%064x", n) }

func builtUseID(entry, n int) string { return fmt.Sprintf("candidate:v1:%064x", entry*10000+n) }

func (f builtFunction) span() map[string]any {
	return map[string]any{"file": builtFile, "start_line": f.first, "end_line": f.last, "start_byte": f.first * builtLineBytes, "end_byte": (f.last + 1) * builtLineBytes}
}

func (f builtFunction) id() string {
	return prefixedHash("fn:v1:", "function", builtFile, builtSHA, f.first*builtLineBytes, (f.last+1)*builtLineBytes)
}

func (f builtFunction) cardID() string { return prefixedHash("card:v1:", "card", f.id()) }

// buildReport writes a report that the Agent reads as a scanner's: one page
// for each list of records, with the shared places and cards that follow
// from them.
func buildReport(t *testing.T, functions []builtFunction, entries [][]builtRecord) map[string]any {
	t.Helper()
	capture := sharedCodeCaptureBytes(t, cardRuleFolder+"/cards")
	source := decodeSaved(t, capture)
	rows := func(name string) []any { return source[name].([]any) }
	find := func(name, key, suffix string) map[string]any {
		for _, v := range rows(name) {
			if row := v.(map[string]any); strings.HasSuffix(row[key].(string), suffix) {
				return row
			}
		}
		t.Fatalf("the cards capture has no %s with %s …%s", name, key, suffix)
		return nil
	}
	copyRow := func(row map[string]any, replace ...string) map[string]any {
		return decodeSaved(t, []byte(strings.NewReplacer(replace...).Replace(string(scanJSON(t, row)))))
	}
	out := decodeSaved(t, capture)
	tables := map[string][]any{}
	place := map[int]map[int][]map[string]any{}
	for n, records := range entries {
		page := fmt.Sprintf("p%04d.php", n)
		id := func(kind string) string { return fmt.Sprintf("%s:v1:%064x", kind, n) }
		for k, r := range records {
			use, finding := find("uses", "id", r.like), find("findings", "use_id", r.like)
			oldEntry, oldInvocation := use["entry_id"].(string), use["invocation_context_id"].(string)
			dispatch := find("dispatch_bindings", "entry_id", oldEntry)
			entry := find("entries", "id", oldEntry)
			oldPage := entry["http"].(map[string]any)["source_path"].(string)
			replace := []string{oldEntry, builtEntryID(n), oldInvocation, id("invocation"), dispatch["id"].(string), id("dispatch"),
				dispatch["registration_id"].(string), id("registration"), dispatch["callable_id"].(string), id("callable"), use["id"].(string), builtUseID(n, k), oldPage, page,
				entry["location"].(map[string]any)["sha256"].(string), builtPageSHA}
			if k == 0 {
				tables["entries"] = append(tables["entries"], copyRow(entry, replace...))
				tables["dispatch_bindings"] = append(tables["dispatch_bindings"], copyRow(dispatch, replace...))
				tables["registrations"] = append(tables["registrations"], copyRow(find("registrations", "entry_id", oldEntry), replace...))
				tables["callables"] = append(tables["callables"], copyRow(find("callables", "id", dispatch["callable_id"].(string)), replace...))
				tables["invocation_contexts"] = append(tables["invocation_contexts"], copyRow(find("invocation_contexts", "entry_id", oldEntry), replace...))
			}
			use, finding = copyRow(use, replace...), copyRow(finding, replace...)
			moveOperation(use, use["sink"].(map[string]any)["span"].(map[string]any), r.line)
			for _, key := range []string{"grouped_use_ids", "grouped_into"} {
				delete(finding, key)
			}
			delete(use, "function_id")
			for _, f := range functions {
				if f.first <= r.line && r.line <= f.last {
					use["function_id"] = f.id()
				}
			}
			if r.change != nil {
				r.change(use, finding)
			}
			restateProtectionAnswer(use, finding)
			tables["uses"], tables["findings"] = append(tables["uses"], use), append(tables["findings"], finding)
			if use["configuration"] == nil {
				if place[r.line] == nil {
					place[r.line] = map[int][]map[string]any{}
				}
				place[r.line][n] = append(place[r.line][n], finding)
			}
		}
	}
	inventory := func(file, sha string, lines int) map[string]any {
		return map[string]any{"kind": "file", "text": "", "sha256": sha,
			"span": map[string]any{"file": file, "start_line": 1, "end_line": lines, "start_byte": 0, "end_byte": lines * builtLineBytes}}
	}
	for _, v := range rows("files") {
		span := v.(map[string]any)["span"].(map[string]any)
		if file := span["file"].(string); strings.HasPrefix(file, "lib/") && file != builtFile {
			tables["files"] = append(tables["files"], v)
		}
	}
	tables["files"] = append(tables["files"], inventory(builtFile, builtSHA, 100_000))
	for n := range entries {
		tables["files"] = append(tables["files"], inventory(fmt.Sprintf("p%04d.php", n), builtPageSHA, 100))
	}
	tables["functions"] = []any{}
	for _, f := range functions {
		tables["functions"] = append(tables["functions"], map[string]any{"id": f.id(), "name": f.name, "span": f.span(), "sha256": builtSHA})
	}
	slices.SortFunc(tables["functions"], compareRowID)
	for name, table := range tables {
		out[name] = table
	}
	out["shared_code"] = builtSharedCode(functions, place)
	return decodeSaved(t, scanJSON(t, out))
}

func compareRowID(a, b any) int {
	return strings.Compare(a.(map[string]any)["id"].(string), b.(map[string]any)["id"].(string))
}

func builtSpan(line int) map[string]any {
	return map[string]any{"file": builtFile, "start_line": line, "end_line": line, "start_byte": line*builtLineBytes + 100, "end_byte": line*builtLineBytes + 160}
}

// moveOperation gives every mention of one operation another line.
func moveOperation(v any, from map[string]any, line int) {
	old, _ := json.Marshal(from)
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case []any:
			for _, item := range x {
				walk(item)
			}
		case map[string]any:
			for _, key := range []string{"span", "at"} {
				if raw, _ := json.Marshal(x[key]); bytes.Equal(raw, old) {
					x[key] = builtSpan(line)
					if key == "span" {
						x["sha256"] = builtSHA
					}
				}
			}
			for _, item := range x {
				walk(item)
			}
		}
	}
	walk(v)
}

// builtSharedCode lists every operation of a function that two or more pages
// reach, an operation outside any function by itself, and their cards.
// records holds the findings by line and page.
func builtSharedCode(functions []builtFunction, records map[int]map[int][]map[string]any) map[string]any {
	places, cards := []any{}, map[string]map[string]any{}
	placeID := func(line int) string {
		s := builtSpan(line)
		sum := sha256.Sum256([]byte(strings.Join([]string{"operation", builtFile, strconv.Itoa(s["start_byte"].(int)), strconv.Itoa(s["end_byte"].(int)), builtSHA}, "\x00")))
		return "place:v1:" + hex.EncodeToString(sum[:])
	}
	cardOf := func(line int) map[string]any {
		for _, f := range functions {
			if f.first <= line && line <= f.last {
				return map[string]any{"id": f.cardID(), "function_id": f.id(), "place_ids": []string{}}
			}
		}
		return map[string]any{"id": prefixedHash("card:v1:", "operation", placeID(line)), "place_ids": []string{}}
	}
	behind := map[string]map[int]bool{}
	for line, pages := range records {
		id := cardOf(line)["id"].(string)
		if behind[id] == nil {
			behind[id] = map[int]bool{}
		}
		for page := range pages {
			behind[id][page] = true
		}
	}
	for line, pages := range records {
		card := cardOf(line)
		if len(behind[card["id"].(string)]) < 2 {
			continue
		}
		s, id := builtSpan(line), placeID(line)
		counts := map[string]any{"entries": len(pages), "entries_to_repair": 0, "vulnerable": 0, "exposed": 0, "poor_practice": 0, "review": 0, "protected": 0, "not_applicable": 0}
		entries := []any{}
		for _, page := range slices.Sorted(maps.Keys(pages)) {
			var uses, statuses []string
			found := 0
			for _, f := range pages[page] {
				uses, statuses = append(uses, f["use_id"].(string)), append(statuses, f["status"].(string))
				group := map[string]string{"confirmed_vulnerability": "vulnerable", "confirmed_data_exposure": "exposed", "poor_practice": "poor_practice", "protected_for_claim": "protected", "not_applicable": "not_applicable"}[f["status"].(string)]
				counts[cmp.Or(group, "review")] = counts[cmp.Or(group, "review")].(int) + 1
				if slices.Contains([]string{"vulnerable", "exposed", "poor_practice"}, group) {
					found = 1
				}
			}
			counts["entries_to_repair"] = counts["entries_to_repair"].(int) + found
			slices.Sort(uses)
			slices.Sort(statuses)
			entries = append(entries, map[string]any{"entry_id": builtEntryID(page), "use_ids": uses, "statuses": slices.Compact(statuses), "input_source_here": nil})
		}
		places = append(places, map[string]any{"id": id, "role": "operation", "evidence_kind": "sql_query_candidate", "location": s, "sha256": builtSHA,
			"title": "$db->query($text)", "counts": counts, "entries": entries, "siblings_without": []any{}})
		if known, ok := cards[card["id"].(string)]; ok {
			card = known
		}
		held := append(card["place_ids"].([]string), id)
		slices.Sort(held)
		card["place_ids"] = held
		cards[card["id"].(string)] = card
	}
	// Every card counts the pages that reach its places, from the roster (rule 5).
	for id, card := range cards {
		card["count_sources"], card["entries_by_source"] = []string{"roster"}, map[string]int{"roster": len(behind[id])}
	}
	slices.SortFunc(places, func(a, b any) int {
		x, y := a.(map[string]any)["counts"].(map[string]any), b.(map[string]any)["counts"].(map[string]any)
		top := func(c map[string]any) int { return c["vulnerable"].(int) + c["exposed"].(int) }
		return cmp.Or(top(y)-top(x), y["poor_practice"].(int)-x["poor_practice"].(int), y["review"].(int)-x["review"].(int), y["entries"].(int)-x["entries"].(int), compareRowID(a, b))
	})
	rows := []any{}
	for _, id := range slices.Sorted(maps.Keys(cards)) {
		rows = append(rows, cards[id])
	}
	return map[string]any{"version": 5, "places": places, "cards": rows, "included_pages": []any{},
		"registrations": []any{}, "objects": []any{}, "file_digests": []any{}, "untied_left_out": 0, "untied_without_object": 0}
}

// repeatRecords is n pages with the same records.
func repeatRecords(n int, records ...builtRecord) [][]builtRecord {
	return slices.Repeat([][]builtRecord{records}, n)
}

func TestBuildReport(t *testing.T) {
	functions := []builtFunction{{"lookup", 10, 20}, {"count", 30, 40}}
	entries := [][]builtRecord{
		{{line: 12, like: likeConfirmed}, {line: 14, like: likeReview}, {line: 50, like: likeReview}},
		{{line: 12, like: likePoor}, {line: 31, like: likeProtected}},
		{{line: 14, like: likeReview}, {line: 31, like: likeProtected}, {line: 50, like: likeReview}, {line: 35, like: likePoor}},
	}
	dir := writeScanPair(t, scanJSON(t, buildReport(t, functions, entries)), nil)
	if n := len(intakeWorkIDs(t, dir)); n != 9 {
		t.Errorf("the built report has %d work items, not 9", n)
	}
}
