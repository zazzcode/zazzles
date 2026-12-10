package pnpm

import (
	"github.com/zazzcode/zazzles/audit/internal/model"
	"gopkg.in/yaml.v3"
)

// BootOnly reports the package versions confined to the package manager document.
func (d LockDocuments) BootOnly() (map[string]bool, error) {
	if d.Boot == nil {
		return nil, nil
	}
	boot, err := lockedVersions(d.Boot)
	if err != nil {
		return nil, err
	}
	project, err := lockedVersions(d.Project)
	if err != nil {
		return nil, err
	}
	for key := range project {
		delete(boot, key)
	}
	return boot, nil
}

func lockedVersions(doc *yaml.Node) (map[string]bool, error) {
	var lock struct {
		Packages  map[string]yaml.Node
		Snapshots map[string]yaml.Node
	}
	if doc.Decode(&lock) != nil {
		return nil, lockDocumentsError("invalid packages or snapshots")
	}
	versions := map[string]bool{}
	for _, rows := range []map[string]yaml.Node{lock.Packages, lock.Snapshots} {
		for raw := range rows {
			_, _, key, _ := registryReference("", raw)
			if key != "" {
				versions[key] = true
			}
		}
	}
	return versions, nil
}

// OmitBootLibraries removes advisories whose findings are confined to pnpm's own packages.
func OmitBootLibraries(libraries []model.Library, bootOnly map[string]bool, advisories map[string]bool) []model.Library {
	project := libraries[:0]
	for _, library := range libraries {
		if bootOnly[library.Name+"@"+library.Version] {
			for _, advisory := range library.Advisories {
				advisories[advisory.ID()] = true
			}
		} else {
			project = append(project, library)
		}
	}
	return project
}
