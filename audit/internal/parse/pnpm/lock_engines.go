package pnpm

import (
	"bytes"
	"errors"
	"io"

	"gopkg.in/yaml.v3"
)

// LockEngines returns each locked package key's declared engines from a pnpm lockfile. Like the
// inventory reader it decodes every YAML document, so a lock that starts with an extra document
// is read from the document that holds the importers (or, failing that, the packages).
func LockEngines(data []byte) (map[string]any, error) {
	type document struct {
		Importers map[string]any `yaml:"importers"`
		Packages  map[string]struct {
			Engines any `yaml:"engines"`
		} `yaml:"packages"`
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var chosen document
	for {
		var doc document
		err := decoder.Decode(&doc)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, errors.New("unrecognized pnpm lockfile")
		}
		if doc.Importers != nil || chosen.Importers == nil && doc.Packages != nil {
			chosen = doc
		}
	}
	engines := make(map[string]any, len(chosen.Packages))
	for key, row := range chosen.Packages {
		engines[key] = row.Engines
	}
	return engines, nil
}
