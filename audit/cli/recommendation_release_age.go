package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/run"
	"github.com/zazzcode/zazzles/audit/internal/sysenv"
	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// releaseAgeDeclaration is the package manager's minimum release age for a project, saved so a
// replay needs no live files. Minutes 0 means no minimum. Source names where it came from:
// "pnpm-workspace.yaml", ".npmrc", "pnpm-11-default", ".yarnrc.yml", one of Yarn's default
// sources (model.YarnDefaultPackageManager, YarnDefaultYarnPath, YarnDefaultLockfile), or
// "unknown" when the pnpm version that supplies the default could not be determined, or Yarn's
// gate could not be read (no policy is then assumed).
type releaseAgeDeclaration struct {
	Minutes int      `json:"minutes"`
	Source  string   `json:"source"`
	Exclude []string `json:"exclude,omitempty"`
}

var pnpmPin = regexp.MustCompile(`^pnpm@([0-9]+)\.[0-9]+\.[0-9]+`)

func validReleaseAge(d *releaseAgeDeclaration) bool {
	if d == nil {
		return true
	}
	switch d.Source {
	case "pnpm-workspace.yaml", ".npmrc", "pnpm-11-default", yarnSettings:
	case model.YarnDefaultPackageManager, model.YarnDefaultYarnPath, model.YarnDefaultLockfile:
		// Rule: a default is one day, never disabled, and has no exclusions.
		if d.Minutes != run.YarnDefaultGateMinutes || len(d.Exclude) != 0 {
			return false
		}
	case "unknown":
		if d.Minutes != 0 || len(d.Exclude) != 0 {
			return false
		}
	default:
		return false
	}
	if d.Minutes < 0 || d.Minutes > model.MaxReleaseAgeMinutes || len(d.Exclude) > 10_000 {
		return false
	}
	for _, entry := range d.Exclude {
		if normalized, ok := run.NormalizeReleaseAgeExclude(entry); !ok || normalized != entry {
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
			if setting.File == "pnpm-workspace.yaml" {
				age, ok := run.WorkspaceReleaseAge(data)
				switch {
				case !ok:
					unknown()
					return
				case age.Found:
					d.setReleaseAge(age.Minutes, setting.File, age.Exclude)
					return
				}
				// The nearest workspace file is the workspace's own.
				exclude = age.Exclude
				break
			}
			value, found, _ := run.ReleaseAgeValue(setting.File, data, setting.Key)
			if !found {
				continue
			}
			minutes, valid := run.ParseReleaseAge(value, setting.Unit)
			if !valid {
				unknown()
				return
			}
			d.setReleaseAge(minutes, setting.File, nil)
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

// yarnSettings is the Berry settings file that holds npmMinimalAgeGate.
const yarnSettings = ".yarnrc.yml"

// readYarnReleaseAge records a Yarn project's minimum release age (D-9 of Audit 06) and returns
// the limits it gives. A v1 lockfile has no such setting. For Berry, npmMinimalAgeGate is read
// from the nearest .yarnrc.yml that sets it in the project directory or an ancestor inside the
// repository, the locations of Audit 12; a per-scope gate in any of them raises the minimum to the
// longest. A gate Yarn refuses, or a file that cannot be read, is unknown, never absent. Without
// the key, Yarn's default applies when the project uses Yarn 4.15 or later (yarnDefaultSource,
// #402). YARN_NPM_MINIMAL_AGE_GATE is not read; a gate in a .yarnrc.yml outside the repository
// is stated, not read.
func (d *copyDeclarations) readYarnReleaseAge(vars sysenv.Vars, root *os.Root, target string, project model.Project, lock []byte) []string {
	d.ReleaseAgeChecked = true
	parsed, err := yarnlock.Read(lock)
	if err != nil || parsed.Format != yarnlock.Berry {
		return nil
	}
	var limits []string
	found, scoped, pathSet := false, false, false
	minutes, longest := 0, 0
	yarnPath := ""
	for _, dir := range run.ReleaseAgeDirs(project.Dir) {
		name := path.Join(dir, yarnSettings)
		if _, err := root.Lstat(name); errors.Is(err, os.ErrNotExist) {
			continue
		}
		data, err := readBoundDeclaration(root, name)
		gate, ok := run.YarnReleaseAge(data)
		if err != nil || !ok {
			d.ReleaseAge = &releaseAgeDeclaration{Source: "unknown"}
			return []string{yarnReleaseAgeInvalidLimit}
		}
		if gate.Found && !found {
			found, minutes = true, gate.Minutes
		}
		if gate.Scoped {
			scoped, longest = true, max(longest, gate.ScopedMinutes)
		}
		// The nearest .yarnrc.yml that sets yarnPath is the one Yarn reads, even when its value
		// cannot be read.
		if gate.YarnPathSet && !pathSet {
			pathSet, yarnPath = true, gate.YarnPath
		}
	}
	limits = append(limits, yarnGateOutside(vars, target, project.Dir)...)
	source := yarnSettings
	if !found {
		if evidence, limit := yarnDefaultSource(project.Tool.Pinned, yarnPath, parsed.Version); evidence != "" {
			found, minutes, source = true, run.YarnDefaultGateMinutes, evidence
		} else {
			limits = append(limits, limit)
		}
	}
	if scoped {
		limits = append(limits, yarnReleaseAgeScopeLimit)
	}
	if longest > minutes {
		// A per-scope gate of zero disables nothing beyond its scope, so only a positive one
		// sets the project's minimum, and only when it is longer than the top-level gate or
		// Yarn's default.
		minutes, source, found = longest, yarnSettings, true
	}
	if found {
		d.setReleaseAge(minutes, source, nil)
	}
	return limits
}

// yarnDefaultSource returns the source of Yarn's default release age for a Berry project without
// npmMinimalAgeGate, or "" and the limit that says why the default is not applied (#402). The
// Yarn that runs decides: yarnPath, which Yarn executes in place of itself, then the project's
// own packageManager pin (one in an ancestor package.json is not read). A readable pin to a Yarn
// before 4.15.0 has no default and wins over the lockfile, with its own limit. A pin whose
// version cannot be read (a release file without a version such as yarn-berry.cjs, a prerelease
// of 4.15.0 or earlier, a range, a URL) is unknown, and the next evidence decides; so is a Yarn 1
// pin, since Yarn 1 cannot have written a Berry lockfile; a pin of another manager is no Yarn
// pin. Without a readable pin, a lockfile at metadata 10 or later shows that Yarn 4.15 or later
// wrote it. An older Yarn at install only makes Audit stricter than Yarn.
func yarnDefaultSource(pin, yarnPath string, metadata int) (source, limit string) {
	releaseVersion, releaseFound := yarnlock.ReleaseVersion(yarnPath)
	pinVersion, pinFound := yarnlock.PinVersion(pin)
	for _, evidence := range []struct {
		version string
		found   bool
		source  string
	}{
		{releaseVersion, releaseFound, model.YarnDefaultYarnPath},
		{pinVersion, pinFound, model.YarnDefaultPackageManager},
	} {
		if !evidence.found || strings.HasPrefix(evidence.version, "1.") {
			continue
		}
		applies, known := run.YarnDefaultGate(evidence.version)
		if !known {
			continue
		}
		if applies {
			return evidence.source, ""
		}
		return "", yarnReleaseAgeEarlierLimit
	}
	if metadata >= 10 {
		return model.YarnDefaultLockfile, ""
	}
	return "", yarnReleaseAgeDefaultLimit
}

// yarnGateOutside returns the limits for the .yarnrc.yml files Yarn reads outside the
// repository (in the home directory or above the target): a gate set there is stated and not
// read, and a file there that cannot be read (not a regular file, too large, not valid YAML or a
// gate Yarn refuses) leaves the gate there unknown.
func yarnGateOutside(vars sysenv.Vars, target, dir string) []string {
	home, err := vars.HomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return nil
	}
	set, unreadable := false, false
	for _, file := range freshness.YarnSettingsFiles(home, filepath.Join(target, dir)) {
		if filepath.Base(file) != yarnSettings {
			continue
		}
		if rel, err := filepath.Rel(target, file); err == nil && filepath.IsLocal(rel) {
			continue
		}
		stat, err := os.Lstat(file)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !stat.Mode().IsRegular() || stat.Size() > copyFileLimit {
			unreadable = true
			continue
		}
		data, err := os.ReadFile(file)
		gate, ok := run.YarnReleaseAge(data)
		unreadable = unreadable || err != nil || !ok
		set = set || err == nil && ok && (gate.Found || gate.Scoped)
	}
	var limits []string
	if set {
		limits = append(limits, yarnReleaseAgeOutsideLimit)
	}
	if unreadable {
		limits = append(limits, yarnReleaseAgeOutsideUnknownLimit)
	}
	return limits
}

func (d *copyDeclarations) setReleaseAge(minutes int, source string, exclude []string) {
	d.ReleaseAge = &releaseAgeDeclaration{Minutes: minutes, Source: source, Exclude: exclude}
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

// attachReleaseAge records the effective minimum and its source on a Node project.
func (b bundle) attachReleaseAge(index int, project model.Project, candidates *facts.ProjectCandidates) {
	if !model.NodeEcosystem(project.Ecosystem) {
		return
	}
	var declarations copyDeclarations
	if ref := b.Manifest.Projects[index].CopyDeclarations; ref != nil {
		declarations, _ = loadCopyDeclarations(b.Raw[ref.Path])
	}
	if age := effectiveReleaseAge(declarations.ReleaseAge, b.releaseAgeFloor()); age.Minutes > 0 {
		candidates.ReleaseAge = &facts.ReleaseAgeRecord{Minutes: age.Minutes, Source: age.Source, FloorMinutes: age.Floor, Exclude: age.Exclude,
			NewUnchecked: b.setsOverrides(index, project)}
	}
}

// setsOverrides reports whether a Node project sets a root override of any form (npm or pnpm
// overrides, Yarn resolutions), or may set one because its declarations could not be read.
func (b bundle) setsOverrides(index int, project model.Project) bool {
	var declarations copyDeclarations
	if ref := b.Manifest.Projects[index].CopyDeclarations; ref != nil {
		declarations, _ = loadCopyDeclarations(b.Raw[ref.Path])
	}
	overrides, incomplete := b.nodeOverrides(index, project, declarations)
	return len(overrides)+len(declarations.UncapturedOverrides)+len(declarations.Reasons) > 0 || incomplete ||
		project.Ecosystem == model.EcosystemPNPM && !declarations.PNPMOverridesChecked
}

// releaseAgePolicy is the normalized policy record of a Node project, written from the
// saved declaration and the saved floor so a replay reproduces it. It is nil when the
// declaration was not captured: replay never infers a policy.
func (b bundle) releaseAgePolicy(index int, project model.Project) *model.ReleaseAgePolicy {
	if !model.NodeEcosystem(project.Ecosystem) || index >= len(b.Manifest.Projects) {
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

// attachReleaseAgePolicies writes projects[].release_age_policy for every Node project.
func (b bundle) attachReleaseAgePolicies(f *model.Findings) {
	for i := range f.Projects {
		f.Projects[i].ReleaseAgePolicy = b.releaseAgePolicy(i, f.Projects[i])
	}
}
