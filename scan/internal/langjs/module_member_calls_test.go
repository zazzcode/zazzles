package langjs

import (
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A function called through its module object resolves to the same function as
// the destructured form, so the operation inside it has the same record.

// memberOperation is one operation written in the defining file: its imports and
// the body of a function of one parameter, name.
type memberOperation struct {
	kind, imports, body string
}

var memberOperations = map[string]memberOperation{
	"sql":     {"sql_query_candidate", "const { Pool } = require('pg');\nconst pool = new Pool();\n", "return pool.query(\"SELECT * FROM items WHERE name = '\" + name + \"'\");"},
	"bound":   {"sql_query_candidate", "const { Pool } = require('pg');\nconst pool = new Pool();\n", "return pool.query('SELECT * FROM items WHERE name = $1', [name]);"},
	"command": {"command_execution_candidate", "const { exec } = require('child_process');\n", "return exec('ls ' + name);"},
	"file":    {"path_traversal_candidate", "const fs = require('fs');\n", "return fs.readFileSync('/data/' + name);"},
}

const memberPackage = `{"dependencies":{"express":"4","pg":"8"}}`

func memberRoute(imports, call string) string {
	return "const express = require('express');\n" + imports + "const app = express();\n" +
		"app.get('/items', async (req, res) => {\n  const rows = await " + call + ";\n  res.json(rows);\n});\napp.listen(3000);\n"
}

// memberForm is one way to export the function and call it. Each %s in a file
// is the operation: op.imports at the top of a defining file, and the function
// body. defining names the file that holds the operation.
type memberForm struct {
	name     string
	files    func(op memberOperation) map[string]string
	defining string
}

func storeOnly(exportForm func(op memberOperation) string, app string) func(op memberOperation) map[string]string {
	return func(op memberOperation) map[string]string {
		return map[string]string{"store.js": op.imports + exportForm(op), "app.js": app}
	}
}

func declared(op memberOperation) string {
	return "async function find(name) { " + op.body + " }\n"
}

var (
	requireStore = memberRoute("const store = require('./store');\n", "store.find(req.query.name)")
	esmStore     = memberRoute("import * as store from './store.js';\n", "store.find(req.query.name)")
)

var memberForms = []memberForm{
	{"destructured", storeOnly(func(op memberOperation) string { return declared(op) + "module.exports = { find };\n" },
		memberRoute("const { find } = require('./store');\n", "find(req.query.name)")), "store.js"},
	{"exports member", storeOnly(func(op memberOperation) string { return declared(op) + "exports.find = find;\n" }, requireStore), "store.js"},
	{"shorthand", storeOnly(func(op memberOperation) string { return declared(op) + "module.exports = { find };\n" }, requireStore), "store.js"},
	{"pair", storeOnly(func(op memberOperation) string { return declared(op) + "module.exports = { find: find };\n" }, requireStore), "store.js"},
	{"const arrow", storeOnly(func(op memberOperation) string {
		return "const find = async (name) => { " + op.body + " };\nmodule.exports = { find };\n"
	}, requireStore), "store.js"},
	{"inline function", storeOnly(func(op memberOperation) string {
		return "module.exports = { find: async function (name) { " + op.body + " } };\n"
	}, requireStore), "store.js"},
	{"inline arrow", storeOnly(func(op memberOperation) string {
		return "module.exports = { find: async (name) => { " + op.body + " } };\n"
	}, requireStore), "store.js"},
	{"method", storeOnly(func(op memberOperation) string {
		return "module.exports = { async find(name) { " + op.body + " } };\n"
	}, requireStore), "store.js"},
	{"const object", storeOnly(func(op memberOperation) string {
		return declared(op) + "const store = { find };\nmodule.exports = store;\n"
	}, requireStore), "store.js"},
	{"default import", storeOnly(func(op memberOperation) string { return declared(op) + "module.exports = { find };\n" },
		memberRoute("import store from './store.js';\n", "store.find(req.query.name)")), "store.js"},
	{"namespace import of commonjs", storeOnly(func(op memberOperation) string { return declared(op) + "module.exports = { find };\n" }, esmStore), "store.js"},
	{"export clause", storeOnly(func(op memberOperation) string { return declared(op) + "export { find };\n" }, esmStore), "store.js"},
	{"export clause alias", storeOnly(func(op memberOperation) string { return declared(op) + "export { find as lookup };\n" },
		memberRoute("import * as store from './store.js';\n", "store.lookup(req.query.name)")), "store.js"},
	{"whole re-export", func(op memberOperation) map[string]string {
		return map[string]string{"impl.js": op.imports + declared(op) + "module.exports = { find };\n",
			"store.js": "module.exports = require('./impl');\n", "app.js": requireStore}
	}, "impl.js"},
	{"export star", func(op memberOperation) map[string]string {
		return map[string]string{"impl.js": op.imports + "export " + declared(op),
			"store.js": "export * from './impl.js';\n", "app.js": esmStore}
	}, "impl.js"},
	{"export from", func(op memberOperation) map[string]string {
		return map[string]string{"impl.js": op.imports + "export " + declared(op),
			"store.js": "export { find } from './impl.js';\n", "app.js": esmStore}
	}, "impl.js"},
	{"module member", func(op memberOperation) map[string]string {
		return map[string]string{"users.js": op.imports + declared(op) + "module.exports = { find };\n",
			"db.js":  "module.exports = { users: require('./users') };\n",
			"app.js": memberRoute("const db = require('./db');\n", "db.users.find(req.query.name)")}
	}, "users.js"},
}

func analyzeMemberFiles(t *testing.T, files map[string]string) *analysis.AnalysisReport {
	t.Helper()
	root := t.TempDir()
	writeSource(t, root, "package.json", memberPackage)
	for name, text := range files {
		writeSource(t, root, name, text)
	}
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// memberSignature keeps the facts that must not depend on how the function was
// reached: the operation, its file and text, what the value depends on, the gaps
// and the kinds of context evidence.
func memberSignature(r *analysis.AnalysisReport, kind string) []string {
	var out []string
	for _, u := range r.Uses {
		if u.Kind != kind {
			continue
		}
		var deps, gaps, context []string
		for _, d := range u.Dependencies {
			deps = append(deps, d.Source.Kind+":"+d.Source.Text)
		}
		for _, g := range u.Gaps {
			gaps = append(gaps, g.Kind)
		}
		seen := map[string]bool{}
		for _, c := range u.Context {
			if !seen[c.Kind] {
				seen[c.Kind] = true
				context = append(context, c.Kind)
			}
		}
		sort.Strings(deps)
		sort.Strings(gaps)
		sort.Strings(context)
		out = append(out, strings.Join([]string{u.Sink.Text, strings.Join(deps, ","), strings.Join(gaps, ","), strings.Join(context, ",")}, " | "))
	}
	sort.Strings(out)
	return out
}

func TestModuleMemberCallForms(t *testing.T) {
	for _, opName := range []string{"sql", "bound", "command", "file"} {
		op := memberOperations[opName]
		baseline := analyzeMemberFiles(t, memberForms[0].files(op))
		want := memberSignature(baseline, op.kind)
		if len(want) != 1 {
			t.Fatalf("%s: destructured form gives %d records, want 1", opName, len(want))
		}
		for _, form := range memberForms[1:] {
			t.Run(opName+"/"+form.name, func(t *testing.T) {
				r := analyzeMemberFiles(t, form.files(op))
				var files []string
				for _, u := range r.Uses {
					if u.Kind == op.kind {
						files = append(files, u.Sink.Span.File)
					}
				}
				if len(files) != 1 || !strings.HasSuffix(files[0], form.defining) {
					t.Fatalf("records in %v, want one in %s", files, form.defining)
				}
				if got := memberSignature(r, op.kind); strings.Join(got, "\n") != strings.Join(want, "\n") {
					t.Fatalf("record differs from the destructured form\n got: %v\nwant: %v", got, want)
				}
			})
		}
	}
}

// TestModuleMemberNoGuess covers members that are not a single, never replaced
// function: the call keeps no target, so the operation has no record.
func TestModuleMemberNoGuess(t *testing.T) {
	op := memberOperations["sql"]
	store := op.imports + declared(op) + "async function other(name) { return name; }\n"
	stars := func(n int) map[string]string {
		files := map[string]string{"app.js": esmStore, "impl.js": op.imports + "export " + declared(op)}
		prev := "impl.js"
		for i := 0; i < n; i++ {
			name := "hop" + string(rune('a'+i)) + ".js"
			files[name] = "export * from './" + prev + "';\n"
			prev = name
		}
		files["store.js"] = "export * from './" + prev + "';\n"
		return files
	}
	for _, c := range []struct {
		name  string
		files map[string]string
	}{
		{"spread after the member", map[string]string{"store.js": store + "const extra = {};\nmodule.exports = { find, ...extra };\n", "app.js": requireStore}},
		{"computed key after the member", map[string]string{"store.js": store + "const k = 'find';\nmodule.exports = { find, [k]: other };\n", "app.js": requireStore}},
		{"duplicate key", map[string]string{"store.js": store + "module.exports = { find: other, find };\n", "app.js": requireStore}},
		{"accessor", map[string]string{"store.js": store + "module.exports = { get find() { return find; } };\n", "app.js": requireStore}},
		{"member assigned in a function", map[string]string{"store.js": store + "module.exports = { find };\nfunction swap(f) { module.exports.find = f; }\n", "app.js": requireStore}},
		{"holder member assigned", map[string]string{"store.js": store + "const store = { find };\nstore.find = other;\nmodule.exports = store;\n", "app.js": requireStore}},
		{"export assigned twice", map[string]string{"store.js": store + "module.exports = { find };\nif (process.env.X) { module.exports = { find: other }; }\n", "app.js": requireStore}},
		{"function name reassigned", map[string]string{"store.js": op.imports + "let find = async (name) => { " + op.body + " };\nfind = async (name) => name;\nmodule.exports = { find };\n", "app.js": requireStore}},
		{"name is not a function", map[string]string{"store.js": op.imports + declared(op) + "const finder = wrap(find);\nmodule.exports = { find: finder };\n", "app.js": requireStore}},
		{"member written by the caller", map[string]string{"store.js": store + "module.exports = { find };\n",
			"app.js": memberRoute("const store = require('./store');\nstore.find = async (name) => name;\n", "store.find(req.query.name)")}},
		{"namespace import of an ES default export", map[string]string{"store.js": store + "export default { find };\n", "app.js": esmStore}},
		{"class instance", map[string]string{"store.js": op.imports + "class Store { async find(name) { " + op.body + " } }\nmodule.exports = new Store();\n", "app.js": requireStore}},
		{"member of a required module", map[string]string{"impl.js": store + "module.exports = { find };\n", "store.js": "module.exports = require('./impl').find;\n", "app.js": requireStore}},
		{"require cycle", map[string]string{"a.js": "module.exports = require('./store');\n", "store.js": "module.exports = require('./a');\n", "app.js": requireStore}},
		{"export star cycle", map[string]string{"a.js": "export * from './store.js';\n", "store.js": "export * from './a.js';\n", "app.js": esmStore}},
		{"chain longer than the helper depth", stars(3)},
		{"two star exports of the name", map[string]string{"impl.js": op.imports + "export " + declared(op), "alt.js": "export async function find(name) { return name; }\n",
			"store.js": "export * from './alt.js';\nexport * from './impl.js';\n", "app.js": esmStore}},
		{"nested member spread after", map[string]string{"users.js": store + "module.exports = { find };\n", "db.js": "const more = {};\nmodule.exports = { users: require('./users'), ...more };\n",
			"app.js": memberRoute("const db = require('./db');\n", "db.users.find(req.query.name)")}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := analyzeMemberFiles(t, c.files)
			for _, u := range r.Uses {
				if u.Kind == op.kind {
					t.Fatalf("unexpected record in %s: %s", u.Sink.Span.File, u.Sink.Text)
				}
			}
		})
	}
	// A spread or computed key written before the member is replaced by it, and
	// the longest chain within the depth still resolves.
	for _, c := range []struct {
		name  string
		files map[string]string
	}{
		{"spread before the member", map[string]string{"store.js": store + "const extra = {};\nmodule.exports = { ...extra, find };\n", "app.js": requireStore}},
		{"computed key before the member", map[string]string{"store.js": store + "const k = 'x';\nmodule.exports = { [k]: other, find };\n", "app.js": requireStore}},
		{"chain within the helper depth", stars(2)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := memberSignature(analyzeMemberFiles(t, c.files), op.kind); len(got) != 1 {
				t.Fatalf("records %v, want one", got)
			}
		})
	}
}

