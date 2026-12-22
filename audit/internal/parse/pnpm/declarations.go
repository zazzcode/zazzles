package pnpm

import (
	"maps"
	"slices"

	"gopkg.in/yaml.v3"
)

// Declarations is what a pnpm lock's project document declares: each importer's specifiers
// by name, and the selectors of the lock's own overrides, sorted, with each selector's value.
// A value that is not a scalar is recorded as "".
type Declarations struct {
	Importers      map[string]map[string]string
	Overrides      []string
	OverrideValues map[string]string
}

// declaredDependency is one importer dependency: a v9 entry's specifier, or nothing for an
// older lock's plain version, whose specifier the importer's specifiers map records.
type declaredDependency struct {
	specifier string
	entry     bool
}

// UnmarshalYAML reads a mapping entry's specifier and accepts any other value without error.
func (d *declaredDependency) UnmarshalYAML(node *yaml.Node) error {
	var v struct {
		Specifier string `yaml:"specifier"`
	}
	if node.Kind == yaml.MappingNode && node.Decode(&v) == nil {
		d.specifier, d.entry = v.Specifier, true
	}
	return nil
}

type importerDeclarations struct {
	Dependencies map[string]declaredDependency `yaml:"dependencies"`
	Optional     map[string]declaredDependency `yaml:"optionalDependencies"`
	Development  map[string]declaredDependency `yaml:"devDependencies"`
	Specifiers   map[string]any                `yaml:"specifiers"`
}

// specs is the importer's specifiers by name: production over optional over development.
func (i importerDeclarations) specs() map[string]string {
	out := map[string]string{}
	for name, value := range i.Specifiers {
		spec, _ := value.(string)
		out[name] = spec
	}
	for _, group := range []map[string]declaredDependency{i.Development, i.Optional, i.Dependencies} {
		for name, dep := range group {
			if dep.entry {
				out[name] = dep.specifier
			} else {
				spec, _ := i.Specifiers[name].(string)
				out[name] = spec
			}
		}
	}
	return out
}

// LockDeclarations reads the declarations of a standalone or boot-prefixed pnpm lock. A lock
// without an importers mapping declares its root importer "." at the top level; a null
// importer is left out.
func LockDeclarations(data []byte) (Declarations, error) {
	docs, err := SelectLockDocuments(data)
	if err != nil {
		return Declarations{}, err
	}
	var lock struct {
		importerDeclarations `yaml:",inline"`
		Overrides            map[string]yaml.Node             `yaml:"overrides"`
		Importers            map[string]*importerDeclarations `yaml:"importers"`
	}
	if err := docs.Project.Decode(&lock); err != nil {
		return Declarations{}, err
	}
	d := Declarations{Importers: map[string]map[string]string{}, Overrides: slices.Sorted(maps.Keys(lock.Overrides)),
		OverrideValues: map[string]string{}}
	for selector, value := range lock.Overrides {
		if value.Kind == yaml.ScalarNode && value.Tag != "!!null" {
			d.OverrideValues[selector] = value.Value
		} else {
			d.OverrideValues[selector] = ""
		}
	}
	if lock.Importers == nil {
		d.Importers["."] = lock.specs()
	}
	for importer, i := range lock.Importers {
		if i != nil {
			d.Importers[importer] = i.specs()
		}
	}
	return d, nil
}
