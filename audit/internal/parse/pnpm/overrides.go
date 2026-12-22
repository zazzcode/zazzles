package pnpm

import (
	"regexp"
	"strings"
)

// overrideDelimiter is the > between the parent and the package of an override key, as pnpm
// finds it (@pnpm/parse-overrides): the first one that does not follow a space, | or @. A >
// after one of those starts a comparator of a range.
var overrideDelimiter = regexp.MustCompile(`[^ |@]>`)

// SplitOverride splits an override key into its parent, "" when it has none, and the package it
// forces. Each may have an @range. It splits once, as pnpm does.
func SplitOverride(key string) (parent, target string) {
	at := overrideDelimiter.FindStringIndex(key)
	if at == nil {
		return "", key
	}
	return key[:at[1]-1], key[at[1]:]
}

// OverrideRange splits one side of an override key at its @range: ranged is false for a plain
// name, whose scope's @ is not a range.
func OverrideRange(pkg string) (name, rng string, ranged bool) {
	if len(pkg) > 1 {
		if at := strings.IndexByte(pkg[1:], '@'); at >= 0 {
			return pkg[:at+1], pkg[at+2:], true
		}
	}
	return pkg, "", false
}

// OverriddenName is the package an override key forces, without its range: the last name of a
// parent>name chain, although pnpm itself reads one parent only.
func OverriddenName(key string) string {
	for parent, target := SplitOverride(key); parent != ""; parent, target = SplitOverride(key) {
		key = target
	}
	name, _, _ := OverrideRange(key)
	return name
}
