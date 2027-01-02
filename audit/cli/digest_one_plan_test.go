package cli

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

const (
	planForAll     = "What to do, and in which order: `remediation-plan.html`. For a program: `audit query plan --bundle <this folder>`."
	planForProgram = "`remediation-plan.html`. For a program: `audit query plan --bundle <this folder>`."
)

// planParts are the parts of digest.md and summary.md that tell a reader what to do.
var planParts = []string{"## Actions in order", "### Commands and notes", "(commands and notes)", "## Refresh set", "## Parent set", "## Override set",
	"Order: canonical", "Decision set: ", "| Alone |"}

// planDenials say that there is no plan, or send the reader to another list of recommendations.
var planDenials = []string{"no step-by-step plan", "ecommendations are in `remediation.json`", "recorded no recommendation"}

// planTexts gives the two Markdown files of a bundle.
func planTexts(t *testing.T, out string) map[string]string {
	t.Helper()
	return map[string]string{digestName: string(get(t, filepath.Join(out, digestName))), "summary.md": string(get(t, filepath.Join(out, "summary.md")))}
}

// withoutItsPage gives a copy of a bundle whose page was lost and whose plan stays as it is, after audit report.
func withoutItsPage(t *testing.T, out string) string {
	t.Helper()
	dir := copyBundle(t, out)
	if err := os.Remove(filepath.Join(dir, planPageName)); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, planWorkName), []byte("{"))
	invoke(ownEnv(t, testEnv()), "report", "--out", dir)
	if fileExists(filepath.Join(dir, planPageName)) || !fileExists(filepath.Join(dir, planName)) {
		t.Fatal("the folder has a page, or it lost its plan")
	}
	return dir
}

// otherWithoutPage checks the files that depend on the page, and takes them out of both lists. Without the page the
// report has no link. When the plan has steps, digest.md and summary.md then have a plan of their own, and run.json
// has the hash of the digest.
func otherWithoutPage(t *testing.T, files, with map[string]string, steps bool) {
	t.Helper()
	names := []string{"report.html"}
	if steps {
		names = append(names, digestName, "summary.md", "raw/run.json")
	}
	for _, name := range names {
		if files[name] == "" || files[name] == with[name] {
			t.Errorf("%s is the one of a folder with a page", name)
		}
		delete(files, name)
		delete(with, name)
	}
}

