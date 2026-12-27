package maveninv

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	young = "2026-11-29T02:00:00Z"
	old   = "2026-11-25T02:00:00Z"
)

var day = facts.ReleaseAgePolicy{Minutes: 1440, FloorMinutes: 1440, AssessedAt: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}

func TestAgedFix(t *testing.T) {
	const unknown = model.ReleaseAgeUnknown
	for _, c := range []struct {
		name     string
		affected []string
		changed  string
		times    map[string]string // of the releases 1.1 to 1.4
		policy   facts.ReleaseAgePolicy
		want     string // target, reason of its age, each too new with the number that it clears, unresolved
	}{
		{"the list is old", []string{"<1.2"}, old, nil, day, "1.2   0"},
		{"the list is young, the release is not", []string{"<1.2"}, young, map[string]string{"1.2": old}, day, "1.2   0"},
		{"a higher release is old enough", []string{"<1.2"}, young, map[string]string{"1.2": young, "1.3": old}, day, "1.3  1.2=1 0"},
		{"two are too young", []string{"<1.2"}, young, map[string]string{"1.2": young, "1.3": young, "1.4": old}, day, "1.4  1.2=1 0"},
		{"only a young one clears", []string{"<1.4"}, young, map[string]string{"1.4": young}, day, "  1.4=1 1"},
		{"an older one clears a part", []string{"<1.2", "<1.4"}, young, map[string]string{"1.4": young, "1.2": old}, day, "1.2  1.4=2 1"},
		{"the time is not known", []string{"<1.2"}, young, nil, day, "1.2 " + unknown + "  0"},
		{"neither time is known", []string{"<1.2"}, "", nil, day, "1.2 " + unknown + "  0"},
		{"the next one is not known", []string{"<1.2"}, young, map[string]string{"1.2": young}, day, "1.3 " + unknown + " 1.2=1 0"},
		{"an advisory without a fix stays open", []string{"<1.4", "<=9"}, young, map[string]string{"1.4": young}, day, "  1.4=1 2"},
		{"no release clears", []string{"<2"}, young, nil, day, "   1"},
		// Without 1.3 and 1.4, which lie in a later range of the first advisory, 1.2 is the target.
		{"a young one makes another advisory decide", []string{"<1.2 || >=1.3 <1.5", "<1.3"}, young, map[string]string{"1.2": old, "1.3": young, "1.4": young}, day, "1.2  1.3=1 1"},
		{"each of two young ones clears another advisory", []string{"<1.2 || >=1.3 <1.5", "<1.3"}, young, map[string]string{"1.2": young, "1.3": young, "1.4": young}, day, "  1.2=1,1.3=1 2"},
		{"no target, and what that rests on is old", []string{"<1.2 || >=1.3 <1.5", "<1.3"}, young, map[string]string{"1.2": old, "1.3": old}, day, "   2"},
		{"no target, and what that rests on is not known", []string{"<1.2 || >=1.3 <1.5", "<1.3"}, young, map[string]string{"1.2": old}, day, " " + unknown + "  2"},
		{"no minimum", []string{"<1.2"}, young, map[string]string{"1.2": young}, facts.ReleaseAgePolicy{}, "1.2   0"},
	} {
		l := model.Library{Name: "g:a", Version: "1.0"}
		for n, affected := range c.affected {
			l.Advisories = append(l.Advisories, advisoryOf(fmt.Sprint("GHSA-", n), "1.0", affected))
		}
		r := inventory.Releases{Name: "g:a", Versions: []string{"1.0", "1.1", "1.2", "1.3", "1.4"}, Changed: c.changed}
		for version, at := range c.times {
			r.SetPublishTime(version, at)
		}
		fix, _ := agedFix(l, r, c.policy)
		var passed []string
		for _, n := range fix.TooNew {
			passed = append(passed, fmt.Sprintf("%s=%d", n.Target, len(n.Clears)))
			if n.Published != young || n.InstallableAt != "2026-11-30T02:00:00Z" || n.Change != "minor" {
				t.Errorf("%s: %+v", c.name, n)
			}
		}
		if got := fmt.Sprintf("%s %s %s %d", fix.Target, fix.AgeReason, strings.Join(passed, ","), len(fix.Unresolved)); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// One CVE with two records: one names the fixed version 2.0 and the other the last affected 1.33. It decides the
// target, though its whole record names no fixed version. So a young 2.0 is named, with and without an older target.
func TestAgedFixOfTwoRecords(t *testing.T) {
	for _, c := range []struct {
		name, at2, at3 string // the times of 2.0 and 3.0, "" for a release that is not listed
		want           string // target, too new, what the text says beside the young one
	}{
		{"2.0 is old", old, "", "2.0 [] "},
		{"2.0 is young", young, "", " [2.0] no older release is a fix target."},
		{"2.0 is young and 3.0 is old", young, old, "3.0 [2.0] the fix target `3.0` (major) clears the same."},
	} {
		l := model.Library{Name: "org.yaml:snakeyaml", Version: "1.33", Advisories: []model.Advisory{advisoryOf("CVE-2026-1111", "1.33", "<2.0 || <=1.33")}}
		r := inventory.Releases{Name: l.Name, Versions: []string{"1.33", "2.0"}, Changed: young}
		r.SetPublishTime("2.0", c.at2)
		if c.at3 != "" {
			r.Versions = append(r.Versions, "3.0")
			r.SetPublishTime("3.0", c.at3)
		}
		l.Fix, _ = agedFix(l, r, day)
		names := []string{}
		for _, n := range l.Fix.TooNew {
			names = append(names, n.Target)
			if !slices.Equal(n.Clears, []string{"CVE-2026-1111"}) {
				t.Errorf("%s: %+v", c.name, n)
			}
		}
		_, beside, _ := strings.Cut(model.FixAgeText(l), "advisory; ")
		if got := fmt.Sprint(l.Fix.Target, " ", names, " ", beside); got != c.want || l.Fix.AgeReason != "" {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// What young releases need is asked, in their order and no more often than the bound.
func TestReadTimesBound(t *testing.T) {
	versions := []string{"1"}
	for n := range 30 {
		versions = append(versions, fmt.Sprint(n+2))
	}
	raw := scan("a!")
	for _, c := range []struct {
		name  string
		read  func(version string) string
		asked int
		want  string // the target
	}{
		{"all are young", func(string) string { return young }, maxTimes, "12"},
		{"the third is old", func(v string) string { return map[bool]string{true: old, false: young}[v == "4"] }, 3, "4"},
		{"the first is not known", func(string) string { return "" }, 1, "2"},
	} {
		releases := []inventory.Releases{{Name: "g:a", Versions: versions, Changed: young}}
		var asked []string
		ReadTimes(raw, releases, day, func(name, version string) string {
			asked = append(asked, version)
			return c.read(version)
		})
		if len(asked) != c.asked || !slices.Equal(asked, versions[1:1+c.asked]) {
			t.Errorf("%s: asked for %q", c.name, asked)
		}
		i := inventory.Inventory{Modules: []inventory.Module{{Path: ".", Packages: []inventory.Package{packageOf("a", "compile", true)}}}, Releases: releases}
		libraries, err := Libraries(raw, i, "all", day)
		if err != nil || len(libraries) != 1 {
			t.Fatalf("%s: %v %v", c.name, libraries, err)
		}
		if fix := libraries[0].Fix; fix.Target != c.want || (fix.AgeReason == "") != (c.name == "the third is old") {
			t.Errorf("%s: %+v", c.name, fix)
		}
	}
}

// The rule, on random ranges: releases that are too young do not change the answer among the others, the saved
// times are enough to give it again, a young release that would be the target is named, and so is one for each advisory
// that names a fix and that young releases alone leave out. Ranges overlap, and end in a fixed or in a last affected version.
func TestYoungReleasesChangeNothing(t *testing.T) {
	random := rand.New(rand.NewPCG(37, 1))
	conflicts, mixed := 0, 0
	for n := range 3000 {
		l, all := model.Library{Name: "g:a", Version: "1.0"}, []string{"1.1", "1.2", "1.3", "1.4", "1.5", "1.6"}
		for k := range 1 + random.IntN(3) {
			end := 1 + random.IntN(6)
			affected := fmt.Sprintf("<1.%d", end)
			if random.IntN(2) == 0 { // another record of the same advisory
				affected += fmt.Sprintf(" || <%s1.%d", []string{"", "="}[random.IntN(2)], random.IntN(7))
			}
			if start := end + 1 + random.IntN(3); start < 7 {
				affected += fmt.Sprintf(" || >=1.%d <1.%d", start, start+1+random.IntN(2))
			}
			l.Advisories = append(l.Advisories, advisoryOf(fmt.Sprint("GHSA-", k), "1.0", affected))
		}
		times, admitted := map[string]string{}, []string{}
		for _, v := range all {
			if times[v] = young; random.IntN(2) == 0 {
				times[v], admitted = old, append(admitted, v)
			}
		}
		r := inventory.Releases{Name: "g:a", Versions: all, Changed: young}
		for {
			_, version := agedFix(l, r, day)
			if version == "" {
				break
			}
			r.SetPublishTime(version, times[version])
		}
		got, _ := agedFix(l, r, day)
		want, _ := publishedFix(l, admitted)
		if got.Target != want.Target || !slices.Equal(got.Unresolved, want.Unresolved) || got.AgeReason != "" {
			t.Fatalf("%d: %+v\n got %+v\nwant %+v\ntimes %v", n, l.Advisories, got, want, times)
		}
		first, _ := publishedFix(l, all)
		if first.Target == "" && got.Target != "" {
			conflicts++
		}
		if first.Target != "" && times[first.Target] == young {
			if len(got.TooNew) == 0 || got.TooNew[0].Target != first.Target {
				t.Fatalf("%d: the young %s is left out and not named: %+v\n%+v", n, first.Target, l.Advisories, got)
			}
			if slices.ContainsFunc(l.Advisories, func(a model.Advisory) bool { return a.Patched == "" && resolves(l.Version, a, first.Target) }) {
				mixed++
			}
		}
		for _, id := range got.Unresolved {
			a := l.Advisories[slices.IndexFunc(l.Advisories, func(a model.Advisory) bool { return a.IDs[0] == id })]
			alone := !slices.ContainsFunc(admitted, func(v string) bool { return resolves(l.Version, a, v) })
			if alone && slices.ContainsFunc(all, func(v string) bool { return resolves(l.Version, a, v) }) && !got.YoungClears(id) {
				t.Fatalf("%d: only a young release clears %s, and none is named: %+v", n, id, got)
			}
		}
	}
	if conflicts == 0 || mixed == 0 {
		t.Errorf("%d cases in which a young release takes the target away, %d in which an advisory of a young target ends in both ways", conflicts, mixed)
	}
}

// Two installed versions of one package share its times, the bound and the end of the questions.
func TestReadTimesOfTwoVersions(t *testing.T) {
	versions := []string{"1", "1.5"}
	for n := range 30 {
		versions = append(versions, fmt.Sprint(n+2))
	}
	record := `"vulnerabilities":[{"id":"GHSA-2222-2222-2222","affected":[{"package":{"ecosystem":"Maven","name":"g:a"},"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":"%s"}]}]}]}]`
	row := func(version, fixed string) string {
		return `{"package":{"name":"g:a","version":"` + version + `","ecosystem":"Maven"},` + fmt.Sprintf(record, fixed) + `}`
	}
	raw := []byte(`{"results":[{"source":{"type":"sbom"},"packages":[` + row("1", "1.5") + "," + row("1.5", "9") + `]}]}`)
	for name, c := range map[string]struct {
		at    string
		asked int
	}{"the bound": {young, maxTimes}, "a time that is not known": {"", 1}} {
		asked := 0
		ReadTimes(raw, []inventory.Releases{{Name: "g:a", Versions: versions, Changed: young}}, day, func(string, string) string { asked++; return c.at })
		if asked != c.asked {
			t.Errorf("%s: asked %d times", name, asked)
		}
	}
}
