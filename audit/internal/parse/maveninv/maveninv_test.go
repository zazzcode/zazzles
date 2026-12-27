package maveninv

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func packageOf(name, scope string, direct bool) inventory.Package {
	return inventory.Package{Name: "g:" + name, Version: "1", Scope: scope, Dev: scope == "test", Direct: direct}
}

// edges reads "a>b" as an edge between two packages; an empty side is the module itself.
func edges(texts ...string) (out []inventory.Edge) {
	id := func(name string) string {
		if name == "" {
			return ""
		}
		return "g:" + name + "@1"
	}
	for _, text := range texts {
		from, to, _ := strings.Cut(text, ">")
		out = append(out, inventory.Edge{From: id(from), To: id(to)})
	}
	return out
}

// scan lists packages; a name with "!" has an advisory.
func scan(names ...string) []byte {
	var rows []string
	for _, name := range names {
		name, vulnerable := strings.CutSuffix(name, "!")
		records := ""
		if vulnerable {
			records = fmt.Sprintf(`{"id":"GHSA-2222-2222-2222","affected":[{"package":{"ecosystem":"Maven","name":"g:%s"},"ranges":[{"type":"ECOSYSTEM","events":[{"introduced":"0"},{"fixed":"2"}]}]}]}`, name)
		}
		rows = append(rows, fmt.Sprintf(`{"package":{"name":"g:%s","version":"1","ecosystem":"Maven"},"vulnerabilities":[%s]}`, name, records))
	}
	return []byte(`{"results":[{"source":{"type":"sbom"},"packages":[` + strings.Join(rows, ",") + `]}]}`)
}

func describe(l model.Library) string {
	var paths []string
	for _, p := range l.Paths {
		paths = append(paths, p.Workspace+" "+strings.ReplaceAll(strings.Join(p.Chain, ">"), "g:", ""))
	}
	return fmt.Sprintf("%s %s direct=%v %d %s", l.Name, l.Scope, l.Direct, l.PathCount, strings.Join(paths, ", "))
}

// Two modules hold d: app through the test-scoped t, lib by its own declaration.
func two() inventory.Inventory {
	return inventory.Inventory{Releases: []inventory.Releases{{Name: "g:d", Versions: []string{"2"}}, {Name: "g:t", Versions: []string{"2"}}}, Modules: []inventory.Module{
		{Path: "app", Packages: []inventory.Package{packageOf("t", "test", true), packageOf("d", "test", false)}, Edges: edges(">t", "t>d", "d>t")},
		{Path: "lib", Packages: []inventory.Package{packageOf("d", "compile", true)}, Edges: edges(">d", "d>")},
	}}
}

func TestLibraries(t *testing.T) {
	for _, c := range []struct {
		scope string
		want  []string
	}{
		// app has a cycle, and lib an edge back to the module: both are walked once.
		{"all", []string{"g:d prod direct=true 2 lib d, app t>d", "g:t dev direct=true 1 app t"}},
		{"prod", []string{"g:d prod direct=true 1 lib d"}},
		{"dev", []string{"g:t dev direct=true 1 app t"}},
	} {
		libraries, err := Libraries(scan("t!", "d!"), two(), c.scope, facts.ReleaseAgePolicy{})
		var got []string
		for _, l := range libraries {
			got = append(got, describe(l))
		}
		slices.Sort(got)
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%s: %q %v", c.scope, got, err)
		}
	}
}

// A production package that only a test package brings in has its path in every scope that reports it. A
// module with a path of production packages, or in which the package is for tests, adds no such path.
func TestPathThroughDevelopment(t *testing.T) {
	i := inventory.Inventory{Releases: []inventory.Releases{{Name: "g:d", Versions: []string{"2"}}}, Modules: []inventory.Module{
		{Path: ".", Packages: []inventory.Package{packageOf("t", "test", true), packageOf("d", "compile", false)}, Edges: edges(">t", "t>d")},
		{Path: "both", Packages: []inventory.Package{packageOf("c", "compile", true), packageOf("t", "test", true), packageOf("d", "compile", false)}, Edges: edges(">t", "t>d", ">c", "c>d")},
		{Path: "tests", Packages: []inventory.Package{packageOf("d", "test", true)}, Edges: edges(">d")},
	}}
	for scope, want := range map[string]string{
		"all":  "g:d prod direct=true 4 tests d, both c>d, . t>d, both t>d",
		"prod": "g:d prod direct=false 2 both c>d, . t>d",
	} {
		libraries, err := Libraries(scan("t", "d!", "c"), i, scope, facts.ReleaseAgePolicy{})
		if err != nil || len(libraries) != 1 || describe(libraries[0]) != want || libraries[0].DirectnessUnknown {
			t.Errorf("%s: %+v %v", scope, libraries, err)
		}
	}
}

