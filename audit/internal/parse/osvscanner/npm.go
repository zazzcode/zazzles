package osvscanner

import (
	"errors"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

var npmRecords = dialect{ecosystem: "npm", rangeType: "SEMVER", versions: model.VersionsOf(model.EcosystemNPM)}

// NPMPackage is one row of OSV-Scanner's output for a Node lockfile scanned with --all-packages.
// A git dependency is a GIT row named by its repository URL and carrying its commit.
type NPMPackage struct {
	Name, Version, Ecosystem string
	Commit                   string
	Advisories               []model.Advisory // empty for a row without vulnerabilities
}

// ReadNPM reads OSV-Scanner JSON for one Node lockfile: every row, for the cross-check against
// the lockfile, and the advisories of each vulnerable row. Only a vulnerable row becomes a
// record, so only a vulnerable row must be a valid npm package with a semantic version, or a git
// dependency with its commit.
func ReadNPM(raw []byte) ([]NPMPackage, error) {
	found, ok := results(raw)
	if !ok {
		return nil, errors.New("invalid OSV-Scanner JSON: expected results for one Node lockfile")
	}
	rows := []NPMPackage{}
	records := map[string][]model.Advisory{}
	for _, result := range found {
		if result.Source.Type != "lockfile" || result.Packages == nil {
			return nil, errors.New("invalid OSV-Scanner lockfile result")
		}
		for _, f := range result.Packages {
			p := f.Package
			row := NPMPackage{Name: p.Name, Version: p.Version, Ecosystem: p.Ecosystem, Commit: p.Commit}
			if len(f.Vulnerabilities) > 0 {
				switch {
				case p.Ecosystem == "npm" && yarnlock.ValidName(p.Name) && model.IsVersion(p.Version):
				case p.Ecosystem == "GIT" && yarnlock.ValidCommit(p.Commit):
				default:
					return nil, errors.New("invalid OSV-Scanner npm package record")
				}
				advisories, err := npmRecords.advisories(f)
				if err != nil {
					return nil, err
				}
				row.Advisories = advisories
			}
			rows = append(rows, row)
			records[p.Name] = append(records[p.Name], row.Advisories...)
		}
	}
	for _, row := range rows {
		model.JoinToolRanges(row.Advisories, records[row.Name])
	}
	return rows, nil
}
