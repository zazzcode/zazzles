package langpy

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// readPlaces are the places in a handler where code reads a name: NAME is the name, DATA another
// value of the same statement. TestNameReadPlaces fails when a kind of node of the grammar that
// can hold a read is in none of them.
var readPlaces = []struct {
	code string
	ends bool // nothing after it runs
}{
	{code: "NAME.go(DATA)"}, {code: "NAME(DATA)"}, {code: "x.go(NAME, DATA)"}, {code: "x.go(a=NAME, b=DATA)"},
	{code: "x.go(*NAME, DATA)"}, {code: "x.go(DATA, **NAME)"}, {code: "x.go(*(NAME), DATA)"}, {code: "(NAME)(DATA)"}, {code: "NAME(DATA)()"},
	{code: "a = NAME, DATA"}, {code: "a = (NAME, DATA)"}, {code: "a = [NAME, DATA]"}, {code: "a = {NAME, DATA}"}, {code: "a = [*NAME, DATA]"}, {code: "a = [(*NAME), DATA]"},
	{code: "a = {NAME: DATA}"}, {code: "a = {'k': NAME, 'd': DATA}"}, {code: "a = {'d': DATA, **NAME}"},
	{code: "a = NAME + DATA"}, {code: "a = NAME and DATA"}, {code: "a = NAME == DATA"}, {code: "a = (not NAME, DATA)"}, {code: "a = (-NAME, DATA)"},
	{code: "a = NAME if DATA else 1"}, {code: "a = DATA if NAME else 1"}, {code: "a = 1 if DATA else NAME"}, {code: "a = (b := NAME), DATA"},
	{code: "a = f'{NAME}{DATA}'"}, {code: "a = f'{DATA:>{NAME}}'"}, {code: "a = 'x' f'{NAME!r}' f'{DATA}'"},
	{code: "a = NAME[DATA]"}, {code: "a = x[NAME], DATA"}, {code: "a = x[NAME:DATA]"}, {code: "a = x[1:DATA:NAME]"},
	{code: "a = [NAME for b in DATA]"}, {code: "a = [b for b in NAME if DATA]"}, {code: "a = [b for b in DATA if NAME]"}, {code: "a = [c for b in DATA for c in NAME]"},
	{code: "a = {NAME for b in DATA}"}, {code: "a = {NAME: b for b in DATA}"}, {code: "a = {b: NAME for b in DATA}"}, {code: "a = list(NAME for b in DATA)"}, {code: "a = [NAME for NAME.x in DATA]"},
	{code: "a = lambda: (NAME, DATA)"}, {code: "a = lambda b=NAME: DATA"}, {code: "a = await NAME(DATA)"}, {code: "a = yield NAME, DATA"}, {code: "yield from NAME(DATA)"},
	{code: "NAME.x = DATA"}, {code: "NAME[1] = DATA"}, {code: "x[NAME] = DATA"}, {code: "x[NAME].y, b = DATA"}, {code: "[NAME.x, b] = DATA"}, {code: "(NAME.x, b) = DATA"}, {code: "*NAME.x, b = DATA"},
	{code: "NAME.x += DATA"}, {code: "x[NAME] += DATA"}, {code: "a += NAME + DATA"}, {code: "a = b = NAME(DATA)"},
	{code: "a: NAME = DATA"}, {code: "a: NAME.x = DATA"}, {code: "a: list[NAME] = DATA"}, {code: "a: list[NAME] | None = DATA"}, {code: "a: list[NAME].b = DATA"}, {code: "a: list[*NAME] = DATA"},
	{code: "type A = list[NAME]\na = DATA"},
	{code: "assert NAME, DATA"}, {code: "assert DATA, NAME"}, {code: "del NAME.x, x[DATA]"}, {code: "del x[NAME]\na = DATA"},
	{code: "print >>NAME, DATA"}, {code: "print DATA, NAME"}, {code: "exec 'x' in NAME, DATA"}, {code: "exec 'x' in x, NAME\na = DATA"},
	{code: "if NAME:\n    a = DATA"}, {code: "if DATA:\n    a = NAME"}, {code: "if DATA:\n    pass\nelif NAME:\n    pass"}, {code: "if DATA:\n    pass\nelse:\n    a = NAME"},
	{code: "while NAME:\n    a = DATA"}, {code: "while DATA:\n    a = NAME"}, {code: "for a in NAME:\n    b = DATA"}, {code: "for NAME.x in DATA:\n    pass"}, {code: "for *NAME.x, a in DATA:\n    pass"}, {code: "for a in DATA:\n    pass\nelse:\n    b = NAME"},
	{code: "with NAME(DATA) as a:\n    pass"}, {code: "with x(DATA) as NAME.x:\n    pass"}, {code: "with x(DATA) as (a, NAME.x):\n    pass"}, {code: "with x(DATA):\n    a = NAME"},
	{code: "try:\n    a = DATA\nexcept NAME:\n    pass"}, {code: "try:\n    a = DATA\nexcept (KeyError, NAME) as e:\n    pass"}, {code: "try:\n    a = DATA\nexcept* NAME as e:\n    pass"},
	{code: "try:\n    a = DATA\nexcept KeyError:\n    b = NAME"}, {code: "try:\n    a = DATA\nexcept* KeyError:\n    b = NAME"}, {code: "try:\n    a = DATA\nfinally:\n    b = NAME"}, {code: "try:\n    a = DATA\nexcept KeyError:\n    pass\nelse:\n    b = NAME"},
	{code: "match NAME:\n    case 1:\n        a = DATA"}, {code: "match DATA:\n    case NAME.K:\n        pass"}, {code: "match DATA:\n    case NAME(a):\n        pass"}, {code: "match DATA:\n    case str(a=NAME.K):\n        pass"},
	{code: "match DATA:\n    case {NAME.K: a}:\n        pass"}, {code: "match DATA:\n    case [NAME.K, a]:\n        pass"}, {code: "match DATA:\n    case (NAME.K, a):\n        pass"}, {code: "match DATA:\n    case 1 | NAME.K:\n        pass"},
	{code: "match DATA:\n    case NAME.K as a:\n        pass"}, {code: "match DATA:\n    case a if NAME:\n        pass"}, {code: "match DATA:\n    case a:\n        b = NAME"},
	{code: "def inner(a=NAME):\n    return DATA"}, {code: "def inner(a=NAME(DATA)):\n    pass"}, {code: "def inner(a: int = NAME, b=DATA):\n    pass"}, {code: "def inner(a: NAME, b=DATA):\n    pass"}, {code: "def inner(*a: NAME, b=DATA):\n    pass"},
	{code: "def inner(*a: *NAME, b=DATA):\n    pass"}, {code: "def inner(b=DATA) -> NAME:\n    pass"}, {code: "def inner[T: NAME](b=DATA):\n    pass"}, {code: "def inner(a={NAME: DATA}):\n    pass"}, {code: "def inner(a={'d': DATA, **NAME}):\n    pass"},
	{code: "def inner():\n    return NAME(DATA)"}, {code: "def inner():\n    return NAME(DATA)\ninner()"}, {code: "def inner():\n    def deep():\n        return NAME, DATA"}, {code: "async def inner():\n    async for a in NAME:\n        b = DATA"},
	{code: "@NAME\ndef inner(b=DATA):\n    pass"}, {code: "@NAME.x(DATA)\ndef inner():\n    pass"}, {code: "@NAME\nclass A:\n    b = DATA"},
	{code: "class A(NAME):\n    b = DATA"}, {code: "class A(x, m=NAME):\n    b = DATA"}, {code: "class A:\n    a = NAME, DATA"}, {code: "class A:\n    NAME.x = DATA"}, {code: "class A:\n    def go(self, a=NAME):\n        return DATA"}, {code: "class A:\n    def go(self):\n        return NAME(DATA)"},
	{code: "return NAME(DATA)", ends: true}, {code: "return NAME, DATA", ends: true}, {code: "raise NAME(DATA)", ends: true}, {code: "raise x(DATA) from NAME", ends: true},
}

