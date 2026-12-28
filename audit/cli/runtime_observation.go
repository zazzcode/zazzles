package cli

import (
	"cmp"
	"errors"
	"flag"
	"regexp"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/lifecycle"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// runtimeObservationSchema identifies a --runtime-evidence record: one measured runtime release
// of one project in one environment.
const runtimeObservationSchema = "zazzles.audit.runtime-observation/v1"

// runtimeObservationFlag names the flags a measured release comes from, as its declaration's
// field records them.
const (
	runtimeObservationFlag = "--runtime-evidence"
	phpObservationFlag     = "--php-runtime-evidence"
)

type runtimeObservationRecord struct {
	Schema      string `json:"schema"`
	Project     string `json:"project"`
	Environment string `json:"environment"`
	Runtime     string `json:"runtime"`
	Version     string `json:"version"`
}

func bindRuntimeObservations(fs *flag.FlagSet, paths *[]string) {
	fs.Func("runtime-evidence", "measured Node, Python, PHP or Java runtime release JSON (repeatable)", func(value string) error {
		if value == "" || len(*paths) == 100 {
			return errors.New("invalid runtime evidence file")
		}
		*paths = append(*paths, value)
		return nil
	})
}

// readRuntimeObservations reads each --runtime-evidence record with the path rules and size
// limit of --php-runtime-evidence, and adds the PHP release of each alias record. A record must
// name a recognized project of its runtime and an exact release; a project, runtime and
// environment may be measured once across both flags.
func readRuntimeObservations(paths []string, projects []model.Project, php []model.PHPRuntimeEvidence) ([]model.RuntimeObservation, error) {
	var observed []model.RuntimeObservation
	seen := map[[3]string]bool{}
	add := func(o model.RuntimeObservation) error {
		if lifecycle.VersionLine(o.Runtime, o.Version) == "" {
			return errors.New("runtime evidence release has no supported line key")
		}
		key := [3]string{o.Project, o.Runtime, o.Environment}
		if seen[key] {
			return errors.New("duplicate runtime evidence for project, runtime and environment")
		}
		seen[key] = true
		observed = append(observed, o)
		return nil
	}
	for _, record := range php {
		if record.PHP != "" {
			if err := add(model.RuntimeObservation{Project: record.Project, Environment: record.Environment, Runtime: "php",
				Version: record.PHP, Flag: phpObservationFlag, SHA256: record.SHA256}); err != nil {
				return nil, err
			}
		}
	}
	for _, source := range paths {
		data, err := readEvidenceRecord(source, "runtime evidence")
		if err != nil {
			return nil, err
		}
		var input runtimeObservationRecord
		if decodePlatform(data, &input) != nil || input.Schema != runtimeObservationSchema ||
			!platformEnvironment.MatchString(input.Environment) || !exactRelease(input.Runtime, input.Version) ||
			!slices.ContainsFunc(projects, func(p model.Project) bool {
				return p.Dir == input.Project && p.Status != "excluded" && model.RuntimeOfEcosystem(p.Ecosystem) == input.Runtime
			}) || input.Runtime == "" {
			return nil, errors.New("invalid runtime evidence values or project")
		}
		if err := add(model.RuntimeObservation{Project: input.Project, Environment: input.Environment, Runtime: input.Runtime,
			Version: input.Version, Flag: runtimeObservationFlag, SHA256: digest(data)}); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(observed, func(a, b model.RuntimeObservation) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Runtime, b.Runtime), cmp.Compare(a.Environment, b.Environment))
	})
	return observed, nil
}

// javaRelease bounds the text of a measured Java release to what a Java version is written with.
var javaRelease = regexp.MustCompile(`^[0-9A-Za-z._+-]{1,64}$`)

// exactRelease reports a measured release that names one release of its runtime: a semantic
// version, or for Java the version number that java -version prints, such as 17.0.9, 1.8.0_402 or
// 21+35, without a name that is not listed. The first
// release of a line has the line's own number, 25, so that is a release here.
func exactRelease(runtime, version string) bool {
	if runtime != "java" {
		return model.IsVersion(version)
	}
	line, _ := freshness.JavaLine(version)
	return line != "" && javaRelease.MatchString(version)
}

// projects lists the manifest's projects with the status --ecosystems gave them.
func (m manifest) projects() []model.Project {
	projects := make([]model.Project, 0, len(m.Projects))
	for _, p := range m.Projects {
		projects = append(projects, p.Project)
	}
	return projects
}
