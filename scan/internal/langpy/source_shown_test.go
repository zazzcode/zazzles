package langpy

import (
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file has the helpers of the tests of the source of a SQL text record. The programs of
// source_*_test.go are synthetic, except that TestPythonRelevantSourcePrograms reads the A1a
// program of the invocation measurement.

const relevantApp = "from flask import Flask, request\nfrom store import read\nimport unrelated\napp = Flask(__name__)\n\n@app.get('/x')\ndef entry():\n    read(request.args.get('n'))\n    return 'ok'\n\n@app.get('/y')\ndef other_route():\n    return 'other'\n"

// padded adds functions that nothing reads and that read nothing.
func padded(src string) string {
	for i := range 9 {
		src += fmt.Sprintf("\ndef padding_%d():\n    return '%s'\n", i, strings.Repeat("x", 2000))
	}
	return src
}

// noPadding takes the names of the padding out of the line of names.
func noPadding(shown string) string {
	shown = regexp.MustCompile(`, padding_\d+`).ReplaceAllString(shown, "")
	return strings.ReplaceAll(shown, parse.SQLTextNotShown+"padding_0]\n", "")
}

// inBothSizes runs a record of the files as they are, and with each of the files
// padded to more than 16,000 bytes. Both show the same source.
func inBothSizes(t *testing.T, files map[string]string, check func(t *testing.T, shown map[string]string)) {
	t.Helper()
	var small map[string]string
	for _, size := range []string{"small", "large"} {
		t.Run(size, func(t *testing.T) {
			more := maps.Clone(files)
			if size == "large" {
				for file, src := range files {
					more[file] = padded(src)
				}
			}
			u, shown := relevantRecord(t, more)
			check(t, shown)
			if got := notWhole(u); len(got) > 0 {
				t.Errorf("cut for size: %v", got)
			}
			for file, text := range shown {
				shown[file] = noPadding(text)
			}
			if size == "small" {
				small = shown
			} else if !reflect.DeepEqual(small, shown) {
				t.Errorf("the size of the files decides:\n%v\n%v", small, shown)
			}
		})
	}
}

// notWhole lists the files whose source the record says was cut to fit.
func notWhole(u analysis.CandidateUse) (files []string) {
	for _, g := range u.Completeness.Coverage {
		if g.Kind == "evidence_omitted_for_size" {
			files = append(files, g.At.File)
		}
	}
	return files
}

// relevantRecord returns the one SQL text record of the files and what the model
// gets of its excerpts, by file. Each excerpt is checked against its file, and one holds
// the operation.
func relevantRecord(t *testing.T, files map[string]string) (analysis.CandidateUse, map[string]string) {
	t.Helper()
	u := sqlTextOfRoute(t, files)
	return u, relevantShown(t, u, files)
}

// sqlTextOfRoute returns the one SQL text record of the files. Where a route reaches a
// method of a class there are exactly two for the one operation: that of the route, and
// that of the method read on its own, without a call path, which is left out.
func sqlTextOfRoute(t *testing.T, files map[string]string) analysis.CandidateUse {
	t.Helper()
	var all []analysis.CandidateUse
	for _, uses := range sqlTextAnalyze(t, pythonFixture(t, files)) {
		all = append(all, uses...)
	}
	own := func(u analysis.CandidateUse) bool {
		return len(u.CallPath) == 0 && slices.ContainsFunc(u.Gaps, func(g analysis.Gap) bool { return g.Kind == "function_origin_unread" })
	}
	if len(all) == 2 && all[0].Sink.Span == all[1].Sink.Span && own(all[0]) != own(all[1]) {
		all = slices.DeleteFunc(all, own)
	}
	if len(all) != 1 {
		t.Fatalf("%d records, want 1", len(all))
	}
	return all[0]
}

func relevantShown(t *testing.T, u analysis.CandidateUse, files map[string]string) map[string]string {
	t.Helper()
	shown, seen, held := map[string]string{}, map[analysis.Span]bool{}, false
	for _, e := range u.Context {
		if e.Kind != parse.SQLTextSourceExcerptKind {
			continue
		}
		if src := files[e.Span.File]; e.Text != src[e.Span.StartByte:e.Span.EndByte] || e.Span.StartLine != 1+strings.Count(src[:e.Span.StartByte], "\n") {
			t.Errorf("excerpt %+v is not its source", e.Span)
		}
		if seen[e.Span] {
			t.Errorf("excerpt %+v twice", e.Span)
		}
		seen[e.Span] = true
		held = held || e.Span.File == u.Sink.Span.File && e.Span.StartByte <= u.Sink.Span.StartByte && u.Sink.Span.EndByte <= e.Span.EndByte
		text := e.Text
		if e.ModelText != "" {
			text = e.ModelText
		}
		shown[e.Span.File] += text + "\n"
	}
	if !held {
		t.Errorf("no excerpt holds the operation at %+v", u.Sink.Span)
	}
	return shown
}

// checkNamed says that the line of names of a file has a name.
func checkNamed(t *testing.T, shown, name string) {
	t.Helper()
	_, names, _ := strings.Cut(shown, parse.SQLTextNotShown)
	if !slices.Contains(strings.Split(strings.TrimSuffix(names, "]\n"), ", "), name) {
		t.Errorf("%q is not named in\n%s", name, shown)
	}
}

// checkShown looks for want in all that is shown, and for not in the source only.
func checkShown(t *testing.T, shown string, want, not []string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(shown, s) {
			t.Errorf("not shown: %q in\n%s", s, shown)
		}
	}
	code, _, _ := strings.Cut(shown, parse.SQLTextNotShown)
	for _, s := range not {
		if strings.Contains(code, s) {
			t.Errorf("shown: %q in\n%s", s, shown)
		}
	}
}
