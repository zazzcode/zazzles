package report

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Tests for the independent review of 09 (section 13); each failed against the code it reviewed.

func pageOf(t *testing.T, f model.Findings, d *Digest) string {
	t.Helper()
	var page bytes.Buffer
	if err := WriteHTMLEvidence(&page, f, "", d, nil); err != nil {
		t.Fatal(err)
	}
	return page.String()
}

func summaryOf(t *testing.T, f model.Findings, d *Digest) string {
	t.Helper()
	var b bytes.Buffer
	if err := WriteSummaryEvidence(&b, f, d, nil); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// conditionText returns the run-condition definition of a term.
func conditionText(t *testing.T, doc, term string) string {
	t.Helper()
	m := regexp.MustCompile(`(?s)<dt>` + regexp.QuoteMeta(term) + `</dt><dd>(.*?)</dd>`).FindStringSubmatch(doc)
	if m == nil {
		t.Fatalf("no run condition %q", term)
	}
	return m[1]
}

// R1: every advisory-source status that is not an answer limits coverage; the statuses are the ones
// the candidate record and the findings-only fallback write.
func TestAdvisorySourcesLimitTrust(t *testing.T) {
	for _, tc := range []struct {
		status string
		limits bool
	}{
		{"fetched", false}, {"none to look up: no advisories found", false}, {"cached", false}, {"fetched, not_applicable", false}, {"fetched, unavailable (not_found)", false},
		{"unavailable (skipped)", true}, {"unavailable (failed)", true}, {"fetched, unavailable (skipped)", true},
		{"unavailable", true}, {"no captured advisory lookups", true},
	} {
		f := fixture()
		f.Projects = f.Projects[:1]
		candidates := []facts.ProjectCandidates{{Dir: "client", Ecosystem: "npm", AdvisorySources: []model.CandidateSourceSummary{
			{Name: "OSV", Status: "fetched"}, {Name: "NVD", Status: tc.status}}}}
		res := digest.Build(digest.Input{Findings: f, Candidates: candidates, Projects: make([]digest.ProjectInput, 1)})
		doc := pageOf(t, f, &Digest{Header: res.Header, Records: res.Records, Copies: res.Copies})
		if got := strings.Contains(conditionText(t, doc, "Advisory sources"), "Coverage gap"); got != tc.limits {
			t.Errorf("%q: Coverage gap %v, want %v", tc.status, got, tc.limits)
		}
	}
	// Without candidates the findings-only form states each source as not fetched.
	f := fixture()
	f.Projects = f.Projects[:1]
	f.Run = &model.RunRecord{Command: "run", Options: &model.RunOptions{AdvisoryOptions: model.AdvisoryOptions{Sources: []string{"osv"}}}}
	res := digest.Build(digest.Input{Findings: f, Projects: make([]digest.ProjectInput, 1)})
	doc := pageOf(t, f, &Digest{Header: res.Header, Records: res.Records})
	if text := conditionText(t, doc, "Advisory sources"); !strings.Contains(text, "not fetched") || !strings.Contains(text, "Coverage gap") {
		t.Errorf("a source that was not fetched is not marked: %s", text)
	}
}

// P2: a target inside a later affected range is never called fixed.
func TestTargetInsideAffectedRange(t *testing.T) {
	f := fixture()
	l := &f.Projects[0].Libraries[0]
	a := &l.Advisories[0]
	a.Enrichment = &model.Enrichment{OSV: &model.OSVDetail{ID: "X", Affected: []model.OSVAffected{{Package: l.Name, Ranges: []model.OSVRange{{Events: []model.OSVRangeEvent{
		{Introduced: "0"}, {Fixed: "1.0.1"}, {Introduced: "2.0.0"}, {Fixed: "2.0.5"}}}}}}}}
	state := func(id, version, target string) digest.CopyState {
		return digest.CopyState{Dir: ".", ID: id, Location: "node_modules/" + id, Name: l.Name, Version: version, Scope: "prod", Band: "high",
			Advisories: []string{a.ID()}, ClearedBy: "dep:package.json:library", Target: target}
	}
	d := digestFixture([]string{l.Name}, "z", []digest.CopyState{state("c-1", "1.0.0", "2.0.1"), state("c-2", "1.0.0", "2.0.6"), state("c-3", "1.0.0", "1.0.2")})
	doc := pageOf(t, f, d)
	for _, want := range []string{
		`<p class="warning"><code>library 1.0.0</code> at <code>node_modules/c-1</code>: plan installs <code>2.0.1</code>, inside the affected range <code>&gt;=2.0.0 &lt;2.0.5</code></p>`,
		"plan installs <code>2.0.6</code>, outside every affected range; at or above the fixed version <code>2.0.5</code>",
		"plan installs <code>1.0.2</code>, outside every affected range; at or above the fixed version <code>1.0.1</code>",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(doc, "<code>2.0.1</code>, at or above") {
		t.Error("an affected target is called fixed")
	}
}

// P3: summary.md never exceeds its cap; production rows go last, in the digest's order, and the
// closing line states what was omitted and where it is.
func TestSummaryProductionOverCap(t *testing.T) {
	var names []string
	for i := range 700 {
		names = append(names, fmt.Sprintf("zz-wide-dependency-with-a-long-name-%03d", i))
	}
	md := summaryOf(t, model.Findings{Target: "wide", GeneratedAt: "2026-12-08T12:00:00Z"}, digestFixture(names, "zz-left", nil))
	if len(md) > SummaryLimit {
		t.Fatalf("summary.md is %d bytes", len(md))
	}
	m := regexp.MustCompile("Omitted to fit 60,000 bytes: ([0-9]+) production rows; they are in `digest.md`").FindStringSubmatch(md)
	if m == nil {
		t.Fatalf("closing line does not state the omitted production rows:\n%s", md[len(md)-400:])
	}
	shown := len(regexp.MustCompile("(?m)^\\| [0-9]+ \\| `dep:").FindAllString(md, -1))
	if fmt.Sprint(700-shown) != m[1] || !strings.Contains(md, "`zz-wide-dependency-with-a-long-name-000`") || strings.Contains(md, "`zz-wide-dependency-with-a-long-name-699`") {
		t.Fatalf("%d rows shown, %s omitted, or not cut from the end", shown, m[1])
	}
	if strings.Contains(md, "overflow rules collapsed") {
		t.Error("the closing line claims a collapse of the digest's overflow rules that hid no row")
	}
}

// P4: a record ID with a backtick or an invisible character keeps its detail, left copies and
// anchors.
func TestFirstScreenKeepsAwkwardIDs(t *testing.T) {
	for _, name := range []string{"a`b", "a​b"} {
		id := "dep:package.json:" + name
		d := digestFixture([]string{name}, "r", []digest.CopyState{{Dir: ".", ID: "c-9", Location: "node_modules/r", Name: "r", Version: "1.0.0",
			Scope: "prod", Band: "high", Advisories: []string{"example-1"}, Reason: "no_clearing_release", Line: id + "#no_clearing_release"}})
		d.Records[0].Usage = &digest.Usage{Mentions: []string{"src/app.js:3"}}
		doc := pageOf(t, fixture(), d)
		if !strings.Contains(doc, "Used at src/app.js:3") || !strings.Contains(doc, `data-copy="c-9"`) {
			t.Errorf("%q: detail or left copy lost", name)
		}
		for _, m := range regexp.MustCompile(`href="#([^"]*)"`).FindAllStringSubmatch(doc, -1) {
			if !strings.Contains(doc, `id="`+m[1]+`"`) {
				t.Errorf("%q: link to missing anchor #%s", name, m[1])
			}
		}
	}
}

// S1: a nested tag leaves no tag text.
func TestDescriptionNestedTag(t *testing.T) {
	if got := describe("T", "The flaw allows <scr<script>ipt>alert(1)</script> attacks.", ""); strings.ContainsAny(got, "<>") {
		t.Fatalf("tag text survives: %q", got)
	}
}

// S2: a project directory holding "): " keeps its condition term whole.
func TestConditionTermFromFields(t *testing.T) {
	d := digestFixture([]string{"zz"}, "r", nil)
	d.Header.Projects[0].Dir = "odd): dir"
	doc := pageOf(t, fixture(), d)
	if !strings.Contains(doc, "<dt>Project <code>odd): dir</code> (npm)</dt>") {
		t.Fatalf("project term cut:\n%s", doc[strings.Index(doc, `data-section="run-conditions"`):][:1500])
	}
}

// S4: the threshold line says that copies of unknown band are counted, as the gate counts them.
func TestThresholdNamesUnknownBand(t *testing.T) {
	f := fixture()
	f.FailOn = "critical"
	d := digestFixture([]string{"zz"}, "r", []digest.CopyState{{Dir: ".", ID: "c-1", Scope: "prod", Band: "unknown"}})
	if md := summaryOf(t, f, d); !strings.Contains(md, "1 production, 0 development, unknown band included") {
		t.Fatalf("threshold wording:\n%s", md)
	}
}

// A long list of packages that were not checked never breaks a cap: the counts stay, and the closing
// line says where the names are.
func TestPublisherListOverCap(t *testing.T) {
	check := &model.PublisherAdvisories{State: "failed", Undecided: []model.PublisherUndecided{}}
	for i := range 100 {
		check.NotChecked = append(check.NotChecked, model.PublisherNotChecked{Ecosystem: "npm", Package: fmt.Sprintf("%03d-%s", i, strings.Repeat("n", 700)),
			Reason: []string{"failed", "no_access", "no_repository", "not_on_github", "repository_not_found"}[i%5]})
	}
	f := model.Findings{Target: "wide", GeneratedAt: "2026-12-08T12:00:00Z", PublisherAdvisories: check}
	d := digestFixture([]string{"library"}, "zz-left", nil)
	d.Header.Publisher = digest.NewPublisherText(f)
	data, over := digest.Render(d.Header, d.Records)
	if over || !strings.Contains(string(data), "not checked: 100 public packages not checked.") || !strings.Contains(string(data), "Publisher advisories by package collapsed") {
		t.Errorf("digest.md: %d bytes, over %v", len(data), over)
	}
	md := summaryOf(t, f, d)
	if len(md) > SummaryLimit || !strings.Contains(md, "not checked: 100 public packages not checked.") ||
		!strings.Contains(md, "no row or line. The packages under Publisher advisories are left out for size; they are in `report.html`.") {
		t.Errorf("summary.md: %d bytes, closing line: %s", len(md), md[strings.LastIndex(md, "Detail:"):])
	}
}

// A summary without a digest names what the check with the publishers left open, and report.html
// counts a long list of undecided advisories.
func TestPublisherWithoutDigest(t *testing.T) {
	f := model.Findings{Target: "t", GeneratedAt: "2026-12-08T12:00:00Z", PublisherAdvisories: &model.PublisherAdvisories{State: "rate_limited", Packages: 2, PackagesChecked: 1,
		NotChecked: []model.PublisherNotChecked{{Ecosystem: "npm", Package: "left-out", Reason: "rate_limited"}}}}
	for i := range 33 {
		f.PublisherAdvisories.Undecided = append(f.PublisherAdvisories.Undecided, model.PublisherUndecided{Project: ".", Ecosystem: "npm", Package: "open", Version: fmt.Sprintf("1.0.%d", i),
			ID: "GHSA-2222-2222-2222", Severity: "high", URL: "https://github.com/o/r/security/advisories/GHSA-2222-2222-2222"})
	}
	md := summaryOf(t, f, nil)
	for _, want := range []string{"The check is not complete: 1 public package not checked, 1 advisory undecided.", "- Publisher advisories: stopped by GitHub's rate limit; ",
		"Not checked. GitHub's rate limit was reached: `left-out`.", "Undecided. `open` `1.0.0`"} {
		if !strings.Contains(md, want) {
			t.Errorf("no %q in:\n%s", want, md)
		}
	}
	if doc := pageOf(t, f, nil); !strings.Contains(doc, "<summary>3 more</summary>") || !strings.Contains(doc, "<code>left-out</code>") {
		t.Error("report.html: the lists are not complete")
	}
}

// S6: the summary-only collapse takes development rows before any production row: with
// development rows that carry commands (the digest's overflow rules never hide those), the
// summary collapses them and keeps every production row. The level of overflow rules 1 and 2
// cannot change a summary on its own: the digest applies them first whenever the summary could
// need them, because the summary repeats a subset of the digest.
func TestSummaryCollapseLevels(t *testing.T) {
	var names []string
	for i := range 400 {
		names = append(names, fmt.Sprintf("zz-wide-dependency-with-a-long-name-%03d", i))
	}
	d := digestFixture(names, "zz-left", nil)
	for i := range d.Records {
		if i%4 != 0 {
			d.Records[i].Scope = "dev"
			d.Records[i].Action = &digest.Action{Class: "bump", Target: "2.0.0", Commands: []string{"npm install x@2.0.0"}}
		}
	}
	md := summaryOf(t, model.Findings{Target: "wide", GeneratedAt: "2026-12-08T12:00:00Z"}, d)
	if len(md) > SummaryLimit || !strings.Contains(md, "Omitted to fit 60,000 bytes: 300 development rows; they are in `digest.md`.") {
		t.Fatalf("%d bytes, closing line: %s", len(md), md[strings.LastIndex(md, "Detail:"):])
	}
	for i, name := range names {
		if i%4 == 0 && !strings.Contains(md, "`"+name+"`") {
			t.Fatalf("production row %s cut before development rows", name)
		}
	}
}
