// Package run discovers targets and invokes the supported package managers.
package run

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
)

var skippedDirs = []string{".zazzles", "node_modules", "vendor", ".git", ".venv", "venv", "site-packages", ".next", ".nuxt", ".svelte-kit", ".turbo", ".cache", "dist", "build", "out", "coverage"}

// EcosystemKnown reports whether the repository walker recognizes the ecosystem.
func EcosystemKnown(s string) bool { return model.AuditEcosystemKnown(s) }

// LockName returns the lockfile name for a supported audit tool.
func LockName(tool string) string { return model.ToolLockName(tool) }

// Discovery contains the project inventory and any incomplete coverage from the walk.
type Discovery struct {
	Projects []model.Project
	Limits   []string
	Partial  bool
	Python   map[string]PythonPlan
	// Maven holds what a run reads for each Maven project, by directory.
	Maven map[string]MavenInput
	// MemberLocks lists the workspace member lockfiles the walk excludes, one per member limit.
	MemberLocks []MemberLock
}

// MemberLock is a workspace member lockfile discovery does not audit, because the package
// manager resolves the member through its owner's lockfile. Paths are target-relative.
type MemberLock struct {
	Owner  string
	Member string
	Path   string
}

type directory struct {
	relative     string
	files        map[string]fs.DirEntry
	manifest     manifest
	badJSON      bool
	composerName string
	// supplied is set when the owner supplied an inventory for a JVM project in this directory.
	supplied bool
}

type manifest struct {
	Name       string          `json:"name"`
	Pin        string          `json:"packageManager"`
	Workspaces json.RawMessage `json:"workspaces"`
	Deps       json.RawMessage `json:"dependencies"`
	Dev        json.RawMessage `json:"devDependencies"`
	Optional   json.RawMessage `json:"optionalDependencies"`
	Peer       json.RawMessage `json:"peerDependencies"`
}

func (m manifest) hasDeps() bool {
	return m.Deps != nil || m.Dev != nil || m.Optional != nil || m.Peer != nil
}

// The limits that explain an incomplete discovery: one for directories it could not read, which it
// does not name, and two that name the project they belong to.
const (
	limitUnread         = "repository discovery incomplete: could not read all directories"
	limitWorkspace      = "workspace discovery incomplete"
	limitMemberLockfile = "keeps its own lockfile"
)

// DiscoveryGapsNamed reports whether the limits of a run with an incomplete discovery name every
// part it missed.
func DiscoveryGapsNamed(limits []string) bool {
	named := slices.ContainsFunc(limits, func(s string) bool {
		return strings.HasSuffix(s, "): "+limitWorkspace) || strings.Contains(s, " "+limitMemberLockfile+" ")
	})
	return named && !slices.Contains(limits, limitUnread)
}

