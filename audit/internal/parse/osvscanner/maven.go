package osvscanner

import (
	"errors"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

var mavenRecords = dialect{ecosystem: "Maven", rangeType: "ECOSYSTEM", otherRanges: true, versions: model.MavenVersions}

// MavenPackage is one row of OSV-Scanner's output for a CycloneDX document scanned with
// --all-packages.
type MavenPackage struct {
	Name, Version string           // Name is group:artifact
	Advisories    []model.Advisory // empty for a row without vulnerabilities
}

// ReadMaven reads OSV-Scanner JSON for the document that Audit wrote of a Maven project: every row,
// for the check of what was examined, and the advisories of each vulnerable one.
func ReadMaven(raw []byte) ([]MavenPackage, error) {
	found, ok := results(raw)
	if !ok {
		return nil, errors.New("invalid OSV-Scanner JSON: expected results for one SBOM")
	}
	rows := []MavenPackage{}
	records := map[string][]model.Advisory{}
	for _, result := range found {
		if result.Source.Type != "sbom" || result.Packages == nil {
			return nil, errors.New("invalid OSV-Scanner SBOM result")
		}
		for _, f := range result.Packages {
			group, artifact, ok := strings.Cut(f.Package.Name, ":")
			if f.Package.Ecosystem != mavenRecords.ecosystem || !ok || group == "" || artifact == "" || !mavenRecords.versions.Valid(f.Package.Version) {
				return nil, errors.New("invalid OSV-Scanner Maven package record")
			}
			advisories, err := mavenRecords.advisories(f)
			if err != nil {
				return nil, err
			}
			rows = append(rows, MavenPackage{f.Package.Name, f.Package.Version, advisories})
			records[f.Package.Name] = append(records[f.Package.Name], advisories...)
		}
	}
	for _, row := range rows {
		model.JoinToolRanges(row.Advisories, records[row.Name])
	}
	return rows, nil
}
