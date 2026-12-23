package langjs

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func parameterNames(fn *sitter.Node, src []byte) []string {
	out := []string{}
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		return out
	}
	for i := uint(0); i < params.NamedChildCount(); i++ {
		p := params.NamedChild(i)
		if p.Kind() == "required_parameter" || p.Kind() == "optional_parameter" {
			p = p.ChildByFieldName("pattern")
		}
		if p != nil && p.Kind() == "identifier" {
			out = append(out, p.Utf8Text(src))
		} else {
			out = append(out, "")
		}
	}
	return out
}

// readsInput reports whether an expression holds one of the names. Of a request it takes only
// the fields of the record; the parameter of a function entry is no known request, so there
// job.payload.name is a member as any other.
func (s *moduleSet) readsInput(n *sitter.Node, src []byte, names map[string]bool) bool {
	if n == nil {
		return false
	}
	if n.Kind() == "identifier" {
		return names[n.Utf8Text(src)]
	}
	if n.Kind() == "member_expression" && !s.anyMember {
		text := n.Utf8Text(src)
		// A request's different fields are separate dependencies. Whole-body access
		// remains relevant, while a password-only operation cannot validate email.
		for name := range names {
			if strings.HasPrefix(text, name+".body.") || strings.HasPrefix(text, name+".payload.") || strings.HasPrefix(text, name+".query.") {
				for _, field := range s.contextFields {
					if text == name+".body."+field || text == name+".query."+field || text == name+".payload."+field || strings.HasPrefix(text, name+".body."+field+".") {
						return true
					}
				}
				return false
			}
		}
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if s.readsInput(n.NamedChild(i), src, names) {
			return true
		}
	}
	return false
}

func (s *moduleSet) inputHelpers(m *sourceModule, n *sitter.Node, out *[]analysis.Evidence, seen map[string]bool, depth int, names map[string]bool) {
	if n == nil {
		return
	}
	// Propagate simple local aliases for context selection, never as a safety fact.
	var aliases func(*sitter.Node)
	aliases = func(node *sitter.Node) {
		if node.Kind() == "variable_declarator" {
			id := node.ChildByFieldName("name")
			v := node.ChildByFieldName("value")
			if id != nil && id.Kind() == "identifier" && s.readsInput(v, m.src, names) {
				names[id.Utf8Text(m.src)] = true
			}
		}
		for i := uint(0); i < node.NamedChildCount(); i++ {
			aliases(node.NamedChild(i))
		}
	}
	aliases(n)
	walkCalls(n, func(call *sitter.Node) {
		args := call.ChildByFieldName("arguments")
		fn := call.ChildByFieldName("function")
		if args == nil || fn == nil || !s.readsInput(args, m.src, names) {
			return
		}
		if predicate := inputPredicateEvidence(m, call); len(predicate) > 0 {
			*out = append(*out, predicate...)
			return
		}
		target, helper := s.resolveCall(m, call)
		if target == nil || helper == nil {
			return
		}
		key := fmt.Sprintf("%s:%d", target.file, helper.StartByte())
		if seen[key] {
			return
		}
		if depth >= 3 || len(seen) >= 24 {
			s.contextLimits = append(s.contextLimits, analysis.Gap{Kind: "helper_context_limit", Detail: "checked-input helper expansion reached its depth/count limit", At: parse.Span(target.file, helper)})
			return
		}
		seen[key] = true
		*out = append(*out, target.evidence("helper_definition", helper))
		bound := map[string]bool{}
		params := parameterNames(helper, target.src)
		for i := uint(0); i < args.NamedChildCount() && int(i) < len(params); i++ {
			arg := args.NamedChild(i)
			if isFunction(arg) {
				continue
			}
			if s.readsInput(arg, m.src, names) && params[i] != "" {
				bound[params[i]] = true
			}
		}
		// Callback definitions are supplied, but their Boolean/side-effect result is
		// not a continuation of the original input string into every downstream call.
		if len(bound) > 0 {
			s.inputHelpers(target, helper, out, seen, depth+1, bound)
		}
	})
}
