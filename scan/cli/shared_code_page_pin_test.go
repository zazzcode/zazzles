package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// cardPagePinFile pins the page's setting groups and card rows of the cards
// capture, and the SARIF problem keys of each, for the Agent's tests, which
// cannot import the scanner.
const cardPagePinFile = "testdata/shared-code-capture/rule3/cards/page-pin.json"

// settingPagePinFile pins, in the same form, the setting groups of the
// PHP setting capture.
const settingPagePinFile = "testdata/setting-scope/page-pin-php.json"

// rangelessCaptureFile is derived from capture-php-unknown.json. Its two
// settings of unknown scope in config/packages/framework.yaml keep their file
// and lose their byte range; rangelessPagePinFile pins its setting groups.
// TestCardPagePin writes both.
const (
	rangelessSource      = "testdata/setting-scope/capture-php-unknown.json"
	rangelessCaptureFile = "testdata/setting-scope/capture-php-rangeless.json"
	rangelessPagePinFile = "testdata/setting-scope/page-pin-php-rangeless.json"
	rangelessFile        = "config/packages/framework.yaml"
	// repairPagePinFile pins the capture with settings to repair, and
	// exposurePagePinFile the judged data exposure capture, whose card is
	// Exposed and whose routes tie between Vulnerable and Exposed.
	repairPagePinFile   = "testdata/setting-scope/page-pin-php-repair.json"
	exposurePagePinFile = "testdata/data-exposure/judged/page-pin.json"
	// functionPagePinFile pins the capture of one card per function: cards of
	// problems that one entry reaches each, some by a registration.
	functionPagePinFile = "testdata/registrations/capture/functions/page-pin.json"
	// inlinePagePinFile pins the same for functions without a name.
	inlinePagePinFile = "testdata/registrations/capture/inline/page-pin.json"
	// blockPagePinFile pins it for functions with callbacks.
	blockPagePinFile = "testdata/registrations/capture/blocks/page-pin.json"
)

type pagePin struct {
	Schema         string           `json:"schema"`
	FindingsSHA256 string           `json:"findings_sha256"`
	Settings       []pagePinSetting `json:"settings"`
	Cards          []pagePinCard    `json:"cards"`
	// Routes are the entries with problems of their own, in rank order.
	Routes []pagePinRoute `json:"routes"`
}

// pagePinRank is the repair rank of a home item over the whole report, its
// worst outcome and its impact_entries (null without repair work or a
// recorded reach), as the page and the Agent give them.
type pagePinRank struct {
	Rank   int    `json:"rank"`
	Worst  string `json:"worst"`
	Impact *int   `json:"impact_entries"`
}

// pagePinRoute is one entry with problems of its own.
type pagePinRoute struct {
	ID string `json:"id"`
	pagePinRank
}

// pinRank is the rank of an item of the home index.
func pinRank(h *analysis.Homes, kind, id string) pagePinRank {
	it := h.RankOf(kind, id)
	return pagePinRank{Rank: it.Rank, Worst: it.Worst.Key(), Impact: it.Impact}
}

// pagePinSetting is one setting group in page order, keyed by its
// analysis.SettingGroupKey: one application holds one group, whatever the
// targets of its settings. Targets lists, as data, the distinct targets of
// its problems in problem order: each a SettingTarget, or "not_recorded"
// and the use ID for a setting without a recorded scope.
type pagePinSetting struct {
	Row     int     `json:"row"`
	Key     string  `json:"key"`
	Kind    string  `json:"kind"`
	Targets [][]any `json:"targets"`
	pagePinRank
	pagePinCounts
	UseIDs   []string `json:"use_ids"`
	Problems []string `json:"problems"`
}

// pagePinCounts are the six columns of a row.
type pagePinCounts struct {
	Vulnerable    int `json:"vulnerable"`
	Exposed       int `json:"exposed"`
	PoorPractice  int `json:"poor_practice"`
	Review        int `json:"review"`
	Protected     int `json:"protected"`
	NotApplicable int `json:"not_applicable"`
}

