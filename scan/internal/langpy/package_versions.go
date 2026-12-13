package langpy

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

var pyYAMLRequirement = regexp.MustCompile(`(?i)^\s*py[-_]?yaml(?:\[[^\]]*\])?\s*==\s*([0-9]+\.[0-9]+(?:\.[0-9]+)?)\s*(?:[;#].*)?$`)
var pythonExactVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+(?:\.[0-9]+)?$`)

// pythonDirVersion is the PyYAML pin of one directory and whether the
// directory has a manifest at all.
type pythonDirVersion struct {
	version string
	found   bool
}

// pyYAMLVersion returns the exact PyYAML pin of the nearest directory that
// has a manifest. Each directory is read once per source set.
func (s *pythonSet) pyYAMLVersion(file string) string {
	dir := filepath.Dir(filepath.FromSlash(file))
	for {
		abs := filepath.Join(s.root, dir)
		pin, cached := s.packageVersions[abs]
		if !cached {
			pin.version, pin.found = pythonPackageVersion(abs, s.acquisition)
			if s.packageVersions == nil {
				s.packageVersions = map[string]pythonDirVersion{}
			}
			s.packageVersions[abs] = pin
		}
		if pin.found {
			return pin.version
		}
		if dir == "." {
			return ""
		}
		dir = filepath.Dir(dir)
	}
}

func pythonPackageVersion(dir string, inputs *analysis.InputRecorder) (string, bool) {
	var before os.FileInfo
	recordDir := dir
	if inputs != nil {
		recordDir, _ = filepath.Abs(dir)
		before, _ = os.Lstat(dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		inputs.ObserveError(recordDir, "package_directory", err)
		return "", false
	}
	if inputs != nil {
		children := make([]analysis.InputDirectoryEntry, 0, len(entries))
		for _, entry := range entries {
			children = append(children, analysis.InputDirEntry(entry))
		}
		inputs.ObserveDirectory(recordDir, "package_directory", children)
		inputs.ObserveDirectoryAlias(recordDir)
		after, _ := os.Lstat(dir)
		if !analysis.SameInputFile(before, after) || !before.IsDir() {
			inputs.ObserveFailure(recordDir, "package_directory", "changed", "directory_changed")
		}
	}
	found, unavailable := false, false
	pins := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		requirements := strings.HasPrefix(name, "requirements") && strings.HasSuffix(name, ".txt")
		if !requirements && name != "poetry.lock" && name != "uv.lock" {
			continue
		}
		found = true
		data, ok := readPythonManifest(dir, recordDir, entry, inputs)
		if !ok {
			unavailable = true
			continue
		}
		if requirements {
			for _, line := range strings.Split(data, "\n") {
				if m := pyYAMLRequirement.FindStringSubmatch(line); m != nil {
					pins[m[1]] = true
				}
			}
		} else {
			addPythonLockPins(data, pins)
		}
	}
	if !unavailable && len(pins) == 1 {
		for pin := range pins {
			return pin, true
		}
	}
	return "", found
}

func readPythonManifest(dir, recordDir string, entry os.DirEntry, inputs *analysis.InputRecorder) (string, bool) {
	const limit = 1 << 20
	const role = "package_manifest"
	path := filepath.Join(dir, entry.Name())
	record := ""
	if recordDir != "" {
		record = filepath.Join(recordDir, entry.Name())
	}
	info, err := entry.Info()
	if err != nil {
		inputs.ObserveError(record, role, err)
		return "", false
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		inputs.ObserveFailure(record, role, "excluded", "file_type_or_size")
		return "", false
	}
	file, err := os.Open(path)
	if err != nil {
		inputs.ObserveError(record, role, err)
		return "", false
	}
	defer file.Close()
	current, err := file.Stat()
	if err != nil || !os.SameFile(info, current) {
		inputs.ObserveFailure(record, role, "changed", "input_changed_during_read")
		return "", false
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if inputs != nil {
		switch {
		case err != nil:
			inputs.ObserveError(record, role, err)
		case len(data) > limit:
			inputs.ObserveFailure(record, role, "partial", "file_size_limit")
		default:
			after, _ := os.Lstat(path)
			inputs.ObserveRead(record, role, data, info, after)
		}
	}
	return string(data), err == nil && len(data) <= limit
}

func addPythonLockPins(data string, pins map[string]bool) {
	var inPackage bool
	var name, version string
	flush := func() {
		if inPackage && strings.EqualFold(name, "pyyaml") && pythonExactVersion.MatchString(version) {
			pins[version] = true
		}
	}
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			flush()
			inPackage, name, version = line == "[[package]]", "", ""
			continue
		}
		if !inPackage {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value, _, _ = strings.Cut(strings.TrimSpace(value), "#")
		value = strings.TrimSpace(value)
		if len(value) < 2 || value[0] != '"' || value[len(value)-1] != '"' {
			continue
		}
		switch strings.TrimSpace(key) {
		case "name":
			name = value[1 : len(value)-1]
		case "version":
			version = value[1 : len(value)-1]
		}
	}
	flush()
}
