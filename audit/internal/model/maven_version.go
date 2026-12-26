package model

// This file holds Maven's version scheme: the order of versions and what Audit asks about them.

import (
	"cmp"
	"regexp"
	"strings"

	mavensemver "deps.dev/util/semver"
)

// Valid reports whether a text is one version. Maven accepts almost any text, so this refuses only
// what is a range, a property that nothing replaced, or no text.
func MavenIsVersion(version string) bool {
	return version != "" && !strings.ContainsAny(version, " \t\r\n[](),") && !strings.Contains(version, "${")
}

// Compare orders two versions as Maven does. A text that the library cannot read, such as no text
// or a number of more than 19 digits, sorts before every version, and two such texts sort as texts.
func MavenCompare(a, b string) int {
	switch aReads, bReads := mavenReadable(a), mavenReadable(b); {
	case aReads && bReads:
		return mavensemver.Maven.Compare(a, b)
	case aReads:
		return 1
	case bReads:
		return -1
	}
	return cmp.Compare(a, b)
}

func mavenReadable(version string) bool {
	_, err := mavensemver.Maven.Parse(version)
	return version != "" && err == nil
}

// Minimum returns the version of a range text of the form ">=X", or "" for any other text.
func MavenMinimum(rng string) string {
	version, ok := strings.CutPrefix(rng, ">=")
	if version = strings.TrimSpace(version); !ok || !MavenIsVersion(version) {
		return ""
	}
	return version
}

// Change returns the size of an upgrade: the first number, counted from the left, in which the two
// versions differ. The first is "major", the second "minor", and any later one or a qualifier
// alone is "patch". It is "unknown" for a version that does not start with a number and for a
// target that is not higher.
func MavenChange(from, to string) string {
	a, b := mavenNumbers(from), mavenNumbers(to)
	if !MavenIsVersion(from) || !MavenIsVersion(to) || a == nil || b == nil || MavenCompare(from, to) >= 0 {
		return "unknown"
	}
	for i, size := range []string{"major", "minor"} {
		if mavenNumberAt(a, i) != mavenNumberAt(b, i) {
			return size
		}
	}
	return "patch"
}

var mavenLeadingNumbers = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*`)

// numbers returns the numbers at the start of a version without leading zeros.
func mavenNumbers(version string) []string {
	text := mavenLeadingNumbers.FindString(version)
	if text == "" {
		return nil
	}
	parts := strings.Split(text, ".")
	for i, part := range parts {
		parts[i] = strings.TrimLeft(part, "0")
	}
	return parts
}

// numberAt returns a number, or "" for zero and for one that the version does not write.
func mavenNumberAt(numbers []string, i int) string {
	if i < len(numbers) {
		return numbers[i]
	}
	return ""
}

var mavenComparatorSpace = regexp.MustCompile(`([<>=])\s+`)

// MatchRange reports whether a version is inside a range text of the form ">=a <b || ...", and
// whether the text was understood. "*" is every version.
func MavenMatchRange(version, rng string) (matched, understood bool) {
	if !MavenIsVersion(version) || strings.TrimSpace(rng) == "" {
		return false, false
	}
	for alternative := range strings.SplitSeq(rng, "||") {
		inside, ok := mavenMatchAll(version, mavenComparatorSpace.ReplaceAllString(alternative, "$1"))
		if !ok {
			return false, false
		}
		matched = matched || inside
	}
	return matched, true
}

// matchAll reports whether a version meets every comparator of one alternative.
func mavenMatchAll(version, alternative string) (matched, understood bool) {
	comparators := strings.Fields(alternative)
	if len(comparators) == 0 {
		return false, false
	}
	matched = true
	for _, comparator := range comparators {
		if comparator == "*" {
			continue
		}
		bound := strings.TrimLeft(comparator, "<>=")
		if !MavenIsVersion(bound) {
			return false, false
		}
		order := MavenCompare(version, bound)
		var meets bool
		switch comparator[:len(comparator)-len(bound)] {
		case ">=":
			meets = order >= 0
		case ">":
			meets = order > 0
		case "<=":
			meets = order <= 0
		case "<":
			meets = order < 0
		case "=", "":
			meets = order == 0
		default:
			return false, false
		}
		matched = matched && meets
	}
	return matched, true
}

// MavenVersions is the version scheme of Maven packages.
var MavenVersions = &VersionScheme{Compare: MavenCompare, Valid: MavenIsVersion, Minimum: MavenMinimum, Change: MavenChange}
