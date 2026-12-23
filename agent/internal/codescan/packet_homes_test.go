package codescan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// cardRule is the folder of the captures with the cards of this build.
const cardRule = "rule3"

var settingCaptureRoot = filepath.Join("..", "..", "..", "scan", "cli", "testdata", "setting-scope")

// repairCapture is the capture whose settings ask for a repair, some of an
// application with members and some of unrecorded reach.
const repairCapture = "capture-php-repair.json"

// exposureCaptureRoot holds the judged data exposure capture: an Exposed
// card, and routes that tie between Vulnerable and Exposed.
var exposureCaptureRoot = filepath.Join("..", "..", "..", "scan", "cli", "testdata", "data-exposure", "judged")

// pinCounts are the six columns of a row of the page.
type pinCounts struct {
	Vulnerable    int `json:"vulnerable"`
	Exposed       int `json:"exposed"`
	PoorPractice  int `json:"poor_practice"`
	Review        int `json:"review"`
	Protected     int `json:"protected"`
	NotApplicable int `json:"not_applicable"`
}

// pinRank is the repair rank of a home of the page, its worst outcome and
// its impact.
type pinRank struct {
	Rank   int    `json:"rank"`
	Worst  string `json:"worst"`
	Impact *int   `json:"impact_entries"`
}

// pagePin is what the scanner's report page shows for one capture: its
// settings groups and cards in page order, and its entries with problems of
// their own, each with its rank.
type pagePin struct {
	Routes []struct {
		ID string `json:"id"`
		pinRank
	} `json:"routes"`
	Settings []struct {
		Key string `json:"key"`
		pinRank
		pinCounts
		UseIDs   []string `json:"use_ids"`
		Problems []string `json:"problems"`
	} `json:"settings"`
	Cards []struct {
		ID string `json:"id"`
		pinRank
		pinCounts
		EntriesTotal  int            `json:"entries_total"`
		EntriesActive int            `json:"entries_active"`
		Kinds         map[string]int `json:"kinds"`
		Problems      []string       `json:"problems"`
	} `json:"cards"`
}

func readTestFile(t *testing.T, parts ...string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(parts...))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// loadTestCapture loads a findings file as the packet commands do.
func loadTestCapture(t *testing.T, findings []byte) (capture, map[string]packetProse) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "findings.json"), findings, 0o600); err != nil {
		t.Fatal(err)
	}
	c, prose, err := loadCaptureForPacket(dir, new(budget))
	if err != nil {
		t.Fatal(err)
	}
	return c, prose
}

