package compare

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/composer"
	"github.com/zazzcode/zazzles/audit/internal/parse/python"
)

const cveReq = "CVE-2024-47081"

func reqAdvisory() Advisory {
	return Advisory{IDs: []string{cveReq, "GHSA-9hjg-9r4m-mvj7", "PYSEC-2026-1872"}, Severity: "", FixVersions: []string{"2.32.4"}, Source: "pip-audit"}
}

func pythonProject(pins string, markers *model.PythonMarkers, records ...Record) Project {
	g := python.CopyGraph("requirements.txt", []byte(pins), nil, nil, true, markers, "prod")
	p := Project{Dir: ".", Ecosystem: "python", Status: "audited", Members: []string{"."}, Tool: "pip-audit", ToolVersion: "2.9.0",
		Lock: &Evidence{Path: "raw/projects/0/requirements.txt", SHA256: Sum([]byte(pins))}, LockTarget: "requirements.txt",
		Passes: []Pass{{Scope: "prod:requirements.txt", Exit: 1, SHA256: strings.Repeat("b", 64)}}, Graph: &g, Records: records,
		Findings: Evidence{Path: "findings.json", SHA256: strings.Repeat("d", 64)}, Pins: python.ListedPins("requirements.txt", []byte(pins))}
	if markers != nil {
		data, _ := Canonical(markers)
		p.Runtime = string(data)
	}
	return p
}

func composerProject(t *testing.T, manifest, lock string, records ...Record) Project {
	t.Helper()
	g, err := composer.CopyGraphOn([]byte(manifest), []byte(lock), "")
	if err != nil {
		t.Fatal(err)
	}
	return Project{Dir: ".", Ecosystem: "php", Status: "audited", Members: []string{"."}, Tool: "composer", ToolVersion: "2.9.2",
		Lock: &Evidence{Path: "raw/projects/0/composer.lock", SHA256: Sum([]byte(lock))}, LockTarget: "composer.lock",
		Passes:  []Pass{{Scope: "all", Exit: 1, SHA256: strings.Repeat("b", 64)}, {Scope: "prod", Exit: 1, SHA256: strings.Repeat("c", 64)}},
		Runtime: "php 8.3", Graph: &g, EdgesAvailable: true, Records: records, Findings: Evidence{Path: "findings.json", SHA256: strings.Repeat("d", 64)}}
}

