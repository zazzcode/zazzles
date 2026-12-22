package codescan

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

// The tests of this file hold the one table of hold triggers of a packet v2
// response (issue 363). A saved manifest whose claims hold many records can
// only come from a scan, so each test gives a built report its claims and
// coverage rows in memory, after the capture is loaded and checked.

const (
	heldFile      = "lib/store.php"
	heldSHA       = "c7cf7bee3b732008ed0955e65547dbbc6f48bb75ff1bfb5d8aa4343fba8c1c2d"
	heldPageSHA   = "a821761088c7de2168f282f336c5bea80fceb131f424c62cff02cc2debe89210"
	heldLineBytes = 1000
	heldLine      = 12
	// heldLike is the last digits of the use ID of the Review record of
	// the cards capture that every built record copies.
	heldLike = "7266e2"
)

func heldHash(prefix string, parts ...any) string {
	raw, _ := json.Marshal(parts)
	sum := sha256.Sum256(raw)
	return prefix + hex.EncodeToString(sum[:])
}

func heldSpan() map[string]any {
	return map[string]any{"file": heldFile, "start_line": heldLine, "end_line": heldLine,
		"start_byte": heldLine*heldLineBytes + 100, "end_byte": heldLine*heldLineBytes + 160}
}

// heldReports keeps each built report by its number of pages.
var heldReports struct {
	sync.Mutex
	raw map[int][]byte
}

// heldReport is a report of n pages that each reach one operation of
// lib/store.php once: one place and one card of n records. Each record copies
// the Review record of the cards capture under IDs of its own, as the cli
// package's buildReport does.
func heldReport(t *testing.T, n int) []byte {
	t.Helper()
	heldReports.Lock()
	defer heldReports.Unlock()
	if raw, ok := heldReports.raw[n]; ok {
		return raw
	}
	capture := readTestFile(t, cardCaptureRoot, cardRule, "cards", "findings.json")
	decode := func(raw []byte) map[string]any {
		var v map[string]any
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	encode := func(v any) []byte {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	source, out := decode(capture), decode(capture)
	find := func(table, key, suffix string) map[string]any {
		for _, v := range source[table].([]any) {
			if row := v.(map[string]any); strings.HasSuffix(row[key].(string), suffix) {
				return row
			}
		}
		t.Fatalf("the cards capture has no %s with %s …%s", table, key, suffix)
		return nil
	}
	use, finding := find("uses", "id", heldLike), find("findings", "use_id", heldLike)
	oldEntry, oldInvocation := use["entry_id"].(string), use["invocation_context_id"].(string)
	dispatch, entry := find("dispatch_bindings", "entry_id", oldEntry), find("entries", "id", oldEntry)
	oldSink := string(encode(use["sink"].(map[string]any)["span"]))
	tables := map[string][]any{}
	var places []any
	for page := range n {
		id := func(kind string) string { return fmt.Sprintf("%s:v1:%064x", kind, page) }
		r := strings.NewReplacer(oldEntry, id("entry"), oldInvocation, id("invocation"), dispatch["id"].(string), id("dispatch"),
			dispatch["registration_id"].(string), id("registration"), dispatch["callable_id"].(string), id("callable"),
			use["id"].(string), fmt.Sprintf("candidate:v1:%064x", page*10000), entry["http"].(map[string]any)["source_path"].(string),
			fmt.Sprintf("p%04d.php", page), entry["location"].(map[string]any)["sha256"].(string), heldPageSHA)
		copyRow := func(row map[string]any) map[string]any { return decode([]byte(r.Replace(string(encode(row))))) }
		tables["entries"] = append(tables["entries"], copyRow(entry))
		tables["dispatch_bindings"] = append(tables["dispatch_bindings"], copyRow(dispatch))
		tables["registrations"] = append(tables["registrations"], copyRow(find("registrations", "entry_id", oldEntry)))
		tables["callables"] = append(tables["callables"], copyRow(find("callables", "id", dispatch["callable_id"].(string))))
		tables["invocation_contexts"] = append(tables["invocation_contexts"], copyRow(find("invocation_contexts", "entry_id", oldEntry)))
		// Every mention of the operation moves to the one built line.
		moved := strings.ReplaceAll(r.Replace(string(encode(use))), oldSink, string(encode(heldSpan())))
		u := decode([]byte(moved))
		u["sink"].(map[string]any)["sha256"] = heldSHA
		delete(u, "function_id")
		f := copyRow(finding)
		tables["uses"], tables["findings"] = append(tables["uses"], u), append(tables["findings"], f)
		places = append(places, map[string]any{"entry_id": id("entry"), "use_ids": []any{u["id"]}, "statuses": []any{f["status"]}, "input_source_here": nil})
	}
	inventory := func(file, sha string, lines int) map[string]any {
		return map[string]any{"kind": "file", "text": "", "sha256": sha,
			"span": map[string]any{"file": file, "start_line": 1, "end_line": lines, "start_byte": 0, "end_byte": lines * heldLineBytes}}
	}
	for _, v := range source["files"].([]any) {
		if file := v.(map[string]any)["span"].(map[string]any)["file"].(string); strings.HasPrefix(file, "lib/") && file != heldFile {
			tables["files"] = append(tables["files"], v)
		}
	}
	tables["files"] = append(tables["files"], inventory(heldFile, heldSHA, 100_000))
	for page := range n {
		tables["files"] = append(tables["files"], inventory(fmt.Sprintf("p%04d.php", page), heldPageSHA, 100))
	}
	tables["functions"] = []any{}
	for name, rows := range tables {
		out[name] = rows
	}
	s := heldSpan()
	sum := sha256.Sum256([]byte(strings.Join([]string{"operation", heldFile, fmt.Sprint(s["start_byte"]), fmt.Sprint(s["end_byte"]), heldSHA}, "\x00")))
	place := "place:v1:" + hex.EncodeToString(sum[:])
	out["shared_code"] = map[string]any{"version": 5, "included_pages": []any{}, "registrations": []any{}, "objects": []any{}, "file_digests": []any{}, "untied_left_out": 0, "untied_without_object": 0,
		"places": []any{map[string]any{"id": place, "role": "operation", "evidence_kind": "sql_query_candidate", "location": s, "sha256": heldSHA,
			"title": "$db->query($text)", "entries": places, "siblings_without": []any{},
			"counts": map[string]any{"entries": n, "entries_to_repair": 0, "vulnerable": 0, "exposed": 0, "poor_practice": 0, "review": n, "protected": 0, "not_applicable": 0}}},
		"cards": []any{map[string]any{"id": heldHash("card:v1:", "operation", place), "place_ids": []any{place},
			"count_sources": []any{"roster"}, "entries_by_source": map[string]any{"roster": n}}}}
	raw := encode(out)
	if heldReports.raw == nil {
		heldReports.raw = map[int][]byte{}
	}
	heldReports.raw[n] = raw
	return raw
}

// heldCapture loads a built report of n pages for packet v2.
func heldCapture(t *testing.T, n int) (capture, map[string]packetProse, map[string]entryAccessDetail) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "findings.json"), heldReport(t, n), 0o600); err != nil {
		t.Fatal(err)
	}
	c, prose, access, err := loadCaptureWithAccess(dir, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	return c, prose, access
}

