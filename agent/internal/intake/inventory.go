package intake

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os/exec"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/internal/nodelocal"
	"github.com/zazzcode/zazzles/internal/yarnlock"
	"gopkg.in/yaml.v3"
)

type gitFile struct{ id string }

type nodeManifest struct {
	Manager    string          `json:"packageManager"`
	Workspaces json.RawMessage `json:"workspaces"`
	Prod       json.RawMessage `json:"dependencies"`
	Dev        json.RawMessage `json:"devDependencies"`
	Optional   json.RawMessage `json:"optionalDependencies"`
	Peer       json.RawMessage `json:"peerDependencies"`
}

const (
	npmLock  = "package-lock.json"
	pnpmLock = "pnpm-lock.yaml"
	yarnLock = "yarn.lock"
)

// nodeManager is what the intake knows of a Node package manager it binds: its lockfile, the
// detector Audit runs for it and the scope of the one pass that detector saves when it has no
// production mode ("" when it saves one pass per scope). Audit keeps the same table in its own
// helpers (Audit 06 D-2), which this module cannot import.
type nodeManager struct {
	lock, tool, onePass string
}

var nodeManagers = map[string]nodeManager{
	"npm":  {lock: npmLock, tool: "npm"},
	"pnpm": {lock: pnpmLock, tool: "pnpm"},
	// Audit runs OSV-Scanner for Yarn and computes scope from the manifests (Audit 06 D-6).
	"yarn": {lock: yarnLock, tool: "osv-scanner", onePass: "all"},
}

// OnePassScope is the scope of the one detector pass Audit saves for a manager whose detector
// has no production mode, "" for a manager with one pass per scope: "all" for Yarn. That pass
// serves every scope, in intake and in the comparison.
func OnePassScope(manager string) string { return nodeManagers[manager].onePass }

// lockManager returns the manager whose lockfile has this name, or "" for none.
func lockManager(lock string) string {
	for manager, m := range nodeManagers {
		if m.lock == lock {
			return manager
		}
	}
	return ""
}

var errMultiplePnpmLockDocuments = errors.New("multiple pnpm lock documents are unsupported by automatic inventory")

func (n nodeManifest) isProject() bool {
	return n.Workspaces != nil || n.Prod != nil || n.Dev != nil || n.Optional != nil || n.Peer != nil
}

// Inventory reads the committed Git tree at revision, including lock contents and workspace
// membership, using no files from the current checkout. Its automatic scope is npm, pnpm and
// Yarn.
func Inventory(repository, revision string) (string, []Project, error) {
	return newSnapshot(repository).inventory(revision)
}

// A snapshot lives for a single Inventory or Bind call. Keep tree entries for
// mode checks even when two paths share the same immutable blob.
type committedSnapshot struct {
	read    func(limit int, args ...string) ([]byte, error)
	objects map[string]gitTreeObject
	blobs   map[string]committedBlob
	size    int
}

type committedBlob struct {
	data   []byte
	sha256 string
}

func newSnapshot(repository string) *committedSnapshot {
	return &committedSnapshot{
		read: func(limit int, args ...string) ([]byte, error) {
			return gitRead(repository, limit, args...)
		},
		objects: make(map[string]gitTreeObject),
		blobs:   make(map[string]committedBlob),
	}
}

func (s *committedSnapshot) blob(id string, limit int) (committedBlob, error) {
	if b, ok := s.blobs[id]; ok {
		if len(b.data) > limit {
			return committedBlob{}, fmt.Errorf("committed blob exceeds %d bytes", limit)
		}
		return b, nil
	}
	data, err := s.read(min(limit, snapshotLimit-s.size), "cat-file", "blob", id)
	if err != nil {
		return committedBlob{}, err
	}
	b := committedBlob{data: data, sha256: digest(data)}
	s.blobs[id] = b
	s.size += len(data)
	return b, nil
}

