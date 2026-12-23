package model

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var composerNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*/[a-z0-9][a-z0-9_.-]*$`)
var composerNumericVersion = regexp.MustCompile(`^(?i)v?([0-9]+(?:\.[0-9]+){0,3})(?:-stable)?(?:\+[0-9a-z.-]+)?$`)

func IsComposerPackage(name string) bool { return composerNamePattern.MatchString(name) }

// Composer releases normalize numeric tags to four components.
func composerVersion(version string) ([4]int64, int) {
	var values [4]int64
	parsed := composerNumericVersion.FindStringSubmatch(version)
	if parsed == nil {
		return values, 0
	}
	parts := strings.Split(parsed[1], ".")
	for i, part := range parts {
		value, err := strconv.ParseInt(part, 10, 63)
		if err != nil {
			return values, 0
		}
		values[i] = value
	}
	return values, len(parts)
}

func IsComposerStable(version string) bool { _, n := composerVersion(version); return n != 0 }

func CompareComposerVersions(a, b string) int {
	x, n := composerVersion(a)
	y, m := composerVersion(b)
	if n == 0 || m == 0 {
		return cmp.Compare(a, b)
	}
	return slices.Compare(x[:], y[:])
}

func ComposerChangeSize(a, b string) string {
	x, n := composerVersion(a)
	y, m := composerVersion(b)
	if n == 0 || m == 0 {
		return "unknown"
	}
	for i, label := range []string{"major", "minor", "patch", "revision"} {
		if x[i] != y[i] {
			return label
		}
	}
	return "unknown"
}

var composerClause = regexp.MustCompile(`([!<>=~^]{1,2})\s+`)
var composerWildcard = regexp.MustCompile(`(?i)^v?([0-9]+(?:\.[0-9]+){0,2})\.(?:x|\*)(?:\.(?:x|\*))*$`)
var composerSuffixed = regexp.MustCompile(`^(?i)(v?[0-9]+(?:\.[0-9]+){0,3})[._-]?(dev|alpha|beta|a|b|rc|patch|pl|p)[.-]?[0-9]*$`)
var composerRuntimeBoundary = regexp.MustCompile(`[0-9]+(?:\.[0-9]+){0,3}`)

// MinimumComposerPHP finds the lowest matching PHP release from the constraint's numeric
// boundaries. When above is set it finds the first later release. PHP has three numeric
// components, even though Composer's comparison also supports a revision component.
func MinimumComposerPHP(constraint, above string) string {
	if strings.TrimSpace(constraint) == "" {
		return ""
	}
	var best string
	test := func(v [4]int64) {
		candidate := strconv.FormatInt(v[0], 10) + "." + strconv.FormatInt(v[1], 10) + "." + strconv.FormatInt(v[2], 10)
		if above != "" && CompareComposerVersions(candidate, above) <= 0 ||
			best != "" && CompareComposerVersions(candidate, best) >= 0 {
			return
		}
		if matches, known := MatchComposerConstraint(candidate, constraint); known && matches {
			best = candidate
		}
	}
	test([4]int64{})
	boundaries := composerRuntimeBoundary.FindAllString(constraint, -1)
	if above != "" {
		boundaries = append(boundaries, above)
	}
	for _, boundary := range boundaries {
		version, n := composerVersion(boundary)
		if n == 0 {
			continue
		}
		test(version)
		for part := range 3 {
			if version[part] < 1<<62-1 {
				test(composerUpper(version, part))
			}
		}
	}
	return best
}

// MatchComposerConstraint evaluates stable releases against numeric Composer
// selectors. Branches and stability suffixes outside this subset stay unknown.
func MatchComposerConstraint(version, constraint string) (bool, bool) {
	return matchComposer(version, constraint, false)
}

// MatchComposerAdvisory evaluates a stable release against an advisory's affected range. Unlike
// MatchComposerConstraint it also reads a bound with a stability or patch suffix, such as
// >=5.0.0-RC1 or <2.4.8-p3. The recommendation evaluator does not use it: its results are saved
// and replayed under a version.
func MatchComposerAdvisory(version, affected string) (bool, bool) {
	return matchComposer(version, affected, true)
}

func matchComposer(version, constraint string, suffixes bool) (bool, bool) {
	v, n := composerVersion(version)
	if n == 0 {
		return false, false
	}
	constraint = strings.ReplaceAll(constraint, "||", "|")
	allKnown := true
	for _, alternative := range strings.Split(constraint, "|") {
		selected, known := composerIntersection(v, strings.TrimSpace(alternative), suffixes)
		if selected && known {
			return true, true
		}
		allKnown = allKnown && known
	}
	return false, allKnown
}

func composerIntersection(v [4]int64, constraint string, suffixes bool) (bool, bool) {
	if from, to, rangeOK := strings.Cut(constraint, " - "); rangeOK {
		low, n := composerVersion(from)
		high, m := composerVersion(to)
		if n == 0 || m == 0 {
			return false, false
		}
		if m < 3 {
			return inComposerInterval(v, low, composerUpper(high, m-1)), true
		}
		return slices.Compare(v[:], low[:]) >= 0 && slices.Compare(v[:], high[:]) <= 0, true
	}
	constraint = composerClause.ReplaceAllString(constraint, "${1}")
	parts := strings.Fields(strings.ReplaceAll(constraint, ",", " "))
	if len(parts) == 0 {
		return false, false
	}
	matched := true
	for _, part := range parts {
		ok, known := composerTerm(v, part, suffixes)
		if !known {
			return false, false
		}
		matched = matched && ok
	}
	return matched, true
}

func composerTerm(v [4]int64, term string, suffixes bool) (bool, bool) {
	if term == "*" || strings.EqualFold(term, "x") {
		return true, true
	}
	operator := ""
	for _, prefix := range []string{"<=", ">=", "!=", "==", "<>", "<", ">", "=", "~", "^"} {
		if tail, ok := strings.CutPrefix(term, prefix); ok {
			operator, term = prefix, tail
			break
		}
	}
	if wildcard := composerWildcard.FindStringSubmatch(term); wildcard != nil {
		low, n := composerVersion(wildcard[1])
		if n == 0 {
			return false, false
		}
		in := inComposerInterval(v, low, composerUpper(low, n-1))
		switch operator {
		case "", "=", "==":
			return in, true
		case "!=", "<>":
			return !in, true
		default:
			return false, false
		}
	}
	// A stable release is above a dev version, alpha, beta or RC of the same numbers and below a patch of them.
	tie := 0
	if m := composerSuffixed.FindStringSubmatch(term); suffixes && m != nil {
		if operator == "^" || operator == "~" {
			return false, false
		}
		term, tie = m[1], 1
		if strings.HasPrefix(strings.ToLower(m[2]), "p") {
			tie = -1
		}
	}
	target, n := composerVersion(term)
	if n == 0 {
		return false, false
	}
	order := cmp.Or(slices.Compare(v[:], target[:]), tie)
	switch operator {
	case "^":
		i := 0
		for i < n-1 && target[i] == 0 {
			i++
		}
		return inComposerInterval(v, target, composerUpper(target, i)), true
	case "~":
		return inComposerInterval(v, target, composerUpper(target, max(0, n-2))), true
	case "<":
		return order < 0, true
	case ">":
		return order > 0, true
	case "<=":
		return order <= 0, true
	case ">=":
		return order >= 0, true
	case "!=", "<>":
		return order != 0, true
	default:
		return order == 0, true
	}
}

func inComposerInterval(v, low, high [4]int64) bool {
	return slices.Compare(v[:], low[:]) >= 0 && slices.Compare(v[:], high[:]) < 0
}
func composerUpper(version [4]int64, component int) [4]int64 {
	version[component]++
	clear(version[component+1:])
	return version
}
