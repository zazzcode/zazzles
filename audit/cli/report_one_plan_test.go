package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

const linkToPlan = `href="remediation-plan.html"`

// linksPlan fails when the report has more than findings, or not one link to the page beside it. It gives the report.
func linksPlan(t *testing.T, out string) string {
	t.Helper()
	doc := reportDoc(t, out)
	expectOnlyFindings(t, doc)
	if n := strings.Count(doc, linkToPlan); n != 1 || !fileExists(filepath.Join(out, planPageName)) {
		t.Errorf("%d links to the plan page, which is there: %t", n, fileExists(filepath.Join(out, planPageName)))
	}
	return doc
}

// linksNoPlan fails when the report has more than findings, or a link to a plan page, or does not say why it has none.
func linksNoPlan(t *testing.T, out string) {
	t.Helper()
	doc := reportDoc(t, out)
	expectOnlyFindings(t, doc)
	if strings.Contains(doc, linkToPlan) {
		t.Error("the report links a plan page")
	}
	if !strings.Contains(doc, "There is no link to a remediation plan: Audit found no plan page of this audit in the folder of this report.") {
		t.Error("the report does not say why it has no link")
	}
}

// The plan stands on its page only. The report has every finding, and one link that works when somebody moves the folder.
func TestReportHoldsNoPlan(t *testing.T) {
	parallel(t)
	for name, run := range map[string]func(t *testing.T) string{
		"with counted copies": func(t *testing.T) string { return nodeFixtureRun(t, "node-ordering", nil) },
		"with packages": func(t *testing.T) string {
			return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), nil)
		},
	} {
		t.Run(name, func(t *testing.T) {
			out := run(t)
			doc := linksPlan(t, out)
			for _, p := range findings(t, out).Projects {
				for _, l := range p.Libraries {
					for _, a := range l.Advisories {
						if !strings.Contains(doc, `data-advisory="`+a.ID()+`"`) {
							t.Errorf("the report lost %s of %s", a.ID(), l.Name)
						}
					}
					if l.Fix.Target != "" && !strings.Contains(doc, l.Fix.Target) {
						t.Errorf("the report lost the fixed release %s of %s", l.Fix.Target, l.Name)
					}
				}
			}
			before := get(t, filepath.Join(out, "report.html"))
			expect(t, 0, testEnv(), "report", "--out", out)
			if string(get(t, filepath.Join(out, "report.html"))) != string(before) {
				t.Error("audit report wrote another report")
			}
		})
	}
}

// Of several projects, the report names those that have steps on the page.
func TestReportNamesTheProjectsWithSteps(t *testing.T) {
	serial(t)
	dir := t.TempDir()
	args, env := mixedRepository(t, dir, "c-php")
	whole, part := filepath.Join(dir, "whole"), filepath.Join(dir, "part")
	expect(t, 0, env, append(args, "--out", whole)...)
	linksPlan(t, whole)

	setBuildPlan(t, func(in remediationplan.Input) (remediationplan.Record, error) {
		// The steps of the first project need one that nobody has, so they have no place.
		in.Projects[0].Plan.Steps = slices.Clone(in.Projects[0].Plan.Steps)
		in.Projects[0].Plan.Steps[0].Needs = []string{"nobody"}
		return remediationplan.Build(in)
	})
	invoke(ownEnv(t, env), append(args, "--out", part)...)
	if noPlanReason(savedPlan(t, part).Projects[0]) == "" {
		t.Fatal("every project has steps, so the run shows nothing")
	}
	if doc := linksPlan(t, part); !strings.Contains(doc, "What to do for <code>b-node</code> (npm) and <code>c-php</code> (php), and why there are no steps for the rest: <a "+linkToPlan) {
		t.Error("the report does not name the projects whose steps are on the page")
	}
}

