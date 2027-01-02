package freshness

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
)

// eolSchedule is a made-up schedule. Each line has the form "3.1 2020-01-01 2027-06-29": its key, its
// release and its end. A node line is written as "31", because its key is one number.
func eolSchedule(runtime string, lines ...string) *Snapshot {
	rt := RuntimeSchedule{Runtime: runtime}
	for _, text := range lines {
		fields := append(strings.Fields(text), "")
		line := ScheduleLine{Line: eolLine(runtime, fields[0]), Release: fields[1], SecurityEnd: fields[2]}
		if line.SecurityEnd == "maintained" {
			line.SecurityEnd, line.Upstream = "", upstreamMaintained
		}
		rt.Lines = append(rt.Lines, line)
	}
	return &Snapshot{ID: "made-up", Runtimes: []RuntimeSchedule{rt}}
}

func eolLine(runtime, line string) string {
	if runtime == "node" {
		return strings.ReplaceAll(line, ".", "")
	}
	return line
}

// eolNames are the runtimes that a plan can upgrade, and one that does not exist.
var eolNames = []string{"node", "php", "python", "engine"}

// The rule compares dates and never the name of a runtime. On 2026-12-29 with 6 months the limit is
// 2027-06-29.
func TestRuntimeTargetByEndOfLife(t *testing.T) {
	const old, next, far = "3.1 2020-01-01 ", "3.2 2021-01-01 ", "3.3 2022-01-01 2030-01-01"
	for _, tc := range []struct {
		name    string
		lines   []string
		current string
		at      string
		months  int
		refused []string
		below   bool   // locked packages need a newer line than each one
		line    string // a line that a step needs

		due, target, reason, newest string
		others, passed, limits      []string
	}{
		{name: "one day before the limit", lines: []string{old + "2027-06-28", next + "2029-01-01", far},
			due: facts.UpgradeWithinLimit, target: "3.2", reason: ReasonEnoughSupport, newest: "3.3", others: []string{"3.3"}},
		{name: "on the limit", lines: []string{old + "2027-06-29", next + "2029-01-01", far},
			due: facts.UpgradeWithinLimit, target: "3.2", reason: ReasonEnoughSupport, newest: "3.3", others: []string{"3.3"}},
		{name: "one day after the limit", lines: []string{old + "2027-06-30", next + "2029-01-01", far},
			target: "3.2", reason: ReasonEnoughSupport, newest: "3.3", others: []string{"3.3"}},
		{name: "ended", lines: []string{old + "2025-01-01", next + "2029-01-01", far},
			due: facts.UpgradeEnded, target: "3.2", reason: ReasonEnoughSupport, newest: "3.3", others: []string{"3.3"}},
		{name: "ends today", lines: []string{old + "2026-12-29", far}, due: facts.UpgradeEnded, target: "3.3", reason: ReasonEnoughSupport},
		{name: "older than the schedule, whose oldest line ended", lines: []string{old + "2025-01-01", far}, current: "2.9",
			due: facts.UpgradeEnded, target: "3.3", reason: ReasonEnoughSupport},
		{name: "newer than the schedule", lines: []string{old + "2025-01-01", far}, current: "4.0"},
		{name: "a line without a date that is maintained", lines: []string{old + "maintained", far}, target: "3.3", reason: ReasonEnoughSupport},
		{name: "a month on the limit", lines: []string{old + "2027-06", far}, due: facts.UpgradeWithinLimit, target: "3.3", reason: ReasonEnoughSupport},
		{name: "a month after the limit", lines: []string{old + "2027-07", far}, target: "3.3", reason: ReasonEnoughSupport},
		{name: "a version that is not known", lines: []string{old + "2025-01-01", next + "2029-01-01", far}, current: "-",
			target: "3.2", reason: ReasonEnoughSupport, newest: "3.3", others: []string{"3.3"}},

		{name: "a target that ends on the limit", lines: []string{old + "2025-01-01", next + "2027-06-29", far},
			due: facts.UpgradeEnded, target: "3.3", reason: ReasonEnoughSupport},
		{name: "a target that ends one day after the limit", lines: []string{old + "2025-01-01", next + "2027-06-30", far},
			due: facts.UpgradeEnded, target: "3.2", reason: ReasonEnoughSupport, newest: "3.3", others: []string{"3.3"}},
		{name: "a target that ends in the month of the limit", lines: []string{old + "2025-01-01", next + "2027-06", far},
			due: facts.UpgradeEnded, target: "3.3", reason: ReasonEnoughSupport},
		{name: "a line that is not released", lines: []string{old + "2025-01-01", "3.2 2026-12-30 2029-01-01"},
			due: facts.UpgradeEnded, limits: []string{LimitNoMaintainedLine}},
		{name: "no line beyond the limit", lines: []string{old + "2025-01-01", next + "2027-01-01", "3.3 2022-01-01 2027-05-01"},
			due: facts.UpgradeEnded, target: "3.3", reason: ReasonNewestMaintained},
		{name: "the newest line ends no later than today's", lines: []string{old + "2027-05-01", next + "2027-05-01"},
			due: facts.UpgradeWithinLimit, limits: []string{LimitNoLongerSupport}},
		{name: "the newest line is today's", lines: []string{old + "2025-01-01", next + "2027-05-01"}, current: "3.2",
			due: facts.UpgradeWithinLimit, limits: []string{LimitNoLongerSupport}},
		{name: "no line at all for a version that is not known", lines: []string{old + "2025-01-01"}, current: "-",
			limits: []string{LimitNoMaintainedLine}},

		{name: "locked packages refuse the smallest", lines: []string{old + "2025-01-01", next + "2029-01-01", far}, refused: []string{"3.2"},
			due: facts.UpgradeEnded, target: "3.3", reason: ReasonEnoughSupport, passed: []string{"3.2"}},
		{name: "locked packages refuse the newest", lines: []string{old + "2025-01-01", next + "2029-01-01", far}, refused: []string{"3.3"},
			due: facts.UpgradeEnded, target: "3.2", reason: ReasonEnoughSupport, newest: "3.3"},
		{name: "locked packages refuse each line", lines: []string{old + "2025-01-01", next + "2029-01-01", far}, refused: []string{"3.2", "3.3"},
			due: facts.UpgradeEnded, target: "3.3", reason: ReasonEnoughSupport, limits: []string{LimitNoCompatibleLine}},
		{name: "locked packages need a newer line than each", lines: []string{old + "2025-01-01", next + "2029-01-01", far}, below: true,
			due: facts.UpgradeEnded, target: "3.3", reason: ReasonEnoughSupport},
		{name: "a step needs the next line", lines: []string{old + "2025-01-01", next + "2029-01-01", far}, line: "3.3",
			due: facts.UpgradeEnded, target: "3.3", reason: ReasonEnoughSupport},
		{name: "a step needs a line before today's is due", lines: []string{old + "2029-01-01", next + "2029-01-01", far}, line: "3.3",
			target: "3.3", reason: ReasonEnoughSupport},

		{name: "another setting, not due", lines: []string{old + "2027-06-29", far}, months: 5, target: "3.3", reason: ReasonEnoughSupport},
		{name: "another setting, due", lines: []string{old + "2028-12-29", far}, months: 24, due: facts.UpgradeWithinLimit, target: "3.3", reason: ReasonEnoughSupport},
		{name: "a month without that day", lines: []string{old + "2027-02-28", far}, at: "2026-08-31T00:00:00Z", due: facts.UpgradeWithinLimit, target: "3.3", reason: ReasonEnoughSupport},
		{name: "a month without that day, one day later", lines: []string{old + "2027-03-01", far}, at: "2026-08-31T23:59:59Z", target: "3.3", reason: ReasonEnoughSupport},
	} {
		for _, runtime := range eolNames {
			t.Run(tc.name+"/"+runtime, func(t *testing.T) {
				current, when, months := "3.1.4", tc.at, tc.months
				switch tc.current {
				case "":
				case "-":
					current = ""
				default:
					current = tc.current + ".4"
				}
				if when == "" {
					when = "2026-12-29T03:00:00Z"
				}
				if months == 0 {
					months = 6
				}
				own := func(lines []string) (out []string) {
					for _, line := range lines {
						out = append(out, eolLine(runtime, line))
					}
					return out
				}
				if runtime == "node" && current != "" {
					current = strings.Replace(current, ".", "", 1)
				}
				s := eolSchedule(runtime, tc.lines...)
				got := s.Target(runtime, current, at(when), TargetRule{Months: months, Line: eolLine(runtime, tc.line),
					Admit: func(line string) Admission {
						return Admission{Excluded: slices.Contains(own(tc.refused), line), NeedsNewer: tc.below}
					}})
				if got.Due != tc.due || got.Line != eolLine(runtime, tc.target) || got.Reason != tc.reason || got.Newest != eolLine(runtime, tc.newest) ||
					!slices.Equal(got.Next, own(tc.others)) || !slices.Equal(got.SteppedOver, own(tc.passed)) || !slices.Equal(got.Limits, tc.limits) {
					t.Errorf("got %+v", got)
				}
				if (got.Line == "") != (got.End == "") || (got.Newest == "") != (got.NewestEnd == "") {
					t.Errorf("a line without its end: %+v", got)
				}
			})
		}
	}
}

