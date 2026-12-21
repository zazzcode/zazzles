package report

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
)

const scopeNote = `<span class="flag">Note</span> Yarn’s lockfile does not mark development packages.`

// scopeNoteFindings is a report with one Yarn, one npm and one pnpm project, each with one
// affected production package.
func scopeNoteFindings() model.Findings {
	f := model.Findings{Target: "shop", GeneratedAt: "2026-12-21T12:00:00Z", Scope: "all", Layout: "monorepo"}
	for _, eco := range []string{"yarn", "npm", "pnpm"} {
		library := model.Library{Name: "left-pad", Version: "1.0.0", Scope: "prod",
			Advisories: []model.Advisory{{Title: "Example", IDs: []string{"GHSA-" + eco}, Severity: "high"}}}
		p := model.Project{Dir: scopeNoteDir(eco), Name: scopeNoteDir(eco), Ecosystem: eco, Language: "JavaScript", Status: "audited",
			Workspaces: []string{"."}, Libraries: []model.Library{library}, Counts: model.Count([]model.Library{library})}
		if eco == "yarn" {
			p.ScopeRule = yarn.ScopeRule
		}
		f.Projects = append(f.Projects, p)
	}
	return f
}

func scopeNoteDir(eco string) string {
	return map[string]string{"yarn": "browser", "npm": "api", "pnpm": "admin"}[eco]
}

// scopeNoteDigest plans every project and records a workspace member and a selected copy for each.
func scopeNoteDigest() *Digest {
	d := &Digest{Header: digest.Header{GeneratedAt: "2026-12-21T12:00:00Z", AuditVersion: "dev", Evaluator: "9", Scope: "all"}}
	for _, eco := range []string{"yarn", "npm", "pnpm"} {
		dir := scopeNoteDir(eco)
		d.Header.Projects = append(d.Header.Projects, digest.ProjectHeader{Dir: dir, Ecosystem: eco, Manifest: "package.json", State: 1,
			Candidates: "on", CopiesComputed: true, Affected: 1, ByScope: map[string]int{"prod": 1},
			Table:          map[string]map[string]int{"prod": {"high": 1}},
			Members:        []digest.MemberTotals{{Dir: dir + "/member", Prod: map[string]int{"high": 1}, Dev: map[string]int{}}},
			SelectedCopies: []digest.SelectedCopy{{ID: "c-1", Name: "left-pad", Version: "1.0.0", Scope: "prod", Disposition: "selected"}}})
		order, zero, open := 1, 0, 1
		d.Records = append(d.Records, digest.Record{Schema: digest.Schema, Kind: digest.KindDependency, ID: "dep:package.json:left-pad", Order: &order,
			Project: digest.ProjectRef{Dir: dir, Ecosystem: eco, Manifest: "package.json"}, Name: "left-pad", Declared: "^1.0.0", Installed: "1.0.0",
			Scope: "prod", Affected: digest.Counts{Copies: 1, ByBand: map[string]int{"high": 1}},
			Action: &digest.Action{Class: "none", CommandReason: "no_command_for_class"}, StandaloneClears: &zero,
			Clears: &digest.Cleared{ByBand: map[string]int{}}, OpenAfter: &open,
			Leaves:     &digest.Left{Copies: 1, ByBand: map[string]int{"high": 1}, ByReason: map[string]int{"no_clearing_release": 1}},
			Advisories: &digest.AdvisoryRefs{IDs: []string{"GHSA-" + eco}}})
	}
	return d
}

// between is the text from start up to the next end after it, or "" when start is absent.
func between(doc, start, end string) (string, bool) {
	_, rest, ok := strings.Cut(doc, start)
	if !ok {
		return "", false
	}
	part, _, _ := strings.Cut(rest, end)
	return part, true
}

// A Yarn project's sections carry the scope note once each; an npm or pnpm project in the same
// report never does, and the header and verdict hold no note.
func TestYarnScopeNoteInYarnProjectSectionsOnly(t *testing.T) {
	packagePlan := scopeNoteFindings()
	packagePlan.CandidateReport = &model.CandidateOverview{}
	for _, eco := range []string{"yarn", "npm", "pnpm"} {
		packagePlan.CandidateReport.Groups = append(packagePlan.CandidateReport.Groups, model.CandidateGroupSummary{Project: scopeNoteDir(eco),
			Ecosystem: eco, Action: "upgrade", Package: "left-pad", Current: "1.0.0", Target: "1.0.1", ChangeSize: "patch", Scope: "prod"})
	}
	for _, tc := range []struct {
		name   string
		f      model.Findings
		d      *Digest
		places map[string][2]string
	}{
		{"planned", scopeNoteFindings(), scopeNoteDigest(), map[string][2]string{
			"plan line":         {`<p class="project-effect"><strong>{dir}</strong>`, `</p>`},
			"workspace members": {`Workspace members of <code>{dir}</code> ({eco})</h2>`, `<table>`},
			"selected copies":   {`Selected copies of <code>{dir}</code> ({eco})</h2>`, `<table>`},
			"saved actions":     {`Actions in order: <code>{dir}</code> ({eco}, `, `<table`},
			"packages":          {`id="project-{i}-{eco}">`, `<section class="dependency-group`},
		}},
		{"package plan", packagePlan, nil, map[string][2]string{
			"plan line": {`<p class="project-effect"><strong>{dir}</strong>`, `</p>`},
			"packages":  {`id="project-{i}-{eco}">`, `<section class="dependency-group`},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := pageOf(t, tc.f, tc.d)
			for i, eco := range []string{"yarn", "npm", "pnpm"} {
				for place, bounds := range tc.places {
					r := strings.NewReplacer("{dir}", scopeNoteDir(eco), "{eco}", eco, "{i}", string(rune('0'+i)))
					part, ok := between(doc, r.Replace(bounds[0]), bounds[1])
					if !ok {
						t.Fatalf("%s %s: no section starting %q", eco, place, r.Replace(bounds[0]))
					}
					if got := strings.Count(part, scopeNote); got != map[bool]int{true: 1}[eco == "yarn"] {
						t.Errorf("%s %s: %d scope notes", eco, place, got)
					}
				}
			}
			if got := strings.Count(doc, `<span class="flag">Note</span>`); got != len(tc.places) {
				t.Errorf("%d notes in the report, want one in each of the Yarn project's %d sections", got, len(tc.places))
			}
			header, _, _ := strings.Cut(doc, "<main>")
			verdict, _ := between(doc, `id="verdict"`, `id="run-conditions"`)
			if strings.Contains(header+verdict, "Note</span>") || strings.Contains(header+verdict, "lockfile does not mark") {
				t.Error("the header or verdict carries the scope note")
			}
		})
	}
}
