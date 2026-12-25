package langjava

import (
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Keep nodes only for the lifetime of the class tree. A duplicate declaration
// leaves the name unavailable, even if one initializer looks like a factory.
type loggers map[string]*sitter.Node

func loggerFields(c *class) loggers {
	fields := make(loggers)
	// Collect names before resolving initializers. A field can shadow the
	// factory receiver even when declared after the logger.
	for _, field := range parse.Children(c.node.ChildByFieldName("body")) {
		if field.Kind() != "field_declaration" {
			continue
		}
		for _, decl := range parse.Children(field) {
			if decl.Kind() != "variable_declarator" {
				continue
			}
			name := c.src.text(decl.ChildByFieldName("name"))
			if _, duplicate := fields[name]; duplicate {
				fields[name] = nil
			} else {
				fields[name] = decl
			}
		}
	}
	for name, decl := range fields {
		if decl == nil {
			continue
		}
		fields[name] = nil
		field := decl.Parent()
		if decl.ChildByFieldName("dimensions") != nil || !finalLoggerField(field) {
			continue
		}
		typ := c.src.resolve(c.src.text(field.ChildByFieldName("type")))
		namespace, ok := strings.CutSuffix(typ, ".Logger")
		if ok && namespace != "" && loggerFactory(c.src, decl.ChildByFieldName("value"), namespace, fields) {
			fields[name] = field
		}
	}
	return fields
}

func finalLoggerField(field *sitter.Node) bool {
	modifiers := modifiersOf(field)
	if modifiers == nil {
		return false
	}
	for i := uint(0); i < modifiers.ChildCount(); i++ {
		if modifiers.Child(i).Kind() == "final" {
			return true
		}
	}
	return false
}

func loggerFactory(src *source, call *sitter.Node, namespace string, fields loggers) bool {
	if call == nil || call.Kind() != "method_invocation" || src.text(call.ChildByFieldName("name")) != "getLogger" || call.ChildByFieldName("type_arguments") != nil {
		return false
	}
	receiver := call.ChildByFieldName("object")
	if receiver == nil {
		return false
	}
	raw := src.text(receiver)
	first, _, _ := strings.Cut(raw, ".")
	if _, shadowed := fields[first]; shadowed {
		return false
	}
	switch src.resolve(raw) {
	case namespace + ".Logger", namespace + ".LoggerFactory", namespace + ".LogManager":
	default:
		return false
	}
	list := call.ChildByFieldName("arguments")
	if list == nil {
		return false
	}
	count := 0
	for _, arg := range parse.Children(list) {
		switch arg.Kind() {
		case "line_comment", "block_comment":
			continue
		case "class_literal", "string_literal":
			count++
		default:
			return false
		}
	}
	return count == 1
}

func logUse(m *method, fields loggers, ctx analysis.InvocationContext, call *sitter.Node, args []argument) (analysis.CandidateUse, bool) {
	if len(args) != 1 || args[0].key == "" || args[0].node == nil || args[0].node.Kind() != "identifier" || args[0].dep.Source.Kind != "input_source" {
		return analysis.CandidateUse{}, false
	}
	src := m.class.src
	name := call.ChildByFieldName("name")
	switch src.text(name) {
	case "info", "warn", "warning", "error", "debug", "trace", "fine", "severe":
	default:
		return analysis.CandidateUse{}, false
	}
	receiver := call.ChildByFieldName("object")
	if receiver == nil || call.ChildByFieldName("type_arguments") != nil {
		return analysis.CandidateUse{}, false
	}
	var field *sitter.Node
	switch receiver.Kind() {
	case "identifier":
		id := src.text(receiver)
		field = fields[id]
		if field != nil && loggerParameter(m, id) {
			return analysis.CandidateUse{}, false
		}
	case "field_access":
		object := receiver.ChildByFieldName("object")
		if object != nil && object.Kind() == "this" {
			field = fields[src.text(receiver.ChildByFieldName("field"))]
		}
	}
	if field == nil {
		return analysis.CandidateUse{}, false
	}
	arg := args[0]
	dataClass, hint, entry := parse.LogDataClass(src.fields, arg.container, arg.key)
	if dataClass != "hint" && dataClass != "protocol_credential" {
		return analysis.CandidateUse{}, false
	}
	sink := src.evidence("log_sink_candidate", call)
	callee := src.evidence("logger_callee", receiver)
	callee.Span.EndByte = int(name.EndByte())
	callee.Span.EndLine = int(name.EndPosition().Row) + 1
	callee.Text = excerpt(src.raw, receiver.StartByte(), name.EndByte())
	label := "request " + arg.container + " field " + arg.key
	claim := analysis.Gap{Kind: "log_sensitive_field_hint", Detail: label + " has a " + hint + " field-name hint and its content is written to the log", At: sink.Span}
	if dataClass == "protocol_credential" {
		claim.Kind = "log_protocol_credential"
		claim.Detail = label + " carries a credential under HTTP semantics and its content is written to the log"
	}
	// The sink is shared by separate calls to a helper within one invocation.
	// FinalizeEntries also incorporates the complete transfer evidence.
	var path strings.Builder
	path.WriteString("log_sink_candidate")
	for _, transfer := range arg.dep.Transfers {
		path.WriteByte(':')
		path.WriteString(strconv.Itoa(transfer.Span.StartByte))
	}
	return analysis.CandidateUse{
		ID:      parse.SnapshotID("candidate", sink, ctx.ID, path.String()),
		EntryID: ctx.EntryID, InvocationContextID: ctx.ID, Kind: "log_sink_candidate", Sink: sink,
		Dependencies:          []analysis.Dependency{arg.dep},
		Context:               []analysis.Evidence{src.evidence("logger_binding", field), src.evidence("logger_receiver", receiver), callee},
		Gaps:                  []analysis.Gap{claim, {Kind: "log_destination_unresolved", Detail: "logger handlers, formatters and retention are unresolved", At: sink.Span}},
		SensitiveFieldEntries: parse.AddFieldEntry(nil, entry),
		Assessment:            analysis.Assessment{Status: "not_run"},
	}, true
}

// The flow stops at a local declaration. A formal parameter can still
// shadow a field throughout the method, except for explicit this.field.
func loggerParameter(m *method, name string) bool {
	for _, parameter := range parse.Children(m.node.ChildByFieldName("parameters")) {
		id := parameter.ChildByFieldName("name")
		if id != nil && m.class.src.text(id) == name {
			return true
		}
	}
	return false
}