// holdsNoRead are the other kinds of named nodes of the grammar, each with the reason.
var holdsNoRead = map[string]string{
	"module":  "around the handler",
	"integer": "text", "float": "text", "true": "text", "false": "text", "none": "text", "ellipsis": "text", "comment": "text", "line_continuation": "text",
	"string_start": "text", "string_content": "text", "string_end": "text", "escape_interpolation": "text", "escape_sequence": "text", "type_conversion": "text",
	"pass_statement": "text", "break_statement": "text", "continue_statement": "text", "keyword_separator": "text", "positional_separator": "text", "complex_pattern": "numbers",
	"import_statement": "sets names", "import_from_statement": "sets names", "future_import_statement": "sets names", "aliased_import": "sets names", "relative_import": "sets names", "import_prefix": "sets names", "wildcard_import": "sets names",
	"global_statement": "says whose a name is", "nonlocal_statement": "says whose a name is",
	"splat_pattern": "sets the name", "dictionary_splat_pattern": "sets the name of a parameter",
}

// nameMeanings are what the name can be. Only the first two have a value that is not known.
var nameMeanings = []struct {
	what, name string
	known      bool
	file       string // of the file
	parameters string // of the function around
	around     string // in the function around
	own        string // in the handler
	after      string
}{
	{what: "a parameter", name: "thing", parameters: "thing"},
	{what: "a local that is not known", name: "thing", around: "thing = os.environ['T']"},
	{what: "a constant that a call hands over", name: "thing", known: true, around: "thing = 'x'", after: "wire()\n"},
	{what: "a constant of the file", name: "thing", known: true, file: "thing = 'x'\n"},
	{what: "a local of the handler", name: "thing", known: true, parameters: "thing", own: "thing = 'x'"},
	{what: "a function of the language", name: "max", known: true},
}

