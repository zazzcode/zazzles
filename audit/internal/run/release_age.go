package run

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"math"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"gopkg.in/yaml.v3"
)

// Rule: the read-only configuration gate and the declaration reader take the release-age
// locations from ReleaseAgeSettings and ReleaseAgeDirs, split configuration text with
// ConfigLines, and read every value with ReleaseAgeValue (an .npmrc) or WorkspaceReleaseAge (a
// pnpm YAML file) and ParseReleaseAge, so they cannot disagree on where a minimum is set or
// what it says.

// ReleaseAgeScopeUnsupported is the reason code of a release-age key set in configuration the
// gate reads outside the audited repository: an .npmrc above it or a user-level file.
const ReleaseAgeScopeUnsupported = "release_age_scope_unsupported"

// MaxReleaseAgeMinutes is the longest minimum accepted (model.MaxReleaseAgeMinutes).
const MaxReleaseAgeMinutes = model.MaxReleaseAgeMinutes

// ReleaseAgeSetting is one file and key a package manager reads its minimum release age from.
type ReleaseAgeSetting struct {
	File, Key string
	// Unit is the minutes in one unit of the value: 1,440 for days, 1 for minutes.
	Unit int
	// BeforePNPM11 marks a key pnpm 11 ignores; the gate still validates it.
	BeforePNPM11 bool
}

// releaseAgeKeys are every manager's release-age keys as an .npmrc spells them; npm compares
// keys case-sensitively, so a key in another case is not one of them.
var releaseAgeKeys = []string{"min-release-age", "minimum-release-age"}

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
	lineBreaks       = regexp.MustCompile(`[\r\n]+`)
	crlf             = regexp.MustCompile(`\r\n?`)
)

// ConfigLines splits .npmrc or pnpm YAML text into lines at every run of CR and LF, as npm's
// ini parser does (/[\r\n]+/) and as YAML does (CR, LF and CRLF all end a line), so a bare CR
// cannot hide a line from the gate that the package manager reads. Empty lines are dropped.
func ConfigLines(data []byte) []string {
	return slices.DeleteFunc(lineBreaks.Split(string(data), -1), func(line string) bool { return line == "" })
}

// LF returns data with every CRLF and bare CR changed to LF, so a reader that keeps empty lines
// and their numbers (a pip requirements file) splits at the line ends a bare CR makes too.
func LF(data []byte) []byte { return crlf.ReplaceAll(data, []byte("\n")) }

// ReleaseAgeValue returns the value a file assigns to key: the last `key=value` of an .npmrc,
// the key compared exactly as npm does, or the top-level `key: value` of a pnpm YAML file,
// without a trailing comment. Any other line is not the setting, whatever it mentions. ok is
// false when a YAML file repeats the key or quotes it, forms the grammar does not read.
func ReleaseAgeValue(file string, data []byte, key string) (value string, found, ok bool) {
	yaml := strings.HasSuffix(file, ".yaml")
	for _, line := range ConfigLines(data) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || trimmed[0] == '#' || !yaml && trimmed[0] == ';' {
			continue
		}
		if !yaml {
			name, text, assigned := strings.Cut(trimmed, "=")
			if assigned && strings.TrimSpace(name) == key {
				value, found = strings.TrimSpace(text), true
			}
			continue
		}
		if match := yamlTopKey.FindStringSubmatch(line); match != nil && match[1] == key {
			if found {
				return "", true, false
			}
			value, found = releaseAgeScalar(match[2]), true
		} else if strings.HasPrefix(line, `"`+key+`"`) || strings.HasPrefix(line, "'"+key+"'") {
			return "", true, false
		}
	}
	return value, found, true
}

// WorkspaceAge is what a pnpm YAML file says about the minimum release age.
type WorkspaceAge struct {
	// Minutes is the declared minimum when Found.
	Minutes int
	Found   bool
	// Exclude lists minimumReleaseAgeExclude with whitespace removed.
	Exclude []string
}