func TestCompareRecordPrecision(t *testing.T) {
	markers := &model.PythonMarkers{Version: "3.12", Platform: "linux", Machine: "x86_64"}
	vulnerable := pythonProject("requests==2.32.3\nflask==3.1.3\n", markers, rec("requests", "2.32.3", reqAdvisory()))
	for _, tc := range []struct {
		name  string
		after Project
		// want lists the advisory rows; copy and member counts must stay unknown.
		want  []string
		tally Tally
	}{
		{"fix preview alone leaves the pin affected", pythonProject("requests==2.32.3\nflask==3.1.3\n", markers, rec("requests", "2.32.3", reqAdvisory())),
			[]string{"remaining/record/same_version"}, Tally{BeforeAffected: 1, AfterAffected: 1, Remaining: 1, Survivors: 1}},
		{"actual pin change clears at record precision", pythonProject("requests==2.32.4\nflask==3.1.3\n", markers),
			[]string{"cleared/record/replacement+frozen_source"}, Tally{BeforeAffected: 1, Cleared: 1}},
		{"generated pins with changed hashes only", pythonProject("requests==2.32.3 --hash=sha256:00\nflask==3.1.3 --hash=sha256:11\n", markers, rec("requests", "2.32.3", reqAdvisory())),
			[]string{"remaining/record/same_version"}, Tally{BeforeAffected: 1, AfterAffected: 1, Remaining: 1, Survivors: 1}},
		{"feed omission at the same pin", pythonProject("requests==2.32.3\nflask==3.1.3\n", markers),
			[]string{"inconclusive/inconclusive/same_version"}, Tally{BeforeAffected: 1, Inconclusive: 1}},
		{"marker environment changed", pythonProject("requests==2.32.4\nflask==3.1.3\n", &model.PythonMarkers{Version: "3.13", Platform: "linux", Machine: "x86_64"}),
			[]string{"inconclusive/inconclusive/replacement"}, Tally{BeforeAffected: 1, Inconclusive: 1}},
		{"removed pin with a complete list", pythonProject("flask==3.1.3\n", markers),
			[]string{"cleared/record/record_removed"}, Tally{BeforeAffected: 1, Cleared: 1}},
		{"pin still below the fix", pythonProject("requests==2.32.3.1\nflask==3.1.3\n", markers),
			[]string{"inconclusive/inconclusive/replacement"}, Tally{BeforeAffected: 1, Inconclusive: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := sideOf("py-before", vulnerable), sideOf("py-after-"+tc.name, tc.after)
			bound(before, after)
			freeze(before, after)
			res := run(t, before, after, nil)
			if got := advisoryRows(res, "requests"); !slices.Equal(got, tc.want) {
				t.Fatalf("rows %v, want %v", got, tc.want)
			}
			wantTally(t, "record", res.Summary.Counts.Record.Whole, tc.tally)
			if res.Summary.Counts.Copy.Whole != nil {
				t.Fatalf("a record-only comparison invented copy counts: %+v", res.Summary.Counts.Copy)
			}
		})
	}
	t.Run("pin change on a live feed clears on the before predicate", func(t *testing.T) {
		// Key: nothing evidences the advisory in the changed state, so a pin bump outside the
		// baseline range clears only on the weaker before_predicate basis.
		before, after := sideOf("py-before", vulnerable), sideOf("py-live", pythonProject("requests==2.32.4\nflask==3.1.3\n", markers))
		bound(before, after)
		res := run(t, before, after, nil)
		if got := advisoryRows(res, "requests"); !slices.Equal(got, []string{"cleared/record/replacement+before_predicate"}) {
			t.Fatalf("rows %v", got)
		}
		if r := rowsWith(res, KindAdvisory, "successor_outside_before_predicate"); len(r) != 1 {
			t.Fatalf("missing live-feed reason: %v", advisoryRows(res, ""))
		}
	})
	t.Run("unobserved environment on both sides", func(t *testing.T) {
		// Key: neither side captured markers, so nothing shows the pins were evaluated for one
		// environment: the pin bump stays inconclusive even on a frozen source.
		before := sideOf("py-nomarkers", pythonProject("requests==2.32.3\nflask==3.1.3\n", nil, rec("requests", "2.32.3", reqAdvisory())))
		after := sideOf("py-nomarkers-after", pythonProject("requests==2.32.4\nflask==3.1.3\n", nil))
		bound(before, after)
		freeze(before, after)
		res := run(t, before, after, nil)
		if got := advisoryRows(res, "requests"); !slices.Equal(got, []string{"inconclusive/inconclusive/replacement"}) ||
			len(rowsWith(res, KindAdvisory, "environment_unobserved")) != 1 {
			t.Fatalf("rows %v", got)
		}
	})
	t.Run("several fix versions need the successor's own release line", func(t *testing.T) {
		branches := func(name string, fixes ...string) Advisory {
			return Advisory{IDs: []string{"PYSEC-2026-" + name}, FixVersions: fixes, Source: "pip-audit"}
		}
		for _, tc := range []struct {
			from, to string
			fixes    []string
			affected bool
			ok       bool
		}{
			{"3.2.24", "4.2.10", []string{"3.2.25", "4.2.11"}, false, false}, // lower line's fix only
			{"3.2.24", "3.2.25", []string{"3.2.25", "4.2.11"}, false, true},  // own line's fix
			{"3.2.24", "4.2.11", []string{"3.2.25", "4.2.11"}, false, true},  // highest fix
			{"2.32.3", "2.32.4", []string{"2.32.4"}, false, true},            // single fix
			{"2.32.3", "2.32.3.1", []string{"2.32.4"}, true, true},           // below the single fix
		} {
			affected, ok := evaluate(model.MatchPythonSpecifier, "python", &[]Advisory{branches(tc.to, tc.fixes...)}[0], tc.from, tc.to)
			if affected != tc.affected || ok != tc.ok {
				t.Errorf("%s -> %s with fixes %v: affected %v supported %v, want %v %v", tc.from, tc.to, tc.fixes, affected, ok, tc.affected, tc.ok)
			}
		}
	})
	t.Run("unsupported inventory stays inconclusive", func(t *testing.T) {
		after := pythonProject("requests==2.32.4\n", markers)
		after.Graph, after.GraphReason = nil, "pin_snapshot_unavailable"
		before, a := sideOf("py-before", vulnerable), sideOf("py-none", after)
		bound(before, a)
		res := run(t, before, a, nil)
		if got := advisoryRows(res, "requests"); !slices.Equal(got, []string{"inconclusive/inconclusive/inventory_unavailable"}) {
			t.Fatalf("rows %v", got)
		}
	})
	t.Run("composer packages, dev and replace", func(t *testing.T) {
		manifest := `{"require":{"php":">=8.1","acme/lib":"^1.0"},"require-dev":{"acme/devtool":"^2.0"}}`
		lock := func(lib, dev, extra string) string {
			return `{"packages":[{"name":"acme/lib","version":"` + lib + `"` + extra + `}],"packages-dev":[{"name":"acme/devtool","version":"` + dev + `"}]}`
		}
		libAdv := Advisory{IDs: []string{"PKSA-aaaa-bbbb-cccc", "CVE-2026-1"}, Severity: "high", Affected: ">=1.0.0,<1.2.0", Source: "composer"}
		devAdv := Advisory{IDs: []string{"PKSA-dddd-eeee-ffff"}, Severity: "low", Affected: "<2.1.0", Source: "composer"}
		before := sideOf("php-before", composerProject(t, manifest, lock("1.1.0", "2.0.0", ""),
			rec("acme/lib", "1.1.0", libAdv), Record{Name: "acme/devtool", Version: "2.0.0", Scope: "dev", Advisories: []Advisory{devAdv}}))
		after := sideOf("php-after", composerProject(t, manifest, lock("1.2.0", "2.0.0", ""),
			Record{Name: "acme/devtool", Version: "2.0.0", Scope: "dev", Advisories: []Advisory{devAdv}}))
		bound(before, after)
		freeze(before, after)
		res := run(t, before, after, nil)
		if got := advisoryRows(res, "acme/lib"); !slices.Equal(got, []string{"cleared/record/replacement+frozen_source"}) {
			t.Fatalf("lib rows %v", got)
		}
		if got := advisoryRows(res, "acme/devtool"); !slices.Equal(got, []string{"remaining/record/same_version"}) {
			t.Fatalf("dev rows %v", got)
		}
		wantTally(t, "composer", res.Summary.Counts.Record.Whole, Tally{BeforeAffected: 2, AfterAffected: 1, Cleared: 1, Remaining: 1, Survivors: 1})
		// A provider replacing the package after cannot prove a clear, and a changed PHP
		// platform makes every replacement inconclusive.
		provided := composerProject(t, manifest, lock("1.2.0", "2.0.0", `,"replace":{"acme/lib":"self.version"}`),
			Record{Name: "acme/devtool", Version: "2.0.0", Scope: "dev", Advisories: []Advisory{devAdv}})
		provided.Provided = []string{"acme/lib"}
		res = run(t, before, sideOf("php-provided", provided), nil)
		if got := advisoryRows(res, "acme/lib"); !slices.Equal(got, []string{"inconclusive/inconclusive/replacement"}) {
			t.Fatalf("provided rows %v", got)
		}
		platform := composerProject(t, manifest, lock("1.2.0", "2.0.0", ""))
		platform.Runtime = "php 8.4"
		res = run(t, before, sideOf("php-platform", platform), nil)
		if clears(res) != 0 || len(rowsWith(res, KindPolicy, "runtime_changed")) != 1 {
			t.Fatalf("platform change: clears %d rows %v", clears(res), advisoryRows(res, ""))
		}
	})
}