func TestLibrariesCoverage(t *testing.T) {
	libraries, err := Libraries(scan("d!"), two(), "all", facts.ReleaseAgePolicy{})
	var missing NotExamined
	if !errors.As(err, &missing) || missing != 1 || len(libraries) != 1 {
		t.Errorf("%d libraries, %v", len(libraries), err)
	}
	if libraries, err := Libraries(scan("t", "d", "other!"), two(), "all", facts.ReleaseAgePolicy{}); err == nil || libraries != nil || errors.As(err, &missing) {
		t.Errorf("a vulnerable package that the inventory does not hold: %v %v", libraries, err)
	}
}

// Twenty layers of two packages have 2^20 routes. Five are kept and all are counted.
func TestPathsOfManyRoutes(t *testing.T) {
	m := inventory.Module{Path: "."}
	above := []string{""}
	for layer := range 20 {
		names := []string{fmt.Sprint("a", layer), fmt.Sprint("b", layer)}
		for _, name := range names {
			m.Packages = append(m.Packages, packageOf(name, "compile", layer == 0))
			for _, from := range above {
				m.Edges = append(m.Edges, edges(from+">"+name)...)
			}
		}
		above = names
	}
	var names []string
	for _, p := range m.Packages {
		names = append(names, strings.TrimPrefix(p.Name, "g:"))
	}
	libraries, err := Libraries(scan(append(names[:len(names)-1:len(names)-1], "b19!")...), inventory.Inventory{Modules: []inventory.Module{m}, Releases: []inventory.Releases{{Name: "g:b19", Versions: []string{"2"}}}}, "all", facts.ReleaseAgePolicy{})
	if err != nil || len(libraries) != 1 || len(libraries[0].Paths) != maxPaths || libraries[0].PathCount != 1<<19 {
		t.Fatalf("%v %v", libraries, err)
	}
}

// advisoryOf has the ranges and the fix that the OSV-Scanner reader gives: no fix when a range that
// holds the installed version ends in no fixed version.
func advisoryOf(id, installed, affected string) model.Advisory {
	a := model.Advisory{IDs: []string{id}, Affected: affected}
	for part := range strings.SplitSeq(affected, " || ") {
		if inside, _ := model.MavenMatchRange(installed, part); !inside {
			continue
		}
		_, end, ends := strings.Cut(part, "<")
		if !ends || strings.HasPrefix(end, "=") {
			a.Patched = ""
			break
		}
		a.Patched = ">=" + end
	}
	return a
}