// WorkspaceReleaseAge reads minimumReleaseAge and minimumReleaseAgeExclude from a pnpm YAML
// file: the one reading the gate validates and the reader records. ok is false when the file
// is not valid YAML, sets the key in a form the line grammar does not read (the YAML decoder
// and the line grammar disagree), or holds a value outside the grammar.
func WorkspaceReleaseAge(data []byte) (WorkspaceAge, bool) {
	setting := releaseAgeSetting("pnpm", "pnpm-workspace.yaml")
	value, found, readable := ReleaseAgeValue(setting.File, data, setting.Key)
	var doc struct {
		Age     yaml.Node `yaml:"minimumReleaseAge"`
		Exclude yaml.Node `yaml:"minimumReleaseAgeExclude"`
	}
	if !readable || yaml.Unmarshal(data, &doc) != nil || (doc.Age.Kind != 0) != found {
		return WorkspaceAge{}, false
	}
	age := WorkspaceAge{Found: found}
	if doc.Exclude.Kind != 0 {
		if doc.Exclude.Kind != yaml.SequenceNode || len(doc.Exclude.Content) > 10_000 {
			return WorkspaceAge{}, false
		}
		for _, item := range doc.Exclude.Content {
			entry, valid := NormalizeReleaseAgeExclude(item.Value)
			if item.Kind != yaml.ScalarNode || item.Tag != "!!str" || !valid {
				return WorkspaceAge{}, false
			}
			age.Exclude = append(age.Exclude, entry)
		}
	}
	if found {
		minutes, valid := ParseReleaseAge(value, setting.Unit)
		decoded, same := ParseReleaseAge(doc.Age.Value, setting.Unit)
		if !valid || !same || decoded != minutes || doc.Age.Kind != yaml.ScalarNode {
			return WorkspaceAge{}, false
		}
		age.Minutes = minutes
	}
	return age, true
}

var releaseAgeExcludeName = regexp.MustCompile(`^(@[A-Za-z0-9*._~-]+/)?[A-Za-z0-9*._~-]+$`)

// NormalizeReleaseAgeExclude validates one pnpm exclusion and removes its whitespace.
func NormalizeReleaseAgeExclude(entry string) (string, bool) {
	entry = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, entry)
	if len(entry) > 256 {
		return "", false
	}
	name := entry
	if at := strings.LastIndexByte(entry, '@'); at > 0 {
		name = entry[:at]
		for version := range strings.SplitSeq(entry[at+1:], "||") {
			if !model.IsVersion(version) {
				return "", false
			}
		}
	}
	if !releaseAgeExcludeName.MatchString(name) {
		return "", false
	}
	return entry, true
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
// MaxReleaseAgeMinutes once multiplied by unit. Minutes are rounded to the nearest whole, and a
// positive value below one minute counts as one: the manager holds releases for it, so it is
// not an explicit zero.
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
	if minutes > 0 && minutes < 1 {
		return 1, true
	}
	return int(math.Round(minutes)), true
}

// releaseAgeKey reports whether an .npmrc key, as written, is any manager's release-age key.
func releaseAgeKey(key string) bool { return slices.Contains(releaseAgeKeys, key) }

// YarnGate is what one .yarnrc.yml says about Yarn's minimum release age (D-9 of Audit 06).
type YarnGate struct {
	// Minutes is the top-level npmMinimalAgeGate when Found.
	Minutes int
	Found   bool
	// ScopedMinutes is the longest npmScopes.<scope>.npmMinimalAgeGate when Scoped.
	ScopedMinutes int
	Scoped        bool
	// YarnPath is yarnPath as written, when YarnPathSet; a value that is not text is set and
	// empty. Yarn runs that release file in place of itself, and its name gives its version
	// (#402).
	YarnPath    string
	YarnPathSet bool
}

// YarnDefaultGateMinutes is Yarn's default npmMinimalAgeGate, one day, since Yarn 4.15.0.
const YarnDefaultGateMinutes = 1440

var yarnExactVersion = regexp.MustCompile(`^([0-9]+)\.([0-9]+)\.[0-9]+(-[0-9A-Za-z.-]+)?$`)