func (s *committedSnapshot) revisionTree(revision string) (string, []byte, error) {
	if !gitHex(revision) {
		return "", nil, fmt.Errorf("inventory requires a repository and a full Git revision")
	}
	commit, err := s.read(128, "rev-parse", "--verify", revision+"^{commit}")
	if err != nil {
		return "", nil, err
	}
	if strings.TrimSpace(string(commit)) != revision {
		return "", nil, fmt.Errorf("inventory revision must identify a commit")
	}
	tree, err := s.read(128, "rev-parse", "--verify", revision+"^{tree}")
	if err != nil {
		return "", nil, err
	}
	treeID := strings.TrimSpace(string(tree))
	if !gitHex(treeID) {
		return "", nil, fmt.Errorf("Git returned an invalid tree ID")
	}
	list, err := s.read(manifestLimit, "ls-tree", "-r", "-t", "-z", "--full-tree", treeID)
	if err != nil {
		return "", nil, err
	}
	return treeID, list, nil
}

func (s *committedSnapshot) inventory(revision string) (string, []Project, error) {
	treeID, list, err := s.revisionTree(revision)
	if err != nil {
		return "", nil, err
	}
	files, err := s.inventoryFiles(list)
	if err != nil {
		return "", nil, err
	}
	projects, err := s.nodeProjects(files)
	if err != nil {
		return "", nil, err
	}
	if len(projects) == 0 {
		return "", nil, fmt.Errorf("Git revision has no supported locked npm, pnpm or Yarn project")
	}
	return treeID, projects, nil
}

func (s *committedSnapshot) indexTree(list []byte) error {
	for row := range bytes.SplitSeq(bytes.TrimSuffix(list, []byte{0}), []byte{0}) {
		if len(row) == 0 {
			continue
		}
		meta, rawName, ok := bytes.Cut(row, []byte{'\t'})
		fields := strings.Fields(string(meta))
		name := string(rawName)
		if !ok || len(fields) != 3 || !gitHex(fields[2]) {
			return fmt.Errorf("Git returned a malformed tree entry")
		}
		s.objects[name] = gitTreeObject{mode: fields[0], kind: fields[1], id: fields[2]}
	}
	return nil
}

func (s *committedSnapshot) inventoryFiles(list []byte) (map[string]map[string]gitFile, error) {
	if err := s.indexTree(list); err != nil {
		return nil, err
	}
	byDir := map[string]map[string]gitFile{}
	for _, name := range slices.Sorted(maps.Keys(s.objects)) {
		object := s.objects[name]
		if object.kind == "tree" {
			continue
		}
		dir, file := path.Dir(name), path.Base(name)
		if inventoryExcluded(dir) {
			continue
		}
		if object.kind == "commit" {
			return nil, fmt.Errorf("Git submodule %q has unresolved project inventory", name)
		}
		if file == "composer.json" || file == "composer.lock" || file == "uv.lock" || file == "Pipfile.lock" ||
			file == "poetry.lock" || file == "pyproject.toml" || file == "requirements.txt" || strings.HasPrefix(file, "requirements-") && strings.HasSuffix(file, ".txt") {
			return nil, fmt.Errorf("%q requires an ecosystem inventory outside automatic npm, pnpm and Yarn discovery", name)
		}
		if !slices.Contains([]string{"package.json", npmLock, pnpmLock, "pnpm-workspace.yaml", yarnLock, "bun.lock", "bun.lockb", "npm-shrinkwrap.json"}, file) {
			continue
		}
		if !relativePath(name) || (object.mode != "100644" && object.mode != "100755") || object.kind != "blob" {
			return nil, fmt.Errorf("Git project input %q is unsafe or is not a regular blob", name)
		}
		if byDir[dir] == nil {
			byDir[dir] = map[string]gitFile{}
		}
		byDir[dir][file] = gitFile{id: object.id}
	}
	return byDir, nil
}

func inventoryExcluded(dir string) bool {
	for component := range strings.SplitSeq(dir, "/") {
		switch component {
		case ".zazzles", "node_modules", "vendor", ".git", ".venv", "venv", "site-packages",
			".next", ".nuxt", ".svelte-kit", ".turbo", ".cache", "dist", "build", "out", "coverage":
			return true
		}
	}
	return false
}

