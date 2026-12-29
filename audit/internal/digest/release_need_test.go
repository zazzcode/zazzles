package digest

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// movedBy is a project with a package that hosts bring in, one copy for each target release.
func movedBy(t *testing.T, targets ...string) *fixture {
	t.Helper()
	f := newFixture(t)
	var covered []string
	for i, target := range targets {
		host := fmt.Sprintf("zz-host-%d", i)
		f.declare(host, "^1.0.0", "prod", "1.0.0")
		location := loc(host + "/node_modules/zz-kind")
		f.affected(location, "zz-kind", "1.0.0", "prod", "high", host)
		f.action("child-refresh", "zz-kind", location, "1.0.0", target, "minor", "rec-1")
		covered = append(covered, location)
	}
	f.rec("rec-1", "zz-host-0", "candidate-found", covered...)
	f.cover(covered...)
	return f
}

func engines(value string) ReleaseFacts {
	return ReleaseFacts{Engines: map[string]string{"node": value}}
}

func TestPackageRowSaysWhatItsReleasesNeed(t *testing.T) {
	const kind = "pkg:.:refresh:zz-kind"
	releases := map[string]ReleaseFacts{
		"1.1.0":  engines(">=20"),
		"1.2.0":  {Engines: map[string]string{"node": "^20.19.0 || >=22.12.0", "npm": ">=9"}},
		"1.3.0":  engines(">=26"),
		"1.4.0":  engines("the newest"),
		"1.5.0":  {Engines: map[string]string{}},
		"1.6.0":  {Published: "2026-03-04T00:00:00Z"}, // its requirement could not be read
		"1.8.0":  {Engines: map[string]string{"npm": ">=9"}},
		"1.10.0": engines(">=99"), // no copy moves to it
	}
	f := movedBy(t, "1.8.0", "1.1.0", "1.2.0", "1.3.0", "1.4.0", "1.5.0", "1.6.0", "1.7.0", "1.1.0")
	f.runtime("22.0.0", "24.x")
	f.packages["zz-kind"] = PackageFacts{Releases: releases}
	want := []PackageRelease{
		{"1.1.0", map[string]string{"node": ">=20"}, runtimeMet},
		{"1.2.0", map[string]string{"node": "^20.19.0 || >=22.12.0", "npm": ">=9"}, runtimeNeeds},
		{"1.3.0", map[string]string{"node": ">=26"}, runtimeExceeds},
		{"1.4.0", map[string]string{"node": "the newest"}, runtimeUnknown},
		{"1.5.0", nil, runtimeMet},
		{"1.8.0", map[string]string{"npm": ">=9"}, runtimeMet},
	}
	if got := byID(built(t, f.input()).Records)[kind].Package.Releases; !reflect.DeepEqual(got, want) {
		t.Errorf("releases\n%+v, want\n%+v", got, want)
	}

	// The project states no runtime: only what every released line admits is met.
	for value, want := range map[string]string{">=18": runtimeMet, ">=22": runtimeNeeds} {
		f := movedBy(t, "1.1.0")
		f.runtime("", "24.x")
		f.packages["zz-kind"] = PackageFacts{Releases: map[string]ReleaseFacts{"1.1.0": engines(value)}}
		in := f.input()
		in.RuntimeLines = map[string][]string{"node": {"18", "20", "22", "24"}}
		got := byID(built(t, in).Records)[kind].Package
		if got.To != "1.1.0" || len(got.Releases) != 1 || got.Releases[0].RuntimeStatus != want {
			t.Errorf("%s without a stated runtime: %+v, want %s", value, got, want)
		}
	}

	// Without saved inputs nothing is said.
	if got := byID(built(t, movedBy(t, "1.1.0").input()).Records)[kind].Package.Releases; got != nil {
		t.Errorf("releases without evidence: %+v", got)
	}
}

func TestRowOverItsLimitLosesTheReleasesFirst(t *testing.T) {
	releases := []PackageRelease{{"1.1.0", map[string]string{"node": ">=" + strings.Repeat("1", 200)}, runtimeUnknown}}
	row := func(controllers int, releases []PackageRelease) Record {
		r := byID(built(t, movedBy(t, "1.1.0").input()).Records)["pkg:.:refresh:zz-kind"]
		r.EcosystemDetail = maps.Clone(r.EcosystemDetail)
		for i := range controllers {
			r.Package.Controllers = append(r.Package.Controllers, fmt.Sprintf("dep:package.json:zz-controller-%040d", i))
		}
		r.Package.Releases = releases
		return r
	}
	most := 0
	for recordFits(row(most+1, nil)) {
		most++
	}
	small := row(0, slices.Clone(releases))
	if !fitRecord(&small) || !reflect.DeepEqual(small.Package.Releases, releases) {
		t.Errorf("a row that fits lost its releases: %+v", small.Package)
	}
	// A row that fits without the field loses nothing else. One that does not is cut as it was before.
	for _, controllers := range []int{most, most + 1} {
		got, want := row(controllers, releases), row(controllers, nil)
		if recordFits(got) || !fitRecord(&got) || !fitRecord(&want) || !reflect.DeepEqual(got, want) {
			t.Errorf("%d controllers:\n%+v\n%+v, want\n%+v\n%+v", controllers, got, got.Package, want, want.Package)
		}
		if cut := len(want.Clears.Refs) == 0; cut != (controllers > most) {
			t.Errorf("%d controllers: references %v", controllers, want.Clears.Refs)
		}
	}
}
