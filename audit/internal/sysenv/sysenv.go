// Package sysenv is the process environment an audit reads: its variables, the home directory
// they name and the executables on their PATH. The zero Vars reads the process's own
// environment, so a command run with it behaves as it always has. A command given its own Vars
// reads nothing from the process environment, which lets tests run commands side by side.
package sysenv

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Vars is one environment, in os.Environ form. The zero Vars is the process environment; a
// Vars made by Of is meant for tests, and its PATH search follows Unix rules.
type Vars struct {
	list []string
	own  bool
}

// Own reports whether v holds its own variables rather than reading the process environment.
func (v Vars) Own() bool { return v.own }

// Of returns an environment holding exactly list, in os.Environ form. A later entry for a
// name overrides an earlier one, as it does for a child process.
func Of(list []string) Vars {
	return Vars{list: slices.Clone(list), own: true}
}

// Environ returns a copy of the variables in os.Environ form.
func (v Vars) Environ() []string {
	if !v.own {
		return os.Environ()
	}
	return slices.Clone(v.list)
}

// Lookup returns a variable's value and whether it is set, as os.LookupEnv does.
func (v Vars) Lookup(name string) (string, bool) {
	if !v.own {
		return os.LookupEnv(name)
	}
	for i := len(v.list) - 1; i >= 0; i-- {
		key, value, _ := strings.Cut(v.list[i], "=")
		if sameName(key, name) {
			return value, true
		}
	}
	return "", false
}

// Get returns a variable's value, or "" when it is unset, as os.Getenv does.
func (v Vars) Get(name string) string {
	value, _ := v.Lookup(name)
	return value
}

// HomeDir returns the home directory the variables name, as os.UserHomeDir does.
func (v Vars) HomeDir() (string, error) {
	if !v.own {
		return os.UserHomeDir()
	}
	name, missing := "HOME", "$HOME is not defined"
	switch runtime.GOOS {
	case "windows":
		name, missing = "USERPROFILE", "%userprofile% is not defined"
	case "plan9":
		name, missing = "home", "$home is not defined"
	}
	if home := v.Get(name); home != "" {
		return home, nil
	}
	switch runtime.GOOS {
	case "android":
		return "/sdcard", nil
	case "ios":
		return "/", nil
	}
	return "", errors.New(missing)
}

// LookPath finds an executable on the variables' PATH, as exec.LookPath does on Unix. Like
// exec.LookPath it returns an error for a match found through a relative PATH entry.
func (v Vars) LookPath(file string) (string, error) {
	if !v.own {
		return exec.LookPath(file)
	}
	if strings.Contains(file, string(filepath.Separator)) {
		if executable(file) {
			return file, nil
		}
		return "", &exec.Error{Name: file, Err: exec.ErrNotFound}
	}
	for _, dir := range filepath.SplitList(v.Get("PATH")) {
		if dir == "" {
			dir = "."
		}
		path := filepath.Join(dir, file)
		if !executable(path) {
			continue
		}
		if !filepath.IsAbs(path) {
			return path, &exec.Error{Name: file, Err: exec.ErrDot}
		}
		return path, nil
	}
	return "", &exec.Error{Name: file, Err: exec.ErrNotFound}
}

func executable(path string) bool {
	stat, err := os.Stat(path)
	return err == nil && !stat.IsDir() && stat.Mode()&fs.FileMode(0o111) != 0
}

// sameName compares variable names as the platform does: without case on Windows.
func sameName(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
