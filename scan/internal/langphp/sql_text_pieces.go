package langphp

import (
	"regexp"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

var sqlTextVarRe = regexp.MustCompile(`\{\$[^}]*\}|\$\{[^}]*\}|\$[A-Za-z_][A-Za-z0-9_]*(\[[^\]]*\]|->[A-Za-z_]\w*)?`)

func sqlTextPiecesMatch(p []parse.SQLTextPiece) bool {
	return len(p) > 0 && parse.SQLStatementText(p).Matched
}

// sqlTextFromValue collects the literal text a flow value holds; a part the
// flow could not read as text is a hole.
func sqlTextFromValue(v phpValue) [][]parse.SQLTextPiece {
	if len(v.pieces) > 0 {
		out := make([]parse.SQLTextPiece, 0, len(v.pieces))
		for _, p := range v.pieces {
			if p.dynamic {
				out = append(out, parse.SQLTextPiece{Hole: true})
			} else {
				out = append(out, parse.SQLTextPiece{Text: p.text})
			}
		}
		return [][]parse.SQLTextPiece{out}
	}
	if phpConstantText(v) {
		return [][]parse.SQLTextPiece{parse.SQLTextLiteral(v.literals[0].text)}
	}
	if v.prefix != "" {
		return [][]parse.SQLTextPiece{{{Text: v.prefix}, {Hole: true}}}
	}
	if v.template != "" {
		t := phpUnquote(v.template)
		var out []parse.SQLTextPiece
		last := 0
		for _, loc := range sqlTextVarRe.FindAllStringIndex(t, -1) {
			if loc[0] > last {
				out = append(out, parse.SQLTextPiece{Text: t[last:loc[0]]})
			}
			out = append(out, parse.SQLTextPiece{Hole: true})
			last = loc[1]
		}
		if last < len(t) {
			out = append(out, parse.SQLTextPiece{Text: t[last:]})
		}
		return [][]parse.SQLTextPiece{out}
	}
	// A finite alternative set: each candidate is a possible text.
	var out [][]parse.SQLTextPiece
	for _, l := range v.literals {
		out = append(out, parse.SQLTextLiteral(l.text))
	}
	return out
}

func sqlTextValueMatches(v phpValue) bool {
	for _, p := range sqlTextFromValue(v) {
		if sqlTextPiecesMatch(p) {
			return true
		}
	}
	return false
}

func (f *phpFlow) sqlTextAssigns(m *phpModule, scope *sitter.Node, name string) []sqlTextAssign {
	st := f.set.sqlTextStateInit()
	key := m.file + "\x00" + name + "\x00" + sqlTextPos(scope.StartByte()) + "-" + sqlTextPos(scope.EndByte())
	if a, ok := st.assigns[key]; ok {
		return a
	}
	var out []sqlTextAssign
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		switch n.Kind() {
		case "function_definition", "method_declaration", "anonymous_function", "arrow_function":
			if n.StartByte() != scope.StartByte() || n.EndByte() != scope.EndByte() {
				return
			}
		case "assignment_expression", "augmented_assignment_expression":
			if l := phpField(n, "left"); l != nil && l.Kind() == "variable_name" && phpText(m, l) == name {
				op := "="
				if n.Kind() == "augmented_assignment_expression" {
					op = ".="
					for i := uint(0); i < n.ChildCount(); i++ {
						if c := n.Child(i); c != nil && !c.IsNamed() {
							op = strings.TrimSpace(c.Utf8Text(m.src))
						}
					}
				}
				out = append(out, sqlTextAssign{end: n.EndByte(), op: op, right: phpField(n, "right")})
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c != nil {
				walk(c)
			}
		}
	}
	walk(scope)
	sort.SliceStable(out, func(i, j int) bool { return out[i].end < out[j].end })
	st.assigns[key] = out
	return out
}

func sqlTextScopeNode(n *sitter.Node) *sitter.Node {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "function_definition", "method_declaration", "anonymous_function", "arrow_function", "program":
			return p
		}
	}
	return nil
}

