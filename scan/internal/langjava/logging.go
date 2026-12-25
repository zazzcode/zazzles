package langjava

import (
	"slices"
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
	type candidate struct {
		name, namespace string
		decl            *sitter.Node
	}
	var candidates []candidate
	// Collect names before resolving initializers. A field can shadow the
	// factory receiver even when declared after the logger.
	for _, field := range parse.Children(c.node.ChildByFieldName("body")) {
		if field.Kind() != "field_declaration" {
			continue
		}
		typ := c.resolve(c.src.text(field.ChildByFieldName("type")))
		namespace, ok := strings.CutSuffix(typ, ".Logger")
		eligible := ok && namespace != "" && finalLoggerField(field)
		for _, decl := range parse.Children(field) {
			if decl.Kind() != "variable_declarator" {
				continue
			}
			name := c.src.text(decl.ChildByFieldName("name"))
			if _, duplicate := fields[name]; duplicate {
				fields[name] = nil
			} else if eligible && decl.ChildByFieldName("dimensions") == nil {
				fields[name] = decl
				candidates = append(candidates, candidate{name, namespace, decl})
			} else {
				fields[name] = nil
			}
		}
	}
	for _, item := range candidates {
		if fields[item.name] != nil && !loggerFactory(c, item.decl.ChildByFieldName("value"), item.namespace, fields) {
			fields[item.name] = nil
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

func loggerFactory(c *class, call *sitter.Node, namespace string, fields loggers) bool {
	src := c.src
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
	switch c.resolve(raw) {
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

func (f *invocation) recordLog(m *method, call *sitter.Node, args []argument, via *sitter.Node) {
	if len(args) != 1 || args[0].key == "" || args[0].node == nil || args[0].node.Kind() != "identifier" || args[0].dep.Source.Kind != "input_source" {
		return
	}
	src := m.class.src
	name := call.ChildByFieldName("name")
	switch src.text(name) {
	case "info", "warn", "warning", "error", "debug", "trace", "fine", "severe":
	default:
		return
	}
	receiver := call.ChildByFieldName("object")
	if receiver == nil || call.ChildByFieldName("type_arguments") != nil {
		return
	}
	var decl *sitter.Node
	switch receiver.Kind() {
	case "identifier":
		id := src.text(receiver)
		decl = f.log[id]
		if decl != nil && loggerParameter(m, id) {
			return
		}
	case "field_access":
		object := receiver.ChildByFieldName("object")
		if object != nil && object.Kind() == "this" {
			decl = f.log[src.text(receiver.ChildByFieldName("field"))]
		}
	}
	if decl == nil {
		return
	}
	ctx := f.ctx
	arg := args[0]
	dataClass, hint, entry := parse.LogDataClass(src.fields, arg.container, arg.key)
	if dataClass != "hint" && dataClass != "protocol_credential" {
		return
	}
	sink := src.evidence("log_sink_candidate", call)
	context, ok := loggerEvidence(src, decl, receiver, name)
	// The transfer names alone do not show which actual argument filled
	// each formal. Include both lists in full or report the missing evidence.
	if ok && via != nil {
		params := m.node.ChildByFieldName("parameters")
		ok = via.EndByte()-via.StartByte() <= maxExcerptBytes && params.EndByte()-m.node.StartByte() <= maxExcerptBytes
		if ok {
			context = append(context, src.evidence("helper_call", via), src.rangeEvidence("helper_signature", m.node, params))
		}
	}
	if !ok || arg.dep.Source.Span.EndByte-arg.dep.Source.Span.StartByte > maxExcerptBytes {
		f.out.Gaps = append(f.out.Gaps, analysis.Gap{At: sink.Span, Kind: "work_limit", Detail: "Java logging evidence exceeds the excerpt limit."})
		return
	}
	arg.dep.Transfers = append(slices.Clone(arg.dep.Transfers), src.evidence("log_argument", arg.node))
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
	f.out.Uses = append(f.out.Uses, analysis.CandidateUse{
		ID:      parse.SnapshotID("candidate", sink, ctx.ID, path.String()),
		EntryID: ctx.EntryID, InvocationContextID: ctx.ID, Kind: "log_sink_candidate", Sink: sink,
		Dependencies:          []analysis.Dependency{arg.dep},
		Context:               context,
		Gaps:                  []analysis.Gap{claim, {Kind: "log_destination_unresolved", Detail: "logger handlers, formatters and retention are unresolved", At: sink.Span}},
		SensitiveFieldEntries: parse.AddFieldEntry(nil, entry),
		Assessment:            analysis.Assessment{Status: "not_run"},
	})
}

// Keep the declaration and the exact call site. A comment can move the
// initializer beyond the declaration excerpt, so include it separately.
func loggerEvidence(src *source, decl, receiver, name *sitter.Node) ([]analysis.Evidence, bool) {
	field := decl.Parent()
	factory := decl.ChildByFieldName("value")
	if decl.ChildByFieldName("name").EndByte()-field.StartByte() > maxExcerptBytes ||
		factory.EndByte()-factory.StartByte() > maxExcerptBytes ||
		name.EndByte()-receiver.StartByte() > maxExcerptBytes {
		return nil, false
	}
	context := []analysis.Evidence{
		src.evidence("logger_binding", field),
		src.evidence("logger_receiver", receiver),
		src.rangeEvidence("logger_callee", receiver, name),
	}
	if factory.EndByte()-field.StartByte() > maxExcerptBytes {
		context = append(context, src.evidence("logger_initializer", factory))
	}
	typ := src.text(field.ChildByFieldName("type"))
	owner := src.text(factory.ChildByFieldName("object"))
	for _, simple := range []string{typ, owner} {
		if strings.Contains(simple, ".") {
			continue
		}
		imported, ok := src.importEvidence(simple)
		if !ok || imported.Span.EndByte-imported.Span.StartByte > maxExcerptBytes {
			return nil, false
		}
		context = append(context, imported)
		if owner == typ {
			break
		}
	}
	return context, true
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
