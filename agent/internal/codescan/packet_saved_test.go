package codescan

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// savedV2Response asks for a packet v2 of the cards capture with the given
// work IDs, or every work ID, and returns the response decoded.
func savedV2Response(t *testing.T, pick func(work []string) []string) map[string]any {
	t.Helper()
	return savedV2Of(t, readTestFile(t, cardCaptureRoot, cardRule, "cards", "findings.json"), pick)
}

// savedV2 holds what the saved-reader tests ask of a capture again and again:
// its sorted work IDs, and the bytes of each fresh packet v2 response by
// capture and selection. A response is built once per test run. Every caller
// gets its own decoded copy, so one test's edits never reach another.
var savedV2 struct {
	sync.Mutex
	work      map[[sha256.Size]byte][]string
	responses map[string][]byte
}

// savedV2Of is savedV2Response for the findings of any capture.
func savedV2Of(t *testing.T, findings []byte, pick func(work []string) []string) map[string]any {
	t.Helper()
	sum := sha256.Sum256(findings)
	savedV2.Lock()
	work, ok := savedV2.work[sum]
	savedV2.Unlock()
	if !ok {
		c, _ := loadTestCapture(t, findings)
		for _, item := range c.items {
			work = append(work, item.WorkID)
		}
		slices.Sort(work)
		savedV2.Lock()
		if savedV2.work == nil {
			savedV2.work = map[[sha256.Size]byte][]string{}
		}
		savedV2.work[sum] = work
		savedV2.Unlock()
	}
	work = slices.Clone(work)
	if pick != nil {
		work = pick(work)
	}
	return savedV2By(t, findings, "work_ids", work)
}

