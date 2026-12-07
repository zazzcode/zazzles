package model

import (
	"cmp"
	"regexp"
	"strconv"
	"strings"
)

var versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)*))?(?:\+[a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)*)?$`)

type semver struct {
	numbers [3]uint64
	pre     string
}

func parseVersion(s string) (semver, bool) {
	var v semver
	parts := versionPattern.FindStringSubmatch(strings.TrimPrefix(s, "v"))
	if parts == nil {
		return v, false
	}
	for i := range v.numbers {
		value, err := strconv.ParseUint(parts[i+1], 10, 64)
		if err != nil {
			return v, false
		}
		v.numbers[i] = value
	}
	v.pre = parts[4]
	for field := range strings.SplitSeq(v.pre, ".") {
		if numeric(field) && len(field) > 1 && field[0] == '0' {
			return v, false
		}
	}
	return v, true
}

func numeric(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return s != ""
}

func compareVersion(a, b semver) int {
	for i := range a.numbers {
		if c := cmp.Compare(a.numbers[i], b.numbers[i]); c != 0 {
			return c
		}
	}
	if a.pre == b.pre {
		return 0
	}
	if a.pre == "" {
		return 1
	}
	if b.pre == "" {
		return -1
	}
	aParts, bParts := strings.Split(a.pre, "."), strings.Split(b.pre, ".")
	for i := range min(len(aParts), len(bParts)) {
		x, y := aParts[i], bParts[i]
		switch {
		case numeric(x) && numeric(y):
			if c := cmp.Compare(len(x), len(y)); c != 0 {
				return c
			}
		case numeric(x):
			return -1
		case numeric(y):
			return 1
		}
		if c := cmp.Compare(x, y); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(aParts), len(bParts))
}

// IsVersion reports whether a tool field contains an exact semantic version.
func IsVersion(s string) bool {
	_, ok := parseVersion(s)
	return ok
}

// IsStableVersion reports whether a semantic version has no pre-release label.
func IsStableVersion(s string) bool {
	version, ok := parseVersion(s)
	return ok && version.pre == ""
}

// CompareVersions compares two exact semantic versions and orders unparseable values lexically first.
func CompareVersions(a, b string) int {
	x, xOK := parseVersion(a)
	y, yOK := parseVersion(b)
	switch {
	case xOK && yOK:
		if c := compareVersion(x, y); c != 0 {
			return c
		}
	case xOK:
		return 1
	case yOK:
		return -1
	}
	return cmp.Compare(a, b)
}

// VersionChange classifies an exact upgrade, including breaking pre-1.0 minor steps.
func VersionChange(installed, target string) string {
	from, fromOK := parseVersion(installed)
	to, toOK := parseVersion(target)
	if !fromOK || !toOK || to.pre != "" || compareVersion(from, to) >= 0 {
		return "unknown"
	}
	switch {
	case from.numbers[0] != to.numbers[0], from.numbers[0] == 0 && from.numbers[1] != to.numbers[1]:
		return "major"
	case from.numbers[1] != to.numbers[1]:
		return "minor"
	default:
		return "patch"
	}
}

// ExactMinimum extracts the single version from a patched range of the form >=X.
func ExactMinimum(r string) string {
	if !strings.HasPrefix(r, ">=") {
		return ""
	}
	version := strings.TrimSpace(r[2:])
	if _, ok := parseVersion(version); !ok {
		return ""
	}
	return version
}
