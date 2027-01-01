package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/sbom"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// evidenceName is the run evidence companion. The manifest does not bind it; validation
// rebuilds it from the bundle instead.
const evidenceName = "evidence.json"

var managed = []string{"raw", companionName, digestName, dependenciesName, evidenceName, planName, planPageName, sbom.Filename, "report.html", "summary.md", "findings.json"}

// legacyNames are caches older bundles kept inside the output directory. They are accepted,
// and removed, when such a bundle is replaced or refreshed; new bundles never contain them.
var legacyNames = []string{"package-metadata.json", "candidate-metadata.json", "advisories"}

// publishedNames lists every name a refreshed or replaced bundle owns.
func publishedNames() []string { return append(slices.Clone(legacyNames), managed...) }

func safeRelative(p string) bool { return model.SafeRelative(p) }

func within(parent, child string) bool {
	relative, err := filepath.Rel(parent, child)
	return err == nil && safeRelative(filepath.ToSlash(relative))
}

func destination(raw, target, source string, replace bool) (string, error) {
	out, err := canonicalOutput(raw)
	if err != nil {
		return "", err
	}
	if target != "" && within(out, target) || source != "" && (within(source, out) || within(out, source)) {
		return "", errors.New("output overlaps the target or source evidence")
	}
	if target != "" && within(target, out) && run.IsProjectRoot(out) {
		return "", errors.New("output is a project root")
	}
	entries, err := os.ReadDir(out)
	if errors.Is(err, os.ErrNotExist) || err == nil && len(entries) == 0 {
		return out, nil
	}
	if err != nil {
		return "", err
	}
	if !replace {
		return "", errors.New("output directory is not empty; use --replace only for an audit run")
	}
	if err := checkManaged(out, publishedNames()); err != nil {
		return "", err
	}
	if _, err := loadFindings(out); err != nil {
		return "", errors.New("output does not contain recognized audit findings")
	}
	if data, err := run.ReadRegular(filepath.Join(out, "raw", "run.json")); err != nil || !isManifest(data) {
		return "", errors.New("output does not contain a recognized run manifest")
	}
	return out, nil
}

// configuredOutput is the folder of a run without --out: a new one for each run, in the folder with the
// name of the project, below the root that the settings of the project name. Rule: the settings can come
// from somebody else, so a run never writes into a folder that has something in it (destination).
func configuredOutput(target, root string, started time.Time, vars sysenv.Vars) (string, error) {
	if root == "" {
		return "", errors.New("expected --out, or reports.audit_folder in .zazzles/settings.yaml of the project")
	}
	wrong := func(why string) error {
		return errors.New("reports.audit_folder in .zazzles/settings.yaml: " + why + "; choose another folder there, or use --out")
	}
	root, err := settingsFolder(target, root, vars)
	if err != nil {
		return "", wrong(err.Error())
	}
	out, err := canonicalOutput(filepath.Join(root, filepath.Base(target), "audit-"+started.UTC().Format("20060102-150405")))
	if err != nil {
		return "", wrong(err.Error())
	}
	// Every search of a project leaves out .zazzles, so the next run does not read the files of this one.
	if within(target, out) && !within(filepath.Join(target, ".zazzles"), out) {
		return "", wrong("the reports would lie in the project itself, where only a folder below .zazzles is allowed, such as .zazzles/runs")
	}
	return out, nil
}

// settingsFolder is the full path of a folder that the settings of target name.
func settingsFolder(target, folder string, vars sysenv.Vars) (string, error) {
	folder = filepath.FromSlash(folder)
	if rest, ok := strings.CutPrefix(folder, "~"); ok {
		home, err := vars.HomeDir()
		if err != nil {
			return "", errors.New("the home directory is not known")
		}
		return filepath.Join(home, rest), nil
	}
	if filepath.IsAbs(folder) {
		return folder, nil
	}
	return filepath.Join(target, folder), nil
}

func canonicalOutput(raw string) (string, error) {
	abs, err := filepath.Abs(raw)
	if err != nil {
		return "", err
	}
	volume := filepath.VolumeName(abs)
	root := volume + string(os.PathSeparator)
	resolved := root
	for _, component := range strings.Split(strings.TrimPrefix(abs, root), string(os.PathSeparator)) {
		if component == "" {
			continue
		}
		resolved = filepath.Join(resolved, component)
		stat, err := os.Lstat(resolved)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if stat.Mode()&os.ModeSymlink != 0 {
			// macOS gives ordinary temporary paths through system aliases such as /var.
			alias, err := filepath.EvalSymlinks(resolved)
			if err != nil || runtime.GOOS != "darwin" || filepath.Dir(resolved) != "/" || alias != "/private"+resolved {
				return "", errors.New("output path contains a symlink")
			}
			resolved = alias
			continue
		}
		if !stat.IsDir() {
			return "", errors.New("output path contains a non-directory")
		}
	}
	return resolved, nil
}

