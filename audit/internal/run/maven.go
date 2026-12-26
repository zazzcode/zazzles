package run

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/mavenproject"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

const (
	pomFile = "pom.xml"
	// inventoryScan is the scanner's input. OSV-Scanner knows a CycloneDX document by the end of its name.
	inventoryScan = "bom.cdx.json"
)

// MavenInput is what a run reads for a Maven project: its files, and every POM file of the target,
// because a parent or a module can be anywhere in it. The files are the copy that discovery read.
type MavenInput struct {
	Project mavenproject.Project
	Files   map[string][]byte
}

// collectMaven returns the Maven projects of the target and keeps their files for the run.
func collectMaven(root string, dirs map[string]*directory, order []string, result *Discovery) []model.Project {
	var projects []model.Project
	target, err := os.OpenRoot(root)
	if err != nil {
		return nil
	}
	defer target.Close()
	files := map[string][]byte{}
	for _, rel := range order {
		file := path.Join(rel, pomFile)
		if dirs[rel].files[pomFile] == nil {
			continue
		}
		if dirs[rel].supplied {
			projects = append(projects, project(rel, model.EcosystemMaven, "Java"))
		}
		if mavenproject.BelowTarget(file) {
			continue
		}
		data, err := readPythonSource(target, file)
		if err != nil {
			if dirs[rel].supplied {
				continue // The file is not needed.
			}
			p := project(rel, model.EcosystemMaven, "Java")
			fail(&p, "pom.xml is unreadable or nonregular")
			projects = append(projects, p)
			continue
		}
		files[file] = data
	}
	found, unread := mavenproject.Discover(files)
	for added := true; added; {
		added = false
		for _, file := range unread {
			if data, err := readPythonSource(target, file); err == nil {
				files[file], added = data, true
			}
		}
		if added {
			found, unread = mavenproject.Discover(files)
		}
	}
	found, lost := withoutSupplied(found, files, dirs)
	for _, m := range lost {
		p := project(m.Dir, model.EcosystemMaven, "Java")
		fail(&p, m.Failure)
		projects = append(projects, p)
	}
	for _, m := range found {
		p := project(m.Dir, model.EcosystemMaven, "Java")
		p.Workspaces = nil
		for _, member := range m.Members {
			p.Workspaces = append(p.Workspaces, member.Path)
		}
		if m.Failure != "" {
			fail(&p, model.CleanTextUnbounded(m.Failure))
		}
		projects = append(projects, p)
		result.Maven[m.Dir] = MavenInput{Project: m, Files: files}
	}
	return projects
}

// withoutSupplied takes the projects with a supplied inventory out of those that Audit resolves. A
// supplied inventory has one module, so the modules that only such a project lists are then projects
// of their own. lost are the modules that cannot be one, with the reason.
func withoutSupplied(found []mavenproject.Project, files map[string][]byte, dirs map[string]*directory) (rest, lost []mavenproject.Project) {
	supplied := func(dir string) bool { return dirs[dir] != nil && dirs[dir].supplied }
	listed := maps.Clone(files)
	var modules []mavenproject.Member
	for {
		again := false
		for _, m := range found {
			if supplied(m.Dir) {
				again = true
				delete(listed, m.File)
				modules = append(modules, m.Members[1:]...)
			}
		}
		if !again {
			break
		}
		found, _ = mavenproject.Discover(listed)
	}
	covered := map[string]bool{}
	for _, m := range found {
		for _, member := range m.Members {
			covered[member.File] = true
		}
	}
	for _, m := range modules {
		if dir := path.Dir(m.File); !covered[m.File] && !supplied(dir) {
			covered[m.File] = true
			lost = append(lost, mavenproject.Project{File: m.File, Dir: dir, Failure: "Only a project with a supplied inventory lists the module " +
				m.File + ", and Audit starts no project from such a file. It is not audited."})
		}
	}
	return found, lost
}

// InventoryConfig reads the osv-scanner.toml in the directory of a project with an inventory. It is
// nil when there is none.
func InventoryConfig(dir string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errors.New("project directory could not be opened")
	}
	defer root.Close()
	config, err := readPythonSource(root, pythonConfig)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, errors.New("osv-scanner.toml is unreadable or nonregular")
	}
	return config, nil
}

// CheckInventoryTool checks OSV-Scanner for a project with an inventory, as for a Yarn project.
func CheckInventoryTool(ctx context.Context, vars sysenv.Vars, ecosystem, target, dir string, timeout time.Duration) CheckedTool {
	tool := CheckedTool{name: OSVScanner, dir: dir, timeout: timeout, ecosystem: ecosystem, vars: vars}
	return checkPythonTool(ctx, tool, target)
}

// AuditInventory runs OSV-Scanner on the CycloneDX document that Audit wrote from the inventory, in the
// scratch directory and with the environment of a Yarn run. config is the project's
// osv-scanner.toml, or nil.
func AuditInventory(ctx context.Context, tool CheckedTool, document, config []byte) Result {
	if !tool.Supports() || tool.name != OSVScanner || !model.EcosystemOf(tool.ecosystem).Inventory {
		return Result{Exit: -1, Reason: "unsupported " + tool.kind() + " audit invocation"}
	}
	snapshot := PythonInput{Name: inventoryScan, Snapshot: document, validated: true}
	if config != nil {
		snapshot.Files = []PythonSource{{pythonConfig, config}}
	}
	return tool.pythonInvoke(ctx, &snapshot, nil)
}