// manifestBesideDigest is the manifest of a bundle without what it says of digest.md.
func manifestBesideDigest(t *testing.T, out string) string {
	t.Helper()
	m := runManifest(t, out)
	m.Digest = nil
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// holdsNoPlan fails when one of the two files tells a reader what to do, or denies the plan that is beside it.
func holdsNoPlan(t *testing.T, out, sentence string) {
	t.Helper()
	if !fileExists(filepath.Join(out, planPageName)) {
		t.Fatal("the run has no page")
	}
	for name, text := range planTexts(t, out) {
		for _, part := range slices.Concat(planParts, planDenials) {
			if strings.Contains(text, part) {
				t.Errorf("%s has %q", name, part)
			}
		}
		if n := strings.Count(text, sentence); n != 1 || strings.Count(text, planForProgram) != 1 {
			t.Errorf("%s has the sentence on the plan %d times, want once: %s", name, n, sentence)
		}
	}
}

// needSteps fails when a project of the bundle has no steps in its record.
func needSteps(t *testing.T, out string) remediationplan.Record {
	t.Helper()
	r := savedPlan(t, out)
	for _, p := range r.Projects {
		if p.NoPlan != nil || len(p.Steps) == 0 {
			t.Fatalf("%s (%s) has no steps, so the run shows nothing: %s", p.Dir, p.Ecosystem, noPlanReason(p))
		}
	}
	return r
}

// mixedRun audits two npm projects and a PHP project.
func mixedRun(t *testing.T, extra ...string) string {
	t.Helper()
	dir := t.TempDir()
	args, env := mixedRepository(t, dir, "c-php")
	out := filepath.Join(dir, "out")
	invoke(ownEnv(t, env), append(append(args, extra...), "--out", out)...)
	return out
}

// workspaceRun audits a pnpm workspace with remediation facts.
func workspaceRun(t *testing.T, flags ...string) string {
	t.Helper()
	fakeTools(t, "pnpm")
	env := testEnv()
	env.advisoryTransport = adviceTransport(noAdvisoryLookup)
	env.packageTransport = adviceTransport(func(req *http.Request) (*http.Response, error) {
		name, year := strings.TrimPrefix(req.URL.Path, "/"), fixedTime.AddDate(-1, 0, 0).Format(time.RFC3339)
		releases, times := map[string]any{}, map[string]string{}
		for _, version := range []string{"1.0.0", "1.1.0", "2.0.0"} {
			releases[version] = map[string]any{"name": name, "version": version,
				"dist": map[string]string{"tarball": "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"}}
			times[version] = year
		}
		data, _ := json.Marshal(map[string]any{"name": name, "versions": releases, "time": times})
		return releaseReply(data)
	})
	target := cloneFixture(t, t.TempDir(), workspaceServices)
	// With an override of its own, the project gets no steps.
	editText(t, filepath.Join(target, "pnpm-lock.yaml"), "  autoInstallPeers: false\noverrides:\n  zz-private: 1.0.0\n", "  autoInstallPeers: false\n")
	return runWorkspaceServices(t, env, target, append([]string{"--sources", "osv", "--remediation-facts", "--min-release-age=0"}, flags...)...)
}

// yarnJourney audits the Yarn 4 journey project.
func yarnJourney(t *testing.T, edit func(lock []byte) []byte) string {
	t.Helper()
	target := t.TempDir()
	put(t, filepath.Join(target, "package.json"), get(t, filepath.Join(yarnCommandsDir, "journey", "package.json")))
	lock := get(t, filepath.Join(yarnCommandsDir, "journey", "4", "yarn.lock"))
	if edit != nil {
		lock = edit(lock)
	}
	put(t, filepath.Join(target, "yarn.lock"), lock)
	put(t, filepath.Join(target, "index.js"), []byte("require('zz-tool')\n"))
	yarnScanner(t, journeyOSV(), 1, "")
	env := testEnv()
	env.advisoryTransport, env.packageTransport = adviceTransport(noAdvisoryLookup), adviceTransport(journeyRegistry)
	out := filepath.Join(t.TempDir(), "out")
	expect(t, 0, env, "run", "--target", target, "--out", out, "--sources", "osv", "--remediation-facts", "--min-release-age=0")
	return out
}

// composerRun audits one PHP project.
func composerRun(t *testing.T) string {
	t.Helper()
	fakeTools(t)
	dir := t.TempDir()
	manifest, lock, all, prod := phpRecommendationFixture()
	for name, text := range map[string]string{"target/composer.json": manifest, "target/composer.lock": lock, "all.json": all, "prod.json": prod} {
		put(t, filepath.Join(dir, filepath.FromSlash(name)), []byte(text))
	}
	env := testEnv()
	env.advisoryTransport, env.packageTransport = adviceTransport(noAdvisoryLookup), adviceTransport(packagistFixtureResponse)
	out := filepath.Join(dir, "out")
	expect(t, 0, env, "ingest", "--target", filepath.Join(dir, "target"), "--out", out, "--sources", "osv", "--remediation-facts",
		"--composer-all", filepath.Join(dir, "all.json"), "--composer-prod", filepath.Join(dir, "prod.json"))
	return out
}

// pinSetRun audits a Python project whose pins get one set of versions.
func pinSetRun(t *testing.T) string {
	t.Helper()
	fakeTools(t)
	out, _ := setRun(t, made(), map[string]string{".python-version": "3.13\n", "requirements.txt": "a==1\nb==1\n"})
	return out
}

// The steps stand on the page only. The two files name it once, and a selection of members says for whom it is.
func TestDigestHoldsNoPlan(t *testing.T) {
	parallel(t)
	const whole = "What to do, and in which order, for the whole project and not only for the selected copies: " + planForProgram
	for _, tc := range []struct {
		name, sentence string
		run            func(t *testing.T) string
	}{
		{"npm", planForAll, func(t *testing.T) string { return nodeFixtureRun(t, "node-ordering", nil) }},
		{"npm with sets and decisions", planForAll, queryTwoControllers},
		{"pnpm workspace", planForAll, func(t *testing.T) string { return workspaceRun(t) }},
		{"pnpm workspace, two members", whole, func(t *testing.T) string { return workspaceRun(t, "--member", "apps/a", "--member", "libs/common") }},
		{"Yarn", planForAll, func(t *testing.T) string { return yarnJourney(t, nil) }},
		{"three projects", planForAll, func(t *testing.T) string { return mixedRun(t) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.run(t)
			needSteps(t, out)
			holdsNoPlan(t, out, tc.sentence)
		})
	}
}

// Audit counts no copies for these projects. That says nothing about their plan.
func TestNoFileDeniesThePlan(t *testing.T) {
	parallel(t)
	for name, run := range map[string]func(t *testing.T) string{
		"Composer":                      composerRun,
		"Python with a set of versions": pinSetRun,
		"Python with plan actions": func(t *testing.T) string {
			return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), nil)
		},
		"npm": func(t *testing.T) string { return nodeFixtureRun(t, "node-ordering", nil) },
	} {
		t.Run(name, func(t *testing.T) {
			out := run(t)
			p := needSteps(t, out).Projects[0]
			holdsNoPlan(t, out, planForAll)
			if got := queryOK(t, "plan", "--bundle", out); !strings.Contains(got, strconv.Quote(p.Steps[0].ID)) {
				t.Errorf("the command that the files name prints no step %s:\n%s", p.Steps[0].ID, got)
			}
			if p.Affected.Of != remediationplan.OfPackages {
				return
			}
			for name, text := range planTexts(t, out) {
				if n := strings.Count(text, "still open. `remediation-plan.html` says what the plan leaves open. The advisories are in `findings.json`.\n"); n != 2 {
					t.Errorf("%s says %d times where the rest is, want in Verdict and in Left open:\n%s", name, n, text)
				}
			}
		})
	}
}

