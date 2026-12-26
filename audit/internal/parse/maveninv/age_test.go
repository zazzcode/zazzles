package maveninv

import (
	"fmt"
	"slices"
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
		want     string // target, reason of its age, too new, number that it clears, unresolved
	}{
		{"the list is old", []string{"<1.2"}, old, nil, day, "1.2   0 0"},
		{"the list is young, the release is not", []string{"<1.2"}, young, map[string]string{"1.2": old}, day, "1.2   0 0"},
		{"a higher release is old enough", []string{"<1.2"}, young, map[string]string{"1.2": young, "1.3": old}, day, "1.3  1.2 1 0"},
		{"two are too young", []string{"<1.2"}, young, map[string]string{"1.2": young, "1.3": young, "1.4": old}, day, "1.4  1.2 1 0"},
		{"only a young one clears", []string{"<1.4"}, young, map[string]string{"1.4": young}, day, "  1.4 1 1"},
		{"an older one clears a part", []string{"<1.2", "<1.4"}, young, map[string]string{"1.4": young, "1.2": old}, day, "1.2  1.4 2 1"},
		{"the time is not known", []string{"<1.2"}, young, nil, day, "1.2 " + unknown + "  0 0"},
		{"neither time is known", []string{"<1.2"}, "", nil, day, "1.2 " + unknown + "  0 0"},
		{"the next one is not known", []string{"<1.2"}, young, map[string]string{"1.2": young}, day, "1.3 " + unknown + " 1.2 1 0"},
		{"an advisory without a fix stays open", []string{"<1.4", "<=9"}, young, map[string]string{"1.4": young}, day, "  1.4 1 2"},
		{"no release clears", []string{"<2"}, young, nil, day, "   0 1"},
		{"no minimum", []string{"<1.2"}, young, map[string]string{"1.2": young}, facts.ReleaseAgePolicy{}, "1.2   0 0"},
	} {
		l := model.Library{Name: "g:a", Version: "1.0"}
		for n, affected := range c.affected {
			l.Advisories = append(l.Advisories, advisoryOf(fmt.Sprint("GHSA-", n), "1.0", affected))
		}
		r := inventory.Releases{Name: "g:a", Versions: []string{"1.0", "1.1", "1.2", "1.3", "1.4"}, Changed: c.changed}
		for version, at := range c.times {
			r.SetPublishTime(version, at)
		}
		fix := agedFix(l, r, c.policy)
		target, clears := "", 0
		if fix.TooNew != nil {
			target, clears = fix.TooNew.Target, len(fix.TooNew.Clears)
			if fix.TooNew.Published != young || fix.TooNew.InstallableAt != "2026-11-30T02:00:00Z" || fix.TooNew.Change != "minor" {
				t.Errorf("%s: %+v", c.name, fix.TooNew)
			}
		}
		if got := fmt.Sprintf("%s %s %s %d %d", fix.Target, fix.AgeReason, target, clears, len(fix.Unresolved)); got != c.want {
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
