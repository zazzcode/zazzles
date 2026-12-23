package installed

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/nodelocal"
	"gopkg.in/yaml.v3"
)

// lockEntry is one package that the lockfile installs. location is npm's place for it; pnpm has
// none. An empty version is not compared. bundler is the outermost package around the entry that
// declares bundled dependencies. folder is the committed folder that the package is made from,
// target the one that npm links to.
type lockEntry struct {
	name, version, location string
	bundler, folder, target string
	optional                bool
	// registry is false for a folder, a Git source or an archive from elsewhere. npm asks about some
	// of these too, but their version need not be the registry's.
	registry bool
	bundles  []string
}

func readLock(manager string, raw []byte) ([]lockEntry, error) {
	switch manager {
	case "npm":
		return readNPM(raw)
	case "pnpm":
		return readPNPM(raw)
	}
	return nil, fmt.Errorf("an install of a %s project cannot be listed; npm and pnpm can", manager)
}

func readNPM(raw []byte) ([]lockEntry, error) {
	type entry struct {
		Name, Version, Resolved                                               string
		Link, Optional                                                        bool
		BundleDependencies                                                    json.RawMessage
		Dependencies, DevDependencies, OptionalDependencies, PeerDependencies map[string]string
	}
	var lock struct {
		LockfileVersion int
		Packages        map[string]entry
	}
	if err := json.Unmarshal(raw, &lock); err != nil {
		return nil, err
	}
	if lock.LockfileVersion != 2 && lock.LockfileVersion != 3 {
		return nil, errors.New("only package-lock.json versions 2 and 3 can be compared with an install")
	}
	// An archive from any other address looks like one of a registry, but npm writes down the same
	// address as the package that asks for it.
	asked := map[string]bool{}
	for _, p := range lock.Packages {
		for _, wanted := range []map[string]string{p.Dependencies, p.DevDependencies, p.OptionalDependencies, p.PeerDependencies} {
			for _, source := range wanted {
				asked[source] = true
			}
		}
	}
	delete(asked, "") // an empty range, and an entry without an address, name no archive
	var out []lockEntry
	for _, location := range slices.Sorted(maps.Keys(lock.Packages)) {
		p := lock.Packages[location]
		parent, name, ok := nodelocal.Installation(location)
		if !ok {
			continue
		}
		e := lockEntry{name: name, version: p.Version, location: location, optional: p.Optional,
			registry: !p.Link && !strings.HasPrefix(p.Resolved, "file:") && !strings.HasPrefix(p.Resolved, "git") && !asked[p.Resolved]}
		if p.Name != "" {
			e.name = p.Name
		}
		if p.Link {
			// The target says what is there. npm leaves out a name that equals the folder's.
			target := lock.Packages[p.Resolved]
			e.name, e.version, e.target = folderName(p.Resolved), target.Version, p.Resolved
			if target.Name != "" {
				e.name = target.Name
			}
		}
		if folder, copied := strings.CutPrefix(p.Resolved, "file:"); copied {
			e.folder = folder
		}
		e.bundles = bundled(p.BundleDependencies)
		// npm installs what the project, a member or a local folder bundles from the lockfile, so
		// only a bundler in node_modules counts. npm's own inBundle does not make that difference.
		for {
			up, _, ok := nodelocal.Installation(parent)
			if !ok {
				break
			}
			if len(bundled(lock.Packages[parent].BundleDependencies)) != 0 {
				e.bundler = parent
			}
			parent = up
		}
		out = append(out, e.clean())
	}
	return out, nil
}

func readPNPM(raw []byte) ([]lockEntry, error) {
	var lock struct {
		Version  string `yaml:"lockfileVersion"`
		Packages map[string]struct {
			Version    string    `yaml:"version"`
			Bundled    yaml.Node `yaml:"bundledDependencies"`
			Resolution struct {
				Directory string `yaml:"directory"`
			} `yaml:"resolution"`
		} `yaml:"packages"`
		Snapshots map[string]struct {
			Optional bool `yaml:"optional"`
		} `yaml:"snapshots"`
	}
	if err := yaml.Unmarshal(raw, &lock); err != nil {
		return nil, err
	}
	if lock.Version != "9.0" {
		return nil, errors.New("only pnpm-lock.yaml version 9.0 can be compared with an install")
	}
	optional := map[string]bool{}
	for key, snapshot := range lock.Snapshots {
		key, _, _ = strings.Cut(key, "(")
		other, seen := optional[key]
		optional[key] = snapshot.Optional && (other || !seen)
	}
	var out []lockEntry
	for _, key := range slices.Sorted(maps.Keys(lock.Packages)) {
		p := lock.Packages[key]
		// The first @ after a scope ends the name; a source address can hold more of them.
		index := strings.IndexByte(key[min(1, len(key)):], '@') + 1
		if index <= 0 {
			return nil, fmt.Errorf("pnpm-lock.yaml has an unsupported package key %q", clean(key))
		}
		e := lockEntry{name: key[:index], version: key[index+1:], folder: p.Resolution.Directory, optional: optional[key], registry: true}
		if strings.ContainsAny(e.version, ":/") {
			// A folder, archive or Git source: pnpm may write the version beside it.
			e.version, e.registry = p.Version, false
		}
		if !p.Bundled.IsZero() {
			var value any
			_ = p.Bundled.Decode(&value)
			data, _ := json.Marshal(value)
			e.bundles = bundled(data)
		}
		out = append(out, e.clean())
	}
	return out, nil
}

// clean makes the text that reaches the list safe.
func (e lockEntry) clean() lockEntry {
	e.name, e.version = clean(e.name), clean(e.version)
	for i, name := range e.bundles {
		e.bundles[i] = clean(name)
	}
	return e
}

// bundled reads the names of a bundledDependencies field, "*" when it bundles without naming.
func bundled(raw json.RawMessage) []string {
	var names []string
	var all bool
	switch {
	case len(raw) == 0 || string(raw) == "null" || json.Unmarshal(raw, &all) == nil && !all:
		return nil
	case !all && json.Unmarshal(raw, &names) == nil:
		return names
	}
	return []string{"*"}
}