// Detect walks the target once, excluding the validated destination when it is nested. supplied are
// the directories, relative to the target, for which the owner supplied an inventory. A directory
// among them that holds a build file of the JVM is a project of its own, whatever that file says.
func Detect(root, output string, supplied ...string) Discovery {
	result := Discovery{Projects: []model.Project{}, Limits: []string{}, Python: map[string]PythonPlan{}, Maven: map[string]MavenInput{}}
	dirs := map[string]*directory{}
	var order []string
	skips := 0
	err := filepath.WalkDir(root, func(abs string, entry fs.DirEntry, err error) error {
		if err != nil {
			result.Partial = true
			return nil
		}
		relative, err := filepath.Rel(root, abs)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if entry.IsDir() {
			if relative != "." && (abs == output || relative == ".zazzles/ephemeral" || slices.Contains(skippedDirs, entry.Name())) {
				skips++
				return filepath.SkipDir
			}
			dirs[relative] = &directory{relative: relative, files: map[string]fs.DirEntry{}, supplied: slices.Contains(supplied, relative)}
			order = append(order, relative)
			return nil
		}
		dir := dirs[path.Dir(relative)]
		if dir != nil {
			dir.files[entry.Name()] = entry
		}
		return nil
	})
	result.Partial = result.Partial || err != nil
	if result.Partial {
		result.Limits = append(result.Limits, limitUnread)
	}
	if skips > 0 {
		result.Limits = append(result.Limits, "repository discovery skipped "+strconv.Itoa(skips)+" build, cache, metadata or output directories")
	}
	slices.Sort(order)
	// The root comes first, as every other directory follows its parent: a name such as "-x" or
	// "(group)" sorts before "." and would otherwise be visited before its owner claims it.
	if i := slices.Index(order, "."); i > 0 {
		order = slices.Concat([]string{"."}, order[:i], order[i+1:])
	}
	for _, rel := range order {
		d := dirs[rel]
		if d.regular("composer.json") {
			var named struct{ Name string }
			data, err := ReadRegular(filepath.Join(root, rel, "composer.json"))
			if err == nil && json.Unmarshal(data, &named) == nil {
				d.composerName = model.CleanText(named.Name)
			}
		}
		if d.regular("package.json") {
			data, err := os.ReadFile(filepath.Join(root, rel, "package.json"))
			d.badJSON = err != nil || json.Unmarshal(data, &d.manifest) != nil || string(data) == "null"
		}
	}
	collect(root, dirs, order, &result)
	return result
}

// IsProjectRoot checks a proposed output directory before excluding it from discovery.
func IsProjectRoot(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	d := directory{relative: ".", files: map[string]fs.DirEntry{}}
	for _, entry := range entries {
		if !entry.IsDir() {
			d.files[entry.Name()] = entry
		}
	}
	if data, err := ReadRegular(filepath.Join(dir, "package.json")); err == nil {
		d.badJSON = json.Unmarshal(data, &d.manifest) != nil
	}
	_, node := detectNode(&d)
	return node || d.files[pomFile] != nil || pythonCandidates(&d) || len(otherProjects(&d)) > 0
}

func collect(root string, dirs map[string]*directory, order []string, result *Discovery) {
	projectList := collectPython(root, dirs, order, result)
	projectList = append(projectList, collectMaven(root, dirs, order, result)...)
	owners := make(map[string]int)
	// locals holds the local packages an owner's lockfile installs: part of that owner's project.
	locals := make(map[string]bool)
	var candidates []string
	for _, rel := range order {
		if dirs[rel].files["package.json"] != nil {
			candidates = append(candidates, rel)
		}
	}
	for _, rel := range order {
		d := dirs[rel]
		node, hasNode := detectNode(d)
		if hasNode {
			if owner, member := owners[rel]; member {
				memberLockfile(result, &projectList[owner], rel, d)
			} else if !locals[rel] {
				members, err := workspaceMembers(root, d, candidates, node.Ecosystem)
				if err != nil {
					members = []string{"."}
					if node.Status != "unsupported" {
						fail(&node, err.Error())
						result.Partial = true
						result.Limits = append(result.Limits, rel+" ("+node.Ecosystem+"): "+limitWorkspace)
					}
				}
				for _, member := range members {
					if member == "." {
						continue
					}
					full := path.Join(rel, member)
					if _, claimed := owners[full]; claimed {
						fail(&node, "workspace member has multiple owners")
					}
					owners[full] = len(projectList)
					if dirs[full] != nil && dirs[full].regular("tsconfig.json") {
						node.Language = "TypeScript"
					}
				}
				node.Workspaces = members
				// A local package that keeps a lockfile of its own stays its own project.
				for _, local := range localPackages(root, node) {
					full := path.Join(rel, local)
					if _, member := owners[full]; !member && dirs[full] != nil && len(dirs[full].nodeLocks()) == 0 {
						locals[full] = true
					}
				}
				projectList = append(projectList, node)
			}
		}
		projectList = append(projectList, otherProjects(d)...)
	}
	slices.SortFunc(projectList, func(a, b model.Project) int {
		if n := strings.Compare(a.Dir, b.Dir); n != 0 {
			return n
		}
		return strings.Compare(a.Ecosystem, b.Ecosystem)
	})
	result.Projects = projectList
}

