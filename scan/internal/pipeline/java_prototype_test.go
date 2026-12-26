package pipeline

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/lang"
)

const prototypeJavaFile = "Pages.java"
const prototypeJava = `import example.web.Controller;
import example.web.Get;
import example.web.QueryValue;
@Controller("/pages") class Pages {
    private final java.util.Map<String, String> labels = new java.util.HashMap<>();
    private final java.util.logging.Logger log = java.util.logging.Logger.getLogger("pages");
    @Get("/direct")
    public void direct(@QueryValue("token") String key) {
        labels.put(key, "blue");
        log.info(key);
    }
    @Get("/helper")
    public void helper(@QueryValue("password") String key) {
        save(key);
    }
    private void save(String name) {
        labels.put(name, "red");
        log.info(name);
    }
}`

const prototypeScript = `import express from "express";
const app = express();
const store = {};
app.post("/nested", function update(req, res) {
    store[req.body.a][req.body.b] = "blue";
    res.end();
});`

func TestJavaPrototypeWrites(t *testing.T) {
	family := analysispacks.FamFamily(analysis.PollutionKind)
	if family == nil || len(family.Languages) != 2 || !slices.Contains(family.Languages, lang.JavaScript) || !slices.Contains(family.Languages, lang.TypeScript) {
		t.Fatalf("expected JavaScript and TypeScript prototype writes, got %v", family)
	}
	for _, script := range []string{"server.js", "server.ts"} {
		t.Run(script, func(t *testing.T) {
			root := writeFixture(t, map[string]string{script: prototypeScript})
			before := prototypeWrite(t, webScan(t, root, "", script, true), script)
			moved := before
			moved.Sink.Span.File = prototypeJavaFile
			if _, err := analysispacks.Select(moved); err == nil || !strings.Contains(err.Error(), "source language") {
				t.Fatalf("Java operation must fail language selection, got %v", err)
			}
			selected, err := analysispacks.Select(before)
			if err != nil || !reflect.DeepEqual(selected, before.Components) {
				t.Fatalf("original script selection changed: %v", err)
			}

			if err := os.WriteFile(filepath.Join(root, prototypeJavaFile), []byte(prototypeJava), 0600); err != nil {
				t.Fatal(err)
			}
			java := webScan(t, root, prototypeJavaFile, script, false)
			checkPrototypeJavaLogs(t, java)
			if len(java.Entries) != 2 || slices.ContainsFunc(java.Uses, func(u analysis.CandidateUse) bool { return u.Kind == analysis.PollutionKind }) {
				t.Fatal("expected two Java handlers without prototype writes")
			}
			only := webScan(t, root, script, script, true)
			if len(only.Entries) != 1 {
				t.Fatal("expected only the script handler and write")
			}
			mixed := webScan(t, root, "", script, true)
			checkPrototypeJavaLogs(t, mixed)
			if len(mixed.Entries) != 3 {
				t.Fatal("expected both Java logs and the script write")
			}
			for _, r := range []*analysis.AnalysisReport{only, mixed} {
				if got := prototypeWrite(t, r, script); !reflect.DeepEqual(got, before) {
					t.Fatalf("adding Java changed the script record for entry %s", got.EntryID)
				}
			}
		})
	}
}

func prototypeWrite(t *testing.T, r *analysis.AnalysisReport, script string) analysis.CandidateUse {
	t.Helper()
	var writes []analysis.CandidateUse
	for _, u := range r.Uses {
		if u.Kind == analysis.PollutionKind {
			writes = append(writes, u)
		}
	}
	if len(writes) != 1 {
		t.Fatalf("got %d prototype writes, want one", len(writes))
	}
	u := writes[0]
	if u.Components == nil || u.Components.Digest == "" || u.Components.Failure != "" || u.Components.Pack.ID != "pack.pollution" {
		t.Fatalf("prototype selection: %+v", u.Components)
	}
	if u.EntryFacts == nil || u.EntryFacts.HTTP == nil || u.EntryFacts.HTTP.Path != "/nested" ||
		u.CallableFacts == nil || u.CallableFacts.ID == "" || u.CallableFacts.Definition.Kind != "handler" ||
		u.CallableFacts.Definition.Span.File != script || !strings.Contains(u.CallableFacts.Definition.Text, u.Sink.Text) ||
		!slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
			return e.Kind == "registration" && e.Span.File == script && e.Text == `app.post("/nested", function update(req, res) {
    store[req.body.a][req.body.b] = "blue";
    res.end();
})`
		}) ||
		u.Sink.Span.File != script || u.Sink.Text != `store[req.body.a][req.body.b] = "blue"` ||
		u.Pollution == nil || u.Pollution.Operation != analysis.PollutionNested || u.Pollution.KeyOperand != "computed_keys" ||
		len(u.Dependencies) != 1 || u.Dependencies[0].Source.Text != "req.body.a" || u.Dependencies[0].Source.Span.File != script ||
		!slices.ContainsFunc(u.Context, func(e analysis.Evidence) bool {
			return e.Kind == "key_operand" && e.Span == u.Dependencies[0].Source.Span && e.Text == "req.body.a"
		}) {
		t.Fatalf("unexpected script write at %v, caller %+v", u.Sink.Span, u.CallableFacts)
	}
	return u
}

func checkPrototypeJavaLogs(t *testing.T, r *analysis.AnalysisReport) {
	t.Helper()
	for _, tc := range []struct{ handler, sink, argument, source string }{
		{"direct", "log.info(key)", "key", `@QueryValue("token") String key`},
		{"helper", "log.info(name)", "name", `@QueryValue("password") String key`},
	} {
		if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool {
			if u.Kind != "log_sink_candidate" || u.Components == nil || u.Components.Failure != "" || u.Components.Digest == "" ||
				u.EntryFacts == nil || u.EntryFacts.HTTP == nil || u.EntryFacts.HTTP.Path != "/pages/"+tc.handler ||
				u.CallableFacts == nil || u.CallableFacts.Name != tc.handler || u.Sink.Span.File != prototypeJavaFile || u.Sink.Text != tc.sink ||
				len(u.Dependencies) != 1 || u.Dependencies[0].Source.Text != tc.source || u.Dependencies[0].Source.Span.File != prototypeJavaFile {
				return false
			}
			steps := u.Dependencies[0].Transfers
			return len(steps) > 0 && steps[len(steps)-1].Kind == "log_argument" && steps[len(steps)-1].Text == tc.argument
		}) {
			t.Errorf("missing Java log evidence for %s", tc.handler)
		}
	}
}
