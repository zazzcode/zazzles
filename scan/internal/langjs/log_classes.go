package langjs

import (
	"regexp"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// quotedName is a key in brackets that is a fixed text, which can have any character: ["member code"].
const quotedName = `(?:\?\.)?\s*\[\s*(?:"([^"\\]+)"|'([^'\\]+)'|` + "`([^`$\\\\]+)`" + `)\s*\]`

var (
	keyToken  = regexp.MustCompile(`[\p{L}\p{N}_$-]+`)
	quotedKey = regexp.MustCompile(`^\s*` + quotedName)
	// namedRead is one read that names its field: .name, ?.name or a quotedName. A key
	// from a variable or a number names none.
	namedRead = regexp.MustCompile(`^\s*(?:\??\.\s*([\p{L}\p{N}_$]+)|` + quotedName + `)$`)
)

// classifyLogDeps turns the classified request dependencies of a logger call into
// claim gaps, with the entries of the list that found a name. Each dependency is
// judged on its own transfers.
func (f *flow) classifyLogDeps(deps []analysis.Dependency, at *sitter.Node) (out []analysis.Gap, entries []string) {
	seen := map[string]bool{}
	add := func(kind, detail string) {
		if seen[kind+"\x00"+detail] {
			return
		}
		seen[kind+"\x00"+detail] = true
		out = append(out, f.gap(kind, detail, at))
	}
	for _, d := range deps {
		if d.Source.Kind != "input_source" {
			continue
		}
		container, key := f.inputKey(d)
		class, hint, entry := parse.LogDataClass(f.sensitiveFields(), container, key)
		if class == "" {
			continue
		}
		entries = parse.AddFieldEntry(entries, entry)
		label := "request " + container
		if key != "" {
			label += " field " + key
		}
		state, call := "content", ""
		if f.set != nil {
			state, call = f.set.logContent(d)
		}
		switch {
		case state == "non_content":
			add("log_non_content_only", "only a derived non-content fact of "+label+" is logged")
		case state == "unresolved":
			add("log_transform_unresolved", label+" passes through a call whose effect on content is not modeled before logging: "+call)
		case class == "protocol_credential":
			add("log_protocol_credential", label+" carries a credential under HTTP semantics and its content is written to the log")
		case class == "container":
			add("log_request_container", "the whole "+label+" is written to the log and may include credentials or personal data")
		default:
			add("log_sensitive_field_hint", label+" has a "+hint+" field-name hint and its content is written to the log")
		}
	}
	return out, entries
}

// sensitiveFields is the list of the target; a flow without a module set uses
// the foundation list.
func (f *flow) sensitiveFields() *sensitivefields.List {
	if f.set == nil {
		return nil
	}
	return f.set.sensitiveFields
}

// requestKey returns the request container and field key of a dependency. A
// destructured binding supplies the key through its field_projection transfer.
var identifierText = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

func requestKey(d analysis.Dependency) (string, string) {
	return requestKeyAs(d, d.Source.Text)
}

// inputKey is requestKey for a parameter under the name that the caller gives it. A field
// that the function can have replaced before is not named: only the container is known.
func (f *flow) inputKey(d analysis.Dependency) (string, string) {
	parameter := f.parameterName(d.Source)
	container, key := requestKeyAs(d, parameter)
	if container == parameter {
		written := f.env[d.Source.Text].fields
		_, named := written[key]
		_, unnamed := written["[]"] // a write with a key in brackets
		if named || unnamed {
			key = ""
		}
	}
	return container, key
}

func requestKeyAs(d analysis.Dependency, parameter string) (string, string) {
	text := d.Source.Text
	container, key := "", ""
	if identifierText.MatchString(text) {
		reads := namesRead(text, d.Transfers)
		if len(reads) == 0 && requestContainers[text] {
			return text, projectedKey("", d.Transfers)
		}
		// The parameter can itself be the container: ({ headers }, reply). A container
		// that is read from it comes first: payload.headers.cookie.
		names := append([]string{parameter}, reads...)
		for _, i := range []int{1, 2, 0} {
			if i < len(names) && requestContainers[names[i]] {
				container = names[i]
				if i+1 < len(names) {
					key = names[i+1]
				}
				break
			}
		}
		return container, projectedKey(key, d.Transfers)
	}
	places := keyToken.FindAllStringIndex(text, 3)
	for i, at := range places {
		if i > 1 {
			break
		}
		// req.body.x has the container second; a destructured query.x has it first.
		if t := text[at[0]:at[1]]; requestContainers[t] {
			container = t
			if quoted := quotedKey.FindStringSubmatch(text[at[1]:]); quoted != nil {
				key = quoted[1] + quoted[2] + quoted[3]
			} else if i+1 < len(places) {
				key = text[places[i+1][0]:places[i+1][1]]
			}
			break
		}
	}
	return container, projectedKey(key, d.Transfers)
}

// parameterName is the name under which the caller passes a parameter: the property that
// a pattern takes, headers in ({ headers: h }), or the name of a plain parameter. An
// element or a rest has none, whatever the function calls it.
func (f *flow) parameterName(source analysis.Evidence) string {
	if !identifierText.MatchString(source.Text) {
		return source.Text
	}
	m := f.module
	if f.set != nil {
		m = f.set.modules[source.Span.File]
	}
	if m == nil {
		return ""
	}
	n := m.tree.RootNode().NamedDescendantForByteRange(uint(source.Span.StartByte), uint(source.Span.EndByte))
	if n == nil {
		return ""
	}
	p := n.Parent()
	if p != nil && p.Kind() == "assignment_pattern" { // a default value
		p = p.Parent()
	}
	if p != nil {
		switch p.Kind() {
		case "pair_pattern":
			key, _ := propertyKey(p.ChildByFieldName("key"), m.src)
			return key
		case "rest_pattern", "array_pattern":
			return ""
		}
	}
	return source.Text
}

// namesRead returns the names that the reads after a parameter select. A route that is
// known by its shape only has the whole parameter as its source, and the reads after it
// name the field: ctx.query.password, ctx.query["password"], c.req.query('password').
func namesRead(parameter string, transfers []analysis.Evidence) []string {
	var names []string
	read := parameter
	for _, t := range transfers {
		rest, ok := strings.CutPrefix(t.Text, read)
		if !ok {
			break
		}
		if t.Kind == "request_call" && strings.HasPrefix(rest, ".") {
			names = append(names, keyToken.FindAllString(rest, -1)...)
		} else if m := namedRead.FindStringSubmatch(rest); t.Kind == "property_read" && m != nil {
			names = append(names, m[1]+m[2]+m[3]+m[4])
		} else {
			break
		}
		read = t.Text
	}
	return names
}

// projectedKey is the key, or the field that a destructured binding takes when no read names one.
func projectedKey(key string, transfers []analysis.Evidence) string {
	if key != "" {
		return key
	}
	for _, t := range transfers {
		if t.Kind == "field_projection" {
			return t.Text
		}
	}
	return ""
}

// logContent reports whether a dependency reaches the logger as content, as a
// derived non-content fact, or through an unmodeled transformation. Once a value
// is reduced to a non-content fact, later transfers cannot restore its content.
func (s *moduleSet) logContent(d analysis.Dependency) (string, string) {
	unresolved := ""
	for _, t := range d.Transfers {
		m := s.modules[t.Span.File]
		if m == nil {
			continue
		}
		n := m.tree.RootNode().NamedDescendantForByteRange(uint(t.Span.StartByte), uint(t.Span.EndByte))
		if n == nil {
			continue
		}
		if nonContentNode(n, m.src) {
			return "non_content", ""
		}
		if t.Kind == "call_argument_dependency" && unresolved == "" && !contentPreservingCall(n, m.src) {
			unresolved = t.Text
		}
	}
	if unresolved != "" {
		return "unresolved", unresolved
	}
	return "content", ""
}

func nonContentNode(n *sitter.Node, src []byte) bool {
	switch n.Kind() {
	case "member_expression":
		p := n.ChildByFieldName("property")
		return p != nil && p.Utf8Text(src) == "length"
	case "subscript_expression":
		key, ok := stringLiteral(n.ChildByFieldName("index"), src)
		return ok && key == "length"
	case "binary_expression":
		op := n.ChildByFieldName("operator")
		if op == nil {
			return false
		}
		switch op.Utf8Text(src) {
		case "===", "!==", "==", "!=", "<", ">", "<=", ">=", "instanceof", "in":
			return true
		}
	case "unary_expression":
		op := n.ChildByFieldName("operator")
		return op != nil && (op.Utf8Text(src) == "!" || op.Utf8Text(src) == "typeof")
	case "call_expression":
		fn := n.ChildByFieldName("function")
		return fn != nil && fn.Kind() == "identifier" && fn.Utf8Text(src) == "Boolean" && !shadowed(n, "Boolean", src)
	}
	return false
}

// contentPreservingCall recognizes standard conversions that keep all or part of
// the value's text. Anything else, including replace(), may redact and stays unresolved.
func contentPreservingCall(n *sitter.Node, src []byte) bool {
	if n.Kind() != "call_expression" {
		return false
	}
	fn := n.ChildByFieldName("function")
	if fn == nil {
		return false
	}
	switch fn.Kind() {
	case "identifier":
		return fn.Utf8Text(src) == "String" && !shadowed(n, "String", src)
	case "member_expression":
		if fn.Utf8Text(src) == "JSON.stringify" && !shadowed(n, "JSON", src) {
			return true
		}
		p := fn.ChildByFieldName("property")
		if p == nil {
			return false
		}
		switch p.Utf8Text(src) {
		case "toString", "trim", "trimStart", "trimEnd", "toLowerCase", "toUpperCase", "slice", "substring", "substr", "concat", "join", "normalize", "padStart", "padEnd":
			return true
		}
	}
	return false
}
