package freshness

import (
	"slices"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// The reasons and the limits of the rule for a runtime's target line.
const (
	// ReasonEnoughSupport: the target is the smallest line whose support ends after the limit.
	ReasonEnoughSupport = "enough_support"
	// ReasonNewestMaintained: no line's support ends after the limit, so the target is the newest line.
	ReasonNewestMaintained = "newest_maintained"

	LimitNoCompatibleLine = "no_compatible_maintained_line"
	LimitNoMaintainedLine = "no_maintained_line"
	LimitNoLongerSupport  = "no_line_with_longer_support"
	// LimitBelowMinimum: a locked package needs a newer line than the target.
	LimitBelowMinimum = "recommended_below_locked_minimum"
)

// Admission is how a project's locked packages admit a line: Excluded when an upper bound or
// exclusion removes it, NeedsNewer when a minimum is above every release of it.
type Admission struct {
	Excluded, NeedsNewer bool
}

// Choice is what the rule gives for one runtime at an instant. Line is the target with the end of its
// support and the Reason, "" when there is none; Limits then say why. Due is empty, facts.UpgradeEnded or
// facts.UpgradeWithinLimit. SteppedOver lists the smaller lines that locked packages refuse, and Next the
// larger ones that a step can need. Newest is the newest line, with its end, when that is not the target.
type Choice struct {
	Line, End, Reason string
	Due               string
	SteppedOver, Next []string
	Newest, NewestEnd string
	Limits            []string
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
// of the plan needs, in place of the smallest one. Least is a line that the files of the project name already, so
// no target is below it. When no supported line is as new as that, the target is the newest supported one.
type TargetRule struct {
	Months int
	Admit  func(line string) Admission
	Line   string
	Least  string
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
		choice.Due = due(status.Status, dated && !today.After(limit))
	}
	key := LineKey(runtime, current)
	above := s.supported(rt, at)
	if len(above) == 0 {
		return Choice{Due: choice.Due, Limits: []string{LimitNoMaintainedLine}}
	}
	above = slices.DeleteFunc(above, func(line ScheduleLine) bool {
		return line.SecurityEnd == "" || key != "" && CompareLineKeys(line.Line, key) <= 0
	})
	if len(above) > 0 { // the newest line stays when a file names one that is not supported, or not known
		newest := above[0].Line
		above = slices.DeleteFunc(above, func(line ScheduleLine) bool {
			return line.Line != newest && CompareLineKeys(line.Line, rule.Least) < 0
		})
	}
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

// UpgradeDue says why a line with this status and end of support needs an upgrade at an instant:
// facts.UpgradeEnded, facts.UpgradeWithinLimit or "".
func UpgradeDue(status, end string, at time.Time, months int) string {
	day, dated := parseEnd(end)
	return due(status, dated && !day.earliest.After(monthsAfter(at.UTC(), months)))
}

func due(status string, near bool) string {
	switch {
	case status == "eol":
		return facts.UpgradeEnded
	case status != "unknown" && near:
		return facts.UpgradeWithinLimit
	}
	return ""
}

// monthsAfter is the day n calendar months after the instant's day, or the last day of a shorter month.
func monthsAfter(at time.Time, n int) time.Time {
	year, month, day := at.UTC().Date()
	last := time.Date(year, month+time.Month(n)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return time.Date(year, month+time.Month(n), min(day, last), 0, 0, 0, 0, time.UTC)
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