// savedV2By is one fresh packet v2 response for a selection by work_ids,
// entry_ids or card_ids.
func savedV2By(t *testing.T, findings []byte, key string, ids []string) map[string]any {
	t.Helper()
	sum := sha256.Sum256(findings)
	name := hex.EncodeToString(sum[:]) + "\x00" + key + "\x00" + strings.Join(ids, "\x00")
	savedV2.Lock()
	response, ok := savedV2.responses[name]
	savedV2.Unlock()
	if !ok {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "findings.json"), findings, 0o600); err != nil {
			t.Fatal(err)
		}
		request := map[string]any{"schema": packetSchemaV2, "capture": map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": dir},
			key: ids}
		raw, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "request.json")
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if code, err := RunPacket(path, &out); code != 0 || err != nil {
			t.Fatalf("packet v2: exit %d, %v", code, err)
		}
		if bytes.Contains(out.Bytes(), []byte(dir)) {
			t.Fatal("a packet v2 response names its bundle directory, so it cannot be kept for another test")
		}
		response = out.Bytes()
		savedV2.Lock()
		if savedV2.responses == nil {
			savedV2.responses = map[string][]byte{}
		}
		savedV2.responses[name] = response
		savedV2.Unlock()
	}
	var doc map[string]any
	if err := json.Unmarshal(response, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// saveDoc writes a response as an agent saves it and returns its path.
func saveDoc(t *testing.T, doc map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "packet.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func repairRows(doc map[string]any) []map[string]any {
	var rows []map[string]any
	for _, v := range doc["repair_order"].([]any) {
		rows = append(rows, v.(map[string]any))
	}
	return rows
}

// TestSavedImpactBounds is 350.30 on a saved packet v2 response. Planning
// reads rank, worst and impact of every row. A response without
// repair_order, a row without impact_entries (one or every row), each bad
// value, rows out of rank order, a work ID in two rows and a member or item
// without its row are refused by both readers; a partial response may skip
// ranks. No build wrote hold_triggers without impact_entries, so no older
// form of the rows is read (363).
func TestSavedImpactBounds(t *testing.T) {
	t.Parallel()
	fresh := savedV2Response(t, nil)
	rows, err := ReadSavedRepairOrder(saveDoc(t, fresh))
	if err != nil || len(rows) != len(repairRows(fresh)) {
		t.Fatalf("a fresh response gives %d rows, %v", len(rows), err)
	}
	var repair, other int = -1, -1
	for n, r := range rows {
		if r.Rank != n+1 {
			t.Errorf("row %d has the rank %d in a full selection", n, r.Rank)
		}
		switch {
		case r.ImpactEntries != nil && *r.EntriesActive > 1 && repair < 0:
			repair = n
		case r.ImpactEntries == nil && r.EntriesTotal != nil && *r.EntriesTotal > 0 && other < 0:
			other = n
		}
	}
	if repair < 0 || other < 0 {
		t.Fatalf("the capture has no repair row with an impact above 1 or no row without repair work: %+v", rows)
	}

	change := func(edit func(doc map[string]any)) string {
		doc := savedV2Response(t, nil)
		edit(doc)
		return saveDoc(t, doc)
	}
	set := func(row int, v any) func(doc map[string]any) {
		return func(doc map[string]any) { repairRows(doc)[row]["impact_entries"] = v }
	}
	active := int((repairRows(fresh)[repair]["entries_active"]).(float64))
	for _, tc := range []struct {
		name string
		edit func(doc map[string]any)
		want string
	}{
		{"absent on one row", func(doc map[string]any) { delete(repairRows(doc)[repair], "impact_entries") }, errSavedImpact.Error()},
		{"absent on a row without repair work", func(doc map[string]any) { delete(repairRows(doc)[other], "impact_entries") }, errSavedImpact.Error()},
		{"absent on every row", func(doc map[string]any) {
			for _, r := range repairRows(doc) {
				delete(r, "impact_entries")
			}
		}, "invalid_schema: a saved repair row has an invalid impact_entries"},
		{"no repair_order", func(doc map[string]any) { delete(doc, "repair_order") }, "invalid_schema: a saved packet has no repair_order"},
		{"a null repair_order", func(doc map[string]any) { doc["repair_order"] = nil }, "invalid_schema: a saved packet has no repair_order"},
		{"a string", set(repair, "2"), errSavedImpact.Error()},
		{"a fraction", set(repair, 1.5), errSavedImpact.Error()},
		{"negative", set(repair, -1), errSavedImpact.Error()},
		{"zero", set(repair, 0), errSavedImpact.Error()},
		{"above the active entries", set(repair, active+1), errSavedImpact.Error()},
		{"null on a repair of recorded reach", set(repair, nil), errSavedImpact.Error()},
		{"an impact without repair work", set(other, 1), errSavedImpact.Error()},
		{"rows out of rank order", func(doc map[string]any) {
			list := doc["repair_order"].([]any)
			list[0], list[1] = list[1], list[0]
		}, "invalid_schema: saved repair rows are not in ascending rank order"},
		{"a zero rank", func(doc map[string]any) { repairRows(doc)[0]["repair_rank"] = 0 }, "invalid_schema: a saved repair row has a rank below 1"},
		{"an unknown outcome", func(doc map[string]any) { repairRows(doc)[0]["worst"] = "confirmed" }, "invalid_schema: a saved repair row has an unknown outcome"},
		{"a work ID in two rows", func(doc map[string]any) {
			list := repairRows(doc)
			list[1]["work_ids"] = append(list[1]["work_ids"].([]any), list[0]["work_ids"].([]any)[0])
		}, "invalid_schema: a work ID stands in two saved repair rows"},
		{"a member without its row", func(doc map[string]any) {
			list := repairRows(doc)
			list[len(list)-1]["work_ids"] = list[len(list)-1]["work_ids"].([]any)[1:]
		}, "invalid_schema: a saved member stands in no repair row"},
		{"an item whose home is another row", func(doc map[string]any) {
			item := doc["packets"].([]any)[0].(map[string]any)
			for _, r := range repairRows(doc) {
				if r["kind"] == "card" && !slices.Contains(r["work_ids"].([]any), item["work_id"]) {
					item["home"] = map[string]any{"kind": "shared", "card_id": r["id"]}
					return
				}
			}
		}, "invalid_schema: a saved packet item's home is not its repair row"},
	} {
		path := change(tc.edit)
		if _, err := ReadSavedRepairOrder(path); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: planning gives %v", tc.name, err)
		}
		if _, err := ReadSavedPacket(path, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: the review log gives %v", tc.name, err)
		}
	}

	// A partial response keeps the ranks of the whole report and may skip.
	partial := savedV2Response(t, func(work []string) []string {
		var keep []string
		for _, r := range repairRows(fresh) {
			if n := int(r["repair_rank"].(float64)); n == 2 || n == len(rows) {
				keep = append(keep, r["work_ids"].([]any)[0].(string))
			}
		}
		slices.Sort(keep)
		return keep
	})
	got, err := ReadSavedRepairOrder(saveDoc(t, partial))
	if err != nil || len(got) != 2 || got[0].Rank != 2 || got[1].Rank != len(rows) {
		t.Errorf("a partial response gives %+v, %v", got, err)
	}
	for _, r := range got {
		full := rows[r.Rank-1]
		if r.Kind != full.Kind || r.ID != full.ID || r.Worst != full.Worst || !equalInt(r.ImpactEntries, full.ImpactEntries) {
			t.Errorf("rank %d in a partial response is %+v, in the full one %+v", r.Rank, r, full)
		}
	}
}

