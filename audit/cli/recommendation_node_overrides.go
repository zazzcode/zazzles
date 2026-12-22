package cli

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"gopkg.in/yaml.v3"
)

// readPNPMOverrides reads the overrides pnpm applies from the lockfile, `pnpm-workspace.yaml`
// and each member manifest. A plain `name: range` override is the selector for its package, as an
// npm one is. Any other key (`name@range`, `parent>name`) is not modelled: the package it pins,
// the last name of a `parent>name` chain, is held as an unverified override and the rest of the
// project is assessed. A shape pnpm does not define, or an unreadable declaration, holds the
// project. It also records whether the workspace file's overrides are the lockfile's.
func (d *copyDeclarations) readPNPMOverrides(root *os.Root, project model.Project, lock []byte) {
	d.PNPMOverridesChecked = true
	held := func() {
		d.Reasons, d.UncapturedOverrides, d.Overrides = []string{"overrides_incompletely_captured"}, nil, nil
	}
	plain, names := map[string]string{}, map[string]bool{}
	collect := func(entries []pnpmOverride, shapeHeld bool) bool {
		if shapeHeld {
			held()
			return false
		}
		for _, entry := range entries {
			name, ok := pnpmOverrideName(entry.key)
			if !ok {
				held()
				return false
			}
			if model.IsNPMPackageName(entry.key) && entry.scalar && safeOverride(entry.value) {
				if seen, again := plain[name]; again && seen != entry.value {
					names[name] = true
				}
				plain[name] = entry.value
				continue
			}
			names[name] = true
		}
		return true
	}
	lockEntries, lockHeld := pnpmLockOverrideEntries(lock)
	if !collect(lockEntries, lockHeld) {
		return
	}
	var fileEntries []pnpmOverride
	config := path.Join(project.Dir, "pnpm-workspace.yaml")
	if data, err := readBoundDeclaration(root, config); err == nil {
		entries, held := pnpmOverrideEntries(data)
		if !collect(entries, held) {
			return
		}
		fileEntries = entries
	} else if _, statErr := root.Lstat(config); !errors.Is(statErr, os.ErrNotExist) {
		held()
		return
	}
	members := slices.Clone(project.Workspaces)
	if len(members) == 0 {
		members = []string{"."}
	}
	for _, member := range members {
		data, err := readBoundDeclaration(root, path.Join(project.Dir, member, "package.json"))
		var manifest struct {
			PNPM struct{ Overrides map[string]json.RawMessage }
		}
		if err != nil || json.Unmarshal(data, &manifest) != nil {
			d.Reasons, d.UncapturedOverrides, d.Overrides = []string{"declarations_unavailable"}, nil, nil
			return
		}
		var entries []pnpmOverride
		for _, key := range slices.Sorted(maps.Keys(manifest.PNPM.Overrides)) {
			var value string
			err := json.Unmarshal(manifest.PNPM.Overrides[key], &value)
			entries = append(entries, pnpmOverride{key: key, value: value, scalar: err == nil})
		}
		if !collect(entries, slices.ContainsFunc(entries, func(e pnpmOverride) bool { return !e.scalar })) {
			return
		}
	}
	// A package a scoped key also pins stays held: the plain selector would hide the scoped one.
	for name, selector := range plain {
		if !names[name] {
			if d.Overrides == nil {
				d.Overrides = map[string]string{}
			}
			d.Overrides[name] = selector
		}
	}
	d.UncapturedOverrides = slices.Sorted(maps.Keys(names))
	lockMap, lockOK := pnpmOverrideMap(lockEntries)
	fileMap, fileOK := pnpmOverrideMap(fileEntries)
	d.PNPMWorkspaceOverridesMatchLock = lockOK && fileOK && maps.Equal(lockMap, fileMap)
}

// pnpmOverrideMap is an overrides mapping as keys and values; false when a key repeats.
func pnpmOverrideMap(entries []pnpmOverride) (map[string]string, bool) {
	out := map[string]string{}
	for _, e := range entries {
		if _, again := out[e.key]; again {
			return nil, false
		}
		out[e.key] = e.value
	}
	return out, true
}

// pnpmOverrideName returns the package an override key pins: the last package of a
// `parent>child` chain, without its version range. It reports false for any other shape.
func pnpmOverrideName(key string) (string, bool) {
	for {
		parent, target := pnpm.SplitOverride(key)
		if parent == "" {
			name, _, _ := pnpm.OverrideRange(target)
			return name, model.IsNPMPackageName(name)
		}
		if name, _, _ := pnpm.OverrideRange(parent); !model.IsNPMPackageName(name) {
			return "", false
		}
		key = target
	}
}

func hasPNPMOverrides(data []byte) bool {
	entries, held := pnpmLockOverrideEntries(data)
	return held || len(entries) > 0
}

// pnpmOverride is one entry of an `overrides` mapping; scalar is false for a value that is not
// a plain string.
type pnpmOverride struct {
	key, value string
	scalar     bool
}

// pnpmOverrideEntries lists the entries of the top-level `overrides` mapping of a YAML file,
// and reports true when the file has a shape that cannot be read as one.
func pnpmOverrideEntries(data []byte) ([]pnpmOverride, bool) {
	var document yaml.Node
	if yaml.Unmarshal(data, &document) != nil {
		return nil, true
	}
	if len(document.Content) == 0 {
		return nil, false
	}
	return pnpmOverridesIn(document.Content[0])
}

func pnpmLockOverrideEntries(data []byte) ([]pnpmOverride, bool) {
	docs, err := pnpm.SelectLockDocuments(data)
	if err != nil {
		return nil, true
	}
	return pnpmOverridesIn(docs.Project)
}

func pnpmOverridesIn(top *yaml.Node) ([]pnpmOverride, bool) {
	if top.Kind != yaml.MappingNode {
		return nil, true
	}
	var entries []pnpmOverride
	for i := 0; i < len(top.Content); i += 2 {
		key, value := top.Content[i], top.Content[i+1]
		if key.Value == "<<" || key.Kind != yaml.ScalarNode {
			return nil, true
		}
		if key.Value != "overrides" {
			continue
		}
		if value.Kind != yaml.MappingNode {
			return nil, true
		}
		for j := 0; j < len(value.Content); j += 2 {
			if value.Content[j].Kind != yaml.ScalarNode || value.Content[j+1].Kind != yaml.ScalarNode {
				return nil, true
			}
			entries = append(entries, pnpmOverride{key: value.Content[j].Value, value: value.Content[j+1].Value, scalar: true})
		}
	}
	return entries, false
}
