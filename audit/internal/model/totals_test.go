package model

import (
	"slices"
	"testing"
)

func TestTotalsUnits(t *testing.T) {
	lowS := Advisory{IDs: []string{"advisory-s"}, Severity: "low", Ordering: &Ordering{Band: "high"}}
	criticalS := Advisory{IDs: []string{"advisory-s"}, Severity: "low", Ordering: &Ordering{Band: "critical"}}
	highS := Advisory{IDs: []string{"advisory-s"}, Severity: "high"}
	moderateT := Advisory{IDs: []string{"advisory-t"}, Severity: "moderate", Ordering: &Ordering{Band: "medium"}}
	f := Findings{Projects: []Project{
		{Dir: "a", Status: "audited", Libraries: []Library{
			{Name: "example", Version: "1.0.0", Scope: "prod", Advisories: []Advisory{lowS, moderateT}, Fix: Fix{Available: true}},
			{Name: "example", Version: "2.0.0", Scope: "dev", Advisories: []Advisory{criticalS}, Fix: Fix{Available: true}},
		}},
		{Dir: "b", Status: "failed", Libraries: []Library{
			{Name: "example", Version: "1.0.0", Scope: "prod", Advisories: []Advisory{highS}},
		}},
		{Dir: "c", Status: "audited", Libraries: []Library{
			{Name: "unmaintained", Scope: "prod", Abandoned: &Abandoned{}},
		}},
	}}
	for i := range f.Projects {
		f.Projects[i].Counts = Count(f.Projects[i].Libraries)
	}
	legacyCounts := f.Projects[0].Counts

	for _, tc := range []struct {
		name string
		want Totals
	}{
		{
			name: "enabled",
			want: Totals{
				Records: 3, RecordsProd: 2, RecordsDev: 1, RecordsWithFix: 2, RecordsWithoutFix: 1,
				Advisories:               SeverityCounts{Critical: 1, Moderate: 1},
				AdvisoriesProd:           2,
				AdvisoriesDev:            1,
				AdvisoriesByToolSeverity: SeverityCounts{High: 1, Moderate: 1},
				Occurrences:              SeverityCounts{Critical: 1, High: 2, Moderate: 1},
				ProjectAdvisorySum:       SeverityCounts{Critical: 1, High: 1, Moderate: 1},
				BandSource:               "ordering",
			},
		},
		{
			name: "offline",
			want: Totals{
				Records: 3, RecordsProd: 2, RecordsDev: 1, RecordsWithFix: 2, RecordsWithoutFix: 1,
				Advisories:               SeverityCounts{High: 1, Moderate: 1},
				AdvisoriesProd:           2,
				AdvisoriesDev:            1,
				AdvisoriesByToolSeverity: SeverityCounts{High: 1, Moderate: 1},
				Occurrences:              SeverityCounts{High: 1, Moderate: 1, Low: 2},
				ProjectAdvisorySum:       SeverityCounts{High: 1, Moderate: 1, Low: 1},
				BandSource:               "tool",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.AdvisoryDetails = tc.name
			got := ComputeTotals(f)
			if got != tc.want {
				t.Errorf("totals = %+v, want %+v", got, tc.want)
			}
			if got.Advisories.Total() != 2 || got.Occurrences.Total() != 4 || got.ProjectAdvisorySum.Total() != 3 {
				t.Errorf("count units disagree: %+v", got)
			}
			if f.Projects[0].Counts != legacyCounts {
				t.Errorf("computed totals modified saved project counts: %+v", f.Projects[0].Counts)
			}
			reordered := f
			reordered.Projects = slices.Clone(f.Projects)
			for i := range reordered.Projects {
				reordered.Projects[i].Libraries = slices.Clone(reordered.Projects[i].Libraries)
				slices.Reverse(reordered.Projects[i].Libraries)
			}
			slices.Reverse(reordered.Projects)
			if got := ComputeTotals(reordered); got != tc.want {
				t.Errorf("reordered totals = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestTotalsAdvisoryIdentity(t *testing.T) {
	sharedAlias := &Enrichment{Aliases: []string{"the-same-enriched-alias"}}
	f := Findings{Projects: []Project{{Libraries: []Library{
		{Scope: "prod", Advisories: []Advisory{
			{IDs: []string{"tool-two", "npm-advisory:100"}, Severity: "unknown"},
			{IDs: []string{"tool-one", "npm-advisory:100"}, Severity: "high", Enrichment: sharedAlias},
			{IDs: []string{"another-original-id"}, Severity: "unknown", Enrichment: sharedAlias},
		}},
	}}}}
	got := ComputeTotals(f)
	want := SeverityCounts{High: 1, Unknown: 1}
	if got.Advisories != want || got.AdvisoriesByToolSeverity != want ||
		got.Occurrences != want || got.ProjectAdvisorySum != want {
		t.Errorf("same registry IDs should merge while enrichment-only aliases remain distinct: %+v", got)
	}
}

func TestTotalsEmpty(t *testing.T) {
	got := ComputeTotals(Findings{})
	if got != (Totals{BandSource: "tool"}) {
		t.Errorf("empty findings totals = %+v", got)
	}
}
