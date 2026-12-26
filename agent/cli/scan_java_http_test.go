//go:build cgo

package cli_test

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
	scancli "github.com/zazzcode/zazzles/scan/cli"
)

const javaHTTPSource = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import java.util.logging.Logger;
@RestController public class Demo {
    private static final Logger LOG = Logger.getLogger("demo");
    @GetMapping("/blue") public void blue(@RequestParam("token") String label){LOG.info(label);}
    @GetMapping("/green") public void green(@RequestParam("color") String label, @RequestParam("shade") String option){LOG.info(label);}
    private Runnable spare(){return () -> {};}
}
`

func TestJavaHTTPReceipts(t *testing.T) {
	for _, tc := range []struct {
		name  string
		args  []string
		paths []string
	}{
		{"mixed", nil, []string{"/blue", "/green", "/one"}},
		{"java", []string{"--entry", "Demo.java"}, []string{"/blue", "/green"}},
		{"blue", []string{"--route", "/blue"}, []string{"/blue"}},
		{"green", []string{"--route", "/green"}, []string{"/green"}},
		{"javascript", []string{"--route", "/one"}, []string{"/one"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, m := javaHTTPBundle(t, javaHTTPSource, tc.args)
			entries := map[string]javaObject{}
			for _, entry := range tableRows(r, "entries") {
				http := entry["http"].(javaObject)
				path := http["path"].(string)
				if http["method"] != "GET" || !slices.Contains(tc.paths, path) || entries[path] != nil {
					t.Fatalf("unexpected entry %v", entry)
				}
				entries[path] = entry
			}
			if len(entries) != len(tc.paths) {
				t.Fatalf("got %d entries, want %v", len(entries), tc.paths)
			}
			uses := tableRows(r, "uses")
			if entries["/blue"] == nil {
				if len(uses) != 0 {
					t.Fatalf("unexpected uses %v", uses)
				}
			} else if len(uses) != 1 || uses[0]["kind"] != "log_sink_candidate" || uses[0]["entry_id"] != entries["/blue"]["id"] {
				t.Fatalf("want a single blue logging candidate, got %v", uses)
			}
			coverage := m["coverage"].(javaObject)
			if tc.name == "javascript" {
				checkJavaCoverage(t, coverage, javaHTTPReject(t, r, m, false))
				return
			}
			checkJavaHTTPPartialCoverage(t, r, m)
			for _, path := range []string{"/blue", "/green"} {
				if entry := entries[path]; entry != nil {
					checkJavaHTTPBinding(t, r, entry, path)
				}
			}
			if tc.name == "mixed" {
				rejectJavaHTTPBindings(t, r, m, entries)
			}
		})
	}
}

func javaHTTPBundle(t *testing.T, source string, options []string) (javaObject, javaObject) {
	t.Helper()
	root, out := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".zazzles", "policies"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"Demo.java":                 source,
		sensitivefields.ProjectFile: "version: 1\ncredentials: [token]\n",
		sensitivefields.File:        "version: 1\ncredentials: [color]\n",
		"app.js":                    "const express=require('express'); const app=express(); app.get('/one',(req,res)=>res.send('ok'));",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	args := append([]string{"--analyze", "--run-manifest", "--output-dir", out}, options...)
	var log bytes.Buffer
	if scancli.Run(append(args, root), &log, &log) != 0 {
		t.Fatal(log.String())
	}
	files, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
	if err != nil || len(files) != 1 {
		t.Fatal(err, files)
	}
	dir := filepath.Dir(files[0])
	checkJavaPair(t, dir, 0)
	_, r := savedScanObject(t, dir, "findings.json")
	_, m := savedScanObject(t, dir, "scan-run.json")
	checkStandaloneJava(t, r, 0)
	summary := r["sensitive_fields"].(javaObject)
	pin := rowsBy(m["target"].(javaObject), "inputs", "path")[sensitivefields.ProjectFile]
	if summary["path"] != sensitivefields.ProjectFile || summary["ignored_path"] != sensitivefields.File || summary["sha256"] != pin["sha256"] || !slices.Contains(pin["roles"].([]any), any("sensitive_fields")) {
		t.Fatal("missing selected policy or digest")
	}
	return r, m
}

func javaHTTPReject(t *testing.T, r, m javaObject, standalone bool) javaMutation {
	return func(parent javaObject, key string, value any) {
		t.Helper()
		old := parent[key]
		defer func() { parent[key] = old }()
		parent[key] = value
		checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 1)
		if standalone {
			checkStandaloneJava(t, r, 1)
		}
	}
}

func checkJavaHTTPBinding(t *testing.T, r, entry javaObject, path string) {
	t.Helper()
	id := entry["id"].(string)
	binding := rowsBy(r, "dispatch_bindings", "entry_id")[id]
	reg := rowsBy(r, "registrations", "entry_id")[id]
	ctx := rowsBy(r, "invocation_contexts", "entry_id")[id]
	if binding["mechanism"] != "java_http_handler" || binding["resolution"] != "resolved" ||
		binding["registration_id"] != reg["id"] || ctx["dispatch_binding_id"] != binding["id"] {
		t.Fatalf("%s: inconsistent dispatch or context", path)
	}
	method := rowsBy(r, "callables", "id")[binding["callable_id"].(string)]
	origin := reg["origin"].(javaObject)
	def := method["definition"].(javaObject)
	if origin["kind"] != "java_http_mapping" || method["language"] != "java" || def["kind"] != "java_method" ||
		origin["sha256"] != def["sha256"] || origin["span"].(javaObject)["file"] != "Demo.java" ||
		def["span"].(javaObject)["file"] != "Demo.java" {
		t.Fatalf("%s: inconsistent registration or method", path)
	}
	inputs := tableRows(ctx, "inputs")
	key := "color"
	if path == "/blue" {
		key = "token"
	}
	wantInputs := 1
	if path == "/green" {
		wantInputs = 2
	}
	if len(inputs) != wantInputs || inputs[0]["parameter"] != "label" || inputs[0]["role"] != "http.query" ||
		!slices.Equal(inputs[0]["projection"].([]any), []any{key}) || inputs[0]["origin"].(javaObject)["kind"] != "external" {
		t.Fatalf("%s: inputs %v", path, inputs)
	}
	if path == "/blue" {
		use := tableRows(r, "uses")[0]
		if use["invocation_context_id"] != ctx["id"] || use["sink"].(javaObject)["text"] != "LOG.info(label)" {
			t.Fatal("logging candidate belongs to another invocation or call")
		}
		for _, finding := range tableRows(r, "findings") {
			if finding["use_id"] == use["id"] && finding["assessment_state"] == "completed" {
				t.Fatal("offline logging candidate was judged")
			}
		}
	}
}

func checkJavaHTTPPartialCoverage(t *testing.T, r, m javaObject) {
	t.Helper()
	coverage := m["coverage"].(javaObject)
	reject := javaHTTPReject(t, r, m, false)
	for _, field := range []string{"events", "rows"} {
		list := coverage[field].([]any)
		index := slices.IndexFunc(list, func(v any) bool { return v.(javaObject)["surface"] == "java" })
		if index < 0 {
			t.Fatalf("missing Java %s", field)
		}
		item := list[index].(javaObject)
		if field == "events" {
			if item["state"] != "partial" {
				t.Fatal(item)
			}
			reject(item, "state", "syntax_only")
		} else {
			if item["state"] != "unknown" || item["complete"] != false || !slices.Equal(item["reasons"].([]any), []any{"partial_analysis"}) {
				t.Fatal(item)
			}
			reject(item, "complete", true)
			reject(item, "reasons", []any{"syntax_only"})
		}
		reject(coverage, field, slices.Delete(slices.Clone(list), index, index+1))
		reject(coverage, field, append(list, item))
		for _, dimension := range []string{"entry_id", "invocation_context_id", "check_id"} {
			if item[dimension] != nil {
				t.Fatal(item)
			}
			reject(item, dimension, "extra")
		}
	}
}

func rejectJavaHTTPBindings(t *testing.T, r, m javaObject, entries map[string]javaObject) {
	t.Helper()
	reject := javaHTTPReject(t, r, m, true)
	id := entries["/blue"]["id"].(string)
	dispatch := rowsBy(r, "dispatch_bindings", "entry_id")
	blue := dispatch[id]
	origin := rowsBy(r, "registrations", "entry_id")[id]["origin"].(javaObject)
	reject(blue, "mechanism", "other")
	summary := r["sensitive_fields"].(javaObject)
	reject(summary, "ignored_path", sensitivefields.ProjectFile)
	reject(summary, "path", ".zazzles/policies/unknown.yaml")
	ctx := rowsBy(r, "invocation_contexts", "entry_id")[id]
	inp := tableRows(ctx, "inputs")[0]
	reject(inp, "projection", []any{})
	reject(inp, "role", "http.body")
	reject(ctx, "inputs", rowsBy(r, "invocation_contexts", "entry_id")[entries["/green"]["id"].(string)]["inputs"])
	reject(origin, "kind", "other")
	reject(origin, "sha256", "0000000000000000000000000000000000000000000000000000000000000000")
	for _, path := range []string{"/green", "/one"} {
		other := dispatch[entries[path]["id"].(string)]
		reject(blue, "callable_id", other["callable_id"])
		reject(blue, "registration_id", other["registration_id"])
	}
	var returned javaObject
	for _, c := range tableRows(r, "callables") {
		if c["definition"].(javaObject)["kind"] == "java_returned_lambda" {
			returned = c
		}
	}
	if returned == nil {
		t.Fatal("missing returned lambda control")
	}
	reject(blue, "callable_id", returned["id"])
	reject(dispatch[entries["/one"]["id"].(string)], "callable_id", blue["callable_id"])
	applied := m["scope"].(javaObject)["applied"].(javaObject)
	manifestReject := javaHTTPReject(t, r, m, false)
	manifestReject(applied, "runners", []any{"javascript"})
	target := m["target"].(javaObject)
	pin := rowsBy(target, "inputs", "path")["Demo.java"]
	rejectJavaPins(target, pin, manifestReject)
}

func TestJavaHTTPReaderMutations(t *testing.T) {
	r, m := javaHTTPBundle(t, javaHTTPSource, nil)
	var ctx javaObject
	for _, v := range tableRows(r, "invocation_contexts") {
		if len(tableRows(v, "inputs")) == 2 {
			ctx = v
		}
	}
	inputs := tableRows(ctx, "inputs")
	if len(inputs) != 2 {
		t.Fatal("missing two-parameter handler")
	}
	a, b := inputs[0], inputs[1]
	duplicate := maps.Clone(b)
	duplicate["parameter"] = a["parameter"]
	overlap := maps.Clone(b)
	overlap["origin"] = a["origin"]
	for name, values := range map[string][]any{"duplicate": {a, duplicate}, "overlap": {a, overlap}, "reversed": {b, a}} {
		t.Run(name, func(t *testing.T) { javaHTTPReject(t, r, m, true)(ctx, "inputs", values) })
	}
	summary := r["sensitive_fields"].(javaObject)
	t.Run("digest", func(t *testing.T) {
		javaHTTPReject(t, r, m, false)(summary, "sha256", strings.Repeat("a", 64))
	})
	t.Run("path", func(t *testing.T) {
		delete(summary, "ignored_path")
		summary["path"] = sensitivefields.File
		checkStandaloneJava(t, r, 0)
		checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 1)
	})
	t.Run("role", func(t *testing.T) {
		summary["path"] = sensitivefields.ProjectFile
		summary["ignored_path"] = sensitivefields.File
		target := m["target"].(javaObject)
		pin := rowsBy(target, "inputs", "path")[sensitivefields.ProjectFile]
		pin["roles"] = []any{"source"}
		target["inputs_sha256"] = javaReadDigest(target["inputs"].([]any))
		checkJavaPair(t, writeScanPair(t, scanJSON(t, r), m), 1)
	})
}
