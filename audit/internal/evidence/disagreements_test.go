package evidence

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

// disagreementInput builds the disagreements fixture's evidence input and its copies, which the
// npm detector's report at node_modules/conflict makes an advisory conflict.
func disagreementInput(t *testing.T) (Input, facts.ProjectCopies) {
	t.Helper()
	var project model.Project
	decoder := json.NewDecoder(bytes.NewReader(readFixture(t, "disagreements/project.json")))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&project); err != nil {
		t.Fatal(err)
	}
	graph, err := npm.CopyGraph(readFixture(t, "disagreements/package-lock.json"), []string{"."})
	if err != nil {
		t.Fatal(err)
	}
	copies := facts.Assess(graph, project, "all", map[string][]string{"node_modules/conflict": {"npm-advisory:4001"}}, npm.MatchRange)
	in := runInput([]model.Project{project})
	in.Findings.AdvisoryDetails = "enabled"
	in.Findings.Run.Options.Sources = []string{"osv", "nvd"}
	in.Copies = []facts.ProjectCopies{copies}
	in.Graph = func(int) *facts.Graph { return &graph }
	in.Policy = npmPolicy
	return in, copies
}

// rowKey writes a row as the README keys do.
func rowKey(d Disagreement) string {
	tuple := d.Package + "@" + deref(d.Version)
	if d.Copy != nil {
		tuple += ", its copy"
	}
	var claims []string
	for _, c := range d.Claims {
		advisory := c.Advisory
		if strings.HasPrefix(advisory, "GHSA-") {
			advisory = advisory[:9]
		}
		r := "-"
		if c.Range != nil {
			r = *c.Range
		}
		claims = append(claims, strings.Join([]string{c.Source, advisory, r, c.RangeState, c.Claim}, " "))
	}
	return strings.Join([]string{tuple, d.Reason, strings.Join(claims, "; "), d.AliasBasis, d.NextStep, d.State}, " | ")
}

func TestEvidenceDisagreements(t *testing.T) {
	in, copies := disagreementInput(t)
	statuses := map[string]string{}
	for _, c := range copies.Copies {
		statuses[c.Name] = c.Status + " " + c.Reason
	}
	for name, want := range map[string]string{"conflict": "unknown advisory_conflict", "unordered": "affected ", "badbound": "affected ",
		"absent": "affected ", "twoids": "affected ", "fixes": "affected ", "eq": "affected "} {
		if statuses[name] != want {
			t.Errorf("copy %s is %q, want %q", name, statuses[name], want)
		}
	}
	before, err := json.Marshal(copies)
	if err != nil {
		t.Fatal(err)
	}
	e, err := Build(in)
	if err != nil {
		t.Fatal(err)
	}
	if after, _ := json.Marshal(copies); !bytes.Equal(before, after) {
		t.Error("building evidence changed the copies")
	}
	open := " | open"
	for _, tc := range []struct{ name, row string }{
		{"location outside its range", "conflict@1.0.0, its copy | range_excludes_reported_version | detector GHSA-dg01 - absent affected; detector GHSA-dg01 <1.0.0 valid not_affected | same_advisory | source_reconciliation"},
		{"unordered interval", "unordered@1.0.0 | range_invalid_interval | detector GHSA-dg02 <2.0.0 valid affected; osv GHSA-dg02 introduced:2.0.0 fixed:1.0.0 invalid_interval unknown | same_id | supported_advisory_range"},
		{"unparseable bound", "badbound@1.0.0 | range_unsupported_syntax | detector GHSA-dg03 <2.0.0 valid affected; osv GHSA-dg03 introduced:0 fixed:release-2 unsupported_syntax unknown | same_id | supported_advisory_range"},
		{"not_found alias", "absent@1.0.0 | advisory_absent_from_source | detector GHSA-dg04 <2.0.0 valid affected; osv GHSA-dg04 - absent unknown | same_id | source_reconciliation"},
		{"unlinked IDs", "twoids@1.0.0 | alias_unlinked | detector CVE-2026-0050 <2.0.0 valid affected; detector GHSA-dg05 <2.0.0 valid affected | none | alias_evidence"},
		{"disagreeing fixes", "fixes@1.0.0 | fix_version_disagrees | nvd CVE-2026-0006 <1.3.0 valid affected; osv GHSA-dg06 introduced:0 fixed:1.2.0 valid affected | same_id | source_reconciliation"},
		{"equal totals on different tuples", "eq@1.0.0 | range_excludes_reported_version | detector GHSA-dg07 <2.0.0 valid affected; osv GHSA-dg07 introduced:2.0.0 fixed:3.0.0 valid not_affected | same_id | source_reconciliation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			found := 0
			for _, d := range e.Disagreements {
				if rowKey(d) == tc.row+open {
					found++
					if len(d.ID) != 64 || d.Project != "." {
						t.Errorf("row %s: id %q project %q", tc.row, d.ID, d.Project)
					}
				}
			}
			if found != 1 {
				t.Errorf("want one row %s", tc.row)
			}
		})
	}
	if len(e.Disagreements) != 7 {
		for _, d := range e.Disagreements {
			t.Log(rowKey(d))
		}
		t.Errorf("%d rows, want 7", len(e.Disagreements))
	}
	data, err := Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte(`agree"`)) || bytes.Contains(data, []byte("osv_ranges_absent")) {
		t.Error("evidence states an agreement fact or lacks OSV ranges it holds")
	}
	again, _ := Build(in)
	if again, _ := Marshal(again); !bytes.Equal(data, again) {
		t.Error("a rebuild gives other bytes")
	}

	t.Run("no OSV details", func(t *testing.T) {
		in, _ := disagreementInput(t)
		in.Findings.AdvisoryDetails = ""
		project := in.Findings.Projects[0]
		project.Libraries = append([]model.Library{}, project.Libraries...)
		for i, l := range project.Libraries {
			l.Advisories = append([]model.Advisory{}, l.Advisories...)
			for j := range l.Advisories {
				l.Advisories[j].Enrichment = nil
			}
			project.Libraries[i] = l
		}
		in.Findings.Projects = []model.Project{project}
		e, err := Build(in)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(e.Limits, " "), "osv_ranges_absent") {
			t.Errorf("limits %v lack osv_ranges_absent", e.Limits)
		}
		var reasons []string
		for _, d := range e.Disagreements {
			reasons = append(reasons, d.Package+" "+d.Reason)
			for _, c := range d.Claims {
				if c.Source != "detector" {
					t.Errorf("claim from %s without advisory details", c.Source)
				}
			}
		}
		if got := strings.Join(reasons, ", "); got != "conflict range_excludes_reported_version, twoids alias_unlinked, twoids alias_unlinked" {
			t.Errorf("rows %s", got)
		}
	})
}
