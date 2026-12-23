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
	// Unread names, by project, each package with a copy whose release Versions does not show:
	// a directory of the project, a Git, file or URL source, an entry without a version, or a
	// copy that ships inside another package. AnyPackage stands for every package.
	Unread map[string]map[string]bool
}

// AnyPackage is the Unread name for copies the lockfile announces without naming them.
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
		versions, unread, err := lockVersions(p.Ecosystem, b.data)
		if err != nil {
			return Locked{}, fmt.Errorf("%s: %w", p.ID, err)
		}
		for _, name := range s.localPackages(p, b.data) {
			unread[name] = true
		}
		locked.Versions[p.ID], locked.Unread[p.ID] = versions, unread
	}
	return locked, nil
}

// localPackages reads the package names of the workspace members and of Yarn's local
// directories from their committed manifests. pnpm and Yarn 1 write no such name in the
// lockfile, and Yarn writes only the name the directory is linked under. A directory without
// a readable manifest in the commit may hold any package: AnyPackage.
func (s *committedSnapshot) localPackages(p Project, lock []byte) []string {
	dirs := slices.DeleteFunc(slices.Clone(p.Members), func(dir string) bool { return dir == "." })
	if p.Ecosystem == "yarn" {
		if parsed, err := yarnlock.Read(lock); err == nil {
			for _, e := range parsed.Entries {
				if e.Kind == yarnlock.Local {
					dirs = append(dirs, e.Path)
				}
			}
		}
	}
	var names []string
	for _, dir := range dirs {
		dir = path.Join(p.Dir, dir)
		object, ok := s.objects[path.Join(dir, "package.json")]
		if !ok {
			// A committed folder without a manifest, as a link: path may name, is no package.
			if s.objects[dir].kind != "tree" {
				names = append(names, AnyPackage)
			}
			continue
		}
		var manifest struct{ Name string }
		if b, err := s.blob(object.id, largeLimit); err != nil || json.Unmarshal(b.data, &manifest) != nil {
			names = append(names, AnyPackage)
		} else if manifest.Name != "" {
			names = append(names, manifest.Name)
		}
	}
	return names
}

// lockVersions returns the locked versions of each package, and the packages with an entry that
// does not show its release there.
func lockVersions(manager string, raw []byte) (map[string][]string, map[string]bool, error) {
	versions, unread := map[string][]string{}, map[string]bool{}
	switch manager {
	case "npm":
		var lock struct {
			Packages map[string]struct {
				Name, Version, Resolved string
				Link                    bool
			}
		}
		if err := json.Unmarshal(raw, &lock); err != nil {
			return nil, nil, err
		}
		for location, p := range lock.Packages {
			const prefix = "node_modules/"
			index := strings.LastIndex(location, prefix)
			if index < 0 || index > 0 && location[index-1] != '/' {
				// A directory of the project, which a link may install under another name.
				if location != "" {
					unread[directoryPackage(location, p.Name)] = true
				}
				continue
			}
			name := p.Name
			if name == "" {
				name = location[index+len(prefix):]
			}
			if p.Link || p.Version == "" {
				unread[name] = true
				continue
			}
			if p.Resolved != "" && !yarnlock.RegistryTarball(name, p.Version, p.Resolved) {
				// Any other source names its own version, which need not be the release's.
				unread[name] = true
			}
			versions[name] = append(versions[name], p.Version)
		}
	case "pnpm":
		var lock struct{ Packages map[string]yaml.Node }
		if err := yaml.Unmarshal(raw, &lock); err != nil {
			return nil, nil, err
		}
		for spec, entry := range lock.Packages {
			for _, name := range bundledPackages(entry) {
				unread[name] = true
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
			return nil, nil, fmt.Errorf("yarn.lock could not be read: %v", err)
		}
		// Each registry entry is one copy under its real package name; a patch is the copy of
		// its base entry, and any other entry is no registry copy (Audit 06 D-5).
		for _, e := range lock.Entries {
			if e.Kind == yarnlock.Registry {
				versions[e.Name] = append(versions[e.Name], e.Version)
			} else if e.Kind != yarnlock.Patch {
				unread[e.Name] = true
			}
		}
	default:
		return nil, nil, fmt.Errorf("unsupported lock manager %q", manager)
	}
	for name, all := range versions {
		slices.Sort(all)
		versions[name] = slices.Compact(all)
	}
	return versions, unread, nil
}

// directoryPackage names the package of a directory entry in package-lock.json. npm leaves the
// name out when it equals the directory's.
func directoryPackage(location, name string) string {
	if name != "" {
		return name
	}
	if scope := path.Base(path.Dir(location)); strings.HasPrefix(scope, "@") {
		return scope + "/" + path.Base(location)
	}
	return path.Base(location)
}

// bundledPackages lists the packages that a pnpm entry says ship inside its archive. pnpm locks
// no version for them.
func bundledPackages(entry yaml.Node) []string {
	var fields struct {
		Bundled yaml.Node `yaml:"bundledDependencies"`
	}
	if entry.Decode(&fields) != nil {
		return []string{AnyPackage}
	}
	var all bool
	var names []string
	switch {
	case fields.Bundled.IsZero() || fields.Bundled.Decode(&all) == nil && !all:
		return nil
	case fields.Bundled.Decode(&names) == nil:
		return names
	default:
		return []string{AnyPackage}
	}
}
