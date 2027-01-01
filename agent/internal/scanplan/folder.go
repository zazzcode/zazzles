package scanplan

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/zazzcode/zazzles/internal/projectsettings"
)

// DefaultPlansRelDir is the default folder inside a target application when
// plans.scan_folder is not configured.
const DefaultPlansRelDir = ".zazzles/plans/scan"

// ResolvePlansFolder resolves the directory where Code Scan remediation plan
// files live for target:
//   - explicit plansDir (--plans DIR) wins and is used as given;
//   - otherwise plans.scan_folder from .zazzles/settings.yaml is read (default
//     .zazzles/plans/scan);
//   - a configured folder inside target is used as-is;
//   - a configured folder outside target gets filepath.Base(target) appended so
//     two applications never share one plan folder.
//
// All existing directory components along the target and resolved plan paths
// are checked with os.Lstat; symlinks (other than standard macOS root aliases
// such as /var -> /private/var) and non-directories are rejected.
func ResolvePlansFolder(target, plansDir string) (string, error) {
	if plansDir != "" {
		return canonicalDir(plansDir)
	}
	if target == "" {
		target = "."
	}
	absTarget, err := canonicalDir(target)
	if err != nil {
		return "", fmt.Errorf("cannot resolve target directory: %w", err)
	}
	settings, err := projectsettings.Load(absTarget)
	if err != nil {
		return "", err
	}
	configured := settings.Plans.ScanFolder
	if configured == "" {
		return canonicalDir(filepath.Join(absTarget, filepath.FromSlash(DefaultPlansRelDir)))
	}
	expanded, err := expandFolder(absTarget, configured)
	if err != nil {
		return "", fmt.Errorf("plans.scan_folder in .zazzles/settings.yaml: %w", err)
	}
	resolved, err := canonicalDir(expanded)
	if err != nil {
		return "", fmt.Errorf("plans.scan_folder in .zazzles/settings.yaml: %w", err)
	}
	if isWithin(absTarget, resolved) {
		return resolved, nil
	}
	return canonicalDir(filepath.Join(resolved, filepath.Base(absTarget)))
}

func expandFolder(absTarget, folder string) (string, error) {
	native := filepath.FromSlash(folder)
	if rest, ok := strings.CutPrefix(native, "~"); ok {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return "", errors.New("the home directory is not known")
		}
		native = filepath.Join(home, rest)
	} else if !filepath.IsAbs(native) {
		native = filepath.Join(absTarget, native)
	}
	return filepath.Abs(filepath.Clean(native))
}

func canonicalDir(raw string) (string, error) {
	abs, err := filepath.Abs(filepath.Clean(raw))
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
			// macOS exposes standard system paths through root aliases such as /var -> /private/var.
			alias, err := filepath.EvalSymlinks(resolved)
			if err != nil || runtime.GOOS != "darwin" || filepath.Dir(resolved) != "/" || alias != "/private"+resolved {
				return "", errors.New("plans path contains a symlink")
			}
			resolved = alias
			continue
		}
		if !stat.IsDir() {
			return "", errors.New("plans path contains a non-directory")
		}
	}
	return resolved, nil
}

func isWithin(base, candidate string) bool {
	rel, err := filepath.Rel(base, candidate)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
