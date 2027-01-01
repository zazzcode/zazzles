// Package walk traverses a repository and selects the source files the rest of
// the pipeline consumes.
//
// Traversal is deterministic: results are sorted by path and do not depend on
// filesystem enumeration order, because every downstream artifact -- manifests,
// findings, fingerprints -- depends on a stable input order.
//
// Nothing is dropped silently. Unsupported files are counted, and every
// directory that was not descended into is reported.
package walk

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// File is one source file selected for processing.
type File struct {
	// Path is relative to the walk root and uses forward slashes on every
	// platform, so paths are stable in graph and findings output.
	Path     string
	Language lang.Language
	Size     int64
}

// DefaultSkipDirs are directory names never descended into. VCS metadata,
// installed dependencies, and build output are not the target's own code.
//
// testdata is deliberately not skipped: fixture and example code is copied into
// production often enough that hiding it would hide findings.
var DefaultSkipDirs = []string{
	".git", ".hg", ".svn",
	"node_modules", "vendor",
	"dist", "build", "out", "target",
	".next", ".nuxt", ".output", ".cache",
	"coverage", ".venv", "venv", "__pycache__",
}

// Options controls a walk.
type Options struct {
	Inputs *analysis.InputRecorder
	// SkipDirs are additional directory names to skip, on top of DefaultSkipDirs.
	SkipDirs []string
}

// Result is the outcome of a walk.
type Result struct {
	// Root is the path the walk started from.
	Root string
	// Files are the supported source files, sorted by path.
	Files []File
	// Config and Templates are allow-listed project artifacts, sorted by path.
	Config    []string
	Templates []string
	// Deploy is the deployment-file allow-list, sorted by path.
	Deploy []string
	// Unread are allow-listed paths that were not opened: a symlink or a
	// file over the size limit.
	Unread []string
	// Truncated names each allow-list ("config", "deploy") that passed 200
	// files. The files after the limit are not read.
	Truncated []string
	// ByLanguage counts the supported files per language.
	ByLanguage map[lang.Language]int
	// Examined counts every regular file considered, supported or not.
	Examined int
	// Unsupported counts regular files whose language scan does not support.
	Unsupported int
	// SkippedDirs are the directories that were not descended into, sorted.
	SkippedDirs []string
	// PackageFolders are the relative folders under Root that contain a
	// package file (such as package.json or go.mod), sorted and unique, with
	// "." for Root itself. Always non-nil when produced by Walk.
	PackageFolders []string
}

