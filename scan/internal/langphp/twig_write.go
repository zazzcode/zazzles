package langphp

import (
	"html"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// twigWrite is what the reader knows about the text that an expression writes.
// Its zero value is output that was not read.
type twigWrite struct {
	text  string
	known bool // text has the exact characters
	plain bool // a string or a number, never a Twig\Markup object: autoescape escapes it
	final bool // autoescape leaves it as it is: a string in the template, raw, or an explicit escape
	clean bool // it has no markup character
	given bool // it comes from the render call as it is; a value that the template made can hold a macro result

	elements bool // any number of complete elements, or none
	loop     bool // it is the variable loop of a for
}

// twigMarkupFunctions are functions of packages whose result is finished
// markup. Without an entry such a result is not read. An entry counts only when
// the project requires the package and declares no function of that name.
var twigMarkupFunctions = map[string]struct {
	composer string // the package
	writes   twigWrite
}{
	"encore_entry_link_tags":   {"symfony/webpack-encore-bundle", twigWrite{elements: true}},
	"encore_entry_script_tags": {"symfony/webpack-encore-bundle", twigWrite{elements: true}},
}

// twigLoopValues are the numbers and booleans of the variable loop.
// https://twig.symfony.com/doc/3.x/tags/for.html#the-loop-variable
var twigLoopValues = []string{"index", "index0", "revindex", "revindex0", "length", "first", "last"}

const twigMarkupCharacters = `<>&"'`

// twigStrategy resolves the strategy "name", which goes by the file name.
func twigStrategy(autoescape, file string) string {
	if autoescape == "name" && strings.HasSuffix(file, ".html.twig") {
		return "html"
	}
	return autoescape
}

// twigPlainValue reports a value that is a string or a number: a literal or a
// value of the request or the storage. Each alternative of it must be read: code
// that was not read can return a Twig\Markup object, and a session can store one.
func twigPlainValue(v phpValue) bool {
	return !v.unread && !v.unreadPart && len(v.gaps) == 0 && (v.constant || len(v.deps) > 0) && !slices.ContainsFunc(v.deps, func(d phpDep) bool {
		return d.protection == "unknown" || strings.HasPrefix(d.dep.StorageKey, "php-session:")
	})
}

// twigValueWrite is what a value of the render call writes.
func twigValueWrite(v phpValue) twigWrite {
	return twigWrite{plain: twigPlainValue(v), given: true}
}

// twigLiterals reads the strings that a render call writes directly in its
// array. A part without a literal key can replace any name before it.
func (f *phpFlow) twigLiterals(call *sitter.Node, index int) map[string]twigWrite {
	out := map[string]twigWrite{}
	args := phpArgs(call)
	if index >= len(args) || args[index].Kind() != "array_creation_expression" {
		return out
	}
	parts, _ := f.arrayParts(args[index])
	for _, part := range parts {
		text, ok := phpStringLiteral(f.module, part.Value)
		switch {
		case part.Spread || part.Name == "" || strings.Contains(part.Name, `\`):
			clear(out)
		case ok && !strings.Contains(text, `\`):
			out[part.Name] = twigWrite{text: text, known: true, plain: true}
		default:
			delete(out, part.Name)
		}
	}
	return out
}

// twigCombined is a value built from others: a branch, a list or a filter
// result. A part that is written without autoescaping must have no markup.
func twigCombined(parts ...twigResult) twigWrite {
	out := twigWrite{plain: true, clean: len(parts) > 0}
	for _, part := range parts {
		w := part.write
		out.plain = out.plain && w.plain && (!w.final || w.clean)
		out.clean = out.clean && w.clean
	}
	return out
}

// callWrite is what a filter or a function writes. Only the operations here
// are known. r is the result that the value reader gives for the call.
func (t *twigScope) callWrite(node *twigNode, args []twigResult, r twigResult) twigWrite {
	if _, project := t.flow.twigExtensions()[node.kind+":"+node.text]; project {
		return twigWrite{plain: r.mode == "" && twigPlainValue(r.value)}
	}
	if declared := t.flow.set.twigDeclared(); declared[node.kind+":"+node.text] || declared[node.kind+":"] {
		return twigWrite{}
	}
	if node.kind == "function" && t.imported {
		return twigWrite{} // it can be a macro of that name
	}
	combined := twigCombined(args...)
	combined.clean = false
	if f, ok := twigMarkupFunctions[node.text]; ok && node.kind == "function" && t.flow.symfony.requires[f.composer] != nil {
		return f.writes
	}
	switch node.kind + " " + node.text {
	case "filter raw":
		if len(args) == 1 {
			w := args[0].write
			w.final = true
			return w
		}
	case "filter e", "filter escape":
		// An explicit escape also escapes a Twig\Markup object.
		if len(args) <= 2 && r.mode != "unknown" {
			w := args[0].write
			return twigWrite{text: html.EscapeString(w.text), known: w.known && r.mode == "html", plain: true, final: true, clean: true}
		}
	case "filter date", "filter length", "filter number_format", "filter url_encode",
		"function path", "function url", "function asset", "function absolute_url", "function csrf_token", "function date":
		return twigWrite{plain: true} // always a string or a number
	case "filter first", "filter last", "filter slice", "filter reverse", "filter sort":
		combined.given = args[0].write.given // the values of the list, or a part of a string
		return combined
	case "filter upper", "filter lower", "filter capitalize", "filter title", "filter trim", "filter default", "filter join",
		"filter replace", "filter striptags", "filter trans", "filter nl2br", "filter u", "function range":
		return combined
	}
	return twigWrite{}
}
