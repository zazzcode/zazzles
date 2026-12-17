package langjs

import (
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

const chainHeader = `import express from 'express';
import { exec } from 'node:child_process';
import { expressjwt } from 'express-jwt';
const signedIn = expressjwt({ secret: 'k', algorithms: ['HS256'] });
function readFirst(req, res) { exec('cat ' + req.query.first, () => res.end()); }
function readSecond(req, res) { exec('cat ' + req.body.second, () => res.end()); }
function mark(req, res, next) { exec('touch ' + req.body.mark, () => next()); }
const app = express();
`

// commandRecords names the entry of each command record, in order.
func commandRecords(report *analysis.AnalysisReport) string {
	names := map[string]string{}
	for _, e := range report.Entries {
		names[e.ID] = e.Name
	}
	var out []string
	for _, u := range report.Uses {
		if u.Kind == "command_execution_candidate" {
			out = append(out, names[u.EntryID])
		}
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}

func entryNames(report *analysis.AnalysisReport) string {
	var out []string
	for _, e := range report.Entries {
		out = append(out, e.Name)
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}

// reportGaps gives the text at each report gap of a kind.
func reportGaps(report *analysis.AnalysisReport, src, kind string) []string {
	var out []string
	for _, g := range report.Gaps {
		if g.Kind == kind {
			out = append(out, src[g.At.StartByte:g.At.EndByte])
		}
	}
	return out
}

func TestExpressRouteChainEntries(t *testing.T) {
	for _, tt := range []struct{ name, source, entries, records string }{
		{"two verbs", "app.route('/a').get(readFirst).put(readSecond);", "GET /a, PUT /a", "GET /a, PUT /a"},
		{"all", "app.route('/a').all(readFirst);", "ALL /a", "ALL /a"},
		{"path array", "app.route(['/a', '/b']).get(readFirst).post(readSecond);", "GET /a, GET /b, POST /a, POST /b", "GET /a, GET /b, POST /a, POST /b"},
		{"same verb twice", "app.route('/a').post(mark).post(readSecond);", "POST /a, POST /a", "POST /a, POST /a"},
		{"lines and comments", "app\n  // the path\n  .route('/a') // one\n  /* two */\n  .get(readFirst)\n  // three\n  .put(readSecond);", "GET /a, PUT /a", "GET /a, PUT /a"},
		{"router in the same file", "const r = express.Router();\nr.route('/a').get(readFirst).put(readSecond);\napp.use('/in', r);", "GET /in/a, PUT /in/a", "GET /in/a, PUT /in/a"},
		{"receiver as a parameter", "function setup(app) { app.route('/a').get(readFirst); }\nsetup(app);", "GET /a", "GET /a"},
		{"literal table", "for (const p of ['/a', '/b']) { app.route(p).get(readFirst).put(readSecond); }", "GET /a, GET /b, PUT /a, PUT /b", "GET /a, GET /b, PUT /a, PUT /b"},
		{"not a receiver", "const other = {};\nother.route('/a').get(readFirst);", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := chainHeader + tt.source + "\n"
			report := scanSources(t, map[string]string{"server.js": src})
			var used []string
			for _, name := range strings.Split(entryNames(report), ", ") {
				if name != "" && !strings.HasPrefix(name, "USE ") {
					used = append(used, name)
				}
			}
			names := strings.Join(used, ", ")
			if names != tt.entries || commandRecords(report) != tt.records {
				t.Fatalf("got entries %q, records %q", names, commandRecords(report))
			}
			ids := map[string]bool{}
			for _, e := range report.Entries {
				if ids[e.ID] {
					t.Fatalf("entry ID %s is used twice", e.ID)
				}
				ids[e.ID] = true
			}
			for _, kind := range []string{"dynamic_path", "route_object_unresolved"} {
				if got := reportGaps(report, src, kind); len(got) > 0 {
					t.Fatalf("unexpected gap %s at %q", kind, got)
				}
			}
		})
	}
}

// TestExpressRouteChainAcrossFiles reads a router that two paths mount, and a
// receiver that another file passes.
func TestExpressRouteChainAcrossFiles(t *testing.T) {
	module := strings.Replace(chainHeader, "const app = express();\n", "", 1)
	report := scanSources(t, map[string]string{
		"server.js":  "import express from 'express';\nimport parcels from './parcels.js';\nimport { attach } from './attach.js';\nconst app = express();\napp.use('/v1', parcels);\napp.use('/v2', parcels);\nattach(app);\n",
		"parcels.js": module + "const r = express.Router();\nr.route('/a').get(readFirst).put(readSecond);\nexport default r;\n",
		"attach.js":  module + "export function attach(target) {\n  target.route('/c').get(readFirst).put(readSecond);\n}\n",
	})
	want := "GET /c, GET /v1/a, GET /v2/a, PUT /c, PUT /v1/a, PUT /v2/a"
	if got := commandRecords(report); got != want {
		t.Fatalf("records %q, want %q", got, want)
	}
}

// TestExpressRouteChainShadowedReceiver keeps the uncertainty of the direct form.
func TestExpressRouteChainShadowedReceiver(t *testing.T) {
	scan := func(registration string) string {
		report := scanSources(t, map[string]string{"server.js": chainHeader + "function setup() { const app = other(); " + registration + " }\n"})
		out := entryNames(report) + " " + commandRecords(report)
		for _, e := range report.Entries {
			for _, g := range e.Gaps {
				out += " " + g.Kind
			}
		}
		return out
	}
	if direct, chain := scan("app.get('/a', readFirst);"), scan("app.route('/a').get(readFirst);"); direct != chain {
		t.Fatalf("direct %q, chain %q", direct, chain)
	}
}

// TestExpressRouteChainGuards covers the order of a chain. A guard that is
// credited where it does not run would hide a vulnerability.
func TestExpressRouteChainGuards(t *testing.T) {
	for _, tt := range []struct {
		name, source string
		required     bool
	}{
		{"all before", "app.route('/a').all(signedIn).post(readSecond);", true},
		{"all after", "app.route('/a').post(readSecond).all(signedIn);", false},
		{"another verb before", "app.route('/a').get(signedIn).post(readSecond);", false},
		{"another verb after", "app.route('/a').post(readSecond).get(signedIn, readFirst);", false},
		{"own argument", "app.route('/a').post(signedIn, readSecond);", true},
		{"same verb before", "app.route('/a').post(signedIn).post(readSecond);", true},
		{"same verb after", "app.route('/a').post(readSecond).post(signedIn);", false},
		{"all with another verb between", "app.route('/a').all(signedIn).get(readFirst).post(readSecond);", true},
		{"use before", "app.use(signedIn);\napp.route('/a').post(readSecond);", true},
		{"use after", "app.route('/a').post(readSecond);\napp.use(signedIn);", false},
		{"use inside an earlier handler", "app.route('/a').get((req, res) => { app.use(signedIn); res.end(); }).post(readSecond);", false},
		{"chain of another path", "app.route('/b').all(signedIn);\napp.route('/a').post(readSecond);", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			report := scanSources(t, map[string]string{"server.js": chainHeader + tt.source + "\n"})
			found := false
			for _, u := range report.Uses {
				if u.Kind != "command_execution_candidate" {
					continue
				}
				for _, e := range report.Entries {
					if e.ID != u.EntryID || e.Name != "POST /a" {
						continue
					}
					found = true
					if got := e.Access != nil && e.Access.Authentication == analysis.AccessRequired; got != tt.required {
						t.Errorf("authentication required = %v, want %v", got, tt.required)
					}
				}
			}
			if !found {
				t.Fatalf("no record on POST /a, entries %q", entryNames(report))
			}
		})
	}
}

// TestExpressRouteChainStageOrder checks a handler that is not the last one: a
// guard after it does not protect it.
func TestExpressRouteChainStageOrder(t *testing.T) {
	for source, want := range map[string]bool{
		"app.route('/a').post(mark, signedIn, (req, res) => res.end());":     false,
		"app.route('/a').post(signedIn, mark, (req, res) => res.end());":     true,
		"app.route('/a').all(signedIn).post(mark, (req, res) => res.end());": true,
		"app.route('/a').post(mark, (req, res) => res.end()).all(signedIn);": false,
	} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + source + "\n"})
		seen := 0
		for _, u := range report.Uses {
			for _, e := range report.Entries {
				if u.Kind == "command_execution_candidate" && e.ID == u.EntryID {
					seen++
					if got := e.Access != nil && e.Access.Authentication == analysis.AccessRequired; got != want {
						t.Errorf("%s: authentication required = %v", source, got)
					}
				}
			}
		}
		if seen != 1 {
			t.Errorf("%s: %d records", source, seen)
		}
	}
}

