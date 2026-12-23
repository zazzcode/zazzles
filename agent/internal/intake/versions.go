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

// BoundVersions uses the same immutable Git snapshot as the input check.
func BoundVersions(repo string, req Request, base string) (Versions, error) {
	s := newSnapshot(repo)
	if err := s.bind(req, base); err != nil {
		return nil, err
	}
	v := Versions{}
	for _, p := range req.Projects {
		b := s.blobs[s.objects[path.Join(p.Dir, nodeManagers[p.Ecosystem].lock)].id]
		if b.sha256 != p.ExpectedLockSHA256 {
			return nil, fmt.Errorf("unbound lock for %s", p.ID)
		}
		versions, err := lockVersions(p.Ecosystem, b.data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.ID, err)
		}
		v[p.ID] = versions
	}
	return v, nil
}

func lockVersions(manager string, raw []byte) (map[string][]string, error) {
	versions := map[string][]string{}
	switch manager {
	case "npm":
		var lock struct {
			Packages map[string]struct {
				Name, Version string
				Link          bool
			}
		}
		if err := json.Unmarshal(raw, &lock); err != nil {
			return nil, err
		}
		for location, p := range lock.Packages {
			const prefix = "node_modules/"
			index := strings.LastIndex(location, prefix)
			if index < 0 || index > 0 && location[index-1] != '/' || p.Link || p.Version == "" {
				continue
			}
			name := p.Name
			if name == "" {
				name = location[index+len(prefix):]
			}
			versions[name] = append(versions[name], p.Version)
		}
	case "pnpm":
		var lock struct{ Packages map[string]yaml.Node }
		if err := yaml.Unmarshal(raw, &lock); err != nil {
			return nil, err
		}
		for spec := range lock.Packages {
			index := strings.LastIndexByte(spec, '@')
			if index <= 0 || index == len(spec)-1 {
				continue
			}
			name, version := spec[:index], spec[index+1:]
			versions[name] = append(versions[name], version)
		}
	case "yarn":
		lock, err := yarnlock.Read(raw)
		if err != nil {
			return nil, fmt.Errorf("yarn.lock could not be read: %v", err)
		}
		// Each registry entry is one copy under its real package name; a patch is the copy of
		// its base entry, and any other entry is no registry copy (Audit 06 D-5).
		for _, e := range lock.Entries {
			if e.Kind == yarnlock.Registry {
				versions[e.Name] = append(versions[e.Name], e.Version)
			}
		}
	default:
		return nil, fmt.Errorf("unsupported lock manager %q", manager)
	}
	for name, all := range versions {
		slices.Sort(all)
		versions[name] = slices.Compact(all)
	}
	return versions, nil
}