func heldText(s string) *string { return &s }

// The coverage rows a claim may cite: one that is not measured and one that
// is.
var (
	unmeasuredHoldRow = coverageRow{ID: "row:unmeasured", Reasons: []string{"check_completion_unrecorded"},
		coverageEvent: coverageEvent{State: "partial", CheckID: heldText("check"), EntryID: heldText("entry"), InvocationID: heldText("invocation")}}
	measuredHoldRow = coverageRow{ID: "row:measured", Complete: true, Reasons: []string{},
		coverageEvent: coverageEvent{State: "observed", CheckID: heldText("check"), EntryID: heldText("entry"), InvocationID: heldText("invocation")}}
)

// withClaims gives a loaded capture a manifest in memory: the two coverage
// rows and, for each record, a claim that cites the rows cites returns. A
// claim without a row is held as coverage_missing.
func withClaims(c capture, cites func(record int) []string) capture {
	m := &manifest{Coverage: &scanCoverage{Rows: []coverageRow{unmeasuredHoldRow, measuredHoldRow}}}
	for n, item := range c.items {
		m.Claims = append(m.Claims, scanClaim{FindingID: item.FindingID, UseID: item.UseID, Rows: cites(n)})
	}
	c.manifest = m
	return c
}

func citing(rows ...string) func(int) []string { return func(int) []string { return rows } }

