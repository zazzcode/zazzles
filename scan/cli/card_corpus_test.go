package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// cardCorpusFile is the shared corpus of saved cards: changes of the rule 3
// captures that both saved-report readers accept or refuse. The scanner's
// analysis tests, the Agent's codescan tests and its scan-inspect and
// scan-packet commands read it.
const cardCorpusFile = "testdata/shared-code-capture/rule3/cards/mutations.json"

// cardCase is one change of a capture, written as the members of shared_code
// it sets or deletes, so that every reader applies it the same way without
// knowing what it means. Strip deletes shared_code; budget repeats the first
// place ID of the first card 1,000,001 times. Rescan marks an invalid case
// that is a report of another rule: both readers ask for a rescan. Every
// other invalid case is malformed and gets no rescan message.
type cardCase struct {
	Name    string         `json:"name"`
	Capture string         `json:"capture"`
	Strip   bool           `json:"strip,omitempty"`
	Set     map[string]any `json:"set,omitempty"`
	Delete  []string       `json:"delete,omitempty"`
	Budget  bool           `json:"budget,omitempty"`
	Rescan  bool           `json:"rescan,omitempty"`
}

type cardCorpus struct {
	Note    string     `json:"note"`
	Valid   []cardCase `json:"valid"`
	Invalid []cardCase `json:"invalid"`
}

// cardEdit is a change of one capture's shared_code object.
type cardEdit struct {
	name, capture string
	edit          func(t *testing.T, s map[string]any)
}

// The cards capture holds one function card with the two lookup lines of
// lib/store.php, one function card with the quiet line of lib/count.php, one
// card without a function for the top-level line of lib/banner.php and the
// included page of lib/footer.php.
var cardValid = []cardEdit{
	{"rule 3 capture", "rule3/cards", nil},
	{"no shared place: empty cards and included pages", "rule3/js-route", nil},
	{"rule 3 capture with value steps", "rule3/js", nil},
	{"report without shared code", "rule3/cards", nil},
}

