package langjs

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// chainPackages are the imports and helpers that the handlers below use.
const chainPackages = `import express from 'express';
import { exec } from 'node:child_process';
import fs from 'node:fs';
import mysql from 'mysql';
import multer from 'multer';
import errorhandler from 'errorhandler';
import docs from 'swagger-ui-express';
import crypto from 'node:crypto';
import { expressjwt } from 'express-jwt';
import { Model, DataTypes } from 'sequelize';
const store = mysql.createConnection({});
const intake = multer({ storage: multer.memoryStorage() });
const signedIn = expressjwt({ secret: 'k', algorithms: ['HS256'] });
class Parcel extends Model {}
Parcel.init({ label: DataTypes.STRING, ownerId: DataTypes.INTEGER }, { sequelize: store });
function gate(req, res, next) { if (!req.session) { res.sendStatus(401); } else { next(); } }
function stamp(req, res, next) { req.body.ownerId = req.session.id; next(); }
function checkLabel(req, res, next) { if (!/^[a-z]+$/.test(req.body.label)) { return res.sendStatus(400); } next(); }
function listFiles(req, res) { exec('ls ' + req.query.dir, () => res.end()); }
const later = fn => (req, res, next) => Promise.resolve(fn(req, res, next)).catch(next);
const app = express();
app.use(express.json());
`

// chainHandlers are the handler arguments of one registration. Each gives the
// same entry and records in both forms.
var chainHandlers = map[string]string{
	"command":                       `(req, res) => { exec('ls ' + req.query.dir, () => res.end()) }`,
	"named handler":                 `listFiles`,
	"wrapped handler":               `later(listFiles)`,
	"sql text":                      "(req, res) => { store.query(`SELECT * FROM parcels WHERE label = '${req.body.label}'`, (e, rows) => res.json(rows)) }",
	"sql with a field check before": "checkLabel, (req, res) => { store.query(`SELECT * FROM parcels WHERE label = '${req.body.label}'`, (e, rows) => res.json(rows)) }",
	"sql with a path value":         "gate, (req, res) => { store.query(`SELECT * FROM parcels WHERE id = '${req.params.id}'`, (e, rows) => res.json(rows)) }",
	"file":                          `(req, res) => { fs.readFile('/srv/' + req.query.name, (e, data) => res.end(data)) }`,
	"response page":                 "(req, res) => { res.send(`<p>${req.query.label}</p>`) }",
	"redirect":                      `(req, res) => res.redirect(req.query.next)`,
	"code":                          `(req, res) => { res.json(eval(req.body.rule)) }`,
	"outbound":                      `async (req, res) => { const r = await fetch(req.body.address); res.end(await r.text()) }`,
	"destructured request":          `({ query }, res) => { exec('ls ' + query.dir, () => res.end()) }`,
	"library guard":                 `signedIn, listFiles`,
	"local guard":                   `gate, listFiles`,
	"guard array":                   `[signedIn, gate], listFiles`,
	"upload":                        `intake.single('photo'), (req, res) => { fs.writeFile('/srv/' + req.file.originalname, req.file.buffer, () => res.end()) }`,
	"error handler":                 `errorhandler()`,
	"error stack":                   `(req, res) => { try { work() } catch (failure) { res.send(failure.stack) } }`,
	"documentation page":            `signedIn, docs.serve, docs.setup({ openapi: '3.0.0', info: { title: 'Parcels' }, paths: {} })`,
	"whole body write":              `async (req, res) => { res.json(await Parcel.create(req.body)) }`,
	"overwritten attribute":         `stamp, async (req, res) => { res.json(await Parcel.create(req.body)) }`,
	"write by a request key":        `gate, async (req, res) => { await Parcel.update({ label: req.body.label }, { where: { id: req.params.id } }); res.end() }`,
	"fast digest":                   `async (req, res) => { const password = crypto.createHash('md5').update(req.body.password).digest('hex'); await Parcel.create({ label: req.body.label, password }); res.end() }`,
	"unresolved handler":            `elsewhere`,
}

// TestExpressRouteChainParity registers each handler in both forms and compares
// the whole entry and all its records, apart from positions and identifiers.
func TestExpressRouteChainParity(t *testing.T) {
	const first = `(req, res) => { exec('cat ' + req.query.other, () => res.end()) }`
	places := map[string]func(registration string) map[string]string{
		"application": func(registration string) map[string]string {
			return map[string]string{"server.js": chainPackages + registration}
		},
		"receiver as a parameter": func(registration string) map[string]string {
			return map[string]string{"server.js": chainPackages + "function configure(app) {\n" + registration + "\n}\nconfigure(app);\n"}
		},
		"mounted router": func(registration string) map[string]string {
			return map[string]string{
				"parcels.js": strings.ReplaceAll(chainPackages, "= express();", "= express.Router();") + registration + "\nexport default app;\n",
				"server.js":  "import express from 'express';\nimport parcels from './parcels.js';\nconst site = express();\nsite.use('/v1', parcels);\n",
			}
		},
	}
	for place, files := range places {
		for name, handlers := range chainHandlers {
			t.Run(place+"/"+name, func(t *testing.T) {
				direct := scanSources(t, files("app.get('/parcels/:id', "+first+");\napp.post('/parcels/:id', "+handlers+");\n"))
				chain := scanSources(t, files("app.route('/parcels/:id')\n  // read\n  .get("+first+")\n  /* write */\n  .post("+handlers+");\n"))
				for _, u := range chain.Uses {
					verb, path := false, false
					for _, e := range u.Context {
						verb = verb || strings.HasPrefix(e.Text, "post(")
						path = path || e.Text == "app.route('/parcels/:id')"
					}
					if verb && !path {
						t.Errorf("a %s record shows the verb without its path", u.Kind)
					}
				}
				want, got := comparableEntries(t, direct), comparableEntries(t, chain)
				if len(want) < 2 {
					t.Fatalf("the direct form has %d entries", len(want))
				}
				if a, b := strings.Join(want, "\n\n"), strings.Join(got, "\n\n"); a != b {
					t.Fatalf("the chain differs from the direct form at:\n%s", firstDifference(a, b))
				}
			})
		}
	}
}

