package run

import (
	"path/filepath"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// localPackages lists the directories, relative to the owner, of the local packages whose
// dependencies the owner's lockfile records: the package manager installs them from that
// lockfile, so the directory is part of the owner's project, as a workspace member is.
//
//   - Yarn: a followed file: or portal: entry (Audit 23 D-3, D-6), at the path the lockfile
//     records from its own directory. Yarn 1 rewrites every manifest's relative path that way
//     before it writes the key; Berry's path is joined to the declarer's directory. A link:
//     package's dependencies are not installed.
//   - npm: a v2 or v3 lockfile's linked directory with a package entry of its own.
//
// pnpm's importers are its members already. An owner that is not audited, or a lockfile that
// cannot be read, lists none, so the directory stays a project of its own.
func localPackages(root string, p model.Project) []string {
	if p.Status != "" || p.Lockfile == nil {
		return nil
	}
	data, err := ReadRegular(filepath.Join(root, filepath.FromSlash(p.Lockfile.Path)))
	if err != nil {
		return nil
	}
	switch p.Ecosystem {
	case "npm":
		return npm.LocalDirectories(data)
	case model.EcosystemYarn:
		// yarnMembers has parsed this lockfile already; it is parsed again here so that
		// workspaceMembers returns the same thing for every manager.
		lock, err := yarnlock.Read(data)
		if err != nil {
			return nil
		}
		return yarnLocalPackages(lock)
	}
	return nil
}

func yarnLocalPackages(lock yarnlock.Lock) []string {
	var found []string
	for _, e := range lock.Entries {
		if e.Kind == yarnlock.Local && (e.Protocol == "file" || e.Protocol == "portal") {
			found = append(found, e.Path)
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}
