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
	brackets := f.wholeParameters()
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
		container, key := loggedKey(d, brackets)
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
			state, call = f.set.logContent(d, brackets)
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

func requestKey(d analysis.Dependency) (string, string) { return loggedKey(d, false) }

// wholeParameters reports an entry whose parameters are sources as a whole: a route that is
// known by its shape only, or a function that nobody calls, also while the search for such
// functions has no entry yet. The reads after a parameter say there what is logged, so a
// read in brackets counts like one after a dot.
func (f *flow) wholeParameters() bool {
	if f.outside != nil && f.outside.all || f.entry.Kind == analysis.FunctionEntryKind {
		return true
	}
	return f.entry.HTTP != nil && f.entry.HTTP.Framework == generalFramework
}

// loggedKey is requestKey, with the reads in brackets when brackets is set.
func loggedKey(d analysis.Dependency, brackets bool) (string, string) {
	text := d.Source.Text
	container, key := "", ""
	if identifierText.MatchString(text) {
		names := namesRead(text, d.Transfers, brackets)
		for i, name := range names[:min(2, len(names))] {
			if requestContainers[name] {
				container = name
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

// namesRead returns the names that the reads after a parameter select: ctx.query.password,
// c.req.query('password') and, with brackets, ctx.query["password"]. Without such a read it
// is the name of the parameter itself. Below a parameter that is itself named like a
// container, only a dot counts: body.headers["cookie"] is a field of the body, no header.
func namesRead(parameter string, transfers []analysis.Evidence, brackets bool) []string {
	brackets = brackets && !requestContainers[parameter]
	var names []string
	read := parameter
	for _, t := range transfers {
		rest, ok := strings.CutPrefix(t.Text, read)
		if !ok || t.Kind != "property_read" && t.Kind != "request_call" {
			break
		}
		if strings.HasPrefix(rest, ".") {
			names = append(names, keyToken.FindAllString(rest, -1)...)
		} else if m := namedRead.FindStringSubmatch(rest); brackets && t.Kind == "property_read" && m != nil {
			names = append(names, m[1]+m[2]+m[3]+m[4])
		} else {
			break
		}
		read = t.Text
	}
	if names == nil {
		return []string{parameter}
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
// With brackets, value["length"] is a length like value.length.
func (s *moduleSet) logContent(d analysis.Dependency, brackets bool) (string, string) {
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
		if nonContentNode(n, m.src) || brackets && lengthInBrackets(n, m.src) {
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

func lengthInBrackets(n *sitter.Node, src []byte) bool {
	key, _ := stringLiteral(n.ChildByFieldName("index"), src)
	return n.Kind() == "subscript_expression" && key == "length"
}

func nonContentNode(n *sitter.Node, src []byte) bool {
	switch n.Kind() {
	case "member_expression":
		p := n.ChildByFieldName("property")
		return p != nil && p.Utf8Text(src) == "length"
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
