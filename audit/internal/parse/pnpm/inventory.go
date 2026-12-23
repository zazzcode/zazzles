package pnpm

import (
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"gopkg.in/yaml.v3"
)

type lockInventory struct {
	Settings struct {
		ExcludeLinksFromLockfile bool `yaml:"excludeLinksFromLockfile"`
	} `yaml:"settings"`
	Version   string                       `yaml:"lockfileVersion"`
	Importers map[string]inventoryImporter `yaml:"importers"`
	Packages  map[string]inventoryPackage  `yaml:"packages"`
	Snapshots map[string]inventorySnapshot `yaml:"snapshots"`
	Time      map[string]string            `yaml:"time"`
}

type inventoryDependency struct {
	Specifier string `yaml:"specifier"`
	Version   string `yaml:"version"`
}

type inventoryImporter struct {
	Dependencies map[string]inventoryDependency `yaml:"dependencies"`
	Optional     map[string]inventoryDependency `yaml:"optionalDependencies"`
	Development  map[string]inventoryDependency `yaml:"devDependencies"`
}

type inventoryPackage struct {
	OS               yaml.Node         `yaml:"os"`
	CPU              yaml.Node         `yaml:"cpu"`
	PeerDependencies map[string]string `yaml:"peerDependencies"`
	// HasBin and RequiresBuild feed the usage scan; the lockfile records no bin names.
	HasBin        bool `yaml:"hasBin"`
	RequiresBuild bool `yaml:"requiresBuild"`
	Resolution    struct {
		Integrity string `yaml:"integrity"`
		Tarball   string `yaml:"tarball"`
		Repo      string `yaml:"repo"`
		Type      string `yaml:"type"`
		Directory string `yaml:"directory"`
	} `yaml:"resolution"`
}

type inventorySnapshot struct {
	Dependencies map[string]string `yaml:"dependencies"`
	Optional     map[string]string `yaml:"optionalDependencies"`
}

func readInventoryLock(data []byte) (lockInventory, error) {
	docs, err := SelectLockDocuments(data)
	if err != nil {
		return lockInventory{}, err
	}
	var lock lockInventory
	if err := docs.Project.Decode(&lock); err != nil {
		return lockInventory{}, errors.New("unrecognized pnpm lockfile")
	}
	return lock, nil
}

// Inventory walks pnpm's importer and snapshot graph to get selected dependencies.
func Inventory(data []byte, members []string, scope string) ([]model.LockedPackage, error) {
	lock, err := readInventoryLock(data)
	if err != nil {
		return nil, err
	}
	if lock.Version != "9.0" || lock.Importers == nil {
		return nil, errors.New("package freshness requires a pnpm v9 lockfile")
	}

	rows := map[string]model.LockedPackage{}
	direct := map[string][]string{}
	type edge struct{ name, version, scope string }
	var queue []edge
	for _, member := range members {
		importer := lock.Importers[member]
		for i, deps := range []map[string]inventoryDependency{importer.Dependencies, importer.Optional, importer.Development} {
			if i == 2 && scope == "prod" {
				continue
			}
			for name, dep := range deps {
				depScope := "prod"
				if i == 2 {
					depScope = "dev"
				}
				queue = append(queue, edge{name, dep.Version, depScope})
				if _, _, id, _ := registryReference(name, dep.Version); id != "" {
					direct[id] = append(direct[id], dep.Specifier)
				}
			}
		}
	}
	seen := map[string]bool{}
	for i := 0; i < len(queue); i++ {
		current := queue[i]
		name, version, id, snapshotKey := registryReference(current.name, current.version)
		if id == "" || seen[snapshotKey+" "+current.scope] {
			continue
		}
		snapshot, ok := lock.Snapshots[snapshotKey]
		if !ok {
			continue
		}
		seen[snapshotKey+" "+current.scope] = true
		entry, hasPackage := lock.Packages[id]
		public := hasPackage && entry.publicRegistry(name, version)
		if row, ok := rows[id]; !ok || row.Scope == "dev" && current.scope == "prod" {
			rows[id] = model.LockedPackage{Name: name, Version: version, Scope: current.scope, Public: public,
				Direct: len(direct[id]) > 0, Ranges: direct[id], Published: lock.Time[id]}
		}
		for _, deps := range []map[string]string{snapshot.Dependencies, snapshot.Optional} {
			for dep, version := range deps {
				queue = append(queue, edge{dep, version, current.scope})
			}
		}
	}
	result := slices.Collect(maps.Values(rows))
	result = slices.DeleteFunc(result, func(p model.LockedPackage) bool { return scope != "all" && scope != p.Scope })
	model.SortInventory(result)
	return result, nil
}

// LockedEntries lists every package and snapshot entry of the project's document.
func LockedEntries(data []byte) ([]model.LockedEntry, error) {
	lock, err := readInventoryLock(data)
	if err != nil {
		return nil, err
	}
	var entries []model.LockedEntry
	for _, key := range slices.AppendSeq(slices.Collect(maps.Keys(lock.Packages)), maps.Keys(lock.Snapshots)) {
		name, version, _, _ := registryReference("", key)
		entries = append(entries, model.LockedEntry{Name: name, Version: version})
	}
	return entries, nil
}

// publicRegistry reports whether the lock entry resolves from an npm registry rather than a
// git, directory or other non-registry source. pnpm omits the tarball for packages from the
// configured default registry and records only their integrity, so an integrity-only
// resolution names that registry. The caller proves the configured default registry is the
// public npm registry before it treats such a copy as public.
func (p inventoryPackage) publicRegistry(name, version string) bool {
	r := p.Resolution
	if r.Type != "" || r.Repo != "" || r.Directory != "" {
		return false
	}
	if r.Tarball == "" {
		return r.Integrity != "" && model.IsNPMPackageName(name) && model.IsVersion(version)
	}
	return model.IsPublicNPMTarball(name, version, r.Tarball)
}

func registryReference(name, ref string) (string, string, string, string) {
	base, _, _ := strings.Cut(ref, "(")
	suffix := ref[len(base):]
	base = strings.TrimPrefix(base, "npm:")
	if i := strings.LastIndex(base, "@"); i > 0 {
		name, base = base[:i], base[i+1:]
	}
	if !model.IsNPMPackageName(name) || !model.IsVersion(base) {
		return "", "", "", ""
	}
	key := name + "@" + base
	return name, base, key, key + suffix
}
