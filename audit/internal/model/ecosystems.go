package model

import "strings"

// Node package managers. These helpers are the only place that lists them: a check that means
// "a Node project" or "a location is a name and version" asks a helper, not a manager's name.
// A check that means one manager's own command or lockfile detail keeps its name.
const (
	EcosystemNPM  = "npm"
	EcosystemPNPM = "pnpm"
	EcosystemYarn = "yarn"
)

// NodeEcosystem reports whether a project's ecosystem is a Node package manager.
func NodeEcosystem(ecosystem string) bool {
	switch ecosystem {
	case EcosystemNPM, EcosystemPNPM, EcosystemYarn:
		return true
	}
	return false
}

// KeyedLayout reports whether a Node manager's lockfile keys each copy by name and version, so
// a location is a name and version rather than a node_modules folder.
func KeyedLayout(ecosystem string) bool {
	return ecosystem == EcosystemPNPM || ecosystem == EcosystemYarn
}

// NodeLockName returns the lockfile name of a Node manager, or "" for another ecosystem.
func NodeLockName(ecosystem string) string {
	switch ecosystem {
	case EcosystemNPM:
		return "package-lock.json"
	case EcosystemPNPM:
		return "pnpm-lock.yaml"
	case EcosystemYarn:
		return "yarn.lock"
	}
	return ""
}

// NodeLockEcosystem returns the Node manager whose lockfile has this file name, or "" for none.
func NodeLockEcosystem(name string) string {
	for _, ecosystem := range []string{EcosystemNPM, EcosystemPNPM, EcosystemYarn} {
		if NodeLockName(ecosystem) == name {
			return ecosystem
		}
	}
	return ""
}

// ComposerEcosystem reports whether a project is audited by Composer. A project's ecosystem is
// "php"; "composer" is the ecosystem of lockfile graph nodes and registry lookups, never a project's.
func ComposerEcosystem(ecosystem string) bool { return ecosystem == "php" }

// OSVEcosystem returns the OSV ecosystem name of a project's packages, or "" when unknown.
func OSVEcosystem(ecosystem string) string {
	switch {
	case NodeEcosystem(ecosystem):
		return "npm"
	case ecosystem == "python":
		return "PyPI"
	case ecosystem == "php":
		return "Packagist"
	}
	return ""
}

// PackageURLType returns the package URL type of a project's packages, or "" when unknown.
func PackageURLType(ecosystem string) string {
	switch {
	case NodeEcosystem(ecosystem):
		return "npm"
	case ecosystem == "python":
		return "pypi"
	case ecosystem == "php":
		return "composer"
	}
	return ""
}

// RangeMatcher reports whether a version satisfies an npm range, and whether the range was
// understood (parse/npm.MatchRange).
type RangeMatcher func(version, rng string) (matched, understood bool)

// PerVersionPatched reports whether an advisory's patched range is the lower bound for its
// locked version rather than advisory-wide: OSV-Scanner's records are (D-6), npm and pnpm
// audit's are not.
func PerVersionPatched(a Advisory) bool { return a.Source == "osv-scanner" }

// NodeFix chooses a Node library's fix from its advisories, for npm advisories read by pnpm or
// OSV-Scanner. Each advisory's patched range gives its lowest fixed version; the target is the
// highest of them, and an advisory without a patched version is unresolved.
//
// An advisory-wide patched range (pnpm) is used as it stands. A per-version one (OSV-Scanner)
// is only a lower bound, so the target is checked against those advisories' affected ranges:
// while one holds the target, the target is raised to the exclusive end of the interval that
// holds it. An advisory whose interval holding the target has no exclusive end ("<=X", open, or
// not understood as an interval) is unresolved.
func NodeFix(l Library, match RangeMatcher) Fix {
	fix := Fix{Source: "tool", Change: "unknown", Unresolved: []string{}}
	intervals := 0
	for _, advisory := range l.Advisories {
		candidate := ExactMinimum(advisory.Patched)
		switch {
		case candidate == "":
			fix.Unresolved = append(fix.Unresolved, advisory.IDs[0])
		case CompareVersions(candidate, fix.Target) > 0:
			fix.Target = candidate
		}
		intervals += strings.Count(advisory.Affected, "||") + 1
	}
	if fix.Target == "" {
		return fix
	}
	// Each raise passes the end of one interval, so there are at most as many as intervals.
	for range intervals {
		raised := false
		for _, advisory := range l.Advisories {
			if !checkedAgainstAffected(advisory) {
				continue
			}
			if end := intervalEnd(fix.Target, advisory.Affected, match); end != "" && CompareVersions(end, fix.Target) > 0 {
				fix.Target, raised = end, true
			}
		}
		if !raised {
			break
		}
	}
	for _, advisory := range l.Advisories {
		if !checkedAgainstAffected(advisory) {
			continue
		}
		if affected, understood := match(fix.Target, advisory.Affected); affected && understood {
			fix.Unresolved = append(fix.Unresolved, advisory.IDs[0])
		}
	}
	fix.Package = l.Name
	fix.Available = true
	fix.Change = VersionChange(l.Version, fix.Target)
	return fix
}

func checkedAgainstAffected(a Advisory) bool {
	return PerVersionPatched(a) && ExactMinimum(a.Patched) != "" && a.Affected != ""
}

// intervalEnd returns the exclusive end X of a "<X" bound in the interval of affected that holds
// version, the highest when several do, or "" when none holds it or one that does has no such end.
func intervalEnd(version, affected string, match RangeMatcher) string {
	end := ""
	for part := range strings.SplitSeq(affected, "||") {
		if holds, understood := match(version, part); !holds || !understood {
			continue
		}
		bound := ""
		for _, field := range strings.Fields(part) {
			if rest, ok := strings.CutPrefix(field, "<"); ok && !strings.HasPrefix(rest, "=") && IsVersion(rest) {
				bound = rest
			}
		}
		if bound == "" {
			return ""
		}
		if end == "" || CompareVersions(bound, end) > 0 {
			end = bound
		}
	}
	return end
}
