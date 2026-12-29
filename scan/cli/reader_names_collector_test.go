package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The collector must see a name wherever a literal can stand. It reads one literal at a time:
// a name in parts, or a pattern that stands for a name, is not found.
func TestReaderNamesCollector(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("names.txt", "lib_embedded\nlib_embedded_and_quoted\n")
	write("reader.go", `package reader

import (
	_ "embed"
	"strings"
)

//go:embed names.txt
var embedded string

const constantName = "lib.constant"

var keyed = map[string]bool{"lib.key": true}

var listed = strings.Fields("lib_first lib.second " +
	"lib_third")

type row struct {
	Name string `+"`json:\"lib_tag\"`"+`
}

var rows = []row{{Name: "lib.field"}, {"lib.positional"}}

var pattern = `+"`^(lib_alpha|lib_beta)\\.\\w+$`"+`

type reader struct{}

func (r *reader) match(q string) bool {
	switch q {
	case "lib.case", "lib.second_case", "lib_embedded_and_quoted":
		return true
	}
	if q == "lib.compare" || strings.HasPrefix(q, "lib.prefix.") || strings.HasPrefix(q, "lib.opened(") {
		return true
	}
	return r.builtin("lib_argument") && func() bool { return q == "lib.closure" }()
}

func (r *reader) builtin(string) bool { return false }

func message() string { return "the call lib.in_message is not modeled" }
`)
	write("reader_test.go", "package reader\n\nvar inTest = \"lib.in_test\"\n")
	words, err := quotedWords(dir, "reader")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range words {
		if strings.HasPrefix(w.Word, "lib") {
			whole := ""
			if w.Whole {
				whole = " whole"
			}
			got = append(got, w.File+" "+w.Declaration+" "+w.Word+whole)
		}
	}
	slices.Sort(got)
	want := []string{
		"reader.go constantName lib.constant whole",
		"reader.go keyed lib.key whole",
		"reader.go listed lib.second whole",
		"reader.go listed lib_first whole",
		"reader.go listed lib_third whole",
		"reader.go message lib.in_message whole",
		"reader.go pattern lib_alpha",
		"reader.go pattern lib_beta",
		"reader.go reader.match lib.case whole",
		"reader.go reader.match lib.closure whole",
		"reader.go reader.match lib.compare whole",
		"reader.go reader.match lib.opened",
		"reader.go reader.match lib.opened( whole",
		"reader.go reader.match lib.prefix",
		"reader.go reader.match lib.prefix. whole",
		"reader.go reader.match lib.second_case whole",
		"reader.go reader.match lib_argument whole",
		"reader.go reader.match lib_embedded_and_quoted whole",
		"reader.go rows lib.field whole",
		"reader.go rows lib.positional whole",
	}
	if !slices.Equal(got, want) {
		t.Errorf("words\n got: %s\nwant: %s", strings.Join(got, "\n      "), strings.Join(want, "\n      "))
	}

	// The count leaves out a word of a grammar and keeps a word once for a package.
	lines := readerWordLines(append(words, quotedWord{Package: "reader", File: "x.go", Declaration: "f", Word: "identifier", Whole: true}, quotedWord{Package: "reader", File: "y.go", Declaration: "g", Word: "lib.case", Whole: true}), map[string]bool{"identifier": true})
	if slices.Contains(lines, "reader\tidentifier") || !slices.Contains(lines, "reader\tlib.case") || slices.Contains(lines, "reader\tlib.prefix.") || len(lines) != len(slices.Compact(slices.Clone(lines))) {
		t.Errorf("lines %q", lines)
	}

	// The name of a row is found as a whole literal and as a word of a list, also when an
	// embedded file holds it too. With a dot it is found inside a longer literal. A single word
	// inside a longer literal is not, and neither is a place that is listed with its meaning.
	rows := map[string]bool{}
	for _, name := range strings.Fields("lib.case lib.second lib.prefix lib.opened lib.in_message lib_alpha lib_first lib_embedded lib_embedded_and_quoted") {
		rows[name] = true
	}
	other := map[string]bool{"reader\treader.go\tlisted\tlib_first": true}
	found := rowNamesInReader(words, rows, rows, other)
	if want := []string{
		"reader\treader.go\tlisted\tlib.second",
		"reader\treader.go\tmessage\tlib.in_message",
		"reader\treader.go\treader.match\tlib.case",
		"reader\treader.go\treader.match\tlib.opened",
		"reader\treader.go\treader.match\tlib.prefix",
		"reader\treader.go\treader.match\tlib_embedded_and_quoted",
	}; !slices.Equal(found, want) {
		t.Errorf("row names in the reader\n got: %q\nwant: %q", found, want)
	}
}

// A name of one word is an ordinary word in the reader of another language: it is looked for
// only where it can be matched. A name with a dot is looked for in every reader.
func TestReaderNamesOfOneWord(t *testing.T) {
	words := []quotedWord{
		{"reader", "a.go", "f", "run", true},
		{"reader", "a.go", "f", "lib.run", true},
		{"reader", "a.go", "g", "run", false},
		{"reader", "a.go", "h", "node:lib", true},
		{"reader", "a.go", "listed", "run", true},
	}
	rows := map[string]bool{"run": true, "lib.run": true, "node:lib": true}
	other := map[string]bool{"reader\ta.go\tlisted\trun": true}
	for _, tt := range []struct {
		name string
		own  map[string]bool
		want []string
	}{
		{"the reader of the language of the rows", rows, []string{"reader\ta.go\tf\trun", "reader\ta.go\tf\tlib.run", "reader\ta.go\th\tnode:lib"}},
		{"the reader of another language", map[string]bool{}, []string{"reader\ta.go\tf\tlib.run"}},
	} {
		if got := rowNamesInReader(words, rows, tt.own, other); !slices.Equal(got, tt.want) {
			t.Errorf("%s\n got: %q\nwant: %q", tt.name, got, tt.want)
		}
	}
}

func TestReaderAsksOnlyItsOwnTables(t *testing.T) {
	dir := t.TempDir()
	text := "package langone\n\nfunc f(q string) bool {\n\t_, a := analysispacks.OneCalls.Get(q)\n\t_, b := analysispacks.TwoCalls.Get(q)\n\treturn a && b && analysispacks.Shared != \"\"\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "f.go"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	uses, err := tablesOfOtherLanguages(dir, "one", map[string]string{"OneCalls": "one", "TwoCalls": "two"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"f.go uses TwoCalls of declared_facts_two.go"}; !slices.Equal(uses, want) {
		t.Errorf("uses %q, want %q", uses, want)
	}
}

// Go compiles a file whose name ends in _js.go only for a browser, so a rows file of that
// name would be left out of every build without a word.
func TestRowsFileIsCompiled(t *testing.T) {
	for name, compiled := range map[string]bool{"declared_facts_javascript.go": true, "declared_facts_js.go": false} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("package analysispacks\n\nvar OneCalls = 1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := declaredIn(dir); (err == nil) != compiled {
			t.Errorf("%s: error %v, want a compiled file: %v", name, err, compiled)
		}
	}
}
