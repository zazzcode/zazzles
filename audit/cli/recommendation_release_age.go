package cli

import (
	"encoding/json"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/run"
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
	if d.Minutes < 0 || d.Minutes > run.MaxReleaseAgeMinutes || len(d.Exclude) > 10_000 {
		return false
	}
	for _, entry := range d.Exclude {
		if len(entry) > 256 || !releaseAgeExclude.MatchString(entry) {
			return false
		}
	}
	return true
}

// readReleaseAge records the project's minimum release age from the settings and directories
// the read-only gate validated (run.ReleaseAgeSettings, run.ReleaseAgeDirs). pnpm reads
// minimumReleaseAge from the nearest pnpm-workspace.yaml (and, before pnpm 11,
// minimum-release-age from .npmrc); pnpm 11 defaults to one day. npm reads min-release-age
// (days) from .npmrc and defaults to none. It marks the declaration as checked.
func (d *copyDeclarations) readReleaseAge(root *os.Root, project model.Project) {
	d.ReleaseAgeChecked = true
	pnpm := project.Ecosystem == "pnpm"
	major := -1
	if pnpm {
		major = pnpmMajor(root, project)
	}
	// Rule: an unreadable value is recorded as unknown, never as absent; the gate refuses
	// such a file first, so this branch is only a guard.
	unknown := func() { d.ReleaseAge = &releaseAgeDeclaration{Source: "unknown"} }
	var exclude []string
	for _, setting := range run.ReleaseAgeSettings(project.Ecosystem) {
		if setting.BeforePNPM11 && major >= 11 {
			continue
		}
		for _, dir := range run.ReleaseAgeDirs(project.Dir) {
			data, err := readBoundDeclaration(root, path.Join(dir, setting.File))
			if err != nil {
				continue
			}
			value, found, readable := run.ReleaseAgeValue(setting.File, data, setting.Key)
			workspace := setting.File == "pnpm-workspace.yaml"
			if workspace {
				var config struct {
					Exclude []string `yaml:"minimumReleaseAgeExclude"`
				}
				if !readable || yaml.Unmarshal(data, &config) != nil {
					unknown()
					return
				}
				exclude = config.Exclude
			}
			if !found {
				if workspace {
					// The nearest workspace file is the workspace's own.
					break
				}
				continue
			}
			minutes, valid := run.ParseReleaseAge(value, setting.Unit)
			if !valid {
				unknown()
				return
			}
			if !workspace {
				exclude = nil
			}
			d.setReleaseAge(minutes, setting.File, exclude)
			return
		}
	}
	switch {
	case !pnpm || major >= 0 && major < 11:
	case major >= 11:
		// pnpm 11 applies the workspace's exclusions to its default minimum too.
		d.setReleaseAge(1440, "pnpm-11-default", exclude)
	default:
		unknown()
	}
}

func (d *copyDeclarations) setReleaseAge(minutes int, source string, exclude []string) {
	declaration := &releaseAgeDeclaration{Minutes: minutes, Source: source}
	for _, entry := range exclude {
		entry = strings.Join(strings.Fields(strings.ReplaceAll(entry, "||", " || ")), "")
		if releaseAgeExclude.MatchString(entry) && len(entry) <= 256 {
			declaration.Exclude = append(declaration.Exclude, entry)
		}
	}
	d.ReleaseAge = declaration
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

// releaseAgePolicy is the normalized policy record of an npm or pnpm project, written from the
// saved declaration and the saved floor so a replay reproduces it. It is nil when the
// declaration was not captured: replay never infers a policy.
func (b bundle) releaseAgePolicy(index int, project model.Project) *model.ReleaseAgePolicy {
	if !nodeCopies(project.Ecosystem) || index >= len(b.Manifest.Projects) {
		return nil
	}
	ref := b.Manifest.Projects[index].CopyDeclarations
	if ref == nil {
		return nil
	}
	declarations, ok := loadCopyDeclarations(b.Raw[ref.Path])
	// Rule: a declaration file of an earlier build without release_age_checked holds a
	// captured policy only when it records release_age.
	if !ok || !declarations.ReleaseAgeChecked && declarations.ReleaseAge == nil {
		return nil
	}
	policy := &model.ReleaseAgePolicy{Declared: model.ReleaseAgeValue{State: "none"}}
	switch d := declarations.ReleaseAge; {
	case d == nil:
	case d.Source == "unknown":
		policy.Declared = model.ReleaseAgeValue{State: "unknown"}
	case d.Minutes == 0:
		policy.Declared = model.ReleaseAgeValue{State: "disabled", Source: d.Source}
	default:
		policy.Declared = model.ReleaseAgeValue{Minutes: new(d.Minutes), Source: d.Source}
	}
	if b.candidates == nil {
		policy.Effective = model.ReleaseAgeValue{State: "not_applied"}
		return policy
	}
	age := effectiveReleaseAge(declarations.ReleaseAge, b.releaseAgeFloor())
	policy.FloorMinutes = new(age.Floor)
	policy.Effective = model.ReleaseAgeValue{Minutes: new(age.Minutes), Source: age.Source}
	return policy
}

// attachReleaseAgePolicies writes projects[].release_age_policy for every npm or pnpm project.
func (b bundle) attachReleaseAgePolicies(f *model.Findings) {
	for i := range f.Projects {
		f.Projects[i].ReleaseAgePolicy = b.releaseAgePolicy(i, f.Projects[i])
	}
}
