package langjs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The names and module spellings below are written out on purpose: the test must not take
// them from the code under test. The last names of each list are controls: members and
// spellings that are no row, which must keep giving no record.
var (
	nodeShapeCommandNames = strings.Fields(`exec execSync execFile execFileSync spawn spawnSync fork zzz`)
	nodeShapeFSNames      = strings.Fields(`
		readFile readFileSync writeFile writeFileSync appendFile appendFileSync createReadStream createWriteStream
		unlink unlinkSync rm rmSync open openSync copyFile copyFileSync rename renameSync
		readdir readdirSync stat statSync lstat lstatSync
		existsSync realpathSync watch mkdir access zzz`)
	// The members that the binding projects call. Every member is called in the form projects.
	nodeShapeFSBindingNames = strings.Fields(`readFile readFileSync rename open statSync createReadStream existsSync zzz`)

	nodeShapeCommandModules  = strings.Fields(`child_process node:child_process ./child_process child_process/promises other-lib`)
	nodeShapeFSModules       = strings.Fields(`fs node:fs fs/promises node:fs/promises ./fs fs-extra node:fs/other`)
	nodeShapePracticeModules = strings.Fields(`child_process node:child_process fs node:fs fs/promises node:fs/promises zlib node:zlib path fs-extra ./fs`)
)

// A nodeShapeBinding is one way in which a file binds a module and calls its member K.
// head has S for the module spelling, NAMES for the members by their own names and
// RENAMED for the members with other local names; call has K for the member.
type nodeShapeBinding struct{ name, file, head, call string }

var nodeShapeBindings = []nodeShapeBinding{
	{"require", "app.js", "const m = require('S');", "m.K"},
	{"require-var", "app.js", "var m = require('S');", "m.K"},
	{"require-direct", "app.js", "", "require('S').K"},
	{"require-destructured", "app.js", "const { NAMES } = require('S');", "K"},
	{"require-destructured-renamed", "app.js", "const { RENAMED } = require('S');", "z_K"},
	{"import-default", "app.mjs", "import m from 'S';", "m.K"},
	{"import-namespace", "app.mjs", "import * as m from 'S';", "m.K"},
	{"import-named", "app.mjs", "import { NAMES } from 'S';", "K"},
	{"import-named-renamed", "app.mjs", "import { AS } from 'S';", "z_K"},
	{"import-equals", "app.ts", "import m = require('S');", "m.K"},
	{"typescript-default", "app.ts", "import m from 'S';", "m.K"},
	{"reassigned", "app.js", "let m = require('S'); m = other();", "m.K"},
	{"shadowed", "app.js", "const m = require('S');", "((m) => m.K)(other())"},
	{"unbound", "app.js", "", "m.K"},
	{"unbound-name", "app.js", "", "K"},
	// The promises object of fs.
	{"promises-member", "app.js", "const m = require('S');", "m.promises.K"},
	{"promises-direct", "app.js", "", "require('S').promises.K"},
	{"promises-alias", "app.js", "const p = require('S').promises;", "p.K"},
	{"promises-destructured", "app.js", "const { NAMES } = require('S').promises;", "K"},
	{"promises-of-destructured", "app.js", "const { promises } = require('S');", "promises.K"},
	{"promises-import-default", "app.mjs", "import m from 'S';", "m.promises.K"},
	{"promises-import-named", "app.mjs", "import { promises } from 'S';", "promises.K"},
	{"promises-import-renamed", "app.mjs", "import { promises as p } from 'S';", "p.K"},
}

