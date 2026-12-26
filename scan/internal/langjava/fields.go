package langjava

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Every field can shadow a type. Duplicate and unsupported fields retain
// their name even when neither form of receiver is available.
type classFields map[string]fieldInfo

type fieldInfo struct {
	logger   *sitter.Node
	instance *sitter.Node
	typ      string
}

func indexFields(c *class) classFields {
	fields := make(classFields)
	type candidate struct {
		name, namespace string
		decl            *sitter.Node
	}
	var loggers []candidate
	for _, field := range parse.Children(c.node.ChildByFieldName("body")) {
		if field.Kind() != "field_declaration" {
			continue
		}
		typ := c.resolve(c.src.text(field.ChildByFieldName("type")))
		final := hasModifier(field, "final")
		namespace, logger := strings.CutSuffix(typ, ".Logger")
		instance := final && typ != "" && !hasModifier(field, "static") && !c.src.declaresType(typ)
		for _, decl := range parse.Children(field) {
			if decl.Kind() != "variable_declarator" {
				continue
			}
			name := c.src.text(decl.ChildByFieldName("name"))
			_, duplicate := fields[name]
			var info fieldInfo
			if !duplicate && final && decl.ChildByFieldName("dimensions") == nil {
				if instance {
					info.instance, info.typ = field, typ
				}
				if logger && namespace != "" {
					info.logger = decl
					loggers = append(loggers, candidate{name, namespace, decl})
				}
			}
			fields[name] = info
		}
	}
	// A later declaration can still hide an earlier factory receiver.
	for _, item := range loggers {
		info := fields[item.name]
		if info.logger != nil && !loggerFactory(c, item.decl.ChildByFieldName("value"), item.namespace, fields) {
			info.logger = nil
			fields[item.name] = info
		}
	}
	return fields
}

// Bind the declared interface only. The initializer and runtime provider
// cannot be inferred from the method name or from an absent local binding.
func (f *invocation) fieldBinding(m *method, call *sitter.Node, qualified string) ([]analysis.Evidence, bool) {
	c := m.class
	s := c.src
	receiver := call.ChildByFieldName("object")
	if receiver == nil || call.ChildByFieldName("type_arguments") != nil || c.inherited || s.wildcardImport || s.unicodeEscape {
		return nil, false
	}
	member := f.receiverField(s, receiver)
	field := member.instance
	if field == nil || member.typ != qualified || hasModifier(m.node, "static") {
		return nil, false
	}
	name := call.ChildByFieldName("name")
	if field.EndByte()-field.StartByte() > maxExcerptBytes || name.EndByte()-receiver.StartByte() > maxExcerptBytes {
		return nil, false
	}
	evidence := []analysis.Evidence{s.rangeEvidence("sink_binding", receiver, name), s.evidence("java_field", field)}
	raw := s.text(field.ChildByFieldName("type"))
	if raw != qualified {
		imported, ok := s.importEvidence(raw)
		if !ok || imported.Span.EndByte-imported.Span.StartByte > maxExcerptBytes {
			return nil, false
		}
		evidence = append(evidence, imported)
	}
	return evidence, true
}

// The straight-line prefix has no local declarations. Parameters hide an
// unqualified field, including parameters bound to fixed helper arguments.
func (f *invocation) receiverField(s *source, receiver *sitter.Node) fieldInfo {
	switch receiver.Kind() {
	case "identifier":
		id := s.text(receiver)
		if _, shadowed := f.values[id]; !shadowed {
			return f.members[id]
		}
	case "field_access":
		if obj := receiver.ChildByFieldName("object"); obj != nil && obj.Kind() == "this" {
			return f.members[s.text(receiver.ChildByFieldName("field"))]
		}
	}
	return fieldInfo{}
}
