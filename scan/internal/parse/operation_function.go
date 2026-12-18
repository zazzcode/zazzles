package parse

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// CallableLabel says whether a syntax node is a callable (a function, a
// method, an arrow function, a lambda or a closure) and, for one, the label
// that the language's own syntax gives it: the declared name, or the name or
// fixed member that it is bound to, as written. An empty label is a callable
// without a name. Each adapter supplies one from its grammar; it names no
// framework or library.
type CallableLabel func(n *sitter.Node) (callable bool, label string)

// enclosingStepLimit bounds the climb from an operation to its callable.
const enclosingStepLimit = 4096

// nameTargetBytes bounds a label built by NameTarget: 120 characters of at
// most 4 bytes.
const nameTargetBytes = 480

// NameTarget is the one rule by which a callable bound by a plain assignment
// or declaration gets a name. It returns the label of the left side when
// that side consists of name tokens only: every leaf of its subtree, comments
// and other extras aside, is a token for which name reports true, given the
// kind of the token before it ("" for the first). The label is those tokens
// joined as written, without the white space or comments between them. A
// side with a syntax error or any other token, such as a bracket, a call, a
// string or a computed part, gives none, and so does a label that cannot be
// saved. Each adapter supplies the name tokens of its grammar.
func NameTarget(left *sitter.Node, src []byte, name func(kind, prev string) bool) (string, bool) {
	if left == nil || left.HasError() {
		return "", false
	}
	var label strings.Builder
	prev, ok := "", true
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		switch {
		case n.IsExtra():
		case n.ChildCount() == 0:
			kind := n.Kind()
			if !name(kind, prev) || label.Len()+int(n.EndByte()-n.StartByte()) > nameTargetBytes {
				ok = false
				return
			}
			label.Write(src[n.StartByte():n.EndByte()])
			prev = kind
		default:
			for i := uint(0); i < n.ChildCount() && ok; i++ {
				walk(n.Child(i))
			}
		}
	}
	walk(left)
	if !ok || !analysis.ValidFunctionLabel(label.String()) {
		return "", false
	}
	return label.String(), true
}

// EnclosingCallable climbs from the smallest named node that covers the bytes
// [start, end) to the first callable and returns it with its label. The node
// itself counts, so an operation that is a whole function names that
// function. ok is false when that callable has no label, a label that cannot
// be saved or a syntax error: the search never goes further up, because the
// work of an unnamed callable is not its wrapper's. It is false too for code
// outside any callable and past the step bound. steps counts the nodes
// visited.
func EnclosingCallable(root *sitter.Node, start, end uint, label CallableLabel) (fn *sitter.Node, name string, ok bool, steps int) {
	n := root.NamedDescendantForByteRange(start, end)
	for ; n != nil && steps < enclosingStepLimit; n = n.Parent() {
		steps++
		callable, text := label(n)
		if !callable {
			continue
		}
		if text == "" || !analysis.ValidFunctionLabel(text) || n.HasError() || n.StartByte() > start || end > n.EndByte() {
			return nil, "", false, steps
		}
		return n, text, true, steps
	}
	return nil, "", false, steps
}

// FunctionSource is a parsed file of an adapter: the root of its live tree,
// whose byte offsets are the file's, the SHA-256 of the file's bytes, and the
// adapter's labels for it.
type FunctionSource struct {
	Root   *sitter.Node
	SHA256 string
	Label  CallableLabel
}

// FunctionCounts are the costs of AttachFunctions, for tests: syntax nodes
// visited, distinct operations looked up, uses that reused a look-up, and
// rows added.
type FunctionCounts struct {
	Nodes, Lookups, Reused, Rows int
}

// AttachFunctions gives each use of out.Uses[from:] that names no function
// yet the named callable around its operation, and adds that callable's row
// to out.Functions, which it always leaves non-nil. source returns the
// adapter's parsed file, or false for a file the adapter did not parse. A use
// gets no reference when its operation has no byte range, lies in another
// file or revision than the parsed one, or EnclosingCallable finds none. The
// same rule holds for every kind of use. Each distinct operation asks the
// tree once.
func AttachFunctions(out *analysis.AnalysisReport, from int, source func(file string) (FunctionSource, bool)) (FunctionCounts, error) {
	type sink struct {
		file, sha  string
		start, end int
	}
	var counts FunctionCounts
	files := map[string]*FunctionSource{}
	answers := map[sink]string{}
	added := map[string]bool{}
	var rows []analysis.EnclosingFunction
	for i := from; i < len(out.Uses); i++ {
		u := &out.Uses[i]
		s := u.Sink.Span
		if u.FunctionID != "" || s.StartByte < 0 || s.EndByte <= s.StartByte {
			continue
		}
		key := sink{s.File, u.Sink.SHA256, s.StartByte, s.EndByte}
		id, seen := answers[key]
		if seen {
			counts.Reused++
		} else {
			f, known := files[s.File]
			if !known {
				if src, ok := source(s.File); ok && src.Root != nil {
					f = &src
				}
				files[s.File] = f
			}
			if f != nil && f.SHA256 == u.Sink.SHA256 && s.EndByte <= int(f.Root.EndByte()) {
				counts.Lookups++
				n, name, ok, steps := EnclosingCallable(f.Root, uint(s.StartByte), uint(s.EndByte), f.Label)
				counts.Nodes += steps
				if ok {
					at := Span(s.File, n)
					id = analysis.FunctionID(s.File, f.SHA256, at.StartByte, at.EndByte)
					if !added[id] {
						added[id] = true
						rows = append(rows, analysis.EnclosingFunction{ID: id, Name: name, Span: at, SHA256: f.SHA256})
					}
				}
			}
			answers[key] = id
		}
		u.FunctionID = id
	}
	counts.Rows = len(rows)
	if out.Functions == nil {
		out.Functions = []analysis.EnclosingFunction{}
	}
	return counts, out.MergeFunctions(rows)
}
