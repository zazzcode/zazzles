package facts

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// pythonAdvisory is a pip-audit advisory with its fix list and, when interval is set, its own
// captured OSV record for the package.
func pythonAdvisory(id string, fixes []string, interval ...model.OSVRangeEvent) model.Advisory {
	advisory := model.Advisory{IDs: []string{id}, FixVersions: fixes}
	if len(interval) > 0 {
		advisory.Enrichment = &model.Enrichment{OSV: &model.OSVDetail{ID: id, Affected: []model.OSVAffected{{
			Ecosystem: "PyPI", Package: "requests",
			Ranges: []model.OSVRange{{Type: "ECOSYSTEM", Events: interval}},
		}}}}
	}
	return advisory
}

// pythonSearch indexes one flat requirement's advisories the way evaluateCandidates does.
func pythonSearch(t *testing.T, advisories ...model.Advisory) *candidateSearch {
	t.Helper()
	library := model.Library{Name: "requests", Version: "2.32.3", Advisories: advisories}
	project := model.Project{Dir: ".", Ecosystem: "python", Libraries: []model.Library{library}}
	evidence := &packageEvidence{advisory: map[string]advisoryEvidence{}}
	for _, advisory := range advisories {
		ids := map[string]bool{}
		for _, id := range advisory.IDs {
			ids[id] = true
		}
		evidence.advisory[originalAdvisoryID(advisory.IDs)] = advisoryEvidence{ids: ids, ranges: map[string]bool{"": true}}
	}
	policy := VersionPolicy{Match: model.MatchPythonSpecifier, Valid: model.IsPythonVersion,
		Stable: model.StablePythonVersion, ChangeSize: model.PythonChangeSize,
		Compare: func(a, b string) int { result, _ := model.ComparePythonVersions(a, b); return result }}
	return &candidateSearch{packages: map[string]*packageEvidence{"requests": evidence}, policy: &policy,
		osv: candidateOSV(project), exactFixes: candidateExactFixes(project), advisoryOSV: candidateAdvisoryOSV(project, &policy),
		advisoriesLoaded: map[string]bool{"requests": false}}
}

