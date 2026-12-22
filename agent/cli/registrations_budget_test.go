//go:build cgo

package cli_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	scancli "github.com/zazzcode/zazzles/scan/cli"
)

// TestRegistrationScanBudgetTwoLanguages: the scan's budget of 512 untied registration rows
// holds for the whole scan, not for each language (06 section 4, "Keep budgets and show
// every cut"). A project in JavaScript and Python with 400 untied rows in each, each
// language within the budget, gives a report of 512 untied rows with the 288 others in
// untied_left_out, and both readers accept it: the scanner's check of the saved pair and the
// Agent's intake.
func TestRegistrationScanBudgetTwoLanguages(t *testing.T) {
	root, out := t.TempDir(), t.TempDir()
	write := func(name, text string) {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Eight files of 50 rows in each language: each row hands a function that the project
	// never calls to an object of the project.
	var js, py strings.Builder
	for i := range 400 {
		fmt.Fprintf(&js, "exports.h%d = function h%d(event) { return event; };\n", i, i)
		fmt.Fprintf(&py, "\n\ndef h%d(event):\n    return event\n", i)
	}
	write("handlers.js", js.String())
	write("handlers.py", py.String())
	for f := range 8 {
		var a, b strings.Builder
		a.WriteString("const { Pipeline } = require('hooks');\nconst handlers = require('./handlers');\n\nconst bus = new Pipeline();\n")
		b.WriteString("from hooks import Pipeline\nimport handlers\n\nbus = Pipeline()\n")
		for i := range 50 {
			fmt.Fprintf(&a, "bus.on(handlers.h%d);\n", 50*f+i)
			fmt.Fprintf(&b, "bus.on(handlers.h%d)\n", 50*f+i)
		}
		write(fmt.Sprintf("j%d.js", f), a.String())
		write(fmt.Sprintf("p%d.py", f), b.String())
	}
	write("package.json", `{"name": "budget", "version": "1.0.0"}`)

	var log bytes.Buffer
	if scancli.Run([]string{"--analyze", "--run-manifest", "--output-dir", out, root}, &log, &log) != 0 {
		t.Fatal(log.String())
	}
	files, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
	if err != nil || len(files) != 1 {
		t.Fatal(err, files)
	}
	dir := filepath.Dir(files[0])
	_, report := savedScanObject(t, dir, "findings.json")
	shared := report["shared_code"].(map[string]any)
	// The project has no entry: every row is untied.
	untied := map[string]int{}
	for _, v := range shared["registrations"].([]any) {
		row := v.(map[string]any)
		file, _, _ := strings.Cut(row["site"].(string), ":")
		untied[filepath.Ext(file)]++
	}
	if untied[".js"]+untied[".py"] != 512 || untied[".js"] == 0 || untied[".py"] == 0 || shared["untied_left_out"] != float64(288) {
		t.Errorf("untied rows %v, untied_left_out %v; want 512 in both languages and 288", untied, shared["untied_left_out"])
	}
	var stdout, stderr bytes.Buffer
	if code := scancli.Run([]string{"--validate-run", dir}, &stdout, &stderr); code != 0 {
		t.Errorf("the scanner refuses the saved pair: %s", stderr.String())
	}
	runScanInspect(t, intakeRequest(dir), 0)
}

// TestRegistrationUnsafeTextPaths: a rule 4 location is saved only in a file whose path
// passes the readers' path rule (analysis.SafeInputPath). A Python project whose deploy
// files spell a full name of a definition, one of them in a file named with a colon, a
// backslash or a control character, gives a report that both readers accept and that
// exports: the line in the safely named file is a row, the others give none.
func TestRegistrationUnsafeTextPaths(t *testing.T) {
	root, out := t.TempDir(), t.TempDir()
	write := func(name, text string) {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("myapp/__init__.py", "")
	write("myapp/hooks.py", "def trace_request(environ):\n    return environ\n")
	write("myapp/app.py", "from flask import Flask\n\napp = Flask(__name__)\n\n\n@app.route('/')\ndef index():\n    return 'ok'\n")
	line := "FROM python:3.12\nENV HOOK=myapp.hooks.trace_request\n"
	write("Dockerfile", line)
	unsafe := []string{"Dockerfile.web:prod", "Dockerfile.web\\prod", "Dockerfile.web\x01prod"}
	for _, name := range unsafe {
		write(name, line)
	}

	var log bytes.Buffer
	if scancli.Run([]string{"--analyze", "--run-manifest", "--output-dir", out, root}, &log, &log) != 0 {
		t.Fatal(log.String())
	}
	files, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
	if err != nil || len(files) != 1 {
		t.Fatal(err, files)
	}
	dir := filepath.Dir(files[0])
	_, report := savedScanObject(t, dir, "findings.json")
	shared := report["shared_code"].(map[string]any)
	var sites []string
	for _, v := range shared["registrations"].([]any) {
		sites = append(sites, v.(map[string]any)["site"].(string))
	}
	if len(sites) != 1 || !strings.HasPrefix(sites[0], "Dockerfile:2-2@") {
		t.Errorf("rows at %q; want one row, in Dockerfile at line 2", sites)
	}
	for _, d := range shared["file_digests"].([]any) {
		if file := d.(map[string]any)["file"].(string); file != "Dockerfile" {
			t.Errorf("file_digests lists %q", file)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := scancli.Run([]string{"--validate-run", dir}, &stdout, &stderr); code != 0 {
		t.Errorf("the scanner refuses the saved pair: %s", stderr.String())
	}
	var page bytes.Buffer
	stderr.Reset()
	if code := scancli.Run([]string{"--export-html", filepath.Join(dir, "findings.json")}, &page, &stderr); code != 0 {
		t.Errorf("the export fails: %s", stderr.String())
	}
	runScanInspect(t, intakeRequest(dir), 0)
}
