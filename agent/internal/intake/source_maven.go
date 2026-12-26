package intake

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/mavenlayout"
)

const pomFile = "pom.xml"

var mavenPass = passWords{"OSV-Scanner", "not every Maven file that the run read for the project could be bound to the committed revision"}

// mavenInventory is what the Agent reads of the inventory that Audit saved: the files that the run
// read, relative to the target, and whether a module has a package.
type mavenInventory struct {
	Modules []struct {
		Manifest string     `json:"manifest"`
		SHA256   string     `json:"manifest_sha256"`
		Packages []struct{} `json:"packages"`
	} `json:"modules"`
	// Files are no module's manifest: a local parent or an imported BOM.
	Files []mavenFile `json:"files"`
}

// mavenFile is a file that the run names. SHA256 is empty when the run holds no inventory.
type mavenFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// readMavenInventory reads a saved inventory. The replay validates the whole file.
func readMavenInventory(root *os.Root, ref evidence) (mavenInventory, error) {
	var inventory mavenInventory
	data, err := readPinned(root, ref.Path, ref.SHA256, findingsLimit)
	if err != nil {
		return inventory, err
	}
	if err := json.Unmarshal(data, &inventory); err != nil {
		return inventory, fmt.Errorf("%s: %w", ref.Path, err)
	}
	return inventory, nil
}

func (i mavenInventory) empty() bool {
	for _, m := range i.Modules {
		if len(m.Packages) != 0 {
			return false
		}
	}
	return true
}

// mavenFiles lists the committed pom.xml files from which Audit's discovery starts.
func (s *committedSnapshot) mavenFiles() []string {
	var files []string
	for name, object := range s.objects {
		if path.Base(name) == pomFile && object.kind != "tree" && !inventoryExcluded(path.Dir(name)) && !mavenlayout.BelowTarget(name) {
			files = append(files, name)
		}
	}
	slices.Sort(files)
	return files
}

// mavenSources are the files that the run names for one project: the modules, and the other files
// that decided its versions.
type mavenSources struct {
	id              string
	inventory       bool
	modules, others []mavenFile
}

func (s *capture) mavenSources(root *os.Root, snapshot *committedSnapshot, id string) (mavenSources, error) {
	run, report := s.projects[id], s.reports[id]
	sources := mavenSources{id: id}
	if run == nil || run.Inventory == nil {
		// The run ended before Audit resolved the project. It still names the directories.
		for _, member := range append([]string{"."}, report.Workspaces...) {
			name := path.Join(report.Dir, member, pomFile)
			if member == "." || snapshot.objects[name].id != "" {
				sources.modules = append(sources.modules, mavenFile{Path: name})
			}
		}
		return sources, nil
	}
	inventory, err := readMavenInventory(root, *run.Inventory)
	if err != nil {
		return sources, err
	}
	for _, m := range inventory.Modules {
		sources.modules = append(sources.modules, mavenFile{m.Manifest, m.SHA256})
	}
	sources.inventory, sources.others = true, inventory.Files
	return sources, nil
}

// reconcileMaven lists the Maven projects of the run and binds the files that each was resolved from.
// Which files belong to a project is what the run says; the Agent does not find it out again. held
// reports that a committed pom.xml is in no project of the run, or that there are too many files.
func (d *CoverageDiagnostic) reconcileMaven(snapshot *committedSnapshot, saved *capture) (held bool, err error) {
	root, err := os.OpenRoot(bundleBase(saved.bundle.Directory))
	if err != nil {
		return false, err
	}
	defer root.Close()
	var projects []mavenSources
	named := map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(saved.reports)) {
		if saved.reports[id].Ecosystem != "maven" {
			continue
		}
		sources, err := saved.mavenSources(root, snapshot, id)
		if err != nil {
			return false, err
		}
		projects = append(projects, sources)
		for _, file := range slices.Concat(sources.modules, sources.others) {
			named[file.Path] = true
		}
	}
	outside := slices.DeleteFunc(snapshot.mavenFiles(), func(name string) bool { return named[name] })
	if len(outside) != 0 {
		const most = 5
		names := strings.Join(outside[:min(most, len(outside))], ", ")
		if more := len(outside) - most; more > 0 {
			names += fmt.Sprintf(" and %d more", more)
		}
		d.Reasons = append(d.Reasons, "a committed pom.xml is in no Maven project of the run: "+names)
	}
	inputs := map[string]*diagnosticInput{}
	tooMany := len(named)+len(outside) > diagnosticInputLimit
	if tooMany {
		d.Reasons = append(d.Reasons, fmt.Sprintf("%d Maven files are over the limit of %d diagnostic inputs, so none is listed or bound to the commit",
			len(named)+len(outside), diagnosticInputLimit))
	} else if err := addMavenInputs(snapshot, inputs, projects, outside); err != nil {
		return false, err
	}
	for _, sources := range projects {
		project, err := diagnosticsForProject(saved.reports[sources.id])
		if err != nil {
			return false, err
		}
		project.Expected = slices.ContainsFunc(sources.modules, func(m mavenFile) bool { return snapshot.objects[m.Path].id != "" })
		if sources.inventory {
			bound := !tooMany && sources.bind(inputs)
			project.Passes = append(project.Passes, saved.passDiagnostic(sources.id, path.Join(saved.reports[sources.id].Dir, pomFile), "all", mavenPass, bound))
		}
		d.Projects = append(d.Projects, project)
	}
	d.Inputs = append(d.Inputs, orderedDiagnosticInputs(inputs)...)
	return tooMany || len(outside) != 0, nil
}

// addMavenInputs reads each file from the commit. The first to name a file gives its project and
// kind, so the modules of every project come before the other files.
func addMavenInputs(snapshot *committedSnapshot, inputs map[string]*diagnosticInput, projects []mavenSources, outside []string) error {
	for _, p := range projects {
		for _, m := range p.modules {
			if err := addDiagnosticInput(snapshot, inputs, p.id, m.Path, "manifest"); err != nil {
				return err
			}
			if !p.inventory {
				holdDiagnosticInput(inputs[m.Path], "the run holds no inventory for the project")
			}
		}
	}
	for _, p := range projects {
		for _, f := range p.others {
			if err := addDiagnosticInput(snapshot, inputs, p.id, f.Path, "included_source"); err != nil {
				return err
			}
		}
	}
	for _, name := range outside {
		if err := addDiagnosticInput(snapshot, inputs, "", name, "manifest"); err != nil {
			return err
		}
		holdDiagnosticInput(inputs[name], "no Maven project of the run names this file")
	}
	return nil
}

// bind compares each file with the committed one, and reports whether all are the same.
func (p mavenSources) bind(inputs map[string]*diagnosticInput) bool {
	bound := len(p.modules) != 0
	for _, file := range slices.Concat(p.modules, p.others) {
		switch in := inputs[file.Path]; in.SHA256 {
		case "":
			bound = false
		case file.SHA256:
			// Another project can name the same file and have no inventory. The bytes are proved here.
			in.Status, in.Reasons = "bound", nil
		default:
			holdDiagnosticInput(in, "raw Audit source SHA-256 differs from the committed blob")
			bound = false
		}
	}
	return bound
}
