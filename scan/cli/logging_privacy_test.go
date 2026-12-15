package cli

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	reportpkg "github.com/zazzcode/zazzles/scan/internal/report"
)

func TestDeclaredLoggingPrivacy(t *testing.T) {
	const event = "fixture login attempt"
	for _, language := range []struct {
		name, file, method, route, template, original, fixed, shadowed, conditional, extra, duplicate string
	}{
		{"javascript", "app.js", "POST", "/login", "const express = require('express'); const app = express(); app.post('/login', (req, res) => { OP; res.send('done'); });",
			"console.log(req.body.opaque)", "console.log('fixture login attempt')", "const console = { log() {} }; console.log('fixture login attempt')",
			"if (req.body.opaque) console.log('fixture login attempt')", "console.log('fixture login attempt', req.body.other)", "console.log('fixture login attempt'); console.log('fixture login attempt')"},
		{"typescript", "app.ts", "POST", "/login", "const express = require('express'); const app = express(); app.post('/login', (req, res) => { OP; res.send('done'); });",
			"console.log(req.body.opaque)", "console.log('fixture login attempt')", "const console = { log() {} }; console.log('fixture login attempt')",
			"if (req.body.opaque) console.log('fixture login attempt')", "console.log('fixture login attempt', req.body.other)", "console.log('fixture login attempt'); console.log('fixture login attempt')"},
		{"python", "app.py", "POST", "/login", "from flask import Flask, request\napp = Flask(__name__)\n@app.post('/login')\ndef login():\n    OP\n    return 'done'\n",
			"print(request.form['opaque'])", "print('fixture login attempt')", "print = lambda x: None\n    print('fixture login attempt')",
			"if request.form.get('opaque'): print('fixture login attempt')", "print('fixture login attempt', request.form.get('other'))", "print('fixture login attempt'); print('fixture login attempt')"},
		{"php", "index.php", "FILE", "/index.php", "<?php\nOP;\necho 'done';\n",
			"error_log($_POST['opaque'])", "error_log('fixture login attempt')", "namespace Fixture; function error_log($s) {} error_log('fixture login attempt')",
			"if (isset($_POST['opaque'])) error_log('fixture login attempt')", "error_log('fixture login attempt', $_POST['other'])", "error_log('fixture login attempt'); error_log('fixture login attempt')"},
	} {
		t.Run(language.name, func(t *testing.T) {
			for _, scenario := range []struct {
				name, body, outcome string
			}{
				{"declared opaque input", language.original, "declared_input"},
				{"fixed literal", language.fixed, "approved_event"},
				{"missing", "", ""},
				{"shadowed", language.shadowed, ""},
				{"conditional", language.conditional, ""},
				{"extra argument", language.extra, ""},
				{"duplicate", language.duplicate, ""},
			} {
				t.Run(scenario.name, func(t *testing.T) {
					root := t.TempDir()
					writeCoverageFixture(t, root, language.file, strings.Replace(language.template, "OP", scenario.body, 1))
					checks := filepath.Join(t.TempDir(), "checks.json")
					decl := `[{"id":"logging-privacy:login","selector":{"kind":"http","method":"METHOD","path":"ROUTE","registration_file":"FILE"},"kind":"logging_privacy","fields":["opaque"],"logging_privacy":{"approved_event":"EVENT"}}]`
					decl = strings.NewReplacer("METHOD", language.method, "ROUTE", language.route, "FILE", language.file, "EVENT", event).Replace(decl)
					writeCoverageFixture(t, filepath.Dir(checks), filepath.Base(checks), decl)
					manifest, report, bundle := buildCoverageTestRun(t, root, "--checks", checks)
					if _, err := reportpkg.ValidateRun(bundle); err != nil {
						t.Fatalf("saved coverage rejected: %v", err)
					}
					var run analysis.RunManifest
					decodeCoverageFixture(t, manifest, &run)
					var wire struct {
						CheckMatches []struct {
							LoggingPrivacy *struct {
								Outcome string `json:"outcome"`
							} `json:"logging_privacy"`
						} `json:"check_matches"`
					}
					decodeCoverageFixture(t, report, &wire)
					if len(wire.CheckMatches) != 1 || wire.CheckMatches[0].LoggingPrivacy == nil ||
						wire.CheckMatches[0].LoggingPrivacy.Outcome != scenario.outcome {
						t.Fatalf("missing or incorrect saved logging witness: %+v", wire.CheckMatches)
					}
					found := 0
					for _, row := range run.Coverage.Rows {
						if row.CheckID != nil && *row.CheckID == "logging-privacy:login" {
							found++
							if row.Complete != (scenario.outcome != "") || row.State == "checked_zero" ||
								row.Complete && row.State != "observed" {
								t.Fatalf("incorrect logging row: %+v", row)
							}
						}
					}
					if found != 1 || !slices.Contains(run.Limits, "git_observation_unavailable") {
						t.Fatalf("want one check and no independent Git binding, got %d, %v", found, run.Limits)
					}
				})
			}
		})
	}
}

