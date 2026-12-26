package model

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// SupportNotRecorded is what every report says about a bundle without support dates.
const SupportNotRecorded = "Support dates were not recorded in this bundle. That does not mean that the versions are supported."

// SupportText is a project's support dates in the words of every report.
type SupportText struct {
	Dir, Ecosystem string
	// Basis names the day of the statuses and the age of the dates.
	Basis string
	// Lines has one line per package with an end within twelve months or in the past, a proposed
	// version, or a newer line, the warnings first. Rest counts the other packages.
	Lines []string
	Rest  string
	// Warnings are the lines with an end within twelve months or in the past. Unknown names the
	// packages in Lines whose installed, proposed or newest version has an unknown end.
	Warnings []string
	Unknown  []string
	// Dated is set when an installed or proposed version has fixes for more than twelve months.
	Dated bool
	// NotBuilt is set for a project of an ecosystem whose support dates Audit does not look up. Only
	// Basis is set then, and says so.
	NotBuilt bool
	// OtherUnknown counts the packages outside Lines with an unknown end. Unread is set when an
	// input or a line of it is missing or could not be read, so that its packages are not listed.
	OtherUnknown int
	Unread       bool
}

// SupportTexts writes the support dates of every audited project; code renders a name or version
// from the bundle. Projects without recorded dates are left out.
func SupportTexts(projects []Project, code func(string) string) []SupportText {
	var out []SupportText
	for _, p := range projects {
		if p.Support == nil {
			continue
		}
		t := SupportText{Dir: p.Dir, Ecosystem: p.Ecosystem, Basis: supportBasis(*p.Support), Unread: p.Support.Reason != ""}
		skipped := unlistedLines(p)
		t.Unread = t.Unread || skipped > 0
		if row := EcosystemOf(p.Ecosystem); row.NeedsInventory() {
			// Rule: the recorded reason speaks of a file that such a project does not need. No date was
			// looked up, so the day of the dates does not concern it.
			t.Basis, t.Unread, t.NotBuilt = "Audit does not look up support dates for "+row.Display+" packages yet. Unknown does not mean supported.", false, true
			out = append(out, t)
			continue
		}
		var others []string
		dated, indirect := 0, false
		for _, row := range p.Support.Packages {
			warn := supportWarns(row.Support)
			unknownEnd := row.Support.Status == SupportUnknown || row.Newest != nil && row.Newest.Support.Status == SupportUnknown
			t.Dated = t.Dated || row.Support.Status == SupportSupported
			for _, v := range row.Proposed {
				t.Dated = t.Dated || v.Support.Status == SupportSupported
				warn = warn || supportWarns(v.Support)
				unknownEnd = unknownEnd || v.Support.Status == SupportUnknown
			}
			if warn || len(row.Proposed) > 0 || row.Newest != nil {
				line := supportLine(row, code)
				if name := code(row.Name); unknownEnd && !slices.Contains(t.Unknown, name) {
					t.Unknown = append(t.Unknown, name)
				}
				if warn {
					t.Warnings = append(t.Warnings, line)
				} else {
					others = append(others, line)
				}
				continue
			}
			indirect = indirect || row.DirectnessUnknown
			if row.Support.Status == SupportSupported {
				dated++
			} else {
				t.OtherUnknown++
			}
		}
		t.Lines = slices.Concat(t.Warnings, others)
		t.Rest = supportRest(*p.Support, dated, t.OtherUnknown, skipped, len(t.Lines) > 0, indirect)
		out = append(out, t)
	}
	return out
}

// unlistedLines counts the requirement lines that Audit left out and that install a package. A
// constraint installs none.
func unlistedLines(p Project) int {
	var lines []UnauditedLine
	for _, input := range p.PythonInputs {
		for _, line := range input.NotAudited {
			lines = AddUnauditedLine(lines, line)
		}
	}
	return len(slices.DeleteFunc(lines, func(l UnauditedLine) bool { return l.Kind == LineConstraint }))
}

func supportWarns(s Support) bool { return s.Status == SupportEnded || s.Status == SupportEnding }

