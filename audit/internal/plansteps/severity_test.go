package plansteps

import (
	"maps"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// The record counts the findings by severity, and takes from that what the rows clear by severity. So
// both must put one word of an advisory into one severity. The words are those of the tools, of the
// scores and of a tool that writes them in its own way, each as the tool's label and as Audit's band.
func TestSeveritiesAreThoseOfTheRows(t *testing.T) {
	words := []string{"critical", "high", "moderate", "medium", "low", "info", "none", "unknown", "", "High", " MODERATE ", "severe"}
	var advisories []model.Advisory
	for _, word := range words {
		advisories = append(advisories, model.Advisory{Severity: word},
			model.Advisory{Severity: "critical", Ordering: &model.Ordering{Band: word}},
			model.Advisory{Severity: word, Ordering: &model.Ordering{}})
	}
	for i, a := range advisories {
		name := a.Severity
		if a.Ordering != nil {
			name += ", band " + a.Ordering.Band
		}
		t.Run(name, func(t *testing.T) {
			evidence := newAudited()
			evidence.declare("package.json", "x", at("x"))
			evidence.affect(at("x"), at("x"))
			evidence.recommend("of x", evidence.selecting(at("x"))[0])
			evidence.do("direct-upgrade", at("x"), "2.0.0", "major", true, "of x")
			a := advisories[i]
			a.IDs, a.Source = evidence.copies[0].AdvisoryIDs, "npm"
			evaluator := 14
			candidates := facts.ProjectCandidates{Dir: ".", Ecosystem: "npm", Status: "computed", Recommendations: &evidence.recs, Plan: &evidence.plan}
			project := model.Project{Dir: ".", Ecosystem: "npm", Tool: model.Tool{Name: "npm", Version: "12.2.0"}, Status: "audited",
				Lockfile:  &model.File{Path: "package-lock.json"},
				Libraries: []model.Library{{Name: "x", Version: "1.0.0", Scope: "prod", Advisories: []model.Advisory{a}}}}
			findings := model.Findings{Schema: model.Schema, Target: "made-up", Scope: "all", Ecosystems: []string{"npm"}, Projects: []model.Project{project}}
			result := digest.Build(digest.Input{Findings: findings, Evaluator: &evaluator, Candidates: []facts.ProjectCandidates{candidates},
				Copies: []facts.ProjectCopies{{Dir: ".", Ecosystem: "npm", Status: "computed", Complete: true, Copies: evidence.copies}},
				Projects: []digest.ProjectInput{{Graph: &evidence.graph, Policy: facts.VersionPolicy{NPM: true, Match: npm.MatchRange, Valid: model.IsVersion,
					Stable: model.IsStableVersion, Compare: model.CompareVersions, ChangeSize: model.VersionChange}}}})
			if result.Unbalanced != "" {
				t.Fatalf("the digest does not balance: %s", result.Unbalanced)
			}
			s := ofEcosystem(Source{Dir: ".", Ecosystem: "npm", Manifest: "package.json", Lockfile: "package-lock.json", Audited: true, CopiesComputed: true,
				Affected: 1, Records: result.Records, Candidates: &candidates, Copies: evidence.copies, Found: FoundIn(findings, project)}, "npm")
			_, b := besideIn(t, s)
			if len(b.Severity) != 2 {
				t.Fatalf("%d rows, want today and one end", len(b.Severity))
			}
			today, end := bands(b.Severity[0]), bands(b.Severity[1])
			if want := result.Header.Totals().ByBand; !maps.Equal(today, want) {
				t.Errorf("the record counts %v, the digest %v", today, want)
			}
			if len(end) != 0 {
				t.Errorf("the rows clear the one copy, and the record leaves %v", end)
			}
		})
	}
}

// bands are the counts of a row of the record in the form of the digest, which leaves out a zero.
func bands(r remediationplan.SeverityRow) map[string]int {
	out := map[string]int{}
	for _, severity := range remediationplan.Severities {
		if n := *r.Of(severity); n != 0 {
			out[severity] = n
		}
	}
	return out
}
