package cli

import (
	"fmt"
	"html"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// drawnReport is one report of a saved audit, with the data that it was drawn from.
type drawnReport struct {
	doc      string
	findings model.Findings
	records  []depdigest.Record
	copies   []depdigest.CopyState
	projects []facts.ProjectCandidates
}

// savedReports draws the report of every published sample and of every saved audit in testdata, with a plan page
// beside it and without one, and gives each to check.
func savedReports(t *testing.T, check func(t *testing.T, r drawnReport)) {
	t.Helper()
	var dirs []string
	for _, root := range []string{"../../docs/samples/dependency-audit", "../testdata"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err == nil && d.IsDir() && d.Name() == "fresh-2026-12-11" { // A dated record of another build.
				return filepath.SkipDir
			}
			if err == nil && d.Name() == "findings.json" {
				dirs = append(dirs, filepath.Dir(path))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	seen := map[string]bool{}
	for _, dir := range dirs {
		t.Run(filepath.Base(filepath.Dir(dir))+"/"+filepath.Base(dir), func(t *testing.T) {
			for name, page := range map[string]bool{"with a plan page": true, "without": false} {
				t.Run(name, func(t *testing.T) {
					r := drawSaved(t, dir, page)
					for _, p := range r.findings.Projects {
						seen[p.Ecosystem] = true
					}
					check(t, r)
				})
			}
		})
	}
	for _, ecosystem := range []string{"npm", "pnpm", "yarn", "python", "php", "maven"} {
		if !seen[ecosystem] {
			t.Errorf("no saved audit has a project of %s", ecosystem)
		}
	}
}

func drawSaved(t *testing.T, dir string, page bool) drawnReport {
	t.Helper()
	f, err := loadFindings(dir)
	if err != nil {
		t.Fatal(err)
	}
	// The samples have no raw files, and those of an older evaluator are not read again.
	b, err := readBundle(filepath.Join(dir, "raw"))
	if err != nil {
		b = bundle{}
	}
	in := b.digestInputWithoutTrials(f, reportCompanion(dir, f))
	built := depdigest.Build(in)
	r := drawnReport{findings: f, records: built.Records, copies: built.Copies, projects: in.Candidates}
	displayCandidates(&f, in.Candidates)
	if page {
		f.PlanPage = &model.PlanPageView{File: planPageName}
		for _, p := range f.Projects {
			f.PlanPage.Steps = append(f.PlanPage.Steps, model.PlanPageProject{Dir: p.Dir, Ecosystem: p.Ecosystem})
		}
	}
	var doc strings.Builder
	if err := report.WriteHTMLEvidence(&doc, f, "", &report.Digest{Header: built.Header, Records: built.Records, Copies: built.Copies}, nil); err != nil {
		t.Fatal(err)
	}
	r.doc = doc.String()
	return r
}

var (
	// adviceText are headings and phrases of what to do: the parts that the plan page has, or that no page has.
	adviceText = []string{"Remediation overview", "Proposed remediation plan", "Proposed changes", "Suggested remediation sequence",
		"Covered by proposed plan", "Remaining after proposed changes", "Refactor likely", "Consolidated plan", "Per-dependency detail",
		"Package recommendations", "Remediation agent handoff", "Plan coverage", "Needs a decision", "Decision evidence", "Next decision",
		"Actions in order", "Left open", "Planned: ", "Decision set: ", "Python pins that have to move", "Some upgrade options could not be verified",
		"Line with enough support", "Phase 0", "Version to patch", "plan installs", "No exact upgrade target", "No fix available",
		"Audit the project again after the change", "The plan covers", "step-by-step plan", "Audit's recommendations are in"}
	adviceID = regexp.MustCompile(` id="((?:actions|changes|decisions|saved-actions|left-open|dependency-detail|needs|sequence|phase-|act-|open-)[^"]*)"`)
	dataKind = regexp.MustCompile(` data-record="([^"]*)"`)
	anchorID = regexp.MustCompile(` id="([^"]+)"`)
	inPage   = regexp.MustCompile(`href="#([^"]*)"`)
)

// expectOnlyFindings fails for every part of a report that says what to do, and for a link to a part that is gone.
func expectOnlyFindings(t *testing.T, doc string) {
	t.Helper()
	markup := scriptBlock.ReplaceAllString(doc, "")
	for _, advice := range adviceText {
		if strings.Contains(html.UnescapeString(markup), advice) {
			t.Errorf("the report has %q", advice)
		}
	}
	for _, m := range adviceID.FindAllStringSubmatch(markup, -1) {
		t.Errorf("the report has the section or row #%s", m[1])
	}
	for _, m := range dataKind.FindAllStringSubmatch(markup, -1) {
		if !slices.Contains([]string{"instance", "package", "advisory"}, m[1]) {
			t.Errorf("the report has a record of the kind %q", m[1])
		}
	}
	ids := map[string]bool{}
	for _, m := range anchorID.FindAllStringSubmatch(markup, -1) {
		ids[m[1]] = true
	}
	for _, m := range inPage.FindAllStringSubmatch(markup, -1) {
		if !ids[m[1]] {
			t.Errorf("a link points to #%s, which the report does not have", m[1])
		}
	}
}

func TestReportShowsOnlyFindings(t *testing.T) {
	parallel(t)
	commands := 0
	savedReports(t, func(t *testing.T, r drawnReport) {
		expectOnlyFindings(t, r.doc)
		text := html.UnescapeString(r.doc)
		for _, record := range r.records {
			for _, action := range []*depdigest.Action{record.Action, record.Fallback} {
				if action == nil {
					continue
				}
				for _, command := range action.Commands {
					commands++
					if strings.Contains(text, command) {
						t.Errorf("the report has the command %q", command)
					}
				}
			}
		}
	})
	if commands == 0 {
		t.Error("no saved audit records a command, so the check of the commands shows nothing")
	}
}

// block gives the part of a page from the first place of start to the next place of end.
func block(doc, start, end string) string {
	_, rest, found := strings.Cut(doc, start)
	if !found {
		return ""
	}
	part, _, _ := strings.Cut(rest, end)
	return start + part
}

// factCheck looks up the facts of one report, each in the part of the page that belongs to its package, advisory or copy.
type factCheck struct {
	t     *testing.T
	count map[string]int
}

func (c factCheck) has(kind, owner, part, fact string) {
	c.t.Helper()
	if fact == "" {
		return
	}
	c.count[kind]++
	if !strings.Contains(part, html.EscapeString(fact)) && !strings.Contains(html.UnescapeString(part), fact) {
		c.t.Errorf("%s of %s is not on the page: %q", kind, owner, fact)
	}
}

func TestReportShowsEveryFinding(t *testing.T) {
	parallel(t)
	count := map[string]int{}
	savedReports(t, func(t *testing.T, r drawnReport) {
		c := factCheck{t, count}
		c.packages(r)
		c.instances(r)
		c.directDependencies(r)
		c.runtimes(r)
		// That the optional check of maintenance did not run is a limit of the audit, so the page says it.
		if !slices.ContainsFunc(r.findings.Projects, func(p model.Project) bool { return p.Maintenance != nil }) {
			c.has("missing check", "package maintenance", reportSection(t, r.doc, "maintenance"), " was collected.")
		}
	})
	for _, kind := range []string{"version", "scope", "severity", "recorded fix", "path", "advisory", "advisory ID", "advisory title", "score",
		"affected range", "patched range", "fixed version", "instance location", "deprecated release", "abandoned package", "replacement",
		"declared range", "installed version", "runtime status", "runtime end", "missing check"} {
		if count[kind] == 0 {
			t.Errorf("no saved audit has a fact of the kind %q, so nothing shows that the report keeps it", kind)
		}
	}
	t.Log(count)
}

func (c factCheck) packages(r drawnReport) {
	c.t.Helper()
	doc := r.doc
	for i, p := range r.findings.Projects {
		// The section of the project ends at the next one, or at the list after the last.
		_, section, _ := strings.Cut(doc, fmt.Sprintf(`id="project-%d-%s"`, i, p.Ecosystem))
		section, _, _ = strings.Cut(section, fmt.Sprintf(`id="project-%d-`, i+1))
		section, _, _ = strings.Cut(section, "<h3>No single fix recorded</h3>")
		rows := strings.Split(section, `<tr class="library-row"`)[1:]
		for _, l := range p.Libraries {
			owner := p.Dir + " " + l.Name + " " + l.Version
			if l.Abandoned != nil {
				row := block(section[max(strings.Index(section, `data-category="abandoned-package"`), 0):], "<tr><td><code>"+html.EscapeString(l.Name)+"</code></td><td>"+l.Version+"</td>", "</tr>")
				c.has("abandoned package", owner, row, l.Abandoned.Status())
				c.has("replacement", owner, row, l.Abandoned.Replacement)
			}
			if len(l.Advisories) == 0 {
				continue
			}
			row := ""
			for _, candidate := range rows {
				if strings.Contains(candidate, ` data-name="`+html.EscapeString(l.Name)+`"`) &&
					strings.Contains(candidate, `<td class="version-column">`+html.EscapeString(l.Version)+`<`) && strings.Contains(candidate, `<td class="scope-column">`+l.Scope) {
					row = candidate
				}
			}
			if row == "" {
				c.t.Errorf("the report has no row for %s (%s)", owner, l.Scope)
				continue
			}
			c.count["version"]++
			c.count["scope"]++
			c.has("severity", owner, block(row, `<td class="severity-column">`, "</td>"), severityWord(l))
			c.has("recorded fix", owner, block(row, `<td class="fix-column">`, "</td>"), l.Fix.Target)
			for _, id := range l.Fix.Unresolved {
				c.has("advisory without a fix", owner, row, id)
			}
			shown := 0
			for _, path := range l.Paths {
				if strings.Contains(html.UnescapeString(row), path.Workspace+" · "+strings.Join(path.Chain, " > ")) {
					shown++
				}
			}
			if c.count["path"] += shown; shown < min(len(l.Paths), 20) {
				c.t.Errorf("%d of %d paths of %s are on the page", shown, len(l.Paths), owner)
			}
			for _, a := range l.Advisories {
				c.advisory(doc, row, owner, l.Name, a)
			}
		}
	}
}

func (c factCheck) advisory(doc, row, owner, name string, a model.Advisory) {
	c.t.Helper()
	owner = a.ID() + " at " + owner
	part := block(doc, ` data-advisory="`+html.EscapeString(a.ID())+`"`, "</article>")
	if part == "" {
		c.t.Errorf("the report has no detail of %s", owner)
		return
	}
	c.has("advisory", owner, row, a.ShownID())
	for _, id := range a.IDs {
		c.has("advisory ID", owner, part, id)
	}
	// The tools can title an advisory differently for two packages. The row of the package has its own title.
	c.has("advisory title", owner, row, model.CleanText(a.Title))
	if a.Ordering != nil && a.Ordering.Score != nil {
		c.has("score", owner, part, fmt.Sprintf("CVSS %g ", *a.Ordering.Score))
	}
	// Where the advisory database gives ranges for the package, they stand for those of the tool.
	database, fixed := false, false
	if a.Enrichment != nil && a.Enrichment.OSV != nil {
		for _, affected := range a.Enrichment.OSV.Affected {
			for _, r := range affected.Ranges {
				for _, e := range r.Events {
					if e.Introduced != "0" {
						c.has("affected range", owner, part, e.Introduced)
					}
					c.has("affected range", owner, part, e.LastAffected)
					c.has("fixed version", owner, part, e.Fixed)
					database, fixed = database || affected.Package == name, fixed || affected.Package == name && e.Fixed != ""
				}
			}
		}
	}
	if !database {
		c.has("affected range", owner, part, a.Affected)
	}
	if !fixed {
		c.has("patched range", owner, part, a.Patched)
		for _, v := range a.FixVersions {
			c.has("fixed version", owner, part, v)
		}
	}
}

// severityWord is the highest severity of a package's advisories, in the words of the page.
func severityWord(l model.Library) string {
	words := []string{"unknown", "low", "moderate", "high", "critical"}
	top := 0
	for _, a := range l.Advisories {
		top = max(top, slices.Index(words, strings.Replace(model.AdvisoryBand(a), "medium", "moderate", 1)))
	}
	return words[top]
}

// instances checks each affected copy that the companion counts, at its own entry.
func (c factCheck) instances(r drawnReport) {
	c.t.Helper()
	for _, copy := range r.copies {
		entry := block(r.doc, `id="instance-`+copy.ID+`"`, `</pre>`)
		c.has("instance location", copy.ID, entry, copy.Location)
		c.has("instance", copy.ID, entry, copy.Name)
	}
}

// directDependencies checks what the records and the saved candidates say of a direct dependency as it is today.
func (c factCheck) directDependencies(r drawnReport) {
	c.t.Helper()
	list := usesList.FindString(r.doc)
	// Several manifests of a project can declare a package. Each has its own entry.
	entries := func(dir, name string) (found string) {
		for _, item := range strings.Split(list, "<li>")[min(1, strings.Count(list, "<li>")):] {
			start := "<code>" + html.EscapeString(dir) + "</code> · <strong>" + html.EscapeString(name)
			if strings.HasPrefix(item, start+" ") || strings.HasPrefix(item, start+"</strong>") {
				found += item
			}
		}
		return found
	}
	for _, record := range r.records {
		if record.Kind != depdigest.KindDependency || record.Affected.Copies == 0 {
			continue
		}
		entry := entries(record.Project.Dir, record.Name)
		if record.Declared != "" {
			c.has("declared range", record.ID, entry, "declared <code>"+record.Declared+"</code>")
		}
		c.has("installed version", record.ID, entry, record.Installed)
		if record.InstalledDeprecated != nil && *record.InstalledDeprecated {
			c.has("deprecated release", record.ID, block(r.doc, "<p data-deprecated>"+html.EscapeString(record.Project.Dir)+" · "+html.EscapeString(record.Name)+" ", "</p>"), "Installed release deprecated")
		}
	}
	for _, p := range r.projects {
		if p.Recommendations == nil {
			continue
		}
		for _, saved := range *p.Recommendations {
			if saved.Controller.Manifest != "" && saved.Controller.Range != "" {
				c.has("declared range", p.Dir+" "+saved.Controller.Name, entries(p.Dir, saved.Controller.Name), "declared <code>"+saved.Controller.Range+"</code>")
			}
		}
	}
}

func (c factCheck) runtimes(r drawnReport) {
	c.t.Helper()
	if r.findings.Runtimes == nil {
		return
	}
	for _, row := range r.findings.Runtimes.Summary {
		owner := row.Project + " " + row.Runtime + " " + row.Environment
		found := ""
		for _, part := range strings.Split(r.doc, "<tr data-runtime-row")[1:] {
			part, _, _ = strings.Cut(part, "</tr>")
			if strings.HasPrefix(part, fmt.Sprintf(` data-project="%s" data-runtime="%s" data-environment="%s" data-context="%s"`,
				html.EscapeString(row.Project), row.Runtime, row.Environment, html.EscapeString(row.Context))) {
				found = part
			}
		}
		c.has("runtime status", owner, block(found, "<td><code>"+row.Status, "</td>"), row.Status)
		for _, line := range row.Lines {
			c.has("runtime end", owner, found, line.End)
		}
	}
}

// The list of packages without a recorded fix says how many of their advisories name a fixed release.
func TestPackagesWithoutASingleFix(t *testing.T) {
	parallel(t)
	for sample, rows := range map[string][]string{
		"capital": {"critical · frontend · axios 0.21.4 · 31 of 31 advisories name a fixed release",
			"high · frontend · extract-zip 2.0.1 · No advisory names a fixed release",
			"high · frontend · html-minifier-terser 6.1.0 · No advisory names a fixed release",
			"high · frontend · terser 5.12.1 · 2 of 2 advisories name a fixed release"},
		"vuln-symfony": {"high · . · masterminds/html5 2.9.0 · No advisory names a fixed release"},
	} {
		doc := drawSaved(t, filepath.Join("../../docs/samples/dependency-audit", sample), true).doc
		list := block(doc, "<h3>No single fix recorded</h3>", `id="advisories"`)
		if !strings.Contains(list, "Audit recorded no single release as the fix of these packages.") {
			t.Errorf("%s: the list does not say what it holds", sample)
		}
		var got []string
		for _, item := range strings.Split(list, "<li>")[1:] {
			item, _, _ = strings.Cut(item, "</li>")
			got = append(got, text(item))
		}
		if !slices.Equal(got, rows) {
			t.Errorf("%s:\n%s\nwant\n%s", sample, strings.Join(got, "\n"), strings.Join(rows, "\n"))
		}
	}
}