// TestModuleMemberHandler covers a route handler named through its module
// object: it resolves to the function the shared lookup reaches.
func TestModuleMemberHandler(t *testing.T) {
	op := memberOperations["sql"]
	for _, c := range []struct {
		name, export string
	}{
		{"shorthand", "async function list(req, res) { const name = req.query.name; " + op.body + " }\nmodule.exports = { list };\n"},
		{"method", "module.exports = { async list(req, res) { const name = req.query.name; " + op.body + " } };\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := analyzeMemberFiles(t, map[string]string{
				"handlers.js": op.imports + c.export,
				"app.js":      "const express = require('express');\nconst handlers = require('./handlers');\nconst app = express();\napp.get('/items', handlers.list);\napp.listen(3000);\n",
			})
			var files []string
			for _, u := range r.Uses {
				if u.Kind == op.kind {
					files = append(files, u.Sink.Span.File)
				}
			}
			if len(files) != 1 || !strings.HasSuffix(files[0], "handlers.js") {
				t.Fatalf("records in %v, want one in handlers.js", files)
			}
		})
	}
}

// TestModuleMemberPollution covers a vulnerable function reached through a
// re-export or its module object: the write evidence stays in its own file.
func TestModuleMemberPollution(t *testing.T) {
	merge := "function merge(target, source) {\n  for (const key in source) {\n    if (source[key] && typeof source[key] === 'object') merge(target[key], source[key]);\n    else target[key] = source[key];\n  }\n  return target;\n}\n"
	server := func(imports, call string) string {
		return imports + "const app = express();\napp.use(express.json());\napp.post('/s', (req, res) => { " + call + "; res.end(); });\n"
	}
	for _, c := range []struct {
		name  string
		files map[string]string
	}{
		{"export from", map[string]string{"lib/tiny.js": "export " + merge, "lib/index.js": "export { merge } from './tiny.js';\n",
			"server.js": server("import express from 'express';\nimport { merge } from './lib/index.js';\n", "merge({}, req.body)")}},
		{"export star", map[string]string{"lib/tiny.js": "export " + merge, "lib/index.js": "export * from './tiny.js';\n",
			"server.js": server("import express from 'express';\nimport * as lib from './lib/index.js';\n", "lib.merge({}, req.body)")}},
		{"module object", map[string]string{"lib/tiny.js": merge + "module.exports = { merge };\n",
			"server.js": server("const express = require('express');\nconst tiny = require('./lib/tiny');\n", "tiny.merge({}, req.body)")}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			for f, src := range c.files {
				writeSource(t, root, f, src)
			}
			r, err := Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			uses := usesOf(r, analysis.PollutionKind, "")
			if len(uses) != 1 {
				t.Fatalf("pollution candidates = %d, want 1", len(uses))
			}
			if writes := uses[0].Completeness.Evidence["prototype_write"]; len(writes) != 1 || writes[0].Span.File != "lib/tiny.js" {
				t.Fatalf("write evidence %+v, want lib/tiny.js", writes)
			}
		})
	}
}

