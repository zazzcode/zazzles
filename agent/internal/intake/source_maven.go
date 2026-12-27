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

var mavenPass = passWords{tool: "OSV-Scanner"}

// What can keep Maven projects from being bound. The first two hold every file of a project, whatever the
// commit has.
const (
	noInventory       = "the run holds no inventory for the project"
	suppliedInventory = "the inventory was supplied to the run, so nothing binds it to the commit"
	notMatched        = "not matched"
	notSaved          = "not saved"
	tooManyFiles      = "there are too many Maven files to compare with the commit"
)

// mavenInventory is what the Agent reads of the inventory that Audit saved: where its packages come
// from, the paths that the run read or looked for, relative to the target, and whether a module has a
// package.
type mavenInventory struct {
	Level   string `json:"level"`
	Modules []struct {
		Path     string     `json:"path"` // relative to the project
		Manifest string     `json:"manifest"`
		SHA256   string     `json:"manifest_sha256"`
		Packages []struct{} `json:"packages"`
	} `json:"modules"`
	// Files are the paths that are no module's manifest, and FilesNotNamed counts those that no
	// inventory can hold.
	Files         []mavenFile `json:"files"`
	FilesNotNamed int         `json:"files_not_named"`
}

// mavenFile is a path that the run read or looked for. SHA256 is empty when the run holds no digest.
type mavenFile struct {
	Path   string `json:"path"`
	State  string `json:"state"`
	SHA256 string `json:"sha256"`
}

// The states of a path that can be compared with a commit. Every other one is held.
const (
	stateRead   = "read"
	stateAbsent = "absent"
)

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

// holds reports whether the commit has something other than a directory at a path.
func (s *committedSnapshot) holds(name string) bool {
	object := s.objects[name]
	return object.id != "" && object.kind != "tree"
}

// mavenFiles lists the committed pom.xml files from which Audit's discovery starts, and those that it
// takes for copies that a build wrote.
func (s *committedSnapshot) mavenFiles() (starts, copies []string) {
	for name := range s.objects {
		switch {
		case path.Base(name) != pomFile || !s.holds(name) || inventoryExcluded(path.Dir(name)):
		case mavenlayout.BelowTarget(name):
			copies = append(copies, name)
		default:
			starts = append(starts, name)
		}
	}
	slices.Sort(starts)
	slices.Sort(copies)
	return starts, copies
}

// mavenSources are the files that decided the packages of one project of the run.
type mavenSources struct {
	id     string
	pass   bool   // the run holds an inventory, and with it a pass or the reason why there is none
	held   string // why no file of the project can be bound, or ""
	config string // the scanner's configuration that the run used or the commit holds, or ""
	// others are the paths that are no module's file. One that neither the run nor the commit has is
	// left out: there is nothing to show.
	modules, others []mavenFile
	notNamed        int  // the paths that the run could not save
	otherConfig     bool // the run did not use the configuration that the commit holds
}

func (s *capture) mavenSources(root *os.Root, snapshot *committedSnapshot, id string) (mavenSources, error) {
	run, report := s.projects[id], s.reports[id]
	sources := mavenSources{id: id}
	// named adds a module that the run names by its directory only.
	named := func(member string) {
		name := path.Join(report.Dir, member, pomFile)
		if member == "." || snapshot.holds(name) {
			sources.modules = append(sources.modules, mavenFile{Path: name, State: stateRead})
		}
	}
	if run == nil || run.Inventory == nil {
		// The run ended before Audit resolved the project. It still names the directories.
		sources.held = noInventory
		for _, member := range slices.Compact(append([]string{"."}, report.Workspaces...)) {
			named(member)
		}
		return sources, nil
	}
	inventory, err := readMavenInventory(root, *run.Inventory)
	if err != nil {
		return sources, err
	}
	sources.pass, sources.notNamed = true, inventory.FilesNotNamed
	if inventory.Level != "resolved" {
		sources.held = suppliedInventory
	}
	for _, m := range inventory.Modules {
		if m.Manifest == "" {
			named(m.Path)
			continue
		}
		sources.modules = append(sources.modules, mavenFile{m.Manifest, stateRead, m.SHA256})
	}
	for _, f := range inventory.Files {
		if f.State != stateAbsent || !relativePath(f.Path) || snapshot.at(f.Path) != "" {
			sources.others = append(sources.others, f)
		}
	}
	if config := path.Join(report.Dir, scannerConfig); len(run.Sources) != 0 || snapshot.objects[config].id != "" {
		sources.config = config
	}
	return sources, nil
}