// changeReport applies a change to a decoded findings file.
func changeReport(t *testing.T, raw []byte, change func(doc map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	change(doc)
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestPacketHomesMatchPage holds the homes, the problems, their counts and
// the repair rank, worst outcome and impact of every item to what the
// scanner's page shows.
func TestPacketHomesMatchPage(t *testing.T) {
	for _, tc := range []struct{ name, findings, pin string }{
		{"cards", filepath.Join(cardCaptureRoot, cardRule, "cards", "findings.json"), filepath.Join(cardCaptureRoot, cardRule, "cards", "page-pin.json")},
		{"settings", filepath.Join(settingCaptureRoot, "capture-php.json"), filepath.Join(settingCaptureRoot, "page-pin-php.json")},
		{"settings without a range", filepath.Join(settingCaptureRoot, "capture-php-rangeless.json"), filepath.Join(settingCaptureRoot, "page-pin-php-rangeless.json")},
		{"settings to repair", filepath.Join(settingCaptureRoot, repairCapture), filepath.Join(settingCaptureRoot, "page-pin-php-repair.json")},
		{"data exposure", filepath.Join(exposureCaptureRoot, "findings.json"), filepath.Join(exposureCaptureRoot, "page-pin.json")},
		{"one card per function", filepath.Join(registrationCaptureRoot, "capture", "functions", "findings.json"), filepath.Join(registrationCaptureRoot, "capture", "functions", "page-pin.json")},
		{"one card per function without a name", filepath.Join(registrationCaptureRoot, "capture", "inline", "findings.json"), filepath.Join(registrationCaptureRoot, "capture", "inline", "page-pin.json")},
		{"one card per function with its callbacks", filepath.Join(registrationCaptureRoot, "capture", "blocks", "findings.json"), filepath.Join(registrationCaptureRoot, "capture", "blocks", "page-pin.json")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, prose := loadTestCapture(t, readTestFile(t, tc.findings))
			var pin pagePin
			if err := json.Unmarshal(readTestFile(t, tc.pin), &pin); err != nil {
				t.Fatal(err)
			}
			h := mustHomeIndex(t, c, prose)
			if len(pin.Settings)+len(pin.Cards) == 0 || len(h.repair) != len(pin.Settings)+len(pin.Cards)+len(pin.Routes) {
				t.Fatalf("%d items for %d settings, %d cards and %d routes", len(h.repair), len(pin.Settings), len(pin.Cards), len(pin.Routes))
			}
			check := func(rank pinRank, kind, id string, counts pinCounts, problems []string) *repairItem {
				n := rank.Rank - 1
				it := &h.repair[n]
				if it.worst.Key() != rank.Worst || !equalInt(it.impact, rank.Impact) {
					t.Errorf("rank %d: worst %s impact %s, the page has %s %s", rank.Rank, it.worst.Key(), impactWords(it.impact), rank.Worst, impactWords(rank.Impact))
				}
				var got pinCounts
				column := map[scanmeaning.Outcome]*int{scanmeaning.OutcomeConfirmed: &got.Vulnerable, scanmeaning.OutcomeExposed: &got.Exposed,
					scanmeaning.OutcomePoorPractice: &got.PoorPractice, scanmeaning.OutcomeReview: &got.Review,
					scanmeaning.OutcomeProtected: &got.Protected, scanmeaning.OutcomeNotApplicable: &got.NotApplicable}
				var keys []string
				for _, p := range it.problems {
					*column[h.problems[p].worst]++
					keys = append(keys, h.problems[p].key)
				}
				if it.kind != kind || it.id != id || it.rank != rank.Rank || got != counts {
					t.Errorf("item %d: %s %s rank %d counts %v, want %s %s %v", n, it.kind, it.id, it.rank, got, kind, id, counts)
				}
				if kind == repairCard {
					slices.Sort(keys) // the pin lists the keys of a card sorted
				}
				if !slices.Equal(keys, problems) {
					t.Errorf("item %d: problems %q, want %q", n, keys, problems)
				}
				return it
			}
			for n, s := range pin.Settings {
				it := check(s.pinRank, repairSetting, s.Key, s.pinCounts, s.Problems)
				var uses []string
				for _, r := range it.records {
					uses = append(uses, c.items[r].UseID)
				}
				slices.Sort(uses)
				if !slices.Equal(uses, s.UseIDs) {
					t.Errorf("setting %d holds uses %q, want %q", n, uses, s.UseIDs)
				}
			}
			for n, card := range pin.Cards {
				it := check(card.pinRank, repairCard, card.ID, card.pinCounts, card.Problems)
				if len(it.entries) != card.EntriesTotal || it.active != card.EntriesActive {
					t.Errorf("card %d: %d of %d entries active, want %d of %d", n, it.active, len(it.entries), card.EntriesActive, card.EntriesTotal)
				}
			}
			for _, r := range pin.Routes {
				if it := &h.repair[r.Rank-1]; it.kind != repairRoute || it.id != r.ID || it.worst.Key() != r.Worst || !equalInt(it.impact, r.Impact) {
					t.Errorf("rank %d is %s %s, the page has route %s %+v", r.Rank, it.kind, it.id, r.ID, r.pinRank)
				}
			}
		})
	}
}

// repairView is a repair item with its records named, not numbered.
type repairView struct {
	Kind, ID string
	Rank     int
	Worst    scanmeaning.Outcome
	Entries  []string
	Active   int
	Outcomes map[string]int
	Keys     []string
	Findings []string
}

func repairViews(c capture, h *homeIndex) []repairView {
	var out []repairView
	for _, it := range h.repair {
		v := repairView{Kind: it.kind, ID: it.id, Rank: it.rank, Worst: it.worst, Entries: it.entries, Active: it.active, Outcomes: it.outcomes}
		for _, p := range it.problems {
			v.Keys = append(v.Keys, h.problems[p].key)
		}
		for _, r := range it.records {
			v.Findings = append(v.Findings, c.items[r].FindingID)
		}
		slices.Sort(v.Findings)
		out = append(out, v)
	}
	return out
}

// TestPacketHomesPartition: every record is in exactly one item, its home,
// whatever the order of the records.
func TestPacketHomesPartition(t *testing.T) {
	for _, name := range []string{"cards", "hostile", "js", "js-kind", "js-route", "next", "php", "py"} {
		c, prose := loadTestCapture(t, cardCapture(t, cardRule+"/"+name))
		h := mustHomeIndex(t, c, prose)
		seen := make([]int, len(c.items))
		for n := range h.repair {
			for _, r := range h.repair[n].records {
				seen[r]++
				if h.itemOf(r) != &h.repair[n] {
					t.Errorf("%s: record %d is listed in item %d and names another", name, r, n)
				}
			}
			if len(h.repair[n].records) == 0 {
				t.Errorf("%s: item %d has no record", name, n)
			}
		}
		if slices.ContainsFunc(seen, func(n int) bool { return n != 1 }) {
			t.Errorf("%s: a record is in no item or in two: %v", name, seen)
		}
		want := repairViews(c, h)
		slices.Reverse(c.items)
		if got := repairViews(c, mustHomeIndex(t, c, prose)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: the items change with the order of the records", name)
		}
	}
}

// homesOf counts the records of a capture by the kind of their home.
func homesOf(t *testing.T, h *homeIndex) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, r := range h.records {
		raw, err := json.Marshal(r.home)
		if err != nil {
			t.Fatal(err)
		}
		var home struct{ Kind, Reason string }
		if err := json.Unmarshal(raw, &home); err != nil {
			t.Fatal(err)
		}
		out[home.Kind+home.Reason]++
	}
	return out
}