// TestHelperQueryResultOutput covers a followed helper that returns a query's
// result: the scanner does not model that result, so the response that writes
// it keeps what the helper's argument may carry, as for a call it does not
// follow, and keeps its record.
func TestHelperQueryResultOutput(t *testing.T) {
	const pg = "const { Pool } = require('pg');\nconst pool = new Pool();\n"
	const helper = "function itemById(id) { return pool.query('SELECT * FROM items WHERE id = $1', [id]); }\n"
	forms := []struct{ name, store, imports, callee string }{
		{"module member", pg + helper + "module.exports = { itemById };\n", "const store = require('./store');\n", "store.itemById"},
		{"destructured", pg + helper + "module.exports = { itemById };\n", "const { itemById } = require('./store');\n", "itemById"},
		{"same file", "", pg + helper, "itemById"},
	}
	reads := []struct{ name, decl, value string }{
		{"rows", "const { rows } = await CALL;", "rows"},
		{"first row", "const { rows } = await CALL;", "rows[0]"},
		{"result rows", "const result = await CALL;", "result.rows"},
	}
	outputs := []struct{ name, kind, write string }{
		{"render", "xss_candidate", "res.render('page', { item: VALUE });"},
		{"send", "xss_candidate", "res.send('<div>' + VALUE.body + '</div>');"},
		{"json", "xss_data_candidate", "res.json({ items: VALUE });"},
	}
	for _, form := range forms {
		for _, read := range reads {
			for _, out := range outputs {
				t.Run(form.name+"/"+read.name+"/"+out.name, func(t *testing.T) {
					body := strings.ReplaceAll(read.decl, "CALL", form.callee+"(req.params.id)") + "\n  " + strings.ReplaceAll(out.write, "VALUE", read.value)
					files := map[string]string{
						"views/page.ejs": "<div><%- item %></div>\n",
						"app.js": "const express = require('express');\n" + form.imports + "const app = express();\napp.set('view engine', 'ejs');\n" +
							"app.get('/items/:id', async (req, res) => {\n  " + body + "\n});\napp.listen(3000);\n",
					}
					if form.store != "" {
						files["store.js"] = form.store
					}
					r := analyzeMemberFiles(t, files)
					var got []analysis.CandidateUse
					for _, u := range r.Uses {
						if u.Kind == out.kind {
							got = append(got, u)
						}
					}
					if len(got) != 1 {
						t.Fatalf("%s records = %d, want 1", out.kind, len(got))
					}
					carried := false
					for _, d := range got[0].Dependencies {
						carried = carried || strings.Contains(d.Source.Text, "req.params.id")
					}
					unknown := false
					for _, g := range got[0].Gaps {
						unknown = unknown || g.Kind == "unknown_transfer"
					}
					if !carried || !unknown {
						t.Fatalf("record lacks the argument it may carry: deps %+v gaps %+v", got[0].Dependencies, got[0].Gaps)
					}
				})
			}
		}
	}
}

