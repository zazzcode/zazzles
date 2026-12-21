package cli_test

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// outcomesOf is a counts object of a response.
func outcomesOf(v any) map[string]int {
	out := map[string]int{}
	for key, n := range v.(map[string]any) {
		out[key] = int(n.(float64))
	}
	return out
}

// TestPacketV2Impact is 05.10: the counts of a card cover the whole report
// when its context is cut, the repair order does not depend on the order of
// the records, and a record without a finding type counts under its check.
func TestPacketV2Impact(t *testing.T) {
	t.Parallel()
	shared := builtFunction{"shared", 10, 20}
	entries := repeatRecords(44, builtRecord{line: 12, like: likeReview}, builtRecord{line: 13, like: likeReview}, builtRecord{line: 14, like: likeReview})
	entries[0][0].like = likeReview
	for n, like := range map[int]string{3: likeConfirmed, 4: likePoor, 5: likePoor} {
		entries[n] = []builtRecord{{line: 12, like: like}}
	}
	entries[6] = []builtRecord{{line: 14, like: likeProtected}}
	report := buildReport(t, []builtFunction{shared}, entries)
	dir := writeScanPair(t, scanJSON(t, report), nil)
	doc := askPacketV2(t, dir, "work_ids", workAt(t, dir, report, 13)[0])
	card := tableRows(doc, "cards")[0]
	if want := map[string]int{"vulnerable": 1, "poor_practice": 2, "review": 40, "protected": 1}; card["entries_total"] != 44.0 || !maps.Equal(outcomesOf(card["outcomes"]), want) {
		t.Errorf("the card has %v entries and the outcomes %v", card["entries_total"], card["outcomes"])
	}
	if len(card["entry_sources"].(map[string]any)) != 0 || len(card["problems"].([]any)) != 3 {
		t.Errorf("the card is %v", card)
	}
	worst := map[float64]string{}
	for _, v := range card["problems"].([]any) {
		p := v.(map[string]any)
		worst[p["start_line"].(float64)] = p["worst"].(string)
	}
	if !maps.Equal(worst, map[float64]string{12: "vulnerable", 13: "review", 14: "review"}) {
		t.Errorf("problems by line have the worst outcomes %v", worst)
	}
	if row := tableRows(doc, "repair_order")[0]; row["repair_rank"] != 1.0 || row["worst"] != "vulnerable" || row["entries_active"] != 43.0 || row["entries_total"] != 44.0 {
		t.Errorf("the repair row is %v", row)
	}

	// A full roster beside a selected record: the totals stay.
	wide := buildReport(t, []builtFunction{shared}, repeatRecords(300, builtRecord{line: 12, like: likeReview}, builtRecord{line: 14, like: likePoor}))
	dir = writeScanPair(t, scanJSON(t, wide), nil)
	work := workAt(t, dir, wide, 12)
	doc = askPacketV2(t, dir, "work_ids", work[0], work[299])
	card = tableRows(doc, "cards")[0]
	if doc["context_complete"] != false || card["entries_total"] != 300.0 || card["entries_omitted"].(float64) == 0 || outcomesOf(card["outcomes"])["poor_practice"] != 300 {
		t.Errorf("a cut card has %v entries, %v omitted, outcomes %v, complete %v", card["entries_total"], card["entries_omitted"], card["outcomes"], doc["context_complete"])
	}
	for _, v := range card["problems"].([]any) {
		if v.(map[string]any)["records"] != 300.0 {
			t.Errorf("a problem counts %v records, not 300", v.(map[string]any)["records"])
		}
	}

	// The same records in another order give the same items in the same order.
	report = decodeSaved(t, sharedCodeCaptureBytes(t, cardRuleFolder+"/cards"))
	order := func(report map[string]any) []byte {
		dir := writeScanPair(t, scanJSON(t, report), nil)
		ids := []string{}
		for _, row := range tableRows(askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...), "repair_order") {
			ids = append(ids, row["kind"].(string)+row["id"].(string))
		}
		return scanJSON(t, ids)
	}
	want := order(report)
	slices.Reverse(report["findings"].([]any))
	slices.Reverse(report["uses"].([]any))
	if got := order(report); string(got) != string(want) {
		t.Errorf("the repair order follows the order of the records:\n%s\n%s", want, got)
	}

	// Without a finding type the declared check names the problem.
	untyped := builtRecord{line: 12, like: likeReview, change: func(_, finding map[string]any) { finding["type_ids"] = []any{} }}
	report = buildReport(t, []builtFunction{shared}, repeatRecords(2, untyped))
	dir = writeScanPair(t, scanJSON(t, report), nil)
	doc = askPacketV2(t, dir, "card_ids", shared.cardID())
	problem := tableRows(doc, "cards")[0]["problems"].([]any)[0].(map[string]any)
	start := 12*builtLineBytes + 100
	if key := scanmeaning.ProblemKey(builtFile, start, start+60, "sql_query", nil); problem["type"] != "sql_query" || problem["key"] != key {
		t.Errorf("a record without a type has the problem %v, not the key %s", problem, key)
	}
}