// TestPacketHomeKinds: a report without shared code keeps its settings and
// states every other home as unknown, in the item of its own entry.
func TestPacketHomeKinds(t *testing.T) {
	raw := readTestFile(t, settingCaptureRoot, "capture-php.json")
	c, prose := loadTestCapture(t, raw)
	with := homesOf(t, mustHomeIndex(t, c, prose))
	c, prose = loadTestCapture(t, changeReport(t, raw, func(doc map[string]any) { delete(doc, "shared_code") }))
	h := mustHomeIndex(t, c, prose)
	without := homesOf(t, h)
	if with["settings"] == 0 || with["settings"] != without["settings"] {
		t.Errorf("settings homes %v with shared code, %v without", with, without)
	}
	if without["unknowncards_not_recorded"] == 0 || without["shared"] != 0 || with["unknowncards_not_recorded"] != 0 {
		t.Errorf("homes %v with shared code, %v without", with, without)
	}
	for n, r := range h.records {
		if r.home.unknown && (r.home.item != repairRoute || r.home.id != c.items[n].EntryID) {
			t.Errorf("record %d of unknown home is in item %+v", n, r.home)
		}
	}
}

// impactWords prints an impact, "null" for none.
func impactWords(n *int) string {
	if n == nil {
		return "null"
	}
	return strconv.Itoa(*n)
}

// TestSettingRepairImpact holds the impact of a setting to repair on the
// capture whose settings were confirmed: a group of an application counts
// that application's members, the wider group first; a group whose reach is
// not recorded has no impact and no entry counts, and comes after every
// setting to repair of recorded reach and before the first Poor practice
// item. The numbers are stated here, apart from the page pin.
func TestSettingRepairImpact(t *testing.T) {
	c, prose := loadTestCapture(t, readTestFile(t, settingCaptureRoot, repairCapture))
	h := mustHomeIndex(t, c, prose)
	members := map[string]int{}
	for _, a := range c.report.Applications {
		members[a.ID] = len(a.EntryIDs)
	}
	var got []string
	for _, it := range h.repair {
		if it.kind == repairRoute && it.worst != scanmeaning.OutcomePoorPractice {
			continue
		}
		active, total := it.reach()
		got = append(got, it.kind+" "+it.worst.Key()+" impact "+impactWords(it.impact)+" of "+impactWords(active)+"/"+impactWords(total))
		if it.kind != repairSetting || !it.worst.Repair() {
			continue
		}
		if want := members[it.setting.ApplicationID]; it.known && (want < 2 || len(it.entries) != want) {
			t.Errorf("setting %s holds for %d entries, its application has %d members", it.id, len(it.entries), want)
		}
	}
	want := []string{
		"setting vulnerable impact 6 of 6/6", "setting vulnerable impact 2 of 2/2",
		"setting vulnerable impact null of null/null", "setting vulnerable impact null of null/null",
		"setting vulnerable impact null of null/null", "setting vulnerable impact null of null/null",
		"route poor_practice impact 1 of 1/1", "route poor_practice impact 1 of 1/1",
		"setting review impact null of null/null",
	}
	if !slices.Equal(got, want) {
		t.Errorf("the settings and the routes to repair are\n%q, want\n%q", got, want)
	}
}

// mustHomeIndex is the home index of a capture, which the test fails
// without.
func mustHomeIndex(t *testing.T, c capture, prose map[string]packetProse) *homeIndex {
	t.Helper()
	h, err := newHomeIndex(c, prose)
	if err != nil {
		t.Fatal(err)
	}
	return h
}
