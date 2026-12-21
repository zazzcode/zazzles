package model

import (
	"slices"
	"strings"
	"testing"
)

func TestNodeEcosystems(t *testing.T) {
	for _, test := range []struct {
		ecosystem     string
		node, keyed   bool
		lock, osv, pu string
	}{
		{"npm", true, false, "package-lock.json", "npm", "npm"},
		{"pnpm", true, true, "pnpm-lock.yaml", "npm", "npm"},
		{"yarn", true, true, "yarn.lock", "npm", "npm"},
		{"python", false, false, "", "PyPI", "pypi"},
		{"php", false, false, "", "Packagist", "composer"},
		{"bun", false, false, "", "", ""},
		{"", false, false, "", "", ""},
	} {
		if got := NodeEcosystem(test.ecosystem); got != test.node {
			t.Errorf("NodeEcosystem(%q) = %v", test.ecosystem, got)
		}
		if got := KeyedLayout(test.ecosystem); got != test.keyed {
			t.Errorf("KeyedLayout(%q) = %v", test.ecosystem, got)
		}
		if got := NodeLockName(test.ecosystem); got != test.lock {
			t.Errorf("NodeLockName(%q) = %q", test.ecosystem, got)
		}
		if got := OSVEcosystem(test.ecosystem); got != test.osv {
			t.Errorf("OSVEcosystem(%q) = %q", test.ecosystem, got)
		}
		if got := PackageURLType(test.ecosystem); got != test.pu {
			t.Errorf("PackageURLType(%q) = %q", test.ecosystem, got)
		}
	}
}

// NodeFix takes the highest patched minimum and checks it against every affected range: a
// patched range is only a lower bound, so a target inside another interval of an advisory
// does not fix that advisory.
func TestNodeFix(t *testing.T) {
	// below holds the ranges "<X" and ">=A <B" closely enough for the cases here.
	match := func(version, rng string) (bool, bool) {
		for part := range strings.SplitSeq(rng, "||") {
			fields := strings.Fields(part)
			ok := len(fields) > 0
			for _, f := range fields {
				switch {
				case strings.HasPrefix(f, ">="):
					ok = ok && CompareVersions(version, f[2:]) >= 0
				case strings.HasPrefix(f, "<"):
					ok = ok && CompareVersions(version, f[1:]) < 0
				default:
					return false, false
				}
			}
			if ok {
				return true, true
			}
		}
		return false, true
	}
	advisory := func(id, affected, patched string) Advisory {
		return Advisory{IDs: []string{id}, Affected: affected, Patched: patched}
	}
	for _, tc := range []struct {
		name       string
		advisories []Advisory
		target     string
		unresolved []string
	}{
		{"one fix", []Advisory{advisory("A", "<1.2.0", ">=1.2.0")}, "1.2.0", []string{}},
		{"highest minimum", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"), advisory("B", "<1.3.0", ">=1.3.0")}, "1.3.0", []string{}},
		{"no patched version", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"), advisory("B", ">=1.0.0", "")}, "1.2.0", []string{"B"}},
		{"target in a later interval", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"),
			advisory("B", ">=1.0.0 <1.1.0 || >=1.2.0 <1.2.5", ">=1.1.0")}, "1.2.0", []string{"B"}},
		{"range not understood", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"), advisory("B", "~1.2", ">=1.1.0")}, "1.2.0", []string{}},
		{"nothing patched", []Advisory{advisory("A", "<9.0.0", "")}, "", []string{"A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fix := NodeFix(Library{Name: "left", Version: "1.0.5", Advisories: tc.advisories}, match)
			if fix.Target != tc.target || fix.Available != (tc.target != "") || !slices.Equal(fix.Unresolved, tc.unresolved) {
				t.Fatalf("fix %+v, want target %q unresolved %v", fix, tc.target, tc.unresolved)
			}
		})
	}
}
