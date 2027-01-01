package scanplan

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zazzcode/zazzles/internal/projectsettings"
)

// DefaultPlansRelDir is the default folder inside a target application when
// plans.scan_folder is not configured.
const DefaultPlansRelDir = ".zazzles/plans/scan"

// ResolvePlansFolder resolves the directory where Code Scan remediation plan
// files live for target, following 00-plans-folder D-1:
//   - explicit plansDir (--plans DIR) wins and is used as given;
//   - otherwise plans.scan_folder from .zazzles/settings.yaml is read (default
//     .zazzles/plans/scan);
//   - a configured folder inside target is used as-is;
//   - a configured folder outside target gets filepath.Base(target) appended so
//     two applications never share one plan folder.
func ResolvePlansFolder(target, plansDir string) (string, error) {
	if plansDir != "" {
		return filepath.Abs(filepath.Clean(plansDir))
	}
	if target == "" {
		target = "."
	}
	absTarget, err := filepath.Abs(filepath.Clean(target))
	if err != nil {
		return "", fmt.Errorf("cannot resolve target directory: %w", err)
	}
	settings, err := projectsettings.Load(absTarget)
	if err != nil {
		return "", err
	}
	configured := settings.Plans.ScanFolder
	if configured == "" {
		return filepath.Join(absTarget, filepath.FromSlash(DefaultPlansRelDir)), nil
	}
	resolved, err := expandFolder(absTarget, configured)
	if err != nil {
		return "", fmt.Errorf("plans.scan_folder in .zazzles/settings.yaml: %w", err)
	}
	if isWithin(absTarget, resolved) {
		return resolved, nil
	}
	return filepath.Join(resolved, filepath.Base(absTarget)), nil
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

func isWithin(base, candidate string) bool {
	rel, err := filepath.Rel(base, candidate)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
