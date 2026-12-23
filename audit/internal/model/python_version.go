package model

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var pep440 = regexp.MustCompile(`(?i)^v?(?:([0-9]+)!)?([0-9]+(?:\.[0-9]+)*)(?:[-_.]?(alpha|beta|preview|pre|rc|a|b|c)[-_.]?([0-9]*))?(?:(?:-([0-9]+)|[-_.]?(post|rev|r)[-_.]?([0-9]*)))?(?:[-_.]?(dev)[-_.]?([0-9]*))?(?:\+([a-z0-9]+(?:[-_.][a-z0-9]+)*))?$`)

// IsPythonVersion reports whether a string is an exact PEP 440 version.
func IsPythonVersion(s string) bool { return pep440.MatchString(s) }

func decimal(s string) string {
	s = strings.TrimLeft(s, "0")
	if s == "" {
		return "0"
	}
	return s
}

func compareDecimal(a, b string) int {
	a, b = decimal(a), decimal(b)
	if n := cmp.Compare(len(a), len(b)); n != 0 {
		return n
	}
	return cmp.Compare(a, b)
}

func pythonPre(p []string) int {
	switch strings.ToLower(p[3]) {
	case "a", "alpha":
		return 1
	case "b", "beta":
		return 2
	case "c", "rc", "pre", "preview":
		return 3
	}
	if p[5] == "" && p[6] == "" && p[8] != "" {
		return 0
	}
	return 4
}

func pythonPost(p []string) string {
	if p[5] != "" {
		return p[5]
	}
	if p[6] != "" {
		return decimal(p[7])
	}
	return ""
}

func compareOptionalDecimal(a, b string, missing int) int {
	if a == "" || b == "" {
		if a == b {
			return 0
		}
		if a == "" {
			return -missing
		}
		return missing
	}
	return compareDecimal(a, b)
}

func comparePythonRelease(a, b string) int {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(x), len(y)) {
		var v, w string
		if i < len(x) {
			v = x[i]
		}
		if i < len(y) {
			w = y[i]
		}
		if n := compareDecimal(v, w); n != 0 {
			return n
		}
	}
	return 0
}

// ComparePythonVersions compares two PEP 440 versions and reports whether both were orderable.
func ComparePythonVersions(a, b string) (int, bool) {
	x, y := pep440.FindStringSubmatch(a), pep440.FindStringSubmatch(b)
	if x == nil || y == nil {
		return 0, false
	}
	dx, dy := "", ""
	if x[8] != "" {
		dx = decimal(x[9])
	}
	if y[8] != "" {
		dy = decimal(y[9])
	}
	for _, n := range []int{
		compareDecimal(x[1], y[1]), comparePythonRelease(x[2], y[2]),
		cmp.Compare(pythonPre(x), pythonPre(y)), compareDecimal(x[4], y[4]),
		compareOptionalDecimal(pythonPost(x), pythonPost(y), 1),
		compareOptionalDecimal(dx, dy, -1),
	} {
		if n != 0 {
			return n, true
		}
	}
	split := func(s string) []string {
		return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return strings.ContainsRune("-_.", r) })
	}
	return slices.CompareFunc(split(x[10]), split(y[10]), func(a, b string) int {
		if numeric(a) && numeric(b) {
			return compareDecimal(a, b)
		}
		if numeric(a) != numeric(b) {
			if numeric(a) {
				return 1
			}
			return -1
		}
		return cmp.Compare(a, b)
	}), true
}

func pythonVersionChange(from, to string) string {
	a, b := pep440.FindStringSubmatch(from), pep440.FindStringSubmatch(to)
	if a == nil || b == nil || compareDecimal(a[1], b[1]) != 0 ||
		a[3] != "" || b[3] != "" || pythonPost(a) != "" || pythonPost(b) != "" ||
		a[8] != "" || b[8] != "" || a[10] != "" || b[10] != "" {
		return "unknown"
	}
	labels := []string{"major", "minor", "patch"}
	x, y := strings.Split(a[2]+".0.0", "."), strings.Split(b[2]+".0.0", ".")
	for i, label := range labels {
		if compareDecimal(x[i], y[i]) != 0 {
			return label
		}
	}
	return "unknown"
}

// PythonVersionKey is one spelling for all equal versions, such as 2.8 and 2.8.0.
func PythonVersionKey(s string) string {
	p := pep440.FindStringSubmatch(s)
	if p == nil {
		return s
	}
	release := strings.Split(p[2], ".")
	for i := range release {
		release[i] = decimal(release[i])
	}
	for len(release) > 1 && release[len(release)-1] == "0" {
		release = release[:len(release)-1]
	}
	key := decimal(p[1]) + "!" + strings.Join(release, ".")
	if p[3] != "" {
		key += []string{"", "a", "b", "rc"}[pythonPre(p)] + decimal(p[4])
	}
	if post := pythonPost(p); post != "" {
		key += ".post" + decimal(post)
	}
	if p[8] != "" {
		key += ".dev" + decimal(p[9])
	}
	if p[10] != "" {
		local := pythonNameSeparators.Split(strings.ToLower(p[10]), -1)
		for i, part := range local {
			if numeric(part) {
				local[i] = decimal(part)
			}
		}
		key += "+" + strings.Join(local, ".")
	}
	return key
}

