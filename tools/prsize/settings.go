package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
)

// defaultSettings is the repository-relative settings file.
const defaultSettings = ".zazz/settings.json"

// settingsSection is this tool's object in the settings file. Other sections
// belong to other tools and are not read.
const settingsSection = "pull_request_size"

// Settings are the size rules a repository sets for its own pull requests.
// A pull request at MaxFiles counted files fails the check unless it declares
// an exception; the other limits only warn.
type Settings struct {
	MaxFiles     int      `json:"max_files_per_pr"`
	WarnFiles    int      `json:"warn_files_per_pr"`
	WarnFixtures int      `json:"warn_fixtures_per_pr"`
	FixtureDirs  []string `json:"fixture_dirs"`
	Excluded     []string `json:"excluded_files"`
	Mirrors      []Mirror `json:"mirrors"`
}

// Mirror names a directory of published copies and the directory of their
// sources. A copy counts as a mirror only while it matches its source.
type Mirror struct {
	Copies  string `json:"copies"`
	Sources string `json:"sources"`
}

// Applied records which settings measured a pull request.
type Applied struct {
	File   string `json:"file"`
	Commit string `json:"commit"`
	Settings
}

func cleanPath(name string) bool {
	return name != "" && name != "." && name != ".." && !path.IsAbs(name) && path.Clean(name) == name && !strings.HasPrefix(name, "../")
}

// loadSettings reads the settings from the base commit, so a pull request
// cannot change the limits it is measured against. A pull request that
// introduces the file is measured by its own copy.
func loadSettings(dir, base, head, name string) (Applied, error) {
	var zero Applied
	if !cleanPath(name) {
		return zero, fmt.Errorf("settings path %q is not a clean repository path", name)
	}
	for _, commit := range []string{base, head} {
		entry, err := git(dir, "ls-tree", "-z", "--full-tree", commit, "--", name)
		if err != nil {
			return zero, err
		}
		if len(entry) == 0 {
			continue
		}
		data, err := git(dir, "cat-file", "blob", commit+":"+name)
		if err != nil {
			return zero, err
		}
		settings, err := parseSettings(data)
		if err != nil {
			return zero, fmt.Errorf("%s at %s: %w", name, commit, err)
		}
		return Applied{File: name, Commit: commit, Settings: settings}, nil
	}
	return zero, fmt.Errorf("no settings file %s in the base or the head", name)
}

func parseSettings(data []byte) (Settings, error) {
	var zero, settings Settings
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(data, &sections); err != nil {
		return zero, err
	}
	section, ok := sections[settingsSection]
	if !ok {
		return zero, fmt.Errorf("no %s section", settingsSection)
	}
	decoder := json.NewDecoder(bytes.NewReader(section))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&settings); err != nil {
		return zero, fmt.Errorf("%s: %w", settingsSection, err)
	}
	return settings, settings.validate()
}

func (s Settings) validate() error {
	if s.WarnFiles < 1 || s.MaxFiles <= s.WarnFiles || s.WarnFixtures < 1 {
		return errors.New("limits need 0 < warn_files_per_pr < max_files_per_pr and warn_fixtures_per_pr above 0")
	}
	for _, name := range s.FixtureDirs {
		if !cleanPath(name) || strings.Contains(name, "/") {
			return fmt.Errorf("fixture directory %q is not a directory name", name)
		}
	}
	for _, name := range s.Excluded {
		if !cleanPath(name) {
			return fmt.Errorf("excluded file %q is not a clean repository path", name)
		}
	}
	for _, m := range s.Mirrors {
		copies, isDir := strings.CutSuffix(m.Copies, "/")
		sources, fromDir := strings.CutSuffix(m.Sources, "/")
		if !isDir || !fromDir || !cleanPath(copies) || !cleanPath(sources) || copies == sources {
			return fmt.Errorf("mirror %q of %q needs two different directories ending in /", m.Copies, m.Sources)
		}
	}
	return nil
}