// TestNameReadPlaces builds a program from each place, each meaning of the name, and a value that
// is request data or not. A name that is not known has one gap at each place that reads it, a
// known name has none, the records around the place stay, and nothing counts as protected.
func TestNameReadPlaces(t *testing.T) {
	parser, err := parse.OpenParser(python.Language())
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	covered := map[string]bool{}
	programs, failed := 0, 0
	for _, place := range readPlaces {
		coverKinds(t, parser, place.code, covered)
		for _, meaning := range nameMeanings {
			for _, data := range []string{"1", "request.args['c']"} {
				programs++
				source := readProgram(place.code, meaning.name, data, meaning.file, meaning.parameters, meaning.around, meaning.own) + meaning.after
				if problem := checkReads(t, source, meaning.name, meaning.known, place.ends); problem != "" {
					failed++
					t.Errorf("%s, %s:\n%s\n%s", meaning.what, data, place.code, problem)
				}
			}
		}
	}
	t.Logf("%d of %d programs failed", failed, programs)

	language := sitter.NewLanguage(python.Language())
	for id := range language.NodeKindCount() {
		kind := language.NodeKindForId(uint16(id))
		if !language.NodeKindIsNamed(uint16(id)) || !language.NodeKindIsVisible(uint16(id)) || kind == "ERROR" {
			continue
		}
		if reason := holdsNoRead[kind]; covered[kind] == (reason != "") {
			t.Errorf("%s: in a place that reads a name %t, and the reason why it holds none is %q", kind, covered[kind], reason)
		}
	}
}

func indent(code, by string) string {
	return by + strings.ReplaceAll(code, "\n", "\n"+by) + "\n"
}

// readProgram is a handler with a record before the place and one after it.
func readProgram(place, name, data, file, parameters, before, own string) string {
	body := strings.NewReplacer("NAME", name, "DATA", data).Replace(place)
	return "import os\nfrom flask import Flask, request\napp = Flask(__name__)\n" + file + "def wire(" + parameters + "):\n" +
		indent(cmp.Or(before, "pass"), "    ") + "    @app.get('/v0')\n    def v0(x=None):\n" + indent(cmp.Or(own, "pass"), "        ") +
		"        os.system(request.args['z'])\n        # place\n" + indent(body, "        ") + "        # end\n        return '<b>' + request.args['q']\n"
}

// checkReads says what is wrong with the report of a program.
func checkReads(t *testing.T, source, name string, known, ends bool) string {
	t.Helper()
	var want []int
	from, to := strings.Index(source, "# place"), strings.Index(source, "# end")
	for at := from; !known; {
		next := strings.Index(source[at:to], name)
		if next < 0 {
			break
		}
		want = append(want, at+next)
		at += next + len(name)
	}
	r := pythonReport(t, map[string]string{"app.py": source})
	routes, handed := 0, map[string]bool{}
	for _, c := range r.InvocationContexts {
		handed[c.EntryID] = handed[c.EntryID] || len(c.Closures) > 0
	}
	var problems []string
	for _, e := range r.Entries {
		if e.HTTP == nil {
			continue
		}
		var got []int
		for _, g := range e.Gaps {
			if g.Kind == "python_value_unresolved" && strings.HasSuffix(g.Detail, ": "+name) {
				got = append(got, g.At.StartByte)
			}
		}
		slices.Sort(got)
		if known && strings.HasSuffix(source, "wire()\n") && !handed[e.ID] {
			continue // the function without its call, where the name is open
		}
		routes++
		if !slices.Equal(got, want) {
			problems = append(problems, fmt.Sprintf("gaps that name %s at %v, want %v", name, got, want))
		}
		command, page := false, false
		for _, u := range r.Uses {
			if u.EntryID != e.ID {
				continue
			}
			command = command || u.Kind == "command_execution_candidate" && u.Sink.Span.StartByte < from
			// Nothing after a loop or a finally is certain, whatever it reads.
			page = page || u.XSS != nil && u.Sink.Span.StartByte > to && (u.XSS.Protection == "raw" || gapKind(u.Gaps, "python_loop_unresolved") || gapKind(u.Gaps, "python_finally_unresolved"))
			if u.XSS != nil && u.XSS.Protection != "raw" && u.XSS.Protection != "unknown" {
				problems = append(problems, "credited: "+u.XSS.Protection)
			}
		}
		if !command || !page && !ends {
			problems = append(problems, fmt.Sprintf("the command stays %t, the page stays %t", command, page))
		}
	}
	if routes == 0 {
		problems = append(problems, "no route")
	}
	return strings.Join(problems, "\n")
}

// coverKinds notes the kinds of nodes around each name of a place, inside the handler.
func coverKinds(t *testing.T, parser *sitter.Parser, place string, covered map[string]bool) {
	t.Helper()
	source := readProgram(place, "thing", "request.args['c']", "", "thing", "", "")
	tree := parser.Parse([]byte(source), nil)
	defer tree.Close()
	if tree.RootNode().HasError() {
		t.Errorf("the grammar does not read %s", place)
	}
	from, names := uint(strings.Index(source, "# place")), 0
	pyWalk(tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() != "identifier" || n.Utf8Text([]byte(source)) != "thing" || n.StartByte() < from {
			return
		}
		names++
		for p := n; p != nil && p.StartByte() > from; p = p.Parent() {
			covered[p.Kind()] = true
		}
	})
	if names == 0 {
		t.Errorf("no name in %s", place)
	}
	covered["block"] = true // the body of the handler
}
