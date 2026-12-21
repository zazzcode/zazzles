// Package projectsettings reads versioned settings from an explicit application root.
package projectsettings

import (
	"errors"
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
}

const file = ".zazzles/settings.yaml"

// Read accepts an absent file but never treats an invalid one as missing.
func Read(root *os.Root) (Settings, error) {
	var s Settings
	s.Reports.DefaultView = Cards
	err := sensitivefields.Decode(root, file, &s)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	switch s.Reports.DefaultView {
	case Cards, Rows, Split:
		if err == nil && s.Version == 1 {
			return s, nil
		}
	}
	return Settings{}, errors.New("invalid " + file + " (version 1 required, reports.default_view must be cards, rows or split)")
}

// Resolve reads only the given target. Detached reports need no filesystem access.
func Resolve(dir string) (View, error) {
	if dir == "" {
		return Cards, nil
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", errors.New("cannot open project directory for " + file)
	}
	defer root.Close()
	s, err := Read(root)
	return s.Reports.DefaultView, err
}