func equalInt(a, b *int) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// TestWriterImpactBounds is the writer's side of the validation boundary:
// the step that ranks the items of a capture, which every response passes,
// refuses an item whose impact breaks the bound.
func TestWriterImpactBounds(t *testing.T) {
	for _, findings := range [][]byte{readTestFile(t, cardCaptureRoot, cardRule, "cards", "findings.json"), readTestFile(t, settingCaptureRoot, repairCapture)} {
		c, prose := loadTestCapture(t, findings)
		h := mustHomeIndex(t, c, prose)
		if err := h.rank(); err != nil {
			t.Fatal(err)
		}
		for n := range h.repair {
			it := h.repair[n]
			active, total := it.reach()
			bad := []*int{nil}
			for _, v := range []int{0, -1, 1 + max(len(it.entries), it.active)} {
				bad = append(bad, &v)
			}
			if it.impact == nil {
				bad = bad[1:]
			}
			for _, v := range bad {
				h.repair[n].impact = v
				if err := h.rank(); err == nil || !strings.HasPrefix(err.Error(), "invalid_schema: ") {
					t.Errorf("item %s %s (worst %s, %s of %s entries) is ranked with the impact %s: %v", it.kind, it.id, it.worst.Key(), impactWords(active), impactWords(total), impactWords(v), err)
				}
			}
			h.repair[n].impact = it.impact
		}
	}
}

// rowOfKind is the first repair row of a kind.
func rowOfKind(t *testing.T, doc map[string]any, kind string) map[string]any {
	t.Helper()
	for _, r := range repairRows(doc) {
		if r["kind"] == kind {
			return r
		}
	}
	t.Fatalf("the response has no %s row", kind)
	return nil
}