const checkHeading = "Check before you follow the page"

// undatedRun audits the npm fixture with a fix that needs a new package whose publish time the registry does not give.
func undatedRun(t *testing.T) string {
	t.Helper()
	base := runtimeFixtureRegistry(t, "node-ordering")
	return nodeFixtureRunOn(t, "node-ordering", adviceTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/zz-fresh" {
			return releaseReply([]byte(`{"name":"zz-fresh","versions":{"1.0.0":{"name":"zz-fresh","version":"1.0.0",` +
				`"dist":{"tarball":"https://registry.npmjs.org/zz-fresh/-/zz-fresh-1.0.0.tgz"}}}}`))
		}
		resp, err := base(req)
		if err != nil || req.URL.Path != "/zz-server" {
			return resp, err
		}
		data, err := io.ReadAll(resp.Body)
		// The project's own releases are old, so the limit holds none of them. Only zz-fresh has no publish time.
		data = bytes.ReplaceAll(data, []byte(`"dependencies": {}`), []byte(`"dependencies": {"zz-fresh": "1.0.0"}`))
		data = bytes.Replace(data, []byte(`"versions"`), []byte(`"time": {"1.0.0": "2020-01-01T00:00:00Z", "2.0.0": "2020-01-01T00:00:00Z"}, "versions"`), 1)
		resp.Body = io.NopCloser(bytes.NewReader(data))
		return resp, err
	}), nil, "--min-release-age=24h")
}