// TestModuleMemberValidationFolds covers a request field that now reaches a
// query through a module call: its validation is a gap on the query's record,
// not a separate validation record.
func TestModuleMemberValidationFolds(t *testing.T) {
	op := memberOperations["sql"]
	r := analyzeMemberFiles(t, map[string]string{
		"store.js": op.imports + declared(op) + "module.exports = { find };\n",
		"app.js":   requireStore,
	})
	var named bool
	for _, u := range r.Uses {
		if u.Kind == "input_validation_candidate" {
			t.Fatalf("separate validation record for a field that reaches the query: %+v", u.Gaps)
		}
		if u.Kind == op.kind {
			for _, g := range u.Gaps {
				named = named || (strings.HasPrefix(g.Kind, "input_validation") || strings.HasPrefix(g.Kind, "validation_") || strings.HasPrefix(g.Kind, "sink_must_bind")) && strings.Contains(g.Detail, "req.query.name")
			}
		}
	}
	if !named {
		t.Fatal("query record does not name the field's validation")
	}
}

// TestModuleMemberKeepsEarlierTargets covers destructured and default-import
// callers where the shared lookup refuses: they keep the first property, the
// target they had before it.
func TestModuleMemberKeepsEarlierTargets(t *testing.T) {
	op := memberOperations["sql"]
	store := op.imports + declared(op) + "async function other(name) { return name; }\nconst extra = {};\n"
	destructured := memberRoute("const { find } = require('./store');\n", "find(req.query.name)")
	defaultImport := memberRoute("import store from './store.js';\n", "store.find(req.query.name)")
	for _, c := range []struct{ name, export, app string }{
		{"destructured spread after", "module.exports = { find, ...extra };\n", destructured},
		{"destructured duplicate key", "module.exports = { find, find: other };\n", destructured},
		{"destructured member assigned", "module.exports = { find };\nfunction swap(f) { module.exports.find = f; }\n", destructured},
		{"default import spread after", "module.exports = { find, ...extra };\n", defaultImport},
		{"default import member written by the caller", "module.exports = { find };\n",
			memberRoute("import store from './store.js';\nstore.find = store.find;\n", "store.find(req.query.name)")},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := analyzeMemberFiles(t, map[string]string{"store.js": store + c.export, "app.js": c.app})
			if got := memberSignature(r, op.kind); len(got) != 1 {
				t.Fatalf("records %v, want one", got)
			}
		})
	}
}

