// Package mavenversion holds Maven's version scheme: the order of versions and what Audit asks
// about them.
package mavenversion

import (
	"cmp"
	"regexp"
	"strings"

	"example.test/resolver/mavenorder"
)

// Valid reports whether a text is one version. Maven accepts almost any text, so this refuses only
// what is a range, a property that nothing replaced, or no text.
func Valid(version string) bool {
	return version != "" && !strings.ContainsAny(version, " \t\r\n[](),") && !strings.Contains(version, "${")
}

// Compare orders two versions as Maven's resolver does: 1.0 and 1.0.0 are the same version, and a
// number of any length is a number. No text sorts before every version.
func Compare(a, b string) int {
	if a == "" || b == "" {
		return cmp.Compare(len(a), len(b))
	}
	return mavenorder.Compare(a, b)
}

// Minimum returns the version of a range text of the form ">=X", or "" for any other text.
func Minimum(rng string) string {
	version, ok := strings.CutPrefix(rng, ">=")
	if version = strings.TrimSpace(version); !ok || !Valid(version) {
		return ""
	}
	return version
}

// Change returns the size of an upgrade: the first number, counted from the left, in which the two
// versions differ. The first is "major", the second "minor", and any later one or a qualifier
// alone is "patch". It is "unknown" for a version that does not start with a number and for a
// target that is not higher.
func Change(from, to string) string {
	a, b := numbers(from), numbers(to)
	if !Valid(from) || !Valid(to) || a == nil || b == nil || Compare(from, to) >= 0 {
		return "unknown"
	}
	for i, size := range []string{"major", "minor"} {
		if numberAt(a, i) != numberAt(b, i) {
			return size
		}
	}
	return "patch"
}

var leadingNumbers = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*`)

// numbers returns the numbers at the start of a version without leading zeros.
func numbers(version string) []string {
	text := leadingNumbers.FindString(version)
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
func numberAt(numbers []string, i int) string {
	if i < len(numbers) {
		return numbers[i]
	}
	return ""
}

var comparatorSpace = regexp.MustCompile(`([<>=])\s+`)

// MatchRange reports whether a version is inside a range text of the form ">=a <b || ...", and
// whether the text was understood. "*" is every version.
func MatchRange(version, rng string) (matched, understood bool) {
	if !Valid(version) || strings.TrimSpace(rng) == "" {
		return false, false
	}
	for alternative := range strings.SplitSeq(rng, "||") {
		inside, ok := matchAll(version, comparatorSpace.ReplaceAllString(alternative, "$1"))
		if !ok {
			return false, false
		}
		matched = matched || inside
	}
	return matched, true
}

// matchAll reports whether a version meets every comparator of one alternative.
func matchAll(version, alternative string) (matched, understood bool) {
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
		if !Valid(bound) {
			return false, false
		}
		order := Compare(version, bound)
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