// nodeProjects lists the committed Node projects as Audit's discovery does. A project's workspace
// members and the local packages its lockfile installs (nodelocal, Audit 23 amendment) are part
// of it. The root is visited first, so it claims a directory whose name sorts before "."; any
// other owner sorts before its descendants, which hold every local package it lists, so one pass
// claims them all.
func (s *committedSnapshot) nodeProjects(files map[string]map[string]gitFile) ([]Project, error) {
	directories := slices.Sorted(maps.Keys(files))
	var memberCandidates []string
	for _, dir := range directories {
		if files[dir]["package.json"].id != "" {
			memberCandidates = append(memberCandidates, dir)
		}
	}
	if i := slices.Index(directories, "."); i > 0 {
		directories = slices.Concat([]string{"."}, directories[:i], directories[i+1:])
	}
	owners, locals := map[string]string{}, map[string]bool{}
	var projects []Project
	for _, dir := range directories {
		input := files[dir]
		locks := nodeLocks(input)
		if owner, claimed := owners[dir]; claimed {
			if len(locks) != 0 {
				return nil, fmt.Errorf("workspace %q of %q has independent lockfile %q", dir, owner, locks[0])
			}
			continue
		}
		if locals[dir] {
			continue
		}
		var m nodeManifest
		if file := input["package.json"]; file.id != "" {
			blob, err := s.blob(file.id, 1<<20)
			if err != nil {
				return nil, err
			}
			data := blob.data
			if json.Unmarshal(data, &m) != nil || bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
				return nil, fmt.Errorf("project %q has a malformed committed package.json", dir)
			}
		}
		if len(locks) == 0 && !m.isProject() && input["pnpm-workspace.yaml"].id == "" {
			continue
		}
		if len(locks) != 1 || lockManager(locks[0]) == "" {
			return nil, fmt.Errorf("project %q requires one supported lockfile; found %v", dir, locks)
		}
		lockName := locks[0]
		manager := lockManager(lockName)
		if pinned, _, _ := strings.Cut(m.Manager, "@"); pinned != "" && pinned != manager {
			return nil, fmt.Errorf("project %q packageManager conflicts with %s", dir, lockName)
		}
		lock, err := s.blob(input[lockName].id, findingsLimit)
		if err != nil {
			return nil, err
		}
		var workspaceConfig []byte
		if file := input["pnpm-workspace.yaml"]; manager == "pnpm" && file.id != "" {
			blob, err := s.blob(file.id, 1<<20)
			if err != nil {
				return nil, err
			}
			workspaceConfig = blob.data
		}
		members, err := projectMembers(dir, manager, m.Workspaces, lock.data, workspaceConfig, memberCandidates)
		if err != nil {
			return nil, fmt.Errorf("project %q: %w", dir, err)
		}
		for _, member := range members[1:] {
			full := path.Join(dir, member)
			if owner, claimed := owners[full]; claimed {
				return nil, fmt.Errorf("workspace %q has multiple owners %q and %q", full, owner, dir)
			}
			owners[full] = dir
		}
		// A local package that keeps a lockfile of its own stays its own project.
		for _, local := range nodelocal.Directories(manager, lock.data) {
			full := path.Join(dir, local)
			if _, member := owners[full]; !member && files[full] != nil && len(nodeLocks(files[full])) == 0 {
				locals[full] = true
			}
		}
		projects = append(projects, Project{ID: manager + ":" + dir, Dir: dir, Ecosystem: manager, Members: members, ExpectedLockSHA256: lock.sha256})
	}
	slices.SortFunc(projects, func(a, b Project) int { return strings.Compare(a.Dir, b.Dir) })
	return projects, nil
}

func nodeLocks(files map[string]gitFile) []string {
	var names []string
	for _, name := range []string{npmLock, pnpmLock, yarnLock, "bun.lock", "bun.lockb", "npm-shrinkwrap.json"} {
		if files[name].id != "" {
			names = append(names, name)
		}
	}
	return names
}

func projectMembers(dir, manager string, workspace json.RawMessage, lock, workspaceConfig []byte, candidates []string) ([]string, error) {
	if manager == "yarn" {
		return yarnMembers(dir, workspace, lock, candidates)
	}
	if manager == "npm" {
		patterns, err := npmWorkspacePatterns(workspace)
		if err != nil {
			return nil, err
		}
		return projectWorkspaceMembers(dir, patterns, candidates), nil
	}
	importers, err := pnpmMembers(lock, workspaceConfig != nil)
	if errors.Is(err, errMultiplePnpmLockDocuments) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("pnpm lock workspace importers are missing or unsupported")
	}
	if workspaceConfig == nil {
		if len(importers) > 1 {
			return nil, fmt.Errorf("pnpm lock contains workspace importers without a committed pnpm-workspace.yaml")
		}
		return []string{"."}, nil
	}
	patterns, err := pnpmWorkspacePatterns(workspaceConfig)
	if errors.Is(err, errNoPnpmWorkspacePackages) {
		// A pnpm-workspace.yaml may hold only settings, such as the overrides pnpm 11 reads
		// there, in a project that has no workspace members.
		if len(importers) > 1 {
			return nil, fmt.Errorf("pnpm lock contains workspace importers but pnpm-workspace.yaml lists no packages")
		}
		return []string{"."}, nil
	}
	if err != nil {
		return nil, err
	}
	members := projectWorkspaceMembers(dir, patterns, candidates)
	if !sameSet(importers, members) {
		return nil, fmt.Errorf("pnpm committed workspace members %v differ from lock importers %v", members, importers)
	}
	return members, nil
}