// nights runs an audit every night, merges each upgrade before the next night, and gives the nights
// with an upgrade.
func nights(s *Snapshot, runtime, current string, months int, from, to time.Time) (upgrades []string) {
	for day := from; day.Before(to); day = day.AddDate(0, 0, 1) {
		if got := s.Target(runtime, current, day, TargetRule{Months: months}); got.Due != "" && got.Line != "" {
			upgrades = append(upgrades, day.Format(time.DateOnly)+" "+got.Line)
			current = got.Line
		}
	}
	return upgrades
}

// Two years of audits. A runtime with a year of support and a new line each half year gets one upgrade
// for each release, and none on its newest line. After an upgrade the next night has none.
func TestRuntimeUpgradeOnceEachRelease(t *testing.T) {
	var half []string
	for i := range 8 {
		start := time.Date(2025, time.January, 15, 0, 0, 0, 0, time.UTC).AddDate(0, 6*i, 0)
		half = append(half, fmt.Sprintf("3.%d %s %s", i+1, start.Format(time.DateOnly), start.AddDate(1, 0, 0).Format(time.DateOnly)))
	}
	long := []string{"3.1 2020-01-01 2027-03-01", "3.2 2023-01-01 2031-01-01", "3.3 2026-01-01 2034-01-01"}
	from, to := at("2026-01-15"), at("2028-01-15")
	for _, runtime := range eolNames {
		line := func(text string) string { return eolLine(runtime, text) }
		for _, tc := range []struct {
			name    string
			lines   []string
			current string
			months  int
			want    []string
		}{
			{"a year of support", half, "3.2", 6,
				[]string{"2026-01-15 3.3", "2026-07-15 3.4", "2027-01-15 3.5", "2027-07-15 3.6"}},
			{"the next release comes late", half[:4], "3.4", 6, nil},
			{"a year of support, a limit of a year", half[:4], "3.2", 12, []string{"2026-01-15 3.3", "2026-07-15 3.4"}},
			{"long support", long, "3.1", 6, []string{"2026-09-01 3.2"}},
			{"long support, the newest line", long, "3.3", 6, nil},
		} {
			t.Run(tc.name+"/"+runtime, func(t *testing.T) {
				var want []string
				for _, w := range tc.want {
					day, name, _ := strings.Cut(w, " ")
					want = append(want, day+" "+line(name))
				}
				if got := nights(eolSchedule(runtime, tc.lines...), runtime, line(tc.current), tc.months, from, to); !slices.Equal(got, want) {
					t.Errorf("upgrades %v, want %v", got, want)
				}
			})
		}
	}
}