// reconcileMaven lists the Maven projects of the run and binds the files that each was resolved from.
// Which files belong to a project is what the run says, one list of paths with what was there; the Agent
// does not find it out again. It looks for a pom.xml itself only to name those that no list has.
//
// Which files form a project is decided by every pom.xml of the target: one that lists another makes it a
// module. The list of a project does not show that. So the projects are bound together or not at all: when
// each file of each project is as the commit has it, and the commit has no other start of a project, the
// commit forms the same projects. held
// reports that a committed pom.xml is in no project of the run, or that there are too many files.
func (d *CoverageDiagnostic) reconcileMaven(snapshot *committedSnapshot, saved *capture) (held bool, err error) {
	root, err := os.OpenRoot(bundleBase(saved.bundle.Directory))
	if err != nil {
		return false, err
	}
	defer root.Close()
	var projects []mavenSources
	used, listed := map[string]bool{}, map[string]bool{}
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
			used[file.Path], listed[file.Path] = true, true
		}
		if sources.notNamed > 0 {
			d.Reasons = append(d.Reasons, fmt.Sprintf("%s: %d of the paths that the run read or looked for cannot be saved, for example because of a colon, so nothing compares them with the commit", id, sources.notNamed))
		}
		if sources.config != "" {
			listed[sources.config] = true
		}
	}
	starts, copies := snapshot.mavenFiles()
	isUsed := func(name string) bool { return used[name] }
	outside := slices.DeleteFunc(starts, isUsed)
	if len(outside) != 0 {
		d.Reasons = append(d.Reasons, "a committed pom.xml is in no Maven project of the run: "+firstNames(outside))
	}
	if copies = slices.DeleteFunc(copies, isUsed); len(copies) != 0 {
		d.Reasons = append(d.Reasons, "a committed pom.xml below a directory named target is taken for a copy that a build wrote and starts no project: "+firstNames(copies))
	}
	for _, name := range outside {
		listed[name] = true
	}
	inputs := map[string]*diagnosticInput{}
	tooMany := len(listed) > diagnosticInputLimit
	if tooMany {
		d.Reasons = append(d.Reasons, fmt.Sprintf("%d Maven files are over the limit of %d diagnostic inputs, so none is listed or bound to the commit",
			len(listed), diagnosticInputLimit))
	} else if err := addMavenInputs(snapshot, inputs, projects, outside); err != nil {
		return false, err
	}
	raws := make([][]diagnosticRawSource, len(projects))
	for i, sources := range projects {
		if !sources.pass || tooMany {
			continue
		}
		d.takeInput(inputs, sources.config)
		raw, same, err := bindPassSources(snapshot, inputs, saved.reports[sources.id], saved.projects[sources.id].Sources)
		if err != nil {
			return false, err
		}
		raws[i], projects[i].otherConfig = raw, !same
	}
	bindMaven(snapshot, inputs, projects, raws)
	bound := !tooMany && unboundMaven(mavenSources{}, projects, inputs) == ""
	for i, sources := range projects {
		report := saved.reports[sources.id]
		project, err := diagnosticsForProject(report)
		if err != nil {
			return false, err
		}
		project.Expected = slices.ContainsFunc(sources.modules, func(m mavenFile) bool { return snapshot.holds(m.Path) })
		if sources.pass {
			words := mavenPass
			switch {
			case sources.held != "":
				words.unbound = sources.held
			case tooMany:
				words.unbound = tooManyFiles
			default:
				words.unbound = unboundMaven(sources, projects, inputs)
			}
			pass := saved.passDiagnostic(sources.id, path.Join(report.Dir, pomFile), "all", words, bound)
			pass.RawSources = raws[i]
			project.Passes = append(project.Passes, pass)
		}
		d.Projects = append(d.Projects, project)
	}
	d.Inputs = append(d.Inputs, orderedDiagnosticInputs(inputs)...)
	return tooMany || len(outside) != 0, nil
}

// unboundMaven names everything that keeps the Maven projects from being bound, in each list what belongs to
// the project first. It is "" when there is nothing. Only then they are bound, so no hold is without a cause.
func unboundMaven(project mavenSources, projects []mavenSources, inputs map[string]*diagnosticInput) string {
	own, compared, held := map[string]bool{project.config: true}, map[string]bool{}, map[string]bool{}
	for _, f := range slices.Concat(project.modules, project.others) {
		own[f.Path] = true
	}
	for _, p := range projects {
		named := compared
		if p.held != "" {
			named = held
		}
		for _, f := range slices.Concat(p.modules, p.others) {
			named[f.Path] = true
		}
	}
	causes := map[string][]string{}
	for name, in := range inputs {
		// Where only a project that is held as a whole names a file, the project is the cause.
		if in.Status != "bound" && (compared[name] || !held[name]) {
			causes[notMatched] = append(causes[notMatched], name)
		}
	}
	for _, p := range projects {
		if p.id == project.id {
			own[p.id] = true
		}
		if p.held != "" {
			causes[p.held] = append(causes[p.held], p.id)
		}
		if p.notNamed > 0 {
			causes[notSaved] = append(causes[notSaved], p.id)
		}
		if p.otherConfig && !slices.Contains(causes[notMatched], p.config) {
			causes[notMatched] = append(causes[notMatched], p.config)
		}
	}
	text := ""
	for _, cause := range []struct{ kind, words string }{
		{notMatched, "Not matched between the run and the committed revision: "},
		{noInventory, "Without an inventory in the run: "},
		{suppliedInventory, "With an inventory that was supplied to the run: "},
		{notSaved, "With a path that the run could not save: "},
	} {
		if names := causes[cause.kind]; len(names) != 0 {
			slices.SortFunc(names, func(a, b string) int {
				if own[a] != own[b] {
					return map[bool]int{true: -1, false: 1}[own[a]]
				}
				return strings.Compare(a, b)
			})
			text += ". " + cause.words + firstNames(names)
		}
	}
	if text != "" {
		text = "every pom.xml of the repository can decide which files form a project, so its Maven projects are bound together or not at all" + text
	}
	return text
}