// scanSources scans files and returns what the known entries give.
func scanSources(t *testing.T, files map[string]string) *analysis.AnalysisReport {
	t.Helper()
	return knownEntries(scanAll(t, files))
}

// scanAll also returns the entries of functions that the project does not call.
func scanAll(t *testing.T, files map[string]string) *analysis.AnalysisReport {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		writeSource(t, root, name, text)
	}
	report, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	return report
}

// comparableEntries renders every entry with its records as text that does not
// depend on the form of the registration: without positions and identifiers, and
// with the source of a registration replaced by a fixed word.
func comparableEntries(t *testing.T, report *analysis.AnalysisReport) []string {
	t.Helper()
	registrations := map[string]bool{}
	for _, e := range report.Entries {
		registrations[e.Location.Text] = true
	}
	// The facts of a record name its context items by index.
	var removed []int
	index := func(v any) any {
		n, ok := v.(float64)
		for _, r := range removed {
			if ok && float64(r) < n {
				v = v.(float64) - 1
			}
		}
		return v
	}
	var clean func(v any) any
	clean = func(v any) any {
		switch x := v.(type) {
		case []any:
			out := []any{}
			for _, item := range x {
				if item = clean(item); item != nil {
					// The blocks of source differ with the form: one statement or two.
					if m, ok := item.(map[string]any); ok && m["text"] == "FILE" && len(out) > 0 {
						if last, ok := out[len(out)-1].(map[string]any); ok && last["text"] == "FILE" {
							continue
						}
					}
					out = append(out, item)
				}
			}
			return out
		case map[string]any:
			text, _ := x["text"].(string)
			if x["kind"] == "route_registration" && strings.Contains(text, ".route(") {
				return nil // the route(path) call: the direct form has the path in its registration
			}
			if x["kind"] == "source_excerpt" {
				x["text"] = "FILE" // source of the file, which shows the form it is written in
				delete(x, "model_text")
			}
			if registrations[text] {
				x["text"] = "REGISTRATION"
				delete(x, "model_text")
			}
			out := map[string]any{}
			for key, item := range x {
				if key == "span" || key == "at" || key == "id" && x["version"] == nil || strings.HasSuffix(key, "_id") || strings.Contains(key, "sha256") || key == "digest" {
					continue
				}
				if list, ok := item.([]any); ok && key == "context" && len(list) > 0 {
					if _, ok := list[0].(float64); ok {
						for i := range list {
							list[i] = index(list[i])
						}
					}
				} else if key == "context" {
					item = index(item)
				}
				out[key] = clean(item)
			}
			return out
		}
		return v
	}
	var out []string
	for _, e := range report.Entries {
		item := struct {
			Entry analysis.EntryPoint
			Uses  []analysis.CandidateUse
		}{Entry: e}
		for _, u := range report.Uses {
			if u.EntryID == e.ID {
				item.Uses = append(item.Uses, u)
			}
		}
		data, err := json.Marshal(item)
		if err != nil {
			t.Fatal(err)
		}
		var raw struct {
			Entry map[string]any
			Uses  []map[string]any
		}
		if err := json.Unmarshal(data, &raw); err != nil {
			t.Fatal(err)
		}
		lines := []string{}
		for _, u := range raw.Uses {
			removed = nil
			items, _ := u["context"].([]any)
			for i, item := range items {
				if clean(item) == nil {
					removed = append(removed, i)
				}
			}
			text, _ := json.MarshalIndent(clean(u), "", " ")
			lines = append(lines, string(text))
		}
		sort.Strings(lines)
		head, _ := json.MarshalIndent(clean(raw.Entry), "", " ")
		out = append(out, e.Name+"\n"+string(head)+"\n"+strings.Join(lines, "\n"))
	}
	sort.Strings(out)
	return out
}

func firstDifference(a, b string) string {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range x {
		if i >= len(y) || x[i] != y[i] {
			from := max(0, i-12)
			return fmt.Sprintf("direct:\n%s\n\nchain:\n%s", strings.Join(x[from:min(len(x), i+6)], "\n"), strings.Join(y[min(from, len(y)):min(len(y), i+6)], "\n"))
		}
	}
	return "the chain has more lines"
}
