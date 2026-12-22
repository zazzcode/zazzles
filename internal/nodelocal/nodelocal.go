// Package nodelocal names the local packages a Node lockfile installs. Their directory is part of
// the lockfile owner's project, as a workspace member is: the package manager installs their
// dependencies from that lockfile. Dependency Audit's discovery and the Remediation Agent's
// inventory both claim them with this rule, so they agree on a repository's projects (Audit 23
// amendment of 2026-12-21).
package nodelocal

import (
	"encoding/json"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// Directories lists the directories, relative to the lockfile's directory, of the local packages
// whose dependencies the lockfile of this manager ("npm" or "yarn") records:
//
//   - Yarn: a followed file: or portal: entry (Audit 23 D-3, D-6), at the path the lockfile
//     records from its own directory. Yarn 1 rewrites every manifest's relative path that way
//     before it writes the key; Berry's path is joined to the declarer's directory. A link:
//     package's dependencies are not installed.
//   - npm: a v2 or v3 lockfile's linked directory with a package entry of its own.
//
// pnpm's importers are its members already, so pnpm, another manager and an unreadable lockfile
// list none. The caller claims a listed directory only when it is no workspace member and keeps
// no Node lockfile of its own.
func Directories(manager string, lock []byte) []string {
	switch manager {
	case "npm":
		return NPM(lock)
	case "yarn":
		parsed, err := yarnlock.Read(lock)
		if err != nil {
			return nil
		}
		return Yarn(parsed)
	}
	return nil
}

// Yarn lists the directories of a parsed yarn.lock's followed file: and portal: entries.
func Yarn(lock yarnlock.Lock) []string {
	var found []string
	for _, e := range lock.Entries {
		if e.Kind == yarnlock.Local && (e.Protocol == "file" || e.Protocol == "portal") {
			found = append(found, e.Path)
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// NPM lists the directories that a v2 or v3 package-lock.json links to and records as packages
// of their own, workspace members included: npm installs their dependencies from this lockfile,
// and npm audit reads them from it. A link out of the lockfile's directory or into node_modules,
// and a v1 or unreadable lockfile, list none.
func NPM(data []byte) []string {
	var lock struct {
		Version  int `json:"lockfileVersion"`
		Packages map[string]*struct {
			Link     bool   `json:"link"`
			Resolved string `json:"resolved"`
		} `json:"packages"`
	}
	if json.Unmarshal(data, &lock) != nil || lock.Version < 2 || lock.Version > 3 || lock.Packages[""] == nil {
		return nil
	}
	var dirs []string
	for _, entry := range lock.Packages {
		if entry == nil || !entry.Link || !inside(entry.Resolved) || installed(entry.Resolved) {
			continue
		}
		if target := lock.Packages[entry.Resolved]; target != nil && !target.Link {
			dirs = append(dirs, entry.Resolved)
		}
	}
	slices.Sort(dirs)
	return slices.Compact(dirs)
}

// inside reports a clean relative location in the lockfile's directory.
func inside(location string) bool {
	return location != "" && location != "." && location != ".." && !path.IsAbs(location) &&
		path.Clean(location) == location && !strings.HasPrefix(location, "../") &&
		!strings.ContainsAny(location, "\\:") && strings.IndexFunc(location, unicode.IsControl) < 0
}

// installed reports a location in a node_modules folder.
func installed(location string) bool {
	return strings.HasPrefix(location, "node_modules/") || strings.Contains(location, "/node_modules/")
}
