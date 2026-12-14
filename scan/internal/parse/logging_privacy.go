package parse

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// LoggingOperation uses the adapter's verified binding and argument nodes.
// Keep literal text transient until the policy confirms the exact approved event.
func LoggingOperation(call *sitter.Node, args []*sitter.Node, binding analysis.Evidence,
	evidence func(string, *sitter.Node) analysis.Evidence, sources func(int) []analysis.LoggingInput) analysis.LoggingOperation {
	op := analysis.LoggingOperation{Call: loggingCoordinate(evidence("log_call", call)), Binding: loggingCoordinate(binding),
		Arguments: []analysis.LoggingArgument{}, Direct: directLoggingStatement(call)}
	if len(args) > 16 {
		op.Direct = false
		return op
	}
	for i, node := range args {
		at := evidence("log_argument", node)
		arg := analysis.LoggingArgument{At: loggingCoordinate(at), Sources: sources(i)}
		text := at.Text
		if node.Kind() == "string" || node.Kind() == "encapsed_string" {
			if len(text) >= 2 && (text[0] == '\'' || text[0] == '"') && text[0] == text[len(text)-1] &&
				!strings.ContainsAny(text[1:len(text)-1], "\\$\r\n") {
				arg.LiteralSHA256 = analysis.LoggingDigest(text[1 : len(text)-1])
				arg.LiteralSource = text
			}
		}
		op.Arguments = append(op.Arguments, arg)
	}
	return op
}

func LoggingInput(field string, d analysis.Dependency) analysis.LoggingInput {
	input := analysis.LoggingInput{Field: field, Source: loggingCoordinate(d.Source)}
	if !analysis.LoggingKeyAtSource(field, d.Source.Text) {
		for _, transfer := range d.Transfers {
			if transfer.Kind == "field_projection" && analysis.LoggingKeyAtSource(field, transfer.Text) {
				projection := loggingCoordinate(transfer)
				input.Projection = &projection
				break
			}
		}
	}
	return input
}

func loggingCoordinate(e analysis.Evidence) analysis.Evidence {
	e.Text, e.ModelText = "", ""
	return e
}

func directLoggingStatement(call *sitter.Node) bool {
	stmt := call.Parent()
	if stmt == nil || stmt.Kind() != "expression_statement" {
		return false
	}
	body := stmt.Parent()
	if body == nil {
		return false
	}
	if body.Kind() != "program" {
		owner := body.Parent()
		if owner == nil {
			return false
		}
		switch owner.Kind() {
		case "arrow_function", "function_expression", "function_declaration", "function_definition", "method_declaration":
		default:
			return false
		}
	}
	for n := stmt.PrevNamedSibling(); n != nil; n = n.PrevNamedSibling() {
		switch n.Kind() {
		case "comment", "php_tag", "lexical_declaration", "variable_declaration":
		case "expression_statement":
			if v := n.NamedChild(0); v == nil || v.Kind() != "assignment" && v.Kind() != "assignment_expression" {
				return false
			}
		default:
			return false
		}
	}
	return true
}
