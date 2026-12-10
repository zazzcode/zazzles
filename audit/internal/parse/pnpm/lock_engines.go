package pnpm

import (
	"errors"
)

// LockEngines returns declared engines from the project document's packages.
func LockEngines(data []byte) (map[string]any, error) {
	type document struct {
		Packages map[string]struct {
			Engines any `yaml:"engines"`
		} `yaml:"packages"`
	}
	docs, err := SelectLockDocuments(data)
	if err != nil {
		return nil, err
	}
	var chosen document
	if err := docs.Project.Decode(&chosen); err != nil {
		return nil, errors.New("unrecognized pnpm lockfile")
	}
	engines := make(map[string]any, len(chosen.Packages))
	for key, row := range chosen.Packages {
		engines[key] = row.Engines
	}
	return engines, nil
}