// sqlTextSyntax reconstructs literal pieces from PHP expressions and earlier
// assignments. Unresolved expressions and reads beyond the limits become holes.
func (f *phpFlow) sqlTextSyntax(m *phpModule, n *sitter.Node, before uint, depth int) []parse.SQLTextPiece {
	hole := []parse.SQLTextPiece{{Hole: true}}
	if n == nil || depth > 8 {
		return hole
	}
	if st := f.set.sqlTextStateInit(); st.read != nil {
		if st.read.work++; st.read.work > sqlTextSyntaxWork {
			return hole
		}
	}
	switch n.Kind() {
	case "heredoc":
		if body := sqlTextHeredocBody(n); body != nil {
			return f.sqlTextInterpolated(m, body, before, depth)
		}
		return hole
	case "nowdoc":
		if body := sqlTextHeredocBody(n); body != nil {
			return parse.SQLTextLiteral(phpText(m, body))
		}
		return hole
	case "name":
		return f.sqlTextConstant(m, n, depth)
	case "class_constant_access_expression":
		return f.sqlTextClassConstant(m, n, depth)
	case "member_call_expression", "scoped_call_expression":
		return f.sqlTextHelper(m, n, depth)
	case "string":
		if t, ok := phpStringLiteral(m, n); ok {
			return parse.SQLTextLiteral(t)
		}
		return hole
	case "encapsed_string":
		return f.sqlTextInterpolated(m, n, before, depth)
	case "parenthesized_expression":
		return f.sqlTextSyntax(m, n.NamedChild(0), before, depth+1)
	case "binary_expression":
		op := ""
		for i := uint(0); i < n.ChildCount(); i++ {
			if c := n.Child(i); c != nil && !c.IsNamed() {
				op = strings.TrimSpace(c.Utf8Text(m.src))
			}
		}
		if op == "." {
			return append(f.sqlTextSyntax(m, phpField(n, "left"), before, depth+1), f.sqlTextSyntax(m, phpField(n, "right"), before, depth+1)...)
		}
		return hole
	case "function_call_expression":
		switch sqlTextBuiltinName(m, n) {
		case "sprintf", "vsprintf":
			if args := phpArgs(n); len(args) > 0 {
				return sqlTextFormatPieces(f.sqlTextSyntax(m, args[0], before, depth+1))
			}
			return hole
		case "implode", "join":
			return f.sqlTextJoin(m, n, before, depth)
		case "":
			return f.sqlTextHelper(m, n, depth)
		}
		return hole
	case "variable_name":
		scope := sqlTextScopeNode(n)
		if scope == nil {
			return hole
		}
		var acc []parse.SQLTextPiece
		found := false
		for _, a := range f.sqlTextAssigns(m, scope, phpText(m, n)) {
			if a.end > before || a.right == nil {
				continue
			}
			switch a.op {
			case "=":
				acc = f.sqlTextSyntax(m, a.right, a.end, depth+1)
				found = true
			case ".=":
				acc = append(append([]parse.SQLTextPiece{}, acc...), f.sqlTextSyntax(m, a.right, a.end, depth+1)...)
				found = true
			}
		}
		if !found {
			return hole
		}
		return acc
	}
	return hole
}

// sqlTextArgument tries the syntax reading first, then each flow value reading.
// A match includes the definitions visited during the syntax read.
func (f *phpFlow) sqlTextArgument(node *sitter.Node, v phpValue, before uint) (bool, []parse.SQLTextPiece, []sqlTextDef) {
	pieces, defs := f.sqlTextRootRead(f.module, node, before)
	if sqlTextPiecesMatch(pieces) {
		return true, pieces, defs
	}
	for _, p := range sqlTextFromValue(v) {
		if sqlTextPiecesMatch(p) {
			return true, p, defs
		}
	}
	return false, nil, nil
}

// sqlTextMatchingPieces returns the first reading of a flow value that is SQL
// statement text.
func sqlTextMatchingPieces(v phpValue) []parse.SQLTextPiece {
	for _, p := range sqlTextFromValue(v) {
		if sqlTextPiecesMatch(p) {
			return p
		}
	}
	return nil
}

// sqlTextTrackedPieces reads the text of a statement a flow value tracks: from
// the syntax of the call that prepared it when that is SQL text, else from the
// flow value.
func (f *phpFlow) sqlTextTrackedPieces(m *phpModule, right *sitter.Node, end uint, v phpValue) ([]parse.SQLTextPiece, []sqlTextDef) {
	if right != nil {
		switch right.Kind() {
		case "member_call_expression", "scoped_call_expression", "function_call_expression":
			for _, a := range phpArgs(right) {
				if pieces, defs := f.sqlTextRootRead(m, a, end); sqlTextPiecesMatch(pieces) {
					return pieces, defs
				}
			}
		}
	}
	return sqlTextMatchingPieces(v), nil
}