func TestExpressRouteChainGaps(t *testing.T) {
	for _, tt := range []struct{ name, source, kind, at string }{
		{"path from a variable", "app.route(address).get(readFirst).put(readSecond);", "dynamic_path", "app.route(address)"},
		{"path from a variable in a loop", "for (const p of load()) { app.route(p).get(readFirst); }", "dynamic_path", "app.route(p)"},
		{"no path", "app.route().get(readFirst);", "dynamic_path", "app.route()"},
		{"stored", "const item = app.route('/a');\nitem.get(readFirst);", "route_object_unresolved", "app.route('/a')"},
		{"passed", "fill(app.route('/a'));", "route_object_unresolved", "app.route('/a')"},
		{"returned", "const make = () => app.route('/a');", "route_object_unresolved", "app.route('/a')"},
		{"stored after a verb", "const item = app.route('/a').get((req, res) => res.end());", "route_object_unresolved", "app.route('/a')"},
		{"unused", "app.route('/a');", "", ""},
		{"on another object", "const other = {};\nconst item = other.route('/a');\nother.route(address).get(readFirst);", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := chainHeader + tt.source + "\n"
			report := scanSources(t, map[string]string{"server.js": src})
			if commandRecords(report) != "" {
				t.Fatalf("unexpected records %q", commandRecords(report))
			}
			total := 0
			for _, kind := range []string{"dynamic_path", "route_object_unresolved", "dynamic_registration_unresolved"} {
				got := reportGaps(report, src, kind)
				total += len(got)
				if kind == tt.kind && (len(got) != 1 || got[0] != tt.at) {
					t.Errorf("%s at %q, want %q", kind, got, tt.at)
				}
			}
			if want := len(strings.Fields(tt.kind)); total != want {
				t.Errorf("%d gaps, want %d: %+v", total, want, report.Gaps)
			}
		})
	}
}

