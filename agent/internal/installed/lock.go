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
// none. An empty version is not compared.
type lockEntry struct {
	name, version, location string
	optional, inBundle      bool
	bundles                 []string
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
		Name, Version, Resolved               string
		Link, Optional, DevOptional, InBundle bool
		BundleDependencies                    json.RawMessage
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
	var out []lockEntry
	for _, location := range slices.Sorted(maps.Keys(lock.Packages)) {
		p := lock.Packages[location]
		parent, name, ok := nodelocal.Installation(location)
		if !ok {
			continue
		}
		e := lockEntry{name: name, version: p.Version, location: location, optional: p.Optional || p.DevOptional, inBundle: p.InBundle}
		if p.Name != "" {
			e.name = p.Name
		}
		if p.Link {
			// The target says what is there. npm leaves out a name that equals the folder's.
			target := lock.Packages[p.Resolved]
			e.name, e.version = folderName(p.Resolved), target.Version
			if target.Name != "" {
				e.name = target.Name
			}
		}
		e.bundles = bundled(p.BundleDependencies)
		for !e.inBundle && parent != "" {
			e.inBundle = len(bundled(lock.Packages[parent].BundleDependencies)) != 0
			parent, _, _ = nodelocal.Installation(parent)
		}
		out = append(out, e)
	}
	return out, nil
}

func readPNPM(raw []byte) ([]lockEntry, error) {
	var lock struct {
		Version  string `yaml:"lockfileVersion"`
		Packages map[string]struct {
			Version string    `yaml:"version"`
			Bundled yaml.Node `yaml:"bundledDependencies"`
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
	needed := map[string]bool{}
	for key, snapshot := range lock.Snapshots {
		key, _, _ = strings.Cut(key, "(")
		needed[key] = needed[key] || !snapshot.Optional
	}
	var out []lockEntry
	for _, key := range slices.Sorted(maps.Keys(lock.Packages)) {
		p := lock.Packages[key]
		// The first @ after a scope ends the name; a source address can hold more of them.
		index := strings.IndexByte(key[min(1, len(key)):], '@') + 1
		if index <= 0 {
			return nil, fmt.Errorf("pnpm-lock.yaml has an unsupported package key %q", clean(key))
		}
		e := lockEntry{name: key[:index], version: key[index+1:], optional: !needed[key]}
		if strings.ContainsAny(e.version, ":/") {
			// A folder, archive or Git source: pnpm may write the version beside it.
			e.version = p.Version
		}
		if !p.Bundled.IsZero() {
			var value any
			_ = p.Bundled.Decode(&value)
			data, _ := json.Marshal(value)
			e.bundles = bundled(data)
		}
		out = append(out, e)
	}
	return out, nil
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