var cardInvalid = []cardEdit{
	{"cards missing under rule 3", "rule3/cards", func(t *testing.T, s map[string]any) { delete(s, "cards") }},
	{"included pages missing under rule 3", "rule3/cards", func(t *testing.T, s map[string]any) { delete(s, "included_pages") }},
	{"null cards", "rule3/cards", func(t *testing.T, s map[string]any) { s["cards"] = nil }},
	{"empty card index on a body with shared operations", "rule3/js", func(t *testing.T, s map[string]any) {
		s["cards"], s["included_pages"] = []any{}, []any{}
	}},
	{"card of the quiet line removed", "rule3/cards", func(t *testing.T, s map[string]any) {
		cardRemove(t, s, cardOf(t, s, "lib/count.php"))
	}},
	{"place on two cards", "rule3/cards", func(t *testing.T, s map[string]any) {
		c := cardOf(t, s, "lib/store.php")
		c["place_ids"] = cardSorted(append(c["place_ids"].([]any), cardPlace(t, s, "lib/banner.php", 0)["id"]))
	}},
	{"function card split in two", "rule3/cards", func(t *testing.T, s map[string]any) {
		c := cardOf(t, s, "lib/store.php")
		ids := c["place_ids"].([]any)
		c["place_ids"] = ids[:1]
		cardAdd(s, "", ids[1].(string))
	}},
	{"two functions merged", "rule3/cards", func(t *testing.T, s map[string]any) {
		quiet := cardOf(t, s, "lib/count.php")
		c := cardOf(t, s, "lib/store.php")
		c["place_ids"] = cardSorted(append(c["place_ids"].([]any), quiet["place_ids"].([]any)...))
		cardRemove(t, s, quiet)
	}},
	{"card place moved to an included page", "rule3/cards", func(t *testing.T, s map[string]any) {
		place := cardPlace(t, s, "lib/banner.php", 0)
		cardRemove(t, s, cardOf(t, s, "lib/banner.php"))
		entries := place["entries"].([]any)
		cardAddPage(s, place["id"].(string), entries[0].(map[string]any)["entry_id"].(string), entries[1].(map[string]any)["entry_id"].(string))
	}},
	{"included page turned into a card", "rule3/cards", func(t *testing.T, s map[string]any) {
		page := s["included_pages"].([]any)[0].(map[string]any)
		s["included_pages"] = []any{}
		cardAdd(s, "", page["place_id"].(string))
	}},
	{"owner and direct entry swapped", "rule3/cards", func(t *testing.T, s map[string]any) {
		page := s["included_pages"].([]any)[0].(map[string]any)
		page["owner_entry_id"], page["direct_entry_id"] = page["direct_entry_id"], page["owner_entry_id"]
	}},
	{"card for a wrapper", "rule3/next", func(t *testing.T, s map[string]any) {
		for _, p := range s["places"].([]any) {
			if p.(map[string]any)["role"] == analysis.SharedRoleWrapper {
				cardAdd(s, "", p.(map[string]any)["id"].(string))
				return
			}
		}
		t.Fatal("no wrapper place")
	}},
	{"forged card ID", "rule3/cards", func(t *testing.T, s map[string]any) {
		c := cardOf(t, s, "lib/count.php")
		id := c["id"].(string)
		c["id"] = id[:len(id)-1] + map[bool]string{true: "1", false: "0"}[strings.HasSuffix(id, "0")]
		cardResortCards(s)
	}},
	{"unknown function", "rule3/cards", func(t *testing.T, s map[string]any) {
		c := cardOf(t, s, "lib/count.php")
		c["function_id"] = "fn:v1:" + strings.Repeat("0", 64)
		c["id"] = analysis.CardID(c["function_id"].(string), "")
		cardResortCards(s)
	}},
	{"function of another card", "rule3/cards", func(t *testing.T, s map[string]any) {
		c := cardOf(t, s, "lib/count.php")
		c["function_id"] = cardOf(t, s, "lib/store.php")["function_id"]
		c["id"] = analysis.CardID(c["function_id"].(string), "")
		cardResortCards(s)
	}},
	{"card without its function", "rule3/cards", func(t *testing.T, s map[string]any) {
		c := cardOf(t, s, "lib/count.php")
		delete(c, "function_id")
		c["id"] = analysis.CardID("", c["place_ids"].([]any)[0].(string))
		cardResortCards(s)
	}},
	{"cards out of order", "rule3/cards", func(t *testing.T, s map[string]any) { slices.Reverse(s["cards"].([]any)) }},
	{"place repeated on its card", "rule3/cards", func(t *testing.T, s map[string]any) {
		c := cardOf(t, s, "lib/count.php")
		c["place_ids"] = append(c["place_ids"].([]any), c["place_ids"].([]any)[0])
	}},
	{"eligible place and its card removed", "rule3/cards", func(t *testing.T, s map[string]any) {
		cardRemovePlace(t, s, cardOf(t, s, "lib/banner.php"))
	}},
	{"quiet-only place and its card removed", "rule3/cards", func(t *testing.T, s map[string]any) {
		cardRemovePlace(t, s, cardOf(t, s, "lib/count.php"))
	}},
	{"third entry on an included page place", "rule3/cards", func(t *testing.T, s map[string]any) {
		// Another entry's use of another place, listed under the page place.
		p := cardPlace(t, s, "lib/footer.php", 0)
		other := cardPlace(t, s, "lib/count.php", 0)["entries"].([]any)[0].(map[string]any)
		entries := append(p["entries"].([]any), cardDeepCopy(t, other))
		sort.SliceStable(entries, func(i, j int) bool {
			return entries[i].(map[string]any)["entry_id"].(string) < entries[j].(map[string]any)["entry_id"].(string)
		})
		p["entries"] = entries
		counts := p["counts"].(map[string]any)
		counts["entries"] = float64(len(entries))
		counts["protected"] = counts["protected"].(float64) + 1
		cardResortPlaces(s)
	}},
	{"use removed from an eligible place, counts corrected", "rule3/cards", func(t *testing.T, s map[string]any) {
		p := cardPlace(t, s, "lib/store.php", 8)
		entries := p["entries"].([]any)
		p["entries"] = entries[1:]
		counts := p["counts"].(map[string]any)
		counts["entries"] = float64(len(entries) - 1)
		for _, status := range entries[0].(map[string]any)["statuses"].([]any) {
			o, _, _ := scanmeaning.FinalStatus(status.(string))
			counts[o.Key()] = counts[o.Key()].(float64) - 1
			if o.Repair() {
				counts["entries_to_repair"] = counts["entries_to_repair"].(float64) - 1
			}
		}
		cardResortPlaces(s)
	}},
	// The counts of lib/store.php line 8, one Confirmed vulnerability, one Poor practice and
	// one Review record of three entries (350.2).
	{"exposed count missing", "rule3/cards", cardCounts(func(c map[string]any) { delete(c, "exposed") })},
	{"negative count", "rule3/cards", cardCounts(func(c map[string]any) { c["vulnerable"], c["exposed"] = 2, -1 })},
	{"vulnerable and exposed swapped", "rule3/cards", cardCounts(func(c map[string]any) { c["vulnerable"], c["exposed"] = 0, 1 })},
	{"vulnerable counted as poor practice", "rule3/cards", cardCounts(func(c map[string]any) { c["vulnerable"], c["poor_practice"] = 0, 2 })},
	{"inflated count", "rule3/cards", cardCounts(func(c map[string]any) { c["exposed"] = 1 })},
	{"entries to repair counted as records", "rule3/cards", cardCounts(func(c map[string]any) { c["entries_to_repair"] = 3 })},
	{"the counts of rule 2 under rule 3", "rule3/cards", cardCounts(func(c map[string]any) {
		c["findings"], c["entries_with_finding"] = 2, 2
		for _, key := range []string{"vulnerable", "exposed", "poor_practice", "entries_to_repair"} {
			delete(c, key)
		}
	})},
	// Rule 3 never saves the combined numbers of rule 2: a report that holds
	// one beside its own eight counts is malformed, whatever the number.
	{"combined findings count beside the counts of rule 3", "rule3/cards", cardCounts(func(c map[string]any) { c["findings"] = 2 })},
	{"entries with a finding beside the counts of rule 3", "rule3/cards", cardCounts(func(c map[string]any) { c["entries_with_finding"] = 2 })},
	{"member that no rule names in the counts", "rule3/cards", cardCounts(func(c map[string]any) { c["open"] = 0 })},
	{"shared code without a rule number", "rule3/cards", func(t *testing.T, s map[string]any) { delete(s, "version") }},
	{"null rule number", "rule3/cards", func(t *testing.T, s map[string]any) { s["version"] = nil }},
	{"places in the order of one findings count", "rule3/cards", func(t *testing.T, s map[string]any) {
		p := s["places"].([]any)
		if counts := p[1].(map[string]any)["counts"].(map[string]any); counts["vulnerable"] != 0.0 || counts["poor_practice"] != 3.0 {
			t.Fatalf("the second place holds %v", counts)
		}
		p[0], p[1] = p[1], p[0]
	}},
	{"place IDs past the reference budget", "rule3/cards", nil},
}

