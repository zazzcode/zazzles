package cli

import (
	"encoding/json"
	"math"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"gopkg.in/yaml.v3"
)

// releaseAgeDeclaration is the package manager's minimum release age for a project, saved so a
// replay needs no live files. Minutes 0 means no minimum. Source names where it came from:
// "pnpm-workspace.yaml", ".npmrc", "pnpm-11-default", or "unknown" when the pnpm version that
// supplies the default could not be determined (no policy is then assumed).
type releaseAgeDeclaration struct {
	Minutes int      `json:"minutes"`
	Source  string   `json:"source"`
	Exclude []string `json:"exclude,omitempty"`
}

const maxReleaseAgeMinutes = 10 * 365 * 24 * 60

var (
	releaseAgeExclude = regexp.MustCompile(`^(@[A-Za-z0-9*._~-]+/)?[A-Za-z0-9*._~-]+(@[0-9A-Za-z.+-]+(\|\|[0-9A-Za-z.+-]+)*)?$`)
	pnpmPin           = regexp.MustCompile(`^pnpm@([0-9]+)\.[0-9]+\.[0-9]+`)
)

func validReleaseAge(d *releaseAgeDeclaration) bool {
	if d == nil {
		return true
	}
	switch d.Source {
	case "pnpm-workspace.yaml", ".npmrc", "pnpm-11-default":
	case "unknown":
		if d.Minutes != 0 || len(d.Exclude) != 0 {
			return false
		}
	default:
		return false
	}
	if d.Minutes < 0 || d.Minutes > maxReleaseAgeMinutes || len(d.Exclude) > 10_000 {
		return false
	}
	for _, entry := range d.Exclude {
		if len(entry) > 256 || !releaseAgeExclude.MatchString(entry) {
			return false
		}
	}
	return true
}

// readReleaseAge records the project's minimum release age. pnpm reads minimumReleaseAge
// from pnpm-workspace.yaml (and, before pnpm 11, minimum-release-age from .npmrc); pnpm 11
// defaults to one day. npm reads min-release-age (days) from .npmrc and defaults to none.
func (d *copyDeclarations) readReleaseAge(root *os.Root, project model.Project) {
	dirs := []string{project.Dir}
	for current := project.Dir; current != "." && current != "" && safeRelative(current); {
		current = path.Dir(current)
		dirs = append(dirs, current)
	}
	pnpm := project.Ecosystem == "pnpm"
	major := -1
	var exclude []string
	if pnpm {
		major = pnpmMajor(root, project)
		for _, dir := range dirs {
			data, err := readBoundDeclaration(root, path.Join(dir, "pnpm-workspace.yaml"))
			if err != nil {
				continue
			}
			var config struct {
				Age     *float64 `yaml:"minimumReleaseAge"`
				Exclude []string `yaml:"minimumReleaseAgeExclude"`
			}
			if yaml.Unmarshal(data, &config) != nil {
				d.ReleaseAge = &releaseAgeDeclaration{Source: "unknown"}
				return
			}
			if config.Age != nil {
				d.setReleaseAge(*config.Age, 1, "pnpm-workspace.yaml", config.Exclude)
				return
			}
			exclude = config.Exclude
			break
		}
	}
	if !pnpm || major < 11 {
		key, unit := "min-release-age", 1440.0
		if pnpm {
			key, unit = "minimum-release-age", 1
		}
		for _, dir := range dirs {
			data, err := readBoundDeclaration(root, path.Join(dir, ".npmrc"))
			if err != nil {
				continue
			}
			if value, found := npmrcValue(data, key); found {
				number, err := strconv.ParseFloat(value, 64)
				if err != nil {
					d.ReleaseAge = &releaseAgeDeclaration{Source: "unknown"}
					return
				}
				d.setReleaseAge(number, unit, ".npmrc", nil)
				return
			}
		}
	}
	switch {
	case !pnpm || major >= 0 && major < 11:
	case major >= 11:
		// pnpm 11 applies the workspace's exclusions to its default minimum too.
		d.setReleaseAge(1440, 1, "pnpm-11-default", exclude)
	default:
		d.ReleaseAge = &releaseAgeDeclaration{Source: "unknown"}
	}
}

