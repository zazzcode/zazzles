package pipeline

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/internal/sensitivefields/fieldstest"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/judge"
)

// logApps are small handlers that log the request field NAME.
var logApps = map[string]struct{ file, head, log string }{
	"javascript": {"app.js", "const express = require('express');\nconst app = express();\n", "app.post('/NAME', (req, res) => { console.log(req.body.NAME); res.end('ok'); });\n"},
	"typescript": {"app.ts", "import express from 'express';\nconst app = express();\n", "app.post('/NAME', (req: express.Request, res: express.Response) => { console.log(req.body.NAME); res.end('ok'); });\n"},
	"python":     {"app.py", "from flask import Flask, request\napp = Flask(__name__)\n", "@app.post('/NAME')\ndef log_NAME():\n    print(request.form['NAME'])\n    return 'ok'\n"},
	"php":        {"index.php", "<?php\n", "error_log($_POST['NAME']);\n"},
}

// logRecords returns the log record of each name that has one.
func logRecords(t *testing.T, root, language string, names []string) (map[string]analysis.CandidateUse, *analysis.AnalysisReport) {
	t.Helper()
	app := logApps[language]
	text := app.head
	for _, name := range names {
		text += strings.ReplaceAll(app.log, "NAME", name)
	}
	if err := os.WriteFile(filepath.Join(root, app.file), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]analysis.CandidateUse{}
	for _, u := range r.Uses {
		if u.Kind != "log_sink_candidate" {
			continue
		}
		for _, name := range names {
			if strings.HasSuffix(u.Sink.Text, "."+name+")") || strings.Contains(u.Sink.Text, "'"+name+"'") {
				found[name] = u
			}
		}
	}
	return found, r
}

func fieldHint(u analysis.CandidateUse) string {
	for _, g := range u.Gaps {
		if g.Kind == "log_sensitive_field_hint" {
			return g.Detail
		}
	}
	return ""
}

func TestScannerUsesTheSharedList(t *testing.T) {
	for _, tc := range fieldstest.Cases(t) {
		t.Run(tc.Name, func(t *testing.T) {
			root := t.TempDir()
			tc.Write(t, root)
			dir, err := os.OpenRoot(root)
			if err != nil {
				t.Fatal(err)
			}
			defer dir.Close()
			list := sensitivefields.Load(dir, nil)
			names := append(slices.Concat(tc.Credentials, tc.Personal, tc.NotFound), fieldstest.Marker)
			found, r := logRecords(t, root, "javascript", names)
			if got, want := fmt.Sprintf("%+v", *r.SensitiveFields), fmt.Sprintf("%+v", list.Summary()); got != want {
				t.Errorf("report has %s, want %s", got, want)
			}
			for hint, names := range map[string][]string{"credential": tc.Credentials, "personal-data": tc.Personal} {
				for _, name := range names {
					m, _ := list.Match(name)
					if u := found[name]; !strings.Contains(fieldHint(u), hint+" field") || !slices.Equal(u.SensitiveFieldEntries, []string{m.Entry}) {
						t.Errorf("%s: want %s by %s, got %v %v", name, hint, m.Entry, u.Gaps, u.SensitiveFieldEntries)
					}
				}
			}
			for _, name := range append(tc.NotFound, fieldstest.Marker) {
				if u, ok := found[name]; ok {
					t.Errorf("%s has a record: %v", name, u.Gaps)
				}
			}
		})
	}
}

func TestProjectNamesInEveryLanguage(t *testing.T) {
	for language := range logApps {
		t.Run(language, func(t *testing.T) {
			names := []string{"memberPin", "email", "phone"}
			with, without := t.TempDir(), t.TempDir()
			text := string(sensitivefields.FoundationFile())
			text = strings.Replace(text, "credentials:\n", "credentials:\n  - \"*_pin\"\n", 1)
			text = strings.Replace(text, "  - \"*_phone_*\"\n", "", 1)
			fieldstest.Case{New: text}.Write(t, with)

			before, r := logRecords(t, without, language, names)
			if len(before) != 2 || fieldHint(before["email"]) == "" || fieldHint(before["phone"]) == "" || r.SensitiveFields.Source != sensitivefields.FromFoundation {
				t.Fatalf("foundation list: %v", before)
			}
			after, r := logRecords(t, with, language, names)
			if len(after) != 2 || !slices.Equal(after["memberPin"].SensitiveFieldEntries, []string{"*_pin"}) || !slices.Equal(r.SensitiveFields.Missing, []string{"*_phone_*"}) {
				t.Fatalf("project list: %v, missing %v", after, r.SensitiveFields.Missing)
			}

			// The saved fields are for people: the request does not have them.
			client, err := judge.New("openai", "fixture-model", "synthetic-key")
			if err != nil {
				t.Fatal(err)
			}
			request := func(u analysis.CandidateUse) []byte {
				trace, err := client.Preview(u)
				if err != nil && language == "php" {
					return []byte(err.Error()) // no request exists for a log record of plain PHP
				}
				if err != nil {
					t.Fatal(err)
				}
				return trace.Request
			}
			use := after["email"]
			if len(use.SensitiveFieldEntries) == 0 {
				t.Fatal("no entry to leave out")
			}
			bare := use
			bare.SensitiveFieldEntries = nil
			if got := request(use); !bytes.Equal(got, request(bare)) || !bytes.Equal(got, request(before["email"])) {
				t.Fatal("the request to the decision model changed")
			}
		})
	}
}

// A header and a cookie are decided by their place, also when the project's
// list has none of their names.
func TestHeadersAndCookiesNeedNoList(t *testing.T) {
	root := writeFixture(t, map[string]string{
		sensitivefields.File: "version: 1\n",
		"app.js": `const express = require('express');
const app = express();
app.get('/a', (req, res) => { console.log(req.headers.authorization); res.end(); });
app.get('/b', (req, res) => { console.log(req.cookies.theme); res.end(); });
app.get('/c', (req, res) => { console.log(req.headers['x-email']); res.end(); });
`})
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	var gaps []string
	for _, u := range r.Uses {
		if u.Kind == "log_sink_candidate" {
			for _, g := range u.Gaps {
				if g.Kind == "log_protocol_credential" || g.Kind == "log_sensitive_field_hint" {
					gaps = append(gaps, g.Kind)
				}
			}
			if u.SensitiveFieldEntries != nil {
				t.Errorf("entries %v", u.SensitiveFieldEntries)
			}
		}
	}
	slices.Sort(gaps)
	if want := []string{"log_protocol_credential", "log_sensitive_field_hint"}; !slices.Equal(gaps, want) {
		t.Fatalf("records: %v", gaps)
	}
}