// cardCounts edits the counts of lib/store.php line 8, the first place.
func cardCounts(edit func(counts map[string]any)) func(t *testing.T, s map[string]any) {
	return func(t *testing.T, s map[string]any) {
		edit(cardPlace(t, s, "lib/store.php", 8)["counts"].(map[string]any))
	}
}

// cardCorpus builds the corpus from the captures.
func buildCardCorpus(t *testing.T) cardCorpus {
	t.Helper()
	corpus := cardCorpus{Note: "Changes of the rule 3 captures (rule3/<name>) under " +
		"testdata/shared-code-capture that both saved-report readers accept (valid) or refuse (invalid). Each case names its " +
		"capture and the members of shared_code it sets or deletes; strip deletes shared_code and budget repeats the first place " +
		"ID of the first card 1,000,001 times; rescan marks an invalid case that both readers answer with the rescan message, and every other invalid case is malformed. Written by TestCardCorpusPinned with -update-shared-code-capture."}
	build := func(e cardEdit) cardCase {
		c := cardCase{Name: e.name, Capture: e.capture, Rescan: e.name == "shared code without a rule number"}
		switch {
		case e.name == "report without shared code":
			c.Strip = true
			return c
		case e.name == "place IDs past the reference budget":
			c.Budget = true
			return c
		case e.edit == nil:
			return c
		}
		var doc map[string]any
		if err := json.Unmarshal(cardCaptureBytes(t, e.capture), &doc); err != nil {
			t.Fatal(err)
		}
		before := doc["shared_code"].(map[string]any)
		after := cardDeepCopy(t, before)
		e.edit(t, after)
		for key, value := range after {
			old, _ := json.Marshal(before[key])
			now, _ := json.Marshal(value)
			if _, had := before[key]; !had || !bytes.Equal(old, now) {
				if c.Set == nil {
					c.Set = map[string]any{}
				}
				c.Set[key] = value
			}
		}
		for key := range before {
			if _, ok := after[key]; !ok {
				c.Delete = append(c.Delete, key)
			}
		}
		slices.Sort(c.Delete)
		return c
	}
	for _, e := range cardValid {
		corpus.Valid = append(corpus.Valid, build(e))
	}
	for _, e := range cardInvalid {
		corpus.Invalid = append(corpus.Invalid, build(e))
	}
	return corpus
}