// The page has no warning of a row, so the two files keep them, after audit run and after audit report.
func TestDigestKeepsTheWarningsOfRows(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, want string
		run        func(t *testing.T) string
	}{
		{"a package to remove", "- `zz-parent`: Not known: whether the package has an install script. Read `scripts` in its published `package.json` before you remove it.",
			func(t *testing.T) string { return yarnJourney(t, nil) }},
		{"a new package of unknown age", "- `zz-server`: Also installs `zz-fresh 1.0.0` with an unknown publish time: check its age against the minimum release age.", undatedRun},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.run(t)
			needSteps(t, out)
			check := func(out string) {
				t.Helper()
				holdsNoPlan(t, out, planForAll)
				for name, text := range planTexts(t, out) {
					if got := markdownSections(text)[checkHeading]; got != "## "+checkHeading+"\n\n"+tc.want {
						t.Errorf("%s has %q, want %q", name, got, tc.want)
					}
					if !strings.Contains(text, "\n## "+checkHeading+"\n") || strings.Index(text, "\n## Verdict\n") > strings.Index(text, "\n## "+checkHeading+"\n") ||
						strings.Index(text, "\n## "+checkHeading+"\n") > strings.Index(text, "\n## Run conditions\n") {
						t.Errorf("%s: the section does not stand after the verdict", name)
					}
				}
			}
			check(out)
			again := copyBundle(t, out)
			expect(t, 0, testEnv(), "report", "--out", again)
			check(again)
		})
	}
	for name, run := range map[string]func(t *testing.T) string{
		"Composer":                   composerRun,
		"Python with a set":          pinSetRun,
		"npm without such a warning": func(t *testing.T) string { return nodeFixtureRun(t, "node-ordering", nil) },
	} {
		t.Run(name, func(t *testing.T) {
			out := run(t)
			needSteps(t, out)
			for file, text := range planTexts(t, out) {
				if strings.Contains(text, checkHeading) {
					t.Errorf("%s has the section, and no row has a warning", file)
				}
			}
		})
	}
}

// Without a page that is known to be of these findings the two files are the only text that says what to do.
func TestDigestKeepsItsPlanWithoutThePage(t *testing.T) {
	serial(t)
	dir := t.TempDir()
	args, env := mixedRepository(t, dir, "c-php")
	env = numbered(env)
	source, other := filepath.Join(dir, "source"), filepath.Join(dir, "other")
	for _, out := range []string{source, other} {
		expect(t, 0, env, append(args, "--out", out)...)
		holdsNoPlan(t, out, planForAll)
	}
	report := func(t *testing.T, change func(out string)) string {
		out := copyBundle(t, source)
		change(out)
		invoke(ownEnv(t, laterWithoutID(t, env)), "report", "--out", out)
		return out
	}
	remove := func(t *testing.T, out, name string) {
		if err := os.Remove(filepath.Join(out, name)); err != nil {
			t.Fatal(err)
		}
	}
	var first map[string]string
	for _, tc := range []struct {
		name string
		run  func(t *testing.T) string
	}{
		{"the page is lost, and the plan stays as it is", func(t *testing.T) string {
			return report(t, func(out string) {
				remove(t, out, planPageName)
				put(t, filepath.Join(out, planWorkName), []byte("{"))
			})
		}},
		{"the page cannot be drawn", func(t *testing.T) string {
			setDrawPage(t, func(io.Writer, remediationplan.Record) error { return errors.New("no sentence") })
			return report(t, func(string) {})
		}},
		{"the record cannot be made", func(t *testing.T) string {
			setBuildPlan(t, func(remediationplan.Input) (remediationplan.Record, error) {
				return remediationplan.Record{}, errors.New("no order")
			})
			return report(t, func(string) {})
		}},
		{"the page is of another run", func(t *testing.T) string {
			return report(t, func(out string) {
				for _, name := range []string{planName, planPageName} {
					put(t, filepath.Join(out, name), get(t, filepath.Join(other, name)))
				}
				put(t, filepath.Join(out, planWorkName), []byte("{"))
			})
		}},
		{"no project has steps that could be placed", func(t *testing.T) string {
			setBuildPlan(t, func(in remediationplan.Input) (remediationplan.Record, error) {
				for i := range in.Projects {
					in.Projects[i].Plan.Steps = slices.Clone(in.Projects[i].Plan.Steps)
					in.Projects[i].Plan.Steps[0].Needs = []string{"nobody"}
				}
				return remediationplan.Build(in)
			})
			return report(t, func(string) {})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := planTexts(t, tc.run(t))
			if first == nil {
				first = got
			}
			for name, text := range got {
				if strings.Contains(text, planPageName) {
					t.Errorf("%s names a page that is not there, or has no steps", name)
				}
				if text != first[name] {
					t.Errorf("%s is another one than without the page", name)
				}
				for _, part := range []string{"Order: canonical", "## Actions in order: `a-node` (npm, ", "## Actions in order: `b-node` (npm, ", "Decision set: ",
					"This report has no step-by-step plan for PHP. Both are still open.", "Audit's recommendations are in `remediation.json`."} {
					if !strings.Contains(text, part) {
						t.Errorf("%s lacks %q", name, part)
					}
				}
			}
			if !strings.Contains(got[digestName], "### Commands and notes\n\n1. `set:a-node:refresh`: ") {
				t.Error("digest.md lacks the entries of its rows")
			}
		})
	}
	for name, run := range map[string]func(t *testing.T) string{
		"no recommendations asked": queryWorkspace,
		// The plan needs a package that is not in the selection and has no row, so Audit places no step.
		"a selection without a package of the plan": func(t *testing.T) string { return workspaceRun(t, "--member", "apps/a") },
	} {
		t.Run(name, func(t *testing.T) {
			out := run(t)
			if noPlanReason(savedPlan(t, out).Projects[0]) == "" {
				t.Fatal("the run has steps, so it shows nothing")
			}
			for name, text := range planTexts(t, out) {
				if strings.Contains(text, planPageName) || !strings.Contains(text, "## Actions in order") || !strings.Contains(text, "Order: canonical") {
					t.Errorf("%s lost its table", name)
				}
			}
		})
	}
}

