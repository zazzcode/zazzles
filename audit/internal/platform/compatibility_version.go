package platform

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var compatibilityVersionPattern = regexp.MustCompile(`^v?[0-9]+(?:\.[0-9]+){0,2}$`)

type compatibilityVersion struct {
	n     [3]int
	width int
}

func parseCompatibilityVersion(raw string) (compatibilityVersion, bool) {
	if !compatibilityVersionPattern.MatchString(raw) {
		return compatibilityVersion{}, false
	}
	fields := strings.Split(strings.TrimPrefix(raw, "v"), ".")
	result := compatibilityVersion{width: len(fields)}
	for i, field := range fields {
		value, err := strconv.Atoi(field)
		if err != nil || value > 1000000 {
			return compatibilityVersion{}, false
		}
		result.n[i] = value
	}
	return result, true
}

func (v compatibilityVersion) minorLine() string { return fmt.Sprintf("%d.%d", v.n[0], v.n[1]) }
func (v compatibilityVersion) majorLine() string { return strconv.Itoa(v.n[0]) }

func compareVersionPrefix(a, b compatibilityVersion, width int) int {
	for i := range width {
		if c := cmp.Compare(a.n[i], b.n[i]); c != 0 {
			return c
		}
	}
	return 0
}

func sameMinorRelease(a, b string) bool {
	left, leftOK := parseCompatibilityVersion(a)
	right, rightOK := parseCompatibilityVersion(b)
	return leftOK && rightOK && left.width >= 2 && right.width >= 2 && compareVersionPrefix(left, right, 2) == 0
}

func evaluateVersionPair(rules []versionRule, driver, peer string, byMajor bool) (string, string) {
	clientVersion, clientOK := parseCompatibilityVersion(driver)
	peerVersion, peerOK := parseCompatibilityVersion(peer)
	if !clientOK || !peerOK || clientVersion.width < 2 || !byMajor && peerVersion.width < 2 {
		return "unknown", ""
	}
	for _, row := range rules {
		low, _ := parseCompatibilityVersion(row.Min)
		high, _ := parseCompatibilityVersion(row.Max)
		if compareVersionPrefix(clientVersion, low, low.width) < 0 || compareVersionPrefix(clientVersion, high, high.width) > 0 {
			continue
		}
		if minimum, ok := parseCompatibilityVersion(row.MinimumPeer); ok {
			source := row.MinimumSource
			if source == "" {
				source = row.Source
			}
			order := compareVersionPrefix(peerVersion, minimum, min(peerVersion.width, minimum.width))
			if order < 0 {
				return "incompatible", source
			}
			if order == 0 && peerVersion.width < minimum.width {
				for _, requiredComponent := range minimum.n[peerVersion.width:minimum.width] {
					if requiredComponent > 0 {
						return "unknown", source
					}
				}
			}
		}
		line := peerVersion.minorLine()
		if byMajor {
			line = peerVersion.majorLine()
		}
		switch {
		case slices.Contains(row.Supported, line):
			return "supported", row.Source
		case slices.Contains(row.Partial, line):
			return "partial", row.Source
		default:
			return "unknown", row.Source
		}
	}
	return "unknown", ""
}

// composerPair evaluates only common numeric Composer constraints, since Composer
// uses different tilde semantics from npm. Other selector forms remain unknown.
func composerPair(version, constraint string) string {
	actual, ok := parseCompatibilityVersion(version)
	if !ok || constraint == "" {
		return "unknown"
	}
	unknown := false
	for _, clause := range strings.Split(strings.ReplaceAll(constraint, "||", "|"), "|") {
		matched, supported := composerClause(actual, clause)
		if supported && matched {
			return "supported"
		}
		unknown = unknown || !supported
	}
	if unknown {
		return "unknown"
	}
	return "incompatible"
}

var spaceAfterOperator = regexp.MustCompile(`([<>=^~]+)\s+([v0-9])`)

func composerClause(actual compatibilityVersion, clause string) (bool, bool) {
	clause = spaceAfterOperator.ReplaceAllString(strings.ReplaceAll(clause, ",", " "), "${1}${2}")
	terms := strings.Fields(clause)
	known := len(terms) != 0
	for _, term := range terms {
		matched, supported := composerTerm(actual, term)
		if supported && !matched {
			return false, true
		}
		known = known && supported
	}
	return known, known
}

func composerTerm(actual compatibilityVersion, term string) (bool, bool) {
	at := strings.IndexAny(term, "v0123456789")
	if at == -1 {
		return false, false
	}
	bound, ok := parseCompatibilityVersion(term[at:])
	if !ok {
		return false, false
	}
	order := compareVersionPrefix(actual, bound, 3)
	switch term[:at] {
	case "", "=", "==":
		return order == 0, true
	case ">=":
		return order >= 0, true
	case "<=":
		return order <= 0, true
	case ">":
		return order > 0, true
	case "<":
		return order < 0, true
	case "^", "~":
		index := 0
		if term[:at] == "^" {
			for index < bound.width-1 && bound.n[index] == 0 {
				index++
			}
		} else if bound.width == 3 {
			// Composer ~1.2 admits versions below 2.0, and ~1.2.3 below 1.3.
			index = 1
		}
		ceiling := bound
		ceiling.n[index]++
		clear(ceiling.n[index+1:])
		return order >= 0 && compareVersionPrefix(actual, ceiling, 3) < 0, true
	default:
		return false, false
	}
}
