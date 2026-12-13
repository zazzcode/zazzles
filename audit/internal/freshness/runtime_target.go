package freshness

import (
	"slices"
	"time"
)

// Target reasons and limits of the adaptive runtime target policy.
const (
	// ReasonNewestMaintained: the target is the newest maintained line.
	ReasonNewestMaintained = "newest_maintained"
	// ReasonExcludesLine: a locked package's upper bound or exclusion removed each newer line.
	ReasonExcludesLine = "stepped_down:excludes_line"
	// ReasonProjectionBlockers: the Python projection on each newer line had blockers.
	ReasonProjectionBlockers = "stepped_down:projection_blockers"
	// ReasonLTSUnrecorded: the snapshot records no Node.js LTS start, so the target is the fallback.
	ReasonLTSUnrecorded = "stepped_down:lts_unrecorded"

	limitEveryLineExcluded    = "every_maintained_line_excluded"
	limitNoCompatibleLine     = "no_compatible_maintained_line"
	limitNoCompatibleFallback = "no_compatible_fallback"
	limitNoMaintainedLine     = "no_maintained_line"
	limitNoTwelveMonths       = "no_line_with_twelve_months"
)

// Admission is how a project's locked packages admit a line: Excluded when an upper bound or
// exclusion removes it, NeedsNewer when a minimum is above every release of it.
type Admission struct {
	Excluded, NeedsNewer bool
}

// Choice is the adaptive target policy's result for one runtime at an instant. Line is the
// target ("" when no maintained line is at or above the current one) with its security end and
// Reason; SteppedOver lists the newer maintained lines a locked package excluded, newest first.
// Fallback is the smallest compatible maintained line with twelve months of security support.
// Maintained lists the qualifying schedule lines newest first. Limits explain an absent or
// diagnostic target and an absent fallback.
type Choice struct {
	Line, End, Reason     string
	SteppedOver           []string
	Fallback, FallbackEnd string
	Maintained            []string
	Limits                []string
}

// Choose applies the adaptive target policy. A line is maintained at the instant when it is
// released (never a prerelease or scheduled line), not end-of-life, at or above the current
// version's line, and, for Node.js, in long-term support (a Current-only line never is). The
// target is the newest maintained line admit considers compatible. If none is compatible, the
// newest is reported with its blockers. The fallback is the smallest compatible maintained line
// whose earliest unsupported instant is at least a year away. A nil admit admits every line.
// On a snapshot that records no Node.js LTS start, Node.js lines need not be LTS and the target
// is the fallback (stepped_down:lts_unrecorded).
func (s *Snapshot) Choose(runtime, current string, at time.Time, admit func(line string) Admission) Choice {
	at = at.UTC()
	if admit == nil {
		admit = func(string) Admission { return Admission{} }
	}
	var choice Choice
	rt := s.Runtime(runtime)
	if rt == nil {
		choice.Limits = []string{limitNoMaintainedLine, limitNoTwelveMonths}
		return choice
	}
	floor := ""
	if current != "" {
		floor = LineKey(runtime, current)
	}
	lts := runtime == "node" && s.HasNodeLTS()
	var maintained []ScheduleLine
	for _, line := range rt.Lines {
		release, _ := parseDay(line.Release)
		if release.After(at) || lineStatus(line, at).Status == "eol" || floor != "" && CompareLineKeys(line.Line, floor) < 0 {
			continue
		}
		if lts {
			start, ok := parseDay(deref(line.LTSStart))
			if !ok || start.After(at) {
				continue
			}
		}
		maintained = append(maintained, line)
	}
	// Newest first.
	slices.SortFunc(maintained, func(a, b ScheduleLine) int { return CompareLineKeys(b.Line, a.Line) })
	horizon := at.AddDate(1, 0, 0)
	twelve, allExcluded := false, true
	var newestAdmission, targetAdmission Admission
	for i, line := range maintained {
		choice.Maintained = append(choice.Maintained, line.Line)
		admission := admit(line.Line)
		if i == 0 {
			newestAdmission = admission
		}
		allExcluded = allExcluded && admission.Excluded
		compatible := !admission.Excluded && !admission.NeedsNewer
		if choice.Line == "" {
			if compatible {
				choice.Line, choice.End = line.Line, line.SecurityEnd
				targetAdmission = admission
			} else {
				choice.SteppedOver = append(choice.SteppedOver, line.Line)
			}
		}
		ends, _ := parseEnd(line.SecurityEnd)
		if !ends.earliest.Before(horizon) {
			twelve = true
			if compatible {
				// Descending order leaves the oldest qualifying line as the fallback.
				choice.Fallback, choice.FallbackEnd = line.Line, line.SecurityEnd
			}
		}
	}
	switch {
	case len(maintained) == 0:
		choice.Limits = append(choice.Limits, limitNoMaintainedLine)
	case runtime == "node" && !lts:
		choice.Line, choice.End, choice.SteppedOver = choice.Fallback, choice.FallbackEnd, nil
		if choice.Line != "" {
			choice.Reason = ReasonLTSUnrecorded
		}
	case choice.Line == "":
		choice.Line, choice.End, choice.SteppedOver = maintained[0].Line, maintained[0].SecurityEnd, nil
		choice.Reason = ReasonNewestMaintained
		targetAdmission = newestAdmission
		switch {
		case allExcluded:
			choice.Limits = append(choice.Limits, limitEveryLineExcluded)
		case !newestAdmission.NeedsNewer:
			choice.Limits = append(choice.Limits, limitNoCompatibleLine)
		}
	case len(choice.SteppedOver) > 0:
		choice.Reason = ReasonExcludesLine
	default:
		choice.Reason = ReasonNewestMaintained
	}
	switch {
	case !twelve:
		choice.Limits = append(choice.Limits, limitNoTwelveMonths)
	case choice.Fallback == "" && (choice.Line == "" || !targetAdmission.NeedsNewer):
		// A higher minimum on the diagnostic target is explained by its locked impact instead.
		choice.Limits = append(choice.Limits, limitNoCompatibleFallback)
	}
	return choice
}

// HasNodeLTS reports whether the snapshot records any Node.js LTS starts.
func (s *Snapshot) HasNodeLTS() bool {
	node := s.Runtime("node")
	return node != nil && slices.ContainsFunc(node.Lines, func(l ScheduleLine) bool { return l.LTSStart != nil })
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
