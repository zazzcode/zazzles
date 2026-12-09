package pnpm

import (
	"errors"
	"maps"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/usage"
)

// UsageFacts reads, for each dependency the importers declare, whether its package has a bin
// (hasBin) and a build step (requiresBuild), and whether another package declares it as a
// peer. pnpm records no bin names, so bins reads them, for a member and a name, from the
// installed package.json; a package with a bin whose names bins cannot read has unknown bins,
// as does a declaration that is not a registry package.
func UsageFacts(data []byte, members []string, bins func(member, name string) ([]string, bool)) (usage.LockFacts, error) {
	lock, err := readInventoryLock(data)
	if err != nil {
		return usage.LockFacts{}, err
	}
	if lock.Importers == nil {
		return usage.LockFacts{}, errors.New("pnpm lockfile has no importers")
	}
	peers := map[string]bool{}
	for _, pkg := range lock.Packages {
		for name := range pkg.PeerDependencies {
			peers[name] = true
		}
	}
	facts := usage.LockFacts{Dependencies: map[string]usage.Dependency{}}
	for _, member := range members {
		importer, ok := lock.Importers[member]
		if !ok {
			continue
		}
		for _, deps := range []map[string]inventoryDependency{importer.Dependencies, importer.Optional, importer.Development} {
			for _, name := range slices.Sorted(maps.Keys(deps)) {
				d := usage.Dependency{Name: name, HasBin: true, Peer: peers[name], Members: []string{member}}
				if _, _, key, _ := registryReference(name, deps[name].Version); key != "" {
					pkg := lock.Packages[key]
					d.HasBin, d.InstallScript, d.BinsKnown = pkg.HasBin, pkg.RequiresBuild, !pkg.HasBin
					if pkg.HasBin && bins != nil {
						d.Bins, d.BinsKnown = bins(member, name)
					}
				}
				facts.Add(d)
			}
		}
	}
	return facts, nil
}