// TestHelperResultCarryLimits covers what does not make a helper's result carry
// its arguments: an unmodeled result passed in as an argument, and a helper
// whose arguments carry nothing.
func TestHelperResultCarryLimits(t *testing.T) {
	const pg = "const { Pool } = require('pg');\nconst pool = new Pool();\n"
	for _, c := range []struct{ name, helper, body string }{
		{"result passed in", "function wrap(data, id) { return { status: 'ok', data, id }; }\n",
			"res.json(wrap(pool.query('SELECT * FROM items WHERE id = $1', [req.params.id]), req.params.id));"},
		{"no request argument", "function all() { return pool.query('SELECT * FROM items'); }\n",
			"const result = await all();\n  res.json({ items: result.rows, id: req.params.id });"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := analyzeMemberFiles(t, map[string]string{"app.js": "const express = require('express');\n" + pg + c.helper +
				"const app = express();\napp.get('/items/:id', async (req, res) => {\n  " + c.body + "\n});\napp.listen(3000);\n"})
			for _, u := range r.Uses {
				for _, g := range u.Gaps {
					if strings.HasPrefix(g.Detail, "helper result ends in a call") {
						t.Fatalf("%s carries its arguments: %+v", u.Kind, g)
					}
				}
			}
		})
	}
}

// TestHelperLookupKeepsPrototypeWrite covers a helper that returns an element
// of its receiver chosen by a callback that only compares its argument. The
// argument never enters the unmodeled call, so the prototype write keeps
// exactly the facts it had before helper results carried their inputs.
func TestHelperLookupKeepsPrototypeWrite(t *testing.T) {
	const lookup = "function findUser(auth) {\n  return users.find((u) => u.name === auth.name && u.password === auth.password);\n}\n"
	const route = "app.put('/notes', (req, res) => {\n  const user = findUser(req.body.auth || {});\n  if (!user) {\n    res.status(403).send({ ok: false });\n    return;\n  }\n" +
		"  const note = { icon: 'x' };\n  _.merge(note, req.body.note, { owner: user.name });\n  notes.push(note);\n  res.send({ ok: true });\n});\napp.listen(3000);\n"
	const prelude = "const express = require('express');\nconst _ = require('lodash');\nconst app = express();\napp.use(express.json());\nconst notes = [];\n"
	const users = "const users = [{ name: 'a', password: 'b' }];\n"
	for _, c := range []struct {
		name  string
		files map[string]string
	}{
		{"same file", map[string]string{"app.js": prelude + users + lookup + route}},
		{"destructured", map[string]string{"users.js": users + lookup + "module.exports = { findUser };\n", "app.js": prelude + "const { findUser } = require('./users');\n" + route}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "package.json", `{"dependencies":{"express":"4","lodash":"4.17.4"}}`)
			for f, src := range c.files {
				writeSource(t, root, f, src)
			}
			r, err := Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, u := range r.Uses {
				if u.Kind != "prototype_write_candidate" {
					continue
				}
				var deps, gaps, blockers []string
				for _, d := range u.Dependencies {
					deps = append(deps, d.Source.Text)
				}
				for _, g := range u.Gaps {
					gaps = append(gaps, g.Kind)
				}
				for _, b := range u.Completeness.Blockers {
					blockers = append(blockers, b.Kind)
				}
				got = append(got, strings.Join(deps, ",")+" | "+strings.Join(gaps, ",")+" | "+strings.Join(blockers, ","))
			}
			if want := "req.body.note | middleware_unresolved | "; len(got) != 1 || got[0] != want {
				t.Fatalf("prototype write facts %q, want %q", got, want)
			}
		})
	}
}

