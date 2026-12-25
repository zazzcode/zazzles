package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// does. Settings to repair: a group counts the members of its application
// as its impact, the wider one first; a setting to repair whose reach is
// not recorded has no impact and comes after them, yet before a Poor
// practice route and every Review. The page's "Start here" leads to the
// first group by its own anchor, and text says impact=unknown. Data
// exposure: the Exposed card of two entries is first, and Vulnerable and
// Exposed routes tie, so their IDs decide.
func TestPagePinRepairOrder(t *testing.T) {
	capture := "testdata/setting-scope/" + settingRepairCapture
	var pin pagePin
	if err := json.Unmarshal(must(os.ReadFile(repairPagePinFile)), &pin); err != nil {
		t.Fatal(err)
	}
	r, err := analysis.ReadSaved(must(os.ReadFile(capture)))
	if err != nil {
		t.Fatal(err)
	}
	members := []int{}
	for _, a := range r.Applications {
		members = append(members, len(a.EntryIDs))
	}
	slices.Sort(members)
	slices.Reverse(members)
	if len(members) != 2 || members[0] <= members[1] || members[1] < 2 {
		t.Fatalf("applications of %v members", members)
	}
	unrecorded, lastRepair := 0, 0
	for n, s := range pin.Settings {
		if s.Worst != "vulnerable" {
			continue
		}
		lastRepair = s.Rank
		switch {
		case n < 2:
			if s.Kind != analysis.SettingApplication || s.Rank != n+1 || s.Impact == nil || *s.Impact != members[n] {
				t.Errorf("setting group %d is %s rank %d impact %s, want the application of %d members", n+1, s.Kind, s.Rank, pinImpactWords(s.Impact), members[n])
			}
		case s.Impact != nil || s.Rank != n+1:
			t.Errorf("setting group %d of unrecorded reach has rank %d impact %s", n+1, s.Rank, pinImpactWords(s.Impact))
		default:
			unrecorded++
		}
	}
	if unrecorded < 2 {
		t.Fatalf("%d settings to repair of unrecorded reach", unrecorded)
	}
	review := pin.Settings[len(pin.Settings)-1]
	if len(pin.Routes) < 3 || pin.Routes[0].Worst != "poor_practice" || pin.Routes[0].Rank != lastRepair+1 || pin.Routes[0].Impact == nil || *pin.Routes[0].Impact != 1 ||
		review.Worst != "review" || review.Rank != lastRepair+3 || pin.Routes[2].Worst != "review" || pin.Routes[2].Rank != review.Rank+1 {
		t.Errorf("after the settings to repair (last rank %d): routes %+v, Review setting %+v", lastRepair, pin.Routes, review.pagePinRank)
	}
	var page, text bytes.Buffer
	if err := reportpkg.HTML(&page, r); err != nil {
		t.Fatal(err)
	}
	reportpkg.Text(&text, r)
	words := fmt.Sprintf("Repair 1 · 5 Vulnerable · %d affected routes · App-wide settings · application at the scan root", members[0])
	group := pinSettingGroup.FindStringSubmatch(page.String())
	id := regexp.MustCompile(` id="([^"]*)"`).FindStringSubmatch(group[0])
	if !strings.Contains(page.String(), `<a class="start-row" data-review-link href="#`+id[1]+`" data-start-rank="1" title="`+words+`">`) || group[2] != "1" {
		t.Errorf("Start here does not lead to the first setting group %s with %q", group[0], words)
	}
	for _, want := range []string{"\nstart here: " + words + "\n", fmt.Sprintf(" rank=1 impact=%d\n", members[0]), fmt.Sprintf(" rank=2 impact=%d\n", members[1]),
		" rank=3 impact=unknown\n", fmt.Sprintf(" rank=%d impact=none\n", review.Rank)} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("text lacks %q", want)
		}
	}

	var exposure pagePin
	if err := json.Unmarshal(must(os.ReadFile(exposurePagePinFile)), &exposure); err != nil {
		t.Fatal(err)
	}
	if c := exposure.Cards; len(c) != 1 || c[0].Rank != 1 || c[0].Worst != "exposed" || c[0].Impact == nil || *c[0].Impact != 2 || c[0].Exposed != 1 {
		t.Fatalf("the data exposure card is %+v", c)
	}
	var worst []string
	for n, route := range exposure.Routes[:4] {
		worst = append(worst, route.Worst)
		if route.Rank != n+2 || route.Impact == nil || *route.Impact != 1 || n > 0 && route.ID <= exposure.Routes[n-1].ID {
			t.Errorf("route %d is %+v", n+1, route)
		}
	}
	if !slices.Equal(worst, []string{"exposed", "vulnerable", "exposed", "exposed"}) {
		t.Errorf("the routes to repair are %v: Vulnerable and Exposed tie, the ID decides", worst)
	}
}

