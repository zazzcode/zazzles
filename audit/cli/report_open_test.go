package cli

import (
	"html"
	"maps"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

var (
	pageOpenRow   = regexp.MustCompile(`(?s)<tr><th scope="row">(.*?)</th><td>`)
	pageOpenName  = regexp.MustCompile(`<code>([^<]*)</code>(?: \((\d+)[^)]*\))?`)
	reportOpenRow = regexp.MustCompile(`(?s)<details data-record="(?:decision|review)".*?<summary><strong>(.*?)</strong>`)
)

func plainName(s string) string { return strings.Join(strings.Fields(html.UnescapeString(s)), " ") }

// sameOpen compares the packages that stay open in the two documents of a run, by name and number, and gives
// how many the report has.
func sameOpen(t *testing.T, out string) int {
	t.Helper()
	page, report := map[string]int{}, map[string]int{}
	for _, table := range strings.Split(string(get(t, filepath.Join(out, planPageName))), `<table class="wide">`)[1:] {
		table, _, _ = strings.Cut(table, "</table>")
		if !strings.Contains(table, `<th scope="col">What could be done</th>`) {
			continue
		}
		for _, row := range pageOpenRow.FindAllStringSubmatch(table, -1) {
			for _, name := range pageOpenName.FindAllStringSubmatch(row[1], -1) {
				n, err := strconv.Atoi(name[2])
				if err != nil {
					n = 1
				}
				page[plainName(name[1])] += n
			}
		}
	}
	doc := writtenReport(t, out)
	_, section, _ := strings.Cut(doc, `id="decisions"`)
	section, _, _ = strings.Cut(section, "</section>")
	n := 0
	for _, row := range reportOpenRow.FindAllStringSubmatch(section, -1) {
		report[plainName(row[1])]++
		n++
	}
	if !maps.Equal(page, report) {
		t.Errorf("the report leaves open\n%v\nand the page\n%v", report, page)
	}
	if n > 0 && !strings.Contains(doc, "Needs a decision ("+strconv.Itoa(n)+")") {
		t.Errorf("the link to the decisions does not say %d", n)
	}
	return n
}

// The two documents of one run name the same packages that stay open. A set of Python versions has no counted
// copies and no plan of the older kind, so its report knows them from the record only.
func TestReportAndPageOfARunLeaveTheSameOpen(t *testing.T) {
	parallel(t)
	fakeTools(t)
	set := func(t *testing.T, python string) string {
		p := readSetPyPI(t, "threatbyte")
		out, _ := setRun(t, p, map[string]string{".python-version": python + "\n", "requirements.txt": strings.Join(p.Requirements, "\n") + "\n"})
		return out
	}
	for name, tc := range map[string]struct {
		run  func(t *testing.T) string
		open int
	}{
		"a set that leaves one open": {func(t *testing.T) string { return set(t, "3.9") }, 1},
		"a set that repairs all":     {func(t *testing.T) string { return set(t, "3.13.3") }, 0},
		"counted copies":             {func(t *testing.T) string { return nodeFixtureRun(t, "node-ordering", nil) }, -1},
		"packages": {func(t *testing.T) string {
			return pythonFixtureRun(t, "python-eol-plan", pythonFixtureRegistry(t, "python-eol-plan", nil), nil)
		}, -1},
		"several projects": {func(t *testing.T) string {
			dir := t.TempDir()
			args, env := mixedRepository(t, dir, "c-php")
			expect(t, 0, env, append(args, "--out", filepath.Join(dir, "out"))...)
			return filepath.Join(dir, "out")
		}, -1},
	} {
		t.Run(name, func(t *testing.T) {
			out := tc.run(t)
			leavesPlan(t, out)
			if n := sameOpen(t, out); tc.open >= 0 && n != tc.open {
				t.Errorf("%d stay open, want %d", n, tc.open)
			}
		})
	}
}

// A page in the folder that was drawn from other findings is not linked, whatever the record beside it says.
func TestPageOfAnotherRunIsNotLinked(t *testing.T) {
	serial(t)
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	env = numbered(env)
	source := filepath.Join(dir, "source")
	recommendationRun(t, env, target, source)
	f := findings(t, source)
	f.AuditRun = &model.AuditRunView{DataSHA256: savedPlan(t, source).Identity.AuditRun.DataSHA256}
	if planPageBeside(f, "", source) == nil {
		t.Fatal("the page of the run itself is not linked, so the test shows nothing")
	}
	out := copyBundle(t, source)
	page := strings.ReplaceAll(string(get(t, filepath.Join(out, planPageName))), f.AuditRun.DataSHA256, strings.Repeat("0", 64))
	put(t, filepath.Join(out, planPageName), []byte(page))
	if planPageBeside(f, "", out) != nil {
		t.Error("a page of other findings is linked")
	}
}
