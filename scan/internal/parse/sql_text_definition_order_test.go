package parse

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestAttachSQLTextSourceServesDefinitionsLast: a file that holds only definitions the text
// was read through comes after every other file, whatever its name. A file that also holds
// other evidence keeps its place by name. Synthetic.
func TestAttachSQLTextSourceServesDefinitionsLast(t *testing.T) {
	loaded := ""
	for i := range 300 {
		loaded += fmt.Sprintf("print('the line %d runs when the file is loaded')\n", i)
	}
	const query, gate, words = "run(value + WORDS)", "return checked(value)", "WORDS = 'one' if ready else 'two'"
	sources := map[string]string{
		"query.py": "def read(value):\n    " + query + "\n",
		"words.py": words + "\n" + loaded,
		"zone.py":  "def gate(value):\n    " + gate + "\n\nother = 1\n" + loaded,
	}
	files := map[string]SourceFile{}
	for name, src := range sources {
		files[name] = relevantFile(t, src)
	}
	at := func(kind, file, text string) analysis.Evidence {
		from := strings.Index(sources[file], text)
		line := 1 + strings.Count(sources[file][:from], "\n")
		return analysis.Evidence{Kind: kind, Text: text, Span: analysis.Span{File: file, StartLine: line, EndLine: line, StartByte: from, EndByte: from + len(text)}}
	}
	hook, definition := at("middleware_handler", "zone.py", gate), at("handler", "words.py", words)
	for _, c := range []struct {
		name    string
		context []analysis.Evidence
		first   string
	}{
		{"only a definition", []analysis.Evidence{hook}, "zone.py"},
		{"a definition and other evidence", []analysis.Evidence{hook, at("middleware_handler", "words.py", words)}, "words.py"},
	} {
		t.Run(c.name, func(t *testing.T) {
			use := analysis.CandidateUse{Sink: at("sink", "query.py", query), Context: slices.Clone(c.context)}
			AttachSQLTextSource(&use, []analysis.Span{definition.Span}, EntryRoute{}, func(name string) (SourceFile, bool) { f, ok := files[name]; return f, ok })
			var order []string
			for _, e := range use.Context[len(c.context):] {
				if e.Text != "" && !slices.Contains(order, e.Span.File) {
					order = append(order, e.Span.File)
				}
			}
			if len(order) != 3 || order[0] != "query.py" || order[1] != c.first {
				t.Errorf("served in the order %v", order)
			}
		})
	}
}
