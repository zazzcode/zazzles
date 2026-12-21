package model

import "testing"

func agePtr(n int) *int { return &n }

// TestReleaseAgePolicyValid checks that effective is the larger of the floor and the declared
// minimum, with the source that set it, as effectiveReleaseAge writes it.
func TestReleaseAgePolicyValid(t *testing.T) {
	value := func(n int, source string) ReleaseAgeValue { return ReleaseAgeValue{Minutes: agePtr(n), Source: source} }
	none := ReleaseAgeValue{State: "none"}
	for _, tc := range []struct {
		name   string
		policy ReleaseAgePolicy
		valid  bool
	}{
		{"floor applies", ReleaseAgePolicy{Declared: none, FloorMinutes: agePtr(1440), Effective: value(1440, "zazzles-floor")}, true},
		{"floor off", ReleaseAgePolicy{Declared: none, FloorMinutes: agePtr(0), Effective: value(0, "zazzles-floor")}, true},
		{"declaration wins", ReleaseAgePolicy{Declared: value(4320, ".npmrc"), FloorMinutes: agePtr(1440), Effective: value(4320, ".npmrc")}, true},
		{"tie goes to the declaration", ReleaseAgePolicy{Declared: value(1440, "pnpm-11-default"), FloorMinutes: agePtr(1440), Effective: value(1440, "pnpm-11-default")}, true},
		{"floor above the declaration", ReleaseAgePolicy{Declared: value(60, "pnpm-workspace.yaml"), FloorMinutes: agePtr(1440), Effective: value(1440, "zazzles-floor")}, true},
		{"disabled", ReleaseAgePolicy{Declared: ReleaseAgeValue{State: "disabled", Source: ".npmrc"}, FloorMinutes: agePtr(1440), Effective: value(1440, "zazzles-floor")}, true},
		{"Yarn's .yarnrc.yml", ReleaseAgePolicy{Declared: value(4320, ".yarnrc.yml"), FloorMinutes: agePtr(1440), Effective: value(4320, ".yarnrc.yml")}, true},
		{"Yarn disabled", ReleaseAgePolicy{Declared: ReleaseAgeValue{State: "disabled", Source: ".yarnrc.yml"}, FloorMinutes: agePtr(0), Effective: value(0, "zazzles-floor")}, true},
		{"not applied", ReleaseAgePolicy{Declared: value(60, ".npmrc"), Effective: ReleaseAgeValue{State: "not_applied"}}, true},
		// #402: Yarn's default, by the evidence that applied it; a default is never disabled.
		{"Yarn default by packageManager", ReleaseAgePolicy{Declared: value(1440, YarnDefaultPackageManager), FloorMinutes: agePtr(1440), Effective: value(1440, YarnDefaultPackageManager)}, true},
		{"Yarn default by yarnPath", ReleaseAgePolicy{Declared: value(1440, YarnDefaultYarnPath), FloorMinutes: agePtr(0), Effective: value(1440, YarnDefaultYarnPath)}, true},
		{"Yarn default by the lockfile", ReleaseAgePolicy{Declared: value(1440, YarnDefaultLockfile), Effective: ReleaseAgeValue{State: "not_applied"}}, true},
		{"Yarn default disabled", ReleaseAgePolicy{Declared: ReleaseAgeValue{State: "disabled", Source: YarnDefaultLockfile}, FloorMinutes: agePtr(0), Effective: value(0, "zazzles-floor")}, false},
		{"pnpm default disabled", ReleaseAgePolicy{Declared: ReleaseAgeValue{State: "disabled", Source: "pnpm-11-default"}, FloorMinutes: agePtr(0), Effective: value(0, "zazzles-floor")}, false},
		// Review r1: a default holds its own minutes.
		{"Yarn default with other minutes", ReleaseAgePolicy{Declared: value(999, YarnDefaultLockfile), FloorMinutes: agePtr(0), Effective: value(999, YarnDefaultLockfile)}, false},
		{"pnpm default with other minutes", ReleaseAgePolicy{Declared: value(999, "pnpm-11-default"), FloorMinutes: agePtr(0), Effective: value(999, "pnpm-11-default")}, false},
		{"unknown Yarn default", ReleaseAgePolicy{Declared: value(1440, "yarn-default"), FloorMinutes: agePtr(0), Effective: value(1440, "yarn-default")}, false},
		{"effective without a declaration", ReleaseAgePolicy{Declared: none, FloorMinutes: agePtr(0), Effective: value(9999999, ".npmrc")}, false},
		{"effective above the floor from nowhere", ReleaseAgePolicy{Declared: none, FloorMinutes: agePtr(1440), Effective: value(2000, "zazzles-floor")}, false},
		{"declaration lost to a lower floor", ReleaseAgePolicy{Declared: value(4320, ".npmrc"), FloorMinutes: agePtr(1440), Effective: value(1440, "zazzles-floor")}, false},
		{"wrong source", ReleaseAgePolicy{Declared: value(4320, ".npmrc"), FloorMinutes: agePtr(1440), Effective: value(4320, "pnpm-workspace.yaml")}, false},
		{"declaration above the cap", ReleaseAgePolicy{Declared: value(MaxReleaseAgeMinutes+1, ".npmrc"), FloorMinutes: agePtr(0), Effective: value(MaxReleaseAgeMinutes+1, ".npmrc")}, false},
	} {
		if got := tc.policy.Valid(); got != tc.valid {
			t.Errorf("%s: valid %v, want %v", tc.name, got, tc.valid)
		}
	}
}