// Walk returns the supported source files under root.
//
// An unreadable entry aborts the walk with an error rather than silently
// shrinking the input.
func Walk(root string, opts Options) (*Result, error) {
	skip := make(map[string]struct{}, len(DefaultSkipDirs)+len(opts.SkipDirs))
	for _, dir := range DefaultSkipDirs {
		skip[dir] = struct{}{}
	}
	for _, dir := range opts.SkipDirs {
		skip[dir] = struct{}{}
	}

	result := &Result{Root: root, ByLanguage: map[lang.Language]int{}, PackageFolders: []string{}}
	var artifacts []string
	composers := map[string]bool{}
	packageFolders := map[string]bool{}

	var observed *walkObservations
	if opts.Inputs != nil {
		observed = newWalkObservations(opts.Inputs, root, skip)
	}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if observed != nil {
			observed.record(path, entry)
		}
		if entry.IsDir() {
			if path == root {
				return nil
			}
			if _, ok := skip[entry.Name()]; ok {
				result.SkippedDirs = append(result.SkippedDirs, path)
				return fs.SkipDir
			}
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.Name() == "composer.json" {
			composers[filepath.ToSlash(filepath.Dir(rel))] = true
		}
		if entry.Type()&fs.ModeSymlink != 0 && (deployPath(rel) || configFileName(filepath.Base(rel))) {
			result.Unread = append(result.Unread, rel)
			if observed != nil {
				observed.excluded(rel, "symlink")
			}
			return nil
		}
		switch filepath.Ext(rel) {
		case ".json", ".yaml", ".twig":
			artifacts = append(artifacts, rel)
		}
		if configFileName(filepath.Base(rel)) && filepath.Ext(rel) != ".yaml" && entry.Type().IsRegular() {
			artifacts = append(artifacts, rel)
		}
		if !entry.Type().IsRegular() {
			if observed != nil {
				observed.excluded(rel, "nonregular_file")
			}
			return nil
		}
		if packageFileName(entry.Name()) {
			dir := filepath.ToSlash(filepath.Dir(rel))
			if analysis.ValidApplicationRoot(dir) {
				packageFolders[dir] = true
			}
		}
		result.Examined++
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Size() > fileCap && (deployPath(rel) || configFileName(filepath.Base(rel))) {
			result.Unread = append(result.Unread, rel)
			if observed != nil {
				observed.excluded(rel, "artifact_size_limit")
			}
			return nil
		}
		if deployPath(rel) {
			result.noteDeploy(rel, observed)
		}

		language, ok := lang.Detect(rel)
		if !ok {
			result.Unsupported++
			return nil
		}

		result.Files = append(result.Files, File{Path: rel, Language: language, Size: info.Size()})
		result.ByLanguage[language]++
		return nil
	})
	if err != nil {
		return nil, err
	}
	result.projectArtifacts(artifacts, composers, observed)
	if observed != nil {
		observed.finish()
		for _, cut := range result.Truncated {
			opts.Inputs.Limit("walk_" + cut + "_truncated")
		}
	}

	for dir := range packageFolders {
		result.PackageFolders = append(result.PackageFolders, dir)
	}
	sort.Slice(result.Files, func(i, j int) bool { return result.Files[i].Path < result.Files[j].Path })
	sort.Strings(result.SkippedDirs)
	sort.Strings(result.Deploy)
	sort.Strings(result.Unread)
	sort.Strings(result.PackageFolders)
	return result, nil
}

type walkObservations struct {
	inputs   *analysis.InputRecorder
	root     string
	skip     map[string]struct{}
	children map[string][]analysis.InputDirectoryEntry
	metadata map[string]os.FileInfo
}

func newWalkObservations(inputs *analysis.InputRecorder, root string, skip map[string]struct{}) *walkObservations {
	return &walkObservations{inputs: inputs, root: root, skip: skip, children: map[string][]analysis.InputDirectoryEntry{}, metadata: map[string]os.FileInfo{}}
}

func (o *walkObservations) record(path string, entry fs.DirEntry) {
	rel, err := filepath.Rel(o.root, path)
	if err != nil {
		o.inputs.Limit("directory_inventory_unrecorded")
		return
	}
	rel = filepath.ToSlash(rel)
	kind := analysis.InputDirEntry(entry)
	if rel != "." {
		o.inputs.RecordWalkPath(rel, kind.Type)
		parent := filepath.ToSlash(filepath.Dir(rel))
		o.children[parent] = append(o.children[parent], kind)
	}
	if !entry.IsDir() {
		return
	}
	if _, skip := o.skip[entry.Name()]; skip && rel != "." {
		o.excluded(rel, "skipped_directory")
		return
	}
	info, err := entry.Info()
	if err != nil {
		o.inputs.Limit("directory_inventory_unrecorded")
		return
	}
	o.metadata[rel] = info
}

func (o *walkObservations) excluded(rel, reason string) {
	if !analysis.SafeInputPath(rel) {
		o.inputs.Limit("input_path_redacted")
		return
	}
	o.inputs.ObserveFailure(rel, "walk", "excluded", reason)
}

func (o *walkObservations) finish() {
	for rel, before := range o.metadata {
		o.inputs.ObserveDirectory(rel, "walk", o.children[rel])
		after, err := os.Lstat(filepath.Join(o.root, filepath.FromSlash(rel)))
		if err != nil || !analysis.SameInputFile(before, after) {
			o.inputs.Limit("input_changed")
			o.inputs.Limit("directory_changed_during_walk")
		}
	}
}

