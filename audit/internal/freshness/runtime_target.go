package freshness

import (
	"slices"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// Target reasons and limits of the rules for a runtime's target line.
const (
	// ReasonEnoughSupport: the target is the smallest line whose support ends after the limit.
	ReasonEnoughSupport = "enough_support"
	// ReasonNewestMaintained: the target is the newest maintained line.
	ReasonNewestMaintained = "newest_maintained"
	// ReasonExcludesLine: a locked package's upper bound or exclusion removed each newer line.
	ReasonExcludesLine = "stepped_down:excludes_line"
	// ReasonProjectionBlockers: the Python projection on each newer line had blockers.
	ReasonProjectionBlockers = "stepped_down:projection_blockers"
	// ReasonLTSUnrecorded: the snapshot records no Node.js LTS start, so the target is the fallback.
	ReasonLTSUnrecorded = "stepped_down:lts_unrecorded"

	limitEveryLineExcluded    = "every_maintained_line_excluded"
	LimitNoCompatibleLine     = "no_compatible_maintained_line"
	limitNoCompatibleFallback = "no_compatible_fallback"
	LimitNoMaintainedLine     = "no_maintained_line"
	limitNoTwelveMonths       = "no_line_with_twelve_months"
	LimitNoLongerSupport      = "no_line_with_longer_support"
	// LimitBelowMinimum: a locked package needs a newer line than the target.
	LimitBelowMinimum = "recommended_below_locked_minimum"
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
//
// Target fills Due, which is empty or facts.UpgradeEnded or facts.UpgradeWithinLimit, Next, the larger
// lines that a step can need, and Newest with its end when that is not the target; its SteppedOver
// lists the smaller lines that locked packages refuse. It has no Fallback and no Maintained.
type Choice struct {
	Line, End, Reason     string
	SteppedOver           []string
	Fallback, FallbackEnd string
	Maintained            []string
	Due                   string
	Next                  []string
	Newest, NewestEnd     string
	Limits                []string
}

// supported lists the lines of a runtime that are released at the instant and did not end, the newest
// first. A Node.js line must also be in long-term support, when the snapshot says which lines are.
func (s *Snapshot) supported(rt *RuntimeSchedule, at time.Time) []ScheduleLine {
	lts := rt.Runtime == "node" && s.HasNodeLTS()
	var lines []ScheduleLine
	for _, line := range rt.Lines {
		release, _ := parseDay(line.Release)
		if release.After(at) || lineStatus(line, at).Status == "eol" {
			continue
		}
		if start, ok := parseDay(deref(line.LTSStart)); lts && (!ok || start.After(at)) {
			continue
		}
		lines = append(lines, line)
	}
	slices.SortFunc(lines, func(a, b ScheduleLine) int { return CompareLineKeys(b.Line, a.Line) })
	return lines
}

// TargetRule is what the rule for the end of life needs beside the schedule. Months is the limit.
// Admit says whether the locked packages accept a line; nil accepts each one. Line is a line that a step
// of the plan needs, in place of the smallest one.
type TargetRule struct {
	Months int
	Admit  func(line string) Admission
	Line   string
}

// Target applies the one rule for the end of life of every runtime. It compares the dates of the
// schedule. A line is due when its support has ended, or ends no later than the limit: the day that is
// rule.Months after the instant. The target is the smallest supported line above today's whose support
// ends after the limit and that the locked packages accept, or the newest one when they refuse each.
// So a new line is never due on the same day. When no line's support ends after the limit, the target is
// the newest supported line, and only when its support ends later than that of today's line. A target is
// also given for a line that is not due, and for a version that is not known.
func (s *Snapshot) Target(runtime, current string, at time.Time, rule TargetRule) Choice {
	at = at.UTC()
	rt := s.Runtime(runtime)
	if rt == nil {
		return Choice{Limits: []string{LimitNoMaintainedLine}}
	}
	limit := monthsAfter(at, rule.Months)
	var choice Choice
	var today time.Time
	if current != "" {
		status := s.Status(runtime, current, at)
		end, dated := parseEnd(status.End)
		today = end.earliest
		switch {
		case status.Status == "eol":
			choice.Due = facts.UpgradeEnded
		case status.Status != "unknown" && dated && !today.After(limit):
			choice.Due = facts.UpgradeWithinLimit
		}
	}
	key := LineKey(runtime, current)
	above := s.supported(rt, at)
	if len(above) == 0 {
		return Choice{Due: choice.Due, Limits: []string{LimitNoMaintainedLine}}
	}
	above = slices.DeleteFunc(above, func(line ScheduleLine) bool {
		return line.SecurityEnd == "" || key != "" && CompareLineKeys(line.Line, key) <= 0
	})
	endsAfter := func(day time.Time) func(ScheduleLine) bool {
		return func(line ScheduleLine) bool {
			end, _ := parseEnd(line.SecurityEnd)
			return end.earliest.After(day)
		}
	}
	lines, reason := slices.DeleteFunc(slices.Clone(above), func(line ScheduleLine) bool { return !endsAfter(limit)(line) }), ReasonEnoughSupport
	if len(lines) == 0 {
		lines, reason = slices.DeleteFunc(above[:min(1, len(above))], func(line ScheduleLine) bool { return !endsAfter(today)(line) }), ReasonNewestMaintained
	}
	if len(lines) == 0 {
		if choice.Due != "" {
			choice.Limits = []string{LimitNoLongerSupport}
		}
		return choice
	}
	slices.Reverse(lines)
	refused := func(line ScheduleLine) bool {
		return rule.Admit != nil && rule.Admit(line.Line) != Admission{}
	}
	if !slices.ContainsFunc(lines, func(line ScheduleLine) bool { return !refused(line) }) {
		newest := lines[len(lines)-1]
		choice.Line, choice.End, choice.Reason = newest.Line, newest.SecurityEnd, reason
		// A package that needs a newer line than the newest one is told by its own limit (LimitBelowMinimum).
		if !rule.Admit(newest.Line).NeedsNewer {
			choice.Limits = []string{LimitNoCompatibleLine}
		}
		return choice
	}
	for _, line := range lines {
		switch {
		case refused(line):
			if choice.Line == "" {
				choice.SteppedOver = append(choice.SteppedOver, line.Line)
			}
		case choice.Line != "":
			choice.Next = append(choice.Next, line.Line)
		case rule.Line == "" || rule.Line == line.Line:
			choice.Line, choice.End, choice.Reason = line.Line, line.SecurityEnd, reason
		}
	}
	if newest := lines[len(lines)-1]; newest.Line != choice.Line {
		choice.Newest, choice.NewestEnd = newest.Line, newest.SecurityEnd
	}
	return choice
}

// monthsAfter is the day n calendar months after the instant's day, or the last day of a shorter month.
func monthsAfter(at time.Time, n int) time.Time {
	year, month, day := at.UTC().Date()
	last := time.Date(year, month+time.Month(n)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return time.Date(year, month+time.Month(n), min(day, last), 0, 0, 0, 0, time.UTC)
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
		choice.Limits = []string{LimitNoMaintainedLine, limitNoTwelveMonths}
		return choice
	}
	floor := ""
	if current != "" {
		floor = LineKey(runtime, current)
	}
	maintained := slices.DeleteFunc(s.supported(rt, at), func(line ScheduleLine) bool {
		return floor != "" && CompareLineKeys(line.Line, floor) < 0
	})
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
		choice.Limits = append(choice.Limits, LimitNoMaintainedLine)
	case runtime == "node" && !s.HasNodeLTS():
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
			choice.Limits = append(choice.Limits, LimitNoCompatibleLine)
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
