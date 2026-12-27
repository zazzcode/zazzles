package freshness

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
)

// staleAfterDays is how long after its retrieval date a snapshot is current: each runtime
// publishes new lines at least once a year, so a quarter allows one refresh per release season.
const staleAfterDays = 90

var (
	majorMinor = regexp.MustCompile(`^v?([0-9]+)\.([0-9]+)(?:\.|$)`)
	// javaVersion is a Java version with its optional prefix and suffix: 8, 1.8, 1.8.0_292, 8u292-b10,
	// 21-ea, 21.0.2-tem or temurin-21.0.2+13. Before Java 9 the line is the second number. After the
	// number only a build of digits, ea, lts, fx and crac are words of the version; any other word,
	// also one that is joined to the build's digits, is a name.
	javaVersion = regexp.MustCompile(`^(?:([a-z][a-z0-9_]*(?:-[a-z][a-z0-9_]*)*)-)?(?:1\.)?([1-9][0-9]*)((?:\.[0-9]+)*(?:[_u][0-9]+)?)(?:\.?b[0-9][0-9.]*)?` +
		`(?:\.(?:fx|crac)|[-+](?:b?[0-9][0-9._]*(?:lts|openj9)?|ea(?:\.[0-9]+)*|lts|fx|crac))*(?:-([a-z][a-z0-9_]*))?$`)
	// javaPackaging are the words that asdf-java writes between a vendor and the number.
	javaPackaging = regexp.MustCompile(`(?:-(?:jre|musl|openj9|large_heap|certified|javafx|crac|lite|fiber))+$`)
	majorOnly     = regexp.MustCompile(`^v?([0-9]+)(?:\.([0-9]+|[xX*]))?(?:\.([0-9]+|[xX*]))?$`)
)

// LineKey is the release line of a version: "22" or "0.10" for Node, "3.12" or "8.3" for
// Python and PHP, "8" or "21" for Java, "" when the version names no line.
func LineKey(runtime, version string) string {
	version = strings.TrimSpace(version)
	if runtime == javaRuntime {
		line, _ := JavaLine(version)
		return line
	}
	if runtime == "node" {
		parts := majorOnly.FindStringSubmatch(version)
		if parts == nil {
			return ""
		}
		if parts[1] == "0" && parts[2] != "" && parts[2] != "x" && parts[2] != "X" && parts[2] != "*" {
			return "0." + parts[2]
		}
		return parts[1]
	}
	if parts := majorMinor.FindStringSubmatch(version); parts != nil {
		return parts[1] + "." + parts[2]
	}
	return ""
}

// javaSuffixes and javaPrefixes are the names whose number is Java's version, with their vendor:
// SDKMAN's suffixes and asdf-java's prefixes. This is the only list. Its source is the table of
// vendors in .zazz/specifications/audit/37-java/37h-java-runtime-support.md, without the names whose
// number is a product's: nik, mandrel and graalvm.
var (
	javaSuffixes = map[string]string{
		"tem": "Temurin", "amzn": "Corretto", "zulu": "Zulu", "ms": "Microsoft", "sapmchn": "SapMachine", "sem": "Semeru",
		"librca": "Liberica", "dragonwell": "Dragonwell", "albba": "Dragonwell", "kona": "Kona", "jbr": "JetBrains Runtime",
		"oracle": "Oracle JDK", "open": "Oracle's OpenJDK builds", "graal": "Oracle GraalVM", "graalce": "GraalVM Community",
	}
	javaPrefixes = map[string]string{
		"temurin": "Temurin", "adoptopenjdk": "AdoptOpenJDK", "corretto": "Corretto", "zulu": "Zulu", "microsoft": "Microsoft",
		"sapmachine": "SapMachine", "semeru": "Semeru", "liberica": "Liberica", "dragonwell": "Dragonwell", "kona": "Kona",
		"jetbrains": "JetBrains Runtime", "oracle": "Oracle JDK", "openjdk": "Oracle's OpenJDK builds",
		"oracle-graalvm": "Oracle GraalVM", "graalvm-community": "GraalVM Community",
	}
)

