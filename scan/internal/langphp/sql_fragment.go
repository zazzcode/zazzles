package langphp

import (
	"regexp"
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

var sqlComparison = regexp.MustCompile(`(?i)[=<>]|\b(like|in|is|between)\b`)

// sqlFragment finds a part of a statement that a query builder of any package puts into its
// SQL as it stands: whereRaw('a = ' . $x), DB::raw("count($x)"), where("a = '$x'"). The
// name of the call has "raw", or it is the word of an SQL clause and the text compares.
// A value in another argument is bound. The question of sql-text-v1 lets the model say
// that the call is no database operation.
func (f *phpFlow) sqlFragment(n *sitter.Node, nodes []*sitter.Node, values []phpValue) ([]parse.SQLTextPiece, []sqlTextDef, bool) {
	if n.Kind() != "member_call_expression" && n.Kind() != "scoped_call_expression" || !phpTextFromOutside(values[0]) || nodes[0].Kind() == "array_creation_expression" {
		return nil, nil, false
	}
	own := phpWords(f.callName(n))
	raw := phpHas(own, "raw") && !phpHas(own, "get", "set", "is", "data", "print", "render")
	if !raw && !phpHas(own, "where", "having", "order", "group", "join", "select") {
		return nil, nil, false
	}
	if phpHas(phpWords(f.callName(nodes[0])), "raw") || slices.ContainsFunc(nodes, phpIsClosure) {
		return nil, nil, false // the inner call has the record; $mailer->raw($text, function ...)
	}
	pieces, defs := f.sqlTextRootRead(f.module, nodes[0], n.StartByte())
	text := ""
	for _, p := range pieces {
		text += p.Text
	}
	return pieces, defs, raw || sqlComparison.MatchString(text)
}
