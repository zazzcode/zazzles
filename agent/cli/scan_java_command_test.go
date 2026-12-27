//go:build cgo

package cli_test

import (
	"bytes"
	"fmt"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	scancli "github.com/zazzcode/zazzles/scan/cli"
)

func TestJavaCommandReceipts(t *testing.T) {
	const launch = `java.lang.Runtime.getRuntime().exec(new String[]{"/opt/tool", "fixed", label});`
	source := strings.Replace(javaHTTPSource, "LOG.info(label);", launch, 1)
	helper := strings.Replace(javaHTTPSource, "LOG.info(label);", `check(label); forward(label, "fixed");`, 1)
	helper = strings.Replace(helper, "private Runnable", `private void forward(String item, String fixed) {
		java.lang.Runtime.getRuntime().exec(new String[]{"/opt/tool", item, fixed});
	}
	private Runnable`, 1)
	const original = "bounded Node child_process and Python os/subprocess analysis"
	for _, tc := range []struct {
		name, source, kind string
		selected           bool
	}{
		{"selected", source, "http", true},
		{"helper", helper, "http", true},
		{"logging", javaHTTPSource, "http", false},
		{"browser", source, "browser", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, m := javaCommandBundle(t, tc.source, tc.kind)
			glossary := rowsBy(r, "finding_types", "id")["command-injection"]
			coverage := glossary["coverage"].(string)
			var commands []javaObject
			for _, use := range tableRows(r, "uses") {
				if use["kind"] == "command_execution_candidate" {
					commands = append(commands, use)
				}
			}
			if !tc.selected {
				if len(commands) != 0 || coverage != original {
					t.Fatalf("unexpected launch or change to glossary: %v %q", commands, coverage)
				}
				return
			}
			if len(commands) != 1 {
				t.Fatalf("command count %d", len(commands))
			}
			use := commands[0]
			command := use["command"].(javaObject)
			api := use["api_model"].(javaObject)
			if api["library"] != "java.lang.Runtime" || api["id"] != command["contract_id"] || command["operation"] != "Runtime.exec" {
				t.Fatal("wrong owner or contract")
			}
			operands := tableRows(command, "operands")
			if len(operands) != 3 || operands[2]["slot"] != "argument:2" || (operands[2]["dynamic"] == true) != (tc.name == "selected") {
				t.Fatal(operands)
			}
			reject := javaHTTPReject(t, r, m, true)
			reject(use, "invocation_context_id", "unknown")
			reject(api, "id", "node-child-process-argv-v1")
			reject(command, "operation", "other")
			reject(api, "library", "other.Runtime")
			reject(command, "contract_id", "node-child-process-argv-v1")
			reject(use["sink"].(javaObject), "sha256", fmt.Sprintf("%064d", 0))
			if tc.name == "selected" {
				reject(operands[2], "dependencies", []any{1})
				reject(operands[0], "dependencies", []any{0})
				reject(operands[2], "dependencies", []any{})
				reject(operands[2], "dynamic", false)
				reject(operands[0], "slot", "argument:1")
			} else {
				refs := operands[2]["context"].([]any)
				context := tableRows(use, "context")
				if len(refs) != 2 || context[int(refs[1].(float64))]["kind"] != "argument" ||
					context[int(refs[0].(float64))-1]["kind"] != "prior_call" {
					t.Fatal("missing fixed actual or interleaved prior call")
				}
				reject(operands[2], "context", refs[:1])
				reject(operands[2], "constant", "other")
				reject(operands[2], "context", []any{refs[1], refs[0]})
				reject(operands[2], "context", []any{refs[0], refs[0]})
				reject(operands[2], "context", []any{refs[0].(float64) - 1, refs[1]})
			}
			reject(operands[2], "context", []any{})
			reject(command, "operands", []javaObject{operands[0], operands[2], operands[1]})
			reject(operands[2], "context", operands[0]["context"])
			reject(operands[2], "context", []any{len(tableRows(use, "context"))})
			if !strings.Contains(coverage, "Java") || !strings.Contains(coverage, "Runtime.exec") || !strings.Contains(coverage, "String[]") || !strings.Contains(glossary["interpretation"].(string), "POSIX") {
				t.Fatalf("missing Java single-array limits: %v", glossary)
			}
		})
	}
}

func javaCommandBundle(t *testing.T, source, kind string) (javaObject, javaObject) {
	t.Helper()
	root := synthApp(t, map[string]string{
		"Demo.java": source,
		"ui/page.ts": `const label: HTMLElement = document.getElementById("status")!;
window.addEventListener("click", () => { label.textContent = "Ready"; });`,
	})
	out := t.TempDir()
	var log bytes.Buffer
	if scancli.Run([]string{"--analyze", "--run-manifest", "--output-dir", out, "--entry-kind", kind, root}, &log, &log) != 0 {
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
	entries := tableRows(r, "entries")
	if len(entries) == 0 || entries[0]["kind"] != kind {
		t.Fatalf("wrong selection: %v", entries)
	}
	return r, m
}

func TestJavaCommandDependencyOrder(t *testing.T) {
	for _, tc := range []struct{ name, vector string }{
		{"arguments", `"/opt/tool", label, option`},
		{"repeated", `"/opt/tool", label, label`},
		{"program", `label, "fixed", option`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			launch := `java.lang.Runtime.getRuntime().exec(new String[]{` + tc.vector + `});`
			source := strings.Replace(javaHTTPSource, "String option){LOG.info(label);", "String option){"+launch, 1)
			r, m := javaCommandBundle(t, source, "http")
			use := rowsBy(r, "uses", "kind")["command_execution_candidate"]
			command := use["command"].(javaObject)
			operands, paths, deps := tableRows(command, "operands"), tableRows(command, "paths"), tableRows(use, "dependencies")
			if len(paths) != 2 || len(deps) != 2 || len(operands) != 3 || operands[2]["slot"] != "argument:2" {
				t.Fatal("wrong vector")
			}
			first := 1
			if tc.name == "program" {
				first = 0
			}
			reject := javaHTTPReject(t, r, m, true)
			swapped := make([]javaObject, len(operands))
			for i, o := range operands {
				swapped[i] = maps.Clone(o)
			}
			swapped[first]["dependencies"], swapped[2]["dependencies"] = swapped[2]["dependencies"], swapped[first]["dependencies"]
			reject(command, "operands", swapped)
			reject(operands[first], "dependencies", []any{1})
			reject(operands[2], "dependencies", []any{0, 1})
			reject(paths[1], "dependency", 0)
			reject(paths[1], "operand", operands[first]["slot"])
			reject(deps[1], "sink_slot", operands[first]["slot"])
			reject(deps[1], "transfers", deps[0]["transfers"])
			reject(use, "dependencies", []javaObject{deps[1], deps[0]})
		})
	}
}

func TestJavaCommandSavedInterpreter(t *testing.T) {
	for _, vector := range []string{`"/bin/sh", "-c", label`, `"/bin/sh", "-c", label, ""`} {
		launch := `java.lang.Runtime.getRuntime().exec(new String[]{` + vector + `});`
		r, m := javaCommandBundle(t, strings.Replace(javaHTTPSource, "LOG.info(label);", launch, 1), "http")
		use := rowsBy(r, "uses", "kind")["command_execution_candidate"]
		command := use["command"].(javaObject)
		operands := tableRows(command, "operands")
		if operands[2]["slot"] != "shell_command" {
			t.Fatal(operands)
		}
		reject := javaHTTPReject(t, r, m, true)
		reject(operands[2], "slot", "argument:2")
		reject(command, "effective_shell_mode", "unknown")
	}
}
