package planpage

import (
	"flag"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write the approved pages of the plan and of the work anew, after the owner approved them")

// approvedPages are the pages that the owner approved: of the plan, and after the work. Each file is named in full, so
// tools/testselect runs these tests when one changes.
var approvedPages = map[string]struct{ before, after string }{
	"verademo":     {"../../.zazz/specifications/initiatives/audit-remediation-planner/mockups/two-options-java-verademo.html", "../../.zazz/specifications/initiatives/audit-remediation-planner/mockups/two-options-java-verademo-after-the-work.html"},
	"juice-shop":   {"../../.zazz/specifications/initiatives/audit-remediation-planner/mockups/two-phases-juice-shop.html", "../../.zazz/specifications/initiatives/audit-remediation-planner/mockups/two-phases-juice-shop-after-the-work.html"},
	"vuln-symfony": {"../../.zazz/specifications/initiatives/audit-remediation-planner/mockups/one-phase-vuln-symfony.html", "../../.zazz/specifications/initiatives/audit-remediation-planner/mockups/one-phase-vuln-symfony-after-the-work.html"},
}

// allowed is a line that only the mockup or only the page changes after the work. "+" begins a line that the work adds, and
// "-" one that it takes away.
type allowed struct{ why, mockup, page string }

// allowedDifferences are those that the owner knows. Each has to be used, so one that is out of date fails. After an
// update only the first one is left.
var allowedDifferences = []allowed{
	{"the paragraph that says what is made up", `[+-] (Example after the work|Mockup)\. .*`, ``},
	{"when the states were read", ``, `\+ The states were read on 2026-12-29 10:59 UTC, and this page does not follow the pull requests by itself\. All counts are planned, and “today” is the day of the audit\. Run Audit again to see what is fixed\.`},
	{"a count is planned and no result: the end", ``, `(- End of (the plan|Option [AB]): \d+ of \d+ fixed|\+ End of (the plan|Option [AB]): \d+ of \d+ planned to be fixed)`},
	{"a count is planned and no result: the bar", ``, `(- \d+ fixed|\+ \d+ planned)`},
	{"the details are the plan", ``, `\+ This is the plan as Audit wrote it before the work\. The pull requests show what became of it\.`},
	{"what the plan was made from", `\+ Audit's saved data alone\. The pull requests are made up\.`, `\+ Audit's saved data alone\. Audit itself installed, built and tested nothing\.`},
	{"where the pull requests come from", ``, `\+ (The pull requests|remediation-work\.json, read on 2026-12-29 10:59 UTC\. The remediation wrote it, and Audit did not check it\.)`},
	{"the choice names no host", `\+ Your choice only changes what this page shows\. It is not saved, and it changes nothing on GitHub: you merge and close there\.`,
		`\+ Your choice only changes what this page shows\. It is not saved, and it changes no pull request: you merge and close them yourself\.`},
	{"the mark for a browser that cannot follow the choice", `- Choose one option\. Merge its pull requests, and close those of the other\.`, ``},
}

// changesOf gives the lines that the work takes away from a page and those that it adds.
func changesOf(before, after []string) []string {
	var out []string
	missing := func(from, in []string, mark string) {
		in = slices.Clone(in)
		for _, line := range from {
			if i := slices.Index(in, line); i >= 0 {
				in = slices.Delete(in, i, i+1)
			} else {
				out = append(out, mark+line)
			}
		}
	}
	missing(before, after, "- ")
	missing(after, before, "+ ")
	return out
}

// TestApprovedPagesAfterTheWork compares what the work changes on a page with what it changes on the approved one. The
// approved pages of a plan can be some lines behind, and that does not count here.
func TestApprovedPagesAfterTheWork(t *testing.T) {
	used := map[string]bool{}
	for _, name := range workedNames {
		r, w := worked(t, name)
		before, after := drawn(t, r), drawnWork(t, r, w)
		approved := approvedPages[name]
		if *update {
			approve(t, approved.before, before)
			approve(t, approved.after, after)
		}
		approvedBefore, approvedAfter := get(t, approved.before), get(t, approved.after)
		choices := []string{"none"}
		if name == "verademo" {
			choices = []string{"none", "a", "b"}
		}
		for _, chosen := range choices {
			at := name + ", choice " + chosen
			got, want := look(t, after, chosen), look(t, approvedAfter, chosen)
			mockup, page := changesOf(look(t, approvedBefore, chosen).lines, want.lines), changesOf(look(t, before, chosen).lines, got.lines)
			if len(mockup) < 5 {
				t.Errorf("%s: only %d lines of the mockup change", at, len(mockup))
			}
			for _, a := range allowedDifferences {
				mockup, page = leaving(mockup, a.mockup, used), leaving(page, a.page, used)
			}
			for _, line := range changesOf(mockup, page) {
				t.Errorf("%s: only the %s", at, strings.NewReplacer("- ", "mockup has ", "+ ", "page has ").Replace(line[:2])+line[2:])
			}
			if !slices.Equal(mockup, page) && len(changesOf(mockup, page)) == 0 {
				t.Errorf("%s: the lines stand in another order", at)
			}
			if len(got.boxes) != len(want.boxes) {
				t.Fatalf("%s: %d boxes, and the mockup has %d", at, len(got.boxes), len(want.boxes))
			}
			for i, b := range got.boxes {
				if m := want.boxes[i]; b.name != m.name || !slices.Equal(b.tags, m.tags) || !slices.Equal(b.lines, m.lines) || m.link != "#example" && m.link != b.link || !strings.HasPrefix(b.link, "https://git.example/") {
					t.Errorf("%s: the box %+v is %+v in the mockup", at, b, m)
				}
			}
		}
	}
	for _, a := range allowedDifferences {
		for _, form := range []string{a.mockup, a.page} {
			if form != "" && !used[form] {
				t.Errorf("no page differs any more in %s: take %q off the table", a.why, form)
			}
		}
	}
}

// leaving takes out the lines that have a form, and notes that it was used.
func leaving(lines []string, form string, used map[string]bool) []string {
	if form == "" {
		return lines
	}
	whole := regexp.MustCompile(`^(?:` + form + `)$`)
	return slices.DeleteFunc(lines, func(line string) bool {
		if !whole.MatchString(line) {
			return false
		}
		used[form] = true
		return true
	})
}

func get(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

var madeUpForm = regexp.MustCompile(`(?s)<p class="alarm"><strong>(?:Mockup|Example after the work)\.</strong>.*?</p>\n`)

// approve writes a page over an approved one and keeps the paragraph that says what is made up.
func approve(t *testing.T, file, doc string) {
	t.Helper()
	doc = strings.Replace(doc, "<main>\n", "<main>\n"+madeUpForm.FindString(get(t, file)), 1)
	if err := os.WriteFile(file, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
}