func checkManaged(out string, names []string) error {
	for _, name := range names {
		abs := filepath.Join(out, name)
		stat, err := os.Lstat(abs)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if (name == "raw" || name == "advisories") && stat.IsDir() {
			err = filepath.WalkDir(abs, func(_ string, entry fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if !entry.IsDir() && !entry.Type().IsRegular() {
					return errors.New("raw evidence contains a symlink or nonregular file")
				}
				return nil
			})
			if err != nil {
				return err
			}
			continue
		}
		if name == "raw" || name == "advisories" || !stat.Mode().IsRegular() {
			return errors.New("managed output contains a symlink or unexpected file type")
		}
	}
	return nil
}

func loadFindings(out string) (model.Findings, error) {
	data, err := run.ReadRegular(filepath.Join(out, "findings.json"))
	if err != nil {
		return model.Findings{}, err
	}
	f, err := report.ReadFindings(data)
	if err != nil {
		return f, err
	}
	return f, describeRun(&f, data)
}

// stageName is the folder in which publish makes the new files and keeps the old ones until it is done.
const stageName = ".audit-publish"

// errInterrupted is for a folder in which publish was stopped, so that it can have a part of the files.
var errInterrupted = errors.New(stageName + " is there: another command is writing into this folder, or one was stopped. If none is running, move everything in " +
	stageName + "/previous back into the folder, over what is there, then delete " + stageName + " and try again")

func publish(out string, names []string, replacing bool, prepare func(string) error) error {
	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}
	if err := checkManaged(out, names); err != nil {
		return err
	}
	stage := filepath.Join(out, stageName)
	if err := os.Mkdir(stage, 0700); errors.Is(err, fs.ErrExist) {
		return errInterrupted
	} else if err != nil {
		return err
	}
	removeStage := true
	defer func() {
		if removeStage {
			_ = os.RemoveAll(stage)
		}
	}()
	if !replacing {
		entries, err := os.ReadDir(out)
		if err != nil {
			return err
		}
		if len(entries) != 1 {
			return errors.New("output became nonempty before publishing")
		}
	}
	next := filepath.Join(stage, "next")
	old := filepath.Join(stage, "previous")
	for _, dir := range []string{next, old} {
		if err := os.Mkdir(dir, 0700); err != nil {
			return err
		}
	}
	if err := prepare(next); err != nil {
		return err
	}
	var saved, installed []string
	rollback := func(failure error) error {
		for _, name := range installed {
			if err := os.RemoveAll(filepath.Join(out, name)); err != nil {
				failure = errors.Join(failure, err)
				removeStage = false
			}
		}
		for i := len(saved) - 1; i >= 0; i-- {
			name := saved[i]
			if err := os.Rename(filepath.Join(old, name), filepath.Join(out, name)); err != nil {
				failure = errors.Join(failure, err)
				removeStage = false
			}
		}
		return failure
	}
	// Hide an old findings file first and publish the new one last.
	for i := len(names) - 1; i >= 0; i-- {
		name := names[i]
		err := os.Rename(filepath.Join(out, name), filepath.Join(old, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return rollback(err)
		}
		saved = append(saved, name)
	}
	for _, name := range names {
		err := os.Rename(filepath.Join(next, name), filepath.Join(out, name))
		if (name == companionName || name == digestName || name == dependenciesName || name == evidenceName || name == planName || name == planPageName || name == planWorkName || name == nextPlanName || name == sbom.Filename || slices.Contains(legacyNames, name)) && errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return rollback(err)
		}
		installed = append(installed, name)
	}
	return nil
}

func writeArtifact(filename string, emit func(io.Writer) error) error {
	f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	return errors.Join(emit(f), f.Close())
}

func rawFile(root, item string) ([]byte, error) {
	file, err := rawFilePath(root, item)
	if err != nil {
		return nil, err
	}
	return run.ReadRegular(file)
}

func boundedRawFile(root, item string, limit int64) ([]byte, error) {
	file, err := rawFilePath(root, item)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("evidence must be a regular file within its size limit")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, errors.New("evidence exceeds its size limit")
	}
	return data, err
}

func rawFilePath(root, item string) (string, error) {
	if !safeRelative(item) || item == "." {
		return "", errors.New("invalid evidence path")
	}
	name := root
	for _, component := range strings.Split(item, "/") {
		name = filepath.Join(name, component)
		stat, err := os.Lstat(name)
		if err != nil || stat.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("unreadable or symlinked evidence %q", item)
		}
	}
	return name, nil
}