// TestExpressRouteChainEvidence checks that no evidence of a verb shows the
// handler of another verb, and that each record shows the path.
func TestExpressRouteChainEvidence(t *testing.T) {
	src := chainHeader + `app.route('/a')
  .get((req, res) => { exec('first ' + req.query.one, () => res.end()) })
  .put((req, res) => { exec('second ' + req.body.two, () => res.end()) });
`
	report := scanSources(t, map[string]string{"server.js": src})
	for _, e := range report.Entries {
		own, other := "first", "second"
		if e.Name == "PUT /a" {
			own, other = other, own
		}
		check := func(where string, items []analysis.Evidence) {
			path := false
			for _, ev := range items {
				path = path || ev.Text == "app.route('/a')"
				if strings.Contains(ev.Text+ev.ModelText, "'"+other+" ") {
					t.Errorf("%s: %s evidence %s shows the other verb: %s", e.Name, where, ev.Kind, ev.Text)
				}
				if ev.Text != "" && ev.Text != src[ev.Span.StartByte:ev.Span.EndByte] {
					t.Errorf("%s: the text of %s is not the source at its span", e.Name, ev.Kind)
				}
			}
			if where == "record" && !path {
				t.Errorf("%s: no evidence of the path", e.Name)
			}
		}
		check("entry", []analysis.Evidence{e.Location})
		if !strings.Contains(e.Location.Text, "'"+own+" ") {
			t.Errorf("%s: registration is %s", e.Name, e.Location.Text)
		}
		for _, u := range report.Uses {
			if u.EntryID == e.ID {
				check("record", u.Context)
			}
		}
	}
	if len(report.Entries) != 2 || commandRecords(report) != "GET /a, PUT /a" {
		t.Fatalf("entries %q, records %q", entryNames(report), commandRecords(report))
	}
}