// The argument forms. Q stands for the call, and A to C for three request values, so that
// the record shows which argument went to which slot.
var (
	nodeShapeCommandForms = []struct{ name, text string }{
		{"none", "Q()"},
		{"one", "Q(A)"},
		{"constant", "Q('ls')"},
		{"text", "Q('ls ' + A)"},
		{"template", "Q(`ls ${A}`)"},
		{"two", "Q(A, B)"},
		{"array", "Q(A, [B, C])"},
		{"array-constant", "Q('ls', ['-l', A])"},
		{"array-empty", "Q(A, [])"},
		{"array-spread", "Q(A, [...B])"},
		{"spread", "Q(...A)"},
		{"shell-true", "Q(A, { shell: true })"},
		{"shell-false", "Q(A, { shell: false })"},
		{"shell-text", "Q(A, { shell: '/bin/sh' })"},
		{"shell-dynamic", "Q(A, { shell: B })"},
		{"array-shell-true", "Q(A, [B], { shell: true })"},
		{"array-shell-false", "Q(A, [B], { shell: false })"},
		{"array-shell-text", "Q('ls', [A], { shell: 'cmd.exe' })"},
		{"options-other", "Q(A, { cwd: B, env: C })"},
		{"options-spread", "Q(A, { ...B })"},
		{"options-name", "Q(A, B, C)"},
		{"callback", "Q(A, (err, out) => { res.send(out) })"},
		{"array-callback", "Q(A, [B], (err, out) => { res.send(out) })"},
		{"options-callback", "Q(A, { cwd: B }, function (err, out) { res.send(out) })"},
		{"interpreter", "Q('sh', ['-c', A])"},
		{"interpreter-windows", "Q('cmd', ['/c', A])"},
		{"awaited", "await Q(A)"},
		{"result", "res.send('<p>' + Q(A) + '</p>')"},
	}
	nodeShapeFSForms = []struct{ name, text string }{
		{"none", "Q()"},
		{"one", "Q(A)"},
		{"constant", "Q('notes.txt')"},
		{"text", "Q('files/' + A)"},
		{"template", "Q(`files/${A}`)"},
		{"encoding", "Q(A, 'utf8')"},
		{"two", "Q(A, B)"},
		{"three", "Q(A, B, C)"},
		{"options", "Q(A, { encoding: B })"},
		{"callback", "Q(A, (err, data) => { res.send(data) })"},
		{"two-callback", "Q(A, B, (err, data) => { res.send(data) })"},
		{"awaited", "res.send(await Q(A))"},
		{"result", "res.send('<p>' + Q(A) + '</p>')"},
		{"result-two", "res.send('<p>' + Q('notes.txt', A) + '</p>')"},
		{"spread", "Q(...A)"},
	}
)

// The forms in which a member of the promises object of fs is called too.
var nodeShapePromisesForms = strings.Fields(`one two three callback awaited result`)

const (
	nodeModuleCallShapesGolden = "testdata/node-module-call-shapes.golden.txt"
	// With this variable set to an absolute path, the test also writes every whole report
	// to that file, so that two commits can be compared byte for byte.
	nodeModuleCallShapesReports = "ZAZZLES_NODE_SHAPES_REPORTS"
)

