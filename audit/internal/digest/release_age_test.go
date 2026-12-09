package digest

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

func agePtr(n int) *int { return &n }

// projectCondition returns the run-conditions line of the project at dir.
func projectCondition(t *testing.T, md []byte, dir string) string {
	t.Helper()
	for _, line := range strings.Split(string(md), "\n") {
		if strings.HasPrefix(line, "- Project `"+dir+"` (") {
			return line
		}
	}
	t.Fatalf("no run condition for %s:\n%s", dir, md)
	return ""
}

// TestReleaseAgeDigestCondition is Audit 12 AC5: each project's release-age condition comes
// from projects[].release_age_policy in every form of 3.5, also without candidate evaluation
// and without a captured policy, and the rest of the line is unchanged.
func TestReleaseAgeDigestCondition(t *testing.T) {
	floor := agePtr(1440)
	floorEffective := model.ReleaseAgeValue{Minutes: agePtr(1440), Source: "zazzles-floor"}
	for _, tc := range []struct {
		name    string
		noCand  bool
		policy  *model.ReleaseAgePolicy
		applied *facts.ReleaseAgeRecord
		want    string
	}{
		{name: "not captured, applied minimum in the companion", applied: &facts.ReleaseAgeRecord{Minutes: 1440, Source: "zazzles-floor"},
			want: "Release age: declared not captured; effective 1440 minutes (`zazzles-floor`)."},
		{name: "declared", policy: &model.ReleaseAgePolicy{Declared: model.ReleaseAgeValue{Minutes: agePtr(4320), Source: ".npmrc"}, FloorMinutes: floor,
			Effective: model.ReleaseAgeValue{Minutes: agePtr(4320), Source: ".npmrc"}},
			want: "Release age: declared 4320 minutes (`.npmrc`); effective 4320 minutes (`.npmrc`)."},
		{name: "below the floor", policy: &model.ReleaseAgePolicy{Declared: model.ReleaseAgeValue{Minutes: agePtr(60), Source: "pnpm-workspace.yaml"}, FloorMinutes: floor,
			Effective: floorEffective}, want: "Release age: declared 60 minutes (`pnpm-workspace.yaml`); effective 1440 minutes (`zazzles-floor`)."},
		{name: "pnpm 11 default", policy: &model.ReleaseAgePolicy{Declared: model.ReleaseAgeValue{Minutes: agePtr(1440), Source: "pnpm-11-default"}, FloorMinutes: floor,
			Effective: model.ReleaseAgeValue{Minutes: agePtr(1440), Source: "pnpm-11-default"}},
			want: "Release age: declared 1440 minutes (`pnpm-11-default`); effective 1440 minutes (`pnpm-11-default`)."},
		{name: "none", policy: &model.ReleaseAgePolicy{Declared: model.ReleaseAgeValue{State: "none"}, FloorMinutes: floor, Effective: floorEffective},
			want: "Release age: declared none; effective 1440 minutes (`zazzles-floor`)."},
		{name: "disabled, floor off", policy: &model.ReleaseAgePolicy{Declared: model.ReleaseAgeValue{State: "disabled", Source: ".npmrc"}, FloorMinutes: agePtr(0),
			Effective: model.ReleaseAgeValue{Minutes: agePtr(0), Source: "zazzles-floor"}},
			want: "Release age: declared disabled (`.npmrc`); effective 0 minutes (`zazzles-floor`)."},
		{name: "unknown pnpm version", policy: &model.ReleaseAgePolicy{Declared: model.ReleaseAgeValue{State: "unknown"}, FloorMinutes: floor, Effective: floorEffective},
			want: "Release age: declared unknown; effective 1440 minutes (`zazzles-floor`)."},
		{name: "without candidate evaluation", noCand: true, policy: &model.ReleaseAgePolicy{Declared: model.ReleaseAgeValue{Minutes: agePtr(1440), Source: ".npmrc"},
			Effective: model.ReleaseAgeValue{State: "not_applied"}},
			want: "Release age: declared 1440 minutes (`.npmrc`); effective: not applied (candidate evaluation off)."},
		{name: "not captured", want: "Release age: not captured."},
		{name: "not captured, without candidate evaluation", noCand: true, want: "Release age: not captured."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			render := func(policy *model.ReleaseAgePolicy, applied *facts.ReleaseAgeRecord) string {
				f := twoControllers(t)
				f.noCand = tc.noCand
				f.cand.ReleaseAge = applied
				in := f.input()
				in.Findings.Projects[0].ReleaseAgePolicy = policy
				res := built(t, in)
				md, _ := Render(res.Header, res.Records)
				return projectCondition(t, md, ".")
			}
			line, baseline := render(tc.policy, tc.applied), render(nil, nil)
			if !strings.Contains(line, " "+tc.want) {
				t.Fatalf("line %q lacks %q", line, tc.want)
			}
			if strings.Replace(line, " "+tc.want, " Release age: not captured.", 1) != baseline {
				t.Fatalf("the rest of the line changed:\n%s\n%s", line, baseline)
			}
			if strings.Count(line, "Release age:") != 1 {
				t.Fatalf("line %q repeats the condition", line)
			}
		})
	}
}
