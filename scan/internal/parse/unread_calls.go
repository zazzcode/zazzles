package parse

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// UnreadCallForms is what ReadUnreadCalls needs from a language with a syntax tree.
type UnreadCallForms struct {
	// Root gives the tree of a file, nil when it was not read.
	Root func(file string) *sitter.Node
	// Await is the kind of the expression that waits for a result.
	Await string
	// Later are the kinds of code that does not run where it is written: functions, blocks.
	Later map[string]bool
	// Definition gives the code that a call runs, nil when it is not certain.
	Definition func(file string, call *sitter.Node) *analysis.Evidence
}

// ReadUnreadCalls fills UnreadCalls of a report (analysis.UnreadCall) for the calls that its
// reader did not follow. It runs last, while the trees are open.
func ReadUnreadCalls(r *analysis.AnalysisReport, forms UnreadCallForms) {
	for _, u := range r.Uses {
		if u.Completeness == nil {
			continue
		}
		for _, g := range u.Completeness.Blockers {
			if g.Kind != analysis.UnreadCallGap {
				continue
			}
			root := forms.Root(g.At.File)
			if root == nil {
				continue
			}
			call := NodeAt(root, g.At.StartByte, g.At.EndByte)
			if call == nil {
				continue
			}
			facts, seen := r.UnreadCalls[g.At]
			if !seen {
				facts = analysis.UnreadCall{ResultUnused: resultUnused(call, forms.Await), Definition: forms.Definition(g.At.File, call)}
			}
			if at := u.Sink.Span; !slices.Contains(facts.Receives, at) && forms.receives(root, g.At, at) {
				facts.Receives = append(facts.Receives, at)
			}
			if r.UnreadCalls == nil {
				r.UnreadCalls = analysis.UnreadCalls{}
			}
			r.UnreadCalls[g.At] = facts
		}
	}
}

func resultUnused(call *sitter.Node, await string) bool {
	p := call.Parent()
	if p != nil && p.Kind() == await {
		p = p.Parent()
	}
	return p != nil && p.Kind() == "expression_statement"
}

// receives reports an operation that is evaluated before the call around it starts: nothing
// between the two is code that runs later, or never.
func (forms UnreadCallForms) receives(root *sitter.Node, call, operation analysis.Span) bool {
	if !call.Contains(operation) {
		return false
	}
	for n := NodeAt(root, operation.StartByte, operation.EndByte); n != nil; n = n.Parent() {
		if int(n.StartByte()) == call.StartByte && int(n.EndByte()) == call.EndByte {
			return true
		}
		if forms.Later[n.Kind()] {
			return false
		}
	}
	return false
}

const maxDefinitionLines = 60

// DefinitionEvidence gives the source of a definition from the start of its first line, at most
// 60 lines of it.
func DefinitionEvidence(file, sha256 string, src []byte, n *sitter.Node) *analysis.Evidence {
	at := Span(file, n)
	line := at.StartByte
	for line > 0 && (src[line-1] == ' ' || src[line-1] == '\t') {
		line--
	}
	if line == 0 || src[line-1] == '\n' {
		at.StartByte = line
	}
	text := string(src[at.StartByte:at.EndByte])
	if lines := strings.SplitAfterN(text, "\n", maxDefinitionLines+1); len(lines) > maxDefinitionLines {
		text = strings.TrimRight(strings.TrimSuffix(text, lines[maxDefinitionLines]), "\n")
	}
	at.EndByte, at.EndLine = at.StartByte+len(text), at.StartLine+strings.Count(text, "\n")
	return &analysis.Evidence{Text: text, ModelText: analysis.MaskComments(file, text), Span: at, SHA256: sha256}
}