// yarnMembers lists a Yarn project's members as Audit does (Audit 06 D-7). Berry names every
// member in a workspace entry of the lockfile, as pnpm's importers do; v1 writes none, so the
// root manifest's workspaces patterns are matched as npm's.
func yarnMembers(dir string, workspace json.RawMessage, data []byte, candidates []string) ([]string, error) {
	lock, err := yarnlock.Read(data)
	if err != nil {
		return nil, fmt.Errorf("yarn.lock could not be read: %v", err)
	}
	if lock.Format == yarnlock.V1 {
		patterns, err := npmWorkspacePatterns(workspace)
		if err != nil {
			return nil, err
		}
		return projectWorkspaceMembers(dir, patterns, candidates), nil
	}
	members, root := []string{"."}, false
	for _, e := range lock.Entries {
		switch {
		case e.Kind != yarnlock.Workspace:
		case e.Member == ".":
			root = true
		case !relativePath(e.Member):
			return nil, fmt.Errorf("yarn.lock workspace %q is not a safe relative path", e.Member)
		default:
			members = append(members, e.Member)
		}
	}
	if !root {
		return nil, fmt.Errorf("yarn.lock has no root workspace")
	}
	slices.Sort(members[1:])
	return slices.Compact(members), nil
}

func projectWorkspaceMembers(dir string, patterns []workspacePattern, candidates []string) []string {
	members := []string{"."}
	for _, candidate := range candidates {
		member := candidate
		if dir != "." {
			var ok bool
			member, ok = strings.CutPrefix(candidate, dir+"/")
			if !ok {
				continue
			}
		}
		if candidate == dir {
			continue
		}
		matched := false
		for _, pattern := range patterns {
			if workspaceMatch(pattern.segments, strings.Split(member, "/")) {
				matched = pattern.include
			}
		}
		if matched {
			members = append(members, member)
		}
	}
	return members
}

type workspacePattern struct {
	segments []string
	include  bool
}

func npmWorkspacePatterns(raw json.RawMessage) ([]workspacePattern, error) {
	if raw == nil {
		return nil, nil
	}
	var rawPatterns []string
	if json.Unmarshal(raw, &rawPatterns) != nil || rawPatterns == nil {
		var wrapped struct{ Packages []string }
		if json.Unmarshal(raw, &wrapped) != nil || wrapped.Packages == nil {
			return nil, fmt.Errorf("unsupported npm workspace declaration")
		}
		rawPatterns = wrapped.Packages
	}
	return workspacePatterns(rawPatterns, "npm")
}

// errNoPnpmWorkspacePackages reports a pnpm-workspace.yaml whose packages key is missing or
// has no value. pnpm lists only the root for both.
var errNoPnpmWorkspacePackages = errors.New("pnpm-workspace.yaml lists no packages")

func pnpmWorkspacePatterns(raw []byte) ([]workspacePattern, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	var doc yaml.Node
	if err := decoder.Decode(&doc); err != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("pnpm-workspace.yaml must contain one mapping")
	}
	if err := decoder.Decode(&yaml.Node{}); err != io.EOF {
		return nil, fmt.Errorf("multiple pnpm workspace documents are unsupported")
	}
	var list *yaml.Node
	fields := doc.Content[0].Content
	for i := 0; i < len(fields); i += 2 {
		key := fields[i]
		if key.Kind != yaml.ScalarNode || key.Tag != "!!str" {
			return nil, fmt.Errorf("unsupported key in pnpm-workspace.yaml")
		}
		if key.Value == "packages" {
			if list != nil {
				return nil, fmt.Errorf("duplicate packages key in pnpm-workspace.yaml")
			}
			list = fields[i+1]
		}
	}
	if list == nil || list.Kind == yaml.ScalarNode && list.Tag == "!!null" {
		return nil, errNoPnpmWorkspacePackages
	}
	if list.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("pnpm-workspace.yaml packages must be a list")
	}
	rawPatterns := make([]string, 0, len(list.Content))
	for _, entry := range list.Content {
		if entry.Kind != yaml.ScalarNode || entry.Tag != "!!str" {
			return nil, fmt.Errorf("unsupported pnpm workspace pattern %q", entry.Value)
		}
		rawPatterns = append(rawPatterns, entry.Value)
	}
	return workspacePatterns(rawPatterns, "pnpm")
}

