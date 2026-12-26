package model

import "strconv"

// ReleaseAgePolicy is a Node project's normalized minimum release age: what the project
// declares, Audit's floor and the minimum candidate evaluation applies. It holds no raw
// configuration text.
type ReleaseAgePolicy struct {
	// Declared is the project's own setting: minutes and source, or state "none", "disabled"
	// (an explicit zero, with its source) or "unknown" (a pnpm version that could not be
	// determined and no setting).
	Declared ReleaseAgeValue `json:"declared"`
	// FloorMinutes is Audit's floor in minutes, 0 when turned off; present only with candidate
	// evaluation.
	FloorMinutes *int `json:"floor_minutes,omitempty"`
	// Effective is the larger of the floor and the declaration, with the source that set it,
	// or state "not_applied" when candidate evaluation is off.
	Effective ReleaseAgeValue `json:"effective"`
}

// ReleaseAgeValue is one side of a release-age policy: minutes and source, or a state.
type ReleaseAgeValue struct {
	State   string `json:"state,omitempty"`
	Minutes *int   `json:"minutes,omitempty"`
	Source  string `json:"source,omitempty"`
}

// The sources of Yarn's default release age (1,440 minutes since Yarn 4.15.0), named by the
// evidence that the project uses Yarn 4.15 or later: the packageManager pin, the yarnPath
// release file or a lockfile at metadata 10 or later (Audit 06 D-9, #402).
const (
	YarnDefaultPackageManager = "yarn-packagemanager-default"
	YarnDefaultYarnPath       = "yarn-yarnpath-default"
	YarnDefaultLockfile       = "yarn-lockfile-default"
)

// Rule: release-age sources are written as these codes in every output. A default (a key of
// defaultReleaseAgeMinutes) holds its manager's default minutes and is never recorded as
// disabled.
var (
	releaseAgeSources = map[string]bool{".npmrc": true, "pnpm-workspace.yaml": true, "pnpm-11-default": true, ".yarnrc.yml": true,
		YarnDefaultPackageManager: true, YarnDefaultYarnPath: true, YarnDefaultLockfile: true}
	defaultReleaseAgeMinutes = map[string]int{"pnpm-11-default": 1440, YarnDefaultPackageManager: 1440, YarnDefaultYarnPath: 1440, YarnDefaultLockfile: 1440}
)

// MaxReleaseAgeMinutes is the longest declared minimum accepted, 10 years (3,650 days) in
// minutes.
const MaxReleaseAgeMinutes = 3650 * 24 * 60

// Valid reports whether the policy has one of the documented shapes.
func (p *ReleaseAgePolicy) Valid() bool {
	if p == nil {
		return true
	}
	d, e := p.Declared, p.Effective
	declared := false
	switch d.State {
	case "":
		minutes, isDefault := defaultReleaseAgeMinutes[d.Source]
		declared = d.Minutes != nil && *d.Minutes > 0 && *d.Minutes <= MaxReleaseAgeMinutes && releaseAgeSources[d.Source] &&
			(!isDefault || *d.Minutes == minutes)
	case "none", "unknown":
		declared = d.Minutes == nil && d.Source == ""
	case "disabled":
		_, isDefault := defaultReleaseAgeMinutes[d.Source]
		declared = d.Minutes == nil && releaseAgeSources[d.Source] && !isDefault
	}
	if !declared {
		return false
	}
	if e.State == "not_applied" {
		return p.FloorMinutes == nil && e.Minutes == nil && e.Source == ""
	}
	if e.State != "" || p.FloorMinutes == nil || *p.FloorMinutes < 0 || e.Minutes == nil {
		return false
	}
	// Rule: effective is the larger of the floor and the declared minimum, the declaration
	// winning a tie, as effectiveReleaseAge computes it.
	want, source := *p.FloorMinutes, "zazzles-floor"
	if d.Minutes != nil && *d.Minutes >= want {
		want, source = *d.Minutes, d.Source
	}
	return *e.Minutes == want && e.Source == source
}

// ReleaseAgeCondition words a project's release-age policy as the run conditions state it,
// "Release age: declared …; effective …." For a policy that was not captured (a bundle of an
// earlier build) it names the minimum the companion records as applied, when there is one,
// "Release age: declared not captured; effective …."; otherwise "Release age: not captured.".
// code formats a source code for the output (a code span or element).
func ReleaseAgeCondition(p *ReleaseAgePolicy, applied *ReleaseAgeValue, code func(string) string) string {
	if p == nil {
		if applied != nil && applied.Minutes != nil {
			return "Release age: declared not captured; effective " + releaseAgeMinutes(*applied) + " (" + code(applied.Source) + ")."
		}
		return "Release age: not captured."
	}
	text := "Release age: declared "
	switch d := p.Declared; d.State {
	case "none", "unknown":
		text += d.State
	case "disabled":
		text += "disabled (" + code(d.Source) + ")"
	default:
		text += releaseAgeMinutes(d) + " (" + code(d.Source) + ")"
	}
	if p.Effective.State == "not_applied" {
		return text + "; effective: not applied (candidate evaluation off)."
	}
	return text + "; effective " + releaseAgeMinutes(p.Effective) + " (" + code(p.Effective.Source) + ")."
}

// FloorCondition is the release-age condition of a project whose files declare no minimum, so that Audit's
// own floor applies alone.
func FloorCondition(minutes int, code func(string) string) string {
	return ReleaseAgeCondition(&ReleaseAgePolicy{Declared: ReleaseAgeValue{State: "none"}, Effective: ReleaseAgeValue{Minutes: &minutes, Source: "zazzles-floor"}}, nil, code)
}

func releaseAgeMinutes(v ReleaseAgeValue) string {
	n := 0
	if v.Minutes != nil {
		n = *v.Minutes
	}
	return strconv.Itoa(n) + " minutes"
}

// NewPackagesUnchecked is the sentence that follows a project's release-age condition when the
// age of new packages was not checked, because the project sets overrides or may set them.
const NewPackagesUnchecked = "Age of new packages: not checked, because the project sets overrides or they could not be read; look up when each was published."
