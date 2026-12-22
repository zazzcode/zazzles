package codescan

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/reportversion"
)

// sharedCodeCapture reads a report of the scanner under rule 3, pinned by the
// scanner's TestSharedCodeCapture, so this reader reads real output.
func sharedCodeCapture(t *testing.T, name string) []byte {
	t.Helper()
	file := "findings.json"
	if name == "hostile" {
		// Stored compressed: its strings hold control characters on purpose.
		file += ".gz"
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "scan", "cli", "testdata", "shared-code-capture", "rule3", name, file))
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(file, ".gz") {
		r, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if raw, err = io.ReadAll(r); err != nil {
			t.Fatal(err)
		}
	}
	return raw
}

func readSharedCodeReport(raw []byte) (report, error) {
	r, err := decodeReport(raw, new(budget))
	if err != nil {
		return r, err
	}
	_, err = index(r)
	return r, err
}

func editSharedCode(t *testing.T, raw []byte, change func(report map[string]any)) []byte {
	t.Helper()
	var r map[string]any
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	change(r)
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sharedPlacesOf(r map[string]any) []any {
	return r["shared_code"].(map[string]any)["places"].([]any)
}

func sharedPlaceOfRole(r map[string]any, role string) map[string]any {
	for _, p := range sharedPlacesOf(r) {
		if p.(map[string]any)["role"] == role {
			return p.(map[string]any)
		}
	}
	return nil
}

func resortSharedPlaces(r map[string]any) {
	places := sharedPlacesOf(r)
	count := func(p any, key string) float64 {
		n, _ := p.(map[string]any)["counts"].(map[string]any)[key].(float64) // an edit may take the key away
		return n
	}
	sort.SliceStable(places, func(i, j int) bool {
		for _, keys := range [][]string{{"vulnerable", "exposed"}, {"poor_practice"}, {"review"}, {"entries"}} {
			a, b := 0.0, 0.0
			for _, key := range keys {
				a, b = a+count(places[i], key), b+count(places[j], key)
			}
			if a != b {
				return a > b
			}
		}
		return places[i].(map[string]any)["id"].(string) < places[j].(map[string]any)["id"].(string)
	})
}

// sharedCodeMalformed is the list of the scanner's TestSavedSharedCode: edits
// of the JavaScript capture that the shape checks of both readers reject.
var sharedCodeMalformed = []struct {
	name string
	edit func(r map[string]any)
}{
	{"version zero", func(r map[string]any) { r["shared_code"].(map[string]any)["version"] = 0.0 }},
	{"null places", func(r map[string]any) { r["shared_code"].(map[string]any)["places"] = nil }},
	{"malformed ID", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["id"] = "place:v1:xyz" }},
	{"duplicate ID", func(r map[string]any) {
		p := sharedPlacesOf(r)
		p[1].(map[string]any)["id"] = p[0].(map[string]any)["id"]
	}},
	{"places out of order", func(r map[string]any) {
		p := sharedPlacesOf(r)
		p[0], p[1] = p[1], p[0]
	}},
	{"edited count", func(r map[string]any) {
		c := sharedPlaceOfRole(r, "operation")["counts"].(map[string]any)
		c["protected"] = c["protected"].(float64) + 1
	}},
	{"unknown use", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["entries"].([]any)[0].(map[string]any)["use_ids"] = []any{"candidate:v1:unknown"}
	}},
	{"use under another entry", func(r map[string]any) {
		entries := sharedPlaceOfRole(r, "operation")["entries"].([]any)
		a, b := entries[0].(map[string]any), entries[1].(map[string]any)
		a["use_ids"], b["use_ids"] = b["use_ids"], a["use_ids"]
	}},
	{"unknown entry", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["entries"].([]any)[0].(map[string]any)["entry_id"] = "entry:v1:unknown"
	}},
	{"unsorted entries", func(r map[string]any) {
		entries := sharedPlaceOfRole(r, "operation")["entries"].([]any)
		entries[0], entries[1] = entries[1], entries[0]
	}},
	{"edited statuses", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["entries"].([]any)[0].(map[string]any)["statuses"] = []any{"confirmed_vulnerability"}
	}},
	{"unknown input_source_here", func(r map[string]any) {
		sharedPlaceOfRole(r, "value_step")["entries"].([]any)[0].(map[string]any)["input_source_here"] = "here"
	}},
	{"value step without input_source_here", func(r map[string]any) {
		sharedPlaceOfRole(r, "value_step")["entries"].([]any)[0].(map[string]any)["input_source_here"] = nil
	}},
	{"missing input_source_here", func(r map[string]any) {
		delete(sharedPlaceOfRole(r, "value_step")["entries"].([]any)[0].(map[string]any), "input_source_here")
	}},
	{"operation with input_source_here", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["entries"].([]any)[0].(map[string]any)["input_source_here"] = "inside"
	}},
	{"siblings on an operation", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["siblings_without"] = []any{r["entries"].([]any)[0].(map[string]any)["id"]}
	}},
	{"title on two lines", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["title"] = "first\nsecond" }},
	{"title with a carriage return", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["title"] = "first\rsecond" }},
	{"title with a tab", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["title"] = "first\tsecond" }},
	{"title with a line separator", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["title"] = "first\u2028second" }},
	{"bad digest", func(r map[string]any) { sharedPlaceOfRole(r, "operation")["sha256"] = "123" }},
	{"one entry", func(r map[string]any) {
		p := sharedPlaceOfRole(r, "value_step")
		p["entries"] = p["entries"].([]any)[:1]
		c := p["counts"].(map[string]any)
		c["entries"], c["entries_to_repair"], c["poor_practice"] = 1.0, 1.0, 1.0
		resortSharedPlaces(r)
	}},
	{"unknown role of this rule version", func(r map[string]any) {
		sharedPlaceOfRole(r, "operation")["role"] = "middleware"
	}},
}

