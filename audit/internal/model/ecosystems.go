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
