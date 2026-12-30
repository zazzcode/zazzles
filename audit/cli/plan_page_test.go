package cli

import (
	"bytes"
	"encoding/xml"
	"errors"
	"html"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// pageOf draws the page of a record as anybody can who has nothing but the file.
func pageOf(t *testing.T, record []byte) []byte {
	t.Helper()
	r, err := remediationplan.Decode(record)
	if err != nil {
		t.Fatal(err)
	}
	var page bytes.Buffer
	if err := planpage.Write(&page, r); err != nil {
		t.Fatal(err)
	}
	return page.Bytes()
}

// setDrawPage replaces the function that draws the page, for one test.
func setDrawPage(t *testing.T, draw func(io.Writer, remediationplan.Record) error) {
	t.Helper()
	serial(t)
	saved := drawPlanPage
	t.Cleanup(func() { drawPlanPage = saved })
	drawPlanPage = draw
}

func pageLinesOf(stderr string) []string {
	var lines []string
	for line := range strings.Lines(stderr) {
		if strings.HasPrefix(line, "plan page: ") {
			lines = append(lines, strings.TrimSuffix(line, "\n"))
		}
	}
	return lines
}

// inStage gives a file of the folder that a command is staging for out.
func inStage(t *testing.T, out, name string) string {
	t.Helper()
	canonical, err := canonicalOutput(out)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(canonical, ".audit-publish", "next", name)
}

// planCommand is one command that writes a bundle.
type planCommand struct {
	name string
	args []string
	old  bool // it writes over an older folder
}

// planCommands are the commands that write a record, each in every form that has a way of its own.
// source is a saved bundle of the target.
func planCommands(target, source string) []planCommand {
	detail := []string{"--sources", "osv", "--remediation-facts", "--min-release-age=0"}
	with := func(args ...string) []string { return append(args, detail...) }
	all, prod := filepath.Join(target, "all.json"), filepath.Join(target, "prod.json")
	return []planCommand{
		{"run", with("run", "--target", target), false},
		{"run --replace", with("run", "--target", target, "--replace"), true},
		{"ingest with tool files", with("ingest", "--target", target, "--npm-all", all, "--npm-prod", prod), false},
		{"ingest with tool files --replace", with("ingest", "--target", target, "--npm-all", all, "--npm-prod", prod, "--replace"), true},
		{"ingest --raw", []string{"ingest", "--raw", source}, false},
		{"ingest --raw --replace", []string{"ingest", "--raw", source, "--replace"}, true},
		{"ingest --raw --reevaluate", []string{"ingest", "--raw", source, "--replace", "--reevaluate"}, true},
		{"enrich", []string{"enrich", "--sources", "osv"}, true},
		{"enrich --remediation-facts", with("enrich"), true},
		{"report", []string{"report"}, true},
	}
}

// folder makes the output folder of a command, with an older bundle when the command needs one.
func (c planCommand) folder(t *testing.T, source, out string) {
	t.Helper()
	if err := os.RemoveAll(out); err != nil {
		t.Fatal(err)
	}
	if c.old {
		copyTree(t, source, out)
		put(t, filepath.Join(out, planPageName), []byte("an older page\n"))
	}
}

// The page of a run is what the package makes of the record's file, alone in a folder. It needs no
// other file, and a text that is changed in the file is changed on the page.
func TestPlanPageFromRecordAlone(t *testing.T) {
	parallel(t)
	for name, run := range map[string]func(t *testing.T) string{
		"npm": func(t *testing.T) string {
			dir := t.TempDir()
			target, env := recommendationFixture(t, dir)
			out := filepath.Join(dir, "out")
			recommendationRun(t, env, target, out)
			return out
		},
		"three projects": func(t *testing.T) string {
			dir := t.TempDir()
			args, env := mixedRepository(t, dir, "c-php")
			out := filepath.Join(dir, "out")
			expect(t, 0, env, append(args, "--out", out)...)
			return out
		},
		"no plan": func(t *testing.T) string {
			fakeTools(t, "npm")
			dir := t.TempDir()
			out := filepath.Join(dir, "out")
			expect(t, 0, testEnv(), "run", "--target", cloneFixture(t, dir, "npm/mixed"), "--out", out)
			return out
		},
	} {
		t.Run(name, func(t *testing.T) {
			out := run(t)
			record, page := get(t, filepath.Join(out, planName)), get(t, filepath.Join(out, planPageName))
			if !bytes.Equal(page, pageOf(t, record)) {
				t.Error("the page of the run is not the page of its record")
			}
			draw := func(dir string) []byte {
				t.Helper()
				if notice, err := writePlanPage(dir); notice != "" || err != nil {
					t.Fatalf("notice %q, error %v", notice, err)
				}
				return get(t, filepath.Join(dir, planPageName))
			}
			alone := t.TempDir()
			put(t, filepath.Join(alone, planName), record)
			if !bytes.Equal(draw(alone), page) {
				t.Error("the record alone gives another page")
			}
			for _, name := range []string{"findings.json", companionName, digestName, "raw", planPageName} {
				if err := os.RemoveAll(filepath.Join(out, name)); err != nil {
					t.Fatal(err)
				}
			}
			if !bytes.Equal(draw(out), page) {
				t.Error("without the other files the page is another one")
			}

			r, err := remediationplan.Decode(record)
			if err != nil {
				t.Fatal(err)
			}
			const word = "a-name-that-only-the-file-has"
			r.Identity.Target = word
			changed, err := remediationplan.Encode(r)
			if err != nil {
				t.Fatal(err)
			}
			other := t.TempDir()
			put(t, filepath.Join(other, planName), changed)
			if got := draw(other); bytes.Contains(page, []byte(word)) || !bytes.Contains(got, []byte("<h1>"+word+"</h1>")) {
				t.Error("the page does not follow the file")
			}
		})
	}
}

// Every command writes the page where it writes the record, and leaves no older one. The manifest does
// not name it, and the console does not speak of it.
func TestCommandsWriteThePlanPage(t *testing.T) {
	parallel(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	for _, c := range planCommands(target, source) {
		t.Run(c.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			c.folder(t, source, out)
			got := expect(t, 0, env, append(slices.Clone(c.args), "--out", out)...)
			if page := get(t, filepath.Join(out, planPageName)); !bytes.Equal(page, pageOf(t, get(t, filepath.Join(out, planName)))) {
				t.Errorf("the page is not that of the record: %.80s", page)
			}
			if strings.Contains(got.stdout+got.stderr, "remediation-plan") || strings.Contains(got.stderr, "plan") {
				t.Errorf("the console speaks of the plan: %q, %q", got.stdout, got.stderr)
			}
			if bytes.Contains(get(t, filepath.Join(out, "raw", "run.json")), []byte(planPageName)) {
				t.Error("run.json names the page")
			}
		})
	}

	remove := func(t *testing.T, out string, names ...string) {
		t.Helper()
		for _, name := range names {
			if err := os.RemoveAll(filepath.Join(out, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	// This command writes no record, so an older page goes with the older record.
	t.Run("enrich without raw", func(t *testing.T) {
		out := copyBundle(t, source)
		remove(t, out, "raw")
		expect(t, 0, env, "enrich", "--out", out, "--sources", "osv")
		if fileExists(filepath.Join(out, planName)) || fileExists(filepath.Join(out, planPageName)) {
			t.Error("an older record or page is still there")
		}
	})
	// Report leaves the record of files that it cannot bind, and the page with it, whatever is there.
	for name, damage := range map[string]func(t *testing.T, out string){
		"no raw/": func(t *testing.T, out string) { remove(t, out, "raw") },
		"other findings": func(t *testing.T, out string) {
			file := filepath.Join(out, "findings.json")
			put(t, file, append(get(t, file), '\n'))
		},
	} {
		for _, kept := range [][]string{{planName, planPageName}, {planName}, {planPageName}, {}} {
			t.Run("report, "+name+", with "+strings.Join(kept, " and "), func(t *testing.T) {
				out := copyBundle(t, source)
				damage(t, out)
				put(t, filepath.Join(out, planPageName), []byte("an older page\n"))
				for _, name := range []string{planName, planPageName} {
					if !slices.Contains(kept, name) {
						remove(t, out, name)
					}
				}
				before := treeDigests(t, out)
				got := expect(t, 0, env, "report", "--out", out)
				after := treeDigests(t, out)
				for _, name := range []string{planName, planPageName} {
					if after[name] != before[name] {
						t.Errorf("%s was %q and is %q", name, before[name], after[name])
					}
				}
				if len(pageLinesOf(got.stderr)) != 0 {
					t.Errorf("stderr %q", got.stderr)
				}
			})
		}
	}
}

// Without a record there is no page: the older one is gone, and only the record's line is said.
func TestNoPageWithoutItsRecord(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	setBuildPlan(t, func(remediationplan.Input) (remediationplan.Record, error) {
		return remediationplan.Record{}, errors.New("no record")
	})
	for _, c := range planCommands(target, source) {
		t.Run(c.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			c.folder(t, source, out)
			got := expect(t, 3, env, append(slices.Clone(c.args), "--out", out)...)
			if fileExists(filepath.Join(out, planPageName)) || len(pageLinesOf(got.stderr)) != 0 || !slices.Equal(planLinesOf(got.stderr), []string{"plan: not written: no record"}) {
				t.Errorf("a page is there: %v, stderr %q", fileExists(filepath.Join(out, planPageName)), got.stderr)
			}
		})
	}
}

// A page that cannot be drawn costs the page alone: the older one is gone, every other file is that of
// the command without the failure, one line says why, and the command ends with 3, also when a
// threshold is met.
func TestPageNotWrittenIsSaid(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	sound := drawPlanPage
	setDrawPage(t, sound)
	// What was drawn before the error is not written either.
	fails := func(w io.Writer, _ remediationplan.Record) error {
		_, _ = io.WriteString(w, "<!doctype html>")
		return errors.New("a word\nhas no sentence")
	}
	type failure struct {
		draw func(io.Writer, remediationplan.Record) error
		text string
	}
	failures := map[string]failure{
		"no sentence": {fails, "plan page: not written: a wordhas no sentence"},
		"a record that does not hold": {func(w io.Writer, r remediationplan.Record) error {
			r.Projects = slices.Clone(r.Projects)
			r.Projects[0].Shape = "spiral"
			return sound(w, r)
		}, "plan page: not written: the record does not hold: "},
	}
	commands := planCommands(target, source)
	for _, c := range commands[:2] {
		commands = append(commands, planCommand{c.name + " with its threshold met", append(slices.Clone(c.args), "--fail-on", "high"), c.old})
	}
	for _, c := range commands {
		for name, f := range failures {
			t.Run(c.name+", "+name, func(t *testing.T) {
				// Both commands write into one path, one after the other, so that nothing else can differ.
				out := filepath.Join(t.TempDir(), "out")
				args := append(slices.Clone(c.args), "--out", out)
				c.folder(t, source, out)
				drawPlanPage = sound
				exit := exitOK
				if slices.Contains(args, "--fail-on") {
					exit = 1
				}
				whole := expect(t, exit, env, args...)
				want := treeDigests(t, out)
				if want[planPageName] == "" || want[planName] == "" {
					t.Fatal("the command without the failure wrote no page or no record")
				}
				c.folder(t, source, out)
				drawPlanPage = f.draw
				got := expect(t, exitNotClean, env, args...)
				lines := pageLinesOf(got.stderr)
				if len(lines) != 1 || !strings.HasPrefix(lines[0], f.text) {
					t.Fatalf("stderr %q", got.stderr)
				}
				if got.stdout != whole.stdout || got.stderr != whole.stderr+lines[0]+"\n" {
					t.Errorf("stdout %q, stderr %q; without the failure %q, %q", got.stdout, got.stderr, whole.stdout, whole.stderr)
				}
				delete(want, planPageName)
				files := treeDigests(t, out)
				if files["report.html"] == want["report.html"] {
					t.Error("the report links a page that is not there")
				}
				delete(want, "report.html") // Without the page the report keeps its own recommendations.
				delete(files, "report.html")
				if !maps.Equal(files, want) {
					t.Errorf("files\n%v\nwant\n%v", files, want)
				}
			})
		}
	}

	// A record that cannot be read back is said in the same way.
	drawPlanPage = sound
	stage := t.TempDir()
	put(t, filepath.Join(stage, planName), []byte("{"))
	notice, err := writePlanPage(stage)
	if want := "plan page: not written: remediation-plan.json is not one JSON document"; notice != want || err != nil || fileExists(filepath.Join(stage, planPageName)) {
		t.Errorf("notice %q, error %v", notice, err)
	}
}

// The line about the page is the last on standard error: after the projects, the digest's notice and
// the lines about the plan.
func TestPageLineStandsLast(t *testing.T) {
	f := model.Findings{Projects: []model.Project{{Dir: "web", Ecosystem: "npm", Status: "failed", Reason: "no lockfile"}}}
	const placed, page = "plan: project web: not placed: input", "plan page: not written: no sentence"
	summary := digestSummary{verdict: "a verdict", notice: "digest: not written (digest_unbalanced)", plan: []string{placed}}
	summary.withoutPage("")
	if summary.planMissing || len(summary.plan) != 1 {
		t.Errorf("a page that was written is said to be missing: %+v", summary)
	}
	summary.withoutPage(page)
	var stdout, stderr bytes.Buffer
	code := finishWith(f, "out", summary, &stdout, &stderr)
	want := "web (npm): no lockfile\naudit: completed with incomplete project coverage\n" + summary.notice + "\n" + placed + "\n" + page + "\n"
	if code != exitNotClean || stderr.String() != want || stdout.String() != filepath.Join("out", "report.html")+"\na verdict\n" {
		t.Errorf("exit %d, stdout %q, stderr %q; want stderr %q", code, stdout.String(), stderr.String(), want)
	}

	// The same from a command, whose project has steps without a place.
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	sound := buildPlan
	setBuildPlan(t, func(in remediationplan.Input) (remediationplan.Record, error) {
		in.Projects[0].Plan.Steps[0].Needs = []string{"nobody"}
		return sound(in)
	})
	setDrawPage(t, func(io.Writer, remediationplan.Record) error { return errors.New("no sentence") })
	got := expect(t, exitNotClean, env, "run", "--target", target, "--out", filepath.Join(dir, "out"), "--sources", "osv", "--remediation-facts", "--min-release-age=0")
	if !strings.HasSuffix(got.stderr, "plan: project .: not placed: input\n"+page+"\n") {
		t.Errorf("stderr %q", got.stderr)
	}
}

// A page that was drawn and cannot be saved ends the command, as every other staged file does: an
// older folder stays whole, a new one stays empty, and no part of a page is left.
func TestPageWriteFails(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	sound, out := drawPlanPage, ""
	setDrawPage(t, func(w io.Writer, r remediationplan.Record) error {
		// The name is taken in the staged folder, so the file system refuses the write.
		put(t, inStage(t, out, planPageName), []byte("<!doctype"))
		return sound(w, r)
	})
	for _, c := range planCommands(target, source) {
		t.Run(c.name, func(t *testing.T) {
			out = filepath.Join(t.TempDir(), "out")
			if c.folder(t, source, out); !c.old {
				if err := os.Mkdir(out, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			before := treeDigests(t, out)
			got := expect(t, exitNotClean, env, append(slices.Clone(c.args), "--out", out)...)
			if got.stdout != "" || !strings.Contains(got.stderr, "audit: operation failed: ") || !strings.Contains(got.stderr, planPageName) || len(pageLinesOf(got.stderr)) != 0 {
				t.Errorf("stdout %q, stderr %q", got.stdout, got.stderr)
			}
			if after := treeDigests(t, out); !maps.Equal(after, before) {
				t.Errorf("the folder has\n%v\nand had\n%v", after, before)
			}
		})
	}
}

// checkPage holds the page of a bundle: it is that of the record, its elements close in order, and it
// names every step once.
func checkPage(t *testing.T, out string) {
	t.Helper()
	page := get(t, filepath.Join(out, planPageName))
	if !bytes.Equal(page, pageOf(t, get(t, filepath.Join(out, planName)))) {
		t.Error("the page is not that of the record")
	}
	reader := xml.NewDecoder(bytes.NewReader(page))
	reader.Strict, reader.Entity = false, xml.HTMLEntity
	var open []string
	for {
		token, err := reader.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		switch e := token.(type) {
		case xml.StartElement:
			if name := e.Name.Local; !slices.Contains(xml.HTMLAutoClose, name) {
				open = append(open, name)
			}
		case xml.EndElement:
			name := e.Name.Local
			if slices.Contains(xml.HTMLAutoClose, name) {
				continue // The reader closes an element that ends in "/>".
			}
			if len(open) == 0 || open[len(open)-1] != name {
				t.Fatalf("%s closes in %v", name, open)
			}
			open = open[:len(open)-1]
		}
	}
	if len(open) != 0 {
		t.Errorf("not closed: %v", open)
	}
	want, all := map[string]int{}, 0
	for _, p := range savedPlan(t, out).Projects {
		for _, s := range p.Steps {
			want[s.Name]++
			all++
		}
	}
	const step = `<li class="step"><strong><code>`
	text := html.UnescapeString(string(page))
	if n := strings.Count(text, step); n != all {
		t.Errorf("%d steps on the page, %d in the record", n, all)
	}
	for name, n := range want {
		if got := strings.Count(text, step+name+"</code></strong>"); got != n {
			t.Errorf("step %s stands %d times on the page, %d in the record", name, got, n)
		}
	}
}

// Report gives a saved bundle of another program its page, on the fixtures and, for who has them, on
// the full bundles.
func TestPlanPageOnSavedBundles(t *testing.T) {
	fakeTools(t)
	folders := map[string]string{}
	for _, name := range planFixtureNames {
		folders["fixture "+name] = filepath.Join(planFixtures, name)
	}
	if root := os.Getenv(planBundlesEnv); root != "" {
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.IsDir() {
				folders[e.Name()] = filepath.Join(root, e.Name())
			}
		}
		if len(folders) == len(planFixtureNames) {
			t.Fatalf("%s has no bundle", planBundlesEnv)
		}
	}
	for name, folder := range folders {
		t.Run(name, func(t *testing.T) {
			env := replayEnv(t, lifecycleTime)
			out := copyBundle(t, folder)
			if err := os.RemoveAll(filepath.Join(out, planPageName)); err != nil {
				t.Fatal(err)
			}
			if got := expect(t, 0, env, "report", "--out", out); len(planLinesOf(got.stderr))+len(pageLinesOf(got.stderr)) != 0 {
				t.Errorf("report says %q", got.stderr)
			}
			checkPage(t, out)
		})
	}
}