// TestPacketV2Exposure is 350.7 for the Agent: one operation, an entry with an
// exposure and a poor practice and an entry with a vulnerability, beside
// Review callers. The intake, the index and the packet agree by unit, also
// when the packet cuts the list of callers.
func TestPacketV2Exposure(t *testing.T) {
	t.Parallel()
	shared := builtFunction{"shared", 10, 20}
	exposure := builtRecord{line: 12, like: likePoor, change: exposed}
	for _, reviews := range []int{0, 298} {
		entries := append([][]builtRecord{{exposure, {line: 12, like: likePoor}}, {{line: 12, like: likeConfirmed}}},
			repeatRecords(reviews, builtRecord{line: 12, like: likeReview})...)
		report := buildReport(t, []builtFunction{shared}, entries)
		dir := writeScanPair(t, scanJSON(t, report), nil)
		counts := runScanInspect(t, intakeRequest(dir), 0)["counts"].(map[string]any)
		saved := map[string]int{"confirmed_vulnerability": 1, "confirmed_data_exposure": 1, "poor_practice": 1}
		outcomes := map[string]int{"vulnerable": 1, "exposed": 1}
		if reviews > 0 {
			saved["needs_review"], outcomes["review"] = reviews, reviews
		}
		if counts["repair"] != 3.0 || counts["investigate"] != float64(reviews) || !maps.Equal(outcomesOf(counts["findings_by_status"]), saved) {
			t.Errorf("%d reviews: the intake counts %v", reviews, counts)
		}
		// The index counts the one problem by its worst outcome.
		line := tableRows(runScanIndex(t, indexRequestOf(intakeRequest(dir), "card"), 0), "lines")[0]
		if line["worst"] != "vulnerable" || line["vulnerable"] != 1.0 || line["exposed"] != 0.0 || line["poor_practice"] != 0.0 || line["review"] != 0.0 {
			t.Errorf("%d reviews: the index line is %v", reviews, line)
		}
		// The packet counts entries by each entry's own worst outcome.
		doc := askPacketV2(t, dir, "work_ids", workAt(t, dir, report, 12)[0])
		card := tableRows(doc, "cards")[0]
		if !maps.Equal(outcomesOf(card["outcomes"]), outcomes) || card["entries_total"] != float64(2+reviews) || (card["entries_omitted"] != 0.0) != (reviews > 0) {
			t.Errorf("%d reviews: the card has the outcomes %v, %v entries, %v omitted", reviews, card["outcomes"], card["entries_total"], card["entries_omitted"])
		}
		if problem := card["problems"].([]any)[0].(map[string]any); problem["worst"] != "vulnerable" || problem["records"] != float64(3+reviews) {
			t.Errorf("%d reviews: the problem is %v", reviews, problem)
		}
	}

	// Alone, an exposure is its own worst outcome and an item to repair.
	report := buildReport(t, []builtFunction{shared}, [][]builtRecord{{exposure}, {exposure}})
	dir := writeScanPair(t, scanJSON(t, report), nil)
	line := tableRows(runScanIndex(t, indexRequestOf(intakeRequest(dir), "card"), 0), "lines")[0]
	doc := askPacketV2(t, dir, "card_ids", shared.cardID())
	row := tableRows(doc, "repair_order")[0]
	if line["worst"] != "exposed" || line["exposed"] != 1.0 || line["vulnerable"] != 0.0 || line["entries_active"] != 2.0 ||
		row["worst"] != "exposed" || row["entries_active"] != 2.0 || !maps.Equal(outcomesOf(tableRows(doc, "cards")[0]["outcomes"]), map[string]int{"exposed": 2}) {
		t.Errorf("exposures alone give the line %v and the row %v", line, row)
	}

	// On equal reach a vulnerability and an exposure tie, so the item ID
	// decides, and both come before a poor practice.
	first, second, third := builtFunction{"first", 10, 20}, builtFunction{"second", 30, 40}, builtFunction{"third", 50, 60}
	for _, swap := range []bool{false, true} {
		a, b := builtRecord{line: 32, like: likePoor, change: exposed}, builtRecord{line: 52, like: likeConfirmed}
		if swap {
			a.line, b.line = b.line, a.line
		}
		report := buildReport(t, []builtFunction{first, second, third}, repeatRecords(2, builtRecord{line: 12, like: likePoor}, a, b))
		dir := writeScanPair(t, scanJSON(t, report), nil)
		var ids []string
		for _, line := range tableRows(runScanIndex(t, indexRequestOf(intakeRequest(dir), "card"), 0), "lines") {
			ids = append(ids, line["id"].(string))
		}
		tied := []string{second.cardID(), third.cardID()}
		slices.Sort(tied)
		if !slices.Equal(ids, append(tied, first.cardID())) {
			t.Errorf("swapped %v: the cards stand in the order %v", swap, ids)
		}
	}
}