// TestSavedRepairRows is the saved reader's check of repair_order against
// the one order and the response itself (review pass 1 of 350 P1). Each
// row carries what the comparator needs, so neighbouring rows must stand in
// its order; a row's worst outcome is no lower than a record it holds; the
// entry counts are possible; only a setting has an unrecorded reach. Each
// refusal has its own words, and both readers give it.
func TestSavedRepairRows(t *testing.T) {
	t.Parallel()
	cards := readTestFile(t, cardCaptureRoot, cardRule, "cards", "findings.json")
	settings := readTestFile(t, settingCaptureRoot, repairCapture)
	captures := [][]byte{cards, settings, readTestFile(t, exposureCaptureRoot, "findings.json"), readTestFile(t, settingCaptureRoot, "capture-php.json"),
		readTestFile(t, settingCaptureRoot, "capture-php-rangeless.json"), readTestFile(t, settingCaptureRoot, "capture-express.json")}
	for _, name := range []string{"js", "js-kind", "js-route", "next", "php", "py"} {
		captures = append(captures, readTestFile(t, cardCaptureRoot, cardRule, name, "findings.json"))
	}
	// A fresh response passes for each selector (review pass 2): every work
	// ID, every card, one card alone, every entry and one entry alone.
	// TestPacketV2SelectPages of agent/cli reads each page of a large card.
	for _, findings := range captures {
		doc := savedV2Of(t, findings, nil)
		docs, selections := []map[string]any{doc}, 0
		for key, from := range map[string][2]string{"card_ids": {"cards", "id"}, "entry_ids": {"entries", "id"}} {
			var ids []string
			for _, v := range doc[from[0]].([]any) {
				ids = append(ids, v.(map[string]any)[from[1]].(string))
			}
			slices.Sort(ids)
			if len(ids) > 0 {
				docs = append(docs, savedV2By(t, findings, key, ids), savedV2By(t, findings, key, ids[:1]))
			}
			selections += len(ids)
		}
		if selections == 0 {
			t.Fatal("a capture has no card and no entry to select by")
		}
		for _, doc := range docs {
			if rows, err := ReadSavedRepairOrder(saveDoc(t, doc)); err != nil || len(rows) != len(repairRows(doc)) {
				t.Fatalf("a fresh response gives %d rows, %v", len(rows), err)
			}
		}
	}
	fresh := repairRows(savedV2Of(t, cards, nil))
	if len(fresh) != 5 || fresh[0]["kind"] != "card" || fresh[0]["worst"] != "vulnerable" || fresh[1]["worst"] != "poor_practice" ||
		fresh[2]["kind"] != "route" || fresh[2]["worst"] != "poor_practice" || fresh[3]["kind"] != "setting" || fresh[4]["worst"] != "protected" {
		t.Fatalf("the cards capture has other rows than this test expects: %v", fresh)
	}
	const (
		order  = "invalid_schema: saved repair rows are not in the order of repair"
		below  = "invalid_schema: a saved repair row's worst outcome is below one of its records"
		counts = "invalid_schema: a saved repair row has invalid entry counts"
	)
	one := func([]string) []string { return []string{fresh[0]["work_ids"].([]any)[0].(string)} }
	for _, tc := range []struct {
		name     string
		findings []byte
		pick     func([]string) []string
		edit     func(doc map[string]any)
		want     string
	}{
		// The four edits of the review. The first two break the order and
		// the row's own records; the order is checked first.
		{"rank 1 lowered to Review", cards, nil, func(doc map[string]any) {
			repairRows(doc)[0]["worst"], repairRows(doc)[0]["impact_entries"] = "review", nil
		}, order},
		{"rank 1 lowered to Protected", cards, nil, func(doc map[string]any) {
			repairRows(doc)[0]["worst"], repairRows(doc)[0]["impact_entries"] = "protected", nil
		}, order},
		{"a single row lowered to Review", cards, one, func(doc map[string]any) {
			repairRows(doc)[0]["worst"], repairRows(doc)[0]["impact_entries"] = "review", nil
		}, below},
		{"more active entries than entries", cards, nil, func(doc map[string]any) {
			r := repairRows(doc)[0]
			r["entries_active"] = r["entries_total"].(float64) + 1
		}, counts},
		{"a card without entry counts and impact", cards, nil, func(doc map[string]any) {
			r := repairRows(doc)[0]
			delete(r, "entries_active")
			delete(r, "entries_total")
			r["impact_entries"] = nil
		}, counts},
		// One check at a time.
		{"a single row below its record", cards, one, func(doc map[string]any) {
			r := repairRows(doc)[0]
			r["worst"], r["impact_entries"] = "poor_practice", 1
		}, below},
		{"a row raised over its neighbour", cards, nil, func(doc map[string]any) {
			r := repairRows(doc)[2]
			r["worst"], r["impact_entries"] = "vulnerable", 1
		}, order},
		{"the wider repair after the narrower", settings, nil, func(doc map[string]any) {
			list := repairRows(doc)
			list[0]["impact_entries"], list[0]["entries_active"], list[0]["entries_total"] = 1, 1, 1
		}, order},
		{"an unrecorded reach before a recorded one", settings, nil, func(doc map[string]any) {
			list := repairRows(doc)
			list[0]["impact_entries"], list[0]["entries_active"], list[0]["entries_total"] = nil, nil, nil
		}, order},
		{"one count without the other", settings, nil, func(doc map[string]any) { repairRows(doc)[2]["entries_active"] = 1 }, counts},
		{"a negative count", cards, nil, func(doc map[string]any) { repairRows(doc)[4]["entries_active"] = -1 }, counts},
		{"a route without entry counts", cards, nil, func(doc map[string]any) {
			r := rowOfKind(t, doc, "route")
			delete(r, "entries_active")
			delete(r, "entries_total")
		}, counts},
		{"a setting of recorded reach without its impact", settings, nil, func(doc map[string]any) { repairRows(doc)[0]["impact_entries"] = nil }, errSavedImpact.Error()},
		// The checks that had no test.
		{"a route row of another entry", cards, nil, func(doc map[string]any) { rowOfKind(t, doc, "route")["entry_id"] = "entry:v1:other" },
			"invalid_schema: a saved route row is not the row of its one entry"},
		{"a route row without its entry", cards, nil, func(doc map[string]any) { rowOfKind(t, doc, "route")["entry_id"] = nil },
			"invalid_schema: a saved route row is not the row of its one entry"},
		{"a route row of two entries", cards, nil, func(doc map[string]any) {
			r := rowOfKind(t, doc, "route")
			r["entries_total"], r["entries_active"] = 2, 2
		}, "invalid_schema: a saved route row is not the row of its one entry"},
		{"a home in two rows", cards, nil, func(doc map[string]any) {
			list := repairRows(doc)
			list[1]["kind"], list[1]["id"] = list[0]["kind"], list[0]["id"]
		}, "invalid_schema: a home stands in two saved repair rows"},
		{"a row without an ID", cards, nil, func(doc map[string]any) { repairRows(doc)[0]["id"] = "" }, "invalid_schema: a saved repair row has no ID"},
		{"an unknown kind", cards, nil, func(doc map[string]any) { repairRows(doc)[0]["kind"] = "widget" }, "invalid_schema: a saved repair row has an unknown kind"},
		{"two rows of one rank", cards, nil, func(doc map[string]any) { repairRows(doc)[1]["repair_rank"] = repairRows(doc)[0]["repair_rank"] },
			"invalid_schema: saved repair rows are not in ascending rank order"},
		{"a row without a work ID", cards, nil, func(doc map[string]any) {
			list := repairRows(doc)
			list[0]["work_ids"] = append(list[0]["work_ids"].([]any), list[1]["work_ids"].([]any)...)
			list[1]["work_ids"] = []any{}
		}, "invalid_schema: a saved repair row holds no work ID"},
		{"a work ID that is no member", cards, nil, func(doc map[string]any) {
			list := repairRows(doc)
			list[0]["work_ids"] = append(list[0]["work_ids"].([]any), "work:v1:other")
		}, "invalid_schema: a saved repair row holds a work ID that is no member"},
	} {
		doc := savedV2Of(t, tc.findings, tc.pick)
		tc.edit(doc)
		path := saveDoc(t, doc)
		if _, err := ReadSavedRepairOrder(path); err == nil || err.Error() != tc.want {
			t.Errorf("%s: planning gives %v, want %s", tc.name, err, tc.want)
		}
		if _, err := ReadSavedPacket(path, nil); err == nil || err.Error() != tc.want {
			t.Errorf("%s: the review log gives %v, want %s", tc.name, err, tc.want)
		}
	}
}