func TestPublishedFix(t *testing.T) {
	const (
		target      = "a target"
		notProvided = "no release provides the fix"
		notNamed    = "no fix is named"
	)
	counts := map[string]int{}
	rows := []struct {
		name, installed string
		affected        []string
		releases        []string
		want, change    string
		unresolved      int
		class           string
	}{
		// Libraries as the samples hold them, with a part of their advisories and releases.
		{"spring-core 5.2.7", "5.2.7.RELEASE",
			[]string{">=5.2.0 <5.2.18 || >=5.3.0 <5.3.11", ">=5.2.0 <5.2.19 || >=5.3.0 <5.3.14", "<=5.3.39 || >=6.1.0 <=6.1.21 || >=6.2.0 <6.2.19"},
			[]string{"5.2.18.RELEASE", "5.2.20.RELEASE", "5.2.19.RELEASE", "5.3.14", "6.0.0", "6.2.19"}, "5.2.19.RELEASE", "patch", 1, target},
		{"spring-beans 5.2.7", "5.2.7.RELEASE",
			[]string{"<5.2.20.RELEASE || >=5.3.0 <5.3.18", "<5.2.22.RELEASE || >=5.3.0 <5.3.20", "<=5.2.25.RELEASE || >=5.3.0 <=5.3.39 || >=7.0.0 <7.0.9"},
			[]string{"5.2.20.RELEASE", "5.2.22.RELEASE", "5.2.25.RELEASE", "5.3.20", "7.0.9"}, "5.2.22.RELEASE", "patch", 1, target},
		{"spring-context 5.2.7", "5.2.7.RELEASE",
			[]string{"<5.2.21.RELEASE || >=5.3.0 <5.3.19", "<=5.3.40 || >=6.0.0 <=6.0.24 || >=6.1.0 <6.1.14", "<=5.3.39 || >=6.1.0 <6.1.20"},
			[]string{"5.2.20.RELEASE", "5.2.21.RELEASE", "5.3.19", "6.1.20"}, "5.2.21.RELEASE", "patch", 2, target},
		{"spring-webmvc 5.2.7", "5.2.7.RELEASE",
			[]string{"<5.2.20.RELEASE || >=5.3.0 <5.3.18", "<=5.3.40 || >=6.1.0 <6.1.14"},
			[]string{"5.2.19.RELEASE", "5.2.20.RELEASE", "5.3.18", "6.1.14"}, "5.2.20.RELEASE", "patch", 1, target},
		{"spring-boot-autoconfigure 2.3.1", "2.3.1.RELEASE",
			[]string{"<=2.7.18 || >=3.0.0 <=3.4.13", "<2.5.15 || >=2.6.0 <2.6.15"},
			[]string{"2.3.12.RELEASE", "2.5.14", "2.5.15", "2.6.15", "4.0.0"}, "2.5.15", "minor", 1, target},
		{"jetty-server 9.4.29", "9.4.29.v20200521",
			[]string{"<9.4.41 || >=10.0.0 <10.0.3", ">=9.4.0 <9.4.57.v20241219", ">=9.4.0.v20161208 <=9.4.58.v20250814 || >=10.0.0 <=10.0.26 || >=12.0.0 <12.0.35"},
			[]string{"9.4.41.v20210516", "9.4.57.v20241219", "9.4.58.v20250814", "10.0.0", "12.0.35"}, "9.4.57.v20241219", "patch", 1, target},
		{"htmlunit 2.27: one advisory is set aside, the other is cleared", "2.27",
			[]string{"<3.0.0", "<2.37.0"}, []string{"2.27", "2.36.0", "2.37.0", "2.70.0"}, "2.37.0", "minor", 1, target},
		{"guava 20.0: every later release has a qualifier", "20.0",
			[]string{">=11.0 <24.1.1", "<32.0.0-android"}, []string{"20.0", "24.1.1-android", "24.1.1-jre", "32.0.0-android", "32.0.0-jre"}, "", "unknown", 2, notProvided},
		{"dom4j 1.6.1: the one later release is numbered by date", "1.6.1",
			[]string{"<=1.6.1", "<=1.6.1"}, []string{"1.6.1", "20040902.021138"}, "", "unknown", 2, notNamed},
		{"a fix that only a release numbered by date has", "1.6.1", []string{"<1.7"}, []string{"1.6.1", "20040902.021138"}, "", "unknown", 1, notProvided},
		{"json 20190722: both are numbered by date", "20190722", []string{"<20230227", "<20231013"}, []string{"20190722", "20230227", "20230618", "20231013", "20240303"}, "20231013", "major", 0, target},
		{"spring-core 5.3.39: advisories without a fix only", "5.3.39",
			[]string{">=5.3.0 <=5.3.44 || >=6.2.0 <6.2.11", "<=5.3.39 || >=6.2.0 <6.2.19"}, []string{"5.3.39", "6.0.0", "6.2.19"}, "", "unknown", 2, notNamed},
		{"jackson-databind 2.11.0", "2.11.0",
			[]string{">=2.10.0 <2.18.8 || >=2.19.0 <2.21.4", "<2.12.6.1 || >=2.13.0 <2.13.2.1", ">=2.0.0 <2.18.11 || >=2.19.0 <2.21.7"},
			[]string{"2.12.6.1", "2.18.8", "2.18.11", "2.21.7"}, "2.18.11", "minor", 0, target},
		{"log4j 1.2.17: the package ended before the fix", "1.2.17", []string{">=1.0.4 <2.0", "<=1.2.17"}, []string{"1.2.16", "1.2.17"}, "", "unknown", 2, notProvided},

		// The rule itself.
		{"the next line, where the line of the fix ended", "5.3.20", []string{">=5.3.0 <5.3.42"}, []string{"5.3.39", "6.0.0-M1", "6.0.0", "6.0.1"}, "6.0.0", "major", 0, target},
		{"the flavour of the installed version", "31.1-jre", []string{">=1.0 <32.0.0-android"}, []string{"31.1-jre", "32.0.0-android", "32.0.0-jre", "32.1.0-jre"}, "32.0.0-jre", "major", 0, target},
		{"a last affected version does not move the target", "1.0", []string{"<1.5", "<=1.6"}, []string{"1.5", "1.6", "1.7"}, "1.5", "minor", 1, target},
		{"a later range of an advisory with a fix does", "1.0", []string{"<1.5", "<1.2 || >=1.4 <=1.6"}, []string{"1.2", "1.5", "1.6", "1.7"}, "1.7", "minor", 0, target},
		{"an advisory whose range has no end", "1.0", []string{"<1.5", ">=0.0.0"}, []string{"1.5", "1.6"}, "1.5", "minor", 1, target},
		{"two ranges hold the version, one with a fix", "1.0", []string{"<1.5 || <=1.6"}, []string{"1.5", "1.6", "1.7"}, "1.7", "minor", 1, target},
		{"each advisory is left by another release", "1.0", []string{"<2 || >=3", "<3"}, []string{"2", "3"}, "", "unknown", 2, notProvided},
		{"an older release outside the range is no target", "2.1", []string{">=2.0 <2.5"}, []string{"1.9", "2.1", "2.5"}, "2.5", "minor", 0, target},
		{"a pre-release only", "1.0", []string{"<1.5"}, []string{"1.5-rc1"}, "", "unknown", 1, notProvided},
		{"no release at all", "1.0", []string{"<1.5"}, nil, "", "unknown", 1, notProvided},
		{"ranges that could not be written", "1.0", []string{""}, []string{"1.5"}, "", "unknown", 1, notNamed},
	}
	for _, c := range rows {
		l := model.Library{Name: "g:a", Version: c.installed}
		for n, affected := range c.affected {
			l.Advisories = append(l.Advisories, advisoryOf(fmt.Sprint("GHSA-", n), c.installed, affected))
		}
		fix, _ := publishedFix(l, c.releases)
		if fix.Target != c.want || fix.Available != (c.want != "") || (fix.Package != "") != fix.Available || len(fix.Unresolved) != c.unresolved || fix.Change != c.change {
			t.Errorf("%s: %+v", c.name, fix)
		}
		class := notNamed
		if fix.Target != "" {
			class = target
		} else if NamesFix(l) {
			class = notProvided
		}
		if class != c.class {
			t.Errorf("%s: %s", c.name, class)
		}
		counts[class]++
	}
	if counts[target]+counts[notProvided]+counts[notNamed] != len(rows) || counts[notProvided] == 0 || counts[notNamed] == 0 {
		t.Errorf("%v of %d rows", counts, len(rows))
	}
}

