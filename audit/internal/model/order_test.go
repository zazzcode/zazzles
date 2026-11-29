package model

import (
	"slices"
	"testing"
)

func TestSeverityOrder(t *testing.T) {
	ptr := func(s float64) *float64 { return &s }
	for _, tc := range []struct {
		score float64
		band  string
	}{{9, "critical"}, {8.9, "high"}, {7, "high"}, {6.9, "medium"}, {4, "medium"}, {3.9, "low"}, {.1, "low"}, {0, "info"}} {
		if got := CVSSBand(tc.score); got != tc.band {
			t.Errorf("score %.1f: got %s, want %s", tc.score, got, tc.band)
		}
	}
	a := Advisory{Severity: "low", CVSS: &CVSS{Score: 8}, Enrichment: &Enrichment{
		OSV: &OSVDetail{CVSS: []CVSSScore{{Version: "3.1", BaseScore: ptr(8.7)}}},
		NVD: []NVDDetail{{CVSS: []CVSSScore{{Version: "4.0", BaseScore: ptr(9.8)}, {Version: "3.1", BaseScore: ptr(7.5)}}}},
	}}
	for _, tc := range []struct {
		source string
		score  float64
	}{
		{"nvd_cvss_3.1", 7.5}, {"nvd_cvss_4.0", 9.8}, {"osv_cvss_3.1", 8.7}, {"tool_cvss", 8}, {"tool_severity", 0},
	} {
		order := orderAdvisory(a)
		if order.Source != tc.source || tc.source != "tool_severity" && (order.Score == nil || *order.Score != tc.score) {
			t.Fatalf("wrong ordering at %s: %+v", tc.source, order)
		}
		switch tc.source {
		case "nvd_cvss_3.1":
			a.Enrichment.NVD[0].CVSS = a.Enrichment.NVD[0].CVSS[:1]
		case "nvd_cvss_4.0":
			a.Enrichment.NVD = nil
		case "osv_cvss_3.1":
			a.Enrichment = nil
		case "tool_cvss":
			a.CVSS = nil
		}
	}
	lib := func(name string, score float64, kev bool, epss float64) Library {
		return Library{Name: name, Advisories: []Advisory{{IDs: []string{name}, CVSS: &CVSS{Score: score}, Enrichment: &Enrichment{
			KEV: []KEVEntry{{Listed: kev}}, EPSS: []EPSSScore{{Score: epss}},
		}}}}
	}
	f := Findings{Projects: []Project{{Libraries: []Library{
		lib("zeta", 9.8, false, .1), lib("gamma", 9.8, false, .9), lib("beta", 9.8, false, .9), lib("alpha", 9.8, true, .1), lib("best", 9.9, false, 0),
	}}}}
	RankFindings(&f)
	var names []string
	for i, l := range f.Projects[0].Libraries {
		names = append(names, l.Name)
		if l.Rank != i+1 {
			t.Fatalf("%s rank %d", l.Name, l.Rank)
		}
	}
	if !slices.Equal(names, []string{"best", "alpha", "beta", "gamma", "zeta"}) {
		t.Fatalf("bad order: %v", names)
	}
}
