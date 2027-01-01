package langjs

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

type documentOutput struct {
	complete bool
	content  []analysis.Evidence
	guards   []analysis.Evidence
}

// renderedDocumentation follows the operand and the adapter that actually
// serves it. The shared Swagger initializer is ambiguous with multiple
// setup/generateHTML calls or a source-visible request override.
func (s *moduleSet) renderedDocumentation(m *sourceModule, op exposureOp) documentOutput {
	serve, access, ok := s.documentationMount(m, op)
	if !ok {
		return documentOutput{}
	}
	args := namedArgs(op.at.ChildByFieldName("arguments"))
	if len(args) != 1 {
		return documentOutput{}
	}
	root, chain := documentOperand(m, args[0], 0)
	if root == nil {
		return documentOutput{}
	}
	v := documentOutput{guards: access}
	if root.Kind() == "object" {
		v.content, v.complete = s.inlineDocumentation(m, root)
	} else {
		v.content, v.complete = s.fileDocumentation(m, root)
	}
	if !v.complete {
		return v
	}
	v.content = append(v.content, chain...)
	output := m.evidence(analysis.DocumentContentEvidence, serve)
	output.ModelText = "The verified renderer serves this document in the generated client initializer from the same route."
	v.content = append(v.content, output)
	return v
}

func (s *moduleSet) documentationMount(m *sourceModule, op exposureOp) (*sitter.Node, []analysis.Evidence, bool) {
	args := namedArgs(op.sink.call.ChildByFieldName("arguments"))
	if op.sink.route != nil {
		args = append([]*sitter.Node{op.sink.path}, args...)
	}
	if len(args) < 3 || op.sink.receiver == nil {
		return nil, nil, false
	}
	route, literal := stringLiteral(args[0], m.src)
	if !literal {
		return nil, nil, false
	}
	if !s.documentationInitializerUnambiguous() {
		return nil, nil, false
	}
	root := op.at.ChildByFieldName("function").ChildByFieldName("object")
	if root == nil || !contractBindingStable(m, root.Utf8Text(m.src)) {
		return nil, nil, false
	}
	for i, arg := range args[1:] {
		if sameNode(arg, op.at) {
			break
		}
		if arg.Kind() != "member_expression" || memberName(m, arg) != "serve" {
			continue
		}
		receiver := arg.ChildByFieldName("object")
		if receiver == nil || receiver.Kind() != "identifier" || receiver.Utf8Text(m.src) != root.Utf8Text(m.src) {
			continue
		}
		access := s.expressAccessForNodes(m, op.sink.call, op.sink.receiver.Utf8Text(m.src), route, nil, 0, 0, append(s.stagesBefore(m, op.sink, op.sink.first), valuesIn(m, args[1:1+i])...))
		switch access.Authentication {
		case analysis.AccessNone:
			return arg, nil, true
		case analysis.AccessRequired:
			return arg, access.Sources, len(access.Sources) > 0
		default:
			return nil, nil, false
		}
	}
	return nil, nil, false
}

func (s *moduleSet) documentationInitializerUnambiguous() bool {
	if s.swaggerInitializerScope != nil {
		return *s.swaggerInitializerScope
	}
	count, override := 0, false
	for _, m := range s.modules {
		walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
			if libraryCall(m, call, "swagger-ui-express", "setup") ||
				libraryCall(m, call, "swagger-ui-express", "generateHTML") {
				count++
			}
		})
		if strings.Contains(string(m.src), "swaggerDoc") {
			override = override || writesDocumentOverride(m)
		}
	}
	ok := count == 1 && !override
	s.swaggerInitializerScope = &ok
	return ok
}