// Of several projects those without steps on the page keep all they have, and the sentence names the others.
func TestOnlyProjectsWithoutStepsKeepTheirTable(t *testing.T) {
	setBuildPlan(t, func(in remediationplan.Input) (remediationplan.Record, error) {
		// The steps of the first project need one that nobody has, so they have no place.
		in.Projects[0].Plan.Steps = slices.Clone(in.Projects[0].Plan.Steps)
		in.Projects[0].Plan.Steps[0].Needs = []string{"nobody"}
		return remediationplan.Build(in)
	})
	out := mixedRun(t)
	if p := savedPlan(t, out).Projects; noPlanReason(p[0]) == "" || p[1].NoPlan != nil || p[2].NoPlan != nil {
		t.Fatal("the run does not have one project without steps, and two with them")
	}
	before := planTexts(t, withoutItsPage(t, out))
	for name, text := range planTexts(t, out) {
		got, want := markdownSections(text), markdownSections(before[name])
		const kept, left = "Actions in order: `a-node` (npm, `a-node/package.json`)", "Actions in order: `b-node` (npm, `b-node/package.json`)"
		if want[kept] == "" || got[kept] != want[kept] {
			t.Errorf("%s: the table of the project without steps\n%s\nwant\n%s", name, got[kept], want[kept])
		}
		if want[left] == "" || got[left] != "" {
			t.Errorf("%s has a table for a project with steps on the page", name)
		}
		for _, heading := range []string{"Refresh set", "Parent set", "Override set"} {
			var lines []string
			for _, line := range strings.Split(want[heading], "\n") {
				if strings.Contains(line, "(`a-node`)") {
					lines = append(lines, line)
				}
			}
			for _, line := range lines {
				if !strings.Contains(got[heading], line) {
					t.Errorf("%s lost %q", name, line)
				}
			}
			if strings.Contains(got[heading], "(`b-node`)") {
				t.Errorf("%s: %s has a package of a project with steps on the page", name, heading)
			}
		}
		if n := strings.Count(text, "What to do for `b-node` (npm) and `c-php` (php), and in which order: "+planForProgram); n != 1 {
			t.Errorf("%s names the projects with steps %d times", name, n)
		}
		if !strings.Contains(text, "Order: canonical") || !strings.Contains(text, "Decision set: ") {
			t.Errorf("%s lost what explains its table", name)
		}
		_, decision, _ := strings.Cut(text, "Decision set: ")
		if decision, _, _ = strings.Cut(decision, "\n"); strings.Contains(decision, "b-node") {
			t.Errorf("%s asks to open a row that it does not have: %s", name, decision)
		}
		for _, denial := range planDenials {
			if strings.Contains(text, denial) {
				t.Errorf("%s has %q", name, denial)
			}
		}
	}
}

