package remediationplan

import "fmt"

// NextLine says which line of a runtime has enough support for later, where no upgrade is planned. The page of
// the plan and the reports of Audit use these same words, so none of them calls the line a target. todayKnown
// says whether the line of today is known, and supported whether the saved data gives the line as supported.
func NextLine(line, end string, todayKnown, supported bool) string {
	label := "Line for later"
	switch {
	case supported && todayKnown:
		label = "Next line with enough support"
	case supported:
		label = "Line with enough support"
	}
	if end != "" {
		line += " (until " + end + ")"
	}
	return fmt.Sprintf("%s: %s.", label, line)
}

// NoUpgrade says why a plan has no upgrade of a runtime, by the support of today's line. later says whether a line has
// longer support, and noOrder whether the saved reason is that Audit found no order. It is empty for a supported line,
// which can stay.
func NoUpgrade(today string, later, noOrder bool) string {
	switch {
	case today == StatusSupported:
		return ""
	case today != StatusEOL && today != StatusEnding:
		return "Whether an upgrade is needed is not known, so none is planned."
	case !later:
		return NoLongerSupport
	case today == StatusEnding:
		return "The support of today's line ends soon, and the plan has no upgrade."
	case noOrder:
		return "The upgrade is needed, but Audit found no order for it. So the plan has no step for it."
	}
	return "The upgrade is needed, but this plan has no step for it."
}

// NoUpgradeYet says when Audit adds the upgrade of a runtime whose support ends within a year, and not yet within the
// limit of months. end is the end of support, a day or a month.
func NoUpgradeYet(months int, end string) string {
	before, form := "months", "month"
	if months == 1 {
		before = "month"
	}
	if len(end) == len("2006-01-02") {
		form = "day"
	}
	return fmt.Sprintf("The plan has no upgrade yet. Audit adds it %d %s before that %s.", months, before, form)
}

// NoLongerSupport is the reason when no other line of a runtime helps.
const NoLongerSupport = "No supported version line has longer support, so the plan has no upgrade."
