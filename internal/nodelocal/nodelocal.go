// Package nodelocal names the local packages a Node lockfile installs. Their directory is part of
// the lockfile owner's project, as a workspace member is: the package manager installs their
// dependencies from that lockfile. Dependency Audit's discovery and the Remediation Agent's
// inventory both claim them with this rule, so they agree on a repository's projects (Audit 23
// amendments of 2026-12-21 and 2026-12-22). It also owns the npm lockfile location rules,
// Inside and Installation, that Audit's npm parser reads its package entries with. It imports
// only the standard library and internal/yarnlock, never either tool.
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
//
// Every listed directory is inside the lockfile's directory, as Inside checks: a path that leaves
// it is not followed (Audit 23 D-3). A local package is therefore a descendant of its owner, so a
// caller that visits directories in sorted order, the root first, meets the owner before the
// local packages it claims, and needs no second pass.
func Directories(manager string, lock []byte) []string {
	switch manager {
	case "npm":
		return npmDirectories(lock)
	case "yarn":
		parsed, err := yarnlock.Read(lock)
		if err != nil {
			return nil
		}
		return yarnDirectories(parsed)
	}
	return nil
}

// yarnDirectories lists the directories of a parsed yarn.lock's followed file: and portal:
// entries. yarnlock keeps every followed path inside the lockfile's directory already; Inside
// states that here, where the claim's visit order depends on it.
func yarnDirectories(lock yarnlock.Lock) []string {
	var found []string
	for _, e := range lock.Entries {
		if e.Kind == yarnlock.Local && (e.Protocol == "file" || e.Protocol == "portal") && Inside(e.Path) {
			found = append(found, e.Path)
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// npmDirectories lists the directories that a v2 or v3 package-lock.json links to and records as
// packages of their own, workspace members included: npm installs their dependencies from this
// lockfile, and npm audit reads them from it. A link out of the lockfile's directory, into
// node_modules or to another link lists none, nor does a v1 lockfile or one whose version,
// packages, link or resolved fields cannot be decoded. Only those fields are decoded, so a
// wrong-typed field elsewhere in an entry does not stop the listing.
func npmDirectories(data []byte) []string {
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
		if entry == nil || !entry.Link || !Inside(entry.Resolved) {
			continue
		}
		if _, _, installed := Installation(entry.Resolved); installed {
			continue
		}
		if target := lock.Packages[entry.Resolved]; target != nil && !target.Link {
			dirs = append(dirs, entry.Resolved)
		}
	}
	slices.Sort(dirs)
	return slices.Compact(dirs)
}

// Inside reports a package-lock.json location that is clean, relative and inside the lockfile's
// directory: not empty, ".", absolute, climbing, uncleaned, or holding a backslash, a colon or a
// control character. Audit's npm parser checks its linked and copied locations with it.
func Inside(location string) bool {
	return location != "" && location != "." && location != ".." && !path.IsAbs(location) &&
		path.Clean(location) == location && !strings.HasPrefix(location, "../") &&
		!strings.ContainsAny(location, "\\:") && strings.IndexFunc(location, unicode.IsControl) < 0
}

// Installation splits a package-lock.json location in a node_modules folder into the location
// that holds the folder ("" for the lockfile's own) and the package name, from the last
// node_modules folder. ok is false for a location in no node_modules folder.
func Installation(location string) (parent, name string, ok bool) {
	const separator = "/node_modules/"
	if index := strings.LastIndex(location, separator); index >= 0 {
		return location[:index], location[index+len(separator):], true
	}
	name, ok = strings.CutPrefix(location, "node_modules/")
	return "", name, ok
}
