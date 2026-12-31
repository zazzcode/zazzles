package freshness

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
)

// PublicPyPIDefaults records whether a default-index input has a verified public
// configuration. Explicit registry identities in a lock join separately. vars is the
// environment it reads.
func PublicPyPIDefaults(vars sysenv.Vars, project string) bool {
	for _, env := range vars.Environ() {
		key, value, _ := strings.Cut(env, "=")
		if value == "" {
			continue
		}
		switch key {
		case "PIP_INDEX_URL", "UV_INDEX_URL", "UV_DEFAULT_INDEX":
			if !PublicPyPIIndex(value) {
				return false
			}
		case "PIP_EXTRA_INDEX_URL", "PIP_FIND_LINKS", "PIP_NO_INDEX", "UV_EXTRA_INDEX_URL", "UV_INDEX",
			"PIP_CONFIG_FILE", "UV_CONFIG_FILE", "PIPENV_PYPI_MIRROR", "PDM_PYPI_URL", "PDM_CONFIG_FILE", "UV_NO_INDEX", "XDG_CONFIG_DIRS":
			return false
		}
	}
	home, err := vars.HomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return false
	}
	xdg := vars.Get("XDG_CONFIG_HOME")
	if xdg == "" {
		xdg = filepath.Join(home, ".config")
	}
	if !filepath.IsAbs(xdg) {
		return false
	}
	files := []string{"/etc/pip.conf", "/etc/xdg/pip/pip.conf", "/etc/uv/uv.toml", filepath.Join(home, "pip", "pip.ini"),
		filepath.Join(home, ".pip", "pip.conf"), filepath.Join(home, "Library", "Application Support", "pip", "pip.conf"),
		filepath.Join(xdg, "pip", "pip.conf"), filepath.Join(xdg, "uv", "uv.toml"), filepath.Join(xdg, "pdm", "config.toml")}
	if venv := vars.Get("VIRTUAL_ENV"); venv != "" {
		files = append(files, filepath.Join(venv, "pip.conf"))
	}
	for dir := project; ; dir = filepath.Dir(dir) {
		files = append(files, filepath.Join(dir, "uv.toml"), filepath.Join(dir, "pdm.toml"), filepath.Join(dir, "pip.conf"))
		if dir == filepath.Dir(dir) {
			break
		}
	}
	for _, name := range files {
		if _, err := os.Lstat(name); !errors.Is(err, os.ErrNotExist) {
			return false
		}
	}
	return true
}

func PublicPyPIIndex(value string) bool {
	return strings.TrimSuffix(value, "/") == "https://pypi.org/simple"
}

// knownPinLine matches the lines of a requirements file that cannot name an unread package index:
// comments, pins, local paths, hashes, includes, and an index address, which PinSourcesPublic judges.
var knownPinLine = regexp.MustCompile(`^(?:#|[A-Za-z0-9]|\.{0,2}/|-[rc]|--hash[= ]|--require-hashes(?:[ \t]+#.*)?$|(?:-e|-i|--requirement|--constraint|--editable|--index-url)[ \t=])`)

// PinSourcesPublic reports whether every line of each requirements source has a known form and
// names no package index other than public PyPI. A leading UTF-8 byte order mark is removed before
// checking, and any unknown option or unrecognized line form returns false.
func PinSourcesPublic(sources [][]byte) bool {
	for _, data := range sources {
		data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
		// pip also ends a line at these characters, and ConfigLines does not.
		if bytes.ContainsAny(data, "\v\f\x1c\x1d\x1e\u0085\u2028\u2029") {
			return false
		}
		for _, raw := range run.ConfigLines(data) {
			line := strings.TrimSpace(raw)
			if line == "" {
				continue
			}
			if strings.HasSuffix(line, "\\") || !knownPinLine.MatchString(line) {
				return false
			}
			if line[0] != '-' {
				continue
			}
			// pip reads every option on an option line; whitespace followed by # begins a comment.
			fields := strings.Fields(line)
			if comment := slices.IndexFunc(fields, func(f string) bool { return strings.HasPrefix(f, "#") }); comment >= 0 {
				fields = fields[:comment]
			}
			if len(fields) == 0 || slices.ContainsFunc(fields[1:], func(f string) bool { return strings.HasPrefix(f, "-") }) {
				return false
			}
			key, value, hasEq := strings.Cut(fields[0], "=")
			if key == "--index-url" || key == "-i" {
				if hasEq {
					if len(fields) != 1 || !PublicPyPIIndex(value) {
						return false
					}
				} else if len(fields) != 2 || !PublicPyPIIndex(fields[1]) {
					return false
				}
			}
		}
	}
	return true
}
