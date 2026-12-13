package cli

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestCICountsHoldReducedCoverage(t *testing.T) {
	plan, observed := ciFixture()
	ciJob(observed, 0)["tests"].(map[string]int)["passed"] = 1
	control, _ := ciResult(t, plan, observed)
	if control.Status != "match" {
		t.Fatalf("existing policy should accept one pass, got %+v", control)
	}

	ciJob(plan, 0)["min_passed"] = 2
	report, _ := ciResult(t, plan, observed)
	if report.Status != "hold" || !ciHasIssue(report, "min_passed_not_met") {
		t.Fatalf("expected hold below reviewed minimum, got %+v", report)
	}
}

func TestCICountsCheckJobAndProfileBounds(t *testing.T) {
	for _, tc := range []struct {
		name, issue string
		edit        func(plan, observed map[string]any)
	}{
		{"old evidence", "", func(_, _ map[string]any) {}},
		{"inclusive pass floor without skip policy", "", func(p, _ map[string]any) {
			ciJob(p, 0)["min_passed"] = 5
		}},
		{"inclusive zero skip ceiling without pass policy", "", func(p, o map[string]any) {
			ciJob(p, 0)["max_skipped"] = 0
			ciJob(o, 0)["tests"].(map[string]int)["skipped"] = 0
		}},
		{"above skip ceiling", "max_skipped_exceeded", func(p, o map[string]any) {
			ciJob(p, 0)["max_skipped"] = 2
			ciJob(o, 0)["tests"].(map[string]int)["skipped"] = 3
		}},
		{"skip ceiling requires known count", "skipped_count_missing", func(p, _ map[string]any) {
			ciJob(p, 0)["max_skipped"] = 2
		}},
		{"null skips remain unknown", "skipped_count_missing", func(p, o map[string]any) {
			ciJob(p, 0)["max_skipped"] = 0
			ciJob(o, 0)["tests"] = map[string]any{"passed": 5, "failed": 0, "skipped": nil}
		}},
		{"negative passes", "tests_not_passing", func(_, o map[string]any) {
			ciJob(o, 0)["tests"].(map[string]int)["passed"] = -1
		}},
		{"negative failures", "tests_not_passing", func(_, o map[string]any) {
			ciJob(o, 0)["tests"].(map[string]int)["failed"] = -1
		}},
		{"negative skips without a ceiling", "invalid_skipped_count", func(_, o map[string]any) {
			ciJob(o, 0)["tests"].(map[string]int)["skipped"] = -1
		}},
		{"aggregate threshold applies once across profiles", "", func(p, o map[string]any) {
			ciJob(p, 2)["min_passed"], ciJob(p, 2)["max_skipped"] = 5, 3
			ciJob(o, 2)["tests"].(map[string]int)["skipped"] = 3
			ciProfiles(o)[0]["skipped"], ciProfiles(o)[1]["skipped"] = 2, 1
		}},
		{"aggregate skips known with unknown profile skips", "", func(p, o map[string]any) {
			ciJob(p, 2)["max_skipped"] = 3
			ciJob(o, 2)["tests"].(map[string]int)["skipped"] = 3
		}},
		{"partial profile counts", "profile_skipped_counts_incomplete", func(_, o map[string]any) {
			ciJob(o, 2)["tests"].(map[string]int)["skipped"] = 3
			ciProfiles(o)[0]["skipped"] = 3
		}},
		{"missing aggregate for profile skips", "profile_skipped_counts_incomplete", func(_, o map[string]any) {
			ciProfiles(o)[0]["skipped"], ciProfiles(o)[1]["skipped"] = 2, 1
		}},
		{"profile skips mismatch", "profile_skipped_totals_mismatch", func(_, o map[string]any) {
			ciJob(o, 2)["tests"].(map[string]int)["skipped"] = 3
			ciProfiles(o)[0]["skipped"], ciProfiles(o)[1]["skipped"] = 2, 2
		}},
		{"negative profile skips", "invalid_profile_skipped_count", func(_, o map[string]any) {
			ciJob(o, 2)["tests"].(map[string]int)["skipped"] = 0
			ciProfiles(o)[0]["skipped"], ciProfiles(o)[1]["skipped"] = -1, 1
		}},
		{"full positive int64 range", "", func(p, o map[string]any) {
			ciJob(p, 2)["max_skipped"] = int64(math.MaxInt64)
			ciJob(o, 2)["tests"] = map[string]int64{"passed": 5, "failed": 0, "skipped": math.MaxInt64}
			ciProfiles(o)[0]["skipped"], ciProfiles(o)[1]["skipped"] = int64(math.MaxInt64-1), 1
		}},
		{"profile sums beyond int64", "profile_skipped_totals_mismatch", func(_, o map[string]any) {
			ciJob(o, 2)["tests"] = map[string]int64{"passed": 5, "failed": 0, "skipped": math.MaxInt64}
			ciProfiles(o)[0]["skipped"], ciProfiles(o)[1]["skipped"] = int64(math.MaxInt64), int64(math.MaxInt64)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, observed := ciFixture()
			tc.edit(plan, observed)
			report, _ := ciResult(t, plan, observed)
			if tc.issue == "" {
				if report.Status != "match" || len(report.Issues) != 0 {
					t.Fatalf("expected match, got %+v", report)
				}
				return
			}
			if report.Status != "hold" || !ciHasIssue(report, tc.issue) {
				t.Fatalf("expected hold for %s, got %+v", tc.issue, report)
			}
		})
	}
}

func TestCICountsRejectInvalidBounds(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		job         int
		value       any
	}{
		{"zero minimum", "min_passed", 0, 0},
		{"negative minimum", "min_passed", 0, -1},
		{"negative ceiling", "max_skipped", 0, -1},
		{"fractional ceiling", "max_skipped", 0, 1.5},
		{"overflow minimum", "min_passed", 0, json.Number("9223372036854775808")},
		{"null minimum", "min_passed", 0, nil},
		{"null ceiling", "max_skipped", 0, nil},
		{"non-test job minimum", "min_passed", 3, 2},
		{"non-test job ceiling", "max_skipped", 3, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, observed := ciFixture()
			ciJob(plan, tc.job)[tc.field] = tc.value
			exit, out, diag := ciRun(t, plan, observed)
			if exit != 1 || len(out) != 0 || !strings.Contains(diag, "CI plan") || !strings.Contains(diag, tc.field) {
				t.Fatalf("invalid bound exit=%d out=%s diagnostic=%q", exit, out, diag)
			}
		})
	}
}

func TestCICountIssuesRemainOrderIndependent(t *testing.T) {
	plan, observed := ciFixture()
	ciJob(plan, 2)["max_skipped"] = 0
	ciJob(observed, 2)["tests"].(map[string]int)["skipped"] = 1
	ciProfiles(observed)[0]["skipped"], ciProfiles(observed)[1]["skipped"] = -2, -1
	_, first := ciResult(t, plan, observed)
	slices.Reverse(ciJob(plan, 2)["profiles"].([]string))
	slices.Reverse(ciProfiles(observed))
	_, second := ciResult(t, plan, observed)
	if !bytes.Equal(first, second) {
		t.Fatalf("permuting profiles changed count issues:\n%s\n%s", first, second)
	}
}

func ciHasIssue(report ciTestReport, code string) bool {
	return slices.ContainsFunc(report.Issues, func(issue ciTestIssue) bool { return issue.Code == code })
}