// TestFactsOf gives the facts of each shape of ranges and releases.
func TestFactsOf(t *testing.T) {
	const later = "<=5.3.39 || >=6.1.0 <=6.1.21 || >=6.2.0 <6.2.19 || >=7.0.0 <7.0.8"
	for _, c := range []struct {
		name, installed, target string
		affected                []string
		releases                []string
		want                    Facts
	}{
		{"the newest release of the lowest clean line", "5.2.7.RELEASE", "5.2.20.RELEASE",
			[]string{"<=5.3.40 || >=6.1.0 <6.1.14", later, "<5.2.20.RELEASE || >=6.2.19 <6.2.20 || >=7.0.8 <7.0.9"},
			[]string{"5.2.20.RELEASE", "5.3.39", "6.1.14", "6.2.19", "7.0.8", "7.0.10", "7.0.9", "8.0"}, Facts{Listed: true, Later: 2, Next: "7.0.10", Line: "7", Change: "major"}},
		{"between two ranges", "5.3.0", "", []string{later}, []string{"5.3.39", "6.0.0-M1", "6.0.0", "6.1.0", "7.0.8"}, Facts{Listed: true, Later: 1, Next: "7.0.8", Line: "7", Change: "major"}},
		{"the newest release is affected again", "5.3.0", "", []string{later}, []string{"5.3.39", "6.0.0", "6.1.0", "7.0.7", "8.0-rc1"}, Facts{Listed: true, Later: 1, Newest: "7.0.7"}},
		{"the newest release of the line of the target", "1.0", "1.2", []string{"<=1.4", "<1.2 || >=3.0 <3.1"}, []string{"1.2", "1.5", "2.0", "3.0", "3.1", "3.2"},
			Facts{Listed: true, LastAffected: 1, LastVersions: []string{"1.4"}, Next: "1.5", Line: "1", Change: "minor"}},
		{"the newest release of the line of the target is held", "1.0", "1.2", []string{"<=1.4 || >=1.6 <=1.7", "<1.2 || >=2.1 <2.3"},
			[]string{"1.2", "1.5", "1.7", "2.0", "2.1", "2.3", "2.4", "3.0"}, Facts{Listed: true, LastAffected: 1, LastVersions: []string{"1.7"}, Next: "2.4", Line: "2", Change: "major"}},
		{"a line with two digits follows one with one", "8.5", "9.0", []string{"<=9.4 || >=10.0 <10.2"}, []string{"10.0", "10.2", "11.0", "9.0", "9.4"},
			Facts{Listed: true, Later: 1, Next: "10.2", Line: "10", Change: "major"}},
		{"a last affected version", "1.0", "", []string{"<=1.2", "<=1.5", "<=1.2"}, []string{"1.2", "1.5", "1.6-rc1", "1.6"},
			Facts{Listed: true, LastAffected: 3, LastVersions: []string{"1.2", "1.5"}, Next: "1.6", Line: "1", Change: "minor"}},
		{"no end", "1.0", "", []string{">=0.0.0", ">=0.5 || >=2 <=3"}, []string{"1.0", "9.0"}, Facts{Listed: true, NoEnd: 2, Newest: "9.0"}},
		{"a range that cannot be read", "1.0", "", []string{"", "<=1.2"}, []string{"1.3"}, Facts{Listed: true, Unread: 1, LastAffected: 1, LastVersions: []string{"1.2"}, Newest: "1.3"}},
		{"two ranges hold the version, one with a fix", "1.0", "1.7", []string{"<1.5 || <=1.6"}, []string{"1.5", "1.6", "1.7", "1.8"}, Facts{Listed: true, Outside: 1, Clear: true}},
		{"two ranges hold the version, and no release leaves both", "1.0", "", []string{"<1.5 || <=1.6"}, []string{"1.5", "1.6"}, Facts{Listed: true, Named: 1, Newest: "1.6"}},
		{"only a pre-release", "1.0", "", []string{"<=1.4"}, []string{"1.5-rc1", "2.0-M1"}, Facts{Listed: true, LastAffected: 1, LastVersions: []string{"1.4"}}},
		{"only another kind", "20.0", "", []string{"<32.0.0-android"}, []string{"20.0", "31.1-jre", "33.0.0-jre"}, Facts{Listed: true, Named: 1, OtherKind: true}},
		{"another kind, and it is affected too", "20.0", "", []string{"<32.0.0-android"}, []string{"20.0", "31.1-jre"}, Facts{Listed: true, Named: 1}},
		{"another kind below the one that may follow", "31.0-jre", "", []string{"<=31.0-jre"}, []string{"31.5-android", "32.0-jre"},
			Facts{Listed: true, LastAffected: 1, LastVersions: []string{"31.0-jre"}, Next: "32.0-jre", Line: "32", Change: "major"}},
		{"no release list", "1.0", "", []string{"<=1.4"}, nil, Facts{LastAffected: 1, LastVersions: []string{"1.4"}}},
	} {
		l := model.Library{Name: "g:a", Version: c.installed, Fix: model.Fix{Target: c.target}}
		for n, affected := range c.affected {
			a := advisoryOf(fmt.Sprint("GHSA-", n), c.installed, affected)
			l.Advisories = append(l.Advisories, a)
			if c.target == "" || a.Patched == "" {
				l.Fix.Unresolved = append(l.Fix.Unresolved, a.IDs[0])
			}
		}
		releases := map[string][]string{"g:b": {"99"}}
		if c.releases != nil {
			releases["g:a"] = c.releases
		}
		if got := FactsOf(l, releases); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
}

func TestLibrariesNeedsReleases(t *testing.T) {
	i := two()
	for _, want := range []string{"g:d, ", "g:d, g:t, "} {
		i.Releases = i.Releases[1:]
		if libraries, err := Libraries(scan("t!", "d!"), i, "all", facts.ReleaseAgePolicy{}); err == nil || libraries != nil || !strings.Contains(err.Error(), "no list of releases for "+want) {
			t.Errorf("%v %v", libraries, err)
		}
	}
}

// TestProvided marks a package by the scopes of all modules that need it.
func TestProvided(t *testing.T) {
	module := func(scopes ...string) (m inventory.Module) {
		for n, scope := range scopes {
			if scope != "" {
				m.Packages = append(m.Packages, inventory.Package{Name: string(rune('a' + n)), Version: "1", Scope: scope})
			}
		}
		return m
	}
	got := Provided(inventory.Inventory{Modules: []inventory.Module{module("provided", "provided", "compile", "system"), module("provided", "runtime", "test", "")}})
	want := map[string]string{"a@1": "provided", "b@1": "provided in part", "d@1": "system"}
	if !maps.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
}
