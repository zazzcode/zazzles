package freshness

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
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

// PyprojectNamesNoIndex reports whether no pyproject.toml of the project and its parents names an
// index in the settings of uv, pip-tools, PDM or Poetry. One that cannot be read may name one.
func PyprojectNamesNoIndex(project string) bool {
	for dir := project; ; dir = filepath.Dir(dir) {
		name := filepath.Join(dir, "pyproject.toml")
		if _, err := os.Lstat(name); !errors.Is(err, os.ErrNotExist) {
			data, err := run.ReadRegular(name)
			var file struct{ Tool map[string]any }
			if err != nil || toml.Unmarshal(data, &file) != nil {
				return false
			}
			for _, tool := range []string{"uv", "pip-tools", "pdm", "poetry"} {
				if namesIndex(file.Tool[tool]) {
					return false
				}
			}
		}
		if dir == filepath.Dir(dir) {
			return true
		}
	}
}

// namesIndex looks in a tool's table and the tables in it, such as tool.uv.pip. pip-tools also takes
// underscores in names, and arguments for pip, which are not read and may name an index.
func namesIndex(settings any) bool {
	table, _ := settings.(map[string]any)
	for key, value := range table {
		if text, ok := value.(string); ok && PublicPyPIIndex(text) {
			continue
		}
		switch strings.ReplaceAll(key, "_", "-") {
		case "index", "index-url", "extra-index-url", "default-index", "find-links", "source", "pip-args":
			return true
		case "pip", "compile", "sync":
			if namesIndex(value) {
				return true
			}
		}
	}
	return false
}

func PublicPyPIIndex(value string) bool {
	return strings.TrimSuffix(value, "/") == "https://pypi.org/simple"
}

// PinSourcesPublic checks source directives removed by the native audit snapshot.
func PinSourcesPublic(sources [][]byte) bool {
	for _, data := range sources {
		for _, raw := range run.ConfigLines(data) {
			line := strings.TrimSpace(raw)
			if strings.HasSuffix(line, "\\") {
				return false
			}
			key, value, _ := strings.Cut(line, "=")
			if fields := strings.Fields(key); len(fields) > 1 {
				key, value = fields[0], fields[1]
			}
			switch strings.TrimSpace(key) {
			case "--index-url", "-i":
				if !PublicPyPIIndex(strings.TrimSpace(value)) {
					return false
				}
			case "--extra-index-url", "--find-links", "-f", "--no-index", "--trusted-host":
				return false
			}
		}
	}
	return true
}