// StablePythonVersion accepts public PEP 440 releases without pre/dev or local labels.
func StablePythonVersion(version string) bool {
	p := pep440.FindStringSubmatch(version)
	return p != nil && p[3] == "" && p[8] == "" && p[10] == ""
}

// PythonChangeSize describes the distance between ordinary Python releases.
func PythonChangeSize(from, to string) string { return pythonVersionChange(from, to) }

// MatchPythonSpecifier evaluates comma-separated PEP 440 specifiers. The
// double-pipe form represents a union of independently captured OSV intervals.
func MatchPythonSpecifier(version, specifier string) (bool, bool) {
	if !IsPythonVersion(version) {
		return false, false
	}
	for _, union := range strings.Split(specifier, "||") {
		matched := true
		for _, part := range strings.Split(strings.TrimSpace(union), ",") {
			result, known := matchPythonSpecifier(version, strings.TrimSpace(part))
			if !known {
				return false, false
			}
			matched = matched && result
		}
		if matched {
			return true, true
		}
	}
	return false, true
}

func matchPythonSpecifier(version, spec string) (bool, bool) {
	if spec == "*" {
		return true, true
	}
	operator := ""
	for _, prefix := range []string{"===", "==", "!=", "~=", "<=", ">=", "<", ">"} {
		if strings.HasPrefix(spec, prefix) {
			operator = prefix
			break
		}
	}
	value := strings.TrimSpace(strings.TrimPrefix(spec, operator))
	if operator == "===" {
		return strings.EqualFold(version, value), value != ""
	}
	if strings.HasSuffix(value, ".*") {
		p := pep440.FindStringSubmatch(strings.TrimSuffix(value, ".*"))
		v := pep440.FindStringSubmatch(version)
		if p == nil || !StablePythonVersion(p[0]) || pythonPost(p) != "" || operator != "==" && operator != "!=" {
			return false, false
		}
		want, actual := strings.Split(p[2], "."), strings.Split(v[2]+strings.Repeat(".0", len(p[2])), ".")
		equal := compareDecimal(p[1], v[1]) == 0
		for i, segment := range want {
			equal = equal && compareDecimal(segment, actual[i]) == 0
		}
		return equal == (operator == "=="), true
	}
	publicVersion := version
	if !strings.Contains(value, "+") {
		publicVersion, _, _ = strings.Cut(version, "+")
	}
	comparison, known := ComparePythonVersions(publicVersion, value)
	if !known {
		return false, false
	}
	switch operator {
	case "==", "":
		return comparison == 0, true
	case "!=":
		return comparison != 0, true
	case "<=":
		return comparison <= 0, true
	case ">=":
		return comparison >= 0, true
	case "<":
		v, p := pep440.FindStringSubmatch(publicVersion), pep440.FindStringSubmatch(value)
		if p[3] == "" && p[8] == "" && (v[3] != "" || v[8] != "") && compareDecimal(p[1], v[1]) == 0 &&
			comparePythonRelease(p[2], v[2]) == 0 {
			return false, true
		}
		return comparison < 0, true
	case ">":
		v, p := pep440.FindStringSubmatch(publicVersion), pep440.FindStringSubmatch(value)
		if pythonPost(p) == "" && pythonPost(v) != "" && compareDecimal(p[1], v[1]) == 0 &&
			comparePythonRelease(p[2], v[2]) == 0 && pythonPre(p) == pythonPre(v) && compareDecimal(p[4], v[4]) == 0 {
			return false, true
		}
		return comparison > 0, true
	case "~=":
		p := pep440.FindStringSubmatch(value)
		release := strings.Split(p[2], ".")
		if len(release) < 2 || p[10] != "" {
			return false, false
		}
		prefix := strings.Join(release[:len(release)-1], ".")
		if p[1] != "" {
			prefix = p[1] + "!" + prefix
		}
		compatible, _ := matchPythonSpecifier(version, "=="+prefix+".*")
		return comparison >= 0 && compatible, true
	default:
		return false, false
	}
}

// LineMatch is how much of a release line a requirement admits.
type LineMatch int

const (
	// LineUnknown means the line or the requirement cannot be evaluated.
	LineUnknown LineMatch = iota
	// LineNone means no final release of the line satisfies the requirement.
	LineNone
	// LineSome means some, but not every, final release of the line satisfies it.
	LineSome
	// LineAll means every final release of the line satisfies it.
	LineAll
)

