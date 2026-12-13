package cli

import (
	"cmp"
	"errors"
	"flag"
	"path/filepath"
	"slices"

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
	fs.Func("runtime-evidence", "measured Node, Python or PHP runtime release JSON (repeatable)", func(value string) error {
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
		abs, err := filepath.Abs(source)
		if err != nil {
			return nil, errors.New("invalid runtime evidence file")
		}
		parent, err := canonicalOutput(filepath.Dir(abs))
		if err != nil {
			return nil, errors.New("could not validate runtime evidence path")
		}
		data, err := boundedRawFile(parent, filepath.Base(abs), phpEvidenceLimit)
		if err != nil {
			return nil, errors.New("could not read runtime evidence")
		}
		var input runtimeObservationRecord
		if decodePlatform(data, &input) != nil || input.Schema != runtimeObservationSchema ||
			!platformEnvironment.MatchString(input.Environment) || !model.IsVersion(input.Version) ||
			!slices.ContainsFunc(projects, func(p model.Project) bool {
				return p.Dir == input.Project && p.Status != "excluded" && lifecycle.RuntimeOf(p.Ecosystem) == input.Runtime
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

// projects lists the manifest's projects with the status --ecosystems gave them.
func (m manifest) projects() []model.Project {
	projects := make([]model.Project, 0, len(m.Projects))
	for _, p := range m.Projects {
		projects = append(projects, p.Project)
	}
	return projects
}