// TestPacketV2ExposureReduction is 350.5 for the two reductions of a packet:
// an entry behind a card counts once by its worst outcome over the card's
// problems, and an entry at a place once by its worst outcome over its
// records there. A vulnerability stands for an entry that also has an
// exposure, whichever of the two comes first.
func TestPacketV2ExposureReduction(t *testing.T) {
	t.Parallel()
	shared := builtFunction{"shared", 10, 20}
	exposure := func(line int) builtRecord { return builtRecord{line: line, like: likePoor, change: exposed} }
	confirmed := func(line int) builtRecord { return builtRecord{line: line, like: likeConfirmed} }

	// Two problems of one card, each entry with one of each.
	report := buildReport(t, []builtFunction{shared}, [][]builtRecord{{exposure(12), confirmed(14)}, {confirmed(12), exposure(14)}})
	dir := writeScanPair(t, scanJSON(t, report), nil)
	doc := askPacketV2(t, dir, "card_ids", shared.cardID())
	card := tableRows(doc, "cards")[0]
	if want := map[string]int{"vulnerable": 2}; !maps.Equal(outcomesOf(card["outcomes"]), want) || len(card["problems"].([]any)) != 2 {
		t.Errorf("the card counts its entries as %v over %d problems, not %v", card["outcomes"], len(card["problems"].([]any)), want)
	}
	for _, place := range tableRows(doc, "places") {
		if want := map[string]int{"vulnerable": 1, "exposed": 1}; !maps.Equal(outcomesOf(place["outcomes"]), want) || !maps.Equal(outcomesOf(place["records_by_outcome"]), want) {
			t.Errorf("a place with one record of each entry counts %v and %v", place["outcomes"], place["records_by_outcome"])
		}
	}

	// Two records of each entry at one place, in both orders.
	report = buildReport(t, []builtFunction{shared}, [][]builtRecord{{confirmed(12), exposure(12)}, {exposure(12), confirmed(12)}})
	dir = writeScanPair(t, scanJSON(t, report), nil)
	doc = askPacketV2(t, dir, "card_ids", shared.cardID())
	place := tableRows(doc, "places")[0]
	if !maps.Equal(outcomesOf(place["outcomes"]), map[string]int{"vulnerable": 2}) || !maps.Equal(outcomesOf(place["records_by_outcome"]), map[string]int{"vulnerable": 2, "exposed": 2}) {
		t.Errorf("the place counts its entries as %v and its records as %v", place["outcomes"], place["records_by_outcome"])
	}
	if card := tableRows(doc, "cards")[0]; !maps.Equal(outcomesOf(card["outcomes"]), map[string]int{"vulnerable": 2}) {
		t.Errorf("the card of that place counts its entries as %v", card["outcomes"])
	}
}

