package analysis

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// mentionsIn runs the search for one function over files and returns the places of its
// mentions. recorded are the lines that a reader gave before the search.
func mentionsIn(t *testing.T, files map[string]string, name, file string, recorded ...Evidence) []string {
	t.Helper()
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	e := []EntryPoint{NewFunctionEntry("e:1", "app", name, Evidence{Text: "x", Span: Span{File: file, StartLine: 1, EndLine: 1}}, nil, nil)}
	e[0].Function.Mentions = recorded
	AddFunctionMentions(e, paths, func(p string) ([]byte, error) {
		if text, ok := files[p]; ok {
			return []byte(text), nil
		}
		return nil, errors.New("missing")
	})
	var out []string
	for _, m := range e[0].Function.Mentions {
		out = append(out, fmt.Sprintf("%s:%d", m.Span.File, m.Span.StartLine))
	}
	return out
}

// A test calls a function with values of its own, so a line of a test file is never a mention,
// whoever found it and whatever the language of the file.
func TestLinesOfTestFilesAreNoMentions(t *testing.T) {
	line := "queue.push('pack_box', size)\n"
	recorded := func(file string) Evidence {
		return Evidence{Kind: FunctionMentionKind, Text: "x", Span: Span{File: file, StartLine: 3, EndLine: 3}}
	}
	many := func(file string, n int) (out []Evidence) {
		for i := range n {
			e := recorded(file)
			e.Span.StartLine, e.Span.EndLine = i+1, i+1
			out = append(out, e)
		}
		return out
	}
	for name, tt := range map[string]struct {
		files    map[string]string
		at       string
		recorded []Evidence
		want     []string
	}{
		"a test beside the code": {map[string]string{"box/tests.py": line, "jobs/run.py": line}, "box/pack.py", nil, []string{"jobs/run.py:1"}},
		"a file of no language":  {map[string]string{"tests/Dockerfile": "RUN pack_box\n", "Dockerfile": "RUN pack_box\n"}, "box/pack.py", nil, []string{"Dockerfile:1"}},
		"only tests":             {map[string]string{"e2e/steps.py": line}, "box/pack.py", nil, nil},
		"test lines take no place": {map[string]string{"a/test_pack.py": strings.Repeat(line, 20), "jobs/run.py": line}, "box/pack.py", nil,
			[]string{"jobs/run.py:1"}},
		"a function in a test file": {map[string]string{"e2e/other.py": line, "jobs/run.py": line}, "e2e/pack.py", nil, []string{"jobs/run.py:1"}},
		"recorded by a reader": {map[string]string{"jobs/run.py": line}, "box/pack.py", []Evidence{recorded("e2e/steps.py"), recorded("jobs/start.py")},
			[]string{"jobs/start.py:3", "jobs/run.py:1"}},
		"recorded test lines take no place": {map[string]string{"jobs/run.py": line}, "box/pack.py", append(many("e2e/steps.py", 8), recorded("jobs/start.py")),
			[]string{"jobs/start.py:3", "jobs/run.py:1"}},
	} {
		t.Run(name, func(t *testing.T) {
			tt.files[tt.at] = "\n"
			if got := mentionsIn(t, tt.files, "pack_box", tt.at, tt.recorded...); !slices.Equal(got, tt.want) {
				t.Errorf("mentions %q, want %q", got, tt.want)
			}
		})
	}
}

// Files whose names only look like tests are searched as before.
func TestLinesOfApplicationFilesStayMentions(t *testing.T) {
	files, want := map[string]string{"box/pack.py": "\n"}, []string{}
	for _, file := range []string{"Dockerfile", "contest.py", "fixtures/load.py", "jobs/latest.py", "testing/run.py"} {
		files[file] = "queue.push('pack_box', size)\n"
		want = append(want, file+":1")
	}
	if got := mentionsIn(t, files, "pack_box", "box/pack.py"); !slices.Equal(got, want) {
		t.Errorf("mentions %q, want %q", got, want)
	}
}

// A test file still counts when the names are chosen: tests/crate.js keeps the name crate
// from standing for lib/crate.js, so eight lines that load the file do not replace the
// eight that call the function.
func TestTestFilesStillRankTheNames(t *testing.T) {
	files := map[string]string{"lib/crate.js": "\n", "tests/crate.js": "require('../lib/crate')\n"}
	var want []string
	for i := range 8 {
		file := fmt.Sprintf("jobs/j%d.js", i)
		files[file] = "const c = require('../lib/crate')\nc.packBox(job.size)\n"
		want = append(want, file+":2")
	}
	if got := mentionsIn(t, files, "packBox", "lib/crate.js"); !slices.Equal(got, want) {
		t.Errorf("mentions %q, want %q", got, want)
	}
}
