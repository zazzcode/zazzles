package report

import (
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
)

// noteChip is the Note flag; scopeNote is the scope note's callout block, which opens with it.
const (
	noteChip  = `<span class="flag">Note</span>`
	scopeNote = `<p class="note-callout">` + noteChip + ` Yarn’s lockfile does not mark development packages.`
)

// scopeNoteProject is one project of the note fixture and whether its sections carry the note.
type scopeNoteProject struct {
	dir, eco, rule string
	audited, note  bool
}

// Only an audited Yarn project whose scope rule is the manifest-root rule carries the note: not
// npm or pnpm, not a Yarn project without the rule, not another ecosystem that records the rule
// string, and not a Yarn project that was never audited.
var scopeNoteProjects = []scopeNoteProject{
	{dir: "browser", eco: "yarn", rule: yarn.ScopeRule, audited: true, note: true},
	{dir: "api", eco: "npm", audited: true},
	{dir: "admin", eco: "pnpm", audited: true},
	{dir: "bare", eco: "yarn", audited: true},
	{dir: "tools", eco: "npm", rule: yarn.ScopeRule, audited: true},
	{dir: "legacy", eco: "yarn", rule: yarn.ScopeRule},
}

// scopeNoteFindings gives each audited project one affected production package; the unaudited
// project has no lockfile and no packages.
func scopeNoteFindings() model.Findings {
	f := model.Findings{Target: "shop", GeneratedAt: "2026-12-21T12:00:00Z", Scope: "all", Layout: "monorepo"}
	for _, sp := range scopeNoteProjects {
		p := model.Project{Dir: sp.dir, Name: sp.dir, Ecosystem: sp.eco, Language: "JavaScript", Status: "no_lockfile",
			Reason: "no lockfile", Workspaces: []string{"."}, ScopeRule: sp.rule}
		if sp.audited {
			library := model.Library{Name: "left-pad", Version: "1.0.0", Scope: "prod",
				Advisories: []model.Advisory{{Title: "Example", IDs: []string{"GHSA-" + sp.dir}, Severity: "high"}}}
			p.Status, p.Reason, p.Libraries, p.Counts = "audited", "", []model.Library{library}, model.Count([]model.Library{library})
		}
		f.Projects = append(f.Projects, p)
	}
	return f
}

// scopeNoteDigest plans every audited project and records a workspace member and a selected
// copy for each.
func scopeNoteDigest() *Digest {
	d := &Digest{Header: digest.Header{GeneratedAt: "2026-12-21T12:00:00Z", AuditVersion: "dev", Evaluator: "9", Scope: "all"}}
	for _, sp := range scopeNoteProjects {
		if !sp.audited {
			continue
		}
		d.Header.Projects = append(d.Header.Projects, digest.ProjectHeader{Dir: sp.dir, Ecosystem: sp.eco, Manifest: "package.json", State: 1,
			Candidates: "on", CopiesComputed: true, Affected: 1, ByScope: map[string]int{"prod": 1},
			Table:          map[string]map[string]int{"prod": {"high": 1}},
			Members:        []digest.MemberTotals{{Dir: sp.dir + "/member", Prod: map[string]int{"high": 1}, Dev: map[string]int{}}},
			SelectedCopies: []digest.SelectedCopy{{ID: "c-1", Name: "left-pad", Version: "1.0.0", Scope: "prod", Disposition: "selected"}}})
		order, zero, open := 1, 0, 1
		d.Records = append(d.Records, digest.Record{Schema: digest.Schema, Kind: digest.KindDependency, ID: "dep:package.json:left-pad", Order: &order,
			Project: digest.ProjectRef{Dir: sp.dir, Ecosystem: sp.eco, Manifest: "package.json"}, Name: "left-pad", Declared: "^1.0.0", Installed: "1.0.0",
			Scope: "prod", Affected: digest.Counts{Copies: 1, ByBand: map[string]int{"high": 1}},
			Action: &digest.Action{Class: "none", CommandReason: "no_command_for_class"}, StandaloneClears: &zero,
			Clears: &digest.Cleared{ByBand: map[string]int{}}, OpenAfter: &open,
			Leaves:     &digest.Left{Copies: 1, ByBand: map[string]int{"high": 1}, ByReason: map[string]int{"no_clearing_release": 1}},
			Advisories: &digest.AdvisoryRefs{IDs: []string{"GHSA-" + sp.dir}}})
	}
	return d
}