func (m LineMatch) String() string {
	return [...]string{"unknown", "none", "some", "all"}[m]
}

// PythonSpecifierOnLine reports how much of a release line ("3.12") a requirement admits, over
// the line's final releases from X.Y.0 up to X.(Y+1).0, and the admitted sub-range for LineAll
// and LineSome (">=3.12.4,<3.13"). It accepts a single specifier, a comma set and the
// double-pipe union. A clause changes its answer only at a patch it names or the next one, so
// the line is evaluated at those patches and is constant between them; no patch is invented.
func PythonSpecifierOnLine(specifier, line string) (LineMatch, string) {
	return PythonSpecifiersOnLine(line, specifier)
}

// PythonSpecifiersOnLine intersects independent requirements and keeps each requirement's union
// arms intact. The match and admitted range describe the same final patches.
func PythonSpecifiersOnLine(line string, specifiers ...string) (LineMatch, string) {
	major, minor, ok := strings.Cut(line, ".")
	if !ok || !isDigits(major) || !isDigits(minor) {
		return LineUnknown, ""
	}
	var sets [][]string
	breaks := []int{0}
	for _, spec := range specifiers {
		if strings.TrimSpace(spec) == "" {
			continue
		}
		members := strings.Split(spec, "||")
		sets = append(sets, members)
		for _, member := range members {
			for part := range strings.SplitSeq(member, ",") {
				value := strings.TrimLeft(strings.TrimSpace(part), "=!~<>")
				p := pep440.FindStringSubmatch(strings.TrimSuffix(strings.TrimSpace(value), ".*"))
				if p == nil || p[1] != "" && compareDecimal(p[1], "0") != 0 {
					continue
				}
				release := strings.Split(p[2], ".")
				if len(release) < 2 || compareDecimal(release[0], major) != 0 || compareDecimal(release[1], minor) != 0 {
					continue
				}
				n := 0
				if len(release) > 2 {
					var err error
					if n, err = strconv.Atoi(release[2]); err != nil || n > 1<<30 {
						return LineUnknown, ""
					}
				}
				breaks = append(breaks, n, n+1)
			}
		}
	}
	slices.Sort(breaks)
	breaks = slices.Compact(breaks)
	admitted := make([]bool, len(breaks))
	for i, patch := range breaks {
		version := major + "." + minor + "." + strconv.Itoa(patch)
		admitted[i] = true
		for _, members := range sets {
			matches := false
			for _, member := range members {
				match, known := MatchPythonSpecifier(version, member)
				if !known {
					return LineUnknown, ""
				}
				matches = matches || match
			}
			admitted[i] = admitted[i] && matches
		}
	}
	switch {
	case !slices.Contains(admitted, true):
		return LineNone, ""
	case !slices.Contains(admitted, false):
		return LineAll, lineRange(major, minor, breaks, admitted)
	}
	return LineSome, lineRange(major, minor, breaks, admitted)
}

// lineRange writes the admitted patches of a line as a specifier: one interval, an interval
// with single excluded patches, or a union of intervals. The open end is the next line.
func lineRange(major, minor string, breaks []int, admitted []bool) string {
	type interval struct{ lo, hi int } // hi < 0: up to the next line
	var spans []interval
	for i, ok := range admitted {
		if !ok {
			continue
		}
		hi := -1
		if i+1 < len(breaks) {
			hi = breaks[i+1]
		}
		if n := len(spans); n > 0 && spans[n-1].hi == breaks[i] {
			spans[n-1].hi = hi
			continue
		}
		spans = append(spans, interval{breaks[i], hi})
	}
	patch := func(n int) string { return major + "." + minor + "." + strconv.Itoa(n) }
	next, _ := strconv.Atoi(minor)
	write := func(s interval) string {
		if s.hi == s.lo+1 {
			return "==" + patch(s.lo)
		}
		lower := ">=" + major + "." + minor
		if s.lo > 0 {
			lower = ">=" + patch(s.lo)
		}
		if s.hi < 0 {
			return lower + ",<" + major + "." + strconv.Itoa(next+1)
		}
		return lower + ",<" + patch(s.hi)
	}
	single := true
	for i := 1; i < len(spans); i++ {
		single = single && spans[i].lo == spans[i-1].hi+1
	}
	if len(spans) > 1 && single {
		text := write(interval{spans[0].lo, spans[len(spans)-1].hi})
		for i := 1; i < len(spans); i++ {
			text += ",!=" + patch(spans[i-1].hi)
		}
		return text
	}
	parts := make([]string, len(spans))
	for i, s := range spans {
		parts[i] = write(s)
	}
	return strings.Join(parts, " || ")
}

func isDigits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}
