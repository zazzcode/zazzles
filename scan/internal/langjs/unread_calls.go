package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (s *moduleSet) readUnreadCalls(out *analysis.AnalysisReport) {
	// The facts of a call must not change which files the scan reads.
	defer func(before bool) { s.summaryNoLoad = before }(s.summaryNoLoad)
	s.summaryNoLoad = true
	parse.ReadUnreadCalls(out, parse.UnreadCallForms{
		Root: func(file string) *sitter.Node {
			if m := s.modules[file]; m != nil {
				return m.tree.RootNode()
			}
			return nil
		},
		Await: "await_expression",
		Later: map[string]bool{"arrow_function": true, "function_expression": true, "function": true, "generator_function": true,
			"method_definition": true, "class_body": true, "statement_block": true},
		Definition: func(file string, call *sitter.Node) *analysis.Evidence {
			d, ok := s.calledDefinition(s.modules[file], call)
			if !ok {
				return nil
			}
			return parse.DefinitionEvidence(d.m.file, d.m.hash, d.m.src, d.n)
		},
	})
}

// calledDefinition returns the statement or the member that defines the function which a call
// runs, or the class of the object when the call is one of its own methods. It follows only
// names with one definition (analysis.UnreadCall).
func (s *moduleSet) calledDefinition(m *sourceModule, call *sitter.Node) (originRef, bool) {
	d, ok := s.onlyValue(m, call.ChildByFieldName("function"), nil, 0)
	if !ok || !isFunctionNode(d.n) {
		return originRef{}, false
	}
	// A function that is a value is shown with the name that it gets.
	for p := d.n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "variable_declarator", "assignment_expression", "lexical_declaration", "variable_declaration", "expression_statement", "export_statement":
			d.n = p
			continue
		}
		break
	}
	return d, true
}

// onlyValue follows an expression, or the member fields of it, to the one value that the
// project defines for it. Unlike resolveRefs, which lists what a value can be, it gives
// nothing when a step has a second definition, a definition that is not read, or a write that
// can replace a member. A member of a constructed object is the class that defines it.
func (s *moduleSet) onlyValue(m *sourceModule, n *sitter.Node, fields []string, depth int) (originRef, bool) {
	n = unwrapTS(n)
	if n == nil || m == nil || depth > maxOriginDepth || m.tree.RootNode().HasError() {
		return originRef{}, false
	}
	var next []originRef
	switch n.Kind() {
	case "identifier", "shorthand_property_identifier":
		if len(fields) > 0 && memberWritten(m, n.Utf8Text(m.src), fields[0]) {
			return originRef{}, false
		}
		defs := s.nameDefs(m, n)
		if len(defs) != 1 || defs[0].param != nil {
			return originRef{}, false
		}
		d := defs[0]
		switch {
		case d.imp != nil:
			next = s.onlyExport(m, d.imp.module, d.imp.name, fields)
		case d.at == nil: // a function or a class
			return s.onlyValueOf(originRef{d.ref.m, d.ref.n, fields})
		case d.at.Kind() == "variable_declarator" && plainPattern(d.at.ChildByFieldName("name")):
			next = []originRef{{d.ref.m, d.ref.n, slices.Concat(d.ref.fields, fields)}}
		}
	case "member_expression", "subscript_expression":
		if key, ok := memberKey(n, m.src); ok {
			next = []originRef{{m, n.ChildByFieldName("object"), prepend(key, fields)}}
		}
	case "call_expression":
		if path, ok := moduleLoad(m, n); ok {
			next = s.onlyExport(m, path, "*", fields)
		}
	case "new_expression":
		class, ok := s.onlyValue(m, n.ChildByFieldName("constructor"), nil, depth+1)
		if !ok || len(fields) != 1 || class.n.Kind() != "class_declaration" && class.n.Kind() != "class" || !ownMethod(class, fields[0]) {
			return originRef{}, false
		}
		return class, true
	case "object":
		if len(fields) > 0 {
			v := objectMember(n, fields[0], m.src)
			if v == nil || exportedObjectWritten(m, n, fields[0]) {
				return originRef{}, false
			}
			next = []originRef{{m, v, fields[1:]}}
		}
	}
	if len(next) == 1 {
		return s.onlyValue(next[0].m, next[0].n, next[0].fields, depth+1)
	}
	if len(next) > 1 {
		return originRef{}, false
	}
	return s.onlyValueOf(originRef{m, n, fields})
}

// onlyValueOf accepts a function or a class whose name nothing assigns again.
func (s *moduleSet) onlyValueOf(r originRef) (originRef, bool) {
	if r.n == nil || len(r.fields) > 0 || !isFunctionNode(r.n) {
		return originRef{}, false
	}
	name, _ := callableName(r.m, r.n)
	return r, len(r.m.originIndex().assigned[name]) == 0
}

// onlyExport is importRefs for a module that writes this export once, wherever the write is.
func (s *moduleSet) onlyExport(m *sourceModule, path, name string, fields []string) []originRef {
	target := s.importModule(m, path)
	if target == nil {
		return nil
	}
	export := name
	if name == "*" && len(fields) > 0 {
		export = fields[0]
	}
	writes := 0
	for _, a := range target.originIndex().assignments {
		left := strings.TrimPrefix(strings.Join(strings.Fields(textNode(a.ChildByFieldName("left"), target.src)), ""), "module.")
		if left == "exports" || left == "exports."+export {
			writes++
		} else if strings.HasPrefix(left, "exports[") {
			return nil
		}
	}
	if writes > 1 {
		return nil
	}
	return s.importRefs(m, path, name, fields)
}

// plainPattern reports a name, or an object pattern that takes members by name: no default, no
// rest and no element of a list.
func plainPattern(p *sitter.Node) bool {
	if p == nil {
		return false
	}
	switch p.Kind() {
	case "identifier", "shorthand_property_identifier_pattern":
		return true
	case "pair_pattern":
		return plainPattern(p.ChildByFieldName("value"))
	case "object_pattern":
		for i := uint(0); i < p.NamedChildCount(); i++ {
			if !plainPattern(p.NamedChild(i)) {
				return false
			}
		}
		return true
	}
	return false
}

// ownMethod reports a class that defines the method of its objects itself, once, and that
// nothing shown marks or replaces.
func ownMethod(class originRef, name string) bool {
	members := classMembers(class.m, class.n.ChildByFieldName("body"), name)
	if len(members) != 1 || !isFunctionNode(members[0].n) || decorated(class.n) || memberWritten(class.m, textNode(class.n.ChildByFieldName("name"), class.m.src)+".prototype", name) {
		return false
	}
	method := members[0].n
	if method.Kind() != "method_definition" {
		method = method.Parent()
	}
	if before := method.PrevNamedSibling(); before != nil && before.Kind() == "decorator" {
		return false
	}
	for i := uint(0); i < method.ChildCount(); i++ {
		switch method.Child(i).Kind() {
		case "static", "get", "set", "decorator":
			return false
		}
	}
	return true
}
