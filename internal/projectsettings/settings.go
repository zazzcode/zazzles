// Package projectsettings reads versioned settings from an explicit application root.
package projectsettings

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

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

const file = ".zazzles/settings.yaml"

// defaults are the settings of a project without the file.
func defaults() (s Settings) {
	s.Reports.DefaultView, s.Runtime.UpgradeMonths = Rows, DefaultUpgradeMonths
	return s
}

// Read accepts an absent file but never treats an invalid one as missing.
func Read(root *os.Root) (Settings, error) {
	s := defaults()
	err := sensitivefields.Decode(root, file, &s, "version", "upgrade_months_before_eol")
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	switch s.Reports.DefaultView {
	case Cards, Rows, Split:
		if months := s.Runtime.UpgradeMonths; err == nil && s.Version == 1 && months >= MinUpgradeMonths && months <= MaxUpgradeMonths {
			return s, nil
		}
	}
	return Settings{}, fmt.Errorf("invalid %s (version 1 required, reports.default_view must be cards, rows or split, "+
		"runtime.upgrade_months_before_eol must be a whole number from %d to %d)", file, MinUpgradeMonths, MaxUpgradeMonths)
}

// Load reads the settings of the given target only. A detached report has no target and needs no
// filesystem access: it gets the settings of a project without the file.
func Load(dir string) (Settings, error) {
	if dir == "" {
		return defaults(), nil
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Settings{}, errors.New("cannot open project directory for " + file)
	}
	defer root.Close()
	return Read(root)
}

// Resolve gives the opening layout of a report from the settings of the target.
func Resolve(dir string) (View, error) {
	s, err := Load(dir)
	return s.Reports.DefaultView, err
}