// heldResponse builds the response to a request as scan-packet writes it.
func heldResponse(t *testing.T, c capture, prose map[string]packetProse, access map[string]entryAccessDetail, req packetRequestV2) (packetResponseV2, []byte) {
	t.Helper()
	b := new(budget)
	result, err := packetV2Result(req, Request{Schema: Schema, Mode: "inspect", BundleDir: "bundle"}, c, prose, access, b)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := encodePacketV2(result, maxResponse)
	if err != nil {
		t.Fatal(err)
	}
	return result, raw
}

func workOf(c capture, records ...int) []string {
	var work []string
	for _, n := range records {
		work = append(work, c.items[n].WorkID)
	}
	slices.Sort(work)
	return work
}

func allRecords(c capture) []int {
	out := make([]int, len(c.items))
	for n := range out {
		out[n] = n
	}
	return out
}

// checkHoldTable holds a response to the table rules and to packet v1: each
// item's holds with their positions resolved are the holds packet v1 gives
// the same record, the rows stand in order of first use, every row is named
// and no two are equal.
func checkHoldTable(t *testing.T, result packetResponseV2) {
	t.Helper()
	if result.HoldTriggers == nil {
		t.Fatal("hold_triggers is null")
	}
	next := 0
	for n, item := range result.Items {
		var resolved []packetHold
		for _, h := range item.Holds {
			hold := packetHold{Subject: h.Subject, Reason: h.Reason, Triggers: []HoldTrigger{}}
			for _, at := range h.Triggers {
				if at < 0 || at >= len(result.HoldTriggers) {
					t.Fatalf("%s names the trigger %d of %d", item.WorkID, at, len(result.HoldTriggers))
				}
				if at > next {
					t.Errorf("%s names the row %d before the row %d: not the order of first use", item.WorkID, at, next)
				}
				next = max(next, at+1)
				hold.Triggers = append(hold.Triggers, result.HoldTriggers[at])
			}
			resolved = append(resolved, hold)
		}
		if want := result.Packets[n].Holds; len(want) != len(resolved) || len(want) > 0 && !reflect.DeepEqual(resolved, want) {
			t.Errorf("%s: the resolved holds %+v are not packet v1's %+v", item.WorkID, resolved, want)
		}
	}
	if next != len(result.HoldTriggers) {
		t.Errorf("%d of %d hold triggers are named by a hold", next, len(result.HoldTriggers))
	}
	seen := map[string]bool{}
	for _, row := range result.HoldTriggers {
		raw, _ := json.Marshal(row)
		if seen[string(raw)] {
			t.Errorf("a hold trigger stands twice: %s", raw)
		}
		seen[string(raw)] = true
	}
}