// TestSavedHoldTriggers is 363.6: both saved readers read a response whose
// holds name rows of hold_triggers, and refuse, each with its own words, a
// response of an older build without the table (before any other check of
// its tables), a position that names no row, a row that no hold names, a
// row that stands twice and a row that is no complete trigger.
func TestSavedHoldTriggers(t *testing.T) {
	t.Parallel()
	trigger := func(name string) map[string]any {
		return map[string]any{"trigger": name, "row_id": nil, "state": nil, "check_id": nil, "failed": []any{}, "reasons": []any{}, "kind": nil,
			"ref": nil, "detail": nil, "at": nil, "meaning": "The claim lists no coverage row.", "to_verify": []any{}}
	}
	held := func(edit func(doc map[string]any, hold map[string]any)) string {
		doc := savedV2Response(t, nil)
		item := doc["packets"].([]any)[0].(map[string]any)
		hold := map[string]any{"subject": item["work_id"], "reason": "coverage_incomplete", "triggers": []any{0, 0}}
		item["holds"] = []any{hold}
		doc["hold_triggers"] = []any{trigger("coverage_missing")}
		if edit != nil {
			edit(doc, hold)
		}
		return saveDoc(t, doc)
	}
	path := held(nil)
	if _, err := ReadSavedPacket(path, nil); err != nil {
		t.Errorf("the review log refuses a held response: %v", err)
	}
	if _, err := ReadSavedRepairOrder(path); err != nil {
		t.Errorf("planning refuses a held response: %v", err)
	}
	const (
		older      = "invalid_schema: this saved packet has no hold_triggers; request scan-packet again from its bound capture"
		dangling   = "invalid_schema: a saved hold names a trigger that the packet does not hold"
		unused     = "invalid_schema: a saved hold trigger belongs to no hold"
		twice      = "invalid_schema: a hold trigger stands twice in the saved packet"
		incomplete = "invalid_schema: a saved hold trigger is incomplete"
		noList     = "invalid_schema: a saved packet item has no list of holds, or a hold no list of triggers"
	)
	position := func(v any) func(doc, hold map[string]any) {
		return func(_, hold map[string]any) { hold["triggers"] = []any{v} }
	}
	for _, tc := range []struct {
		name string
		edit func(doc, hold map[string]any)
		want string
	}{
		{"no hold_triggers", func(doc, _ map[string]any) { delete(doc, "hold_triggers") }, older},
		{"null hold_triggers", func(doc, _ map[string]any) { doc["hold_triggers"] = nil }, older},
		{"the older form", func(doc, hold map[string]any) {
			hold["triggers"] = doc["hold_triggers"]
			delete(doc, "hold_triggers")
		}, older},
		{"the older form with a broken table", func(doc, hold map[string]any) {
			delete(doc, "hold_triggers")
			doc["packets"].([]any)[0].(map[string]any)["entry_id"] = "entry:v1:missing"
		}, older},
		{"a negative position", position(-1), dangling},
		{"a position past the table", position(1), dangling},
		{"a fractional position", position(0.5), dangling},
		{"a position as a string", position("0"), dangling},
		{"a position as null", position(nil), dangling},
		{"a row that no hold names", func(doc, _ map[string]any) {
			doc["hold_triggers"] = append(doc["hold_triggers"].([]any), trigger("row_unmeasured"))
		}, unused},
		{"a row that stands twice", func(doc, hold map[string]any) {
			doc["hold_triggers"] = append(doc["hold_triggers"].([]any), trigger("coverage_missing"))
			hold["triggers"] = []any{0, 1}
		}, twice},
		{"a row that stands twice with its keys in another order", func(doc, hold map[string]any) {
			doc["hold_triggers"] = append(doc["hold_triggers"].([]any), json.RawMessage(`{"to_verify":[],"meaning":"The claim lists no coverage row.",`+
				`"at":null,"detail":null,"ref":null,"kind":null,"reasons":[],"failed":[],"check_id":null,"state":null,"row_id":null,"trigger":"coverage_missing"}`))
			hold["triggers"] = []any{0, 1}
		}, twice},
		{"a row that is no object", func(doc, _ map[string]any) { doc["hold_triggers"] = []any{0} }, incomplete},
		{"a row without trigger", func(doc, _ map[string]any) { delete(doc["hold_triggers"].([]any)[0].(map[string]any), "trigger") }, incomplete},
		{"a row without meaning", func(doc, _ map[string]any) { delete(doc["hold_triggers"].([]any)[0].(map[string]any), "meaning") }, incomplete},
		{"a row whose to_verify is no list", func(doc, _ map[string]any) { doc["hold_triggers"].([]any)[0].(map[string]any)["to_verify"] = "Verify." }, incomplete},
		{"a row without to_verify", func(doc, _ map[string]any) { delete(doc["hold_triggers"].([]any)[0].(map[string]any), "to_verify") }, incomplete},
		{"a row whose to_verify is null", func(doc, _ map[string]any) { doc["hold_triggers"].([]any)[0].(map[string]any)["to_verify"] = nil }, incomplete},
		{"a hold without triggers", func(doc, hold map[string]any) { delete(hold, "triggers"); doc["hold_triggers"] = []any{} }, noList},
		{"a hold whose triggers is null", func(doc, hold map[string]any) { hold["triggers"] = nil; doc["hold_triggers"] = []any{} }, noList},
		{"an item without holds", func(doc, _ map[string]any) {
			delete(doc["packets"].([]any)[0].(map[string]any), "holds")
			doc["hold_triggers"] = []any{}
		}, noList},
		{"an item whose holds is null", func(doc, _ map[string]any) {
			doc["packets"].([]any)[0].(map[string]any)["holds"] = nil
			doc["hold_triggers"] = []any{}
		}, noList},
	} {
		path := held(tc.edit)
		if _, err := ReadSavedPacket(path, nil); err == nil || err.Error() != tc.want {
			t.Errorf("%s: the review log gives %v, want %q", tc.name, err, tc.want)
		}
		if _, err := ReadSavedRepairOrder(path); err == nil || err.Error() != tc.want {
			t.Errorf("%s: planning gives %v, want %q", tc.name, err, tc.want)
		}
	}
}