// leftRow is a line of Left open: its packages and its copies.
var leftRow = regexp.MustCompile("(?m)^\\| `(?:residual|dep|res|pkg|runtime)[^|]*\\| ([^|]*) \\| [^|]* \\| (\\d+) \\|")

// What is cleared and what stays open are told by the digest from its rows and by the record from its steps.
func TestDigestAndPlanLeaveTheSameOpen(t *testing.T) {
	open := 0
	for name, run := range map[string]func(t *testing.T) string{
		"npm":                  func(t *testing.T) string { return nodeFixtureRun(t, "node-ordering", nil) },
		"npm with copies left": queryTwoControllers,
		"npm, a large graph":   largeGraphBundle,
		"pnpm workspace":       func(t *testing.T) string { return workspaceRun(t) },
		"Yarn":                 func(t *testing.T) string { return yarnJourney(t, nil) },
		"three projects":       func(t *testing.T) string { return mixedRun(t) },
	} {
		t.Run(name, func(t *testing.T) {
			out := run(t)
			cleared, affected := 0, 0
			stays := map[string]int{}
			for _, p := range needSteps(t, out).Projects {
				if p.Affected.Of != remediationplan.OfAffectedCopies {
					continue
				}
				affected += *p.Affected.Value
				cleared += *p.Ends[len(p.Ends)-1].Cleared.Value
				for _, e := range p.Beside.StaysOpen {
					if e.PackagesMore > 0 {
						t.Fatal("the record does not name every open package")
					}
					for _, of := range e.Packages {
						stays[of.Name+" "+of.Version] += of.Count
					}
				}
			}
			digest := planTexts(t, out)[digestName]
			if want := "Planned: " + strconv.Itoa(cleared) + " cleared by "; affected == 0 || !strings.Contains(digest, want) ||
				!strings.Contains(digest, " Left: "+strconv.Itoa(affected-cleared)+" in ") {
				t.Errorf("the record clears %d of %d copies, and digest.md says\n%s", cleared, affected, markdownSections(digest)["Verdict"])
			}
			left := map[string]int{}
			for _, row := range leftRow.FindAllStringSubmatch(markdownSections(digest)["Left open"], -1) {
				n, _ := strconv.Atoi(row[2])
				left[strings.ReplaceAll(row[1], "`", "")] += n
			}
			sum := 0
			for name, n := range stays {
				sum += n
				if left[name] != n {
					t.Errorf("%s stays open %d times in the record, and %d times in digest.md: %v", name, n, left[name], left)
				}
			}
			if sum != affected-cleared || len(left) != len(stays) {
				t.Errorf("the record leaves %v open, and digest.md %v", stays, left)
			}
			open += sum
		})
	}
	if open == 0 {
		t.Error("no run leaves a copy open, so the packages were not compared")
	}
}

// codeSpan is a value of a Markdown file: a name, a release, a file or a command.
var codeSpan = regexp.MustCompile("`([^`]+)`")

// flagFields are the words of a table that are no value, and what the record has for them.
var flagFields = map[string]string{"code-change": `"hint":"likely"`, "usage?": `"status":"inconclusive"`, "joint": `"with":["`, "needs": `"requires":["`,
	"node >=20": `"runtime":{"node":">=20"}`, "scripts": `"install_script_unknown"`}

