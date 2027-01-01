package langjs

import (
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// participationEvidence identifies the paired evidence of a per-actor
// membership check and append. The judge checks whether this is the complete
// effect and who is allowed to perform it on the selected record.
func (s *moduleSet) participationEvidence(m *sourceModule, p handlerParams, sel authzSelector, access analysis.EntryAccess) (guard, appendActor *sitter.Node) {
	if access.Authentication != analysis.AccessRequired || !sel.document || len(sel.written) != 1 ||
		nthArg(sel.call.ChildByFieldName("arguments"), 2) != nil {
		return nil, nil
	}
	doc := unwrapTS(sel.written[0])
	operator, field, value := singleUpdateOperand(m, doc)
	if operator != "$inc" && operator != "$set" {
		return nil, nil
	}
	if operator == "$inc" && (value.Kind() != "number" || value.Utf8Text(m.src) != "1") {
		return nil, nil
	}

	handler := enclosingFunction(sel.call)
	if handler == nil || handler.EndByte()-handler.StartByte() > 8192 {
		return nil, nil
	}
	receiver := sel.call.ChildByFieldName("function").ChildByFieldName("object").Utf8Text(m.src)
	walkCalls(handler.ChildByFieldName("body"), func(call *sitter.Node) {
		if guard != nil || call.StartByte() >= sel.call.StartByte() || !sameNode(enclosingFunction(call), handler) {
			return
		}
		fn := call.ChildByFieldName("function")
		if fn == nil || fn.Kind() != "member_expression" || memberName(m, fn) != analysispacks.JSIncludes {
			return
		}
		check := call.Parent()
		for check != nil && check.Kind() == "parenthesized_expression" {
			check = check.Parent()
		}
		if check == nil || check.Kind() != "if_statement" ||
			!sameNode(unwrapTS(check.ChildByFieldName("condition")), call) ||
			!returnsFromBranch(check.ChildByFieldName("consequence")) {
			return
		}
		actor := firstArg(call.ChildByFieldName("arguments"))
		if !participationPrincipal(m, p, actor, access) {
			return
		}
		member := participationList(m, call, fn.ChildByFieldName("object"), receiver, sel.pairs)
		if member == "" {
			return
		}
		walkCalls(handler.ChildByFieldName("body"), func(push *sitter.Node) {
			if appendActor != nil || push.StartByte() <= call.EndByte() || !sameNode(enclosingFunction(push), handler) {
				return
			}
			f := push.ChildByFieldName("function")
			if f == nil || f.Kind() != "member_expression" || memberName(m, f) != analysispacks.JSPush {
				return
			}
			args := push.ChildByFieldName("arguments")
			x := firstArg(args)
			if x == nil || nthArg(args, 1) != nil || x.Utf8Text(m.src) != actor.Utf8Text(m.src) {
				return
			}
			list := f.ChildByFieldName("object")
			if participationList(m, push, list, receiver, sel.pairs) != member ||
				(operator == "$set" && (field != member || list.Utf8Text(m.src) != value.Utf8Text(m.src) || push.EndByte() >= sel.call.StartByte())) ||
				(operator == "$inc" && push.StartByte() <= sel.call.EndByte()) {
				return
			}
			guard, appendActor = check, push
		})
	})
	return guard, appendActor
}

func singleUpdateOperand(m *sourceModule, n *sitter.Node) (string, string, *sitter.Node) {
	if n == nil || n.Kind() != "object" || n.NamedChildCount() != 1 {
		return "", "", nil
	}
	pair := n.NamedChild(0)
	object := pair.ChildByFieldName("value")
	if object == nil || object.Kind() != "object" || object.NamedChildCount() != 1 {
		return "", "", nil
	}
	item := object.NamedChild(0)
	v := unwrapTS(item.ChildByFieldName("value"))
	field := disclosureKey(item.ChildByFieldName("key"), m.src)
	if v == nil || field == "" {
		return "", "", nil
	}
	return disclosureKey(pair.ChildByFieldName("key"), m.src), field, v
}

func participationPrincipal(m *sourceModule, p handlerParams, actor *sitter.Node, access analysis.EntryAccess) bool {
	if verifiedClaim(m, actor, p, access) {
		return true
	}
	parts, ok := memberChain(actor, m.src)
	if !ok || len(parts) < 2 || p.request == "" {
		return false
	}
	init := localConst(m, actor, parts[0])
	if init == nil || init.Kind() != "call_expression" || init.EndByte() >= actor.StartByte() {
		return false
	}
	arg := firstArg(init.ChildByFieldName("arguments"))
	return arg != nil && arg.Utf8Text(m.src) == p.request
}

func participationList(m *sourceModule, at, list *sitter.Node, receiver string, keys map[string]*sitter.Node) string {
	if list == nil {
		return ""
	}
	if list.Kind() == "identifier" {
		list = localConst(m, at, list.Utf8Text(m.src))
	}
	parts, ok := memberChain(list, m.src)
	if !ok || len(parts) != 2 {
		return ""
	}
	read := localConst(m, at, parts[0])
	if read != nil && read.Kind() == "await_expression" {
		read = unwrapTS(read.NamedChild(0))
	}
	if read == nil || read.Kind() != "call_expression" || read.EndByte() >= at.StartByte() {
		return ""
	}
	fn := read.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "member_expression" || memberName(m, fn) != analysispacks.JSFindOne ||
		textNode(fn.ChildByFieldName("object"), m.src) != receiver {
		return ""
	}
	found := selectorFrom(m, "", "", read, firstArg(read.ChildByFieldName("arguments"))).pairs
	if len(found) != len(keys) {
		return ""
	}
	for key, value := range keys {
		if field := found[key]; field == nil || strings.TrimSpace(field.Utf8Text(m.src)) != strings.TrimSpace(value.Utf8Text(m.src)) {
			return ""
		}
	}
	return parts[1]
}

func returnsFromBranch(n *sitter.Node) bool {
	if n != nil && n.Kind() == "statement_block" && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	return n != nil && n.Kind() == "return_statement"
}

// participationIdentitySource supplies a bounded source excerpt for a
// request-to-principal helper. Its existence does not establish trust.
func (s *moduleSet) participationIdentitySource(m *sourceModule, actor *sitter.Node) []analysis.Evidence {
	parts, ok := memberChain(actor, m.src)
	if !ok || len(parts) < 2 {
		return nil
	}
	init := localConst(m, actor, parts[0])
	if init == nil || init.Kind() != "call_expression" {
		return nil
	}
	fn := init.ChildByFieldName("function")
	if fn == nil {
		return nil
	}
	if target, def := s.resolve(m, fn.Utf8Text(m.src)); target != nil && def != nil &&
		def.EndByte()-def.StartByte() <= 4096 {
		return []analysis.Evidence{target.evidence("participant_identity_source", def)}
	}
	chain, ok := memberChain(fn, m.src)
	if !ok || len(chain) != 3 || shadowed(init, chain[0], m.src) {
		return nil
	}
	imp, ok := m.imports[chain[0]]
	if !ok || imp.name != "*" {
		return nil
	}
	target, name, _ := s.namedExport(m, imp.module, chain[1], 0)
	if target == nil {
		return nil
	}
	value := topVariable(target, name)
	if value == nil || value.Kind() != "object" || value.EndByte()-value.StartByte() > 4096 ||
		property(value, chain[2], target.src) == nil {
		return nil
	}
	return []analysis.Evidence{m.evidence("participant_identity_binding", imp.declaration), target.evidence("participant_identity_source", value)}
}