// TestPagePinSettingGroupTargets reads the PHP settings pin: one
// application with settings under project, deployment and when@prod is one
// group, keyed by its group key with each target under it; no application
// has two groups; the groups public and docs, whose reach is not recorded,
// are two groups with equal counts.
func TestPagePinSettingGroupTargets(t *testing.T) {
	var pin pagePin
	if err := json.Unmarshal(must(os.ReadFile(settingPagePinFile)), &pin); err != nil {
		t.Fatal(err)
	}
	groupOf := map[any]string{}
	scopes := map[string]pagePinSetting{}
	threeTargets := false
	for _, g := range pin.Settings {
		if !strings.HasPrefix(g.Key, "setting:") || len(g.Targets) == 0 {
			t.Fatalf("group %+v", g)
		}
		var qualifiers []string
		for _, target := range g.Targets {
			if g.Kind == analysis.SettingApplication {
				if target[0] != analysis.SettingApplication || target[1] == nil {
					t.Fatalf("target %v in application group %s", target, g.Key)
				}
				if key, seen := groupOf[target[1]]; seen && key != g.Key {
					t.Fatalf("application %v in groups %s and %s", target[1], key, g.Key)
				}
				groupOf[target[1]] = g.Key
			}
			if q, ok := target[2].(string); ok {
				qualifiers = append(qualifiers, q)
			}
		}
		slices.Sort(qualifiers)
		if slices.Equal(qualifiers, []string{"deployment", "project", "when@prod"}) {
			threeTargets = true
		}
		if len(qualifiers) == 1 {
			scopes[qualifiers[0]] = g
		}
	}
	public, docs := scopes["public"], scopes["docs"]
	if !threeTargets || public.Key == "" || docs.Key == "" || public.Key == docs.Key ||
		public.pagePinCounts != docs.pagePinCounts {
		t.Fatalf("groups: %+v", pin.Settings)
	}
}

// TestPagePinRangelessSettings reads the rangeless pin: each of the two
// settings without a byte range is a group of its own, keyed by
// analysis.SettingGroupKey of its name "record <finding ID> 0", and its one
// SARIF result has no problem key.
func TestPagePinRangelessSettings(t *testing.T) {
	r, err := analysis.ReadSaved(must(os.ReadFile(rangelessCaptureFile)))
	if err != nil {
		t.Fatal(err)
	}
	var pin pagePin
	if err := json.Unmarshal(must(os.ReadFile(rangelessPagePinFile)), &pin); err != nil {
		t.Fatal(err)
	}
	keys := map[string]pagePinSetting{}
	for _, g := range pin.Settings {
		keys[g.Key] = g
	}
	findingOf := map[string]string{}
	for _, f := range r.Findings {
		findingOf[f.UseID] = f.ID
	}
	found := 0
	for _, u := range r.Uses {
		s := u.Sink.Span
		if u.SettingScope == nil || u.SettingScope.Kind != analysis.SettingUnknown || s.File != rangelessFile {
			continue
		}
		if s.EndByte > s.StartByte {
			t.Fatalf("use %s keeps a byte range", u.ID)
		}
		key := analysis.SettingGroupKey(analysis.SettingHome{Kind: analysis.SettingUnknown}, "record "+findingOf[u.ID]+" 0")
		g, ok := keys[key]
		if !ok || !slices.Equal(g.UseIDs, []string{u.ID}) || !slices.Equal(g.Problems, []string{""}) {
			t.Fatalf("use %s: group %s %+v", u.ID, key, g)
		}
		found++
	}
	if found != 2 {
		t.Fatalf("%d rangeless settings", found)
	}
}