// TestHoldTriggersOnce is 363.2: a trigger that many items share stands
// once; triggers that differ only in to_verify are two rows; an item with
// two holds for one row names one position twice; an item without holds has
// []; a response without any hold has hold_triggers []; rows stand in order
// of first use.
func TestHoldTriggersOnce(t *testing.T) {
	t.Parallel()
	base, prose, access := heldCapture(t, 40)
	all := workOf(base, allRecords(base)...)

	c := withClaims(base, citing(unmeasuredHoldRow.ID))
	result, _ := heldResponse(t, c, prose, access, packetRequestV2{WorkIDs: all})
	checkHoldTable(t, result)
	if want := []HoldTrigger{rowTrigger(unmeasuredHoldRow)}; !reflect.DeepEqual(result.HoldTriggers, want) {
		t.Errorf("40 items that share one row give the table %+v", result.HoldTriggers)
	}
	for _, item := range result.Items {
		want := []packetHoldV2{{Subject: unmeasuredHoldRow.ID, Reason: "coverage_incomplete", Triggers: []int{0}},
			{Subject: item.WorkID, Reason: "coverage_incomplete", Triggers: []int{0}}}
		if !reflect.DeepEqual(item.Holds, want) {
			t.Errorf("%s holds %+v, want the one position under both holds", item.WorkID, item.Holds)
		}
	}

	// Half the records cite only the measured row: they have no hold.
	mixed := withClaims(base, func(n int) []string {
		if n%2 == 0 {
			return []string{measuredHoldRow.ID}
		}
		return []string{unmeasuredHoldRow.ID}
	})
	result, _ = heldResponse(t, mixed, prose, access, packetRequestV2{WorkIDs: all})
	checkHoldTable(t, result)
	free := 0
	for _, item := range result.Items {
		if len(item.Holds) == 0 {
			free++
			if item.Holds == nil {
				t.Errorf("%s has null holds, not []", item.WorkID)
			}
		}
	}
	if free != 20 || len(result.HoldTriggers) != 1 {
		t.Errorf("%d items without a hold and %d rows; want 20 and 1", free, len(result.HoldTriggers))
	}
	_, raw := heldResponse(t, mixed, prose, access, packetRequestV2{WorkIDs: workOf(base, 0, 2, 4)})
	if !bytes.Contains(raw, []byte(`,"hold_triggers":[],"holds":`)) || !bytes.Contains(raw, []byte(`"holds":[],"home":`)) {
		t.Errorf("a response without any hold does not write hold_triggers [] and holds []: %.400s", raw)
	}

	// The order of first use: one record cites no row (coverage_missing),
	// the others the unmeasured row, so the first item decides which row
	// comes first.
	for _, first := range []int{0, 1} {
		order := withClaims(base, func(n int) []string {
			if n == first {
				return nil
			}
			return []string{unmeasuredHoldRow.ID}
		})
		result, _ = heldResponse(t, order, prose, access, packetRequestV2{WorkIDs: workOf(base, 0, 1)})
		checkHoldTable(t, result)
		if len(result.HoldTriggers) != 2 {
			t.Fatalf("two kinds of hold give %d rows", len(result.HoldTriggers))
		}
		wantFirst := "row_unmeasured"
		if result.Items[0].WorkID == base.items[first].WorkID {
			wantFirst = "coverage_missing"
		}
		if result.HoldTriggers[0].Trigger != wantFirst {
			t.Errorf("the first row is %s, want %s", result.HoldTriggers[0].Trigger, wantFirst)
		}
	}

	// Two triggers that differ only in to_verify are two rows; equal ones
	// share a position, also inside one hold.
	p := &packetContext{triggered: map[string]int{}, tables: contextTables{HoldTriggers: []HoldTrigger{}}}
	a := rowTrigger(unmeasuredHoldRow)
	b := rowTrigger(unmeasuredHoldRow)
	b.ToVerify = []string{"Another way to verify."}
	got := p.holds([]packetHold{{Subject: "s", Reason: "coverage_incomplete", Triggers: []HoldTrigger{a, b, a}},
		{Subject: "t", Reason: "coverage_incomplete", Triggers: []HoldTrigger{}}})
	if !reflect.DeepEqual(got, []packetHoldV2{{"s", "coverage_incomplete", []int{0, 1, 0}}, {"t", "coverage_incomplete", []int{}}}) ||
		!reflect.DeepEqual(p.tables.HoldTriggers, []HoldTrigger{a, b}) {
		t.Errorf("triggers that differ in to_verify give %+v and the table %+v", got, p.tables.HoldTriggers)
	}
}

// TestHoldTriggerPages is 363.3: a card of more than 256 held records comes
// in pages, and each page resolves all its positions in its own table, has
// no unused row, and holds a trigger that two pages use in both. The pages
// and cursors are those of the parent: work ID order, 256 a page.
func TestHoldTriggerPages(t *testing.T) {
	t.Parallel()
	base, prose, access := heldCapture(t, 300)
	c := withClaims(base, func(n int) []string {
		if n%3 == 0 {
			return nil
		}
		return []string{unmeasuredHoldRow.ID}
	})
	card := c.report.SharedCode.Cards[0].ID
	req := packetRequestV2{CardIDs: []string{card}}
	var sizes []int
	var all []string
	for {
		result, raw := heldResponse(t, c, prose, access, req)
		checkHoldTable(t, result)
		var kinds []string
		for _, row := range result.HoldTriggers {
			kinds = append(kinds, row.Trigger)
		}
		if slices.Sort(kinds); !slices.Equal(kinds, []string{"coverage_missing", "row_unmeasured"}) {
			t.Errorf("a page holds the triggers %v", kinds)
		}
		if !bytes.Contains(raw, []byte(`"hold_triggers":[{`)) {
			t.Error("a page does not write its own hold_triggers")
		}
		sizes = append(sizes, len(result.Items))
		for _, item := range result.Items {
			all = append(all, item.WorkID)
		}
		if result.NextCursor == nil {
			break
		}
		want := encodeCursor("c1", c.findingsDigest, selectionDigest("card_ids", req.CardIDs), all[len(all)-1])
		if *result.NextCursor != want {
			t.Errorf("the cursor after %d items is not the parent's", len(all))
		}
		req.Cursor = result.NextCursor
	}
	if !slices.Equal(sizes, []int{256, 44}) || !slices.Equal(all, workOf(c, allRecords(c)...)) {
		t.Errorf("pages of %v items, %d in all", sizes, len(all))
	}
}