// TestCardCorpusPinned holds the corpus file equal to the corpus built from
// the captures, and checks the scanner's verdict on each case; the analysis,
// codescan and Agent command tests read the same file.
func TestCardCorpusPinned(t *testing.T) {
	raw, err := json.MarshalIndent(buildCardCorpus(t), "", " ")
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, '\n')
	if *updateSharedCodeCapture {
		if err := os.WriteFile(cardCorpusFile, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(cardCorpusFile)
	if err != nil || !bytes.Equal(want, raw) {
		t.Fatalf("%s differs from the corpus the captures give; run go test ./scan/cli -run 'TestSharedCodeCapture|TestCardCorpusPinned' -update-shared-code-capture", cardCorpusFile)
	}
}

func cardCaptureBytes(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile("testdata/shared-code-capture/" + name + "/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func cardDeepCopy(t *testing.T, v map[string]any) map[string]any {
	t.Helper()
	raw, _ := json.Marshal(v)
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// cardPlace returns the operation place of a file, on a line when line is
// not 0.
func cardPlace(t *testing.T, s map[string]any, file string, line int) map[string]any {
	t.Helper()
	for _, p := range s["places"].([]any) {
		place := p.(map[string]any)
		loc := place["location"].(map[string]any)
		if place["role"] == analysis.SharedRoleOperation && loc["file"] == file && (line == 0 || loc["start_line"] == float64(line)) {
			return place
		}
	}
	t.Fatalf("no operation place in %s", file)
	return nil
}

// cardOf returns the card that holds an operation place of a file.
func cardOf(t *testing.T, s map[string]any, file string) map[string]any {
	t.Helper()
	ids := map[any]bool{}
	for _, p := range s["places"].([]any) {
		place := p.(map[string]any)
		if place["location"].(map[string]any)["file"] == file {
			ids[place["id"]] = true
		}
	}
	for _, c := range s["cards"].([]any) {
		for _, id := range c.(map[string]any)["place_ids"].([]any) {
			if ids[id] {
				return c.(map[string]any)
			}
		}
	}
	t.Fatalf("no card in %s", file)
	return nil
}

// cardRemovePlace removes a card with a function-less place, and the place.
func cardRemovePlace(t *testing.T, s map[string]any, card map[string]any) {
	t.Helper()
	id := card["place_ids"].([]any)[0]
	cardRemove(t, s, card)
	s["places"] = slices.DeleteFunc(s["places"].([]any), func(p any) bool { return p.(map[string]any)["id"] == id })
}

func cardRemove(t *testing.T, s map[string]any, card map[string]any) {
	t.Helper()
	s["cards"] = slices.DeleteFunc(s["cards"].([]any), func(c any) bool { return c.(map[string]any)["id"] == card["id"] })
}

// cardAdd adds a card with a valid ID for a function, or for one place.
func cardAdd(s map[string]any, function, place string) {
	c := map[string]any{"id": analysis.CardID(function, place), "place_ids": []any{place}}
	if function != "" {
		c["function_id"] = function
	}
	s["cards"] = append(s["cards"].([]any), c)
	cardResortCards(s)
}

func cardAddPage(s map[string]any, place, owner, direct string) {
	pages := append(s["included_pages"].([]any), map[string]any{"place_id": place, "owner_entry_id": owner, "direct_entry_id": direct})
	sort.SliceStable(pages, func(i, j int) bool {
		return pages[i].(map[string]any)["place_id"].(string) < pages[j].(map[string]any)["place_id"].(string)
	})
	s["included_pages"] = pages
}

func cardSorted(ids []any) []any {
	sort.SliceStable(ids, func(i, j int) bool { return ids[i].(string) < ids[j].(string) })
	return ids
}

func cardResortCards(s map[string]any) {
	cards := s["cards"].([]any)
	sort.SliceStable(cards, func(i, j int) bool {
		return cards[i].(map[string]any)["id"].(string) < cards[j].(map[string]any)["id"].(string)
	})
}

// cardResortPlaces restores the saved order of places after an edit.
func cardResortPlaces(s map[string]any) {
	places := s["places"].([]any)
	count := func(p any, key string) float64 { return p.(map[string]any)["counts"].(map[string]any)[key].(float64) }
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
