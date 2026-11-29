package model

import (
	"errors"
	"slices"
)

// ScopeLibraries reconciles paired passes and applies the requested scope.
// A nil slice denotes absent evidence. Parsers return a non-nil slice for clean reports.
func ScopeLibraries(all, prod []Library, scope string) ([]Library, error) {
	if prod == nil {
		return nil, errors.New("production evidence is missing")
	}
	if scope == "prod" {
		selected := slices.Clone(prod)
		for i := range selected {
			selected[i].Scope = "prod"
		}
		return selected, nil
	}
	if all == nil {
		return nil, errors.New("all-dependencies evidence is missing")
	}
	type key struct{ name, version string }
	keyOf := func(l Library) key {
		name := l.EvidenceName
		if name == "" {
			name = l.Name
		}
		return key{name, l.Version}
	}
	production := make(map[key]Library)
	for _, library := range prod {
		if library.Version == "" || slices.Contains(library.ObservedDev, true) {
			return nil, errors.New("production scope could not be established")
		}
		production[keyOf(library)] = library
	}

	selected := make([]Library, 0, len(all))
	for _, library := range all {
		if library.Version == "" {
			return nil, errors.New("scope requires known installed versions")
		}
		k := keyOf(library)
		prodLibrary, present := production[k]
		library.Scope = "dev"
		if present {
			library.Scope = "prod"
			for _, advisory := range prodLibrary.Advisories {
				if slices.Contains(advisory.ObservedDev, true) {
					return nil, errors.New("tool development flag disagrees with the production pass")
				}
				if !slices.ContainsFunc(library.Advisories, func(candidate Advisory) bool {
					return sameAdvisory(candidate, advisory)
				}) {
					return nil, errors.New("production advisory absent from all-dependencies evidence")
				}
			}
			delete(production, k)
		}
		if contradicts(library.ObservedDev, present) {
			return nil, errors.New("tool development flag disagrees with paired evidence")
		}
		for _, advisory := range library.Advisories {
			matched := present && slices.ContainsFunc(prodLibrary.Advisories, func(candidate Advisory) bool {
				return sameAdvisory(candidate, advisory)
			})
			if contradicts(advisory.ObservedDev, matched) {
				return nil, errors.New("tool development flag disagrees with paired advisory evidence")
			}
		}
		if scope == "all" || library.Scope == "dev" {
			selected = append(selected, library)
		}
	}
	if len(production) != 0 {
		return nil, errors.New("production library absent from all-dependencies evidence")
	}
	return selected, nil
}

func sameAdvisory(a, b Advisory) bool {
	return slices.ContainsFunc(a.IDs, func(id string) bool { return slices.Contains(b.IDs, id) })
}

func contradicts(observed []bool, production bool) bool {
	if production {
		// One package version can be installed in both production and development locations.
		return len(observed) > 0 && !slices.Contains(observed, false)
	}
	return slices.Contains(observed, false)
}
