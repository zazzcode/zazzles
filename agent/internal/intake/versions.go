package intake

import (
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/yarnlock"
	"gopkg.in/yaml.v3"
)

// Versions indexes distinct locked versions by project and canonical package.
// A missing entry does not prove removal from a running application.
type Versions map[string]map[string][]string

// Locked is what the committed lockfiles say is installed.
type Locked struct {
	Versions Versions
	// Unread names, by npm or pnpm project, each package with a copy whose release Versions does
	// not show, such as a directory of the project. AnyPackage stands for every package. It is not
	// filled for the entries of a yarn.lock, which cannot show that it names every copy.
	Unread map[string]map[string]bool
}

// AnyPackage is the Unread name for copies the lockfile does not name, such as those inside an
// archive that no registry published.
const AnyPackage = "*"

// BoundVersions uses the same immutable Git snapshot as the input check.
func BoundVersions(repo string, req Request, base string) (Locked, error) {
	s := newSnapshot(repo)
	if err := s.bind(req, base); err != nil {
		return Locked{}, err
	}
	locked := Locked{Versions: Versions{}, Unread: map[string]map[string]bool{}}
	for _, p := range req.Projects {
		b := s.blobs[s.objects[path.Join(p.Dir, nodeManagers[p.Ecosystem].lock)].id]
		if b.sha256 != p.ExpectedLockSHA256 {
			return Locked{}, fmt.Errorf("unbound lock for %s", p.ID)
		}
		versions, unread, dirs, err := lockVersions(p.Ecosystem, b.data)
		if err != nil {
			return Locked{}, fmt.Errorf("%s: %w", p.ID, err)
		}
		for _, name := range s.directoryPackages(p.Dir, append(dirs, p.Members...)) {
			unread[name] = true
		}
		locked.Versions[p.ID], locked.Unread[p.ID] = versions, unread
	}
	return locked, nil
}

// directoryPackages reads the package names of directories of the project from their committed
// manifests. pnpm writes no such name in the lockfile, and npm installs a directory without
// comparing its name with the locked one. Without a readable manifest it may hold any package.
func (s *committedSnapshot) directoryPackages(root string, dirs []string) []string {
	var names []string
	for _, dir := range dirs {
		if dir == "." {
			continue
		}
		var manifest struct{ Name string }
		object, ok := s.objects[path.Join(root, dir, "package.json")]
		if !ok {
			names = append(names, AnyPackage)
		} else if b, err := s.blob(object.id, largeLimit); err != nil || json.Unmarshal(b.data, &manifest) != nil {
			names = append(names, AnyPackage)
		} else if manifest.Name != "" {
			names = append(names, manifest.Name)
		}
	}
	return names
}

// lockVersions returns the locked versions of each package, and the packages with an entry that
// does not show its release there. dirs are the directories that a package-lock.json installs.
func lockVersions(manager string, raw []byte) (versions map[string][]string, unread map[string]bool, dirs []string, err error) {
	versions, unread = map[string][]string{}, map[string]bool{}
	switch manager {
	case "npm":
		var lock struct {
			Packages map[string]struct {
				Name, Version, Resolved string
				Link                    bool
			}
		}
		if err := json.Unmarshal(raw, &lock); err != nil {
			return nil, nil, nil, err
		}
		for location, p := range lock.Packages {
			const prefix = "node_modules/"
			index := strings.LastIndex(location, prefix)
			if index < 0 || index > 0 && location[index-1] != '/' {
				if location != "" {
					dirs = append(dirs, location)
				}
				continue
			}
			name := p.Name
			if name == "" {
				name = location[index+len(prefix):]
			}
			if !p.Link && p.Resolved != "" && !yarnlock.RegistryTarball(name, p.Version, p.Resolved) {
				// Any other source names its own version, which need not be the release's, and its
				// archive may hold copies that npm installs and does not lock.
				unread[AnyPackage] = true
			}
			if p.Link || p.Version == "" {
				unread[name] = true
				continue
			}
			versions[name] = append(versions[name], p.Version)
		}
	case "pnpm":
		var lock struct {
			Settings struct {
				ExcludeLinks bool `yaml:"excludeLinksFromLockfile"`
			}
			Packages map[string]struct {
				Bundled yaml.Node `yaml:"bundledDependencies"`
			}
		}
		if err := yaml.Unmarshal(raw, &lock); err != nil {
			return nil, nil, nil, err
		}
		if lock.Settings.ExcludeLinks {
			unread[AnyPackage] = true
		}
		for spec, entry := range lock.Packages {
			if bundles(entry.Bundled) {
				unread[AnyPackage] = true
			}
			index := strings.LastIndexByte(spec, '@')
			if index <= 0 || index == len(spec)-1 {
				continue
			}
			name, version := spec[:index], spec[index+1:]
			if first := strings.IndexByte(spec[1:], '@') + 1; first != index {
				// The source address holds an @ too, as in name@git+ssh://git@host/path.
				unread[spec[:first]] = true
			}
			versions[name] = append(versions[name], version)
		}
	case "yarn":
		lock, err := yarnlock.Read(raw)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("yarn.lock could not be read: %v", err)
		}
		// Each registry entry is one copy under its real package name; a patch is the copy of
		// its base entry, and any other entry is no registry copy (Audit 06 D-5).
		for _, e := range lock.Entries {
			if e.Kind == yarnlock.Registry {
				versions[e.Name] = append(versions[e.Name], e.Version)
			}
		}
	default:
		return nil, nil, nil, fmt.Errorf("unsupported lock manager %q", manager)
	}
	for name, all := range versions {
		slices.Sort(all)
		versions[name] = slices.Compact(all)
	}
	return versions, unread, dirs, nil
}

// bundles reads pnpm's bundledDependencies: a list of names, or true for every dependency. pnpm
// locks no version for a bundled copy, and does not name what the listed packages bring along.
func bundles(node yaml.Node) bool {
	var all bool
	var names []string
	return !node.IsZero() && (node.Decode(&all) != nil || all) && (node.Decode(&names) != nil || len(names) != 0)
}
