package freshness

import (
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"
)

// What a release needs of the runtime counts as read only for the reasons that say so. The table names every
// reason that the client saves, so a new one needs an answer here, and is "not read" until then.
func TestRuntimeNeedOfEachReason(t *testing.T) {
	type read struct{ stated, missing bool } // with the entry of the runtime, and without it
	want := map[string]read{
		"":                                  {true, true},
		"artifact_dependencies_ambiguous":   {true, true},
		"metadata_limit":                    {true, true},
		"metadata_unavailable":              {true, true},
		"metadata_timeout":                  {true, true},
		"release_identity_unverified":       {false, false},
		"release_dependencies_unknown":      {true, false},
		"dependency_selector_unknown":       {true, false},
		"platform_selector_unknown":         {true, false},
		"virtual_or_conflicting_dependency": {true, false},
	}
	if got := slices.Sorted(maps.Keys(dependencyReasons)); !slices.Equal(got, slices.Sorted(maps.Keys(want))) {
		t.Fatalf("the reasons are %v", got)
	}
	for _, registry := range []struct{ ecosystem, selector, version string }{{"composer", "php", "1.3.0"}, {"python", "python_full_version", "1.3.0"}} {
		stated := map[string]string{registry.selector: ">=3"}
		check := func(release CandidateRelease, want, known bool) {
			t.Helper()
			got := release.RuntimeNeed()
			if (got != nil) != want || want && !maps.Equal(got, release.Engines) {
				t.Errorf("%s: %+v gives %#v, want read %t", registry.ecosystem, release, got, want)
			}
			if validRegistryRelease(registry.ecosystem, registry.version, release) != known {
				t.Errorf("%s: %+v is saved: want %t", registry.ecosystem, release, known)
			}
		}
		for reason, read := range want {
			check(CandidateRelease{Engines: stated, DependencyReason: reason}, read.stated, true)
			check(CandidateRelease{Engines: map[string]string{}, DependencyReason: reason}, read.missing, true)
		}
		// Neither a reason that nobody has judged nor a release that cannot be used says what it needs.
		check(CandidateRelease{Engines: stated, DependencyReason: "zz_new_reason"}, false, false)
		for _, engines := range []map[string]string{stated, {}} {
			for _, reason := range ineligibleReasons {
				check(CandidateRelease{Engines: engines, Ineligible: reason}, false, true)
			}
			for _, reason := range eligibilityReasons {
				check(CandidateRelease{Engines: engines, EligibilityUnknown: reason}, false, true)
			}
			check(CandidateRelease{Engines: engines, Ineligible: "zz_new_reason"}, false, false)
			check(CandidateRelease{Engines: engines, EligibilityUnknown: "zz_new_reason"}, false, false)
		}
	}
	// npm states no reason. A manifest that leaves the field out asks for nothing.
	if got := (CandidateRelease{OmittedFields: []string{"engines"}}).RuntimeNeed(); got == nil || len(got) != 0 {
		t.Errorf("a manifest without engines gives %#v", got)
	}
	if got := (CandidateRelease{}).RuntimeNeed(); got != nil {
		t.Errorf("engines that were not read give %#v", got)
	}
}

// Packagist releases whose requirement of PHP was left out, by the reader itself.
func TestRuntimeNeedAsPackagistStatesIt(t *testing.T) {
	for body, want := range map[string]map[string]string{
		`"require":{"php":">=8.1","zz/other":"^1"}`:                             {"php": ">=8.1"},
		`"require":{"zz/other":"^1"}`:                                           {},
		`"require":{"php":">=8.4@dev"}`:                                         nil,
		`"require":{"php":">=8.4@dev","ext-json":"*"}`:                          nil,
		`"require":{"php":">=8.4@dev"},"conflict":{"ext-psr":"<1"}`:             nil,
		`"require":{"php":">=8.1"},"conflict":{"ext-psr":"<1"}`:                 {"php": ">=8.1"},
		`"require":{},"conflict":{"php":"<8.4"}`:                                nil,
		`"require":{"php":">=8.1","zz/other":"dev-main@dev"}`:                   {"php": ">=8.1"},
		`"require":"none"`:                                                      nil,
		`"require":{"ext-json":"*"},"conflict":{"zz/other":"<2"}`:               {"ext-json": "*"},
		`"require":{"ext-json":"*"},"provide":{"psr/log-implementation":"1|2"}`: {"ext-json": "*"},
		`"require":{"ext-json":"*"},"provide":{"ext-mbstring":"*"}`:             nil,
	} {
		record := readPackagist([]byte(`{"packages":{"zz/kind":[{"name":"zz/kind","version":"1.3.0",`+body+`}]}}`), "zz/kind", time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
		if got := record.Releases["1.3.0"].RuntimeNeed(); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %#v, want %#v (%s)", body, got, want, record.Releases["1.3.0"].DependencyReason)
		}
	}
}

// An npm package is kept by its name. A name that no reader takes has no key and is never read as one.
func TestCandidateKey(t *testing.T) {
	snapshot := CandidateSnapshot{Packages: map[string]CandidatePackage{}, Registries: map[string]CandidatePackage{}}
	for _, tc := range []struct{ ecosystem, name, key string }{
		{"", "zz-kind", "zz-kind"}, {"npm", "@zz/kind", "@zz/kind"}, {"pnpm", "zz-kind", "zz-kind"}, {"yarn", "zz-kind", "zz-kind"},
		{"python", "zz-kind", "python/pypi.org/zz-kind"}, {"composer", "zz/kind", "composer/repo.packagist.org/zz/kind"},
		{"python", "Zz_Kind", ""}, {"composer", "zz-kind", ""}, {"java", "zz-kind", ""}, {"maven", "zz-kind", ""},
	} {
		if got := CandidateKey(tc.ecosystem, tc.name); got != tc.key {
			t.Errorf("%s %s: %q, want %q", tc.ecosystem, tc.name, got, tc.key)
		}
		snapshot.Packages["zz-kind"], snapshot.Packages["@zz/kind"], snapshot.Packages["Zz_Kind"] = CandidatePackage{Reason: "npm"}, CandidatePackage{Reason: "npm"}, CandidatePackage{Reason: "npm"}
		snapshot.Registries["python/pypi.org/zz-kind"], snapshot.Registries["composer/repo.packagist.org/zz/kind"] = CandidatePackage{Reason: "python"}, CandidatePackage{Reason: "composer"}
		want := tc.ecosystem
		if want != "python" && want != "composer" {
			want = "npm"
		}
		if tc.key == "" {
			want = ""
		}
		if got, held := snapshot.Package(tc.ecosystem, tc.name); held != (want != "") || got.Reason != want {
			t.Errorf("%s %s: held %t, from %q", tc.ecosystem, tc.name, held, got.Reason)
		}
	}
}