// TestPacketV2RepairList is 05.12 with 350.26: the three kinds with their
// nulls, in the repair order of the contract, each work ID once, for every
// saved capture. Repairs come first, Vulnerable and Exposed together before
// Poor practice, a known impact before an unknown one, more affected entries
// first, then setting, card and route, then ID; Review and the rest follow
// by outcome, kind and ID.
func TestPacketV2RepairList(t *testing.T) {
	t.Parallel()
	for name, dir := range noLossCaptures(t) {
		work := sortedValues(intakeWorkIDs(t, dir))
		if len(work) == 0 {
			continue
		}
		rank := map[string]int{"setting": 0, "card": 1, "route": 2}
		rows := tableRows(askPacketV2(t, dir, "work_ids", work[:min(len(work), 256)]...), "repair_order")
		urgency := map[string]int{"vulnerable": 0, "exposed": 0, "poor_practice": 1, "review": 2, "protected": 3, "not_applicable": 4}
		compare := func(a, b map[string]any) int {
			ua, ub := urgency[a["worst"].(string)], urgency[b["worst"].(string)]
			if c := cmp.Compare(ua, ub); c != 0 {
				return c
			}
			if ua <= 1 {
				ia, ka := a["impact_entries"].(float64)
				ib, kb := b["impact_entries"].(float64)
				if ka != kb {
					if ka {
						return -1
					}
					return 1
				}
				if c := cmp.Compare(ib, ia); c != 0 {
					return c
				}
			}
			return cmp.Or(rank[a["kind"].(string)]-rank[b["kind"].(string)], cmp.Compare(a["id"].(string), b["id"].(string)))
		}
		if !slices.IsSortedFunc(rows, compare) {
			t.Errorf("%s: repair_order is not in repair order", name)
		}
		for n, row := range rows {
			if len(work) <= 256 && row["repair_rank"] != float64(n+1) {
				t.Errorf("%s: row %d of the whole report has the rank %v", name, n, row["repair_rank"])
			}
			if (row["entries_total"] == nil) && row["kind"] != "setting" {
				t.Errorf("%s: a %v has no count", name, row["kind"])
			}
		}
	}

	// A single mount stays at its entry, also where two entries reach its
	// place, and a setting without a recorded reach is an item of its own.
	dir := writeScanPair(t, settingCapture(t, "php-rangeless"), nil)
	doc := askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...)
	unknown := 0
	for _, g := range tableRows(doc, "setting_groups") {
		if g["kind"] == "unknown" {
			unknown++
			if g["entries_total"] != nil || g["records"] != 1.0 {
				t.Errorf("a setting without a recorded reach is %v", g)
			}
		}
	}
	rangeless := map[any]bool{}
	for _, p := range tableRows(doc, "packets") {
		if p["setting_scope"] != nil && p["problem_key"] == nil {
			rangeless[p["home"].(map[string]any)["setting_id"]] = true
		}
	}
	// The same mount in the file of two entries is each entry's own item.
	report := decodeSaved(t, settingCapture(t, "php"))
	mounts := mountForTwoEntries(t, report)
	dir = writeScanPair(t, scanJSON(t, report), nil)
	doc = askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...)
	homes := rowsBy(doc, "packets", "use_id")
	var mounted any
	for _, v := range report["uses"].([]any) {
		if u := v.(map[string]any); mounts[u["id"].(string)] != "" {
			mounted = u["configuration"].(map[string]any)["scope"]
		}
	}
	for use, entry := range mounts {
		home := homes[use]["home"].(map[string]any)
		if home["kind"] != "route" || home["entry_id"] != entry || home["card_id"] != nil {
			t.Errorf("a single mount of %s has the home %v", entry, home)
		}
		if scope, _ := homes[use]["setting_scope"].(map[string]any); scope["kind"] != "entry" || scope["qualifier"] != mounted {
			t.Errorf("a single mount of %s has the scope %v, not %v", entry, scope, mounted)
		}
	}
	if unknown != 3 || len(rangeless) != 2 {
		t.Errorf("%d settings without a recorded reach, not 3; %d items for the 2 without a range", unknown, len(rangeless))
	}
}