// between is the text from start up to the nearest of ends after it; the test fails when start
// or every end is absent.
func between(t *testing.T, doc, start string, ends ...string) string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, start)
	if !ok {
		t.Fatalf("no text %q", start)
	}
	cut := -1
	for _, end := range ends {
		if i := strings.Index(rest, end); i >= 0 && (cut < 0 || i < cut) {
			cut = i
		}
	}
	if cut < 0 {
		t.Fatalf("none of %q after %q", ends, start)
	}
	return rest[:cut]
}

// A Yarn project's sections carry the scope note once each; the other projects in the same
// report never do, and the header and verdict hold no note.
func TestYarnScopeNoteInYarnProjectSectionsOnly(t *testing.T) {
	packagePlan := scopeNoteFindings()
	packagePlan.CandidateReport = &model.CandidateOverview{}
	for _, sp := range scopeNoteProjects {
		if sp.audited {
			packagePlan.CandidateReport.Groups = append(packagePlan.CandidateReport.Groups, model.CandidateGroupSummary{Project: sp.dir,
				Ecosystem: sp.eco, Action: "upgrade", Package: "left-pad", Current: "1.0.0", Target: "1.0.1", ChangeSize: "patch", Scope: "prod"})
		}
	}
	// packages is the one section every project has, audited or not.
	const packages = "packages"
	for _, tc := range []struct {
		name   string
		f      model.Findings
		d      *Digest
		places map[string][]string
	}{
		{"planned", scopeNoteFindings(), scopeNoteDigest(), map[string][]string{
			"plan line":         {`<p class="project-effect"><strong>{dir}</strong>`, `<p class="project-effect">`, `</section>`},
			"workspace members": {`Workspace members of <code>{dir}</code> ({eco})</h2>`, `<table>`},
			"selected copies":   {`Selected copies of <code>{dir}</code> ({eco})</h2>`, `<table>`},
			"saved actions":     {`Actions in order: <code>{dir}</code> ({eco}, `, `<table`},
			packages:            {`id="project-{i}-{eco}">`, `<section class="dependency-group`},
		}},
		{"package plan", packagePlan, nil, map[string][]string{
			"plan line": {`<p class="project-effect"><strong>{dir}</strong>`, `<p class="project-effect">`, `</section>`},
			packages:    {`id="project-{i}-{eco}">`, `<section class="dependency-group`},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := pageOf(t, tc.f, tc.d)
			for i, sp := range scopeNoteProjects {
				r := strings.NewReplacer("{dir}", sp.dir, "{eco}", sp.eco, "{i}", strconv.Itoa(i))
				for place, bounds := range tc.places {
					if !sp.audited && place != packages {
						continue
					}
					part := between(t, doc, r.Replace(bounds[0]), bounds[1:]...)
					if got, want := strings.Count(part, scopeNote), map[bool]int{true: 1}[sp.note]; got != want {
						t.Errorf("%s (%s) %s: %d scope notes, want %d", sp.dir, sp.eco, place, got, want)
					}
				}
			}
			if got := strings.Count(doc, noteChip); got != len(tc.places) {
				t.Errorf("%d notes in the report, want one in each of the Yarn project's %d sections", got, len(tc.places))
			}
			// Every note is a callout block of its own, directly under the line or heading it
			// explains, never inline after a line break.
			if got, want := strings.Count(doc, `<p class="note-callout">`+noteChip), strings.Count(doc, noteChip); got != want {
				t.Errorf("%d of %d notes are callout blocks", got, want)
			}
			for rest := doc; ; {
				before, after, ok := strings.Cut(rest, `<p class="note-callout">`)
				if !ok {
					break
				}
				if before = strings.TrimSpace(before); !strings.HasSuffix(before, "</p>") && !strings.HasSuffix(before, "</h2>") && !strings.HasSuffix(before, "</h3>") {
					t.Errorf("a note callout does not follow a line or heading: …%s", before[max(0, len(before)-80):])
				}
				rest = after
			}
			header, _, _ := strings.Cut(doc, "<main>")
			verdict := between(t, doc, `id="verdict"`, `id="run-conditions"`)
			if strings.Contains(header+verdict, "Note</span>") || strings.Contains(header+verdict, "lockfile does not mark") {
				t.Error("the header or verdict carries the scope note")
			}
		})
	}
}
