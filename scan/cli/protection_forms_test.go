package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// protectionFormsApp has an XSS output, a file read and a log line: two uses
// with protection forms and one kind the catalog has no row for.
var protectionFormsApp = map[string]string{
	"app.js": `const express = require('express');
const fs = require('fs');
const app = express();
app.get('/greet', (req, res) => {
  res.send(` + "`<p>${req.query.name}</p>`" + `);
});
app.get('/file', (req, res) => {
  fs.readFile('/srv/files/' + req.query.name, () => res.end());
});
app.post('/login', (req, res) => {
  console.log(req.body.password);
  res.send('ok');
});
app.listen(3000);
`,
}

// scanProtectionApp scans files with a run manifest and returns the bundle
// directory and its findings.json bytes.
func scanProtectionApp(t *testing.T, files map[string]string) (string, []byte) {
	t.Helper()
	root, out := t.TempDir(), t.TempDir()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--analyze", "--run-manifest", "--output-dir", out, root}, &stdout, &stderr); code != exitOK {
		t.Fatalf("scan exit %d: %s", code, stderr.String())
	}
	found, err := filepath.Glob(filepath.Join(out, "*", "*", "findings.json"))
	if err != nil || len(found) != 1 {
		t.Fatal(err, found)
	}
	data, err := os.ReadFile(found[0])
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(found[0]), data
}

// TestSavedProtectionForms is AC-2 for the scanner's reader, with the action
// and SARIF property on a report written by this build.
func TestSavedProtectionForms(t *testing.T) {
	dir, data := scanProtectionApp(t, protectionFormsApp)
	r, err := analysis.ReadSaved(data)
	if err != nil {
		t.Fatal(err)
	}
	referenced := map[string]bool{}
	listed := 0
	for _, u := range r.Uses {
		if u.Kind == "log_sink_candidate" || u.Kind == "input_validation_candidate" {
			if u.ProtectionForms != nil {
				t.Fatalf("%s has protection forms", u.Kind)
			}
			continue
		}
		p := u.ProtectionForms
		if p == nil {
			t.Fatalf("%s has no protection forms", u.Kind)
		}
		listed++
		for _, list := range [][]string{p.Recognized, p.Judged, p.NotRecognized} {
			for _, id := range list {
				referenced[id] = true
			}
		}
	}
	var rows []string
	for _, row := range r.ProtectionFormCatalog.Rows {
		rows = append(rows, row.ID)
	}
	if listed != 2 || len(rows) != len(referenced) || !slices.IsSorted(rows) {
		t.Fatalf("catalog rows %v, referenced %v", rows, referenced)
	}

	// The saved recommendation names the forms by summary and ID.
	html, err := os.ReadFile(filepath.Join(dir, "findings.html"))
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range r.Findings {
		action := ""
		for _, a := range f.Recommendations.Actions {
			if strings.Contains(a, "protection_form_catalog") {
				action = a
			}
		}
		if (r.Uses[i].ProtectionForms != nil) != (action != "") {
			t.Fatalf("%s: action %q", r.Uses[i].Kind, action)
		}
		if r.Uses[i].Kind == "xss_candidate" && (!strings.Contains(action, "(xss.js.escape-html)") || !strings.Contains(action, "and 3 more")) {
			t.Fatalf("XSS action %q", action)
		}
	}
	if !strings.Contains(string(html), "xss.js.escape-html") {
		t.Fatal("HTML omits the action")
	}
	var sarif bytes.Buffer
	saved := filepath.Join(t.TempDir(), "findings.json")
	if err := os.WriteFile(saved, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"--export-sarif", saved}, &sarif, &bytes.Buffer{}); code != exitOK || !strings.Contains(sarif.String(), `"scan.protectionForms"`) {
		t.Fatal("SARIF omits scan.protectionForms")
	}

	type obj = map[string]any
	edit := func(mutate func(report obj)) []byte {
		var report obj
		if err := json.Unmarshal(data, &report); err != nil {
			t.Fatal(err)
		}
		mutate(report)
		out, err := json.Marshal(report)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	catalog := func(report obj) obj { return report["protection_form_catalog"].(obj) }
	catalogRows := func(report obj) []any { return catalog(report)["rows"].([]any) }
	for name, tc := range map[string]struct {
		mutate func(obj)
		valid  bool
	}{
		"missing row":      {func(r obj) { catalog(r)["rows"] = catalogRows(r)[1:] }, false},
		"unsorted rows":    {func(r obj) { rows := catalogRows(r); rows[0], rows[1] = rows[1], rows[0] }, false},
		"duplicate row":    {func(r obj) { catalog(r)["rows"] = append(catalogRows(r), catalogRows(r)[len(catalogRows(r))-1]) }, false},
		"unreferenced row": {func(r obj) { row := catalogRows(r)[0].(obj); row["id"] = "zz.unreferenced" }, false},
		"digest":           {func(r obj) { catalog(r)["sha256"] = "ABC" }, false},
		"no catalog":       {func(r obj) { delete(r, "protection_form_catalog") }, false},
		"unknown source":   {func(r obj) { firstForms(r)["context_source"] = "guess" }, false},
		"wrong basis": {func(r obj) {
			p := firstForms(r)
			p["judged"], p["not_recognized"] = p["not_recognized"], []any{}
		}, false},
		"older report": {func(r obj) {
			delete(r, "protection_form_catalog")
			for _, u := range r["uses"].([]any) {
				delete(u.(obj), "protection_forms")
			}
		}, true},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := analysis.ReadSaved(edit(tc.mutate)); (err == nil) != tc.valid {
				t.Fatalf("valid = %v: %v", err == nil, err)
			}
		})
	}
}

// firstForms returns the protection_forms of the first use that has them.
func firstForms(report map[string]any) map[string]any {
	for _, u := range report["uses"].([]any) {
		if p, ok := u.(map[string]any)["protection_forms"].(map[string]any); ok {
			return p
		}
	}
	return nil
}