func writesDocumentOverride(m *sourceModule) bool {
	var walk func(*sitter.Node) bool
	walk = func(n *sitter.Node) bool {
		switch n.Kind() {
		case "assignment_expression", "augmented_assignment_expression":
			if left := n.ChildByFieldName("left"); left != nil &&
				(memberName(m, left) == "swaggerDoc" || left.Kind() == "subscript_expression" && strings.Contains(left.Utf8Text(m.src), "swaggerDoc")) {
				return true
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if walk(n.NamedChild(i)) {
				return true
			}
		}
		return false
	}
	return walk(m.tree.RootNode())
}

// documentOperand preserves the alias chain with only binding evidence. It
// does not copy inline document values into the provider's context.
func documentOperand(m *sourceModule, n *sitter.Node, depth int) (*sitter.Node, []analysis.Evidence) {
	n = unwrapTS(n)
	if n == nil || depth > 6 {
		return nil, nil
	}
	if n.Kind() != "identifier" {
		return n, nil
	}
	name := n.Utf8Text(m.src)
	if !singleDocumentUse(m, name, n) {
		return nil, nil
	}
	init := localConstBefore(m, n)
	if init == nil && !shadowed(n, name, m.src) {
		init = topVariable(m, name)
	}
	root, evidence := documentOperand(m, init, depth+1)
	if root == nil {
		return nil, nil
	}
	e := m.evidence(analysis.DocumentContentEvidence, n)
	e.ModelText = "Verified document operand binding " + name + "."
	return root, append(evidence, e)
}

// A document alias can have no other readers, escapes or mutations on the
// proven chain. This allows a straight line of local immutable aliases.
func singleDocumentUse(m *sourceModule, name string, allowed *sitter.Node) bool {
	if m.bindingWrites().assigned[name] || m.bindingWrites().written[name] {
		return false
	}
	var visit func(*sitter.Node) bool
	visit = func(n *sitter.Node) bool {
		switch n.Kind() {
		case "identifier", "shorthand_property_identifier":
			if n.Utf8Text(m.src) == name && !sameNode(n, allowed) {
				parent := n.Parent()
				if parent == nil || parent.Kind() != "variable_declarator" || !sameNode(n, parent.ChildByFieldName("name")) {
					return false
				}
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if !visit(n.NamedChild(i)) {
				return false
			}
		}
		return true
	}
	return visit(m.tree.RootNode())
}

func (s *moduleSet) fileDocumentation(m *sourceModule, parser *sitter.Node) ([]analysis.Evidence, bool) {
	if parser.Kind() != "call_expression" {
		return nil, false
	}
	parserArgs := namedArgs(parser.ChildByFieldName("arguments"))
	fn := parser.ChildByFieldName("function")
	if len(parserArgs) != 1 || fn == nil {
		return nil, false
	}
	root := fn.ChildByFieldName("object")
	jsonParser := root != nil && root.Kind() == "identifier" && root.Utf8Text(m.src) == analysispacks.JSJSON &&
		memberName(m, fn) == "parse" && topVariable(m, analysispacks.JSJSON) == nil && !shadowed(parser, analysispacks.JSJSON, m.src) && !bindingReassigned(m, analysispacks.JSJSON)
	yamlParser := libraryCall(m, parser, "js-yaml", "load") || libraryCall(m, parser, "js-yaml", "safeLoad") || libraryCall(m, parser, "yaml", "parse")
	if !jsonParser && !yamlParser {
		return nil, false
	}
	read, chain := documentOperand(m, parserArgs[0], 0)
	if read == nil || read.Kind() != "call_expression" {
		return nil, false
	}
	readFn, readArgs := read.ChildByFieldName("function"), namedArgs(read.ChildByFieldName("arguments"))
	if readFn == nil || len(readArgs) != 2 {
		return nil, false
	}
	binding, ok := fsMember(m, read, readFn)
	encoding, encodingKnown := stringLiteral(readArgs[1], m.src)
	row, _ := analysispacks.NodeFSCalls.Get(binding.op)
	if !ok || row.Content != analysispacks.NodeFSContentReturned || binding.promises || !encodingKnown ||
		(encoding != "utf8" && encoding != "utf-8") {
		return nil, false
	}
	file, literal := completeArtifactPath(m, readArgs[0])
	if !literal || path.IsAbs(file) {
		return nil, false
	}
	raw, found := s.texts().ReadBounded(file, maxDisclosureArtifactBytes)
	if !found || len(raw.Text) > maxDisclosureArtifactBytes || jsonParser && !json.Valid([]byte(raw.Text)) {
		return nil, false
	}
	node := artifactMapping(raw.Text)
	version := artifactField(node, "openapi")
	format := "OpenAPI"
	if version == nil {
		version, format = artifactField(node, "swagger"), "Swagger"
	}
	if version == nil || (format == "OpenAPI" && !strings.HasPrefix(version.Value, "3.")) ||
		(format == "Swagger" && version.Value != "2.0") || artifactField(node, "info") == nil || artifactField(node, "paths") == nil {
		return nil, false
	}
	profile := documentProfile{}
	if !profile.walkYAML(node, "", 0) {
		return nil, false
	}
	e := raw
	e.Kind, e.Text = analysis.DocumentContentEvidence, ""
	e.ModelText = fmt.Sprintf("%s declaration from the resolved file with info and paths; %s", format, profile.summary())
	content := append(chain, m.evidence(analysis.DocumentContentEvidence, read), e)
	if profile.sensitive != "" {
		witness := e
		witness.Kind, witness.ModelText = analysis.DocumentSensitiveEvidence, profile.sensitive
		if profile.line > 0 {
			// Narrow to the whole original scalar line while omitting its value.
			lines := strings.SplitAfter(raw.Text, "\n")
			start := 0
			for i := 0; i < profile.line-1 && i < len(lines); i++ {
				start += len(lines[i])
			}
			witness.Span.StartByte, witness.Span.StartLine = start, profile.line
		}
		content = append(content, witness)
	}
	return content, true
}