func (d *directory) regular(name string) bool {
	file := d.files[name]
	return file != nil && file.Type().IsRegular()
}

// memberLockfile handles a claimed workspace member that keeps Node lockfiles of its own. The
// package manager resolves the member through its owner's lockfile, so the owner stays audited
// and each member lockfile becomes a named, unaudited limit that keeps the run incomplete.
// Without an owner lockfile the member's lockfile is the only resolution: the owner fails.
func memberLockfile(result *Discovery, owner *model.Project, rel string, d *directory) {
	locks := d.nodeLocks()
	if len(locks) > 0 && owner.Status == "no_lockfile" {
		fail(owner, "workspace member has its own Node lockfile and the workspace root has none")
		return
	}
	name := rel
	if owner.Dir != "." {
		name = strings.TrimPrefix(rel, owner.Dir+"/")
	}
	for _, lock := range locks {
		result.Partial = true
		result.Limits = append(result.Limits, fmt.Sprintf("%s (%s): workspace member %s "+limitMemberLockfile+" %s; it is not audited",
			owner.Dir, owner.Ecosystem, name, path.Join(name, lock)))
		result.MemberLocks = append(result.MemberLocks, MemberLock{Owner: owner.Dir, Member: rel, Path: path.Join(rel, lock)})
	}
}

// nodeLocks lists the Node lockfiles present in the directory, in nodeLockNames order.
func (d *directory) nodeLocks() []string {
	var locks []string
	for _, name := range nodeLockNames {
		if d.files[name] != nil {
			locks = append(locks, name)
		}
	}
	return locks
}

// nodeLockNames lists the Node lockfile names in precedence order. bun.lockb is the binary
// lockfile of Bun before 1.2; it marks a Bun project and its content is never parsed. A member's
// bun.lockb, like any member lockfile, is recorded by size and digest only.
var nodeLockNames = []string{"package-lock.json", "pnpm-lock.yaml", "yarn.lock", "bun.lock", "bun.lockb"}

// nodeLockManager names the package manager whose lockfile has this name.
func nodeLockManager(name string) string {
	if name == "bun.lock" || name == "bun.lockb" {
		return "bun"
	}
	return model.NodeLockEcosystem(name)
}

func detectNode(d *directory) (model.Project, bool) {
	pinsManager, _, _ := strings.Cut(d.manifest.Pin, "@")
	locks := d.nodeLocks()
	// A Bun 1.2 migration keeps bun.lockb beside bun.lock: lockfiles compete only when they
	// belong to different managers.
	managers := map[string]bool{}
	regular := true
	for _, name := range locks {
		managers[nodeLockManager(name)] = true
		regular = regular && d.regular(name)
	}

	if len(locks) == 0 && !d.manifest.hasDeps() && d.manifest.Workspaces == nil &&
		d.files["pnpm-workspace.yaml"] == nil && !d.regular(".yarnrc.yml") && !d.badJSON &&
		(d.files["package.json"] == nil || d.regular("package.json")) {
		return model.Project{}, false
	}
	manager := pinsManager
	if manager == "" && d.files["pnpm-workspace.yaml"] != nil {
		manager = "pnpm"
	}
	if manager == "" && d.regular(".yarnrc.yml") {
		manager = model.EcosystemYarn
	}
	if manager == "" {
		manager = "npm"
	}
	if len(locks) > 0 {
		manager = nodeLockManager(locks[0])
	}
	language := "JavaScript"
	if d.regular("tsconfig.json") {
		language = "TypeScript"
	}
	p := project(d.relative, manager, language)
	if name := model.CleanText(d.manifest.Name); name != "" {
		p.Name = name
	}
	p.Tool.Pinned = model.CleanText(d.manifest.Pin)
	switch {
	case len(managers) > 1:
		fail(&p, "competing Node lockfiles: "+strings.Join(locks, ", "))
	case len(managers) == 1 && pinsManager != "" && pinsManager != manager:
		fail(&p, "packageManager conflicts with "+locks[0])
	case len(managers) == 1 && !regular,
		d.files["package.json"] != nil && !d.regular("package.json"),
		d.files["pnpm-workspace.yaml"] != nil && !d.regular("pnpm-workspace.yaml"):
		p.Status, p.Reason = "unsupported", "symlinked or nonregular project input"
	case d.badJSON:
		fail(&p, "package.json is unreadable or malformed")
	case manager == "bun":
		p.Status, p.Reason = "unsupported", "Bun is not supported yet"
	case model.NodeLockName(manager) == "":
		p.Status, p.Reason = "unsupported", "unsupported pinned package manager"
	case len(locks) == 0:
		p.Status, p.Reason = "no_lockfile", "missing "+model.NodeLockName(manager)+"; "+LockfileHint(manager)
	default:
		p.Lockfile = &model.File{Path: path.Join(d.relative, locks[0])}
	}
	return p, true
}

