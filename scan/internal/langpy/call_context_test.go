package langpy

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

type callLink struct {
	route                                     string
	registration, handler, caller, definition analysis.Span
	source, argument, parameter               analysis.Span
	fixed                                     string
}

func TestPythonCallContext(t *testing.T) {
	for _, tc := range []struct {
		name, function, importLine, call string
	}{
		{"direct", "label", "", "label"},
		{"renamed", "caption", "", "caption"},
		{"imported", "label", "from labels import label", "label"},
		{"aliased", "label", "from labels import label as caption", "caption"},
	} {
		for _, reverse := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/reverse=%t", tc.name, reverse), func(t *testing.T) {
				checkCallContext(t, tc.function, tc.importLine, tc.call, reverse)
			})
		}
	}
}

func checkCallContext(t *testing.T, function, importLine, call string, reverse bool) {
	t.Helper()
	helper := "def " + function + "(text, mark):\n    return text.strip()"
	liveCall := call + "(mark='!', text=item)"
	fixedCall := call + "(mark='!', text='welcome')"
	live := "def live(item):\n    return " + liveCall
	fixed := "def fixed():\n    return " + fixedCall
	files := map[string]string{"decoy.py": "def " + function + "(text, mark):\n    return mark\n"}
	definitionFile, declaration := "app.py", helper
	if importLine != "" {
		definitionFile, declaration = "labels.py", importLine
		files[definitionFile] = "# Formatting\n" + helper + "\n"
	}
	app := "from fastapi import FastAPI\napp = FastAPI()\n\n" + declaration + "\n\n" +
		"@app.get('/live')\n" + live + "\n\n@app.get('/fixed')\n" + fixed + "\n"
	files["app.py"] = app
	definition := fixtureSpan(t, definitionFile, files[definitionFile], helper)
	span := func(text string) analysis.Span { return fixtureSpan(t, "app.py", app, text) }
	want := []callLink{
		{route: "GET /live", registration: span("@app.get('/live')"), handler: span(live),
			caller: span(liveCall), definition: definition,
			source: fixtureSubspan(span("live(item)"), "live(", "item"), argument: fixtureSubspan(span("text=item"), "text=", "item"),
			parameter: fixtureSubspan(definition, "def "+function+"(", "text")},
		{route: "GET /fixed", registration: span("@app.get('/fixed')"), handler: span(fixed),
			caller: span(fixedCall), definition: definition,
			argument: span("'welcome'"), fixed: "welcome"},
	}
	set := orderedPythonSet(t, files, reverse)
	got := readCallLinks(t, set)
	if !slices.Equal(got, want) {
		t.Fatalf("call links\n got: %+v\nwant: %+v", got, want)
	}
}

func readCallLinks(t *testing.T, set *pythonSet) []callLink {
	t.Helper()
	var report *analysis.AnalysisReport
	var links []callLink
	seen := map[string]bool{}
	// The helper frame exposes the returned value even when no operation is recorded.
	pythonSummaryShadow = func(f *pythonFlow, call *sitter.Node, c *pythonBoundCallable, _ []pythonValue, ret pythonValue, _ int) {
		ctx := f.invocation
		if len(report.Entries) != 1 || len(report.DispatchBindings) != 1 || len(report.Callables) != 1 || len(report.InvocationContexts) != 1 {
			t.Fatal("expected one entry, dispatch, callable and invocation per handler")
		}
		entry, dispatch, handler := report.Entries[0], report.DispatchBindings[0], report.Callables[0]
		if ctx.ID == "" || seen[ctx.ID] || ctx.ID != report.InvocationContexts[0].ID ||
			ctx.EntryID == "" || ctx.EntryID != entry.ID || dispatch.EntryID != entry.ID || dispatch.ID == "" || dispatch.ID != ctx.DispatchBindingID ||
			handler.ID == "" || handler.ID != dispatch.CallableID || handler.Definition.Span != f.route.route.Handler.Span ||
			entry.Name != f.route.route.Method+" "+f.route.route.PathPattern || len(ret.gaps) != 0 || ret.unknown {
			t.Fatalf("inconsistent invocation for %s: %+v", entry.Name, ctx)
		}
		seen[ctx.ID] = true
		link := callLink{route: entry.Name, registration: entry.Location.Span, handler: handler.Definition.Span,
			caller: parse.Span(f.module.file, call), definition: parse.Span(c.module.file, c.fn)}
		var definitions, callers []analysis.Span
		for _, evidence := range f.context {
			switch evidence.Kind {
			case "helper_definition":
				definitions = append(definitions, evidence.Span)
			case "call_binding":
				callers = append(callers, evidence.Span)
			}
		}
		if !slices.Equal(definitions, []analysis.Span{link.definition}) || !slices.Equal(callers, []analysis.Span{link.caller}) {
			t.Fatalf("%s: helper definitions %+v, call bindings %+v", entry.Name, definitions, callers)
		}
		switch {
		case len(ret.deps) == 1 && !ret.constant:
			dep := ret.deps[0].dep
			if len(ctx.Inputs) != 1 || ctx.Inputs[0].Parameter != "item" || ctx.Inputs[0].Role != "http.query" ||
				len(ctx.Inputs[0].Origin.Evidence) != 1 || ctx.Inputs[0].Origin.Evidence[0].Span != dep.Source.Span ||
				dep.Source.Kind != "input_source" ||
				len(dep.Transfers) < 2 || dep.Transfers[0].Kind != "value_reference" || dep.Transfers[1].Kind != "argument_to_parameter" {
				t.Fatalf("%s: input %+v, dependency %+v", entry.Name, ctx.Inputs, dep)
			}
			link.source, link.argument, link.parameter = dep.Source.Span, dep.Transfers[0].Span, dep.Transfers[1].Span
		case len(ret.deps) == 0 && ret.constant && len(ctx.Inputs) == 0 && len(ret.evidence) == 1 && ret.evidence[0].Kind == "literal":
			link.argument, link.fixed = ret.evidence[0].Span, ret.literal
		default:
			t.Fatalf("%s: unexpected value %+v", entry.Name, ret)
		}
		links = append(links, link)
	}
	defer func() { pythonSummaryShadow = nil }()
	for _, route := range set.routeEntries() {
		report = &analysis.AnalysisReport{}
		set.analyze(report, route)
	}
	slices.SortFunc(links, func(a, b callLink) int { return cmp.Compare(a.registration.StartByte, b.registration.StartByte) })
	return links
}

func fixtureSpan(t *testing.T, file, source, text string) analysis.Span {
	t.Helper()
	if strings.Count(source, text) != 1 {
		t.Fatalf("%s: expected one occurrence of %q", file, text)
	}
	start := strings.Index(source, text)
	line := strings.Count(source[:start], "\n") + 1
	return analysis.Span{File: file, StartByte: start, EndByte: start + len(text), StartLine: line, EndLine: line + strings.Count(text, "\n")}
}

func fixtureSubspan(span analysis.Span, prefix, text string) analysis.Span {
	span.EndLine = span.StartLine
	span.StartByte += len(prefix)
	span.EndByte = span.StartByte + len(text)
	return span
}

func orderedPythonSet(t *testing.T, files map[string]string, reverse bool) *pythonSet {
	t.Helper()
	root := t.TempDir()
	var names []string
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	if reverse {
		slices.Reverse(names)
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(root, name), []byte(files[name]), 0600); err != nil {
			t.Fatal(err)
		}
	}
	set, err := newPythonSet(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(set.close)
	return set
}
