package platform

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/run"
)

func lockedPythonDrivers(root *os.Root, target string, p model.Project, plan []string) ([]model.PlatformDriver, bool) {
	runtime, runtimeInput := driverRuntimeDeclaration(root, p.Dir, ".python-version")
	var rows []model.PlatformDriver
	partial := len(plan) == 0
	for _, source := range plan {
		file := path.Join(p.Dir, source)
		if !driverSafePath(source) || source == "." {
			partial = true
			continue
		}
		data, err := readDriverInput(root, file, driverInputLimit)
		if err != nil {
			partial = true
			continue
		}
		var drivers []model.PlatformDriver
		var incomplete bool
		switch {
		case source == "Pipfile.lock":
			drivers, incomplete = pipfileDrivers(data, p, file)
		case run.PythonLock(source):
			drivers, incomplete = pythonTOMLDrivers(data, p, file)
		default:
			prepared := run.PreparePython(filepath.Join(target, p.Dir), source)
			switch prepared.Status {
			case "":
				drivers, incomplete = requirementDrivers(prepared.Snapshot, p, source, true)
				for _, line := range prepared.NotAudited {
					if line.Kind != model.LineConstraint {
						skipped, _ := requirementDrivers([]byte(line.Package), p, source, false)
						drivers = append(drivers, skipped...)
					}
					incomplete = true
				}
			case "unpinned":
				drivers, _ = requirementDrivers(data, p, source, false)
				incomplete = true
			default:
				incomplete = true
			}
		}
		partial = partial || incomplete
		for i := range drivers {
			drivers[i].RuntimeVersion = runtime
			drivers[i].RuntimeInput = runtimeInput
		}
		rows = append(rows, drivers...)
	}
	return rows, partial
}

func pipfileDrivers(data []byte, p model.Project, file string) ([]model.PlatformDriver, bool) {
	var lock struct {
		Prod map[string]json.RawMessage `json:"default"`
		Dev  map[string]json.RawMessage `json:"develop"`
	}
	if json.Unmarshal(data, &lock) != nil || lock.Prod == nil && lock.Dev == nil {
		return nil, true
	}
	var rows []model.PlatformDriver
	var incomplete bool
	for i, packages := range []map[string]json.RawMessage{lock.Prod, lock.Dev} {
		for name, raw := range packages {
			if !strings.EqualFold(name, "pymongo") {
				continue
			}
			var pkg struct {
				Version string `json:"version"`
				Markers string `json:"markers"`
			}
			d := newDriverEvidence(p, file, "pymongo", "driver", "python")
			d.Scope = []string{"prod", "dev"}[i]
			if json.Unmarshal(raw, &pkg) == nil {
				d.Version = exactPythonDriverPin(strings.TrimSpace(pkg.Version))
				d.Marker = safeDriverMarker(pkg.Markers)
			}
			if d.Version == "" {
				d.Reason = "locked_version_unresolved"
				incomplete = true
			}
			rows = append(rows, d)
		}
	}
	return rows, incomplete
}

type pythonDriverPackage struct {
	Name              string   `toml:"name"`
	Version           string   `toml:"version"`
	Category          string   `toml:"category"`
	Groups            []string `toml:"groups"`
	Marker            string   `toml:"marker"`
	Markers           any      `toml:"markers"`
	ResolutionMarkers []string `toml:"resolution-markers"`
}

func pythonTOMLDrivers(data []byte, p model.Project, file string) ([]model.PlatformDriver, bool) {
	var lock struct {
		Package  []pythonDriverPackage `toml:"package"`
		Packages []pythonDriverPackage `toml:"packages"`
	}
	if err := toml.Unmarshal(data, &lock); err != nil {
		return nil, true
	}
	entries := lock.Package
	if path.Base(file) == "pylock.toml" {
		entries = lock.Packages
	}
	if entries == nil {
		return nil, true
	}
	var rows []model.PlatformDriver
	var incomplete bool
	for _, entry := range entries {
		if !strings.EqualFold(entry.Name, "pymongo") {
			continue
		}
		driver := newDriverEvidence(p, file, "pymongo", "driver", "python")
		if model.IsPythonVersion(entry.Version) {
			driver.Version = entry.Version
		} else {
			driver.Reason = "locked_version_unresolved"
			incomplete = true
		}
		rows = append(rows, entry.driverVariations(driver)...)
	}
	return rows, incomplete
}