func fail(p *model.Project, reason string) {
	if p.Status != "failed" {
		p.Status, p.Reason = "failed", reason
	}
}

func project(dir, ecosystem, language string) model.Project {
	var tool model.Tool
	// The inputs of a Python project decide which of its tools runs.
	if tools := model.EcosystemOf(ecosystem).Tools; len(tools) == 1 {
		tool.Name = tools[0]
	}
	p := model.Project{Dir: dir, Name: dir, Language: language, Ecosystem: ecosystem,
		Workspaces: []string{"."}, Tool: tool, Inputs: []model.Input{}, Libraries: []model.Library{}}
	if ecosystem == model.EcosystemYarn {
		p.ScopeRule = yarn.ScopeRule
	}
	return p
}

func otherProjects(d *directory) []model.Project {
	found := map[string]bool{}
	for f := range d.files {
		switch {
		case f == "composer.json", f == "composer.lock":
			found["php"] = true
		case f == "go.mod":
			found["go"] = true
		case f == "Cargo.toml":
			found["rust"] = true
		case f == "Gemfile":
			found["ruby"] = true
		case f == "build.gradle", f == "build.gradle.kts":
			// A pom.xml beside them makes the directory a Maven project or a member of one.
			switch {
			case d.files[pomFile] != nil:
			case d.supplied:
				found[model.EcosystemGradle] = true
			default:
				found["jvm"] = true
			}
		case strings.HasSuffix(f, ".csproj"):
			found["dotnet"] = true
		}
	}
	languages := map[string]string{"php": "PHP", "go": "Go", "rust": "Rust", "ruby": "Ruby", "jvm": "JVM", model.EcosystemGradle: "Java", "dotnet": ".NET"}
	var projects []model.Project
	for ecosystem := range found {
		p := project(d.relative, ecosystem, languages[ecosystem])
		p.Status = "unsupported"
		switch ecosystem {
		case model.EcosystemGradle:
			p.Status = ""
		case "php":
			p.Tool.Name = Composer
			if d.composerName != "" {
				p.Name = d.composerName
			}
			switch {
			case d.files["composer.lock"] == nil:
				p.Status, p.Reason = "no_lockfile", "missing composer.lock"
			case !d.regular("composer.lock") || !d.regular("composer.json"):
				p.Reason = "Composer audit requires regular composer.json and composer.lock files"
			default:
				p.Status = ""
				p.Lockfile = &model.File{Path: path.Join(d.relative, "composer.lock")}
			}
		default:
			p.Reason = "unsupported ecosystem: " + ecosystem
		}
		projects = append(projects, p)
	}
	return projects
}
