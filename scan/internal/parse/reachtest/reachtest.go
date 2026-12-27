// Package reachtest asks parse.PageMaps.Reaches about the programs that .zazz/evaluation/page-reach writes and runs.
package reachtest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Language is what the check needs to know about a programming language.
type Language struct {
	Name          string // of the files: js, php, py
	Grammar       unsafe.Pointer
	Before, After string // the function around a program
	Call          string // the kind of a method call
	Code          func(source []byte, tree *sitter.Tree) parse.MapCode
}

// Run writes for each program whether the page is asked about. It needs the folder of programs.py in ZAZZLES_PAGE_REACH.
func Run(t *testing.T, l Language) {
	folder := os.Getenv("ZAZZLES_PAGE_REACH")
	if folder == "" {
		t.Skip("ZAZZLES_PAGE_REACH is not set; see .zazz/evaluation/page-reach/README.md")
	}
	files, err := filepath.Glob(filepath.Join(folder, l.Name+".*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no programs for %s in %s: %v", l.Name, folder, err)
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			t.Parallel()
			l.answer(t, file)
		})
	}
}

func (l Language) answer(t *testing.T, file string) {
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var programs []string
	if err := json.Unmarshal(raw, &programs); err != nil {
		t.Fatal(err)
	}
	parser, err := parse.OpenParser(l.Grammar)
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	answers := make([]string, len(programs))
	for i, program := range programs {
		source := []byte(l.Before + program + l.After)
		tree := parser.Parse(source, nil)
		give, show := l.find(tree.RootNode(), source, "put("), l.find(tree.RootNode(), source, "show(")
		switch {
		case tree.RootNode().HasError() || give == nil || show == nil:
			answers[i] = "not read"
		case (&parse.PageMaps{}).Reaches(l.Code(source, tree), give, show):
			answers[i] = "asked"
		default:
			answers[i] = "held"
		}
		tree.Close()
	}
	out, err := json.Marshal(answers)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(strings.TrimSuffix(file, ".json")+".scan", out, 0o600); err != nil {
		t.Fatal(err)
	}
}

// find returns the call of a method by its name.
func (l Language) find(n *sitter.Node, source []byte, method string) *sitter.Node {
	if n.Kind() == l.Call {
		text := n.Utf8Text(source)
		if head, _, _ := strings.Cut(text, "("); strings.HasSuffix(head+"(", method) {
			return n
		}
	}
	for _, child := range parse.Children(n) {
		if found := l.find(child, source, method); found != nil {
			return found
		}
	}
	return nil
}
