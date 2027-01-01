// Package projectsettings reads versioned settings from an explicit application root.
package projectsettings

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

// View is the embedded opening layout of a standalone report.
type View string

const (
	Cards View = "cards"
	Rows  View = "rows"
	Split View = "split"
)

// Settings is the version 1 schema. Consumers validate their required fields.
type Settings struct {
	Version int
	Logging struct {
		Marker string `yaml:"redaction_marker"`
	}
	Reports struct {
		DefaultView View `yaml:"default_view"`
		// AuditFolder and ScanFolder are the root folders for the reports of a run that names no folder
		// itself, "" when the file names none: a full path, a path after ~/ for the home directory, or a
		// path from the project. Audit reads its own. Code Scan does not read its own yet.
		AuditFolder string `yaml:"audit_folder"`
		ScanFolder  string `yaml:"scan_folder"`
	}
	// Plans are the folders in which each tool keeps the plan of a remediation and its progress, written as the folders
	// of Reports. Each has a default, so an empty value is refused.
	Plans struct {
		AuditFolder string `yaml:"audit_folder"`
		ScanFolder  string `yaml:"scan_folder"`
	}
	Runtime struct {
		// UpgradeMonths is how many months before the end of life of a runtime's line the plan of
		// Audit has its upgrade.
		UpgradeMonths int `yaml:"upgrade_months_before_eol"`
	}
}

// The range of Runtime.UpgradeMonths, and its value when the file says nothing.
const (
	MinUpgradeMonths     = 1
	MaxUpgradeMonths     = 24
	DefaultUpgradeMonths = 6
)

// The folders of Plans when the file says nothing.
const (
	DefaultAuditPlans = ".zazzles/plans/audit"
	DefaultScanPlans  = ".zazzles/plans/scan"
)

// File is the settings file of a project, as a path from it.
const File = ".zazzles/settings.yaml"

// defaults are the settings of a project without the file.
func defaults() (s Settings) {
	s.Reports.DefaultView, s.Runtime.UpgradeMonths = Rows, DefaultUpgradeMonths
	s.Plans.AuditFolder, s.Plans.ScanFolder = DefaultAuditPlans, DefaultScanPlans
	return s
}

// Read accepts an absent file but never treats an invalid one as missing.
func Read(root *os.Root) (Settings, error) {
	s := defaults()
	err := sensitivefields.Decode(root, File, &s, "version", "upgrade_months_before_eol")
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	switch s.Reports.DefaultView {
	case Cards, Rows, Split:
		if months := s.Runtime.UpgradeMonths; err == nil && s.Version == 1 && months >= MinUpgradeMonths && months <= MaxUpgradeMonths && s.folders() {
			return s, nil
		}
	}
	return Settings{}, fmt.Errorf("invalid %s (version 1 required, reports.default_view must be cards, rows or split, "+
		"reports.audit_folder and reports.scan_folder must each be a folder such as .zazzles/runs, ~/audits or a full path, "+
		"plans.audit_folder and plans.scan_folder must each be a folder in the same form and not empty, "+
		"runtime.upgrade_months_before_eol must be a whole number from %d to %d)", File, MinUpgradeMonths, MaxUpgradeMonths)
}

// folders says whether each folder that the file names is a path.
func (s Settings) folders() bool {
	return folderPath(s.Reports.AuditFolder) && folderPath(s.Reports.ScanFolder) &&
		s.Plans.AuditFolder != "" && folderPath(s.Plans.AuditFolder) && s.Plans.ScanFolder != "" && folderPath(s.Plans.ScanFolder)
}

// folderPath says whether folder is unset or a path. Only the home directory of the caller has a short form.
func folderPath(folder string) bool {
	rest, home := strings.CutPrefix(folder, "~")
	return folder == strings.TrimSpace(folder) && !strings.ContainsFunc(folder, unicode.IsControl) &&
		(!home || strings.HasPrefix(rest, "/") && rest != "/")
}

// Load reads the settings of the given target only. A detached report has no target and needs no
// filesystem access: it gets the settings of a project without the file.
func Load(dir string) (Settings, error) {
	if dir == "" {
		return defaults(), nil
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Settings{}, errors.New("cannot open project directory for " + File)
	}
	defer root.Close()
	return Read(root)
}

// Resolve gives the opening layout of a report from the settings of the target.
func Resolve(dir string) (View, error) {
	s, err := Load(dir)
	return s.Reports.DefaultView, err
}