// TestExpressRouteChainComments checks that a comment is never taken for a
// handler. The records are of a family that is read in the last handler only.
func TestExpressRouteChainComments(t *testing.T) {
	for _, verb := range []string{".put(change)", ".put(change /* label */)", ".put(\n  change // label\n)", ".put(/* label */ change)", ".put(signedIn, /* label */ change /* label */)"} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + `import { Model, DataTypes } from 'sequelize';
class Parcel extends Model {}
Parcel.init({ label: DataTypes.STRING }, { sequelize });
async function change(req, res) { await Parcel.update({ label: req.body.label }, { where: { id: req.params.id } }); res.end(); }
app.route('/a/:id')` + verb + ";\n"})
		records := 0
		for _, u := range report.Uses {
			if u.Kind == analysis.AuthorizationKind {
				records++
			}
		}
		if entryNames(report) != "PUT /a/:id" || records != 1 {
			t.Errorf("%s: entries %q, %d records", verb, entryNames(report), records)
		}
		for _, g := range report.Entries[0].Gaps {
			if g.Kind == "unresolved_handler" {
				t.Errorf("%s: %+v", verb, g)
			}
		}
	}
}

// TestExpressRouteChainUploadComments checks that an upload belongs to the last
// handler also when comments surround it. The earlier handler has an entry of its
// own, and several paths keep the order of the entries from deciding.
func TestExpressRouteChainUploadComments(t *testing.T) {
	for _, path := range []string{"/a", "/b", "/c", "/d", "/e", "/f"} {
		for _, after := range []string{"intake.single('f'), save", "intake.single('f'), /* keep */ save // last\n"} {
			report := scanSources(t, map[string]string{"server.js": chainHeader + `import fs from 'node:fs';
import multer from 'multer';
const intake = multer({ storage: multer.memoryStorage() });
function save(req, res) { fs.writeFile('/srv/' + req.file.originalname, req.file.buffer, () => res.end()); }
app.route('` + path + "').post(mark, signedIn, " + after + ");\n"})
			access, uploads := map[string]string{}, 0
			for _, e := range report.Entries {
				if e.Access != nil {
					access[e.ID] = e.Access.Authentication
				}
			}
			for _, u := range report.Uses {
				if u.Upload == nil {
					continue
				}
				uploads++
				if access[u.EntryID] != analysis.AccessRequired {
					t.Errorf("%s, %s: the upload is on an entry with access %q", path, after, access[u.EntryID])
				}
				for _, g := range u.Completeness.Coverage {
					if g.Kind == "unresolved_handler" {
						t.Errorf("%s, %s: %+v", path, after, g)
					}
				}
			}
			if uploads != 1 || len(report.Entries) != 2 {
				t.Errorf("%s, %s: %d uploads, %d entries", path, after, uploads, len(report.Entries))
			}
		}
	}
	if report := scanSources(t, map[string]string{"server.js": chainHeader + "app.route('/a').get(/* later */);\n"}); len(report.Entries) != 0 {
		t.Errorf("a call without a handler gives %q", entryNames(report))
	}
}

// TestExpressRouteChainGapsOfMountedRouter checks that the gaps of a router in
// another file are the same when only the file that mounts it is selected.
func TestExpressRouteChainGapsOfMountedRouter(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "server.js", "import express from 'express';\nimport parcels from './parcels.js';\nconst app = express();\napp.use('/v1', parcels);\napp.use('/v2', parcels);\n")
	src := strings.Replace(chainHeader, "const app = express();\n", "const r = express.Router();\n", 1) +
		"r.route(address).get(readFirst);\nconst item = r.route('/b');\nfor (const p of ['/c', '/d']) { r.route(p).get(readFirst); }\nexport default r;\n"
	writeSource(t, root, "parcels.js", src)
	for _, entry := range []string{"", "server.js"} {
		report, err := Analyze(root, entry)
		if err != nil {
			t.Fatal(err)
		}
		if got := commandRecords(report); got != "GET /v1/c, GET /v1/d, GET /v2/c, GET /v2/d" {
			t.Errorf("entry %q: records %q", entry, got)
		}
		for kind, at := range map[string]string{"dynamic_path": "r.route(address)", "route_object_unresolved": "r.route('/b')"} {
			if got := reportGaps(report, src, kind); len(got) != 1 || got[0] != at {
				t.Errorf("entry %q: %s at %q", entry, kind, got)
			}
		}
	}
}

