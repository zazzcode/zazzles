package freshness

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/run"
)

// PublicPyPIDefaults records whether a default-index input has a verified public
// configuration. Explicit registry identities in a lock join separately.
func PublicPyPIDefaults(project string) bool {
	for _, env := range os.Environ() {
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
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return false
	}
	xdg := os.Getenv("XDG_CONFIG_HOME")
	if xdg == "" {
		xdg = filepath.Join(home, ".config")
	}
	if !filepath.IsAbs(xdg) {
		return false
	}
	files := []string{"/etc/pip.conf", "/etc/xdg/pip/pip.conf", "/etc/uv/uv.toml", filepath.Join(home, "pip", "pip.ini"),
		filepath.Join(home, ".pip", "pip.conf"), filepath.Join(home, "Library", "Application Support", "pip", "pip.conf"),
		filepath.Join(xdg, "pip", "pip.conf"), filepath.Join(xdg, "uv", "uv.toml"), filepath.Join(xdg, "pdm", "config.toml")}
	if venv := os.Getenv("VIRTUAL_ENV"); venv != "" {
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
