//go:build cgo

package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	scancli "github.com/zazzcode/zazzles/scan/cli"
)

// Exercise the two public CLIs. The standalone Agent never links Scan.
func TestLoggingIntake(t *testing.T) {
	for name, arg := range map[string]string{"original": "req.body.password", "fixed": "'attempt'", "held": "'other'", "extra": "'attempt', req.body.password"} {
		t.Run(name, func(t *testing.T) {
			root, out, checks := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "checks.json")
			for file, body := range map[string]string{
				filepath.Join(root, "app.js"): "const express=require('express'); const app=express(); app.post('/login',(req,res)=>{console.log(" + arg + ");res.send('done')});",
				checks:                        `[{"id":"logging-privacy:sample","selector":{"kind":"http","method":"POST","path":"/login","registration_file":"app.js"},"kind":"logging_privacy","fields":["password"],"logging_privacy":{"approved_event":"attempt"}}]`,
			} {
				if err := os.WriteFile(file, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			var log bytes.Buffer
			if scancli.Run([]string{"--analyze", "--checks", checks, "--run-manifest", "--output-dir", out, root}, &log, &log) != 0 {
				t.Fatal(log.String())
			}
			files, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
			if err != nil || len(files) != 1 {
				t.Fatal(err, files)
			}
			dir := filepath.Dir(files[0])
			inspect := func(t *testing.T, dir string, want int) map[string]any {
				return runScanInspect(t, map[string]any{"schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": dir}, want)
			}
			result := inspect(t, dir, 0)
			if result["binding"] != "inspection" {
				t.Fatal("inspection became bound")
			}
			type obj = map[string]any
			_, r := savedScanObject(t, dir, "findings.json")
			_, m := savedScanObject(t, dir, "scan-run.json")
			witness := func(r obj) obj { return r["check_matches"].([]any)[0].(obj)["logging_privacy"].(obj) }
			w := witness(r)
			if w["outcome"] != map[string]string{"original": "declared_input", "extra": "declared_input", "fixed": "approved_event", "held": ""}[name] {
				t.Fatal("wrong fixture outcome")
			}
			inspect(t, writeScanPair(t, scanJSON(t, r), m), 0)
			tests := map[string]func(obj){"drop": func(r obj) { delete(r, "check_matches") }, "policy": func(r obj) { witness(r)["fields"] = []string{"other"} }, "limits": func(r obj) { witness(r)["limits"] = []string{} }}
			operation := func(r obj) obj { return witness(r)["operation"].(obj) }
			tests["outcome"] = func(r obj) { witness(r)["outcome"] = "other" }
			tests["selector extension"] = func(r obj) { witness(r)["selector"].(obj)["category"] = "other" }
			if name != "held" {
				tests["direct"] = func(r obj) { operation(r)["direct"] = false }
			}
			if name == "fixed" {
				tests["binding"] = func(r obj) { operation(r)["binding"].(obj)["span"].(obj)["start_byte"] = 0 }
				tests["literal"] = func(r obj) { operation(r)["arguments"].([]any)[0].(obj)["at"].(obj)["text"] = "'changed'" }
				tests["zero"] = func(r obj) { witness(r)["outcome"] = ""; delete(witness(r), "operation") }
			}
			if name == "original" {
				if w["use_id"] == nil {
					t.Fatal("missing original use")
				}
				tests["link"] = func(r obj) { witness(r)["use_id"] = "unrelated" }
			}
			if name == "extra" {
				tests["omit"] = func(r obj) {
					operation(r)["arguments"] = operation(r)["arguments"].([]any)[:1]
					witness(r)["outcome"] = "approved_event"
				}
			}
			for label, mutate := range tests {
				t.Run(label, func(t *testing.T) {
					_, r := savedScanObject(t, dir, "findings.json")
					mutate(r)
					inspect(t, writeScanPair(t, scanJSON(t, r), m), 1)
				})
			}
		})
	}
}
