package cli

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/judge"
	"github.com/zazzcode/zazzles/scan/internal/pipeline"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// TestCompareApplications writes one line for each record, entry and report
// gap of every application in a folder, and one line with the digest of each
// whole report. Two builds are compared by their files: the run on the newer
// build names the file of the older one and lists the lines that are gone and
// the lines that are new. It needs no model and no key, and is skipped unless
// the folder is named:
//
//	ZAZZLES_COMPARE_APPS=<folder with one folder for each application>
//	ZAZZLES_COMPARE_OUT=<file to write>
//	ZAZZLES_COMPARE_WITH=<file of an earlier run>   (optional)
//	ZAZZLES_COMPARE_EQUAL=1                         (optional)
//
// All three paths are absolute, because the test runs in its package folder. A
// record, entry or gap line that is gone fails the test. New lines are listed
// and counted, and so are the reports whose digest changed: an added record
// changes the digest of its report, which is expected. With
// ZAZZLES_COMPARE_EQUAL any difference fails.
func TestCompareApplications(t *testing.T) {
	folder := os.Getenv("ZAZZLES_COMPARE_APPS")
	if folder == "" {
		t.Skip("ZAZZLES_COMPARE_APPS is not set")
	}
	out := os.Getenv("ZAZZLES_COMPARE_OUT")
	if out == "" {
		t.Fatal("ZAZZLES_COMPARE_OUT is not set")
	}
	// The earlier file is read first, so that naming it as the output too cannot hide a difference.
	var before []string
	with, equal := os.Getenv("ZAZZLES_COMPARE_WITH"), os.Getenv("ZAZZLES_COMPARE_EQUAL") != ""
	if equal && with == "" {
		t.Fatal("ZAZZLES_COMPARE_EQUAL needs ZAZZLES_COMPARE_WITH")
	}
	if with != "" {
		raw, err := os.ReadFile(with)
		if err != nil {
			t.Fatal(err)
		}
		before = strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	}
	applications, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, application := range applications {
		// A linked folder as scan root gives an empty report, so the link is followed first.
		root, err := filepath.EvalSymlinks(filepath.Join(folder, application.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if info, err := os.Stat(root); err != nil || !info.IsDir() || strings.HasPrefix(application.Name(), ".") {
			continue
		}
		lines = append(lines, applicationLines(t, application.Name(), root)...)
	}
	if len(lines) == 0 {
		t.Fatalf("%s holds no application", folder)
	}
	if err := os.WriteFile(out, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d lines written", len(lines))
	if with == "" {
		return
	}
	gone, added := lineDifference(before, lines)
	// A report with another digest has a gone line and a new one. Alone, a gone
	// report line is an application that is missing.
	changed := map[string]bool{}
	for _, line := range added {
		if fields := strings.Split(line, "\t"); fields[0] == "report" {
			changed[fields[1]] = true
			continue
		}
		if equal {
			t.Errorf("new:  %s", line)
		} else {
			t.Logf("new:  %s", line)
		}
	}
	reports := 0
	for _, line := range gone {
		if fields := strings.Split(line, "\t"); fields[0] == "report" && changed[fields[1]] {
			reports++
			if equal {
				t.Errorf("report changed: %s (%s)", fields[1], fields[2])
			} else {
				t.Logf("report changed: %s (%s)", fields[1], fields[2])
			}
			continue
		}
		t.Errorf("gone: %s", line)
	}
	t.Logf("%d lines gone and %d lines new, with %d reports that have another digest", len(gone), len(added), reports)
}

// applicationLines scans one application without a model and gives its lines,
// sorted. Fields are separated by tabs; the second is the application and the
// third the language of the file that the line is about.
func applicationLines(t *testing.T, application, root string) []string {
	t.Helper()
	report, err := pipeline.AnalyzeWithOptions(root, "", nil, pipeline.Options{})
	if err != nil {
		t.Fatalf("%s: %v", application, err)
	}
	if len(report.Files) == 0 {
		t.Errorf("%s: no file was read", application)
	}
	// The root is the only place that depends on where the application is stored.
	report.Root = application
	report.SelectedScope = &analysis.EntrySelection{}
	report.RecordCheckMatches(nil)
	reportpkg.Enrich(report)
	client, err := judge.New("openai", "fixture-model", "never-persist-test-key")
	if err != nil {
		t.Fatal(err)
	}
	entries := map[string]analysis.EntryPoint{}
	for _, e := range report.Entries {
		entries[e.ID] = e
	}
	findings := map[string]analysis.Finding{}
	for _, f := range report.Findings {
		findings[f.UseID] = f
	}
	line := func(kind, file string, fields ...string) string {
		return strings.Join(append([]string{kind, application, sourceLanguage(file)}, fields...), "\t")
	}
	var lines []string
	for _, u := range report.Uses {
		request := ""
		switch trace, err := client.Preview(u); {
		case err != nil:
			request = "no request: " + oneLine(err.Error())
		case len(trace.Groups) > 0:
			// A request over the size limit is sent in parts; this digest covers all of them.
			request = trace.RequestDigest
		default:
			request = sha256Hex(trace.Request)
		}
		var sources []string
		for _, d := range u.Dependencies {
			sources = append(sources, d.Source.Kind+" "+oneLine(d.Source.Text))
		}
		finding := findings[u.ID]
		lines = append(lines, line("record", u.Sink.Span.File,
			entryName(entries[u.EntryID]), u.Kind, place(u.Sink.Span), sortedList(sources), finding.Status, u.ID, request, recordDigest(t, u, finding)))
	}
	for _, e := range report.Entries {
		var handlers, gaps, invocations []string
		var bindings []analysis.DispatchBinding
		for _, g := range e.Gaps {
			gaps = append(gaps, g.Kind+" "+place(g.At))
		}
		for _, b := range report.DispatchBindings {
			if b.EntryID != e.ID {
				continue
			}
			bindings = append(bindings, b)
			for _, g := range b.Gaps {
				gaps = append(gaps, g.Kind+" "+place(g.At))
			}
			for _, c := range report.Callables {
				if c.ID == b.CallableID {
					handlers = append(handlers, c.Name+" "+place(c.Definition.Span))
				}
			}
		}
		for _, c := range report.InvocationContexts {
			if c.EntryID == e.ID {
				invocations = append(invocations, c.ID)
			}
		}
		lines = append(lines, line("entry", e.Location.Span.File,
			entryName(e), place(e.Location.Span), sortedList(handlers), sortedList(gaps), sortedList(invocations), sha256Hex(mustJSON(t, []any{e, bindings}))))
	}
	for _, g := range report.Gaps {
		lines = append(lines, line("gap", g.At.File, g.Kind, place(g.At), oneLine(g.Detail)))
	}
	// The report line names the languages of the application in place of one language.
	var languages []string
	for _, f := range report.Files {
		if l := sourceLanguage(f.Span.File); !slices.Contains(languages, l) {
			languages = append(languages, l)
		}
	}
	sort.Strings(languages)
	lines = append(lines, strings.Join([]string{"report", application, strings.Join(languages, ","), sha256Hex(mustJSON(t, report))}, "\t"))
	sort.Strings(lines)
	return lines
}

// recordDigest is the digest of a saved record and its finding without their
// links to other records, which may change when a record is added elsewhere.
// The finding that stands for a group also counts the group in its summary,
// from " This row " on. Two more fields name records and stay in the digest:
// the requests that a PHP page sends from the server
// (Authorization.ServerSideRequests), and the XSS record of the same
// navigation (Redirect.RelatedUse, with a sentence in the summary).
func recordDigest(t *testing.T, u analysis.CandidateUse, f analysis.Finding) string {
	t.Helper()
	u.Assessment.DeduplicatedFrom = ""
	f.LinkedUseIDs, f.RelatedFindings, f.GroupedUseIDs, f.GroupedInto = nil, nil, nil, ""
	f.Summary, _, _ = strings.Cut(f.Summary, " This row ")
	return sha256Hex(mustJSON(t, struct {
		Use     analysis.CandidateUse
		Finding analysis.Finding
	}{u, f}))
}

func entryName(e analysis.EntryPoint) string {
	if e.HTTP != nil {
		return oneLine(e.Kind + " " + e.HTTP.Method + " " + e.HTTP.Path)
	}
	return oneLine(e.Kind + " " + e.Name)
}

func place(s analysis.Span) string {
	return s.File + ":" + strconv.Itoa(s.StartLine) + ":" + strconv.Itoa(s.StartByte)
}

// oneLine keeps a source text from breaking the line or its fields.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func sortedList(items []string) string {
	if len(items) == 0 {
		return "-"
	}
	sort.Strings(items)
	return strings.Join(items, " | ")
}

// sourceLanguage names the language of a file by its ending, so that the lines
// of one language can be compared apart from the others.
func sourceLanguage(file string) string {
	switch ext := strings.ToLower(filepath.Ext(file)); ext {
	case ".py":
		return "python"
	case ".js", ".jsx", ".mjs", ".cjs":
		return "javascript"
	case ".ts", ".tsx", ".mts", ".cts":
		return "typescript"
	case ".php":
		return "php"
	case "":
		return "-"
	default:
		return strings.TrimPrefix(ext, ".")
	}
}

// lineDifference counts line by line: when two equal lines become one, one is gone.
func lineDifference(before, after []string) (gone, added []string) {
	count := map[string]int{}
	for _, line := range after {
		count[line]++
	}
	for _, line := range before {
		if count[line] > 0 {
			count[line]--
		} else {
			gone = append(gone, line)
		}
	}
	for _, line := range after {
		if count[line] > 0 {
			count[line]--
			added = append(added, line)
		}
	}
	sort.Strings(gone)
	sort.Strings(added)
	return gone, added
}

// Two runs on one build give the same lines, and every kind of line is there.
func TestApplicationLinesAreEqualAcrossRuns(t *testing.T) {
	for _, fixture := range []string{"internal/langpy/testdata/command-injection", "internal/langjs/testdata/javascript/command-injection", "internal/pipeline/testdata/mixed/three-language"} {
		root := filepath.Join(scanModuleRoot, filepath.FromSlash(fixture))
		first := applicationLines(t, "application", root)
		second := applicationLines(t, "application", root)
		if !slices.Equal(first, second) {
			gone, added := lineDifference(first, second)
			t.Fatalf("%s: two runs differ: gone %q, new %q", fixture, gone, added)
		}
		kinds := map[string]int{}
		for _, line := range first {
			fields := strings.Split(line, "\t")
			if len(fields) < 4 || fields[1] != "application" {
				t.Fatalf("%s: malformed line %q", fixture, line)
			}
			kinds[fields[0]]++
		}
		if kinds["record"] == 0 || kinds["entry"] == 0 || kinds["report"] != 1 {
			t.Fatalf("%s: lines by kind %v, want records, entries and one report", fixture, kinds)
		}
	}
}

// A second route that reaches the operation of the first adds lines and changes
// the report. Every other line of the first route stays as it was.
func TestApplicationLinesKeepARecordWhenAnotherEntryReachesItsOperation(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("helper.py", "import subprocess\n\ndef run(text):\n    subprocess.run(text, shell=True)\n")
	write("first.py", "from flask import Flask, request\nimport helper\napp = Flask(__name__)\n\n@app.route('/first')\ndef first():\n    helper.run(request.args.get('text'))\n    return 'ok'\n")
	before := applicationLines(t, "application", root)
	write("second.py", "from flask import request\nimport helper\nfrom first import app\n\n@app.route('/second')\ndef second():\n    helper.run(request.args.get('text'))\n    return 'ok'\n")
	gone, added := lineDifference(before, applicationLines(t, "application", root))
	if len(gone) != 1 || !strings.HasPrefix(gone[0], "report\tapplication\tpython\t") {
		t.Errorf("gone %q, want only the report line", gone)
	}
	records := 0
	for _, line := range added {
		if strings.HasPrefix(line, "record\t") && strings.Contains(line, "/second") {
			records++
		}
	}
	if records == 0 {
		t.Errorf("new %q, want a record of the second route", added)
	}
}

func TestLineDifferenceCountsEachLine(t *testing.T) {
	gone, added := lineDifference([]string{"a", "a", "b", "d"}, []string{"c", "a", "d", "c"})
	if !slices.Equal(gone, []string{"a", "b"}) || !slices.Equal(added, []string{"c", "c"}) {
		t.Fatalf("gone %q, new %q", gone, added)
	}
	if gone, added := lineDifference([]string{"a", "b"}, []string{"b", "a"}); len(gone)+len(added) != 0 {
		t.Fatalf("equal sets differ: gone %q, new %q", gone, added)
	}
}