func workspacePatterns(rawPatterns []string, ecosystem string) ([]workspacePattern, error) {
	var patterns []workspacePattern
	for _, raw := range rawPatterns {
		p, negative := strings.CutPrefix(raw, "!")
		p = strings.TrimSuffix(strings.TrimPrefix(p, "./"), "/")
		if !relativePath(p) || strings.ContainsAny(p, "[]{}()!#:") {
			return nil, fmt.Errorf("unsupported %s workspace pattern %q", ecosystem, raw)
		}
		parts := strings.Split(p, "/")
		for _, part := range parts {
			if part != "**" && strings.Contains(part, "**") {
				return nil, fmt.Errorf("unsupported %s workspace pattern %q", ecosystem, raw)
			}
		}
		patterns = append(patterns, workspacePattern{segments: parts, include: !negative})
	}
	return patterns, nil
}

func workspaceMatch(pattern, name []string) bool {
	// The reachable positions after each pattern segment avoid exponential globstar backtracking.
	positions := make([]bool, len(name)+1)
	positions[0] = true
	for _, part := range pattern {
		next := make([]bool, len(name)+1)
		if part == "**" {
			reached := false
			for i, ok := range positions {
				reached = reached || ok
				next[i] = reached
			}
		} else {
			for i, value := range name {
				match, _ := path.Match(part, value)
				next[i+1] = positions[i] && match
			}
		}
		positions = next
	}
	return positions[len(name)]
}

func pnpmMembers(lock []byte, requireImporters bool) ([]string, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(lock))
	var doc yaml.Node
	if err := decoder.Decode(&doc); err != nil {
		return nil, err
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("pnpm lock is not a YAML mapping")
	}
	var members map[string]bool
	root := doc.Content[0].Content
	for i := 0; i < len(root); i += 2 {
		if root[i].Value != "importers" {
			continue
		}
		if members != nil || root[i+1].Kind != yaml.MappingNode {
			return nil, fmt.Errorf("duplicate or invalid pnpm importers")
		}
		members = map[string]bool{}
		importers := root[i+1].Content
		for j := 0; j < len(importers); j += 2 {
			member := importers[j]
			if member.Kind != yaml.ScalarNode || member.Tag != "!!str" || members[member.Value] {
				return nil, fmt.Errorf("duplicate or invalid pnpm importer")
			}
			members[member.Value] = true
		}
	}
	if (requireImporters || members != nil) && !members["."] {
		return nil, fmt.Errorf("pnpm importers lack a root workspace")
	}
	switch err := decoder.Decode(&yaml.Node{}); err {
	case nil:
		return nil, errMultiplePnpmLockDocuments
	case io.EOF:
		return slices.Sorted(maps.Keys(members)), nil
	default:
		return nil, err
	}
}

func gitRead(repository string, limit int, args ...string) ([]byte, error) {
	if repository == "" {
		return nil, fmt.Errorf("inventory requires a repository and a full Git revision")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	flags := []string{"--no-replace-objects", "-C", repository}
	cmd := exec.CommandContext(ctx, "/usr/bin/git", append(flags, args...)...)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_NO_LAZY_FETCH=1"}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start read-only Git %s: %w", args[0], err)
	}
	data, err := io.ReadAll(io.LimitReader(stdout, int64(limit)+1))
	if err != nil || len(data) > limit {
		cancel()
		_ = cmd.Wait()
		return nil, fmt.Errorf("read-only Git %s output is unreadable or exceeds %d bytes", args[0], limit)
	}
	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("read-only Git %s: %w", args[0], err)
	}
	return data, nil
}
