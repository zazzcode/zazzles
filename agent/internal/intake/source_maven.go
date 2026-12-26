package intake

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
)

const pomFile = "pom.xml"

const mavenUnverified = "Audit resolves Maven versions itself, from the pom.xml files that it read; the build's own resolution, its profiles and settings, " +
	"repositories other than Maven Central, and a local parent that is not a module of the same project are unverified"

var mavenPass = passWords{"OSV-Scanner", "not every pom.xml of the project could be bound to the committed revision"}

// mavenModule is what the Agent reads of a module in the inventory that Audit saved: the file that
// the run read, relative to the target.
type mavenModule struct {
	Manifest string `json:"manifest"`
	SHA256   string `json:"manifest_sha256"`
}

// mavenFiles lists the committed pom.xml files.
func (s *committedSnapshot) mavenFiles() []string {
	var files []string
	for name, object := range s.objects {
		if path.Base(name) == pomFile && object.kind != "tree" && !inventoryExcluded(path.Dir(name)) {
			files = append(files, name)
		}
	}
	slices.Sort(files)
	return files
}

// reconcileMaven lists the Maven projects of the run and binds the files that each was resolved from.
// Which files belong to a project is what the run says; the Agent does not find it out again.
func (d *CoverageDiagnostic) reconcileMaven(snapshot *committedSnapshot, saved *capture) error {
	inputs := map[string]*diagnosticInput{}
	found := false
	for _, id := range slices.Sorted(maps.Keys(saved.reports)) {
		if saved.reports[id].Ecosystem != "maven" {
			continue
		}
		found = true
		project, err := d.mavenProjectDiagnostic(snapshot, inputs, saved, id)
		if err != nil {
			return err
		}
		d.Projects = append(d.Projects, project)
	}
	if found {
		d.Reasons = append(d.Reasons, mavenUnverified)
	}
	var outside []string
	for _, name := range snapshot.mavenFiles() {
		if inputs[name] != nil {
			continue
		}
		if err := addDiagnosticInput(snapshot, inputs, "", name, "manifest"); err != nil {
			return err
		}
		holdDiagnosticInput(inputs[name], "no Maven project of the run names this file")
		outside = append(outside, name)
	}
	if len(outside) != 0 {
		const most = 5
		names := strings.Join(outside[:min(most, len(outside))], ", ")
		if more := len(outside) - most; more > 0 {
			names += fmt.Sprintf(" and %d more, listed as held inputs", more)
		}
		d.Reasons = append(d.Reasons, "a committed pom.xml is in no Maven project of the run: "+names)
	}
	d.Inputs = append(d.Inputs, orderedDiagnosticInputs(inputs)...)
	return nil
}

func (d *CoverageDiagnostic) mavenProjectDiagnostic(snapshot *committedSnapshot, inputs map[string]*diagnosticInput, saved *capture, id string) (diagnosticProject, error) {
	run, report := saved.projects[id], saved.reports[id]
	project, err := diagnosticsForProject(report)
	if err != nil {
		return diagnosticProject{}, err
	}
	add := func(name string) (*diagnosticInput, error) {
		err := addDiagnosticInput(snapshot, inputs, id, name, "manifest")
		project.Expected = project.Expected || snapshot.objects[name].id != ""
		return inputs[name], err
	}
	if run == nil || run.Inventory == nil {
		// The run ended before Audit resolved the project. It still names the directories.
		for _, member := range append([]string{"."}, report.Workspaces...) {
			name := path.Join(report.Dir, member, pomFile)
			if member != "." && snapshot.objects[name].id == "" {
				continue
			}
			in, err := add(name)
			if err != nil {
				return diagnosticProject{}, err
			}
			if in.Status != "bound" {
				holdDiagnosticInput(in, "the run holds no inventory for the project")
			}
		}
		return project, nil
	}
	modules, err := mavenModules(saved.bundle, *run.Inventory)
	if err != nil {
		return diagnosticProject{}, err
	}
	bound := len(modules) != 0
	for _, module := range modules {
		in, err := add(module.Manifest)
		if err != nil {
			return diagnosticProject{}, err
		}
		switch in.SHA256 {
		case "":
			bound = false
		case module.SHA256:
			// Another project can hold the same file and have no inventory. The bytes are proved here.
			in.Status, in.Reasons = "bound", nil
		default:
			holdDiagnosticInput(in, "raw Audit source SHA-256 differs from the committed blob")
			bound = false
		}
	}
	project.Passes = append(project.Passes, passDiagnostic(path.Join(report.Dir, pomFile), "all", d.CaptureMode, mavenPass, bound, run, report))
	return project, nil
}

// mavenModules reads the modules of a saved inventory. The replay has validated the whole file.
func mavenModules(bundle Bundle, ref evidence) ([]mavenModule, error) {
	root, err := os.OpenRoot(bundleBase(bundle.Directory))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	data, err := readPinned(root, ref.Path, ref.SHA256, findingsLimit)
	if err != nil {
		return nil, err
	}
	var inventory struct {
		Modules []mavenModule `json:"modules"`
	}
	if err := json.Unmarshal(data, &inventory); err != nil {
		return nil, fmt.Errorf("%s: %w", ref.Path, err)
	}
	return inventory.Modules, nil
}