func (r *Result) projectArtifacts(files []string, composers map[string]bool, observed *walkObservations) {
	for _, file := range files {
		for dir := path.Dir(file); ; dir = path.Dir(dir) {
			if composers[dir] && !underComposerVar(dir, composers) {
				rel := file
				if dir != "." {
					rel = strings.TrimPrefix(file, dir+"/")
				}
				switch {
				case projectConfig(rel):
					r.Config = append(r.Config, file)
				case strings.HasPrefix(rel, "templates/") && path.Ext(rel) == ".twig":
					r.Templates = append(r.Templates, file)
				}
				break
			}
			if dir == "." {
				break
			}
		}
	}
	sort.Strings(r.Config)
	if len(r.Config) > listCap {
		if observed != nil {
			for _, file := range r.Config[listCap:] {
				observed.excluded(file, "config_list_limit")
			}
		}
		r.Truncated = append(r.Truncated, "config")
		sort.Strings(r.Truncated)
		r.Config = r.Config[:listCap]
	}
	sort.Strings(r.Templates)
}

const listCap = 200
const fileCap = 256 << 10

func (r *Result) noteDeploy(rel string, observed *walkObservations) {
	if len(r.Deploy) < listCap {
		r.Deploy = append(r.Deploy, rel)
		return
	}
	if observed != nil {
		observed.excluded(rel, "deploy_list_limit")
	}
	if !slices.Contains(r.Truncated, "deploy") {
		r.Truncated = append(r.Truncated, "deploy")
	}
}

func underComposerVar(dir string, composers map[string]bool) bool {
	for dir != "." {
		parent := path.Dir(dir)
		if path.Base(dir) == "var" && composers[parent] {
			return true
		}
		dir = parent
	}
	return false
}

func projectConfig(rel string) bool {
	switch rel {
	case "composer.json", "config/routes.yaml", "config/services.yaml", "config/packages/twig.yaml",
		"config/packages/doctrine.yaml", "config/packages/security.yaml",
		"config/packages/framework.yaml", "config/packages/web_profiler.yaml",
		".env", ".env.local", ".env.prod", ".env.prod.local":
		return true
	}
	return path.Dir(rel) == "config/routes" && path.Ext(rel) == ".yaml"
}

func configFileName(base string) bool {
	switch base {
	case ".env", ".env.local", ".env.prod", ".env.prod.local", "framework.yaml", "web_profiler.yaml":
		return true
	}
	return false
}

// packageFileName is the closed list of package manifest files across all
// supported ecosystems that mark a folder as a package root.
func packageFileName(base string) bool {
	switch base {
	case "package.json", "pyproject.toml", "setup.py", "requirements.txt", "Pipfile",
		"composer.json", "pom.xml", "build.gradle", "build.gradle.kts", "go.mod":
		return true
	}
	return false
}

// deployPath is the deployment allow-list. A schedule's script is opened
// later, only when a parsed line names a project file.
func deployPath(rel string) bool {
	base := path.Base(rel)
	if base == "Dockerfile" || strings.HasPrefix(base, "Dockerfile.") || strings.HasSuffix(base, ".dockerfile") || base == ".htaccess" || base == "crontab" || strings.HasSuffix(base, ".cron") {
		return true
	}
	if rel == "php.ini" {
		// A php.ini at the scan root sits beside the application it configures.
		return true
	}
	dir := path.Dir(rel)
	if path.Base(dir) == "cron.d" {
		return true
	}
	if (strings.HasSuffix(base, ".conf") || base == "php.ini") && deployDir(dir) {
		return true
	}
	return false
}

func deployDir(dir string) bool {
	for _, root := range []string{"docker", ".docker", "deploy", "config/apache", "config/nginx", "apache", "nginx", "etc"} {
		if dir == root || strings.HasPrefix(dir, root+"/") {
			return true
		}
	}
	return false
}
