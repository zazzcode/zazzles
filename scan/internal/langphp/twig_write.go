package langphp

import (
	"html"
	"strings"
)

// twigWrite is what the reader knows about the text that an expression writes.
// Its zero value is output that was not read.
type twigWrite struct {
	text  string
	known bool // text has the exact characters
	plain bool // a string or a number, never a Twig\Markup object: autoescape escapes it
	final bool // autoescape leaves it as it is: a string in the template, raw, or an explicit escape
	clean bool // it has no markup character

	elements bool // any number of complete elements, or none
	loop     bool // it is the variable loop of a for
	app      bool // it is the variable app of Symfony, or a part of it
}

// twigMarkupFunctions are functions of packages whose result is finished
// markup. Without an entry such a result is not read. An entry counts only when
// the project requires the package and declares no function of that name. The
// general way to state such facts is proposed in pull request #850 (issue #849),
// and this table is what it replaces. A checked row would also decide path and
// url, which callWrite counts as text although Twig can leave them unescaped.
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
	if node.kind == "function" && t.imported {
		return twigWrite{} // it can be a macro of that name
	}
	declared := t.flow.set.twigDeclared()
	name, any := declared[node.kind+":"+node.text], declared[node.kind+":"]
	if e, project := t.flow.twigExtensions()[node.kind+":"+node.text]; project {
		return twigWrite{plain: e.plain && name == 1 && any == 0 && t.extensionText(e, args)}
	}
	if name+any > 0 {
		return twigWrite{}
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
	case "filter first", "filter last", "filter slice", "filter reverse", "filter sort",
		"filter upper", "filter lower", "filter capitalize", "filter title", "filter trim", "filter default", "filter join", "filter replace",
		"filter striptags", "filter trans", "filter nl2br", "filter u", "function range":
		return combined
	}
	return twigWrite{}
}
