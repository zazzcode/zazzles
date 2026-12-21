package model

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

// NodeFix chooses a Node library's fix from its advisories, for npm advisories read by pnpm or
// OSV-Scanner. Each advisory's patched range gives its lowest fixed version; the target is the
// highest of them. A patched range is only a lower bound, so the target is checked against
// every advisory's affected range: an advisory whose affected range holds the target is not
// fixed by it and is listed as unresolved, as is one without a patched version.
func NodeFix(l Library, match RangeMatcher) Fix {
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
	if fix.Target == "" {
		return fix
	}
	for _, advisory := range l.Advisories {
		if ExactMinimum(advisory.Patched) == "" || advisory.Affected == "" {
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
