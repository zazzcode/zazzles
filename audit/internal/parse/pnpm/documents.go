package pnpm

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"gopkg.in/yaml.v3"
)

// LockDocuments separates the project graph from pnpm's own boot dependencies.
type LockDocuments struct {
	Project *yaml.Node
	Boot    *yaml.Node
}

// SelectLockDocuments selects the project document from a standalone or boot-prefixed lock.
func SelectLockDocuments(data []byte) (LockDocuments, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var files LockDocuments
	for count := 0; ; count++ {
		var doc yaml.Node
		if err := decoder.Decode(&doc); err == io.EOF {
			break
		} else if err != nil {
			return LockDocuments{}, lockDocumentsError("invalid YAML")
		}
		if count >= 2 {
			return LockDocuments{}, lockDocumentsError("more than two documents")
		}
		if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
			return LockDocuments{}, lockDocumentsError("each document must be a mapping")
		}
		top := doc.Content[0]
		var fields map[string]yaml.Node
		if err := top.Decode(&fields); err != nil {
			return LockDocuments{}, lockDocumentsError("invalid document mapping")
		}
		var importers map[string]map[string]yaml.Node
		if node, ok := fields["importers"]; ok {
			if node.Kind != yaml.MappingNode || node.Decode(&importers) != nil {
				return LockDocuments{}, lockDocumentsError("invalid importers mapping")
			}
		}
		for _, importer := range importers {
			if config, ok := importer["configDependencies"]; ok && (config.Kind != yaml.MappingNode || len(config.Content) != 0) {
				return LockDocuments{}, lockDocumentsError("non-empty or invalid configDependencies")
			}
		}
		root := importers["."]
		_, config := root["configDependencies"]
		_, manager := root["packageManagerDependencies"]
		boot := len(importers) == 1 && (config || manager) && (len(root) == 1 || len(root) == 2 && config && manager)
		switch {
		case boot && files.Boot != nil:
			return LockDocuments{}, lockDocumentsError("no project document")
		case boot:
			files.Boot = top
		case files.Project != nil:
			return LockDocuments{}, lockDocumentsError("two project documents")
		default:
			files.Project = top
		}
	}
	if files.Project == nil {
		return LockDocuments{}, lockDocumentsError("no project document")
	}
	return files, nil
}

func lockDocumentsError(reason string) error {
	return fmt.Errorf("pnpm lockfile documents: %s", reason)
}

// Importers returns the directories listed in the selected project document. A nil list
// identifies historical standalone lockfiles that lack the importers mapping.
func (d LockDocuments) Importers() ([]string, error) {
	var lock struct {
		Importers map[string]yaml.Node
	}
	if err := d.Project.Decode(&lock); err != nil {
		return nil, lockDocumentsError("invalid importers mapping")
	}
	return slices.Sorted(maps.Keys(lock.Importers)), nil
}

// PlainLock reports whether the project document of a lockfile has only the sections of every
// version 9 lockfile, with or without overrides, the two default settings, and importers that
// hold nothing but their three dependency sections. A lockfile with a hook checksum, patches,
// catalogs, package extensions or another setting is not plain.
func PlainLock(data []byte) bool {
	docs, err := SelectLockDocuments(data)
	if err != nil {
		return false
	}
	var lock struct {
		Fields    map[string]yaml.Node `yaml:",inline"`
		Settings  map[string]any       `yaml:"settings"`
		Importers map[string]map[string]map[string]struct {
			Specifier string               `yaml:"specifier"`
			Version   string               `yaml:"version"`
			Other     map[string]yaml.Node `yaml:",inline"`
		} `yaml:"importers"`
	}
	if docs.Project.Decode(&lock) != nil {
		return false
	}
	for key := range lock.Fields {
		if !slices.Contains([]string{"lockfileVersion", "packages", "snapshots", "overrides"}, key) {
			return false
		}
	}
	if len(lock.Settings) != 2 || lock.Settings["autoInstallPeers"] != true || lock.Settings["excludeLinksFromLockfile"] != false {
		return false
	}
	for _, importer := range lock.Importers {
		for section, entries := range importer {
			if !slices.Contains([]string{"dependencies", "devDependencies", "optionalDependencies"}, section) {
				return false
			}
			for _, entry := range entries {
				if len(entry.Other) > 0 {
					return false
				}
			}
		}
	}
	return true
}

// ImporterSpecifiers lists what the project document's importers declare: per member directory
// and dependency section, each name with its declared range.
func ImporterSpecifiers(data []byte) (map[string]map[string]map[string]string, error) {
	lock, err := readInventoryLock(data)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]map[string]string{}
	for member, importer := range lock.Importers {
		out[member] = map[string]map[string]string{}
		for section, entries := range map[string]map[string]inventoryDependency{"dependencies": importer.Dependencies,
			"devDependencies": importer.Development, "optionalDependencies": importer.Optional} {
			out[member][section] = map[string]string{}
			for name, entry := range entries {
				out[member][section][name] = entry.Specifier
			}
		}
	}
	return out, nil
}

// LockPeers reads how the peers of the locked packages are resolved. settled is false when pnpm
// could resolve one of them otherwise at a later install: a peer that is not optional is
// missing, a peer is locked outside its range, more than one version of a peer's package is
// locked, or an optional peer is missing although its package is locked. missing lists the
// names of the optional peers that are missing and not locked: pnpm links such a peer as soon
// as its package is installed.
func LockPeers(data []byte) (settled bool, missing []string) {
	lock, err := readInventoryLock(data)
	if err != nil {
		return false, nil
	}
	versions := map[string]map[string]bool{}
	for key := range lock.Packages {
		if name, version, _, _ := registryReference("", key); name != "" {
			if versions[name] == nil {
				versions[name] = map[string]bool{}
			}
			versions[name][version] = true
		}
	}
	for location, snapshot := range lock.Snapshots {
		_, _, key, _ := registryReference("", location)
		pkg := lock.Packages[key]
		for peer, selector := range pkg.PeerDependencies {
			reference, resolved := snapshot.Dependencies[peer]
			if !resolved {
				reference, resolved = snapshot.Optional[peer]
			}
			if !resolved {
				if !pkg.PeerMeta[peer].Optional || len(versions[peer]) > 0 {
					return false, nil
				}
				missing = append(missing, peer)
				continue
			}
			name, version, _, _ := registryReference(peer, reference)
			if matches, supported := npm.MatchRange(version, selector); !supported || !matches || len(versions[name]) != 1 {
				return false, nil
			}
		}
	}
	slices.Sort(missing)
	return true, slices.Compact(missing)
}

// LockOverrides returns the overrides the project document records.
func LockOverrides(data []byte) (map[string]string, error) {
	docs, err := SelectLockDocuments(data)
	if err != nil {
		return nil, err
	}
	var lock struct {
		Overrides map[string]string `yaml:"overrides"`
	}
	if err := docs.Project.Decode(&lock); err != nil {
		return nil, lockDocumentsError("invalid overrides mapping")
	}
	return lock.Overrides, nil
}
