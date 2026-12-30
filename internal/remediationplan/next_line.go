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
