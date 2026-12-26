package run

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/mavenproject"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
	"github.com/zazzcode/zazzles/internal/mavenlayout"
)

const (
	pomFile = "pom.xml"
	// mavenScan is the scanner's input. OSV-Scanner knows a CycloneDX document by the end of its name.
	mavenScan = "bom.cdx.json"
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
		if dirs[rel].files[pomFile] == nil || mavenlayout.BelowTarget(file) {
			continue
		}
		data, err := readPythonSource(target, file)
		if err != nil {
			p := project(rel, model.EcosystemMaven, "Java")
			fail(&p, "pom.xml is unreadable or nonregular")
			projects = append(projects, p)
			continue
		}
		files[file] = data
	}
	refused := map[string]string{}
	found, unread := mavenproject.Discover(files, refused)
	for added := true; added; {
		added = false
		for _, place := range unread {
			switch file, data, state := lookForPom(target, place); state {
			case inventory.Read:
				files[file], added = data, true
			case inventory.Unreadable:
				refused[place], added = file, true
			}
		}
		if added {
			found, unread = mavenproject.Discover(files, refused)
		}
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

// lookForPom reads the file at a place that a POM file names: the place itself or, in a directory, its
// pom.xml. It follows no link. Of something that it does not read, it returns the path.
func lookForPom(target *os.Root, place string) (file string, data []byte, state string) {
	at := ""
	for part := range strings.SplitSeq(place, "/") {
		at = path.Join(at, part)
		info, err := target.Lstat(filepath.FromSlash(at))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return "", nil, inventory.Absent
		case err != nil:
			return at, nil, inventory.Unreadable
		case info.IsDir():
			continue
		case at != place:
			return at, nil, inventory.Unreadable // A link, or a file where a directory is named.
		}
		data, err := readPythonSource(target, place)
		if err != nil {
			return place, nil, inventory.Unreadable
		}
		return place, data, inventory.Read
	}
	file = path.Join(place, pomFile)
	data, err := readPythonSource(target, file)
	switch {
	case errors.Is(err, fs.ErrNotExist) && strings.HasSuffix(place, ".xml"):
		return place, nil, inventory.Unreadable // A directory with the name of a file.
	case errors.Is(err, fs.ErrNotExist):
		return "", nil, inventory.Absent
	case err != nil:
		return file, nil, inventory.Unreadable
	}
	return file, data, inventory.Read
}

// MavenConfig reads the osv-scanner.toml beside a project's pom.xml. It is nil when there is none.
func MavenConfig(dir string) ([]byte, error) {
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

// CheckMavenTool checks OSV-Scanner for a Maven project, as for a Yarn project.
func CheckMavenTool(ctx context.Context, vars sysenv.Vars, target, dir string, timeout time.Duration) CheckedTool {
	tool := CheckedTool{name: OSVScanner, dir: dir, timeout: timeout, ecosystem: model.EcosystemMaven, vars: vars}
	return checkPythonTool(ctx, tool, target)
}

// AuditMaven runs OSV-Scanner on the CycloneDX document that Audit wrote from the inventory, in the
// scratch directory and with the environment of a Yarn run. config is the project's
// osv-scanner.toml, or nil.
func AuditMaven(ctx context.Context, tool CheckedTool, document, config []byte) Result {
	if !tool.Supports() || tool.name != OSVScanner || tool.ecosystem != model.EcosystemMaven {
		return Result{Exit: -1, Reason: "unsupported Maven audit invocation"}
	}
	snapshot := PythonInput{Name: mavenScan, Snapshot: document, validated: true}
	if config != nil {
		snapshot.Files = []PythonSource{{pythonConfig, config}}
	}
	return tool.pythonInvoke(ctx, &snapshot, nil)
}