// TestHelperCallbackResultCarried covers a helper whose result is built by an
// unmodeled call from what its callback returns: the request value the
// callback returns reaches the response.
func TestHelperCallbackResultCarried(t *testing.T) {
	r := analyzeMemberFiles(t, map[string]string{"app.js": "const express = require('express');\nconst app = express();\n" +
		"function fill(template, data) {\n  return template.replace(/\\{\\{(\\w+)\\}\\}/g, (_, key) => String(data[key]));\n}\n" +
		"app.get('/page', (req, res) => {\n  res.type('html').send(fill('<p>{{user}}</p>', { user: req.query.user }));\n});\napp.listen(3000);\n"})
	for _, u := range r.Uses {
		if u.Kind != "xss_candidate" {
			continue
		}
		for _, d := range u.Dependencies {
			if d.Source.Text == "req.query.user" {
				return
			}
		}
	}
	t.Fatal("no response record depends on the value the callback returns")
}

// helperGreetForms are helpers whose result comes from an unmodeled call with
// a callback, or from a construction that runs one. The scanner proves no
// narrower form, so the result may carry every argument of the helper.
var helperGreetForms = []struct{ name, helper string }{
	{"then with one expression", "function greet(name) { return pool.connect().then((c) => c.query('SELECT $1::text AS n', [name])); }\n"},
	{"then with a block", "function greet(name) { return pool.connect().then((c) => { const p = c.query('SELECT $1::text AS n', [name]); return p; }); }\n"},
	{"promise around a query", "function greet(name) { return new Promise((resolve) => pool.query('SELECT $1::text AS n', [name], (e, r) => resolve(r))); }\n"},
	{"client wrapper", "function greet(name) { return withClient(async (c) => { return c.query('SELECT $1::text AS n', [name]); }); }\n"},
	{"then with statements", "function greet(name) { return pool.query('SELECT $1::text AS n', [name]).then((r) => { const rows = r.rows; rows.sort(); return { rows }; }); }\n"},
}

// TestHelperUnmodeledCallbackResult covers B1 of the first review: such a
// helper keeps the response record that a call it does not follow had.
func TestHelperUnmodeledCallbackResult(t *testing.T) {
	const pg = "const { Pool } = require('pg');\nconst pool = new Pool();\n"
	for _, form := range helperGreetForms {
		for _, caller := range []struct{ name, imports, callee string }{
			{"module member", "const store = require('./store');\n", "store.greet"},
			{"destructured", "const { greet } = require('./store');\n", "greet"},
		} {
			for _, out := range []struct{ kind, write string }{
				{"xss_candidate", "res.send('<p>' + r.rows[0].n + '</p>');"},
				{"xss_data_candidate", "res.json({ rows: r.rows });"},
			} {
				t.Run(form.name+"/"+caller.name+"/"+out.kind, func(t *testing.T) {
					r := analyzeMemberFiles(t, map[string]string{
						"store.js": pg + form.helper + "module.exports = { greet };\n",
						"app.js": "const express = require('express');\n" + caller.imports + "const app = express();\n" +
							"app.get('/hello', async (req, res) => {\n  const r = await " + caller.callee + "(req.query.name);\n  " + out.write + "\n});\napp.listen(3000);\n",
					})
					for _, u := range r.Uses {
						if u.Kind != out.kind {
							continue
						}
						for _, d := range u.Dependencies {
							if d.Source.Text == "req.query.name" {
								return
							}
						}
					}
					t.Fatalf("no %s record carries the helper's argument", out.kind)
				})
			}
		}
	}
}

// TestHelperCarriesEveryArgument covers the fallback: an unmodeled call in the
// helper's body makes its result carry every argument of the helper, not only
// the ones the call receives.
func TestHelperCarriesEveryArgument(t *testing.T) {
	r := analyzeMemberFiles(t, map[string]string{"app.js": "const express = require('express');\nconst { Pool } = require('pg');\nconst pool = new Pool();\n" +
		"function pick(a, b) { return pool.query('SELECT $1::text AS n', [a]); }\n" +
		"const app = express();\napp.get('/p', async (req, res) => {\n  const r = await pick(req.query.a, req.query.b);\n  res.json({ rows: r.rows });\n});\napp.listen(3000);\n"})
	var deps []string
	for _, u := range r.Uses {
		if u.Kind == "xss_data_candidate" {
			for _, d := range u.Dependencies {
				deps = append(deps, d.Source.Text)
			}
		}
	}
	if strings.Join(deps, ",") != "req.query.a,req.query.b" {
		t.Fatalf("response dependencies %v, want req.query.a and req.query.b", deps)
	}
}

