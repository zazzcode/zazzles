package pnpm

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"slices"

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