// YarnDefaultGate reports whether a Yarn version has the default release age (4.15.0 or later),
// and whether the version is known. Only an exact major.minor.patch is read: a range or a
// partial version is not known. A prerelease is known to apply when its base is past 4.15 (4.16
// or 5); a prerelease of 4.15.0 or earlier is not known, since the default may not be in it yet.
func YarnDefaultGate(version string) (applies, known bool) {
	match := yarnExactVersion.FindStringSubmatch(version)
	if match == nil {
		return false, false
	}
	major, errMajor := strconv.Atoi(match[1])
	minor, errMinor := strconv.Atoi(match[2])
	if errMajor != nil || errMinor != nil {
		return false, false
	}
	applies = major > 4 || major == 4 && minor >= 15
	if match[3] != "" {
		past := major > 4 || major == 4 && minor > 15
		return past, past
	}
	return applies, true
}

var yarnDuration = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?)(ms|s|m|h|d|w)?$`)

// yarnUnits are the minutes in one unit of a Yarn duration; a bare number is minutes.
var yarnUnits = map[string]float64{"ms": 1.0 / 60000, "s": 1.0 / 60, "": 1, "m": 1, "h": 60, "d": 24 * 60, "w": 7 * 24 * 60}

// YarnReleaseAge reads npmMinimalAgeGate, every npmScopes.<scope>.npmMinimalAgeGate and yarnPath
// from a .yarnrc.yml. ok is false when the file is not one YAML mapping (a second document
// included, which Yarn refuses too) or a gate is not a duration Yarn accepts: an invalid value is
// never read as absent.
func YarnReleaseAge(data []byte) (YarnGate, bool) {
	var doc struct {
		Gate     yaml.Node `yaml:"npmMinimalAgeGate"`
		YarnPath yaml.Node `yaml:"yarnPath"`
		Scopes   map[string]struct {
			Gate yaml.Node `yaml:"npmMinimalAgeGate"`
		} `yaml:"npmScopes"`
	}
	var gate YarnGate
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&doc); err != nil && !errors.Is(err, io.EOF) {
		return gate, false
	}
	if err := decoder.Decode(new(yaml.Node)); !errors.Is(err, io.EOF) {
		return gate, false
	}
	if doc.Gate.Kind != 0 {
		minutes, ok := yarnGateMinutes(doc.Gate)
		if !ok {
			return gate, false
		}
		gate.Minutes, gate.Found = minutes, true
	}
	if doc.YarnPath.Kind != 0 {
		gate.YarnPathSet = true
		if doc.YarnPath.Kind == yaml.ScalarNode && doc.YarnPath.Tag == "!!str" {
			gate.YarnPath = doc.YarnPath.Value
		}
	}
	for _, scope := range doc.Scopes {
		if scope.Gate.Kind == 0 {
			continue
		}
		minutes, ok := yarnGateMinutes(scope.Gate)
		if !ok {
			return gate, false
		}
		gate.ScopedMinutes, gate.Scoped = max(gate.ScopedMinutes, minutes), true
	}
	return gate, true
}

// yarnGateMinutes converts one gate value: a non-negative number of minutes, or a number with one
// of the units ms, s, m, h, d or w, quoted or not, decimals allowed, as Yarn 4.19.0 accepts it.
// The minutes are rounded up, so the value is never laxer than Yarn's, and at most
// MaxReleaseAgeMinutes.
func yarnGateMinutes(node yaml.Node) (int, bool) {
	match := yarnDuration.FindStringSubmatch(node.Value)
	if node.Kind != yaml.ScalarNode || len(node.Value) > 32 || match == nil ||
		!slices.Contains([]string{"!!int", "!!float", "!!str"}, node.Tag) {
		return 0, false
	}
	number, err := strconv.ParseFloat(match[1], 64)
	// A product such as 0.1h is 6.000000000000001 in floating point; the tolerance keeps it 6.
	minutes := math.Ceil(number*yarnUnits[match[2]] - 1e-9)
	if number > 0 {
		// Any positive gate holds releases, so it is never recorded as disabled.
		minutes = max(minutes, 1)
	}
	if err != nil || minutes > MaxReleaseAgeMinutes {
		return 0, false
	}
	return int(minutes), true
}
