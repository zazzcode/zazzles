// Package mavenlayout says which committed pom.xml files can start a Maven project. Dependency Audit's
// discovery and the remediation Agent both ask it, so they agree on a repository's projects. It imports
// only the standard library, never either tool.
package mavenlayout

import (
	"path"
	"slices"
	"strings"
)

// BelowTarget reports whether a file is below the directory where Maven writes. A pom.xml there is
// a copy that a build wrote, and starts a project only when another file lists it as a module.
func BelowTarget(file string) bool {
	return slices.Contains(strings.Split(path.Dir(file), "/"), "target")
}
