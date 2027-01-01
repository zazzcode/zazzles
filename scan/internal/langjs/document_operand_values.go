package langjs

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

var plainName = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

// bareTemplate is a template literal that is one substitution and nothing else.
var bareTemplate = regexp.MustCompile("^`\\$\\{[^`]*\\}`$")

// operandValue is one request value that reaches the call: its names bound in
// the handler's own scope, its names bound in the function that holds the
// call, and the transfers it passed through. A name bound in one function says
// nothing about a variable of the same name in another.
type operandValue struct {
	dep       analysis.Dependency
	names     []string // bound in the handler's own scope
	callNames []string // bound in the function that holds the call
	label     string
	conv      string
}

// operandValues lists the request values with the local names they take (a
// destructured field, an assigned variable, a property read): names whose
// transfer lies in the handler's own scope, and names whose transfer lies in
// the function that holds the call.
func (s *moduleSet) operandValues(u *analysis.CandidateUse, hm *sourceModule, body *sitter.Node, sm *sourceModule, call *sitter.Node) []operandValue {
	var hfn *sitter.Node
	if body != nil {
		hfn = body.Parent()
	}
	cfn := operandFunction(call)
	var out []operandValue
	for _, d := range u.Dependencies {
		v := operandValue{dep: d}
		for _, t := range d.Transfers {
			name := ""
			switch t.Kind {
			case "field_projection":
				name = t.Text
			case "assignment":
				if left, _, ok := strings.Cut(t.Text, "="); ok {
					name = strings.TrimSpace(left)
				}
			case "property_read":
				name = t.Text
			}
			if name == "" || !(plainName.MatchString(name) || t.Kind == "property_read") {
				continue
			}
			// A field read starts the value itself: names bound before it hold
			// the object the value is read from, not the value.
			if t.Kind == "field_projection" || t.Kind == "property_read" {
				v.names, v.callNames = nil, nil
			}
			if hm != nil && hfn != nil && t.Span.File == hm.file {
				if n := parseNodeAt(hm, t.Span.StartByte, t.Span.EndByte); n != nil && sameNode(operandFunction(n), hfn) {
					v.names = append(v.names, name)
				}
			}
			if t.Span.File == sm.file {
				if n := parseNodeAt(sm, t.Span.StartByte, t.Span.EndByte); n != nil && sameNode(operandFunction(n), cfn) {
					v.callNames = append(v.callNames, name)
				}
			}
		}
		switch {
		case len(v.names) > 0:
			v.label = v.names[len(v.names)-1]
		case len(v.callNames) > 0:
			v.label = v.callNames[len(v.callNames)-1]
		default:
			v.label = d.Source.Text
		}
		v.conv = s.convertedTo(d.Transfers)
		out = append(out, v)
	}
	return out
}

// namedAtCall reports a name of the value bound in the function that holds the call.
func (v operandValue) namedAtCall(name string) bool {
	for _, n := range v.callNames {
		if n == name {
			return true
		}
	}
	return false
}

// converted reports a conversion to a primitive after the last JSON.parse on
// the value's way to the call.
func (v operandValue) converted() bool {
	return v.conv != ""
}

// convertedTo is the primitive type of the last conversion after the last
// JSON.parse on the value's way to the call: string, number, boolean or "". A
// conversion name the module imports or declares is not the native one.
func (s *moduleSet) convertedTo(ts []analysis.Evidence) string {
	typ := ""
	native := func(t analysis.Evidence, name string) bool {
		m := s.modules[t.Span.File]
		if m == nil {
			return true
		}
		_, imported := m.imports[name]
		return !imported && !declaredAtTop(m, name) && !shadowedAnywhere(m, name)
	}
	for _, t := range ts {
		text := strings.TrimSpace(t.Text)
		switch {
		case strings.HasPrefix(text, analysispacks.JSJSON+".parse("):
			typ = ""
		case strings.HasPrefix(text, analysispacks.JSNumber+"(") && native(t, analysispacks.JSNumber), strings.HasPrefix(text, analysispacks.JSParseInt+"(") && native(t, analysispacks.JSParseInt), strings.HasPrefix(text, analysispacks.JSParseFloat+"(") && native(t, analysispacks.JSParseFloat):
			typ = "number"
		case strings.HasPrefix(text, analysispacks.JSBoolean+"(") && native(t, analysispacks.JSBoolean):
			typ = "boolean"
		case t.Kind == "string_conversion", bareTemplate.MatchString(text), strings.HasPrefix(text, analysispacks.JSString+"(") && native(t, analysispacks.JSString):
			typ = "string"
		}
	}
	return typ
}

// operandCallSite finds the top-level statements of the handler body that run
// before the statement that reaches the call, that statement, and the
// handler's call that leads to the call when it is in another function. The
// anchor is the database call itself when the handler holds it (directly or in
// a callback passed in that statement), or else the resolved helper call the
// scanner followed from the handler (helper_call context). Without either the
// site is not located.
func operandCallSite(hm *sourceModule, body *sitter.Node, sm *sourceModule, call *sitter.Node, ctx []analysis.Evidence) (prior []*sitter.Node, site, siteCall *sitter.Node, located bool) {
	hfn := body.Parent()
	var target *sitter.Node
	if sm == hm && call.StartByte() >= body.StartByte() && call.EndByte() <= body.EndByte() {
		fn := operandFunction(call)
		if sameNode(fn, hfn) {
			target = call
		} else if fn != nil && fn.Parent() != nil && fn.Parent().Kind() == "arguments" && sameNode(operandFunction(fn), hfn) {
			target = call // a callback passed in the statement
		}
	}
	if target == nil {
		for _, e := range ctx {
			if e.Kind != "helper_call" || e.Span.File != hm.file {
				continue
			}
			n := parseNodeAt(hm, e.Span.StartByte, e.Span.EndByte)
			if n == nil || n.Kind() != "call_expression" || n.StartByte() < body.StartByte() || n.EndByte() > body.EndByte() || !sameNode(operandFunction(n), hfn) {
				continue
			}
			target, siteCall = n, n
			break
		}
	}
	if target == nil {
		return nil, nil, nil, false
	}
	for i := uint(0); i < body.NamedChildCount(); i++ {
		st := body.NamedChild(i)
		if st.StartByte() <= target.StartByte() && st.EndByte() >= target.EndByte() {
			return prior, st, siteCall, true
		}
		prior = append(prior, st)
	}
	return nil, nil, nil, false
}

