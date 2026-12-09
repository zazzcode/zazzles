package run

import (
	"io/fs"
	"math"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Rule: the read-only configuration gate and the declaration reader take the release-age
// locations from ReleaseAgeSettings and ReleaseAgeDirs, and read every value with
// ReleaseAgeValue and ParseReleaseAge, so they cannot disagree on where a minimum is set or
// what it says.

// ReleaseAgeScopeUnsupported is the reason code of a release-age key set in configuration the
// gate reads outside the audited repository: an .npmrc above it or a user-level file.
const ReleaseAgeScopeUnsupported = "release_age_scope_unsupported"

// MaxReleaseAgeMinutes is the longest minimum accepted, 10 years (3,650 days) in minutes.
const MaxReleaseAgeMinutes = 3650 * 24 * 60

// ReleaseAgeSetting is one file and key a package manager reads its minimum release age from.
type ReleaseAgeSetting struct {
	File, Key string
	// Unit is the minutes in one unit of the value: 1,440 for days, 1 for minutes.
	Unit int
	// BeforePNPM11 marks a key pnpm 11 ignores; the gate still validates it.
	BeforePNPM11 bool
}

// releaseAgeKeys are every manager's release-age keys, as the gate compares .npmrc keys and as
// a pnpm YAML file spells its key.
var releaseAgeKeys = []string{"min-release-age", "minimum-release-age", "minimumReleaseAge"}

// ReleaseAgeSettings lists a manager's settings in precedence order within one directory
// walk: pnpm's workspace file before its .npmrc key, npm's .npmrc key alone.
func ReleaseAgeSettings(manager string) []ReleaseAgeSetting {
	switch manager {
	case "npm":
		return []ReleaseAgeSetting{{File: ".npmrc", Key: "min-release-age", Unit: 24 * 60}}
	case "pnpm":
		return []ReleaseAgeSetting{{File: "pnpm-workspace.yaml", Key: "minimumReleaseAge", Unit: 1},
			{File: ".npmrc", Key: "minimum-release-age", Unit: 1, BeforePNPM11: true}}
	}
	return nil
}

// releaseAgeSetting returns the manager's setting read from file, if any.
func releaseAgeSetting(manager, file string) *ReleaseAgeSetting {
	for _, setting := range ReleaseAgeSettings(manager) {
		if setting.File == file {
			return &setting
		}
	}
	return nil
}

// ReleaseAgeDirs lists, nearest first, the directories whose files may set a project's minimum
// release age: the project directory and each ancestor up to the audited repository's root,
// all target-relative in slash form. It is empty for a path outside the target.
func ReleaseAgeDirs(project string) []string {
	if !fs.ValidPath(project) {
		return nil
	}
	dirs := []string{project}
	for current := project; current != "."; {
		current = path.Dir(current)
		dirs = append(dirs, current)
	}
	return dirs
}

var (
	releaseAgeNumber = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
	yamlTopKey       = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9]*) *:(.*)$`)
)

// ReleaseAgeValue returns the value a file assigns to key: the last `key=value` of an .npmrc
// (keys compared in lower case, as the gate approves them), or the top-level `key: value` of
// a pnpm YAML file, without a trailing comment. ok is false when a YAML file names the key in
// any other form (quoted, nested, flow style or repeated), which the grammar does not read.
func ReleaseAgeValue(file string, data []byte, key string) (value string, found, ok bool) {
	yaml := strings.HasSuffix(file, ".yaml")
	for line := range strings.SplitSeq(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || trimmed[0] == '#' || !yaml && trimmed[0] == ';' {
			continue
		}
		if !yaml {
			name, text, assigned := strings.Cut(trimmed, "=")
			if assigned && strings.ToLower(strings.TrimSpace(name)) == strings.ToLower(key) {
				value, found = strings.TrimSpace(text), true
			}
			continue
		}
		if !strings.Contains(line, key) {
			continue
		}
		match := yamlTopKey.FindStringSubmatch(line)
		switch {
		case match != nil && match[1] == key && !found:
			value, found = releaseAgeScalar(match[2]), true
		case match != nil && match[1] != key && !strings.Contains(match[2], key):
			// Another top-level key that only begins with this one, such as its Exclude list.
		case strings.HasPrefix(trimmed, "- ") && !strings.Contains(trimmed, ":"):
			// A list entry naming a package.
		default:
			return "", true, false
		}
	}
	return value, found, true
}

// releaseAgeScalar trims a plain YAML scalar and drops a trailing comment; a quoted scalar keeps its
// quotes for ParseReleaseAge.
func releaseAgeScalar(text string) string {
	text = strings.TrimSpace(text)
	if text != "" && text[0] != '\'' && text[0] != '"' {
		if i := strings.Index(text, " #"); i >= 0 {
			text = text[:i]
		}
	} else if len(text) > 1 {
		if end := strings.IndexByte(text[1:], text[0]); end >= 0 {
			if rest := strings.TrimSpace(text[end+2:]); rest == "" || rest[0] == '#' {
				text = text[:end+2]
			}
		}
	}
	return strings.TrimSpace(text)
}

// ParseReleaseAge converts a value to whole minutes. The value is trimmed and loses one pair of
// matching surrounding quotes; it must then be digits with an optional fraction, and at most
// MaxReleaseAgeMinutes once multiplied by unit. Minutes are rounded to the nearest whole.
func ParseReleaseAge(value string, unit int) (int, bool) {
	value = strings.TrimSpace(value)
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
		value = value[1 : len(value)-1]
	}
	if len(value) > 32 || !releaseAgeNumber.MatchString(value) {
		return 0, false
	}
	number, err := strconv.ParseFloat(value, 64)
	minutes := number * float64(unit)
	if err != nil || minutes > MaxReleaseAgeMinutes {
		return 0, false
	}
	return int(math.Round(minutes)), true
}

// releaseAgeKey reports whether an .npmrc key (lower case) is any manager's release-age key.
func releaseAgeKey(key string) bool {
	for _, name := range releaseAgeKeys {
		if strings.ToLower(name) == key {
			return true
		}
	}
	return false
}
