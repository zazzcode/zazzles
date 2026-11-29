package npm

import (
	"errors"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Inventory reads all registry-shaped dependency versions in the selected scope.
func Inventory(data []byte, members []string, scope string) ([]model.LockedPackage, error) {
	lock, err := readLockfile(data)
	if err != nil || lock.Packages == nil {
		return nil, errors.New("package freshness requires an npm v2 or v3 lockfile")
	}
	direct := map[string][]string{}
	for _, member := range members {
		root := member
		if root == "." {
			root = ""
		}
		if manifest := lock.Packages[root]; manifest != nil {
			for index, declarations := range []map[string]string{manifest.Dependencies, manifest.Optional, manifest.Development} {
				if index == 2 && scope == "prod" {
					continue
				}
				for name, declared := range declarations {
					if key := resolve(lock, root, name); key != "" {
						direct[key] = append(direct[key], declared)
					}
				}
			}
		}
	}
	type key struct{ name, version string }
	found := map[key]model.LockedPackage{}
	conflict := map[key]bool{}
	for location, entry := range lock.Packages {
		if entry == nil || entry.Link || !model.IsVersion(entry.Version) {
			continue
		}
		name, packageLocation := strings.CutPrefix(location, "node_modules/")
		if i := strings.LastIndex(location, "/node_modules/"); i >= 0 {
			name, packageLocation = location[i+len("/node_modules/"):], true
		}
		if !packageLocation {
			continue
		}
		if entry.Name != "" {
			name = entry.Name
		}
		if !model.IsNPMPackageName(name) || scope == "prod" && entry.Dev {
			continue
		}
		k := key{name, entry.Version}
		row, exists := found[k]
		if !exists {
			row = model.LockedPackage{Name: name, Version: entry.Version, Scope: "dev"}
		}
		if !entry.Dev {
			row.Scope = "prod"
		}
		if entry.Resolved != "" {
			if model.IsPublicNPMTarball(name, entry.Version, entry.Resolved) {
				row.Public = true
			} else {
				conflict[k] = true
			}
		}
		row.Direct = row.Direct || len(direct[location]) > 0
		row.Ranges = append(row.Ranges, direct[location]...)
		found[k] = row
	}
	rows := make([]model.LockedPackage, 0, len(found))
	for k, row := range found {
		row.Public = row.Public && !conflict[k]
		rows = append(rows, row)
	}
	rows = slices.DeleteFunc(rows, func(p model.LockedPackage) bool { return scope == "dev" && p.Scope != "dev" })
	model.SortInventory(rows)
	return rows, nil
}

// MatchRange exposes the existing npm range evaluation to package freshness.
func MatchRange(version, declared string) (bool, bool) {
	return matchRange(version, declared)
}

// MinimumVersion finds the lowest supported stable version for an understood npm range.
func MinimumVersion(declared string) string {
	if strings.TrimSpace(declared) == "" {
		return ""
	}
	var candidates = []string{"0.0.0"}
	for alternative := range strings.SplitSeq(declared, "||") {
		for _, field := range strings.Fields(comparatorSpace.ReplaceAllString(alternative, "$1")) {
			if field == "-" {
				continue
			}
			version := strings.TrimLeft(field, "<>=~^")
			b, ok := readBound(version)
			if !ok {
				return ""
			}
			candidates = append(candidates, formatBound(b.numbers))
			if b.parts > 0 && strings.HasPrefix(field, ">") && !strings.HasPrefix(field, ">=") {
				candidates = append(candidates, after(b, b.parts-1))
			}
		}
	}
	slices.SortFunc(candidates, model.CompareVersions)
	for _, candidate := range candidates {
		if matches, known := matchRange(candidate, declared); known && matches {
			return candidate
		}
	}
	return ""
}
