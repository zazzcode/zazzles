package parse

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestAttachSQLTextSourceLimits: the files beside that of the operation share one
// limit. A file on the call path is served before one that is not, then the name
// decides, never the order of the context. What did not fit is stated.
func TestAttachSQLTextSourceLimits(t *testing.T) {
	const route = "def route(value):\n    # a note\n    return middle(value)\n"
	const middle = "def middle(value):\n    return read(value)\n"
	used := func(size int) string { // statements that run, so that they stay
		out := ""
		for i := 0; len(out) < size; i++ {
			out += fmt.Sprintf("\nnote(\n    'the value %d stays in the file, as this one line does not',\n    # a note\n    'more')\n", i)
		}
		return out
	}
	sources := map[string]string{
		"store.py":   "def read(value):\n    return run(value)\n",
		"z_route.py": route + used(9000),
		"b_check.py": "def check():\n    return 1\n" + used(9000),
		"a_check.py": middle + used(9000),
		"wide.py":    "TABLE = [\n" + strings.Repeat("    'a value', # a note\n", 2000) + "]\n\ndef other():\n    return 1\n",
	}
	files := map[string]SourceFile{}
	for name, src := range sources {
		f := relevantFile(t, src)
		f.Comments = SourceComments(f.Root, f.Src, true)
		files[name] = f
	}
	at := func(kind, file, text string) analysis.Evidence {
		from := strings.Index(sources[file], text)
		if from < 0 {
			t.Fatalf("missing %q in %s", text, file)
		}
		return analysis.Evidence{Kind: kind, Text: text, Span: analysis.Span{File: file, StartLine: 1 + strings.Count(sources[file][:from], "\n"), StartByte: from, EndByte: from + len(text)}}
	}
	context := []analysis.Evidence{at("middleware_handler", "b_check.py", "return 1"), at("helper_definition", "a_check.py", middle[:len(middle)-1]),
		at("handler", "z_route.py", route[:len(route)-1]), at("helper_definition", "store.py", "def read(value):\n    return run(value)")}
	run := func(context []analysis.Evidence, path ...analysis.Evidence) (map[string]string, []string) {
		use := analysis.CandidateUse{Sink: at("sink", "store.py", "run(value)"), Context: slices.Clone(context), CallPath: path}
		gaps := AttachSQLTextSource(&use, nil, EntryRoute{}, func(name string) (SourceFile, bool) { f, ok := files[name]; return f, ok })
		shown, others := map[string]string{}, 0
		for _, b := range use.Context[len(context):] {
			shown[b.Span.File] += sentText(b) + "\n"
			if b.Span.File != "store.py" && b.Text != "" {
				others += sentBytes([]analysis.Evidence{b})
			}
		}
		if others > SQLTextExcerptWholeFileLimit && shown["wide.py"] == "" { // the lines around a place come on top
			t.Errorf("%d bytes of other files", others)
		}
		var stated []string
		for _, g := range gaps {
			if g.Kind != "evidence_omitted_for_size" || !strings.HasPrefix(g.Detail, "The source of "+g.At.File+" was cut to fit") {
				t.Errorf("gap %+v", g)
			}
			stated = append(stated, g.At.File)
		}
		if strings.Contains(fmt.Sprint(shown), "a note") {
			t.Errorf("a comment is shown")
		}
		return shown, stated
	}
	path := at("helper_call", "z_route.py", "middle(value)")
	shown, stated := run(context, path)
	reversed := slices.Clone(context)
	slices.Reverse(reversed)
	if again, more := run(reversed, path); !reflect.DeepEqual(shown, again) || !slices.Equal(stated, more) {
		t.Errorf("the order of the context decides: %v %v", stated, more)
	}
	const more = "\n    'more')"
	if !strings.Contains(shown["z_route.py"], more) || strings.Contains(shown["z_route.py"], SQLTextNotShown) || !strings.Contains(shown["store.py"], "run(value)") {
		t.Errorf("the file on the call path is cut:\n%s", shown["z_route.py"])
	}
	checkSlice(t, shown["a_check.py"], []string{middle[:len(middle)-1]}, nil)
	checkSlice(t, shown["b_check.py"], []string{fmt.Sprintf("%scheck, note( ×%d]\n", SQLTextNotShown, strings.Count(sources["b_check.py"], "\nnote("))}, []string{more})
	if !slices.Equal(stated, []string{"a_check.py", "b_check.py"}) {
		t.Errorf("stated for %v", stated)
	}
	// Without the path the names decide.
	shown, stated = run(context)
	if strings.Contains(shown["a_check.py"], SQLTextNotShown) || !slices.Equal(stated, []string{"b_check.py", "z_route.py"}) {
		t.Errorf("the first file by name is cut; stated for %v", stated)
	}
	// A place that no other evidence shows keeps the lines around it. The statement
	// that they are part of is named with the others.
	place := at("helper_call", "wide.py", "'a value'")
	const line = len("    'a value', # a note\n")
	place.Span.StartByte += 1000 * line
	place.Span.EndByte, place.Span.StartLine, place.Span.EndLine = place.Span.StartByte+9, 1002, 1002
	shown, stated = run(context, place)
	if got := strings.Count(shown["wide.py"], "'a value'"); got != 121 || !strings.HasSuffix(shown["wide.py"], "\n"+SQLTextNotShown+"TABLE, other]\n") {
		t.Errorf("%d lines around the call:\n%s", got, shown["wide.py"])
	}
	if !slices.Contains(stated, "wide.py") {
		t.Errorf("stated for %v", stated)
	}
}

// TestAttachSQLTextSourceStatesOnlyWhatIsMissing: a file has the gap only when code of
// it is in no excerpt. A file with a syntax error is not cut into statements, but a short
// one is still there whole. Blank lines and comments, whose prose the model never gets,
// are no missing code. The gap says that a file was cut to fit only when size decided.
func TestAttachSQLTextSourceStatesOnlyWhatIsMissing(t *testing.T) {
	const store = "def read(value):\n    return run(value)\n"
	const broken = "def broken(:\n"
	far := strings.Repeat("\n", SQLTextExcerptWindowLines+5)
	long := "\ndef other():\n    return 1\n"
	big := strings.Repeat("\nnote(\n    'a value that takes some bytes of the limit of the file')\n", 400)
	for _, c := range []struct{ name, src, want string }{
		{"parsed", store, ""},
		{"parsed, a statement left out by relevance", store + long, ""},
		{"a syntax error, all shown", store + broken, ""},
		{"a syntax error, blank lines and a comment outside", broken + store + far + "# a note\n\n", ""},
		{"a syntax error, a statement outside", broken + store + far + long, "Only a part of store.py is in the excerpts"},
		{"cut to fit", store + big, "The source of store.py was cut to fit"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := relevantFile(t, c.src)
			f.Comments = SourceComments(f.Root, f.Src, true)
			from := strings.Index(c.src, "run(value)")
			line := 1 + strings.Count(c.src[:from], "\n")
			use := analysis.CandidateUse{Sink: analysis.Evidence{Text: "run(value)", Span: analysis.Span{File: "store.py", StartLine: line, EndLine: line, StartByte: from, EndByte: from + len("run(value)")}}}
			gaps := AttachSQLTextSource(&use, nil, EntryRoute{}, func(string) (SourceFile, bool) { return f, true })
			if c.want == "" && len(gaps) > 0 || c.want != "" && (len(gaps) != 1 || !strings.HasPrefix(gaps[0].Detail, c.want) || gaps[0].Kind != "evidence_omitted_for_size") {
				t.Errorf("gaps %+v, want %q", gaps, c.want)
			}
		})
	}
}