// heldSize is one measured response: its bytes as written, the bytes of the
// same response in the parent's form (each position replaced by its row and
// no table), the trigger occurrences and the distinct triggers.
type heldSize struct {
	name                    string
	after, before           int
	occurrences, distinctly int
}

// measureHolds measures one response. It holds the bytes as written to
// canonical form, so that the parent's form, written the same way, is the
// bytes the parent's build writes (363.1 holds it equal item by item).
func measureHolds(t *testing.T, name string, result packetResponseV2, raw []byte) heldSize {
	t.Helper()
	var doc map[string]any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := d.Decode(&doc); err != nil {
		t.Fatal(err)
	}
	if again, err := canonical(doc); err != nil || !bytes.Equal(again, raw) {
		t.Fatalf("%s: the response is not in canonical form", name)
	}
	rows := doc["hold_triggers"].([]any)
	s := heldSize{name: name, after: len(raw), distinctly: len(rows)}
	for _, v := range doc["packets"].([]any) {
		for _, h := range v.(map[string]any)["holds"].([]any) {
			hold := h.(map[string]any)
			resolved := []any{}
			for _, at := range hold["triggers"].([]any) {
				n, _ := at.(json.Number).Int64()
				resolved = append(resolved, rows[n])
			}
			s.occurrences += len(resolved)
			hold["triggers"] = resolved
		}
	}
	delete(doc, "hold_triggers")
	before, err := canonical(doc)
	if err != nil {
		t.Fatal(err)
	}
	s.before = len(before)
	occurrences := 0
	for _, item := range result.Items {
		for _, h := range item.Holds {
			occurrences += len(h.Triggers)
		}
	}
	if occurrences != s.occurrences {
		t.Errorf("%s: %d occurrences in the items, %d in the bytes", name, occurrences, s.occurrences)
	}
	return s
}

// TestHoldTriggerSizes is 363.4: bytes, trigger occurrences and distinct
// triggers before (the parent's form) and after, for one item without a
// repeated trigger, one item with an unmeasured row and 40 items that share
// a row. The multi-item response and the one with a row are smaller; the
// one without a repeat grows by the 20 bytes of the table's key and one
// position, whatever the trigger says (the contract allows 64). The test
// holds the counts and these changes and logs the byte figures, which
// follow the text of the triggers.
func TestHoldTriggerSizes(t *testing.T) {
	t.Parallel()
	base, prose, access := heldCapture(t, 40)
	one := workOf(base, 0)
	var sizes []heldSize
	for _, tc := range []struct {
		name  string
		cites func(int) []string
		work  []string
	}{
		{"one item, one trigger (coverage_missing)", citing(), one},
		{"one item, an unmeasured row", citing(unmeasuredHoldRow.ID), one},
		{"40 items, one shared unmeasured row", citing(unmeasuredHoldRow.ID), workOf(base, allRecords(base)...)},
	} {
		result, raw := heldResponse(t, withClaims(base, tc.cites), prose, access, packetRequestV2{WorkIDs: tc.work})
		checkHoldTable(t, result)
		sizes = append(sizes, measureHolds(t, tc.name, result, raw))
	}
	var table strings.Builder
	table.WriteString("| Selection | Bytes before | Bytes after | Change | Occurrences | Distinct |\n| --- | ---: | ---: | ---: | ---: | ---: |\n")
	for _, s := range sizes {
		fmt.Fprintf(&table, "| %s | %d | %d | %+d | %d | %d |\n", s.name, s.before, s.after, s.after-s.before, s.occurrences, s.distinctly)
	}
	t.Logf("hold trigger sizes (363.4):\n%s", table.String())
	if s := sizes[0]; s.occurrences != 1 || s.distinctly != 1 || s.after-s.before != 20 {
		t.Errorf("one item without a repeat: %+v", s)
	}
	if s := sizes[1]; s.occurrences != 2 || s.distinctly != 1 || s.after >= s.before {
		t.Errorf("one item with an unmeasured row: %+v", s)
	}
	if s := sizes[2]; s.occurrences != 80 || s.distinctly != 1 || s.after >= s.before {
		t.Errorf("40 items that share a row: %+v", s)
	}
}
