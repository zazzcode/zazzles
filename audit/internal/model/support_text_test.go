package model

import (
	"strings"
	"testing"
)

func TestSupportTexts(t *testing.T) {
	yes, no := true, false
	ending := Support{Status: SupportEnding, Until: "2027-01-31"}
	supported := Support{Status: SupportSupported, Until: "2028-04"}
	unknown := func(reason string) Support { return Support{Status: SupportUnknown, Reason: reason} }
	project := func(s ProjectSupport) Project {
		s.AsOf, s.Retrieved = "2026-12-23", "2026-11-29"
		return Project{Dir: ".", Ecosystem: "npm", Support: &s}
	}
	texts := SupportTexts([]Project{
		{Dir: "old"},
		project(ProjectSupport{Stale: true, Packages: []PackageSupport{
			{Name: "a", Version: "1", Support: Support{Status: SupportEnded, Until: "2024-12-21"},
				Proposed: []ProposedVersion{{Version: "2", Role: ProposedFix, Support: supported}, {Version: "3", Role: ProposedAlternative, Support: unknown(SupportLineNotListed)}},
				Newest:   &NewestRelease{Version: "4", Support: ending, Affected: &yes, Published: "2026-12-01T00:00:00Z"}},
			{Name: "b", Version: "1", Support: supported, Newest: &NewestRelease{Version: "2", Support: supported, Published: "2026-12-01T00:00:00Z", Affected: &no}},
			{Name: "c", Version: "1", Support: supported},
			{Name: "d", Support: unknown(SupportNotPinned)},
			{Name: "e", Version: "1", Support: unknown(SupportNoPolicy), Newest: &NewestRelease{Version: "2", Support: unknown(SupportNoPolicy)}},
			{Name: "f", Version: "1", Support: ending, DirectnessUnknown: true, NewestReason: NewestNoEligibleRelease},
		}}),
		project(ProjectSupport{Reason: SupportLockfileNotReadable}),
		project(ProjectSupport{Packages: []PackageSupport{{Name: "g", Version: "1", Support: Support{Status: "<b>", Until: "<i>", Reason: "<u>"}, DirectnessUnknown: true}}}),
	}, func(s string) string { return "`" + s + "`" })
	if len(texts) != 3 {
		t.Fatalf("%d texts", len(texts))
	}
	first := texts[0]
	if want := "Status on 2026-12-23, from dates read on or after 2026-11-29. The dates are more than 90 days old, so newer changes are missing."; first.Basis != want {
		t.Errorf("basis: %s", first.Basis)
	}
	want := []string{
		"`a` `1`: warning, security fixes ended on 2024-12-21. Proposed `2`: security fixes end in 2028-04. Alternative `3`: end unknown (the source does not list this version line). Newest release, on another line: `4`: warning, security fixes end on 2027-01-31, within twelve months; its line ends before the line of the proposed version; a known advisory covers it.",
		"`b` `1`: security fixes end in 2028-04. Newest release, on another line: `2`: security fixes end in 2028-04.",
		"`e` `1`: end unknown (no source has a date for this package). Newest release, on another line: `2`: end unknown (no source has a date for this package); release age not checked; advisories not checked.",
		"`f` `1` (perhaps not a direct dependency): warning, security fixes end on 2027-01-31, within twelve months. Newest release: none is old enough and usable.",
	}
	// The warnings come first, so that no cap of a report hides one behind a package without.
	want = []string{want[0], want[3], want[1], want[2]}
	if strings.Join(first.Lines, "\n") != strings.Join(want, "\n") {
		t.Errorf("lines:\n%s", strings.Join(first.Lines, "\n"))
	}
	if len(first.Warnings) != 2 || first.Warnings[0] != want[0] || first.Warnings[1] != want[1] {
		t.Errorf("warnings: %q", first.Warnings)
	}
	if strings.Join(first.Unknown, " ") != "`a` `e`" {
		t.Errorf("unknown: %q", first.Unknown)
	}
	if first.Rest != "1 other direct dependency: security fixes for more than twelve months. 1 other direct dependency: the end is unknown. That does not mean supported." {
		t.Errorf("rest: %s", first.Rest)
	}
	if !first.Dated || first.Unread || first.OtherUnknown != 1 || texts[1].Dated || !texts[1].Unread || texts[2].Dated {
		t.Errorf("facts: %+v", texts)
	}
	if texts[1].Rest != "The lockfile was not saved or cannot be read, so the dates are unknown." {
		t.Errorf("unreadable: %s", texts[1].Rest)
	}
	if texts[2].Rest != "1 installed package: the end is unknown. That does not mean supported." {
		t.Errorf("another status than the known ones: %s", texts[2].Rest)
	}
}
