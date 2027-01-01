package pipeline

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/report"
)

func TestPackageFoldersAreSaved(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"services/api/requirements.txt":     "flask==3.0.0\n",
		"services/api/handlers/app.py":      "from flask import Flask\napp = Flask(__name__)\n@app.route('/ping')\ndef ping():\n    return 'ok'\n",
		"services/web/package.json":         `{"name":"web"}`,
		"services/web/src/routes/index.js":  "const express = require('express');\nconst app = express();\napp.get('/health', (req, res) => res.send('ok'));\n",
		"shared/lib/package.json":           `{"name":"shared-lib"}`,
		"shared/lib/util.js":                "module.exports = { clean: (v) => v };\n",
		"node_modules/ignored/package.json": `{"name":"ignored"}`,
		"vendor/ignored/composer.json":      `{"name":"ignored"}`,
		".git/go.mod":                       "module ignored\n",
		"services/web/dist/package.json":    `{"name":"ignored"}`,
		"services/api/.venv/pyproject.toml": "[project]\nname='ignored'\n",
		"unowned/sub/readme.txt":            "no package file here\n",
	}
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := Analyze(root, "")
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	want := []string{"services/api", "services/web", "shared/lib"}
	if !slices.Equal(got.PackageFolders, want) {
		t.Fatalf("PackageFolders = %v, want %v", got.PackageFolders, want)
	}

	report.Enrich(got)
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatalf("analysis.ReadSaved: %v", err)
	}
	if !slices.Equal(saved.PackageFolders, want) {
		t.Fatalf("saved PackageFolders = %v, want %v", saved.PackageFolders, want)
	}

	// A scanned directory without package files writes an empty JSON array so
	// readers distinguish it from a report produced before package_folders existed.
	emptyRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(emptyRoot, "index.js"), []byte("console.log('hi');\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	emptyRep, err := Analyze(emptyRoot, "")
	if err != nil {
		t.Fatalf("Analyze emptyRoot: %v", err)
	}
	report.Enrich(emptyRep)
	emptyRaw, err := json.Marshal(emptyRep)
	if err != nil {
		t.Fatalf("json.Marshal emptyRep: %v", err)
	}
	if !strings.Contains(string(emptyRaw), `"package_folders":[]`) {
		t.Fatalf("expected explicit empty package_folders array in fresh report JSON")
	}
	savedEmpty, err := analysis.ReadSaved(emptyRaw)
	if err != nil {
		t.Fatalf("analysis.ReadSaved emptyRep: %v", err)
	}
	if savedEmpty.PackageFolders == nil || len(savedEmpty.PackageFolders) != 0 {
		t.Fatalf("savedEmpty.PackageFolders = %#v, want empty non-nil slice", savedEmpty.PackageFolders)
	}
}
