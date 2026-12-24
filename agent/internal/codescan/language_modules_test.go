package codescan

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	scan "github.com/zazzcode/zazzles/scan/cli"
)

func TestLanguageModulesReaders(t *testing.T) {
	root := t.TempDir()
	const python = "from flask import Flask,request\napp=Flask(__name__)\n@app.get('/py')\ndef show():\n    return request.args.get('name')\n"
	writeLanguageModuleFile(t, root, "app.py", python)
	for _, tc := range []struct {
		name, entry      string
		mixed            bool
		runners, invalid []string
	}{
		{"base", "", false, []string{"javascript", "python"}, []string{"python"}},
		{"mixed", "", true, []string{"javascript", "php", "python"}, []string{"javascript", "python"}},
		{"scoped", "app.py", false, []string{"python"}, []string{"javascript", "python"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := root
			if tc.mixed {
				target = t.TempDir()
				writeLanguageModuleFile(t, target, "app.py", python)
				writeLanguageModuleFile(t, target, "index.php", "<?php echo $_GET['name'];")
				writeLanguageModuleFile(t, target, "server.ts", "import express from 'express';const app=express();app.get('/ts',(req,res)=>res.send(req.query.name));")
			}
			dir := languageModuleBundle(t, target, tc.entry)
			c, err := loadCapture(dir, &budget{})
			if err != nil {
				t.Fatal(err)
			}
			if got := c.manifest.Scope.Applied.Runners; !slices.Equal(got, tc.runners) {
				t.Errorf("runners %v, want %v", got, tc.runners)
			}
			checkLanguageModuleReaders(t, dir, true)
			corrupt := copyCoveragePair(t, dir, func(m map[string]any) {
				m["scope"].(map[string]any)["applied"].(map[string]any)["runners"] = tc.invalid
			})
			checkLanguageModuleReaders(t, corrupt, false)
		})
	}
	t.Run("coverage", func(t *testing.T) {
		full, err := loadCapture(languageModuleBundle(t, root, ""), &budget{})
		if err != nil {
			t.Fatal(err)
		}
		scoped, err := loadCapture(languageModuleBundle(t, root, "app.py"), &budget{})
		if err != nil {
			t.Fatal(err)
		}
		comparison := coverageComparison{before: comparisonCoverageSide{capture: full}, after: comparisonCoverageSide{capture: scoped}}
		comparison.comparePolicies()
		if !comparison.policy.runners || !slices.Contains(comparison.holds, Hold{Subject: "runners", Reason: "runner_scope_changed"}) {
			t.Error("expected a runner hold without proof of an empty base runner")
		}
	})
}

func writeLanguageModuleFile(t *testing.T, root, name, source string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
}

func languageModuleBundle(t *testing.T, root, entry string) string {
	t.Helper()
	output := t.TempDir()
	args := []string{"--analyze", "--run-manifest", "--output-dir", output}
	if entry != "" {
		args = append(args, "--entry", entry)
	}
	var stdout, stderr bytes.Buffer
	if code := scan.Run(append(args, root), &stdout, &stderr); code != 0 {
		t.Fatalf("scan exit %d: %s", code, &stderr)
	}
	paths, err := filepath.Glob(filepath.Join(output, "*", "run-*", "scan-run.json"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("bundles: %v, %v", paths, err)
	}
	return filepath.Dir(paths[0])
}

func checkLanguageModuleReaders(t *testing.T, dir string, valid bool) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := scan.Run([]string{"--validate-run", dir}, &stdout, &stderr)
	_, err := Inspect(Request{Schema: Schema, Mode: "inspect", BundleDir: dir})
	t.Logf("Scan %d %s, Agent %v", code, &stderr, err)
	if valid && (code != 0 || err != nil) {
		t.Fatal("valid bundle rejected")
	}
	if !valid && (code == 0 || err == nil || !strings.Contains(stderr.String(), "runner") || !strings.Contains(err.Error(), "runner")) {
		t.Fatal("expected runner rejection in both readers")
	}
}
