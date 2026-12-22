package run

import (
	"encoding/json"
	"path"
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
//   - Yarn: a followed file: or portal: entry (Audit 23 D-3, D-6). Berry joins its path to the
//     declarer's directory; Yarn 1 records no declarer, so the path is joined to each directory
//     of the project whose manifest declares the entry's exact descriptor: the root, a member or
//     a local package found so far. A link: package's dependencies are not installed.
//   - npm: a v2 or v3 lockfile's linked directory with a package entry of its own.
//
// pnpm's importers are its members already. Anything else, or a lockfile that cannot be read,
// lists none, so the directory stays a project of its own.
func localPackages(root string, d *directory, p model.Project, members []string, dirs map[string]*directory) []string {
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
		lock, err := yarnlock.Read(data)
		if err != nil {
			return nil
		}
		return yarnLocalPackages(lock, d.relative, members, dirs)
	}
	return nil
}

func yarnLocalPackages(lock yarnlock.Lock, owner string, members []string, dirs map[string]*directory) []string {
	installed := func(e yarnlock.Entry) bool {
		return e.Kind == yarnlock.Local && (e.Protocol == "file" || e.Protocol == "portal")
	}
	var found []string
	if lock.Format == yarnlock.Berry {
		for _, e := range lock.Entries {
			if installed(e) {
				found = append(found, e.Path)
			}
		}
		slices.Sort(found)
		return slices.Compact(found)
	}
	byDescriptor := map[string]yarnlock.Entry{}
	for _, e := range lock.Entries {
		if installed(e) {
			for _, descriptor := range e.Descriptors {
				byDescriptor[descriptor] = e
			}
		}
	}
	// A member installs its development dependencies; a local package does not (Audit 23 D-6).
	declarers := slices.Clone(members)
	seen := map[string]bool{}
	for i := 0; i < len(declarers); i++ {
		dir := dirs[path.Join(owner, declarers[i])]
		if dir == nil {
			continue
		}
		groups := []json.RawMessage{dir.manifest.Deps, dir.manifest.Optional}
		if i < len(members) {
			groups = append(groups, dir.manifest.Dev)
		}
		for _, raw := range groups {
			var declared map[string]string
			if json.Unmarshal(raw, &declared) != nil {
				continue
			}
			for name, reference := range declared {
				e, ok := byDescriptor[name+"@"+reference]
				if location := path.Join(declarers[i], e.Path); ok && !seen[location] {
					seen[location] = true
					declarers = append(declarers, location)
					found = append(found, location)
				}
			}
		}
	}
	slices.Sort(found)
	return found
}
