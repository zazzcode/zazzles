package langpy

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// mapCode says what a variable, a function and a dictionary look like in Python, for the rule in parse/page_maps.go.
func (f *pythonFlow) mapCode() parse.MapCode {
	m := f.module
	return parse.MapCode{
		File:     m.file,
		Source:   m.src,
		Mention:  func(n *sitter.Node) parse.Mention { return pyMention(m, n) },
		Function: func(n *sitter.Node) bool { return n.Kind() == "function_definition" || n.Kind() == "lambda" },
		Inner:    pyInner,
		Parts:    f.dictParts,
		Method: func(n *sitter.Node) (*sitter.Node, bool) {
			for n.Parent() != nil && pyInner(n.Parent()).Id() == pyInner(n).Id() {
				n = n.Parent()
			}
			member := n.Parent()
			if member == nil || member.Kind() != "attribute" || member.ChildByFieldName("object").Id() != n.Id() {
				return nil, false
			}
			if call := member.Parent(); call != nil && call.Kind() == "call" && call.ChildByFieldName("function").Id() == member.Id() {
				return call, len(pyNamed(call.ChildByFieldName("arguments"))) > 0
			}
			return nil, false
		},
	}
}

// nameCode says what a text and a call look like, for the rule in parse/page_names.go.
func (f *pythonFlow) nameCode() parse.NameCode {
	return parse.NameCode{
		MapCode: f.mapCode(),
		Text:    func(n *sitter.Node) (string, bool) { text := pyPageText(f.module, n); return text, text != "" },
		Call: func(n *sitter.Node) (on *sitter.Node, arguments []*sitter.Node, fixed, ok bool) {
			if n.Kind() != "call" {
				return nil, nil, false, false
			}
			for _, a := range pyNamed(n.ChildByFieldName("arguments")) {
				if a.Kind() == "keyword_argument" {
					a = a.ChildByFieldName("value")
				}
				arguments = append(arguments, a)
			}
			callee := n.ChildByFieldName("function")
			if callee.Kind() == "attribute" {
				on = callee.ChildByFieldName("object")
			}
			return on, arguments, f.ofLanguage(callee, maxPageMakers), true
		},
	}
}

func pyNamed(n *sitter.Node) (out []*sitter.Node) {
	for _, c := range parse.Children(n) {
		if c.Kind() != "comment" {
			out = append(out, c)
		}
	}
	return out
}

// pyInner is the value without brackets, await, and the stars of show(**data).
func pyInner(n *sitter.Node) *sitter.Node {
	for n != nil && slices.Contains([]string{"parenthesized_expression", "await", "dictionary_splat"}, n.Kind()) && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	return n
}

func pyMention(m *pythonModule, n *sitter.Node) parse.Mention {
	p := n.Parent()
	if p == nil {
		return parse.Mention{}
	}
	is := func(field string) bool { c := p.ChildByFieldName(field); return c != nil && c.Id() == n.Id() }
	if n.Kind() != "identifier" {
		if p.Kind() == "assignment" && is("left") {
			return parse.Mention{Value: p.ChildByFieldName("right")}
		}
		return parse.Mention{}
	}
	kind := p.Kind()
	if kind == "attribute" && is("attribute") || kind == "keyword_argument" && is("name") {
		return parse.Mention{} // the name of a member or of a parameter
	}
	out := parse.Mention{Name: pyText(m, n)}
	switch {
	case kind == "assignment" && is("left"):
		out.Gives, out.Value = true, p.ChildByFieldName("right")
	case kind == "augmented_assignment" && is("left"), kind == "named_expression" && is("name"), strings.HasSuffix(kind, "_parameter") && (is("name") || p.ChildByFieldName("name") == nil), strings.HasSuffix(kind, "_pattern"), strings.HasSuffix(kind, "parameters"),
		kind == "pattern_list", kind == "as_pattern_target", (kind == "for_statement" || kind == "for_in_clause") && is("left"):
		out.Gives = true
	}
	out.Declares = out.Gives
	return out
}

// dictParts are the parts of a dictionary that the code writes: { 'q': q, **more } and dict(q=q).
func (f *pythonFlow) dictParts(n *sitter.Node) ([]parse.MapPart, bool) {
	if n == nil {
		return nil, false
	}
	parts := n
	if n.Kind() == "call" && pyText(f.module, n.ChildByFieldName("function")) == "dict" && f.ofLanguage(n.ChildByFieldName("function"), maxPageMakers) {
		parts = n.ChildByFieldName("arguments")
	} else if n.Kind() != "dictionary" {
		return nil, false
	}
	out := []parse.MapPart{}
	for _, p := range pyNamed(parts) {
		if parts != n && p.Kind() != "keyword_argument" {
			return nil, false // dict(row, q=q) has names that the code does not say
		}
		switch p.Kind() {
		case "pair":
			name, _ := pyLiteral(f.module, p.ChildByFieldName("key"))
			out = append(out, parse.MapPart{Name: name, Value: p.ChildByFieldName("value")})
		case "keyword_argument":
			out = append(out, parse.MapPart{Name: pyText(f.module, p.ChildByFieldName("name")), Value: p.ChildByFieldName("value")})
		default: // **more
			out = append(out, parse.MapPart{Value: p, Spread: true})
		}
	}
	return out, true
}