// TestReadSharedCode is the Agent half of the reader checks. The intake
// reader accepts the scanner's reports and a report without shared code; it
// rejects each shape case, and a report of another rule gets the scanner's
// message.
func TestReadSharedCode(t *testing.T) {
	raw := sharedCodeCapture(t, "js")
	r, err := readSharedCodeReport(raw)
	if err != nil || r.SharedCode == nil || len(r.SharedCode.Places) == 0 {
		t.Fatalf("scanner capture: %v", err)
	}
	if _, err := readSharedCodeReport(sharedCodeCapture(t, "next")); err != nil {
		t.Fatalf("wrapper capture: %v", err)
	}
	if _, err := readSharedCodeReport(sharedCodeCapture(t, "hostile")); err != nil {
		t.Fatalf("capture of source with hostile text: %v", err)
	}
	older, err := readSharedCodeReport(editSharedCode(t, raw, func(r map[string]any) { delete(r, "shared_code") }))
	if err != nil || older.SharedCode != nil {
		t.Fatalf("older report: %v", err)
	}
	for _, version := range []int{0, 1, 2, 3, 4, 6, 99} {
		other := editSharedCode(t, raw, func(r map[string]any) { r["shared_code"].(map[string]any)["version"] = float64(version) })
		want := "invalid_schema: " + (&reportversion.OtherRuleError{Version: version, Want: reportversion.SharedCodeRule}).Error()
		if _, err := readSharedCodeReport(other); err == nil || err.Error() != want {
			t.Errorf("rule %d: %v, want %q", version, err, want)
		}
	}
	// This reader cannot recompute the list, so an edit that keeps the
	// shape valid passes here; the scanner's reader rejects it.
	retitled := editSharedCode(t, raw, func(r map[string]any) { sharedPlaceOfRole(r, "operation")["title"] = "function other() {" })
	if _, err := readSharedCodeReport(retitled); err != nil {
		t.Fatalf("shape-valid edit rejected: %v", err)
	}
	for _, tc := range sharedCodeMalformed {
		if _, err := readSharedCodeReport(editSharedCode(t, raw, tc.edit)); err == nil {
			t.Errorf("%s accepted", tc.name)
		}
	}
	if _, err := readSharedCodeReport(editSharedCode(t, raw, func(r map[string]any) { r["shared_code"] = nil })); err == nil {
		t.Error("null shared_code accepted")
	}
	listedSibling := editSharedCode(t, sharedCodeCapture(t, "next"), func(r map[string]any) {
		p := sharedPlaceOfRole(r, "wrapper")
		p["siblings_without"] = []any{p["entries"].([]any)[0].(map[string]any)["entry_id"]}
	})
	if _, err := readSharedCodeReport(listedSibling); err == nil {
		t.Error("a sibling that is also listed was accepted")
	}
}

// TestReadReasonWording: the policy reason of a protected SQL record changed
// from "Every request value reaches the database call as data." to "The
// request can only supply a value to the database call." Both wordings are
// saved values and this reader accepts a report with either.
func TestReadReasonWording(t *testing.T) {
	raw := sharedCodeCapture(t, "js")
	const current, older = "The request can only supply a value to the database call.", "Every request value reaches the database call as data."
	if !bytes.Contains(raw, []byte(current)) {
		t.Fatal("the capture does not hold the current reason")
	}
	for _, input := range [][]byte{raw, bytes.ReplaceAll(raw, []byte(current), []byte(older))} {
		if _, err := readSharedCodeReport(input); err != nil {
			t.Fatal(err)
		}
	}
}

