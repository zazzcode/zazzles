package report

import (
	"html"
	"regexp"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
)

// TestQueryCommandsQuoteTheID: an ID holds a member directory from the repository, so every
// query command quotes it, and an ID that cannot be printed exactly gets no command.
func TestQueryCommandsQuoteTheID(t *testing.T) {
	const advisory = "GHSA-zzzz-zzzz-zzzz"
	sites := map[string]func(id string) string{
		"row": func(id string) string {
			var row tableRow
			rowDetail(&row, digest.Record{ID: id}, nil, true)
			return string(row.Fallback)
		},
		"left open line": func(id string) string {
			return string(lineFallback([]digest.Record{{Kind: digest.KindDependency, ID: id}}, "", id))
		},
		"cause line": func(id string) string {
			return string(lineFallback([]digest.Record{{Kind: digest.KindDependency, ID: id, Residual: []digest.ResidualCause{{ID: "left:zz"}}}}, "", "left:zz"))
		},
		"advisory": func(id string) string {
			out := recordFallback([]digest.Record{{Kind: digest.KindDependency, ID: id, Advisories: &digest.AdvisoryRefs{IDs: []string{advisory}}}}, advisory)
			if len(out) != 1 {
				t.Fatalf("%d lines", len(out))
			}
			return string(out[0])
		},
	}
	for name, render := range sites {
		for _, id := range []string{
			"dep:package.json:zz-a",
			"dep:packages/zz;zz-run/package.json:zz-a",
			"dep:packages/$(zz-run)/package.json:zz-a",
			"dep:packages/zz && zz-run | zz/package.json:zz-a",
			"dep:packages/\"zz\" <zz>\\/package.json:zz-a",
			"dep:packages/zé/package.json:zz-a",
		} {
			want := "<code>audit query dep &#39;" + html.EscapeString(id) + "&#39;</code> with <code>--bundle</code> and the folder written by <code>audit ingest --raw</code>."
			if got := render(id); !strings.Contains(got, want) {
				t.Errorf("%s: %s\nwant %s", name, got, want)
			}
		}
		for _, id := range []string{
			"dep:packages/zz'; zz-run; '/package.json:zz-a",
			"dep:packages/zz`zz-run`/package.json:zz-a",
			"dep:packages/zz\nzz-run/package.json:zz-a",
			"dep:packages/zz\u202ezz/package.json:zz-a",
			"dep:packages/zz\xffzz/package.json:zz-a",
		} {
			got := render(id)
			if strings.Contains(got, "audit query") || !strings.Contains(got, "no query command") || !strings.Contains(got, "<code>audit ingest --raw</code>") {
				t.Errorf("%s with %q: %s", name, id, got)
			}
		}
	}
}

// printedQuery is every query command of a page, and knownQuery every form one may have: fixed
// text, a quoted record ID or an advisory ID of plain characters.
var (
	printedQuery = regexp.MustCompile(`<code[^>]*>(audit query[^<]*)</code>`)
	knownQuery   = regexp.MustCompile(`^audit query (?:(?:evidence|runtime|deps|residual)(?: --[a-z]+ [a-z,-]+)* --bundle <this folder>|` +
		`dep '[^']+'|advisories --id [A-Za-z0-9][A-Za-z0-9:._-]*)$`)
)

// TestPageQueryCommands reads every query command of whole pages whose record and advisory IDs
// are hostile, so a new place that prints one is checked without being listed here.
func TestPageQueryCommands(t *testing.T) {
	const plain = "GHSA-xvch-5gv4-984h"
	for _, tc := range []struct {
		record, advisory string
		dep, printed     bool // whether the record's and the advisory's command are printed
	}{
		{"dep:package.json:zz-a", plain, true, true},
		{"dep:packages/zz;zz-run/package.json:zz-a", "GHSA-zz;zz-run", true, false},
		{"dep:packages/$(zz-run)/package.json:zz-a", "GHSA-$(zz-run)", true, false},
		{"dep:packages/zz'; zz-run; '/package.json:zz-a", "GHSA-zz'zz", false, false},
		{"dep:packages/zz`zz-run`/package.json:zz-a", "GHSA-zz`zz-run`", false, false},
		{"dep:packages/zz | zz-run/package.json:zz-a", "GHSA-zz,GHSA-yy", true, false},
		{"dep:packages/zz <zz>/package.json:zz-a", "GHSA-zz zz-run", true, false},
		{"dep:packages/zz\nzz-run/package.json:zz-a", "GHSA-zz\nzz-run", false, false},
		{"dep:package.json:zz-a", "--zz", true, false},
	} {
		f := minimistFindings("")
		for i := range f.Projects[0].Libraries {
			for j := range f.Projects[0].Libraries[i].Advisories {
				f.Projects[0].Libraries[i].Advisories[j].IDs = []string{tc.advisory}
			}
		}
		d := digestFixture([]string{"zz-a"}, "minimist", minimistCopies())
		d.Mismatch = true
		d.Records[0].ID, d.Records[0].Residual[0].ID = tc.record, tc.record+"#no_clearing_release"
		d.Records[0].Advisories.IDs = []string{tc.advisory}
		page := evidencePage(t, f, d, sampleEvidence(1))
		var deps, advisories int
		for _, m := range printedQuery.FindAllStringSubmatch(page, -1) {
			command := html.UnescapeString(m[1])
			switch {
			case !knownQuery.MatchString(command):
				t.Errorf("%q and %q: the page prints %q", tc.record, tc.advisory, command)
			case strings.HasPrefix(command, "audit query dep "):
				deps++
				if command != "audit query dep '"+tc.record+"'" {
					t.Errorf("record %q: the page prints %q", tc.record, command)
				}
			case strings.HasPrefix(command, "audit query advisories "):
				advisories++
				if command != "audit query advisories --id "+tc.advisory {
					t.Errorf("advisory %q: the page prints %q", tc.advisory, command)
				}
			}
		}
		if got, want := strings.Count(page, "audit query"), len(printedQuery.FindAllString(page, -1)); got != want {
			t.Errorf("%q and %q: %d query commands on the page, %d in a code element", tc.record, tc.advisory, got, want)
		}
		// The row, its Left open line and the advisory's detail.
		if want := map[bool]int{true: 3}[tc.dep]; deps != want {
			t.Errorf("record %q: %d dep commands, want %d", tc.record, deps, want)
		}
		if (advisories > 0) != tc.printed || strings.Contains(page, "No query command, because the advisory ID") == tc.printed {
			t.Errorf("advisory %q: %d commands", tc.advisory, advisories)
		}
		if strings.Contains(page, "audit query advisories --id") != tc.printed {
			t.Errorf("advisory %q: a command outside the checked form", tc.advisory)
		}
	}
	// The branches the pages above do not reach: a template holds a query command as fixed text only.
	for _, m := range printedQuery.FindAllStringSubmatch(htmlSource+resultsSource, -1) {
		if command := html.UnescapeString(m[1]); !knownQuery.MatchString(command) {
			t.Errorf("a template prints %q", command)
		}
	}
}
