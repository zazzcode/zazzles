package model

import (
	"cmp"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// LockedPackage carries the local dependency evidence used by package freshness.
type LockedPackage struct {
	Name      string
	Version   string
	Scope     string
	Public    bool
	Direct    bool
	Ranges    []string
	Published string
}

// LockedEntry is one entry of a lockfile as written, before a reader selects from it. An entry that
// is no package release of a registry has no name.
type LockedEntry struct {
	Name, Version string
	// Own is the project itself or a workspace member.
	Own bool
	// Elsewhere is a Python entry from a repository, a URL or a path; Grouped one whose lockfile
	// says which dependency groups need it.
	Elsewhere, Grouped bool
}

var npmName = regexp.MustCompile(`^(?:@[a-z0-9][a-z0-9._-]*/)?[a-z0-9][a-z0-9._-]*$`)

// IsNPMPackageName validates a simple npm registry name before it can become a URL.
func IsNPMPackageName(name string) bool { return len(name) <= 214 && npmName.MatchString(name) }

// IsPublicNPMTarball checks the canonical public npm tarball origin and package path.
func IsPublicNPMTarball(name, version, resolved string) bool {
	if !IsNPMPackageName(name) || resolved == "" {
		return false
	}
	u, err := url.Parse(resolved)
	return err == nil && u.Scheme == "https" && u.Host == "registry.npmjs.org" &&
		u.User == nil && u.RawQuery == "" && u.Fragment == "" &&
		u.Path == "/"+name+"/-/"+name[strings.LastIndex(name, "/")+1:]+"-"+version+".tgz"
}

// SortInventory produces the same order regardless of lockfile mapping order.
func SortInventory(rows []LockedPackage) {
	for i := range rows {
		r := &rows[i]
		slices.Sort(r.Ranges)
		r.Ranges = slices.Compact(r.Ranges)
	}
	slices.SortFunc(rows, func(a, b LockedPackage) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), CompareVersions(a.Version, b.Version))
	})
}