func TestLoggingPrivacyPolicyAndSavedProof(t *testing.T) {
	const fixed = "[auth] login attempt user=[REDACTED] password=[REDACTED]"
	const template = "const express=require('express'); const app=express(); app.post('/login', (req,res)=>{ BODY; res.send('done'); });"
	const policy = `[{"id":"logging-privacy:login","selector":{"kind":"http","method":"POST","path":"/login","registration_file":"app.js"},"kind":"logging_privacy","fields":["opaque","alias"],"logging_privacy":{"approved_event":"EVENT"}}]`
	for _, tc := range []struct {
		name, body, declared, event, want string
	}{
		{"two aliases", "const x=req.body.opaque; const y=req.body.alias; console.log(`login ${x} ${y}`)", policy, fixed, "declared_input"},
		{"partial fields", "console.log(req.body.opaque)", policy, fixed, ""},
		{"literal markers", "console.log('" + fixed + "')", policy, fixed, "approved_event"},
		{"asterisk marker", "console.log('VALUE REDACTED ****')", policy, "VALUE REDACTED ****", "approved_event"},
		{"optional call", "console.log?.('event')", policy, "event", ""},
		{"optional member", "console?.log('event')", policy, "event", ""},
		{"wrong marker", "console.log('VALUE REDACTED ***')", policy, "VALUE REDACTED ****", ""},
		{"literal prefix with extra value", "console.log('" + fixed + "', req.body.other)", policy, fixed, ""},
		{"opaque computed key", "const field='opaque'; console.log(req.body[field])", strings.Replace(policy, `,"alias"`, "", 1), fixed, ""},
		{"government and local fields", "console.log(`login ${req.body.ssn} ${req.body.itin} ${req.body.ein} ${req.body.local_tax_id} ${req.body.opaque}`)", strings.Replace(policy, `"opaque","alias"`, `"ssn","itin","ein","local_tax_id","opaque"`, 1), fixed, "declared_input"},
		{"existing logging use", "console.log(req.body.password)", strings.Replace(policy, `"opaque","alias"`, `"password"`, 1), fixed, "declared_input"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeCoverageFixture(t, root, "app.js", strings.Replace(template, "BODY", tc.body, 1))
			checks := filepath.Join(t.TempDir(), "checks.json")
			writeCoverageFixture(t, filepath.Dir(checks), filepath.Base(checks), strings.Replace(tc.declared, "EVENT", tc.event, 1))
			manifest, findings, bundle := buildCoverageTestRun(t, root, "--checks", checks)
			validateCoveragePair(t, bundle, manifest, "")
			var r analysis.AnalysisReport
			decodeCoverageFixture(t, findings, &r)
			if len(r.CheckMatches) != 1 || r.CheckMatches[0].LoggingPrivacy == nil || r.CheckMatches[0].LoggingPrivacy.Outcome != tc.want {
				t.Fatalf("want %q for the declared caller", tc.want)
			}
			witness := r.CheckMatches[0].LoggingPrivacy
			_, plain, _ := buildCoverageTestRun(t, root)
			var noCheck analysis.AnalysisReport
			decodeCoverageFixture(t, plain, &noCheck)
			if len(noCheck.CheckMatches) != 0 || len(noCheck.Uses) != len(r.Uses) {
				t.Fatal("opt-in check changed ordinary findings")
			}
			for i := range r.Uses {
				if r.Uses[i].ID != noCheck.Uses[i].ID || r.Uses[i].Kind != noCheck.Uses[i].Kind {
					t.Fatal("opt-in check changed an ordinary use identity")
				}
			}
			if tc.name == "existing logging use" {
				var m analysis.RunManifest
				decodeCoverageFixture(t, manifest, &m)
				use := slices.IndexFunc(r.Uses, func(u analysis.CandidateUse) bool {
					return u.ID == witness.UseID && u.Kind == "log_sink_candidate"
				})
				claim := slices.IndexFunc(m.Claims, func(c analysis.RunClaim) bool { return c.UseID == witness.UseID })
				if witness.UseID == "" || use < 0 || claim < 0 || len(m.Claims[claim].CoverageRowIDs) != 2 {
					t.Fatalf("declared row must retain reciprocal original use and claim: linked=%t use=%d claim=%d", witness.UseID != "", use, claim)
				}
				witness.UseID = ""
				r.CheckMatches[0].UseCount = 0
				rebindCoverageFindings(t, bundle, findings, m, &r)
			}
			if tc.name == "literal markers" {
				var m analysis.RunManifest
				decodeCoverageFixture(t, manifest, &m)
				for _, attack := range []struct {
					name string
					edit func(*analysis.AnalysisReport)
				}{
					{"caller", func(r *analysis.AnalysisReport) { r.CheckMatches[0].InvocationContextID += "-wrong" }},
					{"policy", func(r *analysis.AnalysisReport) { r.CheckMatches[0].LoggingPrivacy.Fields = []string{"wrong"} }},
					{"missing witness", func(r *analysis.AnalysisReport) { r.CheckMatches[0].LoggingPrivacy = nil }},
					{"literal evidence", func(r *analysis.AnalysisReport) {
						r.CheckMatches[0].LoggingPrivacy.Operation.Arguments[0].At.Text = "'wrong'"
					}},
					{"binding span", func(r *analysis.AnalysisReport) {
						r.CheckMatches[0].LoggingPrivacy.Operation.Binding.Span.StartByte++
					}},
					{"call span", func(r *analysis.AnalysisReport) {
						r.CheckMatches[0].LoggingPrivacy.Operation.Call.Span.EndByte++
					}},
					{"omitted argument", func(r *analysis.AnalysisReport) {
						def := &r.Callables[0].Definition
						op := r.CheckMatches[0].LoggingPrivacy.Operation
						def.Text = strings.Replace(def.Text, "'); res.send", "',1);es.send", 1)
						op.Call.Span.EndByte += 2
					}},
					{"binding anchor", func(r *analysis.AnalysisReport) {
						r.CheckMatches[0].LoggingPrivacy.Operation.Binding.Span.File = "unknown.js"
					}},
				} {
					t.Run(attack.name, func(t *testing.T) {
						var edited analysis.AnalysisReport
						decodeCoverageFixture(t, findings, &edited)
						attack.edit(&edited)
						rebindCoverageFindings(t, bundle, findings, m, &edited)
					})
				}
			}
		})
	}
}