// PHP projects are judged by Composer's version rules, not by Python's.
func TestCompareComposerRanges(t *testing.T) {
	t.Run("composer ranges follow Composer's rules", func(t *testing.T) {
		// Key: Packagist joins the ranges of several release lines with a single |, which Python's
		// specifiers cannot read. Composer counts a prerelease of the lower bound as affected, so
		// 2.0.0-beta1 must not clear; Audit reads no prerelease and leaves each one undecided.
		const lines, single = ">=1.0.0,<1.2.0|>=2.0.0,<2.3.0", ">=1.0.0,<1.2.0"
		side := func(name, version string, records ...Record) *Side {
			return sideOf(name, composerProject(t, `{"require":{"php":">=8.1","acme/lib":"*"}}`,
				`{"packages":[{"name":"acme/lib","version":"`+version+`"}],"packages-dev":[]}`, records...))
		}
		const cleared, undecided = "cleared/record/replacement", "inconclusive/inconclusive/replacement"
		for _, tc := range []struct{ name, affected, from, to, frozen, live, reason string }{
			{"fixed on its own line", lines, "1.1.0", "1.2.0", cleared + "+frozen_source", cleared + "+before_predicate", ""},
			{"moved into the next affected line", lines, "1.1.0", "2.1.0", undecided, undecided, ReasonPredicateContradictsDetector},
			{"fixed on the next line", lines, "1.1.0", "v2.3.0", cleared + "+frozen_source", cleared + "+before_predicate", ""},
			{"stable suffix", single, "1.1.0", "1.2.0-stable", cleared + "+frozen_source", cleared + "+before_predicate", ""},
			{"prerelease of the fix, one line", single, "1.1.0", "1.2.0-beta1", undecided, undecided, ReasonPredicateUnsupported},
			{"prerelease of the fix, two lines", lines, "1.1.0", "1.2.0-RC1", undecided, undecided, ReasonPredicateUnsupported},
			{"prerelease of the lower bound", ">=2.0.0,<2.3.0", "2.1.0", "2.0.0-beta1", undecided, undecided, ReasonPredicateUnsupported},
			{"range from a prerelease", ">=5.0.0-RC1,<5.11.0", "5.10.0", "5.11.0", cleared + "+frozen_source", cleared + "+before_predicate", ""},
			{"range to a dev version", "<=5.4.3-dev", "5.4.2", "5.4.4", cleared + "+frozen_source", cleared + "+before_predicate", ""},
			{"from a patch to a release", "<2.4.8", "2.4.7-p3", "2.4.8", cleared + "+frozen_source", cleared + "+before_predicate", ""},
			{"from a branch to a release", "<2.4.8", "dev-main", "2.4.8", cleared + "+frozen_source", cleared + "+before_predicate", ""},
			{"below a patch bound", "<2.4.8-p3", "2.4.7", "2.4.8", undecided, undecided, ReasonPredicateContradictsDetector},
		} {
			adv := Advisory{IDs: []string{"PKSA-aaaa-bbbb-cccc"}, Severity: "high", Affected: tc.affected, Source: "composer"}
			for _, frozen := range []bool{true, false} {
				before, after := side("php-range-"+tc.from, tc.from, rec("acme/lib", tc.from, adv)), side("php-range-"+tc.to, tc.to)
				bound(before, after)
				want := tc.live
				if frozen {
					freeze(before, after)
					want = tc.frozen
				}
				res := run(t, before, after, nil)
				if got := advisoryRows(res, "acme/lib"); !slices.Equal(got, []string{want}) {
					t.Errorf("%s (frozen %v): rows %v, want %s", tc.name, frozen, got, want)
				}
				if tc.reason != "" && len(rowsWith(res, KindAdvisory, tc.reason)) != 1 {
					t.Errorf("%s (frozen %v): no row with reason %s", tc.name, frozen, tc.reason)
				}
			}
		}
	})
	t.Run("composer fix versions compare only stable releases", func(t *testing.T) {
		for _, tc := range []struct {
			from, to     string
			affected, ok bool
		}{
			{"8.0.0", "10.0.0", false, true},
			{"8.0.0", "9.0.0", true, true},
			{"8.0.0", "10.0.0-RC1", false, false},
			{"8.0.0", "dev-main", false, false},
			{"8.0.0-p1", "10.0.0", false, false},
		} {
			fix := &Advisory{FixVersions: []string{"10.0.0"}}
			if affected, ok := evaluate(matcherFor("php"), "php", fix, tc.from, tc.to); affected != tc.affected || ok != tc.ok {
				t.Errorf("%s -> %s: affected %v supported %v, want %v %v", tc.from, tc.to, affected, ok, tc.affected, tc.ok)
			}
		}
	})
}