// TestPacketV2Limits is 05.5 at the command: 256 selected records of one
// place and the place's other callers at and over a roster's limit.
func TestPacketV2Limits(t *testing.T) {
	skipUnderRace(t)
	t.Parallel()
	one := builtRecord{line: 12, like: likeReview}
	for _, tc := range []struct {
		pages             int
		listed, omitted   float64
		complete          bool
		selected, entries int
	}{
		{129, 129, 0, true, 1, 129},
		{130, 129, 1, false, 1, 129},
		{384, 384, 0, true, 256, 384},
		{385, 384, 1, false, 256, 384},
	} {
		report := buildReport(t, nil, repeatRecords(tc.pages, one))
		dir := writeScanPair(t, scanJSON(t, report), nil)
		work := sortedValues(intakeWorkIDs(t, dir))
		// The last records are selected, past any cutoff.
		doc := askPacketV2(t, dir, "work_ids", work[len(work)-tc.selected:]...)
		place := tableRows(doc, "places")[0]
		peers := doc["packets"].([]any)[0].(map[string]any)["same_operation_omitted"]
		if float64(len(indexList(place["members"]))) != tc.listed || place["members_omitted"] != tc.omitted || len(tableRows(doc, "entries")) != tc.entries {
			t.Errorf("%d pages, %d selected: %d members, %v omitted, %d entries", tc.pages, tc.selected, len(indexList(place["members"])), place["members_omitted"], len(tableRows(doc, "entries")))
		}
		// The site lists every record that the place brought, so it leaves out no other.
		if site := tableRows(doc, "sites")[0]; float64(len(indexList(site["members"]))) != tc.listed || site["members_omitted"] != tc.omitted || peers != tc.omitted {
			t.Errorf("%d pages: the site lists %d records and leaves out %v, the item %v", tc.pages, len(indexList(site["members"])), site["members_omitted"], peers)
		}
		if doc["context_complete"] != tc.complete {
			t.Errorf("%d pages: context_complete is %v, not %v", tc.pages, doc["context_complete"], tc.complete)
		}
	}

	// Two records of 65 pages and no more: nothing is left out.
	report := buildReport(t, nil, repeatRecords(65, one))
	dir := writeScanPair(t, scanJSON(t, report), nil)
	if doc := askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))[0]); doc["context_complete"] != true {
		t.Error("65 callers of one place are cut")
	}
}

// TestPacketV2Held is the held capture of 05.5. It needs no large report, so it also
// runs under the race detector.
func TestPacketV2Held(t *testing.T) {
	t.Parallel()
	held := scanFixtureBinding(t, "before")
	work := sortedValues(intakeWorkIDs(t, held["bundle_dir"].(string)))
	held["repository_id"] = "other-repository"
	if doc := runPacketV2(t, packetV2Request(held, "work_ids", work...), 2); doc["binding"] != "held" || len(tableRows(doc, "packets")) != len(work) {
		t.Errorf("a held capture gives %v with %d items", doc["binding"], len(tableRows(doc, "packets")))
	}
}

