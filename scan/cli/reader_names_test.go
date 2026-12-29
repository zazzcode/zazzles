package cli

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	sitter "github.com/tree-sitter/go-tree-sitter"
	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	js "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	ts "github.com/tree-sitter/tree-sitter-typescript/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const (
	readerOtherMeaningsFile = "testdata/reader-names-other-meanings.txt"
	rowsFilePrefix          = "declared_facts_"
)

// readerPackages are the packages that read source code of a scanned project, with the
// rows file whose tables each may ask. The shared syntax helpers of parse ask none.
var readerPackages = []struct{ dir, rows string }{
	{"langjava", "java"},
	{"langjs", "javascript"},
	{"langphp", "php"},
	{"langpy", "python"},
	{"parse", ""},
}

// A quotedWord is one word of one string literal of a reader, with its place.
type quotedWord struct {
	Package, File, Declaration string
	Word                       string
	Whole                      bool // the word stands between spaces or is the whole literal
}

// wordForm finds what can be a name of outside code in a literal: identifiers, also joined
// by a dot, a double colon, a backslash, a slash or a hyphen.
var wordForm = regexp.MustCompile(`[A-Za-z_$][A-Za-z0-9_$]*(?:(?:\.|::|\\|/|-)[A-Za-z_$][A-Za-z0-9_$]*)*`)

// quotedWords gives every word of every string literal of the Go files of dir that are no
// test. It does not ask where a literal stands: a case, a key, an argument of a call, a
// constant and a field are all read. A text file that the package embeds is not read: it is
// data already, and its words would hide the same words in the code.
func quotedWords(dir, pkg string) ([]quotedWord, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	var out []quotedWord
	add := func(file, declaration, text string) {
		whole := map[string]bool{}
		for _, word := range strings.Fields(text) {
			whole[word] = true
		}
		seen := map[string]bool{}
		for _, word := range wordForm.FindAllString(text, -1) {
			if !seen[word] {
				seen[word] = true
				out = append(out, quotedWord{pkg, file, declaration, word, whole[word]})
			}
		}
		for word := range whole {
			if !seen[word] {
				out = append(out, quotedWord{pkg, file, declaration, word, true})
			}
		}
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file := filepath.Base(path)
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return nil, err
		}
		inside := func(declaration string, node ast.Node) {
			tags := map[*ast.BasicLit]bool{}
			ast.Inspect(node, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.Field:
					if n.Tag != nil {
						tags[n.Tag] = true
					}
				case *ast.BasicLit:
					if n.Kind == token.STRING && !tags[n] {
						if text, err := strconv.Unquote(n.Value); err == nil {
							add(file, declaration, text)
						}
					}
				}
				return true
			})
		}
		for _, decl := range parsed.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				name := decl.Name.Name
				if decl.Recv != nil && len(decl.Recv.List) == 1 {
					receiver := decl.Recv.List[0].Type
					if star, ok := receiver.(*ast.StarExpr); ok {
						receiver = star.X
					}
					if index, ok := receiver.(*ast.IndexExpr); ok {
						receiver = index.X
					}
					if ident, ok := receiver.(*ast.Ident); ok {
						name = ident.Name + "." + name
					}
				}
				inside(name, decl)
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					switch spec := spec.(type) {
					case *ast.ValueSpec:
						inside(spec.Names[0].Name, spec)
					case *ast.TypeSpec:
						inside(spec.Name.Name, spec)
					}
				}
			}
		}
	}
	// One place is one file, declaration and word. It is whole when one of its literals has it whole.
	slices.SortFunc(out, func(a, b quotedWord) int {
		if c := strings.Compare(a.File+"\t"+a.Declaration+"\t"+a.Word, b.File+"\t"+b.Declaration+"\t"+b.Word); c != 0 {
			return c
		}
		if a.Whole == b.Whole {
			return 0
		}
		if a.Whole {
			return -1
		}
		return 1
	})
	return slices.CompactFunc(out, func(a, b quotedWord) bool {
		return a.File == b.File && a.Declaration == b.Declaration && a.Word == b.Word
	}), nil
}

// grammarWords are the names of the syntax nodes and of their fields in the grammars that
// the readers use. A reader quotes them to read a tree; they are no names of outside code.
func grammarWords() map[string]bool {
	words := map[string]bool{}
	for _, pointer := range []unsafe.Pointer{python.Language(), js.Language(), ts.LanguageTypescript(), ts.LanguageTSX(), php.LanguagePHP(), java.Language()} {
		language := sitter.NewLanguage(pointer)
		for id := uint32(0); id < language.NodeKindCount(); id++ {
			if language.NodeKindIsNamed(uint16(id)) {
				words[language.NodeKindForId(uint16(id))] = true
			}
		}
		for id := uint32(1); id <= language.FieldCount(); id++ {
			words[language.FieldNameForId(uint16(id))] = true
		}
	}
	return words
}

// readerWordLines gives what the count counts: one line for each package and word that has
// the form of a name and is no word of a grammar.
func readerWordLines(words []quotedWord, grammar map[string]bool) []string {
	var lines []string
	for _, w := range words {
		if !grammar[w.Word] && wordForm.FindString(w.Word) == w.Word {
			lines = append(lines, w.Package+"\t"+w.Word)
		}
	}
	slices.Sort(lines)
	return slices.Compact(lines)
}

