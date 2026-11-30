package model

import (
	"cmp"
	"regexp"
	"slices"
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

func pythonVersionKey(s string) string {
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