// JavaLine is the line a Java version names, "" for none, and whether the text names one release
// of it rather than the line. Beside a name that is not listed the number can be a product's, as
// in 23.1.13.1+1-nik, which holds Java 21, so such a text names no line.
func JavaLine(version string) (line string, exact bool) {
	parts := javaVersion.FindStringSubmatch(strings.ToLower(version))
	if parts == nil {
		return "", false
	}
	prefix, suffix := javaPackaging.ReplaceAllString(parts[1], ""), parts[4]
	if prefix != "" && javaPrefixes[prefix] == "" || suffix != "" && javaSuffixes[suffix] == "" {
		return "", false
	}
	return parts[2], strings.Count(parts[3], ".") >= 2 || strings.ContainsAny(parts[3], "_u")
}

// endInstants are the earliest and latest first unsupported instants of an end value: equal
// for a day, the month's first day and the next month's first day for a month.
type endInstants struct {
	earliest, latest time.Time
	month            bool
}

func parseDay(value string) (time.Time, bool) {
	if !dayShape.MatchString(value) {
		return time.Time{}, false
	}
	day, err := time.Parse(time.DateOnly, value)
	return day, err == nil
}

func parseEnd(value string) (endInstants, bool) {
	if day, ok := parseDay(value); ok {
		return endInstants{earliest: day, latest: day}, true
	}
	if !monthShape.MatchString(value) {
		return endInstants{}, false
	}
	month, err := time.Parse("2006-01", value)
	if err != nil {
		return endInstants{}, false
	}
	return endInstants{earliest: month, latest: month.AddDate(0, 1, 0), month: true}, true
}

// Precision names an end value's precision: "day", "month", or "" for an empty value.
func Precision(end string) string {
	switch {
	case dayShape.MatchString(end):
		return "day"
	case monthShape.MatchString(end):
		return "month"
	}
	return ""
}

// Status reports the support status of a version's line at an instant. A day end D is
// unsupported from D 00:00 UTC; a month end from some instant in that month, so the line is
// ending from the month's first day and eol from the next month's first day. A line ends
// within twelve months when its earliest unsupported instant is before at plus one year.
func (s *Snapshot) Status(runtime, version string, at time.Time) LineStatus {
	at = at.UTC()
	key := LineKey(runtime, version)
	rt := s.Runtime(runtime)
	if key == "" || rt == nil {
		return LineStatus{Line: key, Status: "unknown", Reasons: []string{"unparsable_version"}}
	}
	index := slices.IndexFunc(rt.Lines, func(l ScheduleLine) bool { return l.Line == key })
	if index < 0 {
		return unlistedStatus(rt, key, at)
	}
	line := rt.Lines[index]
	result := lineStatus(line, at)
	result.Line = key
	return result
}

func lineStatus(line ScheduleLine, at time.Time) LineStatus {
	result := LineStatus{Status: "unknown", End: line.SecurityEnd, Precision: Precision(line.SecurityEnd)}
	release, _ := parseDay(line.Release)
	end, _ := parseEnd(line.SecurityEnd)
	switch {
	case at.Before(release):
		reason := "line_not_released"
		if line.PrereleaseStart != nil {
			if start, ok := parseDay(*line.PrereleaseStart); ok && !at.Before(start) {
				reason = "line_prerelease"
			}
		}
		result.Reasons = []string{reason}
	case line.Upstream == upstreamRetired:
		result.Status, result.Reasons = "eol", []string{"upstream_retired"}
	case line.Upstream != "" && (line.SecurityEnd == "" || at.Before(end.earliest)):
		// OpenJDK states no end date, so its state decides and the line is never ending.
		result.Reasons = []string{"upstream_unknown"}
		if line.Upstream == upstreamMaintained {
			result.Status, result.Reasons = "supported", []string{"upstream_only"}
		}
	case !at.Before(end.latest):
		result.Status = "eol"
		if line.Upstream != "" {
			result.Reasons = []string{"not_long_term"}
		}
	case !at.Before(end.earliest):
		result.Status, result.Reasons = "ending", []string{"end_month_precision"}
	case end.earliest.Before(at.AddDate(1, 0, 0)):
		result.Status = "ending"
	default:
		result.Status = "supported"
	}
	if line.Provisional {
		result.Reasons = append(result.Reasons, "provisional_date")
	}
	return result
}