// enclosingFunctionName is the declared name of the function, method or
// constant function that contains n.
func enclosingFunctionName(m *sourceModule, n *sitter.Node) string {
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "function_declaration", "method_definition", "generator_function_declaration":
			if id := p.ChildByFieldName("name"); id != nil {
				return id.Utf8Text(m.src)
			}
			return ""
		case "arrow_function", "function_expression", "function":
			if d := p.Parent(); d != nil && d.Kind() == "variable_declarator" {
				if id := d.ChildByFieldName("name"); id != nil && id.Kind() == "identifier" {
					return id.Utf8Text(m.src)
				}
			}
			if d := p.Parent(); d != nil && d.Kind() == "pair" {
				if k := d.ChildByFieldName("key"); k != nil {
					return k.Utf8Text(m.src)
				}
			}
			return ""
		}
	}
	return ""
}

// mentions lists the identifiers named name in n, outside nested functions.
func mentions(m *sourceModule, n *sitter.Node, name string) []*sitter.Node {
	var out []*sitter.Node
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		switch x.Kind() {
		case "arrow_function", "function_expression", "function", "function_declaration":
			return
		case "identifier", "shorthand_property_identifier":
			if x.Utf8Text(m.src) == name {
				out = append(out, x)
			}
		case "member_expression":
			if x.Utf8Text(m.src) == name {
				out = append(out, x)
				return
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return out
}

// codeText quotes n in backticks; a long quote is shortened with an
// ellipsis outside the backticks.
func codeText(m *sourceModule, n *sitter.Node) string {
	return codeTextNaming(m, n, "")
}

// codeTextNaming quotes n like codeText; when it must be shortened, it keeps
// the part around the first whole-word occurrence of name.
func codeTextNaming(m *sourceModule, n *sitter.Node, name string) string {
	t := strings.Join(strings.Fields(n.Utf8Text(m.src)), " ")
	if len(t) <= maxOperandFactCode {
		return "`" + t + "`"
	}
	start := 0
	if name != "" {
		if loc := regexp.MustCompile(`(^|[^\w$.])` + regexp.QuoteMeta(name) + `($|[^\w$])`).FindStringIndex(t); loc != nil && loc[1] > maxOperandFactCode {
			start = loc[0] - maxOperandFactCode/2
			if start < 0 {
				start = 0
			}
		}
	}
	end := start + maxOperandFactCode
	if end > len(t) {
		end = len(t)
	}
	for start > 0 && !utf8.RuneStart(t[start]) {
		start++
	}
	for end < len(t) && !utf8.RuneStart(t[end]) {
		end--
	}
	out := "`" + t[start:end] + "`"
	if start > 0 {
		out = "…" + out
	}
	if end < len(t) {
		out += "…"
	}
	return out
}

func lineOf(n *sitter.Node) string {
	return strconv.Itoa(int(n.StartPosition().Row) + 1)
}

func unwrapParens(n *sitter.Node) *sitter.Node {
	for n != nil && n.Kind() == "parenthesized_expression" && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	return n
}

// spaced is " "+s, or "" for an empty s.
func spaced(s string) string {
	if s == "" {
		return ""
	}
	return " " + s
}

// nativeCall reports a call of the named native function (Number,
// JSON.stringify) whose root name is not shadowed at the call.
func nativeCall(m *sourceModule, c *sitter.Node, name string) bool {
	if c == nil || c.Kind() != "call_expression" {
		return false
	}
	fn := c.ChildByFieldName("function")
	if fn == nil || fn.Utf8Text(m.src) != name {
		return false
	}
	root := strings.Split(name, ".")[0]
	if _, imported := m.imports[root]; imported {
		return false
	}
	return !shadowed(c, root, m.src) && !shadowedAnywhere(m, root) && !declaredAtTop(m, root)
}

// declaredAtTop reports a module-level declaration or function of name.
func declaredAtTop(m *sourceModule, name string) bool {
	root := m.tree.RootNode()
	for i := uint(0); i < root.NamedChildCount(); i++ {
		st := root.NamedChild(i)
		if st.Kind() == "export_statement" {
			if d := st.ChildByFieldName("declaration"); d != nil {
				st = d
			}
		}
		switch st.Kind() {
		case "lexical_declaration", "variable_declaration":
			for j := uint(0); j < st.NamedChildCount(); j++ {
				if d := st.NamedChild(j); d.Kind() == "variable_declarator" {
					if id := d.ChildByFieldName("name"); id != nil && id.Utf8Text(m.src) == name {
						return true
					}
				}
			}
		case "function_declaration", "class_declaration":
			if id := st.ChildByFieldName("name"); id != nil && id.Utf8Text(m.src) == name {
				return true
			}
		}
	}
	return false
}