// TestHelperCallbackWriteStaysUnlinked covers B3 of the first review: a store
// write inside a callback the scanner does not traverse is not recorded, so
// the list route keeps the unlinked stored read it had, in either route order.
func TestHelperCallbackWriteStaysUnlinked(t *testing.T) {
	const store = "const mongoose = require('mongoose');\nconst Item = mongoose.model('Item', new mongoose.Schema({ title: String }));\n" +
		"function add(name) { return retry(() => Item.create({ title: name })); }\nasync function list() { return Item.find({}); }\nmodule.exports = { add, list, Item };\n"
	const add = "app.post('/add', async (req, res) => {\n  await add(req.body.title);\n  res.end('ok');\n});\n"
	const list = "app.get('/list', async (req, res) => {\n  const items = await list();\n  res.send('<ul>' + items.map((i) => '<li>' + i.title + '</li>').join('') + '</ul>');\n});\n"
	for _, c := range []struct{ name, routes string }{{"write route first", add + list}, {"list route first", list + add}} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "package.json", `{"dependencies":{"express":"4","mongoose":"6"}}`)
			writeSource(t, root, "store.js", store)
			writeSource(t, root, "app.js", "const express = require('express');\nconst app = express();\nconst { add, list } = require('./store');\n"+c.routes+"app.listen(3000);\n")
			r, err := Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, u := range r.Uses {
				if u.Kind != "xss_candidate" {
					continue
				}
				for _, d := range u.Dependencies {
					got = append(got, d.Source.Kind+":"+d.Source.Text)
				}
				for _, b := range u.Completeness.Blockers {
					got = append(got, "blocker:"+b.Kind)
				}
			}
			if strings.Join(got, ",") != "storage_read:i.title,blocker:storage_origin_unresolved" {
				t.Fatalf("list record %v, want the unlinked stored read", got)
			}
		})
	}
}

// TestModuleReexportReplaced covers B2 of the first review: a module that
// re-exports another or exports an object literal and then changes its exports
// gives no new target, however the caller imports it.
func TestModuleReexportReplaced(t *testing.T) {
	const pg = "const { Pool } = require('pg');\nconst pool = new Pool();\n"
	const bound = "async function find(name) { return pool.query('SELECT * FROM items WHERE name = $1', [name]); }\n"
	const raw = "async (name) => pool.query(\"SELECT * FROM items WHERE name = '\" + name + \"'\")"
	stores := []struct{ name, store string }{
		{"object after the re-export", pg + "async function find(name) { return pool.query(\"SELECT * FROM items WHERE name = '\" + name + \"'\"); }\nmodule.exports = require('./other');\nif (process.env.X) { module.exports = { find }; }\n"},
		{"member through an alias", pg + "module.exports = require('./other');\nconst api = module.exports;\napi.find = " + raw + ";\n"},
		{"Object.assign after the re-export", pg + "module.exports = require('./other');\nObject.assign(module.exports, { find: " + raw + " });\n"},
		{"Object.assign after the literal", pg + bound + "module.exports = { find };\nObject.assign(module.exports, { find: " + raw + " });\n"},
		{"member through module subscript", pg + "module.exports = require('./other');\nmodule['exports'].find = " + raw + ";\n"},
		{"member through top-level this", pg + "module.exports = require('./other');\nconst self = () => this;\nself().find = " + raw + ";\n"},
	}
	callers := []struct{ name, imports, callee string }{
		{"require", "const store = require('./store');\n", "store.find"},
		{"default import", "import store from './store.js';\n", "store.find"},
		{"destructured", "const { find } = require('./store');\n", "find"},
	}
	for _, s := range stores {
		for _, c := range callers {
			t.Run(s.name+"/"+c.name, func(t *testing.T) {
				r := analyzeMemberFiles(t, map[string]string{
					"other.js": pg + bound + "module.exports = { find };\n",
					"store.js": s.store,
					"app.js":   memberRoute(c.imports, c.callee+"(req.query.name)"),
				})
				for _, u := range r.Uses {
					if u.Kind == "sql_query_candidate" && u.Sink.Span.File == "other.js" {
						t.Fatalf("bound query of the other file followed for a replaced member: %s", u.Sink.Text)
					}
					if u.Kind == "sql_query_candidate" && c.name == "require" && strings.Contains(u.Sink.Text, "$1") {
						t.Fatalf("replaced member followed through the module object: %s", u.Sink.Text)
					}
				}
			})
		}
	}
}

// TestMethodThisUnknown covers O1 of the first review: this in an entered
// object method is an unresolved value, not an empty one.
func TestMethodThisUnknown(t *testing.T) {
	r := analyzeMemberFiles(t, map[string]string{
		"store.js": "const { Pool } = require('pg');\nconst pool = new Pool();\nmodule.exports = { table: 'items', async find(name) { return pool.query('SELECT * FROM ' + this.table + ' WHERE name = $1', [name]); } };\n",
		"app.js":   requireStore,
	})
	for _, u := range r.Uses {
		if u.Kind != "sql_query_candidate" {
			continue
		}
		for _, g := range u.Gaps {
			if g.Kind == "unknown_value" && strings.HasSuffix(g.Detail, ": this") {
				return
			}
		}
		t.Fatalf("query record lacks the unresolved this: %+v", u.Gaps)
	}
	t.Fatal("no query record")
}