// pagePinColumns reads the six columns of a row from six numbers in a row.
func pagePinColumns(values []string) pagePinCounts {
	var n [6]int
	for i := range n {
		n[i], _ = strconv.Atoi(values[i])
	}
	return pagePinCounts{n[0], n[1], n[2], n[3], n[4], n[5]}
}

// pagePinCard is one card row in page order with its columns, its entry
// counts, its entry kinds when they are mixed, and the sorted problem keys
// of its SARIF results.
type pagePinCard struct {
	ID  string `json:"id"`
	Row int    `json:"row"`
	pagePinRank
	pagePinCounts
	EntriesTotal  int            `json:"entries_total"`
	EntriesActive int            `json:"entries_active"`
	Kinds         map[string]int `json:"kinds,omitempty"`
	Problems      []string       `json:"problems"`
}

// pagePinFromHomes is the pin as BuildHomes gives it; the problem keys come
// from the problems of each home.
func pagePinFromHomes(t *testing.T, r *analysis.AnalysisReport, raw []byte) pagePin {
	t.Helper()
	h, err := analysis.BuildHomes(r)
	if err != nil {
		t.Fatalf("homes: %v", err)
	}
	sum := sha256.Sum256(raw)
	pin := pagePin{Schema: "zazzles.test.page-pin/v1", FindingsSHA256: hex.EncodeToString(sum[:]), Settings: []pagePinSetting{}, Cards: []pagePinCard{},
		Routes: []pagePinRoute{}}
	keys := func(problems []int) []string {
		out := []string{}
		for _, p := range problems {
			out = append(out, h.Problems[p].Key)
		}
		return out
	}
	entryOf := map[string]*analysis.EntryPoint{}
	for i := range r.Entries {
		if _, seen := entryOf[r.Entries[i].ID]; !seen {
			entryOf[r.Entries[i].ID] = &r.Entries[i]
		}
	}
	for n, g := range h.Settings {
		s := pagePinSetting{Row: n + 1, Key: g.Key, Kind: g.Home.Kind, pagePinRank: pinRank(h, scanmeaning.HomeSetting, g.Key), pagePinCounts: pagePinCounts(g.Counts),
			Problems: keys(g.Problems), UseIDs: []string{}, Targets: [][]any{}}
		seen := map[string]bool{}
		for _, p := range g.Problems {
			for _, i := range h.Problems[p].Records {
				s.UseIDs = append(s.UseIDs, r.Uses[h.Use[i]].ID)
			}
			u := &r.Uses[h.Use[h.Problems[p].Records[0]]]
			home, _ := analysis.SettingHomeOf(u, entryOf[u.EntryID])
			target := analysis.SettingTarget(home)
			if !home.Recorded {
				target = []any{"not_recorded", u.ID}
			}
			if raw := string(must(json.Marshal(target))); !seen[raw] {
				seen[raw] = true
				s.Targets = append(s.Targets, target)
			}
		}
		slices.Sort(s.UseIDs)
		pin.Settings = append(pin.Settings, s)
	}
	kindOf := map[string]string{}
	for _, e := range r.Entries {
		kindOf[e.ID] = e.Kind
	}
	for n, c := range h.Cards {
		card := pagePinCard{ID: c.ID, Row: n + 1, pagePinRank: pinRank(h, scanmeaning.HomeCard, c.ID), pagePinCounts: pagePinCounts(c.Counts),
			EntriesTotal: len(c.Entries), EntriesActive: c.EntriesActive, Problems: keys(c.Problems)}
		kinds := map[string]int{}
		for _, e := range c.Entries {
			kinds[kindOf[e]]++
		}
		if len(kinds) > 1 {
			card.Kinds = kinds
		}
		slices.Sort(card.Problems)
		pin.Cards = append(pin.Cards, card)
	}
	for _, it := range h.Repair {
		if it.Kind == scanmeaning.HomeRoute {
			pin.Routes = append(pin.Routes, pagePinRoute{ID: it.ID, pagePinRank: pinRank(h, it.Kind, it.ID)})
		}
	}
	return pin
}

