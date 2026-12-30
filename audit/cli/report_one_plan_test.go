package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// olderPlan has the words and the parts of the plan that report.html made itself.
var olderPlan = []string{"Proposed remediation plan", "Proposed changes", "Suggested remediation sequence", "Covered by proposed plan",
	"Remaining after proposed changes", "Refactor likely", "Consolidated plan", `id="actions"`, `id="changes"`, `id="saved-actions"`,
	`id="dependency-detail"`, `data-record="change"`, `data-record="proposal"`, "Planned: ", "Decision set: "}

const linkToPlan = `href="remediation-plan.html"`

func writtenReport(t *testing.T, out string) string {
	t.Helper()
	doc, _, _ := strings.Cut(string(get(t, filepath.Join(out, "report.html"))), "<script>")
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(` id="([^"]+)"`).FindAllStringSubmatch(doc, -1) {
		ids[m[1]] = true
	}
	for _, m := range regexp.MustCompile(`href="#([^"]+)"`).FindAllStringSubmatch(doc, -1) {
		if !ids[m[1]] {
			t.Errorf("a link points to #%s, which the report does not have", m[1])
		}
	}
	return doc
}

// leavesPlan fails when the report has a part of the older plan, or not one link to the page beside it.
func leavesPlan(t *testing.T, out string) string {
	t.Helper()
	doc := writtenReport(t, out)
	for _, old := range olderPlan {
		if strings.Contains(doc, old) {
			t.Errorf("the report still has %q", old)
		}
	}
	if n := strings.Count(doc, linkToPlan); n != 1 || !fileExists(filepath.Join(out, planPageName)) {
		t.Errorf("%d links to the plan page, which is there: %t", n, fileExists(filepath.Join(out, planPageName)))
	}
	return doc
}

// keepsPlan fails when the report lost its own recommendations. links is how often it names the page.
func keepsPlan(t *testing.T, out string, links int) string {
	t.Helper()
	doc := writtenReport(t, out)
	if !strings.Contains(doc, `id="changes"`) || !strings.Contains(doc, `data-record="change"`) && !strings.Contains(doc, `data-record="proposal"`) {
		t.Error("the report has no recommendations, and the plan has none either")
	}
	if got := strings.Count(doc, linkToPlan); got != links {
		t.Errorf("%d links to the plan page, want %d", got, links)
	}
	return doc
}

// The plan stands on its page only. The report has every finding, what stays open, and one link that works
// when somebody moves the folder.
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
			doc := leavesPlan(t, out)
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
			// What needs a decision is what the record leaves open, in the unit of its project.
			open := 0
			for _, p := range savedPlan(t, out).Projects {
				open += *p.Affected.Value - *p.Ends[len(p.Ends)-1].Cleared.Value
			}
			if got := strings.Count(doc, `data-record="decision"`) + strings.Count(doc, `data-record="review"`); got != open {
				t.Errorf("%d need a decision in the report, and the record leaves %d open", got, open)
			}
			before := get(t, filepath.Join(out, "report.html"))
			expect(t, 0, testEnv(), "report", "--out", out)
			if string(get(t, filepath.Join(out, "report.html"))) != string(before) {
				t.Error("audit report wrote another report")
			}
		})
	}
}

// Of several projects, those with steps on the page have none in the report. The others keep theirs.
func TestEveryProjectHasOnePlan(t *testing.T) {
	serial(t)
	dir := t.TempDir()
	args, env := mixedRepository(t, dir, "c-php")
	whole, part := filepath.Join(dir, "whole"), filepath.Join(dir, "part")
	expect(t, 0, env, append(args, "--out", whole)...)
	leavesPlan(t, whole)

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
	doc := keepsPlan(t, part, 1)
	_, changes, _ := strings.Cut(doc, `id="changes"`)
	changes, _, _ = strings.Cut(changes, "</section>")
	if !strings.Contains(changes, "a-node step 1") || strings.Contains(changes, "b-node step") || strings.Contains(changes, "c-php step") {
		t.Error("the recommendations are not those of the one project without steps")
	}
	if !strings.Contains(doc, "for <code>b-node</code> (npm) and <code>c-php</code> (php): <a "+linkToPlan) {
		t.Error("the report does not name the projects whose steps are on the page")
	}
}

// A run without a page, or whose page is not known to be of these findings, keeps the recommendations of the
// report and has no link.
func TestReportWithoutPageKeepsItsPlan(t *testing.T) {
	serial(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	env = numbered(env)
	source, other := filepath.Join(dir, "source"), filepath.Join(dir, "other")
	recommendationRun(t, env, target, source)
	recommendationRun(t, env, target, other)
	leavesPlan(t, source)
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
		keepsPlan(t, report(t, func(string) {}), 0)
	})
	t.Run("the record cannot be made", func(t *testing.T) {
		setBuildPlan(t, func(remediationplan.Input) (remediationplan.Record, error) {
			return remediationplan.Record{}, errors.New("no order")
		})
		keepsPlan(t, report(t, func(string) {}), 0)
	})
	t.Run("the page is lost, and the plan stays as it is", func(t *testing.T) {
		keepsPlan(t, report(t, func(out string) {
			remove(out, planPageName)
			put(t, filepath.Join(out, planWorkName), []byte("{"))
		}), 0)
	})
	t.Run("the plan is of another run", func(t *testing.T) {
		keepsPlan(t, report(t, func(out string) {
			for _, name := range []string{planName, planPageName} {
				put(t, filepath.Join(out, name), get(t, filepath.Join(other, name)))
			}
			put(t, filepath.Join(out, planWorkName), []byte("{"))
		}), 0)
	})
	// These two leave the plan of this run as it is, or draw its page again with the work.
	t.Run("the plan of this run stays as it is", func(t *testing.T) {
		leavesPlan(t, report(t, func(out string) { put(t, filepath.Join(out, planWorkName), []byte("{")) }))
	})
	t.Run("the page shows the work", func(t *testing.T) {
		leavesPlan(t, report(t, func(out string) {
			_, work := workOn(t, get(t, filepath.Join(out, planName)))
			put(t, filepath.Join(out, planWorkName), encodedWork(t, work))
		}))
	})
	t.Run("findings alone", func(t *testing.T) {
		out := copyBundle(t, source)
		remove(out, "raw")
		invoke(ownEnv(t, laterWithoutID(t, env)), "enrich", "--out", out, "--offline")
		if doc := writtenReport(t, out); strings.Contains(doc, linkToPlan) || fileExists(filepath.Join(out, planPageName)) {
			t.Error("a report without a plan links one")
		}
	})
	t.Run("no recommendations asked", func(t *testing.T) {
		out := filepath.Join(dir, "plain")
		expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv")
		if doc := keepsPlan(t, out, 1); !strings.Contains(doc, `The <a `+linkToPlan+`>remediation plan</a> has no steps, and says why.`) {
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
