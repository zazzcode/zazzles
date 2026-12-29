package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func (f *flow) eval(n *sitter.Node) value {
	v := f.evalNode(n)
	if v.routeResponse && n != nil {
		switch n.Kind() {
		case "identifier", "parenthesized_expression", "assignment_expression":
		default:
			v.routeResponse = false
		}
	}
	return v
}

func (f *flow) evalNode(n *sitter.Node) value {
	if n == nil {
		return value{}
	}
	f.work++
	if f.work > 10000 {
		gap := f.gap("work_limit", "handler expression work limit reached", n)
		if f.work == 10001 {
			f.gaps = append(f.gaps, gap)
		}
		return value{gaps: []analysis.Gap{gap}}
	}
	if x := f.outside; x != nil && x.reached != nil {
		x.note(f.module, n) // the flow comes to a dangerous call
	}
	src := f.module.src
	if f.metaNavigation(n) {
		return value{}
	}
	if v, ok := f.componentProps(n); ok {
		return v
	}
	if v, ok := f.graphqlInputValue(n); ok {
		return v
	}
	if f.client != nil {
		if v, ok := f.clientValue(n); ok {
			return v
		}
		if v, ok := f.clientJSX(n); ok {
			return v
		}
	}
	if v, ok := f.pathArchiveValue(n); ok {
		return v
	}
	if f.web != nil {
		if v, ok := f.webValue(n); ok {
			return v
		}
		if v, ok := f.serverJSX(n); ok {
			return v
		}
	}
	switch n.Kind() {
	case "this":
		if f.methodThis {
			return value{gaps: []analysis.Gap{f.gap("unknown_value", "unresolved local value: this", n)}}
		}
		return value{}
	case "identifier", "shorthand_property_identifier":
		if v, ok := f.env[n.Utf8Text(src)]; ok {
			return v
		}
		if f.parts[n.Utf8Text(src)] != "" && f.nodeFieldAvailable(n) {
			source := f.module.evidence("input_source", n)
			f.rememberInput(source)
			return value{deps: []analysis.Dependency{{Source: source, Transfers: []analysis.Evidence{}}}}
		}
		return value{configuration: f.configurationRead(f.module, n, 0), outboundLiterals: f.outboundLiteral(f.module, n),
			gaps: []analysis.Gap{f.gap("unknown_value", "unresolved local value: "+n.Utf8Text(src), n)}, routeResponse: f.responseName(n.Utf8Text(src))}
	case "member_expression", "subscript_expression":
		if v, ok := f.fromConstructor(n); ok {
			return v
		}
		partField := f.partField(n)
		if (partField != nil || isRequestField(n, src, f.request) || f.hapiPayload(n)) && f.nodeFieldAvailable(n) {
			sourceNode := n
			if partField != nil {
				sourceNode = partField
			} else if field := requestFieldNode(n, src, f.request); field != nil {
				sourceNode = field
			}
			source := f.module.evidence("input_source", sourceNode)
			f.rememberInput(source)
			v := value{deps: []analysis.Dependency{{Source: source, Transfers: []analysis.Evidence{}}}}
			// A length read directly on the field is a derived fact, not its content.
			if obj, prop := n.ChildByFieldName("object"), n.ChildByFieldName("property"); n.Kind() == "member_expression" && obj != nil && prop != nil &&
				prop.Utf8Text(src) == "length" && obj.StartByte() == sourceNode.StartByte() && obj.EndByte() == sourceNode.EndByte() {
				return f.transfer(v, "property_read", n)
			}
			return v
		}
		if v, ok := f.storedProperty(n); ok {
			return v
		}
		obj := n.ChildByFieldName("object")
		base := f.eval(obj)
		if v, ok := f.grpcProjection(n, base); ok {
			return v
		}
		v := base
		segment := "[]"
		if n.Kind() == "member_expression" {
			if prop := n.ChildByFieldName("property"); prop != nil {
				segment = prop.Utf8Text(src)
			}
		} else {
			// A keyed read of a server-owned store yields stored state (a
			// storage read with no modeled writer); the request-derived key
			// selects an entry but is not the value.
			idx := f.eval(n.ChildByFieldName("index"))
			if stored, ok := f.keyedStoreValue(n, base); ok {
				v = combine(v, stored)
			} else {
				v = combine(v, idx)
			}
		}
		if base.apiPath != "" && base.responseField != "*" {
			v.responseField = joinField(base.responseField, segment)
		}
		v.deps = fieldDeps(v.deps, segment)
		v.disclosureRows = f.disclosureProperty(n, base.disclosureRows)
		v = f.transfer(v, "property_read", n)
		v.configuration = f.configurationProjection(n, base, segment)
		v.outboundLiterals = nil
		v.configuredURL = false
		return v
	case "assignment_expression":
		left := n.ChildByFieldName("left")
		f.pollutionAssignment(n, left)
		v := f.transfer(f.eval(n.ChildByFieldName("right")), "assignment", n)
		if f.client != nil {
			text := left.Utf8Text(f.module.src)
			if (text == "window.location" || text == "window.location.href" || text == "location.href") && browserGlobal(f.module, n, strings.Split(text, ".")[0]) && !bindingReassigned(f.module, strings.Split(text, ".")[0]) {
				f.recordInterpreter(n, n.ChildByFieldName("right"), v, "redirect", text, "browser-navigation-v1", []analysis.Evidence{f.module.evidence("sink_binding", left)}, 0)
			}
		}
		if f.client != nil && f.clientAssignment(n, left, v) {
			return v
		}
		f.pageField(n, left, v)
		if left != nil && left.Kind() == "identifier" {
			f.env[left.Utf8Text(src)] = v
			if left.Utf8Text(src) == f.request {
				f.request = ""
			}
			if left.Utf8Text(src) == f.response {
				f.response = ""
			}
		} else if !f.assignLocalField(left, v) {
			f.assignStoredField(left, v)
			f.noteStoreWrite(left)
			v.gaps = append(v.gaps, f.heapWrite("heap/property assignment is not modeled", n))
		}
		return v
	case "augmented_assignment_expression":
		// a += b keeps a's prior dependencies and adds b's (string building).
		left := n.ChildByFieldName("left")
		prior := value{}
		if left != nil && left.Kind() == "identifier" {
			prior = f.env[left.Utf8Text(src)]
		} else if left != nil {
			prior = f.eval(left)
		}
		right := f.eval(n.ChildByFieldName("right"))
		v := combine(prior, right)
		if op := n.ChildByFieldName("operator"); op != nil && slices.Contains([]string{"||=", "??=", "&&="}, op.Utf8Text(src)) {
			v = f.either(prior, right, n)
		}
		v = f.transfer(v, "assignment", n)
		if f.client != nil && f.clientAssignment(n, left, v) {
			return v
		}
		f.pageField(n, left, v)
		if left != nil && left.Kind() == "identifier" {
			if _, known := f.env[left.Utf8Text(src)]; known {
				f.env[left.Utf8Text(src)] = v
			}
		} else if left != nil {
			f.assignLocalField(left, v)
			f.noteStoreWrite(left)
			v.gaps = append(v.gaps, f.heapWrite("heap/property assignment is not modeled", n))
		}
		return v
	case "update_expression":
		v := f.transfer(f.children(n), "expression", n)
		if arg := n.ChildByFieldName("argument"); arg != nil && arg.Kind() != "identifier" {
			v.gaps = append(v.gaps, f.heapWrite("heap/property update is not modeled", n))
		}
		return v
	case "unary_expression":
		v := f.transfer(f.children(n), "expression", n)
		if op := n.ChildByFieldName("operator"); op != nil && op.Utf8Text(src) == "delete" {
			v.gaps = append(v.gaps, f.heapWrite("heap/property delete is not modeled", n))
		}
		return v
	case "object":
		v, object := value{fields: map[string]value{}, pathObjectClosed: true}, new(int)
		all := true
		var spread value
		for i := uint(0); i < n.NamedChildCount(); i++ {
			p := n.NamedChild(i)
			key, child := p.ChildByFieldName("key"), p.ChildByFieldName("value")
			if key != nil && child != nil {
				field := f.eval(p)
				part := field
				part.disclosureRows = prefixDisclosureRows(field.disclosureRows, disclosureKey(key, src))
				v = combine(v, part)
				v.takeModel(value{})
				name := key.Utf8Text(src)
				if text, ok := stringLiteral(key, src); ok {
					name = text
				} else if key.Kind() == "computed_property_name" {
					all = false
					for k, old := range v.fields {
						v.fields[k] = f.either(old, originsOf(field), p) // the key can be any of them
					}
				}
				all = all && name != "__proto__" && !strings.Contains(name, "\\")
				v.fields[name] = field
				f.noteTrustedField(name, field)
			} else if p.Kind() == "method_definition" {
				all = all && p.Child(0).Kind() != "get"
				if f.outside != nil {
					f.enterClosure(p, value{})
				}
			} else if p.Kind() == "shorthand_property_identifier" {
				field := f.eval(p)
				part := field
				part.disclosureRows = prefixDisclosureRows(field.disclosureRows, p.Utf8Text(src))
				v = combine(v, part)
				v.fields[p.Utf8Text(src)] = field
			} else if p.Kind() == "spread_element" && p.NamedChildCount() == 1 {
				spread = f.eval(p.NamedChild(0))
				// `...(cond && { bio })` contributes its fields when present.
				v.allFields = all
				joined := f.join(v, spread, true, writtenHere(p.NamedChild(0)), p, 0)
				v.pathObjectClosed = v.pathObjectClosed && spread.pathObjectClosed
				v = combine(v, spread)
				v.fields, all = joined.fields, joined.allFields
			}
		}
		// A spread row keeps its columns readable beside the listed overrides.
		v.takeModel(spread)
		v.allFields, v.object = all, object
		return v
	case "template_string":
		v := f.templateString(n)
		v.outboundLiterals = f.outboundLiteral(f.module, n)
		return v
	case "new_expression":
		f.interpreterCall(n, n.ChildByFieldName("constructor"), n.ChildByFieldName("arguments"))
		if f.client != nil {
			if v, ok := f.clientConstructor(n); ok {
				return v
			}
		}
		if v, ok := f.xssConstructor(n); ok {
			return v
		}
		if v, ok := f.webResponseConstructor(n); ok {
			return v
		}
		v := f.transfer(f.children(n), "expression", n)
		if len(v.configuration) > 0 {
			v.configuredURL = f.boundURL(n)
			if !v.configuredURL {
				v.configuration = v.configuration.Transfer(f.module.evidence("configuration_transform", n), analysis.ConfiguredUnknownContent)
			}
		}
		return v
	case "call_expression":
		if f.module.awaitedCalls[n.StartByte()] {
			return f.awaited(n, f.call(n))
		}
		return f.call(n)
	case "binary_expression":
		// Same as any expression; a comparison against a credential-named property is destination evidence.
		left, right := n.ChildByFieldName("left"), n.ChildByFieldName("right")
		l, r := f.eval(left), f.eval(right)
		f.noteCredentialComparison(n, left, l, right, r)
		if v, ok := f.outboundFallback(n, left, l, r); ok {
			return v
		}
		if len(l.configuration)+len(r.configuration) > 0 {
			if op := n.ChildByFieldName("operator"); op != nil && op.Utf8Text(src) != "+" {
				state := analysis.ConfiguredUnknownContent
				if nonContentNode(n, src) {
					state = analysis.ConfiguredNonContent
				}
				v := combine(l, r)
				v.configuration = v.configuration.Transfer(f.module.evidence("configuration_transform", n), state)
				return f.transfer(v, "expression", n)
			}
		}
		v := combine(l, r)
		if op := n.ChildByFieldName("operator"); op != nil {
			switch op.Utf8Text(src) {
			case "||", "??":
				v = f.either(l, r, n)
			case "&&":
				v.fields, v.allFields, v.object = r.fields, r.allFields, r.object // a false left side has no fields
			}
		}
		return f.transfer(v, "expression", n)
	case "array":
		return f.transfer(f.members(n), "expression", n)
	case "pair":
		// Same transfer as any expression; a credential-named property records where the value goes.
		v := f.children(n)
		f.noteCredentialDestination(n, v)
		return f.transfer(v, "expression", n)
	case "arrow_function", "function_expression", "function":
		if f.client != nil && f.client.react {
			f.reactCallback(n, nil)
			return value{}
		}
		if f.outside != nil {
			f.enterClosure(n, value{})
			return value{}
		}
		f.enterQueryCallback(n)
		return value{gaps: []analysis.Gap{f.gap("unsupported_callback", "callback/closure body not traversed", n)}}
	case "string":
		return value{outboundLiterals: f.outboundLiteral(f.module, n)}
	case "number", "true", "false", "null", "undefined", "property_identifier", "type_identifier", "comment", "string_fragment", "escape_sequence":
		return value{}
	case "ternary_expression":
		if yes, known := f.registrationCondition(n.ChildByFieldName("condition")); known {
			f.context = append(f.context, f.module.evidence("conditional_test", n.ChildByFieldName("condition")))
			branch := "alternative"
			if yes {
				branch = "consequence"
			}
			return f.transfer(f.eval(n.ChildByFieldName(branch)), "conditional_value", n)
		}
		a := f.eval(n.ChildByFieldName("consequence"))
		b := f.eval(n.ChildByFieldName("alternative"))
		v := f.either(a, b, n)
		if test := n.ChildByFieldName("condition"); test != nil {
			f.joinOutboundFallback(&v, a, b, f.module.evidence(branchTruePrecondition, test), f.module.evidence(branchFalsePrecondition, test))
		}
		v.gaps = append(v.gaps, f.gap("conditional_merge", "branch feasibility is not modeled", n))
		return f.transfer(v, "conditional_value", n)
	case "await_expression":
		return f.awaited(n, f.children(n))
	default:
		return f.transfer(f.children(n), "expression", n)
	}
}

