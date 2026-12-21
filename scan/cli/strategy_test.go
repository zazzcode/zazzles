package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/judge"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

// strategyApps are synthetic applications with one request value in shell
// command text each, in three languages.
var strategyApps = map[string]map[string]string{
	"javascript": {"server.js": `const express=require('express');const {exec}=require('child_process');const app=express();
app.get('/ping',(req,res)=>{exec('ping -c 1 '+req.query.host,()=>{});res.end()});`},
	"python": {"app.py": `import os
from flask import Flask, request
app = Flask(__name__)
@app.get('/ping')
def ping():
    os.system('ping -c 1 ' + request.args.get('host'))
    return 'ok'
`},
	"php": {"ping.php": `<?php
system('ping -c 1 ' . $_GET['host']);
`},
}

// strategyStubClient answers every question of the command and SQL
// protocols as a finding would: request text reaches the operation.
func strategyStubClient(t *testing.T) func(string, string, string) (*judge.Client, error) {
	t.Helper()
	values := map[string]string{"shell_syntax_protection": "vulnerable", "executable_control": "not_applicable", "argument_control": "not_applicable",
		"protection_coverage": "incomplete", "guard_bypass": "not_applicable", "validation": "uncertain", "protection": "insufficient",
		"injection_protection": "vulnerable", "operation": "runs_sql", "request_control": "statement_text"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Questions []struct {
				Name string `json:"name"`
			} `json:"questions"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		answers := []map[string]any{}
		for _, q := range body.Questions {
			choice := values[q.Name]
			if strings.HasPrefix(q.Name, "resolve_") {
				choice = "cite_none"
			}
			answers = append(answers, map[string]any{"name": q.Name, "type": "choice", "choice": choice,
				"probabilities": []map[string]any{{"value": choice, "probability": 0.9}}, "confidence": 0.5})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"model": "fixture-model", "answers": answers})
	}))
	t.Cleanup(server.Close)
	return func(provider, model, key string) (*judge.Client, error) {
		c, err := judge.New(provider, model, "synthetic-key")
		if err == nil {
			c.UseEndpoint(server.URL, server.Client())
		}
		return c, err
	}
}

// judgedStrategyReport scans files, under the relative root label app, with
// the local stub judge and returns the saved findings bytes.
func judgedStrategyReport(t *testing.T, files map[string]string) []byte {
	t.Helper()
	t.Setenv("SCAN_FINDINGS_DIR", "")
	t.Setenv("JUDGE_SKIP_FAMILY", "")
	t.Setenv("JUDGE_ONLY_FAMILY", "")
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, source := range files {
		if err := os.MkdirAll(filepath.Join(parent, "app"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(parent, "app", name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(parent)
	old := newJudgeClient
	newJudgeClient = strategyStubClient(t)
	t.Cleanup(func() { newJudgeClient = old })
	t.Setenv("OPENAI_API_KEY", "synthetic-key")
	outDir := t.TempDir()
	var out, errOut bytes.Buffer
	if code := run([]string{"--analyze", "--judge", "openai", "--judge-model", "gpt-6-luna", "--only-family", "command,sql", "--output-dir", outDir, "app"}, &out, &errOut); code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var found []string
	_ = filepath.WalkDir(outDir, func(path string, d os.DirEntry, err error) error {
		if err == nil && d.Name() == "findings.json" {
			found = append(found, path)
		}
		return nil
	})
	if len(found) != 1 {
		t.Fatalf("findings files: %v", found)
	}
	raw, err := os.ReadFile(found[0])
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// commandFinding returns the command finding of a saved report and its index.
func commandFinding(t *testing.T, r *analysis.AnalysisReport) (analysis.Finding, int) {
	t.Helper()
	for i, f := range r.Findings {
		if r.Uses[i].Kind == "command_execution_candidate" {
			return f, i
		}
	}
	t.Fatal("no command finding")
	return analysis.Finding{}, -1
}

// TestStrategyIsLanguageNeutral is AC-5: the same kind and answers in
// JavaScript, Python and PHP get the same strategy through the real scanner.
func TestStrategyIsLanguageNeutral(t *testing.T) {
	var first []byte
	for _, language := range []string{"javascript", "python", "php"} {
		saved, err := analysis.ReadSaved(judgedStrategyReport(t, strategyApps[language]))
		if err != nil {
			t.Fatalf("%s: %v", language, err)
		}
		f, _ := commandFinding(t, saved)
		if f.Status != "confirmed_vulnerability" || f.Strategy == nil || f.Strategy.Primary == nil || *f.Strategy.Primary != "constrain-the-process-call" ||
			*f.Strategy.Basis != analysis.StrategyBasisAnswer || f.Strategy.Matched["shell_syntax_protection"] != "vulnerable" {
			t.Fatalf("%s: %s %+v", language, f.Status, f.Strategy)
		}
		got, _ := json.Marshal(f.Strategy)
		if first == nil {
			first = got
		} else if !bytes.Equal(first, got) {
			t.Errorf("%s strategy %s differs from %s", language, got, first)
		}
	}
}

// savedStrategyCase edits the strategy object of the command finding.
type savedStrategyCase struct {
	name string
	edit func(map[string]any)
}

// savedStrategyMalformed lists the saved strategies both readers reject. The
// Agent's TestSavedStrategy applies the same edits.
var savedStrategyMalformed = []savedStrategyCase{
	{"ID with other characters", func(s map[string]any) { s["primary"] = "Constrain_the_process_call" }},
	{"ID over 64 characters", func(s map[string]any) { s["primary"] = strings.Repeat("a", 65) }},
	{"ID with a doubled hyphen", func(s map[string]any) { s["primary"] = "constrain--the-process-call" }},
	{"basis outside the list", func(s map[string]any) { s["basis"] = "guess" }},
	{"reason outside the list", func(s map[string]any) {
		s["primary"], s["basis"], s["matched"], s["reason"] = nil, nil, map[string]any{}, "because"
	}},
	{"three also", func(s map[string]any) { s["also"] = []any{"a-first-strategy", "a-second-strategy", "a-third-strategy"} }},
	{"another strategy of the table as primary", func(s map[string]any) { s["primary"] = "bind-values" }},
	{"another strategy of the table in also", func(s map[string]any) { s["also"] = []any{"bind-values"} }},
	{"also repeats the primary", func(s map[string]any) { s["also"] = []any{"constrain-the-process-call"} }},
	{"matched differs from the saved answer", func(s map[string]any) {
		s["matched"] = map[string]any{"shell_syntax_protection": "protected"}
	}},
	{"matched names an unsaved answer", func(s map[string]any) {
		s["matched"] = map[string]any{"executable_control": "unsafe"}
	}},
	{"established does not fit the status", func(s map[string]any) { s["established"] = false }},
	{"a primary beside a reason", func(s map[string]any) { s["reason"] = "no_strategy_for_kind" }},
	{"missing member", func(s map[string]any) { delete(s, "matched") }},
	{"null also", func(s map[string]any) { s["also"] = nil }},
	{"unknown member", func(s map[string]any) { s["note"] = "x" }},
}

// TestSavedStrategy is the scanner half of AC-6: the saved-report reader
// accepts a new report, an older report without strategies and an ID this
// build does not know, and rejects each malformed strategy.
func TestSavedStrategy(t *testing.T) {
	raw := judgedStrategyReport(t, strategyApps["javascript"])
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatalf("new report: %v", err)
	}
	_, index := commandFinding(t, saved)
	edit := func(change func(report map[string]any)) []byte {
		var report map[string]any
		if err := json.Unmarshal(raw, &report); err != nil {
			t.Fatal(err)
		}
		change(report)
		out, err := json.Marshal(report)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	strategyOf := func(report map[string]any) map[string]any {
		return report["findings"].([]any)[index].(map[string]any)["strategy"].(map[string]any)
	}
	older := edit(func(report map[string]any) {
		for _, f := range report["findings"].([]any) {
			delete(f.(map[string]any), "strategy")
		}
	})
	unknown := edit(func(report map[string]any) { strategyOf(report)["primary"] = "a-strategy-of-a-later-build" })
	for name, input := range map[string][]byte{"older report": older, "unknown ID": unknown} {
		if _, err := analysis.ReadSaved(input); err != nil {
			t.Errorf("%s rejected: %v", name, err)
		}
	}
	for _, tc := range savedStrategyMalformed {
		input := edit(func(report map[string]any) { tc.edit(strategyOf(report)) })
		if _, err := analysis.ReadSaved(input); err == nil {
			t.Errorf("%s accepted", tc.name)
		}
	}
	null := edit(func(report map[string]any) { report["findings"].([]any)[index].(map[string]any)["strategy"] = nil })
	if _, err := analysis.ReadSaved(null); err == nil {
		t.Error("null strategy accepted")
	}
}

// TestSARIFStrategy carries the saved strategy on each SARIF result.
func TestSARIFStrategy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "findings.json")
	if err := os.WriteFile(path, judgedStrategyReport(t, strategyApps["php"]), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--export-sarif", path}, &out, &errOut); code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	var sarif struct {
		Runs []struct {
			Results []struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(out.Bytes(), &sarif); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, result := range sarif.Runs[0].Results {
		var kind string
		var strategy analysis.StrategyChoice
		_ = json.Unmarshal(result.Properties["scan.kind"], &kind)
		if kind != "command_execution_candidate" {
			continue
		}
		if err := json.Unmarshal(result.Properties["scan.strategy"], &strategy); err != nil || strategy.Primary == nil || *strategy.Primary != "constrain-the-process-call" {
			t.Fatalf("SARIF strategy %s: %v", result.Properties["scan.strategy"], err)
		}
		found = true
	}
	if !found {
		t.Fatal("no command result in SARIF")
	}
}

var updateStrategyCapture = flag.Bool("update-strategy-capture", false, "rewrite the judged strategy capture that the Agent reader tests read")

const strategyCaptureFile = "testdata/strategy-capture/findings.json"

// strategyCaptureApp holds a shell command built from request text and two
// SQL statements built from it: one through a driver contract, one as text.
var strategyCaptureApp = map[string]string{"server.js": `const express=require('express');const {exec}=require('child_process');const mysql=require('mysql');
const db=mysql.createConnection({});const app=express();
app.get('/ping',(req,res)=>{exec('ping -c 1 '+req.query.host,()=>{});res.end()});
app.get('/item',(req,res)=>{db.query('SELECT * FROM item WHERE id = '+req.query.id,(e,rows)=>res.json(rows))});
`}

// strategyCaptureLanguages are the same command and SQL statement text in
// Python and PHP, pinned beside the JavaScript capture so that an installed
// tool can be checked on a saved pair from each language.
var strategyCaptureLanguages = map[string]map[string]string{
	"testdata/strategy-capture/python/findings.json": {"app.py": `import os
import sqlite3
from flask import Flask, request
app = Flask(__name__)
db = sqlite3.connect('app.db')
@app.route('/ping')
def ping():
    os.system('ping -c 1 ' + request.args.get('host'))
    return 'ok'
@app.route('/item')
def item():
    return str(db.execute('SELECT * FROM item WHERE id = ' + request.args.get('id')).fetchall())
`},
	"testdata/strategy-capture/php/findings.json": {"item.php": `<?php
system('ping -c 1 ' . $_GET['host']);
$db = mysqli_connect('localhost', 'app', '', 'app');
$rows = mysqli_query($db, 'SELECT * FROM item WHERE id = ' . $_GET['id']);
`},
}

// TestStrategyCapture pins a judged report of the current scanner for the
// Agent's reader and packet tests, which cannot import the scanner. It fails
// when the scanner's output moves; -update-strategy-capture rewrites it.
func TestStrategyCapture(t *testing.T) {
	// Each scan changes the working directory, so resolve every path first.
	files := append([]string{strategyCaptureFile}, slices.Sorted(maps.Keys(strategyCaptureLanguages))...)
	paths := map[string]string{}
	for _, file := range files {
		path, err := filepath.Abs(file)
		if err != nil {
			t.Fatal(err)
		}
		paths[file] = path
	}
	pinStrategyCapture(t, strategyCaptureFile, paths[strategyCaptureFile], strategyCaptureApp)
	for _, file := range files[1:] {
		t.Run(filepath.Base(filepath.Dir(file)), func(t *testing.T) {
			pinStrategyCapture(t, file, paths[file], strategyCaptureLanguages[file])
		})
	}
}

func pinStrategyCapture(t *testing.T, file, path string, app map[string]string) {
	t.Helper()
	raw := judgedStrategyReport(t, app)
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	primaries := map[string]bool{}
	for _, f := range saved.Findings {
		if f.Status == "confirmed_vulnerability" && f.Strategy != nil && f.Strategy.Primary != nil {
			primaries[*f.Strategy.Primary] = true
		}
	}
	if !primaries["constrain-the-process-call"] || !primaries["bind-values"] {
		t.Fatalf("capture lacks a confirmed command and SQL strategy: %v", primaries)
	}
	if *updateStrategyCapture {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(want, raw) {
		t.Fatalf("%s differs from the scanner's output; run go test ./scan/cli -run TestStrategyCapture -update-strategy-capture", file)
	}
}

// TestStrategyTableOfSavedReport serves AC-10 of the strategy index and runs
// only when asked: it re-enriches a saved report offline with this build, as
// --export-sarif does, and writes one tab-separated row per finding, grouped
// members included, then the count of established findings per strategy.
//
//	SCAN_STRATEGY_TABLE_REPORT=/private/findings.json SCAN_STRATEGY_TABLE_OUTPUT=/private/table.tsv \
//	    go test ./scan/cli -run TestStrategyTableOfSavedReport -count=1
func TestStrategyTableOfSavedReport(t *testing.T) {
	in, out := os.Getenv("SCAN_STRATEGY_TABLE_REPORT"), os.Getenv("SCAN_STRATEGY_TABLE_OUTPUT")
	if in == "" || out == "" {
		t.Skip("set SCAN_STRATEGY_TABLE_REPORT and SCAN_STRATEGY_TABLE_OUTPUT to tabulate a saved report")
	}
	raw, err := os.ReadFile(in)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := analysis.ReadSaved(raw)
	if err != nil {
		t.Fatal(err)
	}
	reportpkg.Enrich(saved)
	var b strings.Builder
	b.WriteString("finding_id\tkind\tstatus\tgrouped_into\tprimary\talso\tbasis\tmatched\treason\n")
	counts := map[string]int{}
	missing := 0
	text := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	for i, f := range saved.Findings {
		s := f.Strategy
		matched, _ := json.Marshal(s.Matched)
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", f.ID, saved.Uses[i].Kind, f.Status, f.GroupedInto,
			text(s.Primary), strings.Join(s.Also, ","), text(s.Basis), matched, text(s.Reason))
		if s.Established {
			if s.Primary == nil {
				missing++
			}
			counts[text(s.Primary)]++
		}
	}
	b.WriteString("\nestablished findings by primary strategy\n")
	ids := make([]string, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		fmt.Fprintf(&b, "%s\t%d\n", id, counts[id])
	}
	fmt.Fprintf(&b, "established findings without a primary\t%d\n", missing)
	if err := os.WriteFile(out, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