// A pip-audit record lists fixed versions without an interval. A release that is not one of
// them clears it only through the same advisory's captured OSV interval.
func TestPythonAdvisoryDecidedByOwnInterval(t *testing.T) {
	copy := Copy{Name: "requests", Version: "2.32.3"}
	withIntervals := pythonSearch(t,
		pythonAdvisory("GHSA-a", []string{"2.32.4"}, model.OSVRangeEvent{Introduced: "0"}, model.OSVRangeEvent{Fixed: "2.32.4"}),
		pythonAdvisory("GHSA-b", []string{"2.33.0"}, model.OSVRangeEvent{Introduced: "0"}, model.OSVRangeEvent{Fixed: "2.33.0"}))
	for _, tc := range []struct{ version, result, reason string }{
		{"2.33.0", clears, ""},
		{"2.34.1", clears, ""},
		{"2.32.4", rejected, "affected_release"},
	} {
		result, reason := withIntervals.classifyVersion(copy, tc.version)
		if result != tc.result || reason != tc.reason {
			t.Errorf("%s: got %s %q, want %s %q", tc.version, result, reason, tc.result, tc.reason)
		}
	}

	// A commit range beside the version range does not hide the version range.
	withGit := pythonAdvisory("GHSA-a", []string{"2.32.4"}, model.OSVRangeEvent{Introduced: "0"}, model.OSVRangeEvent{Fixed: "2.32.4"})
	entry := &withGit.Enrichment.OSV.Affected[0]
	entry.Ranges = append(entry.Ranges, model.OSVRange{Type: "GIT", Repo: "https://example.test/requests",
		Events: []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: "abc123"}}})
	if result, reason := pythonSearch(t, withGit).classifyVersion(copy, "2.33.0"); result != clears {
		t.Errorf("commit range kept the release undecided: %s %q", result, reason)
	}

	// Commit ranges with no version range keep the advisory undecided, with or without an explicit
	// version list: a list taken from repository tags can miss a published release.
	for _, versions := range [][]string{nil, {"2.32.3"}} {
		gitOnly := pythonAdvisory("GHSA-c", []string{"2.32.4"})
		gitOnly.Enrichment = &model.Enrichment{OSV: &model.OSVDetail{ID: "GHSA-c", Affected: []model.OSVAffected{{
			Ecosystem: "PyPI", Package: "requests", Versions: versions,
			Ranges: []model.OSVRange{{Type: "GIT", Repo: "https://example.test/requests", Events: []model.OSVRangeEvent{{Introduced: "abc123"}}}},
		}}}}
		search := pythonSearch(t, gitOnly)
		if result, reason := search.classifyVersion(copy, "2.33.0"); result != unknown || reason != "advisory_range_unknown" {
			t.Errorf("commit ranges only, versions %v: got %s %q, want unknown advisory_range_unknown", versions, result, reason)
		}
		// The audit tool's exact fix settles its own advisory despite the undecidable entry.
		if result, reason := search.classifyVersion(copy, "2.32.4"); result != clears {
			t.Errorf("exact fix beside commit ranges only, versions %v: got %s %q, want clears", versions, result, reason)
		}
	}

	// The published copy of a settled advisory, under an alias and shaped as published records
	// are (no repository, normalized name), is settled with it.
	aliased := pythonAdvisory("GHSA-c", []string{"2.32.4"})
	aliased.IDs = append(aliased.IDs, "PYSEC-C")
	aliasSearch := pythonSearch(t, aliased)
	aliasSearch.keepTagRanges = true
	aliasSearch.mergeAdvisories("requests", ReleaseSnapshot{Advisories: []PackageAdvisory{{ID: "PYSEC-C", Affected: []model.OSVAffected{{
		Ecosystem: "PyPI", Package: "requests", Versions: []string{"2.32.3"},
		Ranges: []model.OSVRange{{Type: "GIT", Events: []model.OSVRangeEvent{{Introduced: "abc123"}}}},
	}}}}})
	if result, reason := aliasSearch.classifyVersion(copy, "2.32.4"); result != clears {
		t.Errorf("exact fix beside its published copy: got %s %q, want clears", result, reason)
	}
	if result, reason := aliasSearch.classifyVersion(copy, "2.33.0"); result != unknown || reason != "advisory_range_unknown" {
		t.Errorf("release past the exact fix: got %s %q, want unknown advisory_range_unknown", result, reason)
	}

	// The advisory's own interval still rejects the exact fix it names as affected.
	disagrees := pythonSearch(t, pythonAdvisory("GHSA-d", []string{"2.32.4"}, model.OSVRangeEvent{Introduced: "0"}, model.OSVRangeEvent{Fixed: "2.32.5"}))
	if result, reason := disagrees.classifyVersion(copy, "2.32.4"); result != rejected || reason != "affected_release" {
		t.Errorf("exact fix inside its own interval: got %s %q, want rejected affected_release", result, reason)
	}

	// A published PyPI advisory with commit ranges and only a version list stays undecided too.
	published := pythonSearch(t, pythonAdvisory("GHSA-a", []string{"2.32.4"}, model.OSVRangeEvent{Introduced: "0"}, model.OSVRangeEvent{Fixed: "2.32.4"}))
	published.keepTagRanges = true
	published.mergeAdvisories("requests", ReleaseSnapshot{Advisories: []PackageAdvisory{{ID: "PYSEC-X", Affected: []model.OSVAffected{{
		Ecosystem: "PyPI", Package: "requests", Versions: []string{"2.32.3"},
		Ranges: []model.OSVRange{{Type: "GIT", Repo: "https://example.test/requests", Events: []model.OSVRangeEvent{{Introduced: "abc123"}}}},
	}}}}})
	if result, reason := published.classifyVersion(copy, "2.33.0"); result != unknown || reason != "advisory_range_unknown" {
		t.Errorf("published commit ranges with a tag list: got %s %q, want unknown advisory_range_unknown", result, reason)
	}

	// An open interval, an advisory with no fixed release, affects every later release.
	open := pythonSearch(t, pythonAdvisory("CVE-2025-0002", nil, model.OSVRangeEvent{Introduced: "0"}))
	if result, reason := open.classifyVersion(copy, "2.33.0"); result != rejected || reason != "affected_release" {
		t.Errorf("open interval: got %s %q, want rejected affected_release", result, reason)
	}

	// An advisory with no captured OSV record stays undecided.
	noInterval := pythonSearch(t,
		pythonAdvisory("GHSA-a", []string{"2.32.4"}, model.OSVRangeEvent{Introduced: "0"}, model.OSVRangeEvent{Fixed: "2.32.4"}),
		pythonAdvisory("CVE-2025-0001", nil))
	if result, reason := noInterval.classifyVersion(copy, "2.33.0"); result != unknown || reason != "advisory_range_unknown" {
		t.Errorf("advisory without interval: got %s %q, want unknown advisory_range_unknown", result, reason)
	}

	// An exact listed fix still clears its own advisory without an interval.
	exactOnly := pythonSearch(t, pythonAdvisory("GHSA-b", []string{"2.33.0"}))
	if result, _ := exactOnly.classifyVersion(copy, "2.33.0"); result != clears {
		t.Errorf("exact fix: got %s, want clears", result)
	}
	if result, _ := exactOnly.classifyVersion(copy, "2.34.0"); result != unknown {
		t.Errorf("release past an exact fix without interval: got %s, want unknown", result)
	}
}

// An alias's range clears a release only when it holds the installed version, 2.32.3.
func TestAliasRangeMustHoldInstalledVersion(t *testing.T) {
	copy := Copy{Name: "requests", Version: "2.32.3"}
	for last, want := range map[string]string{"2.32.4": clears, "2.31.0": unknown} {
		advisory := pythonAdvisory("CVE-2025-0001", nil, model.OSVRangeEvent{Introduced: "0"}, model.OSVRangeEvent{LastAffected: last})
		advisory.Enrichment.OSV.Affected[0].Record = "PYSEC-2025-1"
		if result, reason := pythonSearch(t, advisory).classifyVersion(copy, "2.33.0"); result != want {
			t.Errorf("last affected %s: got %s %q, want %s", last, result, reason, want)
		}
	}
	// A list of versions in the record of an alias has no end.
	advisory := pythonAdvisory("CVE-2025-0001", nil, model.OSVRangeEvent{Introduced: "0"})
	advisory.Enrichment.OSV.Affected[0] = model.OSVAffected{Ecosystem: "PyPI", Package: "requests", Versions: []string{"2.32.3"}, Record: "PYSEC-2025-1"}
	if result, reason := pythonSearch(t, advisory).classifyVersion(copy, "2.33.0"); result != unknown {
		t.Errorf("list of versions: got %s %q, want unknown", result, reason)
	}
}