// TestPacketV2ProtectionPerClaim is 05.11: each record gives the answer of
// its own check for its own claim, read by scanmeaning, and the access line
// of their entry stands once without an answer.
func TestPacketV2ProtectionPerClaim(t *testing.T) {
	t.Parallel()
	word := func(protection string) func(use, finding map[string]any) {
		return func(use, _ map[string]any) { use["assessment"].(map[string]any)["protection"] = protection }
	}
	type want struct {
		answer, source string
		with           bool
		saved          any
	}
	cases := []struct {
		name   string
		record builtRecord
		want   want
	}{
		{"judged sufficient, Protected", builtRecord{like: likeProtected}, want{"protects", "model", false, "sufficient"}},
		{"judged sufficient, Poor practice by a rule", builtRecord{like: likePoor}, want{"protects", "model", true, "sufficient"}},
		{"judged insufficient, Confirmed vulnerability", builtRecord{like: likeConfirmed}, want{"does_not_protect", "model", false, "insufficient"}},
		{"not judged", builtRecord{like: likeReview}, want{"not_judged", "", false, "uncertain"}},
		{"unknown word", builtRecord{like: likeConfirmed, change: word("partly")}, want{"not_judged", "model", false, "partly"}},
		{"saved as vulnerable", builtRecord{like: likeConfirmed, change: word("vulnerable")}, want{"does_not_protect", "model", false, "vulnerable"}},
		{"failed request", builtRecord{like: likeReview, change: func(use, finding map[string]any) {
			use["assessment"] = map[string]any{"status": "failed", "protection": "uncertain", "finding_status": "needs_evidence", "reason": "The request failed."}
			finding["assessment_state"] = "failed"
		}}, want{"not_judged", "", false, "uncertain"}},
		{"other claim at the first record's line", builtRecord{like: likeOutput, change: word("insufficient")}, want{"does_not_protect", "model", false, "insufficient"}},
		{"Protected without a request", builtRecord{like: likeOutput, change: encodedOutput}, want{"protects", "without_model_request", false, nil}},
	}
	records := make([]builtRecord, len(cases))
	for n, tc := range cases {
		records[n] = tc.record
		records[n].line = 100 + n
	}
	records[len(cases)-2].line = 100
	report := buildReport(t, nil, [][]builtRecord{records})
	// One access source runs for the page of all of these records.
	span := map[string]any{"file": "p0000.php", "start_line": 2, "end_line": 2, "start_byte": 30, "end_byte": 50}
	report["entries"].([]any)[0].(map[string]any)["access"] = map[string]any{"authentication": "required",
		"sources": []any{map[string]any{"kind": "access_middleware", "text": "require_login();", "span": span, "sha256": builtPageSHA}}}
	dir := writeScanPair(t, scanJSON(t, report), nil)
	doc := askPacketV2(t, dir, "entry_ids", builtEntryID(0))
	packets := rowsBy(doc, "packets", "use_id")
	for n, tc := range cases {
		p := packets[builtUseID(0, n)]
		if got := (want{p["protection_answer"].(string), textOf(p["answer_source"]), p["answer_with_status"].(bool), p["saved_protection"]}); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
	lines := tableRows(doc, "protections")
	if len(lines) != 1 || lines[0]["kind"] != "access_middleware" || lines[0]["label"] != "require_login();" || len(stringList(lines[0]["work_ids"])) != len(cases) {
		t.Fatalf("the access line is %v", lines)
	}
	if _, ok := lines[0]["protection_answer"]; ok {
		t.Error("a line has an answer")
	}

	// A function entry whose own check is enough, or not enough: the status
	// differs in meaning, so it goes with the answer.
	for _, tc := range []struct{ status, saved, answer string }{
		{"needs_evidence", "sufficient", "protects"}, {"not_applicable", "insufficient", "does_not_protect"},
	} {
		report := decodeSaved(t, functionCapture(t, "py", false))
		id := ""
		for _, v := range report["uses"].([]any) {
			use := v.(map[string]any)
			a := use["assessment"].(map[string]any)
			if gaps, _ := a["blocking_gaps"].([]any); a["status"] == "completed" && len(gaps) == 1 && gaps[0].(map[string]any)["kind"] == "function_origin_unread" {
				id, a["protection"], a["finding_status"] = use["id"].(string), tc.saved, tc.status
			}
		}
		for _, v := range report["findings"].([]any) {
			if f := v.(map[string]any); f["use_id"] == id {
				f["status"] = tc.status
				if tc.status == "not_applicable" {
					f["strategy"] = noRepair()
				}
				for _, v := range report["uses"].([]any) {
					if use := v.(map[string]any); use["id"] == id {
						restateProtectionAnswer(use, f)
					}
				}
			}
		}
		dir := writeScanPair(t, scanJSON(t, report), nil)
		p := rowsBy(askPacketV2(t, dir, "work_ids", sortedValues(intakeWorkIDs(t, dir))...), "packets", "use_id")[id]
		if p["protection_answer"] != tc.answer || p["answer_with_status"] != true || p["status_from_assessment"] != true || p["status"] != tc.status {
			t.Errorf("a function entry held as %s gives %v, with its status %v", tc.status, p["protection_answer"], p["answer_with_status"])
		}
	}

	// The saved captures hold what a judge and the scanner write: every row
	// of them is the result of scanmeaning on its saved values.
	for name, dir := range noLossCaptures(t) {
		_, report := savedScanObject(t, dir, "findings.json")
		uses := map[string]map[string]any{}
		for _, v := range report["uses"].([]any) {
			uses[v.(map[string]any)["id"].(string)] = v.(map[string]any)
		}
		records := map[string]string{}
		for _, v := range report["findings"].([]any) {
			records[v.(map[string]any)["use_id"].(string)] = v.(map[string]any)["record_type"].(string)
		}
		work := sortedValues(intakeWorkIDs(t, dir))
		if len(work) == 0 {
			continue
		}
		for _, m := range tableRows(askPacketV2(t, dir, "work_ids", work[:min(len(work), 256)]...), "members") {
			id := m["use_id"].(string)
			a := uses[id]["assessment"].(map[string]any)
			answer, source := scanmeaning.ProtectionAnswer(textOf(a["status"]), textOf(a["protection"]), scanmeaning.OutcomeOf(records[id], m["status"].(string)))
			if m["protection_answer"] != answer || textOf(m["answer_source"]) != source || textOf(m["saved_protection"]) != textOf(a["protection"]) {
				t.Errorf("%s %s: %v from %v, saved %v; want %s from %s", name, id, m["protection_answer"], m["answer_source"], m["saved_protection"], answer, source)
			}
			// The row derives its answer and agrees with the one the capture saves.
			if saved, ok := a["protection_answer"]; !ok || m["protection_answer"] != saved {
				t.Errorf("%s %s: row answer %v, saved %v (present %v)", name, id, m["protection_answer"], saved, ok)
			}
		}
	}
}

// noRepair is the saved strategy of a status that needs no repair.
func noRepair() map[string]any {
	return map[string]any{"primary": nil, "also": []any{}, "established": false, "basis": nil, "matched": map[string]any{}, "reason": "no_repair_for_status"}
}

// encodedOutput makes an output record one that the scanner settled as
// Protected without a request: every path is encoded for a known context.
func encodedOutput(use, finding map[string]any) {
	use["assessment"] = map[string]any{"status": "not_run"}
	xss := use["xss"].(map[string]any)
	xss["protection"], xss["origin_resolved"] = "encoded", true
	for _, v := range xss["paths"].([]any) {
		v.(map[string]any)["protection"] = "encoded"
	}
	finding["status"], finding["record_type"], finding["assessment_state"], finding["strategy"] = "protected_for_claim", "protection", "not_run", noRepair()
}

// mountForTwoEntries narrows one setting to its own entry and repeats it for
// another entry, and returns the entry of each of the two uses.
func mountForTwoEntries(t *testing.T, report map[string]any) map[string]string {
	t.Helper()
	uses, findings := report["uses"].([]any), report["findings"].([]any)
	var use, other, finding map[string]any
	for _, v := range uses {
		if u := v.(map[string]any); use == nil && u["configuration"] != nil {
			use = u
		}
	}
	for _, v := range uses {
		if u := v.(map[string]any); other == nil && u["entry_id"] != use["entry_id"] {
			other = u
		}
	}
	for _, v := range findings {
		if f := v.(map[string]any); f["use_id"] == use["id"] {
			finding = f
		}
	}
	if use == nil || other == nil || finding == nil {
		t.Fatal("the capture has no setting beside another entry")
	}
	use["setting_scope"] = map[string]any{"kind": "entry", "entry_ids": []any{use["entry_id"]}}
	second := builtUseID(9, 9)
	replace := strings.NewReplacer(use["id"].(string), second, use["entry_id"].(string), other["entry_id"].(string),
		use["invocation_context_id"].(string), other["invocation_context_id"].(string))
	report["uses"] = append(uses, decodeSaved(t, []byte(replace.Replace(string(scanJSON(t, use))))))
	report["findings"] = append(findings, decodeSaved(t, []byte(replace.Replace(string(scanJSON(t, finding))))))
	return map[string]string{use["id"].(string): use["entry_id"].(string), second: other["entry_id"].(string)}
}