// unlistedStatus classifies a line the schedule does not list: newer than the newest line,
// older than the oldest (eol when the oldest listed line is eol), or a gap the source omits.
func unlistedStatus(rt *RuntimeSchedule, key string, at time.Time) LineStatus {
	result := LineStatus{Line: key, Status: "unknown"}
	oldest, newest := rt.Lines[0], rt.Lines[len(rt.Lines)-1]
	switch {
	case CompareLineKeys(key, newest.Line) > 0:
		result.Reasons = []string{"line_newer_than_schedule"}
	case CompareLineKeys(key, oldest.Line) < 0:
		if lineStatus(oldest, at).Status == "eol" {
			result.Status, result.Reasons = "eol", []string{"older_than_oldest_listed_eol"}
		} else {
			result.Reasons = []string{"line_older_than_schedule"}
		}
	default:
		result.Reasons = []string{"line_not_in_schedule"}
	}
	return result
}

// Recommend applies the move-target policy: the oldest line released at the instant whose
// earliest unsupported instant is at least twelve months away, never below the floor
// version's line. Oldest is by release date, then line. A floor that names no line applies no
// floor. It returns the line key ("24", "3.12"), its security end, and the reason
// no_line_with_twelve_months when no line qualifies.
func (s *Snapshot) Recommend(runtime, floor string, at time.Time) (line, end, reason string) {
	at = at.UTC()
	rt := s.Runtime(runtime)
	if rt == nil {
		return "", "", "no_line_with_twelve_months"
	}
	floorKey := ""
	if floor != "" {
		floorKey = LineKey(runtime, floor)
	}
	horizon := at.AddDate(1, 0, 0)
	var best *ScheduleLine
	for i := range rt.Lines {
		candidate := &rt.Lines[i]
		release, _ := parseDay(candidate.Release)
		ends, _ := parseEnd(candidate.SecurityEnd)
		if release.After(at) || ends.earliest.Before(horizon) || floorKey != "" && CompareLineKeys(candidate.Line, floorKey) < 0 {
			continue
		}
		if best == nil || candidate.Release < best.Release || candidate.Release == best.Release && CompareLineKeys(candidate.Line, best.Line) < 0 {
			best = candidate
		}
	}
	if best == nil {
		return "", "", "no_line_with_twelve_months"
	}
	return best.Line, best.SecurityEnd, ""
}

// Lines lists a runtime's lines released at the instant, in line order.
func (s *Snapshot) Lines(runtime string, releasedAt time.Time) []string {
	rt := s.Runtime(runtime)
	if rt == nil {
		return nil
	}
	var lines []string
	for _, line := range rt.Lines {
		if release, ok := parseDay(line.Release); ok && !release.After(releasedAt.UTC()) {
			lines = append(lines, line.Line)
		}
	}
	return lines
}

// AgeDays is the number of whole days from the snapshot's retrieval date to the instant,
// negative before it; false for a snapshot without a retrieval date.
func (s *Snapshot) AgeDays(at time.Time) (int, bool) {
	if s.Retrieved == nil {
		return 0, false
	}
	retrieved, ok := parseDay(*s.Retrieved)
	if !ok {
		return 0, false
	}
	return int(math.Floor(at.UTC().Sub(retrieved).Hours() / 24)), true
}

// limits names what limits conclusions drawn from the snapshot at an instant:
// schedule_assumed:<id> for a legacy conversion, schedule_future before the retrieval date,
// and schedule_stale:<runtime> for each runtime more than 90 days after it.
func (s *Snapshot) limits(at time.Time) []string {
	var limits []string
	if s.isLegacy() {
		limits = append(limits, "schedule_assumed:"+s.ID)
	}
	if days, ok := s.AgeDays(at); ok {
		switch {
		case days < 0:
			limits = append(limits, "schedule_future")
		case days > staleAfterDays:
			for _, rt := range s.Runtimes {
				limits = append(limits, "schedule_stale:"+rt.Runtime)
			}
		}
	}
	return limits
}

// RuntimeLimits is limits restricted to one runtime: staleness of other runtimes is dropped.
func (s *Snapshot) RuntimeLimits(runtime string, at time.Time) []string {
	return slices.DeleteFunc(s.limits(at), func(limit string) bool {
		stale, ok := strings.CutPrefix(limit, "schedule_stale:")
		return ok && stale != runtime
	})
}
