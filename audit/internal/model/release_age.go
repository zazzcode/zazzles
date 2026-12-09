package model

import "strconv"

// ReleaseAgePolicy is an npm or pnpm project's normalized minimum release age: what the project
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

// Rule: release-age sources are written as these codes in every output.
var releaseAgeSources = map[string]bool{".npmrc": true, "pnpm-workspace.yaml": true, "pnpm-11-default": true}

const maxReleaseAgeMinutes = 3650 * 24 * 60

// Valid reports whether the policy has one of the documented shapes.
func (p *ReleaseAgePolicy) Valid() bool {
	if p == nil {
		return true
	}
	d, e := p.Declared, p.Effective
	declared := false
	switch d.State {
	case "":
		declared = d.Minutes != nil && *d.Minutes > 0 && *d.Minutes <= maxReleaseAgeMinutes && releaseAgeSources[d.Source]
	case "none", "unknown":
		declared = d.Minutes == nil && d.Source == ""
	case "disabled":
		declared = d.Minutes == nil && releaseAgeSources[d.Source] && d.Source != "pnpm-11-default"
	}
	if !declared {
		return false
	}
	if e.State == "not_applied" {
		return p.FloorMinutes == nil && e.Minutes == nil && e.Source == ""
	}
	return e.State == "" && p.FloorMinutes != nil && *p.FloorMinutes >= 0 && e.Minutes != nil && *e.Minutes >= *p.FloorMinutes &&
		(releaseAgeSources[e.Source] || e.Source == "zazzles-floor")
}

// ReleaseAgeCondition words a project's release-age policy as the run conditions state it,
// "Release age: declared …; effective …." or "Release age: not captured." for a nil policy.
// code formats a source code for the output (a code span or element).
func ReleaseAgeCondition(p *ReleaseAgePolicy, code func(string) string) string {
	if p == nil {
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

func releaseAgeMinutes(v ReleaseAgeValue) string {
	n := 0
	if v.Minutes != nil {
		n = *v.Minutes
	}
	return strconv.Itoa(n) + " minutes"
}