func TestLoggingPrivacyAmbiguityAndInvalidDeclarations(t *testing.T) {
	root := t.TempDir()
	writeCoverageFixture(t, root, "app.js", `const express=require('express'); const app=express();
app.post('/login', (req,res)=>{ console.log("fixed"); res.send("a"); });
app.post('/login', (req,res)=>{ console.log("fixed"); res.send("b"); });`)
	checks := filepath.Join(t.TempDir(), "checks.json")
	policy := `[{"id":"logging-privacy:login","selector":{"kind":"http","method":"POST","path":"/login","registration_file":"app.js"},"kind":"logging_privacy","fields":["opaque"],"logging_privacy":{"approved_event":"fixed"}}]`
	writeCoverageFixture(t, filepath.Dir(checks), filepath.Base(checks), policy)
	manifest, findings, bundle := buildCoverageTestRun(t, root, "--checks", checks)
	validateCoveragePair(t, bundle, manifest, "")
	var r analysis.AnalysisReport
	var m analysis.RunManifest
	decodeCoverageFixture(t, findings, &r)
	decodeCoverageFixture(t, manifest, &m)
	if len(r.CheckMatches) != 2 || r.CheckMatches[0].LoggingPrivacy.Outcome != "" || r.CheckMatches[1].LoggingPrivacy.Outcome != "" {
		t.Fatal("ambiguous registration unexpectedly completed")
	}
	r.CheckMatches = r.CheckMatches[:1]
	rebindCoverageFindings(t, bundle, findings, m, &r)
	for _, edit := range []struct{ old, replacement string }{
		{`,"registration_file":"app.js"`, ""},
		{`"opaque"`, `"opaque","opaque"`},
		{`"approved_event":"fixed"`, `"approved_event":"fixed","approved_event":"other"`},
		{`"approved_event":"fixed"`, `"Approved_Event":"fixed"`},
		{`"approved_event":"fixed"`, `"approved_event":"fixed","unexpected":true`},
		{`"approved_event":"fixed"`, `"approved_event":"fixed ${value}"`},
	} {
		writeCoverageFixture(t, filepath.Dir(checks), filepath.Base(checks), strings.Replace(policy, edit.old, edit.replacement, 1))
		if _, err := loadChecks(checks); err == nil {
			t.Fatalf("accepted malformed declaration containing %s", edit.replacement)
		}
	}
}