var supportDay = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}(?:-[0-9]{2})?$`)

// supportDate returns a saved date, or words when the saved text is none.
func supportDate(s string) string {
	if !supportDay.MatchString(s) {
		return "an unknown day"
	}
	return s
}

func supportBasis(p ProjectSupport) string {
	text := "Status on " + supportDate(p.AsOf) + ", from dates read on or after " + supportDate(p.Retrieved) + "."
	if p.Stale {
		text += " The dates are more than 90 days old, so newer changes are missing."
	}
	return text
}

func supportRest(p ProjectSupport, dated, unknown, skipped int, more, indirect bool) string {
	var parts []string
	noun := func(n int) string {
		text := fmt.Sprint(n)
		if more {
			text += " other"
		}
		if indirect {
			text += " installed package"
		} else {
			text += " direct dependenc"
			if n == 1 {
				return text + "y"
			}
			return text + "ies"
		}
		if n != 1 {
			text += "s"
		}
		return text
	}
	if dated > 0 {
		parts = append(parts, noun(dated)+": security fixes for more than twelve months.")
	}
	if unknown > 0 {
		parts = append(parts, noun(unknown)+": the end is unknown. That does not mean supported.")
	}
	switch {
	case p.Reason == SupportNoLockfile:
		parts = append(parts, "No lockfile, so the dates are unknown.")
	case p.Reason != "" && len(p.Packages) > 0:
		parts = append(parts, "The installed versions of another input could not be read, so the dates of its packages are unknown.")
	case p.Reason != "":
		parts = append(parts, "The installed versions could not be read from a lockfile or requirements file, so the dates are unknown.")
	case len(p.Packages) == 0 && skipped == 0:
		parts = append(parts, "No direct dependencies.")
	}
	// Such a line can install one package, those of a whole file, or none when it is an option.
	if skipped == 1 {
		parts = append(parts, "1 requirements line was not audited. The end of any package that it installs is unknown. That does not mean supported.")
	} else if skipped > 1 {
		parts = append(parts, fmt.Sprintf("%d requirements lines were not audited. The end of any package that they install is unknown. That does not mean supported.", skipped))
	}
	return strings.Join(parts, " ")
}

func supportLine(row PackageSupport, code func(string) string) string {
	text := code(row.Name)
	if row.Version != "" {
		text += " " + code(row.Version)
	}
	if row.DirectnessUnknown {
		text += " (perhaps not a direct dependency)"
	}
	text += ": " + supportPhrase(row.Support) + "."
	target, compared := row.Support, "installed version"
	var said []string
	for _, v := range row.Proposed {
		if v.Role != ProposedAlternative {
			// The recommendation follows the record's fix and is the one the plan uses.
			target, compared = v.Support, "proposed version"
			if v.Role == ProposedFix {
				compared = "fix target"
			}
		}
		if slices.Contains(said, v.Version) {
			continue
		}
		said = append(said, v.Version)
		label := "Proposed "
		if v.Role == ProposedAlternative {
			label = "Alternative "
		} else if v.Role == ProposedFix && !slices.ContainsFunc(row.Proposed, func(o ProposedVersion) bool { return o.Role == ProposedRecommended && o.Version == v.Version }) {
			// The fix of the advisory record is no recommendation of Audit.
			label = "Fix target "
		}
		text += " " + label + code(v.Version) + ": " + supportPhrase(v.Support) + "."
	}
	switch {
	case row.Newest != nil:
		text += " Newest release, on another line: " + code(row.Newest.Version) + ": " + supportPhrase(row.Newest.Support) + newestNotes(*row.Newest, target, compared) + "."
	case row.NewestReason == NewestNoEligibleRelease:
		text += " Newest release: none is old enough and usable."
	case row.NewestReason != "":
		text += " Newest release: not known."
	}
	return text
}

func newestNotes(n NewestRelease, target Support, compared string) string {
	notes := ""
	if supportDay.MatchString(n.Support.Until) && supportDay.MatchString(target.Until) &&
		cmp.Compare(monthEnd(n.Support.Until), monthEnd(target.Until)) < 0 {
		notes += "; its line ends before the line of the " + compared
	}
	if n.Published == "" {
		notes += "; release age not checked"
	}
	switch {
	case n.Affected == nil:
		notes += "; advisories not checked"
	case *n.Affected:
		notes += "; a known advisory covers it"
	}
	return notes
}

// monthEnd makes a month comparable with a day: its fixes last to its end.
func monthEnd(until string) string {
	if len(until) == len("2006-01") {
		return until + "-31"
	}
	return until
}

func supportPhrase(s Support) string {
	when := ""
	if s.Until != "" {
		when = " on " + supportDate(s.Until)
		if len(s.Until) == len("2006-01") {
			when = " in " + supportDate(s.Until)
		}
	}
	switch s.Status {
	case SupportSupported:
		return "security fixes end" + when
	case SupportEnding:
		return "warning, security fixes end" + when + ", within twelve months"
	case SupportEnded:
		return "warning, security fixes ended" + when
	}
	reason := map[string]string{
		SupportNoPolicy:        "no source has a date for this package",
		SupportLineNotListed:   "the source does not list this version line",
		SupportNoEndDate:       "the source states no end",
		SupportPrerelease:      "a prerelease",
		SupportNotARelease:     "not a registry release",
		SupportSourceNotPublic: "not proven to come from the public registry",
		SupportNotPinned:       "no exact version",
	}[s.Reason]
	if reason == "" {
		return "end unknown"
	}
	return "end unknown (" + reason + ")"
}