// Of the lines of Node.js only one with long-term support is a target.
func TestRuntimeTargetNeedsLongTermSupport(t *testing.T) {
	s := eolSchedule("node", "3.1 2020-01-01 2025-01-01", "3.2 2021-01-01 2029-01-01", "3.3 2022-01-01 2030-01-01")
	started := "2023-01-01"
	s.Runtimes[0].Lines[2].LTSStart = &started
	if got := s.Target("node", "31.0.0", at("2026-12-29"), TargetRule{Months: 6}); got.Line != "33" || got.Newest != "" {
		t.Errorf("got %+v", got)
	}
}

// TestRuntimeTargetNotBelowAFile: files of the project can name a newer line than the version of today. No target is below it,
// unless there is no such line, or the locked packages refuse each of them.
func TestRuntimeTargetNotBelowAFile(t *testing.T) {
	lines := []string{"3.1 2020-01-01 2025-01-01", "3.2 2021-01-01 2029-01-01", "3.3 2022-01-01 2030-01-01", "3.10 2023-01-01 2031-01-01"}
	for _, runtime := range eolNames {
		s := eolSchedule(runtime, lines...)
		for least, want := range map[string]string{"": "3.2", "3.1": "3.2", "3.2": "3.2", "3.3": "3.3", "3.10": "3.10", "3.11": "3.2"} {
			got := s.Target(runtime, eolLine(runtime, "3.1"), at("2026-12-29"), TargetRule{Months: 6, Least: eolLine(runtime, least)})
			if got.Line != eolLine(runtime, want) || got.Due == "" {
				t.Errorf("%s, a file with %q: %+v, want %q", runtime, least, got, want)
			}
		}
	}
	for _, runtime := range eolNames {
		onlyOld := func(line string) Admission {
			return Admission{Excluded: CompareLineKeys(line, eolLine(runtime, "3.2")) > 0}
		}
		got := eolSchedule(runtime, lines...).Target(runtime, eolLine(runtime, "3.1"), at("2026-12-29"), TargetRule{Months: 6, Admit: onlyOld, Least: eolLine(runtime, "3.3")})
		if got.Line != eolLine(runtime, "3.2") || len(got.Limits) != 0 {
			t.Errorf("%s, locked packages that refuse the line of the file: %+v", runtime, got)
		}
	}
}