// sharedCountEdits are the edits of one place's counts that both readers
// refuse (350.2): the place holds one Exposed, one Poor practice and one
// Review record of three entries, so each edit but the last two keeps the sum
// of the counts or the number of entries correct. The scanner's
// TestSharedCountsSplit applies the same edits.
var sharedCountEdits = []struct {
	name string
	edit func(c map[string]any)
}{
	{"exposed missing", func(c map[string]any) { delete(c, "exposed") }},
	{"a negative count", func(c map[string]any) { c["vulnerable"], c["exposed"] = -1.0, 2.0 }},
	{"vulnerable and exposed swapped", func(c map[string]any) { c["vulnerable"], c["exposed"] = 1.0, 0.0 }},
	{"exposed counted as poor practice", func(c map[string]any) { c["poor_practice"], c["exposed"] = 2.0, 0.0 }},
	{"review counted as a repair", func(c map[string]any) { c["poor_practice"], c["review"], c["entries_to_repair"] = 2.0, 0.0, 3.0 }},
	{"inflated", func(c map[string]any) { c["poor_practice"] = 2.0 }},
	{"the one count of rule 2", func(c map[string]any) {
		c["findings"] = 2.0
		delete(c, "vulnerable")
		delete(c, "exposed")
		delete(c, "poor_practice")
	}},
	{"the entry count of rule 2", func(c map[string]any) {
		c["entries_with_finding"] = c["entries_to_repair"]
		delete(c, "entries_to_repair")
	}},
	{"uses counted as entries to repair", func(c map[string]any) { c["entries_to_repair"] = 3.0 }},
	{"one entry to repair left out", func(c map[string]any) { c["entries_to_repair"] = 1.0 }},
}

// TestSharedCountsSplit is 350.2 for the Agent's reader: it counts each repair
// outcome on its own and the distinct entries to repair, and refuses any
// other counts of a place.
func TestSharedCountsSplit(t *testing.T) {
	exposed := func(edit func(counts map[string]any)) []byte {
		return editSharedCode(t, sharedCodeCapture(t, "cards"), func(r map[string]any) {
			exposeRecord(t, r, likeConfirmed)
			for _, v := range sharedPlacesOf(r) {
				p := v.(map[string]any)
				at := p["location"].(map[string]any)
				if at["file"] != "lib/store.php" || at["start_line"] != 8.0 {
					continue
				}
				counts := p["counts"].(map[string]any)
				want := map[string]any{"entries": 3.0, "entries_to_repair": 2.0, "vulnerable": 0.0, "exposed": 1.0, "poor_practice": 1.0,
					"review": 1.0, "protected": 0.0, "not_applicable": 0.0}
				if !maps.Equal(counts, want) {
					t.Fatalf("the place holds %v, want %v", counts, want)
				}
				edit(counts)
				resortSharedPlaces(r)
				return
			}
			t.Fatal("the capture has no place at lib/store.php line 8")
		})
	}
	if _, err := readSharedCodeReport(exposed(func(map[string]any) {})); err != nil {
		t.Fatal(err)
	}
	for _, tc := range sharedCountEdits {
		if _, err := readSharedCodeReport(exposed(tc.edit)); err == nil || strings.Contains(err.Error(), "saved order") {
			t.Errorf("%s: not refused for its counts: %v", tc.name, err)
		}
	}
}

// TestSharedPlacesOrder is 350.5 for the Agent's reader: it expects the
// scanner's order of places. Two exposures come before one vulnerability, and
// one of each ties and falls to entries and then ID.
func TestSharedPlacesOrder(t *testing.T) {
	order := []savedSharedPlace{
		{ID: "two exposures", Counts: savedSharedCounts{Entries: 2, Exposed: 2}},
		{ID: "one exposure with a poor practice", Counts: savedSharedCounts{Entries: 2, Exposed: 1, PoorPractice: 1}},
		{ID: "one exposure with a review", Counts: savedSharedCounts{Entries: 2, Exposed: 1, Review: 1}},
		{ID: "one exposure of three entries", Counts: savedSharedCounts{Entries: 3, Exposed: 1}},
		{ID: "tie a: one exposure", Counts: savedSharedCounts{Entries: 2, Exposed: 1}},
		{ID: "tie b: one vulnerability", Counts: savedSharedCounts{Entries: 2, Vulnerable: 1}},
		{ID: "many poor practices", Counts: savedSharedCounts{Entries: 9, PoorPractice: 9, Review: 9}},
		{ID: "many reviews", Counts: savedSharedCounts{Entries: 9, Review: 9}},
		{ID: "only protected", Counts: savedSharedCounts{Entries: 9, Protected: 9}},
	}
	for i, a := range order {
		for j, b := range order {
			if got := compareSharedPlaces(a, b); got != cmp.Compare(i, j) {
				t.Errorf("%q beside %q: %d", a.ID, b.ID, got)
			}
		}
	}
	swapped := editSharedCode(t, sharedCodeCapture(t, "cards"), func(r map[string]any) {
		p := sharedPlacesOf(r)
		p[0], p[1] = p[1], p[0]
	})
	if _, err := readSharedCodeReport(swapped); err == nil || !strings.Contains(err.Error(), "not in saved order") {
		t.Errorf("places swapped: %v", err)
	}
}