// firstNames joins the first names of a list and counts the others.
func firstNames(names []string) string {
	const most = 5
	text := strings.Join(names[:min(most, len(names))], ", ")
	if more := len(names) - most; more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}

// takeInput moves a file that another ecosystem listed into the inputs of the Maven projects, so that
// it has one row. The row starts again when no project of that ecosystem owns it.
func (d *CoverageDiagnostic) takeInput(inputs map[string]*diagnosticInput, name string) {
	i := slices.IndexFunc(d.Inputs, func(in diagnosticInput) bool { return in.Path == name })
	if i < 0 {
		return
	}
	if row := d.Inputs[i]; row.ProjectID != "" {
		inputs[name] = &row
	}
	d.Inputs = slices.Delete(d.Inputs, i, i+1)
}

// addMavenInputs reads each file from the commit. The first to name a file gives its project and
// kind, so the modules of every project come before the other files.
func addMavenInputs(snapshot *committedSnapshot, inputs map[string]*diagnosticInput, projects []mavenSources, outside []string) error {
	add := func(kind string, files func(mavenSources) []mavenFile) error {
		for _, p := range projects {
			for _, f := range files(p) {
				known := inputs[f.Path] != nil
				if err := addDiagnosticInput(snapshot, inputs, p.id, f.Path, kind); err != nil {
					return err
				}
				if f.State == stateAbsent && !known {
					inputs[f.Path].Reasons = nil // bind gives the reason. A match is to have no file here.
				}
				if p.held != "" {
					holdDiagnosticInput(inputs[f.Path], p.held)
				}
			}
		}
		return nil
	}
	if err := add("manifest", func(p mavenSources) []mavenFile { return p.modules }); err != nil {
		return err
	}
	if err := add("included_source", func(p mavenSources) []mavenFile { return p.others }); err != nil {
		return err
	}
	for _, name := range outside {
		if err := addDiagnosticInput(snapshot, inputs, "", name, "manifest"); err != nil {
			return err
		}
		holdDiagnosticInput(inputs[name], "no Maven project of the run names this file")
	}
	return nil
}

// bindMaven compares each file with the committed one. Without an inventory there is nothing to compare. raws
// are the files that the scanner read, which bindPassSources has compared. Two projects can name one file.
// A match takes away that one of them has no inventory. A difference comes last, so that it stays.
func bindMaven(snapshot *committedSnapshot, inputs map[string]*diagnosticInput, projects []mavenSources, raws [][]diagnosticRawSource) {
	bind := func(in *diagnosticInput) { in.Status, in.Reasons = "bound", nil }
	for _, file := range slices.Concat(raws...) {
		if in := inputs[file.Path]; in.SHA256 == file.SHA256 {
			bind(in)
		}
	}
	differ := map[string][]string{} // the reasons by path
	for _, p := range projects {
		if p.held != "" {
			continue
		}
		for _, file := range slices.Concat(p.modules, p.others) {
			if reason, ok := file.compare(snapshot, inputs[file.Path]); ok {
				bind(inputs[file.Path])
			} else {
				differ[file.Path] = append(differ[file.Path], reason)
			}
		}
	}
	for name, reasons := range differ {
		for _, reason := range reasons {
			holdDiagnosticInput(inputs[name], reason)
		}
	}
}

// compare compares what the run found at a path with the commit, and gives the reason when they differ.
func (f mavenFile) compare(snapshot *committedSnapshot, in *diagnosticInput) (reason string, same bool) {
	switch {
	case !relativePath(f.Path):
		return "the path cannot be compared with the commit", false
	case f.State == stateAbsent:
		at := snapshot.at(f.Path)
		if at == f.Path || strings.HasPrefix(f.Path, at+"/") {
			return "the run found nothing here, and the commit holds something at " + at, false
		}
		return "the run found nothing here, and the commit holds " + at + ", which some disks can take for the same path or for a directory of it", false
	case f.State != stateRead:
		return "the run could not read this place, for example because of a link, so nothing can be compared with the commit", false
	case in.SHA256 == "": // The input says already that the commit has no such file.
		return "", false
	case f.SHA256 == "":
		return "the run holds no digest of the file", false
	case f.SHA256 != in.SHA256:
		return "raw Audit source SHA-256 differs from the committed blob", false
	}
	return "", true
}