// A run without a page, or whose page is not known to be of these findings, has no link and says so.
func TestReportWithoutPageHasNoLink(t *testing.T) {
	serial(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	env = numbered(env)
	source, other := filepath.Join(dir, "source"), filepath.Join(dir, "other")
	recommendationRun(t, env, target, source)
	recommendationRun(t, env, target, other)
	linksPlan(t, source)
	report := func(t *testing.T, change func(out string)) string {
		out := copyBundle(t, source)
		change(out)
		invoke(ownEnv(t, laterWithoutID(t, env)), "report", "--out", out)
		return out
	}
	remove := func(out string, names ...string) {
		for _, name := range names {
			if err := os.RemoveAll(filepath.Join(out, name)); err != nil {
				t.Fatal(err)
			}
		}
	}

	t.Run("the page cannot be drawn", func(t *testing.T) {
		setDrawPage(t, func(io.Writer, remediationplan.Record) error { return errors.New("no sentence") })
		linksNoPlan(t, report(t, func(string) {}))
	})
	t.Run("the record cannot be made", func(t *testing.T) {
		setBuildPlan(t, func(remediationplan.Input) (remediationplan.Record, error) {
			return remediationplan.Record{}, errors.New("no order")
		})
		linksNoPlan(t, report(t, func(string) {}))
	})
	t.Run("the page is lost, and the plan stays as it is", func(t *testing.T) {
		linksNoPlan(t, report(t, func(out string) {
			remove(out, planPageName)
			put(t, filepath.Join(out, planWorkName), []byte("{"))
		}))
	})
	t.Run("the plan is of another run", func(t *testing.T) {
		linksNoPlan(t, report(t, func(out string) {
			for _, name := range []string{planName, planPageName} {
				put(t, filepath.Join(out, name), get(t, filepath.Join(other, name)))
			}
			put(t, filepath.Join(out, planWorkName), []byte("{"))
		}))
	})
	// These two leave the plan of this run as it is, or draw its page again with the work.
	t.Run("the plan of this run stays as it is", func(t *testing.T) {
		linksPlan(t, report(t, func(out string) { put(t, filepath.Join(out, planWorkName), []byte("{")) }))
	})
	t.Run("the page shows the work", func(t *testing.T) {
		linksPlan(t, report(t, func(out string) {
			_, work := workOn(t, get(t, filepath.Join(out, planName)))
			put(t, filepath.Join(out, planWorkName), encodedWork(t, work))
		}))
	})
	t.Run("findings alone", func(t *testing.T) {
		out := copyBundle(t, source)
		remove(out, "raw")
		invoke(ownEnv(t, laterWithoutID(t, env)), "enrich", "--out", out, "--offline")
		if linksNoPlan(t, out); fileExists(filepath.Join(out, planPageName)) {
			t.Error("a command without the raw files drew a plan page")
		}
	})
	t.Run("no recommendations asked", func(t *testing.T) {
		out := filepath.Join(dir, "plain")
		expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv")
		if doc := linksPlan(t, out); !strings.Contains(doc, `Why there are no steps: <a `+linkToPlan+`>remediation plan</a>.`) {
			t.Error("the report does not say that the plan has no steps")
		}
	})
}

// What the report learns of the page: whose steps they are, who moves the pins, and that a page left in the
// folder counts only when it is known to be of these findings.
func TestWhatTheReportKnowsOfThePage(t *testing.T) {
	parallel(t)
	fakeTools(t)
	set, _ := setRun(t, made(), map[string]string{".python-version": "3.13\n", "requirements.txt": "a==1\nb==1\n"})
	rows := nodeFixtureRun(t, "node-ordering", nil)
	for out, pins := range map[string]bool{set: true, rows: false} {
		f, p := findings(t, out), onlyProject(t, out)
		page := planPageBeside(f, out, "")
		if p.NoPlan != nil || !page.Has(p.Dir, p.Ecosystem) || page.MovesPins(p.Dir, p.Ecosystem) != pins {
			t.Errorf("the page of a plan from %q: %+v", p.Source, page)
		}
		// These runs have no ID, so a page that no command drew just now can be of any findings.
		if f.AuditRun != nil || planPageBeside(f, "", out) != nil {
			t.Error("a saved page is linked, and nobody knows of which findings it is")
		}
	}
}
