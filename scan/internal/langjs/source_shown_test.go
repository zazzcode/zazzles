package langjs

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// This file has the helpers of the tests of the source of a SQL text record. The programs of
// source_*_test.go are synthetic, except two: TestRelevantSourcePrograms reads the A1a
// program of the invocation measurement, and the first case of
// TestRelevantSourceOfAMountInAFunction has the form of server.js in vulnerable-node.

const relevantApp = "const express = require('express')\nconst { read } = require('./store')\nconst unrelated = require('unrelated')\nconst app = express()\n\n" +
	"app.get('/x', (req, res) => {\n  read(req.query.n)\n  res.end()\n})\n\napp.get('/y', (req, res) => {\n  res.send('other route')\n})"

const relevantQuery = "  return db.run(\"SELECT * FROM items WHERE name = '\" + value + \"'\")\n}\n"

// relevantFiles is an application, with a store file or without.
func relevantFiles(ext, app, store string) map[string]string {
	if ext == "ts" {
		store = strings.ReplaceAll(store, "(value)  {", "(value: any)  {")
	}
	// writeSource trims the text.
	files := map[string]string{"app." + ext: strings.TrimSpace(app)}
	if store != "" {
		files["store."+ext] = strings.TrimSpace(store)
	}
	return files
}

// relevantRecord returns the one SQL text record of the files and what its
// excerpts show, by file name without the extension.
func relevantRecord(t *testing.T, files map[string]string) (analysis.CandidateUse, map[string]string) {
	t.Helper()
	uses := sqlTextAnalyze(t, files)
	if len(uses) != 1 {
		t.Fatalf("%d records, want 1", len(uses))
	}
	return uses[0], relevantShown(t, uses[0], files)
}

// padded adds functions that nothing reads and that read nothing.
func padded(src string) string {
	if src == "" {
		return ""
	}
	src = strings.TrimSpace(src)
	for i := range 9 {
		src += fmt.Sprintf("\nfunction padding_%d() {\n  return '%s'\n}", i, strings.Repeat("x", 2000))
	}
	return src
}

// noPadding takes the names of the padding out of the line of names.
func noPadding(shown string) string {
	shown = regexp.MustCompile(`, padding_\d+`).ReplaceAllString(shown, "")
	return strings.ReplaceAll(shown, parse.SQLTextNotShown+"padding_0]\n", "")
}

// inBothSizes runs a record of the files as they are, and with each of the files
// padded to more than 16,000 bytes, in JavaScript and TypeScript. Both sizes show
// the same source.
func inBothSizes(t *testing.T, app, store string, check func(t *testing.T, shown map[string]string)) {
	relevantLanguages(t, func(t *testing.T, ext string) {
		var small map[string]string
		for _, size := range []string{"small", "large"} {
			t.Run(size, func(t *testing.T) {
				files := relevantFiles(ext, app, store)
				if size == "large" {
					files = relevantFiles(ext, padded(app), padded(store))
				}
				u, shown := relevantRecord(t, files)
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
	})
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

// relevantShown returns what the model gets of the excerpts. It checks each
// excerpt against its file, and that one holds the operation.
func relevantShown(t *testing.T, u analysis.CandidateUse, files map[string]string) map[string]string {
	t.Helper()
	shown, seen, held := map[string]string{}, map[analysis.Span]bool{}, false
	for _, e := range contextOf(u, parse.SQLTextSourceExcerptKind) {
		if src := files[e.Span.File]; e.Text != src[e.Span.StartByte:e.Span.EndByte] || e.Span.StartLine != 1+strings.Count(src[:e.Span.StartByte], "\n") {
			t.Errorf("excerpt %+v is not its source", e.Span)
		}
		if seen[e.Span] {
			t.Errorf("excerpt %+v twice", e.Span)
		}
		seen[e.Span] = true
		held = held || e.Span.File == u.Sink.Span.File && e.Span.StartByte <= u.Sink.Span.StartByte && u.Sink.Span.EndByte <= e.Span.EndByte
		name, _, _ := strings.Cut(e.Span.File, ".")
		text := e.Text
		if e.ModelText != "" {
			text = e.ModelText
		}
		shown[name] += text + "\n"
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

func relevantLanguages(t *testing.T, run func(t *testing.T, ext string)) {
	for _, ext := range []string{"js", "ts"} {
		t.Run(ext, func(t *testing.T) { run(t, ext) })
	}
}