// TestExpressRouteChainGeneratedEndpoints checks that a generated endpoint takes
// the guard of a chain, and that no chain leaves the list because of it: not the
// guard, as in the direct form, and not a route of another router.
func TestExpressRouteChainGeneratedEndpoints(t *testing.T) {
	report := scanSources(t, map[string]string{"server.js": chainHeader + `import finale from 'finale-rest';
import { Model, DataTypes } from 'sequelize';
class Parcel extends Model {}
Parcel.init({ label: DataTypes.STRING }, { sequelize });
app.route('/parcels/:id').delete(signedIn).patch(readFirst);
const office = express.Router();
office.route('/parcels').post((req, res) => res.end());
app.use('/office', office);
finale.initialize({ app, sequelize });
finale.resource({ model: Parcel, endpoints: ['/parcels', '/parcels/:id'] });
`})
	count := map[string]int{}
	for _, e := range report.Entries {
		count[e.Name]++
		if e.Name == "DELETE /parcels/:id" && strings.HasPrefix(e.Location.Text, "finale.") && (e.Access == nil || e.Access.Authentication != analysis.AccessRequired) {
			t.Errorf("the guard of the chain is lost: %+v", e.Access)
		}
	}
	if count["DELETE /parcels/:id"] != 2 || count["PATCH /parcels/:id"] != 1 || count["POST /parcels"] != 1 || count["POST /office/parcels"] != 1 || commandRecords(report) != "PATCH /parcels/:id" {
		t.Fatalf("entries %v, records %q", count, commandRecords(report))
	}
}

// TestExpressRouteChainOverwrittenAttribute checks the credit for a handler that
// replaces a request field before the write.
func TestExpressRouteChainOverwrittenAttribute(t *testing.T) {
	for source, want := range map[string]bool{
		"app.route('/a').all(stamp).post(create);":  true,
		"app.route('/a').post(stamp).post(create);": true,
		"app.route('/a').post(create).all(stamp);":  false,
		"app.route('/a').get(stamp).post(create);":  false,
	} {
		report := scanSources(t, map[string]string{"server.js": chainHeader + `import { Model, DataTypes } from 'sequelize';
class Parcel extends Model {}
Parcel.init({ label: DataTypes.STRING, ownerId: DataTypes.INTEGER }, { sequelize });
function stamp(req, res, next) { req.body.ownerId = 7; next(); }
async function create(req, res) { res.json(await Parcel.create(req.body)); }
` + source + "\n"})
		records := 0
		for _, u := range report.Uses {
			if u.MassAssignment == nil {
				continue
			}
			records++
			overwritten := true
			for _, f := range u.MassAssignment.SecurityFields {
				overwritten = overwritten && !strings.HasSuffix(f.StorageKey, ".ownerId")
			}
			if overwritten != want {
				t.Errorf("%s: ownerId overwritten = %v", source, overwritten)
			}
		}
		if records != 1 {
			t.Errorf("%s: %d records", source, records)
		}
	}
}

// TestRouteChainListsPathOfVerb checks the route list: a verb with a literal path
// of its own is a direct registration, also behind a call of route().
func TestRouteChainListsPathOfVerb(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "server.js", "app.route('/books', books).get('/health', check).post('/x', add);\napp.route('/a').get(check).put(add);\n")
	routes, gaps, err := Routes(parse.Inventory{Root: root, Files: []walk.File{{Path: "server.js", Language: lang.JavaScript}}})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range routes {
		got = append(got, r.Method+" "+r.PathPattern)
	}
	sort.Strings(got)
	if want := "GET /a, GET /health, POST /x, PUT /a"; strings.Join(got, ", ") != want {
		t.Fatalf("routes %q, want %q, gaps %+v", got, want, gaps)
	}
}