// TestNodeModuleCallShapes pins how the reader reads the calls of child_process and of fs:
// in each way of binding the module, for each spelling of the module, for each member and
// in each argument form. It also pins the other places that ask for these names: a stage
// of a route before the last, a helper that makes the call, a callback that the module
// calls, a document that is read from a file, and a module that only a server can load.
// It was written and green before the names moved into tables, and must pass unchanged after.
func TestNodeModuleCallShapes(t *testing.T) {
	skipUnderRace(t)
	var out []string
	reports := map[string]json.RawMessage{}
	run := func(project string, files map[string]string, next bool) {
		var root string
		if next {
			root = nextRepo(t, files)
		} else {
			root = t.TempDir()
			writeTree(t, root, files)
		}
		r, err := Analyze(root, "")
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, nodeShapeLines(project, r)...)
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		reports[project] = json.RawMessage(strings.ReplaceAll(string(raw), root, "<root>"))
	}
	values := func(text string) string {
		for _, v := range "ABC" {
			text = strings.ReplaceAll(text, string(v), "req.query."+strings.ToLower(string(v)))
		}
		return text
	}
	const prelude = "const app = express();\n"
	express := func(file string) string {
		if file == "app.js" {
			return "const express = require('express');\n"
		}
		return "import express from 'express';\n"
	}

	for _, kind := range []struct {
		name            string
		modules, names  []string
		binding         []string
		forms           []struct{ name, text string }
		promisesMembers bool
	}{
		{"command", nodeShapeCommandModules, nodeShapeCommandNames, nodeShapeCommandNames, nodeShapeCommandForms, false},
		{"fs", nodeShapeFSModules, nodeShapeFSNames, nodeShapeFSBindingNames, nodeShapeFSForms, true},
	} {
		// 1. Every way of binding, for every spelling of the module.
		for _, module := range kind.modules {
			for _, b := range nodeShapeBindings {
				if strings.HasPrefix(b.name, "promises-") && !kind.promisesMembers {
					continue
				}
				var renamed, as []string
				for _, k := range kind.binding {
					renamed, as = append(renamed, k+": z_"+k), append(as, k+" as z_"+k)
				}
				head := strings.NewReplacer("S", module, "NAMES", strings.Join(kind.binding, ", "), "RENAMED", strings.Join(renamed, ", "), "AS", strings.Join(as, ", ")).Replace(b.head)
				var src strings.Builder
				src.WriteString(express(b.file) + head + "\n" + prelude)
				for _, k := range kind.binding {
					q := strings.NewReplacer("S", module, "K", k).Replace(b.call)
					fmt.Fprintf(&src, "app.get('/%s/call', (req, res) => { %s; res.end() });\n", k, values(q+"(A, B)"))
					fmt.Fprintf(&src, "app.get('/%s/result', (req, res) => { %s });\n", k, values("res.send('<p>' + "+q+"(A) + '</p>')"))
					fmt.Fprintf(&src, "app.get('/%s/callback', (req, res) => { %s });\n", k, values(q+"(A, (err, data) => { eval(data) })"))
				}
				run(kind.name+" binding "+b.name+" "+module, map[string]string{b.file: src.String()}, false)
			}
		}
		// 2. Every member in every argument form, and with the promises object of fs.
		for _, k := range kind.names {
			var src strings.Builder
			src.WriteString(express("app.js") + "const m = require('" + kind.modules[0] + "');\n" + prelude)
			for _, form := range kind.forms {
				fmt.Fprintf(&src, "app.get('/%s', async (req, res) => { %s });\n", form.name, values(strings.ReplaceAll(form.text, "Q", "m."+k)))
				if kind.promisesMembers && slices.Contains(nodeShapePromisesForms, form.name) {
					fmt.Fprintf(&src, "app.get('/promises/%s', async (req, res) => { %s });\n", form.name, values(strings.ReplaceAll(form.text, "Q", "m.promises."+k)))
				}
			}
			run(kind.name+" forms "+k, map[string]string{"app.js": src.String()}, false)

			// 3. The other places that ask for the member.
			other := express("app.js") + "const m = require('" + kind.modules[0] + "');\nconst { " + k + " } = require('" + kind.modules[1] + "');\n" + prelude +
				// A stage before the last one: is it read as a handler of its own?
				"app.get('/stage/member', (req, res, next) => { thing." + k + "(1); eval(req.query.a); next() }, (req, res) => { res.end() });\n" +
				"app.get('/stage/name', (req, res, next) => { " + k + "(1); eval(req.query.a); next() }, (req, res) => { res.end() });\n" +
				// A helper that makes the call.
				"function helper(x) { return m." + k + "(x) }\n" +
				"app.get('/helper', (req, res) => { res.send('<p>' + helper(req.query.a) + '</p>') });\n" +
				"function wrapped(x, done) { m." + k + "(x, done) }\n" +
				"app.get('/wrapped', (req, res) => { wrapped(req.query.a, (err, data) => { res.send(data) }) });\n" +
				// A callback that the module calls: which of its parameters holds what the route gave?
				"app.get('/callback/error', (req, res) => { m." + k + "(req.query.a, (err, data) => { eval(err) }) });\n" +
				"app.get('/callback/data', (req, res) => { m." + k + "(req.query.a, (err, data) => { eval(data) }) });\n" +
				// The same in a function that nothing calls.
				"function later(err, data) { eval(data) }\n" +
				"function job(p) { m." + k + "(p, later) }\n" +
				"function inline(p) { m." + k + "(p, (err, data) => { eval(data) }) }\n" +
				"function kept(p) { const w = m." + k + "(p, (err, data) => { eval(data) }); return w }\n" +
				// A guard on the resolved path, and a module that is only named.
				"app.get('/guard', (req, res) => { const full = require('path').resolve('/srv/files', req.query.a); if (!m.realpathSync(full).startsWith('/srv/files/')) { return res.end() } m." + k + "(full); res.end() });\n" +
				"app.get('/reference', (req, res) => { const lib = m; const base = m.constants; lib." + k + "(base + req.query.a); res.end() });\n"
			run(kind.name+" other "+k, map[string]string{"app.js": other}, false)

			// 4. A document that is read from a file and shown by a page.
			run(kind.name+" document "+k, map[string]string{
				"server.js":               "const express = require('express'); const ui = require('swagger-ui-express'); const m = require('" + kind.modules[0] + "'); const yaml = require('js-yaml'); const app = express();\nconst doc = yaml.load(m." + k + "('documents/contract.yaml', 'utf8')); app.use('/reference', ui.serve, ui.setup(doc));\n",
				"documents/contract.yaml": "openapi: 3.0.0\ninfo: {title: Service, version: '1.0'}\npaths: {}\n",
			}, false)
		}
	}
	// 5. A module of a Next.js project that client code imports: is it one that only a server can load?
	for _, module := range nodeShapePracticeModules {
		for _, style := range []struct{ name, text string }{
			{"default", "import m from 'S';"}, {"named", "import { k } from 'S';"}, {"namespace", "import * as m from 'S';"}, {"bare", "import 'S';"},
		} {
			run("practice "+style.name+" "+module, map[string]string{
				"app/page.tsx": "\"use client\";\nimport { label } from '../lib/tool';\nexport default function Page() { return <p>{label}</p> }\n",
				"lib/tool.ts":  strings.ReplaceAll(style.text, "S", module) + "\nexport const label = 'x';\n",
			}, true)
		}
	}

	if path := os.Getenv(nodeModuleCallShapesReports); path != "" {
		raw, err := json.MarshalIndent(reports, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := strings.Join(out, "\n") + "\n"
	if *update {
		if err := os.WriteFile(filepath.FromSlash(nodeModuleCallShapesGolden), []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(filepath.FromSlash(nodeModuleCallShapesGolden))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(want) != len(out) {
		t.Errorf("%d lines, want %d", len(out), len(want))
	}
	for i := 0; i < len(out) && i < len(want); i++ {
		if out[i] != want[i] {
			t.Errorf("line %d\n got: %s\nwant: %s", i+1, out[i], want[i])
		}
	}
}

// nodeShapeLines gives one report as lines. A command record and a path record are written
// in full. Another record is written with its kind and the kinds of its gaps, because
// what a call returns shows there; the records of input validation are left out. In a
// binding project the records of one member are one line. A project without a command
// record, a path record and an observation gives one line.
func nodeShapeLines(project string, r *analysis.AnalysisReport) []string {
	short := func(text string) string {
		for _, v := range "abc" {
			text = strings.ReplaceAll(text, "req.query."+string(v), strings.ToUpper(string(v)))
		}
		return strings.Join(strings.Fields(text), " ")
	}
	gaps := func(list []analysis.Gap, detail bool) string {
		var kinds []string
		for _, g := range list {
			if detail {
				kinds = append(kinds, g.Kind+"("+short(g.Detail)+")")
			} else {
				kinds = append(kinds, g.Kind)
			}
		}
		sort.Strings(kinds)
		return strings.Join(slices.Compact(kinds), ",")
	}
	operands := func(u analysis.CandidateUse, slot string, context []int, constant string, dynamic bool, dependencies int) string {
		var texts []string
		for _, i := range context {
			texts = append(texts, short(u.Context[i].Text))
		}
		return fmt.Sprintf("%s<-%s constant=%q dynamic=%v dependencies=%d", slot, strings.Join(texts, "+"), constant, dynamic, dependencies)
	}
	binding := strings.Contains(project, " binding ")
	names := map[string]string{}
	for _, e := range r.Entries {
		names[e.ID] = e.Kind + " " + e.Name
	}
	var lines []string
	decided := false
	for _, u := range r.Uses {
		if u.Kind == "input_validation_candidate" {
			continue
		}
		blockers := ""
		if u.Completeness != nil {
			blockers = gaps(u.Completeness.Blockers, false)
		}
		line := fmt.Sprintf("%s dependencies=%d [gaps: %s] [blockers: %s]", u.Kind, len(u.Dependencies), gaps(u.Gaps, false), blockers)
		switch {
		case u.Command != nil:
			f := u.Command
			decided = true
			line = fmt.Sprintf("%s %s %s api=%s effective=%s argv=%s", u.Kind, f.Operation, f.ContractID, f.APIShellMode, f.EffectiveShellMode, f.ArgvShape)
			if !binding {
				var slots, paths []string
				for _, o := range f.Operands {
					slots = append(slots, operands(u, o.Slot, o.Context, o.Constant, o.Dynamic, len(o.Dependencies)))
				}
				for _, p := range f.Paths {
					paths = append(paths, p.Operand+":"+p.Protection)
				}
				line += fmt.Sprintf(" model=%v interpreter=%q joined=%v | operands: %s | paths: %s | gaps: %s | blockers: %s", u.APIModel != nil && u.APIModel.ID == f.ContractID, f.Interpreter, f.JoinedShellText, strings.Join(slots, "; "), strings.Join(paths, "; "), gaps(u.Gaps, true), blockers)
			}
		case u.Path != nil:
			f := u.Path
			decided = true
			line = fmt.Sprintf("%s %s %s role=%s", u.Kind, f.Operation, f.ContractID, f.Role)
			if !binding {
				var slots, paths []string
				for _, o := range f.Operands {
					slots = append(slots, operands(u, o.Slot, o.Context, o.Constant, o.Dynamic, len(o.Dependencies)))
				}
				for _, p := range f.Paths {
					paths = append(paths, p.Operand+":"+p.Protection)
				}
				line += fmt.Sprintf(" model=%v guards=%d | operands: %s | paths: %s | gaps: %s | blockers: %s", u.APIModel != nil && u.APIModel.ID == f.ContractID, len(f.Guards), strings.Join(slots, "; "), strings.Join(paths, "; "), gaps(u.Gaps, true), blockers)
			}
		}
		if strings.Contains(project, " document ") && u.Completeness != nil {
			var kinds []string
			for kind, list := range u.Completeness.Evidence {
				if strings.HasPrefix(kind, "document") {
					kinds = append(kinds, fmt.Sprintf("%s=%d", kind, len(list)))
				}
			}
			sort.Strings(kinds)
			line += " | evidence: " + strings.Join(kinds, ",")
		}
		lines = append(lines, project+"\t"+names[u.EntryID]+"\t"+line)
	}
	for _, p := range r.Practice {
		lines = append(lines, fmt.Sprintf("%s\tpractice\t%s %s %s", project, p.ID, p.Status, p.Detail))
		decided = true
	}
	if !decided && !strings.Contains(project, " other ") && !strings.Contains(project, " document ") {
		return []string{fmt.Sprintf("%s\tno command record, no path record and no observation, in %d entries", project, len(r.Entries))}
	}
	entry := func(line string) string { return strings.SplitN(line, "\t", 3)[1] }
	sort.SliceStable(lines, func(i, j int) bool { return entry(lines[i]) < entry(lines[j]) })
	if binding {
		// One line for each member: its routes are /<member>/call, /result and /callback.
		var joined []string
		for _, line := range lines {
			parts := strings.SplitN(line, "\t", 3)
			route := strings.SplitN(strings.TrimPrefix(parts[1], "http GET /"), "/", 2)
			if len(route) != 2 {
				joined = append(joined, line)
				continue
			}
			head := project + "\t" + route[0] + "\t"
			if n := len(joined); n > 0 && strings.HasPrefix(joined[n-1], head) {
				joined[n-1] += " || " + route[1] + ": " + parts[2]
			} else {
				joined = append(joined, head+route[1]+": "+parts[2])
			}
		}
		lines = joined
	}
	var entries []string
	for _, e := range r.Entries {
		if e.Kind != "http" {
			entries = append(entries, e.Kind+" "+e.Name)
		}
	}
	sort.Strings(entries)
	return append(lines, fmt.Sprintf("%s\tentries\t%d of http; %s", project, len(r.Entries)-len(entries), strings.Join(entries, "; ")))
}