var (
	pinSettingGroup = regexp.MustCompile(`<div class="settings-group" id="[^"]*" data-setting-group="([^"]*)" data-repair-rank="(\d+)"(?: data-impact-entries="(\d+)")?>`)
	pinCardRow      = regexp.MustCompile(`<div class="place" id="[^"]*" data-filter-row data-card-id="([^"]*)" data-label="[^"]*" data-vulnerable="(\d+)" data-exposed="(\d+)" data-poor-practice="(\d+)" data-review="(\d+)" data-protected="(\d+)" data-not-applicable="(\d+)" data-behind="(\d+)" data-active="(\d+)" data-gaps="0" data-elsewhere="0" data-repair-rank="(\d+)"(?: data-impact-entries="(\d+)")?>`)
	pinEntryRow     = regexp.MustCompile(`<details class="entry" id="[^"]*" data-entry-id="([^"]*)"[^>]*>`)
	pinRepairData   = regexp.MustCompile(` data-repair-rank="(\d+)"(?: data-impact-entries="(\d+)")?>$`)
	pinProblem      = regexp.MustCompile(` data-problem="([^"]*)"`)
	pinSettingRow   = regexp.MustCompile(`<details class="entry setting"[^>]* data-vulnerable="(\d+)" data-exposed="(\d+)" data-poor-practice="(\d+)" data-review="(\d+)" data-protected="(\d+)" data-not-applicable="(\d+)"`)
)

// pinImpact is an optional captured impact of a page attribute, "null"
// when the attribute is absent.
func pinImpact(html string, start, end int) string {
	if start < 0 {
		return "null"
	}
	return html[start:end]
}

func pinImpactWords(n *int) string {
	if n == nil {
		return "null"
	}
	return fmt.Sprint(*n)
}