// rowNamesInReader gives the places at which a reader quotes the name of a row, less the
// places of other. rows are the names of every table, and own the names of the tables that
// this reader can match: those of its language, and for the shared helpers those of every
// language. A name with a dot, such as subprocess.run, counts in every reader and wherever it
// stands in a literal, so "subprocess.run(" is found. A single word, such as exec, counts only
// in a reader that can match it, and only as a whole literal or between spaces: inside a
// longer text, and in the reader of another language, it is an ordinary word.
func rowNamesInReader(words []quotedWord, rows, own, other map[string]bool) []string {
	var out []string
	for _, w := range words {
		place := strings.Join([]string{w.Package, w.File, w.Declaration, w.Word}, "\t")
		if rows[w.Word] && (strings.Contains(w.Word, ".") || w.Whole && own[w.Word]) && !other[place] {
			out = append(out, place)
		}
	}
	return out
}

// tablesOfOtherLanguages gives the uses of a table that another language's rows file
// declares. declared maps the name of a table to the rows file that declares it.
func tablesOfOtherLanguages(dir, rows string, declared map[string]string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return nil, err
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if x, ok := sel.X.(*ast.Ident); ok && x.Name == "analysispacks" && declared[sel.Sel.Name] != "" && declared[sel.Sel.Name] != rows {
					out = append(out, filepath.Base(path)+" uses "+sel.Sel.Name+" of "+rowsFilePrefix+declared[sel.Sel.Name]+".go")
				}
			}
			return true
		})
	}
	return out, nil
}

// declaredIn maps each package-level variable of the rows files to the language part of
// the name of its file. It fails for a rows file that Go leaves out of the build, as it does
// with a name that ends in _js.go.
func declaredIn(dir string) (map[string]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, rowsFilePrefix+"*.go"))
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return nil, err
		}
		if compiled, err := build.Default.MatchFile(dir, filepath.Base(path)); err != nil {
			return nil, err
		} else if !compiled {
			return nil, fmt.Errorf("%s: Go leaves a file of this name out of the build. Give it another name", path)
		}
		language := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), rowsFilePrefix), ".go")
		for _, decl := range parsed.Decls {
			if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
				for _, spec := range gen.Specs {
					for _, name := range spec.(*ast.ValueSpec).Names {
						out[name.Name] = language
					}
				}
			}
		}
	}
	return out, nil
}

// TestReaderNames looks for the whole name of a row in one string literal of a reader. A name
// with a dot fails in every reader, also beside other text, as in "subprocess.run(". A name of
// one word fails only in the reader of its language and in the shared helpers of parse, and
// only as a whole literal or between spaces. A place (file, declaration and word) that
// testdata/reader-names-other-meanings.txt lists passes. It does not see a name in a pattern,
// a prefix, a name in parts, a name of one word joined to other text, as in "fs.readFile" or
// "exec,spawn", a name with a dot joined to another word, as in "call/subprocess.run", a table
// reached through an import of analysispacks under another name, or a library name that is no
// row yet. It also fails when a reader names a table of another language. With -v it prints
// how many words each reader quotes. That count fails nothing. With
// ZAZZLES_READER_WORDS=<absolute path> the test writes the counted words to that file, so that
// two commits can be compared.
func TestReaderNames(t *testing.T) {
	internal := filepath.Join(scanModuleRoot, "internal")
	grammar := grammarWords()
	rows := map[string]bool{}              // the names of every table
	byRows := map[string]map[string]bool{} // the names of the tables of one rows file
	for _, reader := range readerPackages {
		byRows[reader.rows] = map[string]bool{}
	}
	for _, table := range analysispacks.DeclaredTables() {
		if byRows[string(table.Language)] == nil || table.Language == "" {
			t.Errorf("a table of %q: no reader has a rows file %s%s.go", table.Language, rowsFilePrefix, table.Language)
			continue
		}
		for _, name := range table.Names {
			rows[name] = true
			byRows[string(table.Language)][name] = true
		}
	}
	byRows[""] = rows // the shared helpers of parse read every language
	declared, err := declaredIn(filepath.Join(internal, "analysispacks"))
	if err != nil {
		t.Fatal(err)
	}
	other := map[string]bool{}    // the places of the file of other meanings
	standing := map[string]bool{} // the places at which a reader quotes the name of a row
	raw, err := os.ReadFile(readerOtherMeaningsFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if fields := strings.Split(line, "\t"); len(fields) == 5 && !strings.HasPrefix(line, "#") && strings.TrimSpace(fields[4]) != "" {
			other[strings.Join(fields[:4], "\t")] = true
		} else if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#") {
			t.Errorf("%s: %q is not package, file, declaration, word and meaning, separated by tabs", readerOtherMeaningsFile, line)
		}
	}
	var lines []string
	for _, reader := range readerPackages {
		dir := filepath.Join(internal, reader.dir)
		words, err := quotedWords(dir, reader.dir)
		if err != nil {
			t.Fatal(err)
		}
		list := readerWordLines(words, grammar)
		lines = append(lines, list...)
		t.Logf("%s: %d words at %d places", reader.dir, len(list), len(words))

		for _, place := range rowNamesInReader(words, rows, byRows[reader.rows], nil) {
			standing[place] = true
		}
		for _, place := range rowNamesInReader(words, rows, byRows[reader.rows], other) {
			t.Errorf("%s quotes the name of a row (package, file, declaration, word): %s. Ask the table in scan/internal/analysispacks/%s<language>.go instead. If the word means something else there, add the place with that meaning to scan/cli/%s", reader.dir, place, rowsFilePrefix, readerOtherMeaningsFile)
		}
		uses, err := tablesOfOtherLanguages(dir, reader.rows, declared)
		if err != nil {
			t.Fatal(err)
		}
		for _, use := range uses {
			t.Errorf("%s: %s. A reader asks only the tables of its own language", reader.dir, use)
		}
	}
	for place := range other {
		if !standing[place] {
			t.Errorf("%s: no row name stands at %q any more. Remove the line", readerOtherMeaningsFile, place)
		}
	}
	if out := os.Getenv("ZAZZLES_READER_WORDS"); out != "" {
		if err := os.WriteFile(out, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
