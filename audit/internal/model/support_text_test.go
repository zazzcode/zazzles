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
		"`a` `1`: warning, security fixes ended on 2024-12-21. Fix target `2`: security fixes end in 2028-04. Alternative `3`: end unknown (the source does not list this version line). Newest release, on another line: `4`: warning, security fixes end on 2027-01-31, within twelve months; its line ends before the line of the fix target; a known advisory covers it.",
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
	if texts[1].Rest != "The installed versions could not be read from a lockfile or requirements file, so the dates are unknown." {
		t.Errorf("unreadable: %s", texts[1].Rest)
	}
	if texts[2].Rest != "1 installed package: the end is unknown. That does not mean supported." {
		t.Errorf("another status than the known ones: %s", texts[2].Rest)
	}
}

// TestSupportTextsGaps checks that requirement lines Audit left out read as unknown, and that only
// a recommendation of Audit is called proposed.
func TestSupportTextsGaps(t *testing.T) {
	supported := Support{Status: SupportSupported, Until: "2028-04"}
	line := func(n int, kind string) UnauditedLine {
		return UnauditedLine{File: "requirements.txt", Line: n, Kind: kind}
	}
	text := func(reason string, packages []PackageSupport, inputs ...[]UnauditedLine) SupportText {
		p := Project{Dir: ".", Ecosystem: "python", Support: &ProjectSupport{Reason: reason, Packages: packages}}
		for _, lines := range inputs {
			p.PythonInputs = append(p.PythonInputs, PythonInput{NotAudited: lines})
		}
		return SupportTexts([]Project{p}, func(s string) string { return "`" + s + "`" })[0]
	}
	django := []PackageSupport{{Name: "django", Version: "5.2", Support: supported}}
	const dated = "1 direct dependency: security fixes for more than twelve months."
	one := []UnauditedLine{line(2, LineUnpinned)}
	for name, c := range map[string]struct {
		got    SupportText
		unread bool
		rest   string
	}{
		"an included file read twice": {text("", django, one, one), true, dated + " 1 requirements line was not audited. The end of any package that it installs is unknown. That does not mean supported."},
		"two lines":                   {text("", django, []UnauditedLine{line(2, LineUnpinned), line(3, LineVCS)}), true, dated + " 2 requirements lines were not audited. The end of any package that they install is unknown. That does not mean supported."},
		"a pin list beside its source": {text(SupportLockfileNotReadable, django, one), true, dated + " The installed versions of another input could not be read, so the dates of its packages are unknown. " +
			"1 requirements line was not audited. The end of any package that it installs is unknown. That does not mean supported."},
		"no pin that applies": {text("", nil, one), true, "1 requirements line was not audited. The end of any package that it installs is unknown. That does not mean supported."},
		"a constraint":        {text("", django, []UnauditedLine{line(2, LineConstraint)}), false, dated},
		"no pin at all": {text(SupportLockfileNotReadable, nil, one), true, "The installed versions could not be read from a lockfile or requirements file, so the dates are unknown. " +
			"1 requirements line was not audited. The end of any package that it installs is unknown. That does not mean supported."},
	} {
		if c.got.Rest != c.rest || c.got.Unread != c.unread {
			t.Errorf("%s: unread %v, %s", name, c.got.Unread, c.got.Rest)
		}
	}
	django[0].Proposed = []ProposedVersion{{Version: "5.2.8", Role: ProposedFix, Support: supported}, {Version: "5.2.9", Role: ProposedFix, Support: supported},
		{Version: "5.2.9", Role: ProposedRecommended, Support: supported}}
	const want = "`django` `5.2`: security fixes end in 2028-04. Fix target `5.2.8`: security fixes end in 2028-04. Proposed `5.2.9`: security fixes end in 2028-04."
	if got := text("", django).Lines[0]; got != want {
		t.Errorf("proposed:\n%s", got)
	}
}