// TestCardPagePin holds each page pin equal to three readings of
// its capture: BuildHomes, the rendered page and the SARIF export: the
// cards capture's setting groups and card rows, and the setting groups of
// the PHP setting capture. -update-shared-code-capture rewrites the
// pins from the captures.
func TestCardPagePin(t *testing.T) {
	rangeless := rangelessCapture(t)
	if *updateSharedCodeCapture {
		if err := os.WriteFile(rangelessCaptureFile, rangeless, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(must(os.ReadFile(rangelessCaptureFile)), rangeless) {
		t.Fatalf("%s differs from %s without the byte ranges; run with -update-shared-code-capture", rangelessCaptureFile, rangelessSource)
	}
	for _, c := range []struct{ capture, pin string }{
		{"testdata/shared-code-capture/rule3/cards/findings.json", cardPagePinFile},
		{"testdata/setting-scope/capture-php.json", settingPagePinFile},
		{rangelessCaptureFile, rangelessPagePinFile},
		{"testdata/setting-scope/" + settingRepairCapture, repairPagePinFile},
		{"testdata/data-exposure/judged/findings.json", exposurePagePinFile},
		{"testdata/registrations/capture/functions/findings.json", functionPagePinFile},
		{"testdata/registrations/capture/inline/findings.json", inlinePagePinFile},
		{"testdata/registrations/capture/blocks/findings.json", blockPagePinFile},
	} {
		t.Run(filepath.Base(c.pin), func(t *testing.T) { checkPagePin(t, c.capture, c.pin) })
	}
}

// sectionEnd is the end of the section that starts at start, past the
// sections inside it: a card of a function holds one for each line.
func sectionEnd(html string, start int) int {
	depth := 0
	for at := start; at < len(html); {
		open, end := strings.Index(html[at:], "<section"), strings.Index(html[at:], "</section>")
		switch {
		case end < 0:
			return len(html)
		case open >= 0 && open < end:
			depth++
			at += open + len("<section")
		default:
			depth--
			at += end + len("</section>")
			if depth == 0 {
				return at
			}
		}
	}
	return len(html)
}

func checkPagePin(t *testing.T, capture, pinFile string) {
	raw, err := os.ReadFile(capture)
	if err != nil {
		t.Fatal(err)
	}
	r, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	homes := pagePinFromHomes(t, r, raw)
	if *updateSharedCodeCapture {
		data, _ := json.MarshalIndent(homes, "", "  ")
		if err := os.WriteFile(pinFile, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(pinFile)
	if err != nil {
		t.Fatal(err)
	}
	var pin pagePin
	if err := json.Unmarshal(data, &pin); err != nil {
		t.Fatal(err)
	}
	if want, _ := json.Marshal(pin); !bytes.Equal(must(json.Marshal(homes)), want) {
		t.Fatalf("%s differs from BuildHomes; run go test ./scan/cli -run 'TestSharedCodeCapture|TestCardPagePin' -update-shared-code-capture", pinFile)
	}
	noSettings := []string{exposurePagePinFile, functionPagePinFile, inlinePagePinFile, blockPagePinFile}
	if (len(pin.Settings) == 0 && !slices.Contains(noSettings, pinFile)) || (pinFile == cardPagePinFile && len(pin.Cards) < 2) {
		t.Fatalf("the pin holds %d setting groups and %d cards", len(pin.Settings), len(pin.Cards))
	}

	// The page: setting groups and card rows in document order, each with
	// its problem keys.
	p, err := reportpkg.PrepareSaved(r)
	if err != nil {
		t.Fatal(err)
	}
	var page bytes.Buffer
	if err := reportpkg.HTMLPrepared(&page, p, nil); err != nil {
		t.Fatal(err)
	}
	html := page.String()
	settings := pinSettingGroup.FindAllStringSubmatchIndex(html, -1)
	shared := strings.Index(html, `<section class="part shared-code"`)
	if len(settings) != len(pin.Settings) || shared < 0 {
		t.Fatalf("page: %d setting groups, pin %d", len(settings), len(pin.Settings))
	}
	for n, m := range settings {
		end := shared
		if n+1 < len(settings) {
			end = settings[n+1][0]
		}
		var got []string
		for _, k := range pinProblem.FindAllStringSubmatch(html[m[1]:end], -1) {
			got = append(got, k[1])
		}
		// The group's columns are the sums of its rows' columns.
		var sum analysis.OutcomeCounts
		for _, row := range pinSettingRow.FindAllStringSubmatch(html[m[1]:end], -1) {
			sum = sum.Plus(analysis.OutcomeCounts(pagePinColumns(row[1:])))
		}
		counts := pagePinCounts(sum)
		s := pin.Settings[n]
		if html[m[2]:m[3]] != s.Kind || !slices.Equal(got, s.Problems) || counts != s.pagePinCounts || html[m[4]:m[5]] != fmt.Sprint(s.Rank) || pinImpact(html, m[6], m[7]) != pinImpactWords(s.Impact) {
			t.Errorf("setting group %d: page %s %v %v rank %s, pin %s %v %+v", n+1, html[m[2]:m[3]], got, counts, html[m[4]:m[5]], s.Kind, s.Problems, s)
		}
	}
	cards := pinCardRow.FindAllStringSubmatchIndex(html, -1)
	if len(cards) != len(pin.Cards) {
		t.Fatalf("page: %d card rows, pin %d", len(cards), len(pin.Cards))
	}
	for n, m := range cards {
		c := pin.Cards[n]
		end := len(html)
		if n+1 < len(cards) {
			end = cards[n+1][0]
		} else {
			end = sectionEnd(html, shared)
		}
		var got []string
		for _, k := range pinProblem.FindAllStringSubmatch(html[m[1]:end], -1) {
			got = append(got, k[1])
		}
		slices.Sort(got)
		got = slices.Compact(got)
		attr := func(k int) string { return html[m[2*k]:m[2*k+1]] }
		want := []string{c.ID, fmt.Sprint(c.Vulnerable), fmt.Sprint(c.Exposed), fmt.Sprint(c.PoorPractice), fmt.Sprint(c.Review), fmt.Sprint(c.Protected), fmt.Sprint(c.NotApplicable), fmt.Sprint(c.EntriesTotal), fmt.Sprint(c.EntriesActive), fmt.Sprint(c.Rank)}
		for k, w := range want {
			if attr(k+1) != w {
				t.Errorf("card row %d: attribute %d is %s, pin %s", n+1, k+1, attr(k+1), w)
			}
		}
		if got := pinImpact(html, m[22], m[23]); got != pinImpactWords(c.Impact) {
			t.Errorf("card row %d: impact %s, pin %s", n+1, got, pinImpactWords(c.Impact))
		}
		if !slices.Equal(got, c.Problems) {
			t.Errorf("card row %d: page problems %v, pin %v", n+1, got, c.Problems)
		}
	}

	// Entry rows: every entry with problems of its own has its rank and
	// impact, and no other entry has one.
	routes := map[string]string{}
	for _, m := range pinEntryRow.FindAllStringSubmatch(html, -1) {
		if r := pinRepairData.FindStringSubmatchIndex(m[0]); r != nil {
			routes[m[1]] = m[0][r[2]:r[3]] + " " + pinImpact(m[0], r[4], r[5])
		}
	}
	want := map[string]string{}
	for _, r := range pin.Routes {
		want[r.ID] = fmt.Sprint(r.Rank) + " " + pinImpactWords(r.Impact)
	}
	if !maps.Equal(routes, want) {
		t.Errorf("entry rows have the ranks %v, pin %v", routes, want)
	}

	// SARIF: the results of each card and of the settings, by problem key.
	var log struct {
		Runs []struct {
			Results []struct {
				Fingerprints map[string]string `json:"partialFingerprints"`
				Properties   struct {
					Home   string `json:"scan.home"`
					CardID string `json:"scan.cardId"`
				} `json:"properties"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(must(json.Marshal(reportpkg.SARIF(r))), &log); err != nil {
		t.Fatal(err)
	}
	byCard := map[string][]string{}
	var settingKeys, wantSettings []string
	for _, res := range log.Runs[0].Results {
		key := res.Fingerprints["zazzlesProblem/v1"]
		switch res.Properties.Home {
		case "shared":
			byCard[res.Properties.CardID] = append(byCard[res.Properties.CardID], key)
		case "settings":
			settingKeys = append(settingKeys, key)
		}
	}
	for _, c := range pin.Cards {
		got := byCard[c.ID]
		slices.Sort(got)
		if !slices.Equal(got, c.Problems) {
			t.Errorf("card %s: SARIF keys %v, pin %v", c.ID, got, c.Problems)
		}
	}
	for _, s := range pin.Settings {
		wantSettings = append(wantSettings, s.Problems...)
	}
	slices.Sort(settingKeys)
	slices.Sort(wantSettings)
	if len(byCard) != len(pin.Cards) || !slices.Equal(settingKeys, wantSettings) {
		t.Errorf("SARIF: %d cards, settings %v; pin %d cards, settings %v", len(byCard), settingKeys, len(pin.Cards), wantSettings)
	}
}

// TestPagePinRepairOrder reads the two pins that hold what no other capture

// rangelessCapture is the source capture with the sink and setting spans of
// its two unknown-scope settings in rangelessFile cut to no byte range.
func rangelessCapture(t *testing.T) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(must(os.ReadFile(rangelessSource)), &doc); err != nil {
		t.Fatal(err)
	}
	cut := 0
	for _, raw := range doc["uses"].([]any) {
		u := raw.(map[string]any)
		scope, _ := u["setting_scope"].(map[string]any)
		sink := u["sink"].(map[string]any)["span"].(map[string]any)
		if scope == nil || scope["kind"] != "unknown" || sink["file"] != rangelessFile {
			continue
		}
		setting := u["configuration"].(map[string]any)["setting"].(map[string]any)["span"].(map[string]any)
		for _, span := range []map[string]any{sink, setting} {
			span["start_byte"], span["end_byte"] = 0, 0
		}
		cut++
	}
	if cut != 2 {
		t.Fatalf("%s: %d settings of unknown scope in %s, want 2", rangelessSource, cut, rangelessFile)
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(data, '\n')
}
