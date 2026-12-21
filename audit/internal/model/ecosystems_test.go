package model

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestNodeEcosystems(t *testing.T) {
	if NodeLockEcosystem("bun.lock") != "" || NodeLockEcosystem("") != "" {
		t.Error("NodeLockEcosystem names a lockfile Audit does not read")
	}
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
		if test.lock != "" && NodeLockEcosystem(test.lock) != test.ecosystem {
			t.Errorf("NodeLockEcosystem(%q) = %q", test.lock, NodeLockEcosystem(test.lock))
		}
		if got := OSVEcosystem(test.ecosystem); got != test.osv {
			t.Errorf("OSVEcosystem(%q) = %q", test.ecosystem, got)
		}
		if got := PackageURLType(test.ecosystem); got != test.pu {
			t.Errorf("PackageURLType(%q) = %q", test.ecosystem, got)
		}
	}
}

// rangeMatch holds the ranges "<X", "<=X" and ">=A <B" closely enough for the NodeFix cases.
func rangeMatch(version, rng string) (bool, bool) {
	for part := range strings.SplitSeq(rng, "||") {
		fields := strings.Fields(part)
		ok := len(fields) > 0
		for _, f := range fields {
			switch {
			case strings.HasPrefix(f, ">="):
				ok = ok && CompareVersions(version, f[2:]) >= 0
			case strings.HasPrefix(f, "<="):
				ok = ok && CompareVersions(version, f[2:]) <= 0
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

// NodeFix, for OSV-Scanner records whose patched range is per locked version: the highest
// patched minimum is raised to the end of any affected interval that still holds it, and an
// advisory stays unresolved only when that interval has no exclusive end.
func TestNodeFix(t *testing.T) {
	advisory := func(id, affected, patched string) Advisory {
		return Advisory{IDs: []string{id}, Affected: affected, Patched: patched, Source: "osv-scanner"}
	}
	for _, tc := range []struct {
		name       string
		version    string
		advisories []Advisory
		target     string
		unresolved []string
	}{
		{"one fix", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0")}, "1.2.0", []string{}},
		{"highest minimum", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"), advisory("B", "<1.3.0", ">=1.3.0")}, "1.3.0", []string{}},
		{"no patched version", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"), advisory("B", ">=1.0.0", "")}, "1.2.0", []string{"B"}},
		{"target raised past a later interval", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"),
			advisory("B", ">=1.0.0 <1.1.0 || >=1.2.0 <1.2.5", ">=1.1.0")}, "1.2.5", []string{}},
		// The review's counter-example: B's minimum lands inside A's second interval.
		{"raised into a resolved target", "0.1.0", []Advisory{advisory("A", "<0.2.1 || >=1.0.0 <1.2.3", ">=0.2.1"),
			advisory("B", "<1.1.0", ">=1.1.0")}, "1.2.3", []string{}},
		{"raise reaches another advisory", "0.1.0", []Advisory{advisory("A", "<0.2.1 || >=1.0.0 <1.2.3", ">=0.2.1"),
			advisory("B", "<1.1.0 || >=1.2.0 <1.4.0", ">=1.1.0")}, "1.4.0", []string{}},
		{"inclusive end", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"),
			advisory("B", ">=1.0.0 <1.1.0 || >=1.2.0 <=1.2.5", ">=1.1.0")}, "1.2.0", []string{"B"}},
		{"open end", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"),
			advisory("B", ">=1.0.0 <1.1.0 || >=1.2.0", ">=1.1.0")}, "1.2.0", []string{"B"}},
		{"range not understood", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"), advisory("B", "~1.2", ">=1.1.0")}, "1.2.0", []string{}},
		{"nothing patched", "1.0.5", []Advisory{advisory("A", "<9.0.0", "")}, "", []string{"A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fix := NodeFix(Library{Name: "left", Version: tc.version, Advisories: tc.advisories}, rangeMatch)
			if fix.Target != tc.target || fix.Available != (tc.target != "") || !slices.Equal(fix.Unresolved, tc.unresolved) {
				t.Fatalf("fix %+v, want target %q unresolved %v", fix, tc.target, tc.unresolved)
			}
		})
	}
}

// pnpmFixFor is pnpm's fixFor before NodeFix replaced it (audit-yarn, slice 1).
func pnpmFixFor(l Library) Fix {
	fix := Fix{Source: "tool", Change: "unknown", Unresolved: []string{}}
	for _, advisory := range l.Advisories {
		candidate := ExactMinimum(advisory.Patched)
		switch {
		case candidate == "":
			fix.Unresolved = append(fix.Unresolved, advisory.IDs[0])
		case CompareVersions(candidate, fix.Target) > 0:
			fix.Target = candidate
		}
	}
	if fix.Target != "" {
		fix.Package = l.Name
		fix.Available = true
		fix.Change = VersionChange(l.Version, fix.Target)
	}
	return fix
}

// Advisories read from pnpm audit (npm's advisory-wide patched range) get exactly the fix the
// old pnpm function gave, whatever their affected range says and whatever the matcher answers.
func TestNodeFixPNPMUnchanged(t *testing.T) {
	advisory := func(id, affected, patched string) Advisory {
		return Advisory{IDs: []string{id}, Affected: affected, Patched: patched, Source: "pnpm"}
	}
	always := func(string, string) (bool, bool) { return true, true }
	for _, tc := range []struct {
		name       string
		version    string
		advisories []Advisory
	}{
		{"one fix", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0")}},
		{"inclusive end equals patched", "1.0.0", []Advisory{advisory("A", "<=1.2.0", ">=1.2.0")}},
		{"later interval", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"),
			advisory("B", ">=1.0.0 <1.1.0 || >=1.2.0 <1.2.5", ">=1.1.0")}},
		{"counter-example", "0.1.0", []Advisory{advisory("A", "<0.2.1 || >=1.0.0 <1.2.3", ">=0.2.1"),
			advisory("B", "<1.1.0", ">=1.1.0")}},
		{"no patched version", "1.0.5", []Advisory{advisory("A", "<1.2.0", ">=1.2.0"), advisory("B", ">=1.0.0", "<0.0.0")}},
		{"nothing patched", "1.0.5", []Advisory{advisory("A", "<9.0.0", "")}},
		{"range patched", "1.0.5", []Advisory{advisory("A", "<1.2.0", "^1.2.0 || >=2.0.0")}},
		{"major change", "1.0.5", []Advisory{advisory("A", "<2.0.0", ">=2.0.0")}},
		{"no advisory", "1.0.5", nil},
	} {
		l := Library{Name: "left", Version: tc.version, Advisories: tc.advisories}
		want := pnpmFixFor(l)
		for name, match := range map[string]RangeMatcher{"ranges": rangeMatch, "always": always} {
			if got := NodeFix(l, match); fmt.Sprintf("%+v", got) != fmt.Sprintf("%+v", want) {
				t.Errorf("%s/%s: NodeFix %+v, old pnpm fix %+v", tc.name, name, got, want)
			}
		}
	}
}