// Each value of a table that left, and of its entry, is in the row's record, and the record is the same with the page and without it.
func TestRowsKeepWhatTheTablesHad(t *testing.T) {
	parallel(t)
	for name, run := range map[string]func(t *testing.T) string{
		"npm with sets and decisions": queryTwoControllers,
		"pnpm workspace":              func(t *testing.T) string { return workspaceRun(t) },
		"npm with a runtime":          func(t *testing.T) string { return nodeFixtureRun(t, "node-ordering", nil) },
		"Yarn":                        func(t *testing.T) string { return yarnJourney(t, nil) },
	} {
		t.Run(name, func(t *testing.T) {
			out := run(t)
			needSteps(t, out)
			old := withoutItsPage(t, out)
			if !bytes.Equal(get(t, filepath.Join(out, dependenciesName)), get(t, filepath.Join(old, dependenciesName))) {
				t.Error("the records depend on the page")
			}
			_, table, _ := strings.Cut(planTexts(t, old)[digestName], "\n## Actions in order: ")
			table, _, _ = strings.Cut(table, "\n## ")
			rows, values := 0, 0
			for _, r := range storedDependencyRecords(t, out) {
				if r.Order == nil {
					continue
				}
				rows++
				order := strconv.Itoa(*r.Order)
				_, row, found := strings.Cut(table, "\n| "+order+" | ")
				_, entry, noted := strings.Cut(table, "\n"+order+". ")
				if !found || !noted {
					t.Fatalf("no row or no entry %s in\n%s", order, table)
				}
				row, _, _ = strings.Cut(row, "\n")
				entry, _, _ = strings.Cut(entry, "\n")
				var record bytes.Buffer
				encoder := json.NewEncoder(&record)
				encoder.SetEscapeHTML(false)
				if err := encoder.Encode(r); err != nil {
					t.Fatal(err)
				}
				for _, span := range codeSpan.FindAllStringSubmatch(row+entry, -1) {
					value := span[1]
					if value == "-" {
						continue
					}
					values++
					flag, _, _ := strings.Cut(value, ":#")
					if !strings.Contains(record.String(), cmp.Or(flagFields[flag], value)) {
						t.Errorf("row %s has %q, and its record has not: %s", order, value, record.String())
					}
				}
				if r.Action == nil || !strings.Contains(row, " "+r.Action.Class+" ") || r.Clears == nil || r.Leaves == nil || r.OpenAfter == nil || r.StandaloneClears == nil {
					t.Errorf("the record lacks what row %s had: %s", order, row)
				}
			}
			if rows == 0 || values == 0 {
				t.Errorf("%d rows with %d values", rows, values)
			}
		})
	}
}