func isRequestField(n *sitter.Node, src []byte, req string) bool {
	if n.Kind() != "member_expression" && n.Kind() != "subscript_expression" {
		return false
	}
	obj := n.ChildByFieldName("object")
	prop := n.ChildByFieldName("property")
	if obj != nil && prop != nil && obj.Kind() == "identifier" && obj.Utf8Text(src) == req {
		switch prop.Utf8Text(src) {
		case "body", "query", "params", "headers", "cookies", "payload",
			"path", "url", "originalUrl", "baseUrl", "file", "files":
			return true
		}
	}
	base := n
	for base != nil && (base.Kind() == "member_expression" || base.Kind() == "subscript_expression") {
		obj := base.ChildByFieldName("object")
		if obj != nil && obj.Kind() == "member_expression" {
			root := obj.ChildByFieldName("object")
			prop := obj.ChildByFieldName("property")
			if root != nil && prop != nil && root.Kind() == "identifier" && root.Utf8Text(src) == req {
				switch prop.Utf8Text(src) {
				case "body", "query", "params", "headers", "cookies", "payload",
					"path", "url", "originalUrl", "baseUrl", "file", "files":
					return true
				}
			}
		}
		base = obj
	}
	return false
}

// members is any member of a list.
func (f *flow) members(n *sitter.Node) value {
	members := make([]value, 0, n.NamedChildCount())
	for i := uint(0); i < n.NamedChildCount(); i++ {
		members = append(members, f.eval(n.NamedChild(i)))
	}
	return f.anyOf(members, n)
}