func (d *copyDeclarations) setReleaseAge(value, unit float64, source string, exclude []string) {
	minutes := value * unit
	if math.IsNaN(minutes) || minutes < 0 || minutes > maxReleaseAgeMinutes {
		d.ReleaseAge = &releaseAgeDeclaration{Source: "unknown"}
		return
	}
	declaration := &releaseAgeDeclaration{Minutes: int(math.Round(minutes)), Source: source}
	for _, entry := range exclude {
		entry = strings.Join(strings.Fields(strings.ReplaceAll(entry, "||", " || ")), "")
		if releaseAgeExclude.MatchString(entry) && len(entry) <= 256 {
			declaration.Exclude = append(declaration.Exclude, entry)
		}
	}
	d.ReleaseAge = declaration
}

// npmrcValue returns the last value an .npmrc assigns to key.
func npmrcValue(data []byte, key string) (string, bool) {
	value, found := "", false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		name, text, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(name) == key {
			value, found = strings.Trim(strings.TrimSpace(text), `"'`), true
		}
	}
	return value, found
}

// pnpmMajor returns the major version of the pnpm that will run: the project's pinned
// packageManager, else the audited tool version. It is -1 when neither is known.
func pnpmMajor(root *os.Root, project model.Project) int {
	if data, err := readBoundDeclaration(root, path.Join(project.Dir, "package.json")); err == nil {
		var manifest struct {
			Pin string `json:"packageManager"`
		}
		if json.Unmarshal(data, &manifest) == nil {
			if match := pnpmPin.FindStringSubmatch(manifest.Pin); match != nil {
				major, _ := strconv.Atoi(match[1])
				return major
			}
		}
	}
	if project.Tool.Name == "pnpm" && model.IsVersion(project.Tool.Version) {
		if major, err := strconv.Atoi(strings.SplitN(project.Tool.Version, ".", 2)[0]); err == nil {
			return major
		}
	}
	return -1
}

// releaseAgeFloor is Audit's own minimum release age in minutes (saved with the run).
func (b bundle) releaseAgeFloor() int {
	if b.candidates == nil || b.candidates.floor <= 0 {
		return 0
	}
	return int(b.candidates.floor / time.Minute)
}

type effectiveAge struct {
	Minutes, Floor int
	Source         string
	Exclude        []string
}

// effectiveReleaseAge is the larger of Audit's floor and the manager's minimum. The manager's
// exclusions travel with it but relax only the manager's part.
func effectiveReleaseAge(manager *releaseAgeDeclaration, floor int) effectiveAge {
	result := effectiveAge{Minutes: floor, Floor: floor, Source: "zazzles-floor"}
	if manager != nil && manager.Minutes > 0 {
		result.Exclude = manager.Exclude
		if manager.Minutes >= floor {
			result.Minutes, result.Source = manager.Minutes, manager.Source
		}
	}
	return result
}

// attachReleaseAge records the effective minimum and its source on an npm or pnpm project.
func (b bundle) attachReleaseAge(index int, project model.Project, candidates *facts.ProjectCandidates) {
	if !nodeCopies(project.Ecosystem) {
		return
	}
	var declarations copyDeclarations
	if ref := b.Manifest.Projects[index].CopyDeclarations; ref != nil {
		declarations, _ = loadCopyDeclarations(b.Raw[ref.Path])
	}
	if age := effectiveReleaseAge(declarations.ReleaseAge, b.releaseAgeFloor()); age.Minutes > 0 {
		candidates.ReleaseAge = &facts.ReleaseAgeRecord{Minutes: age.Minutes, Source: age.Source}
	}
}
