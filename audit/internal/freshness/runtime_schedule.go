package freshness

import (
	_ "embed"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
)

//go:embed php-schedule.json
var phpScheduleJSON []byte

//go:embed python-schedule.json
var pythonScheduleJSON []byte

var (
	majorMinor = regexp.MustCompile(`^v?([0-9]+)\.([0-9]+)(?:\.|$)`)
	majorOnly  = regexp.MustCompile(`^v?([0-9]+)(?:\.([0-9]+|[xX*]))?(?:\.([0-9]+|[xX*]))?$`)
)

func runtimeSchedule(runtime string) (nodeSchedule, bool) {
	var data []byte
	switch runtime {
	case "node":
		data = nodeScheduleJSON
	case "php":
		data = phpScheduleJSON
	case "python":
		data = pythonScheduleJSON
	default:
		return nodeSchedule{}, false
	}
	var schedule nodeSchedule
	return schedule, json.Unmarshal(data, &schedule) == nil
}

// RuntimeSchedule returns the pinned schedule source URL for a runtime ("node", "php", "python").
func RuntimeSchedule(runtime string) string {
	schedule, _ := runtimeSchedule(runtime)
	return schedule.Source
}

func lineKey(runtime, version string) string {
	version = strings.TrimSpace(version)
	if runtime == "node" {
		parts := majorOnly.FindStringSubmatch(version)
		if parts == nil {
			return ""
		}
		if parts[1] == "0" && parts[2] != "" {
			return "v0." + parts[2]
		}
		return "v" + parts[1]
	}
	if parts := majorMinor.FindStringSubmatch(version); parts != nil {
		return parts[1] + "." + parts[2]
	}
	return ""
}

// RuntimeLine reports the release line of a runtime version and its support status at a time:
// "supported", "ending" (security support ends within 12 months of at), "eol", or "unknown"
// for an unparsable version, an unlisted line, or a line not yet released.
func RuntimeLine(runtime, version string, at time.Time) (line, eol, status string) {
	schedule, ok := runtimeSchedule(runtime)
	key := lineKey(runtime, version)
	if !ok || key == "" {
		return "", "", "unknown"
	}
	window, listed := schedule.Lines[key]
	start, startErr := time.Parse(time.DateOnly, window.Start)
	end, endErr := time.Parse(time.DateOnly, window.End)
	if !listed || startErr != nil || endErr != nil || at.Before(start) {
		return key, "", "unknown"
	}
	switch {
	case !at.Before(end):
		return key, window.End, "eol"
	case end.Before(at.AddDate(1, 0, 0)):
		return key, window.End, "ending"
	}
	return key, window.End, "supported"
}

// RecommendedRuntime applies the move-target policy: the OLDEST release line that has started
// and still has at least a year of security support left at the given time. That keeps the
// blast radius of a runtime move minimal while leaving a year of runway. It returns an empty
// version when no line qualifies.
func RecommendedRuntime(runtime string, at time.Time) (version, eol string) {
	return RecommendedRuntimeFrom(runtime, at, "")
}

// RecommendedRuntimeFrom applies the same policy among lines at or above the line of floor, a
// bound runtime version, so a runtime is never recommended a downgrade. A floor that names no
// scheduled line applies no floor.
func RecommendedRuntimeFrom(runtime string, at time.Time, floor string) (version, eol string) {
	schedule, ok := runtimeSchedule(runtime)
	if !ok {
		return "", ""
	}
	var floorStart time.Time
	if window, listed := schedule.Lines[lineKey(runtime, floor)]; listed && floor != "" {
		floorStart, _ = time.Parse(time.DateOnly, window.Start)
	}
	type candidate struct {
		key        string
		start, end time.Time
	}
	var eligible []candidate
	for key, window := range schedule.Lines {
		start, startErr := time.Parse(time.DateOnly, window.Start)
		end, endErr := time.Parse(time.DateOnly, window.End)
		if startErr == nil && endErr == nil && !start.After(at) && !end.Before(at.AddDate(1, 0, 0)) && !start.Before(floorStart) {
			eligible = append(eligible, candidate{key, start, end})
		}
	}
	if len(eligible) == 0 {
		return "", ""
	}
	// Equal start dates break by line key, never by map order.
	slices.SortFunc(eligible, func(a, b candidate) int {
		if c := a.start.Compare(b.start); c != 0 {
			return c
		}
		return strings.Compare(a.key, b.key)
	})
	first := eligible[0]
	if runtime == "node" {
		return strings.TrimPrefix(first.key, "v") + ".0.0", first.end.Format(time.DateOnly)
	}
	return first.key + ".0", first.end.Format(time.DateOnly)
}

// RuntimeLines lists a runtime schedule's line keys ("24", "8.3", "3.12") oldest first by start
// date, then key; Node's "v" prefix is dropped.
func RuntimeLines(runtime string) []string {
	schedule, _ := runtimeSchedule(runtime)
	keys := slices.Collect(maps.Keys(schedule.Lines))
	slices.SortFunc(keys, func(a, b string) int {
		if c := strings.Compare(schedule.Lines[a].Start, schedule.Lines[b].Start); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	for i := range keys {
		keys[i] = strings.TrimPrefix(keys[i], "v")
	}
	return keys
}