// What the cards of the Agent read in digest.md is there beside a page, in the words of a digest without one.
func TestDigestHasWhatTheCardsRead(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name  string
		run   func(t *testing.T) string
		parts []string
	}{
		{"npm", func(t *testing.T) string { return nodeFixtureRun(t, "node-floor", nil) },
			[]string{"- Node floor, ", " Release age: ", "## Support ends within twelve months or is unknown", "## Left open"}},
		{"Yarn", func(t *testing.T) string { return yarnJourney(t, nil) }, []string{" Commands: Yarn 4."}},
		{"Yarn without a known version", func(t *testing.T) string {
			return yarnJourney(t, func(lock []byte) []byte {
				return bytes.Replace(lock, []byte("  version: 10\n"), []byte("  version: 6\n"), 1)
			})
		}, []string{" Commands: none; the Yarn version is not known."}},
		{"Python", func(t *testing.T) string {
			base := pythonFixtureRegistry(t, "python-eol-plan", nil)
			return pythonFixtureRun(t, "python-eol-plan", adviceTransport(func(req *http.Request) (*http.Response, error) {
				resp, err := base(req)
				if err != nil || !strings.HasPrefix(req.URL.Path, "/pypi/zz-web/") || resp.StatusCode != 200 {
					return resp, err
				}
				data, err := io.ReadAll(resp.Body)
				resp.Body = io.NopCloser(bytes.NewReader(bytes.ReplaceAll(data, []byte(`"requires_python": ""`), []byte(`"requires_python": ">=3.9.2"`))))
				return resp, err
			}), nil)
		}, []string{"- Python floor, ", "## Support ends within twelve months or is unknown"}},
		{"Python pins", pinSetRun, []string{"## Python pins that have to move with a recommended release", model.NeedsIntro, "needs `b` `>=2`, pinned `1`"}},
		{"pnpm workspace", func(t *testing.T) string { return workspaceRun(t) }, []string{"## Workspace members of `.` (pnpm)"}},
		{"pnpm, two members", func(t *testing.T) string { return workspaceRun(t, "--member", "apps/a", "--member", "libs/common") },
			[]string{"## Selected copies of "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.run(t)
			needSteps(t, out)
			got, want := planTexts(t, out)[digestName], planTexts(t, withoutItsPage(t, out))[digestName]
			for _, part := range tc.parts {
				if !strings.Contains(got, part) {
					t.Errorf("digest.md lacks %q:\n%s", part, got)
				}
			}
			old := markdownSections(want)
			for heading, section := range markdownSections(got) {
				if heading == "Verdict" || heading == "Left open" {
					continue // Their text on a project without counted copies names the page.
				}
				if heading == checkHeading {
					continue // It stands beside a page only.
				}
				if section != old[heading] {
					t.Errorf("%s\n%s\nwithout the page\n%s", heading, section, old[heading])
				}
				delete(old, heading)
			}
			for heading := range old {
				if heading != "Verdict" && heading != "Left open" && !slices.ContainsFunc(planParts, func(part string) bool { return strings.HasPrefix("## "+heading, part) }) {
					t.Errorf("digest.md lost %q", heading)
				}
			}
		})
	}
}

// The manifest has the hash of the digest that is in the folder, whichever command wrote it.
func TestDigestHashIsOfTheWrittenFile(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	hashed := func(t *testing.T, out string) {
		t.Helper()
		if m := runManifest(t, out); m.Digest == nil || m.Digest.SHA256 != digest(get(t, filepath.Join(out, digestName))) {
			t.Errorf("run.json names another digest: %+v", m.Digest)
		}
		if mode, err := schema.ValidateBundle(out, recommendationEvaluator); err != nil || mode != schema.Current {
			t.Errorf("the bundle does not validate: %s %v", mode, err)
		}
	}
	sound := func(t *testing.T, out string) {
		t.Helper()
		holdsNoPlan(t, out, planForAll)
		hashed(t, out)
	}
	sound(t, source)
	for _, c := range planCommands(target, source) {
		t.Run(c.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			c.folder(t, source, out)
			expect(t, 0, env, append(slices.Clone(c.args), "--out", out)...)
			if c.name == "enrich" {
				// It asks for no recommendations, so the project has no steps and keeps its table.
				if text := planTexts(t, out)[digestName]; strings.Contains(text, planPageName) || !strings.Contains(text, "## Actions in order") {
					t.Error("digest.md has no plan, and the page has none either")
				}
				hashed(t, out)
				return
			}
			sound(t, out)
		})
	}
	t.Run("two replays are equal", func(t *testing.T) {
		var files []map[string]string
		for range 2 {
			out := filepath.Join(t.TempDir(), "out")
			expect(t, 0, env, "ingest", "--raw", source, "--out", out)
			files = append(files, treeDigests(t, out))
		}
		for _, name := range []string{digestName, "summary.md", "raw/run.json"} {
			if files[0][name] == "" || files[0][name] != files[1][name] {
				t.Errorf("two replays write another %s", name)
			}
		}
	})
	t.Run("report takes the tables away", func(t *testing.T) {
		out := withoutItsPage(t, source)
		if !strings.Contains(planTexts(t, out)[digestName], "## Actions in order") {
			t.Fatal("the folder without its page has no table")
		}
		if err := os.Remove(filepath.Join(out, planWorkName)); err != nil {
			t.Fatal(err)
		}
		expect(t, 0, env, "report", "--out", out)
		sound(t, out)
	})
}