// TestHelperUnmodeledResultShapes covers a result the scanner does not model
// wherever it sits in what a helper returns: every cell keeps the page output
// record with the request value among its dependencies. The negative cases,
// a lookup by comparison and a constant, stay precise.
func TestHelperUnmodeledResultShapes(t *testing.T) {
	const prelude = "const { Pool } = require('pg');\nconst pool = new Pool();\nconst { fetchRows } = require('rows-lib');\nconst users = [{ name: 'a' }];\n"
	const sql = "'SELECT $1::text AS n', [name]"
	sources := []struct{ name, setup, expr string }{
		{"query", "", "pool.query(" + sql + ")"},
		{"connect then", "", "pool.connect().then((c) => c.query(" + sql + "))"},
		{"new promise", "", "new Promise((resolve) => pool.query(" + sql + ", (e, r) => resolve(r)))"},
		{"unknown class", "", "new Loader((done) => pool.query(" + sql + ", done))"},
		{"unknown imported function", "", "fetchRows(name)"},
		{"function passed by name", "function load() { return pool.query(" + sql + "); } ", "cache.get('k', load)"},
		{"const function passed by name", "const load = () => pool.query(" + sql + "); ", "retry(load)"},
		{"function in an object literal", "", "run({ fn: () => pool.query(" + sql + ") })"},
		{"bound function", "function work(n) { return pool.query('SELECT $1::text AS n', [n]); } ", "db.transaction(work.bind(null, name))"},
	}
	shapes := []struct{ name, body, read string }{
		{"returned directly", "function greet(name) { return SRC; }", "r"},
		{"const", "function greet(name) { const v = SRC; return v; }", "r"},
		{"let assigned later", "function greet(name) { let v = null; v = SRC; return v; }", "r"},
		{"ternary", "function greet(name) { return name ? SRC : null; }", "r"},
		{"logical or", "function greet(name) { return SRC || null; }", "r"},
		{"object member", "function greet(name) { return { data: SRC }; }", "r.data"},
		{"array element", "function greet(name) { return [SRC]; }", "r[0]"},
		{"spread", "function greet(name) { const parts = [SRC]; return [...parts]; }", "r[0]"},
		{"awaited", "async function greet(name) { const v = await SRC; return v; }", "r"},
		{"try catch", "function greet(name) { try { return SRC; } catch (e) { return null; } }", "r"},
		{"second helper", "function pass(v) { return v; }\nfunction greet(name) { return pass(SRC); }", "r"},
		{"pushed into a local", "async function greet(name) { const rows = []; rows.push(await SRC); return { rows }; }", "r.rows[0]"},
	}
	callers := []struct{ name, imports, callee string }{
		{"module member", "const store = require('./store');\n", "store.greet"},
		{"destructured", "const { greet } = require('./store');\n", "greet"},
	}
	run := func(t *testing.T, helper, read, imports, callee string) []string {
		t.Helper()
		r := analyzeMemberFiles(t, map[string]string{
			"store.js": prelude + helper + "\nmodule.exports = { greet };\n",
			"app.js": "const express = require('express');\n" + imports + "const app = express();\n" +
				"app.get('/g', async (req, res) => {\n  const r = await " + callee + "(req.query.name);\n  res.send('<p>' + " + read + " + '</p>');\n});\napp.listen(3000);\n",
		})
		var deps []string
		for _, u := range r.Uses {
			if u.Kind == "xss_candidate" {
				for _, d := range u.Dependencies {
					deps = append(deps, d.Source.Text)
				}
			}
		}
		return deps
	}
	for _, src := range sources {
		for _, shape := range shapes {
			for _, c := range callers {
				t.Run(src.name+"/"+shape.name+"/"+c.name, func(t *testing.T) {
					body := strings.Replace(shape.body, "greet(name) { ", "greet(name) { "+src.setup, 1)
					deps := run(t, strings.ReplaceAll(body, "SRC", src.expr), shape.read, c.imports, c.callee)
					if !slices.Contains(deps, "req.query.name") {
						t.Fatalf("page output dependencies %v lack the request value", deps)
					}
				})
			}
		}
	}
	for _, neg := range []struct{ name, helper string }{
		{"lookup by comparison", "function greet(name) { return users.find((u) => u.name === name); }"},
		{"constant", "function greet(name) { return 'hello'; }"},
	} {
		for _, c := range callers {
			t.Run("precise/"+neg.name+"/"+c.name, func(t *testing.T) {
				if deps := run(t, neg.helper, "r", c.imports, c.callee); slices.Contains(deps, "req.query.name") {
					t.Fatalf("precise result carries the request value: %v", deps)
				}
			})
		}
	}
}
