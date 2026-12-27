package langpy

import (
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Read tags in source order. A comment cannot introduce a live directive
// or field, and emitted text is markup, never another template expression.
var jinjaToken = regexp.MustCompile(`(?s)\{(?:\{.*?\}\}|%.*?%\}|#.*?#\})`)

// jinjaArguments keeps render() as a value until it reaches a response.
// Reuse the arguments already evaluated by the caller. Substitution can
// escape one of them and write another one unchanged.
func (f *pythonFlow) jinjaArguments(call *sitter.Node, page, all pythonValue, values []pythonValue, keys []*sitter.Node, named []pythonValue) pythonValue {
	if len(all.deps) == 0 {
		return all
	}
	unknown := func(detail string) pythonValue {
		v := pyProtect(all, "unknown")
		v.gaps = append(slices.Clone(v.gaps), f.gap("template_output_unresolved", detail, call))
		return v
	}
	if !page.constant || page.unknown || page.unreadText || page.built || page.unnamed != nil || len(page.choices) > 0 || len(page.gaps) > 0 {
		return unknown("Jinja template text is not resolved")
	}
	if page.templateEscape == "unknown" {
		return unknown("Jinja constructor options are not resolved")
	}
	// The Python literal reader keeps source spelling. An escape can hide
	// either a delimiter or markup. Keep every possible input in that case.
	if strings.Contains(page.literal, "\\") {
		return unknown("The template contains Python escapes. Check the page text after Python reads it.")
	}
	locals := map[string]pythonValue{}
	for _, value := range values {
		if value.partialFields || value.unreadText || value.fields == nil && len(value.deps) > 0 {
			return unknown("Jinja render mapping is not resolved")
		}
		for key, v := range value.fields {
			locals[key] = v
		}
	}
	for i, node := range keys {
		locals[pyText(f.module, node.Parent().ChildByFieldName("name"))] = named[i]
	}
	var markup parse.RenderedHTML
	var stack []bool
	auto := page.templateEscape == "encoded"
	var out pythonValue
	var unresolved string
	const limit = 128
	cursor, count := 0, 0
	trim := false
	tokens := jinjaToken.FindAllStringIndex(page.literal, 2*limit+1)
	if len(tokens) > 2*limit {
		return unknown("Jinja template tag limit reached")
	}
	for _, token := range tokens {
		before, tag := page.literal[cursor:token[0]], page.literal[token[0]:token[1]]
		if trim {
			before = strings.TrimLeft(before, " \t\r\n")
		}
		if tag[2] == '-' {
			before = strings.TrimRight(before, " \t\r\n")
		}
		markup.Literal(before)
		trim = tag[len(tag)-3] == '-'
		cursor = token[1]
		command := tag[2 : len(tag)-2]
		switch tag[1] {
		case '#':
			continue
		case '%':
			switch directive := jinjaDirective(command); directive {
			case "autoescape true", "autoescape false":
				stack = append(stack, auto)
				auto = directive == "autoescape true"
			case "endautoescape":
				if len(stack) == 0 {
					return unknown("Jinja autoescape block is unmatched")
				}
				auto = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
			default:
				return unknown("Jinja block may change the render bindings")
			}
			continue
		}
		count++
		if count > limit {
			return unknown("Jinja render output limit reached")
		}
		parts := strings.Split(pyTagCommand(command), "|")
		field := strings.TrimSpace(parts[0])
		path := strings.Split(field, ".")
		v, ok := locals[path[0]]
		if !parse.SimpleTemplateField.MatchString(field) || !ok {
			unresolved = "A page field could not be matched to the render data."
			markup.Field("", false, false)
			continue
		}
		for _, key := range path[1:] {
			if v.partialFields || v.unreadText || v.unknown || len(v.gaps) != 0 {
				return unknown("A page field may come from more than one dictionary entry.")
			}
			v = f.projectValue(v, key, call)
		}
		gaps := len(v.gaps)
		v, escapes := f.jinjaFilters(call, parts[1:], v, auto, false)
		if len(v.gaps) > gaps {
			unresolved = "Jinja filter may use other render inputs"
		}
		prefix, placed := markup.Prefix()
		known := v.constant && !v.unknown && !v.unreadText && !v.built && v.unnamed == nil && len(v.deps) == 0 && len(v.choices) == 0 && len(v.gaps) == 0 && !strings.Contains(v.literal, "\\")
		markup.Field(v.literal, known, escapes)
		if len(v.deps) == 0 {
			continue
		}
		if !placed {
			unresolved = "Earlier output may change where this field appears. Check the page content before this field."
			if escapes {
				v = pyProtect(v, "unknown")
			}
		} else {
			context := parse.HTMLOutputContext(prefix)
			v.deps = slices.Clone(v.deps)
			for i := range v.deps {
				v.deps[i].dep.OutputContext = context
			}
		}
		out = pyCombine(out, v)
	}
	if len(stack) > 0 {
		return unknown("Jinja autoescape block is unmatched")
	}
	if unresolved != "" {
		return pyCombine(out, unknown(unresolved))
	}
	if len(out.deps) == 0 {
		return unknown("No Jinja output could be linked to the render data")
	}
	return out
}