func (f *flow) children(n *sitter.Node) value {
	v, all, object := value{}, false, (*int)(nil)
	var inner *sitter.Node // the object in ({ … }), in { … } as T and in key: { … }
	if n.Kind() == "await_expression" {
		inner = n.NamedChild(0)
	} else if n.Kind() == "pair" {
		inner = n.ChildByFieldName("value")
	} else if !sameNode(unwrapTS(n), n) {
		inner = n.NamedChild(0)
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		part := f.eval(n.NamedChild(i))
		if inner != nil && sameNode(n.NamedChild(i), inner) {
			all, object = part.allFields, part.object
		}
		v = combine(v, part)
	}
	v.allFields, v.object = all, object
	return v
}

// fixedOriginRequestPath reports a template URL `${base}/path/${x}` whose leading
// substitution is request-independent: a dependency-free local, a no-argument
// call or a process.env read. Request data then sits only in the path or query.
func (f *flow) fixedOriginRequestPath(n *sitter.Node) bool {
	n = unwrapTS(n)
	if n == nil || n.Kind() != "template_string" || n.NamedChildCount() < 2 {
		return false
	}
	first, second := n.NamedChild(0), n.NamedChild(1)
	if first.Kind() == "string_fragment" {
		// A literal scheme and host: `https://api.example.com/x/${id}`.
		text := first.Utf8Text(f.module.src)
		i := strings.Index(text, "://")
		return i > 0 && strings.Contains(text[i+3:], "/")
	}
	if first.Kind() != "template_substitution" || first.NamedChildCount() != 1 || second.Kind() != "string_fragment" || !strings.HasPrefix(second.Utf8Text(f.module.src), "/") {
		return false
	}
	base := unwrapTS(first.NamedChild(0))
	switch base.Kind() {
	case "identifier":
		v, ok := f.env[base.Utf8Text(f.module.src)]
		return ok && len(v.deps) == 0
	case "call_expression":
		args := base.ChildByFieldName("arguments")
		return args != nil && args.NamedChildCount() == 0
	case "member_expression":
		return f.environmentRead(n, base)
	}
	return false
}