func (entry pythonDriverPackage) driverVariations(driver model.PlatformDriver) []model.PlatformDriver {
	groupMarkers, _ := entry.Markers.(map[string]any)
	groups := slices.Clone(entry.Groups)
	if len(groups) == 0 && entry.Category != "" {
		groups = []string{entry.Category}
	}
	if len(groups) == 0 && len(groupMarkers) != 0 {
		groups = slices.Sorted(maps.Keys(groupMarkers))
	}
	if len(groups) == 0 {
		groups = []string{""}
	}
	resolution := entry.ResolutionMarkers
	if len(resolution) == 0 {
		resolution = []string{""}
	}
	common, _ := entry.Markers.(string)
	var rows []model.PlatformDriver
	for _, group := range groups {
		groupMarker, _ := groupMarkers[group].(string)
		for _, variant := range resolution {
			row := driver
			row.Scope = pythonDriverScope(group)
			row.Marker = markerConjunction(entry.Marker, common, groupMarker, variant)
			rows = append(rows, row)
		}
	}
	return rows
}

func pythonDriverScope(group string) string {
	switch strings.ToLower(group) {
	case "main", "default", "prod", "production":
		return "prod"
	case "":
		return "unknown"
	}
	if run.PythonInputScope(".", group) == "dev" {
		return "dev"
	}
	return "unknown"
}

var (
	pythonDriverPin      = regexp.MustCompile(`^==[ \t]*([^ \t;#=]+)$`)
	pymongoRequirement   = regexp.MustCompile(`(?i)^pymongo(?:\[[a-z0-9_,. \t-]+\])?(?:$|([ \t<>=!~@#].*))`)
	driverMarkerText     = regexp.MustCompile(`^[a-zA-Z0-9_. ,<>=!()'"*+-]+$`)
	driverMarkerVariable = regexp.MustCompile(`\b(?:implementation_name|implementation_version|os_name|platform_machine|platform_release|platform_system|platform_version|python_full_version|platform_python_implementation|python_version|sys_platform|extra|extras|dependency_groups)\b`)
	driverMarkerOperator = regexp.MustCompile(`\b(?:and|or|not|in)\b`)
	driverMarkerLiteral  = regexp.MustCompile(`'[^']*'|"[^"]*"`)
	driverMarkerVersion  = regexp.MustCompile(`^[0-9]{1,4}(?:\.[0-9]{1,4}){0,4}(?:\.\*)?$`)
)

func exactPythonDriverPin(value string) string {
	parts := pythonDriverPin.FindStringSubmatch(value)
	if len(parts) > 1 && model.IsPythonVersion(parts[1]) {
		return parts[1]
	}
	return ""
}

func requirementDrivers(data []byte, p model.Project, input string, validated bool) ([]model.PlatformDriver, bool) {
	file, scope := path.Join(p.Dir, input), run.PythonInputScope(p.Dir, input)
	var rows []model.PlatformDriver
	reader := bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	lines := bufio.NewScanner(reader)
	lines.Buffer(make([]byte, 4096), 1024*1024)
	for lines.Scan() {
		nameAndPin, marker, _ := strings.Cut(strings.TrimSpace(lines.Text()), ";")
		parts := pymongoRequirement.FindStringSubmatch(nameAndPin)
		if len(parts) == 0 {
			continue
		}
		row := newDriverEvidence(p, file, "pymongo", "driver", "python")
		row.Scope, row.Marker = scope, safeDriverMarker(marker)
		if validated {
			row.Version = exactPythonDriverPin(strings.TrimSpace(parts[1]))
		}
		if row.Version == "" {
			row.Reason = "requirements_not_fully_pinned"
		}
		rows = append(rows, row)
	}
	return rows, lines.Err() != nil
}

func markerConjunction(markers ...string) string {
	var known []string
	for _, marker := range markers {
		if value := safeDriverMarker(marker); value != "" && !slices.Contains(known, value) {
			known = append(known, value)
		}
	}
	if len(known) <= 1 {
		return strings.Join(known, "")
	}
	return "(" + strings.Join(known, ") and (") + ")"
}

func safeDriverMarker(marker string) string {
	marker = strings.TrimSpace(marker)
	if marker == "" {
		return ""
	}
	if len(marker) <= 256 && driverMarkerText.MatchString(marker) && driverMarkerVariable.MatchString(marker) {
		unquoted := driverMarkerLiteral.ReplaceAllString(marker, "")
		tokens := driverMarkerOperator.ReplaceAllString(driverMarkerVariable.ReplaceAllString(unquoted, ""), "")
		valid := strings.Trim(tokens, " ()<>!=~") == ""
		for _, quoted := range driverMarkerLiteral.FindAllString(marker, -1) {
			name := strings.ToLower(quoted[1 : len(quoted)-1])
			if !driverMarkerVersion.MatchString(name) && !slices.Contains([]string{
				"linux", "darwin", "win32", "windows", "posix", "nt", "java", "cpython", "pypy",
				"arm64", "aarch64", "amd64", "x86_64", "i686", "freebsd", "openbsd",
			}, name) {
				valid = false
				break
			}
		}
		if valid {
			return marker
		}
	}
	sum := sha256.Sum256([]byte(marker))
	return "marker-sha256-" + hex.EncodeToString(sum[:])
}
