package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestExportedModels: a database model is known by its definition, however its file
// exports it. What only looks like a model stays unknown.
func TestExportedModels(t *testing.T) {
	const (
		mongo = "const mongoose = require('mongoose')\nconst shape = new mongoose.Schema({ title: String })\n"
		esm   = "import mongoose from 'mongoose'\nconst shape = new mongoose.Schema({ title: String })\n"
		class = "const { Sequelize, Model, DataTypes } = require('sequelize')\nconst db = new Sequelize('sqlite::memory:')\nclass Book extends Model {}\nBook.init({ title: DataTypes.STRING, approved: DataTypes.BOOLEAN }, { sequelize: db })\n"
		find  = "res.json(await Book.find({ title: req.body.title }))"
		save  = "res.json(await Book.create(req.body))"
	)
	for _, tc := range []struct {
		name, model, imported, use, want string
	}{
		{"mongoose, assigned call", mongo + "module.exports = mongoose.model('Book', shape)", "const Book = require('./book.js')", find, "nosql_query_candidate"},
		{"mongoose, assigned name", mongo + "const B = mongoose.model('Book', shape)\nmodule.exports = B", "const Book = require('./book.js')", find, "nosql_query_candidate"},
		{"mongoose, object of names", mongo + "const Book = mongoose.model('Book', shape)\nmodule.exports = { Book }", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"mongoose, object with a call", mongo + "module.exports = { Book: mongoose.model('Book', shape) }", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"mongoose, property of exports", mongo + "exports.Book = mongoose.model('Book', shape)", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"mongoose, member of the module", mongo + "exports.Book = mongoose.model('Book', shape)", "const models = require('./book.js')\nconst Book = models.Book", find, "nosql_query_candidate"},
		{"mongoose, named export", esm + "export const Book = mongoose.model('Book', shape)", "import { Book } from './book.js'", find, "nosql_query_candidate"},
		{"mongoose, renamed export", esm + "const B = mongoose.model('Book', shape)\nexport { B as Book }", "import { Book } from './book.js'", find, "nosql_query_candidate"},
		{"mongoose, default call", esm + "export default mongoose.model('Book', shape)", "import Book from './book.js'", find, "nosql_query_candidate"},
		{"mongoose, default name", esm + "const B = mongoose.model('Book', shape)\nexport default B", "import Book from './book.js'", find, "nosql_query_candidate"},
		{"mongoose, index file", esm + "export const Book = mongoose.model('Book', shape)", "import { Book } from './index.js'", find, "nosql_query_candidate"},
		{"mongoose, function of the package", "import { Schema, model } from 'mongoose'\nexport const Book = model('Book', new Schema({ title: String }))", "import { Book } from './book.js'", find, "nosql_query_candidate"},
		{"sequelize, assigned class", class + "module.exports = Book", "const Book = require('./book.js')", save, "mass_assignment_candidate"},
		{"sequelize, object of names", class + "module.exports = { Book }", "const { Book } = require('./book.js')", save, "mass_assignment_candidate"},
		{"sequelize, property of exports", class + "exports.Book = Book", "const { Book } = require('./book.js')", save, "mass_assignment_candidate"},

		{"mongoose, call after a declaration", mongo + "let B\nB = mongoose.model('Book', shape)\nmodule.exports = B", "const Book = require('./book.js')", find, "nosql_query_candidate"},
		{"mongoose, one definition by two names", mongo + "const B = mongoose.model('Book', shape)\nmodule.exports = B\nmodule.exports.default = B", "import Book from './book.js'", find, "nosql_query_candidate"},

		{"replaced by a package", mongo + "let B = mongoose.model('Book', shape)\nB = require('fake-store')\nmodule.exports = B", "const Book = require('./book.js')", find, ""},
		{"another export that is not read", mongo + "module.exports = mongoose.model('Book', shape)\nmodule.exports = require('fake-store')", "const Book = require('./book.js')", find, "nosql_query_candidate"},
		{"export chosen by a condition", mongo + "module.exports = mongoose.model('Book', shape)\nif (process.env.FAKE) { module.exports = require('./index.js') }", "const Book = require('./book.js')", find, "nosql_query_candidate"},
		{"set again in a pattern", mongo + "let Book = mongoose.model('Book', shape);\n({ Book } = require('fake-store'))\nexports.Book = Book", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"export after an and", mongo + "module.exports = mongoose.model('Book', shape)\nprocess.env.FAKE && (module.exports = require('fake-store'))", "const Book = require('./book.js')", find, "nosql_query_candidate"},
		{"exports given to a call", mongo + "exports.Book = mongoose.model('Book', shape)\nObject.assign(module.exports, require('fake-store'))", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"spread after the model", mongo + "const Book = mongoose.model('Book', shape)\nmodule.exports = { Book, ...require('fake-store') }", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"local name exports", mongo + "exports.Book = mongoose.model('Book', shape)\nfunction pack(exports) { exports.Book = 1; return JSON.stringify(exports) }", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"object of exports, then the model", mongo + "module.exports = { limit: 5 }\nmodule.exports.Book = mongoose.model('Book', shape)", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"compiled with a first empty value", mongo + "exports.Book = void 0\nexports.Book = mongoose.model('Book', shape)", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"field of the model in a pattern", mongo + "const Book = mongoose.model('Book', shape);\n[Book.a, Book.b] = [1, 2]\nexports.Book = Book", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"two different models", mongo + "module.exports = mongoose.model('Book', shape)\nmodule.exports = mongoose.model('Shelf', shape)", "const Book = require('./book.js')", find, ""},
		{"spread before the model", mongo + "const Book = mongoose.model('Book', shape)\nmodule.exports = { ...require('fake-store'), Book }", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"another name in a condition", mongo + "exports.Book = mongoose.model('Book', shape)\nif (process.env.SEED) { exports.seed = () => 1 }", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"compiled module", mongo + "Object.defineProperty(exports, '__esModule', { value: true })\nexports.Book = mongoose.model('Book', shape)", "const { Book } = require('./book.js')", find, "nosql_query_candidate"},
		{"set by a function", mongo + "let Book = mongoose.model('Book', shape)\nexports.swap = (x) => { Book = x }\nexports.Book = Book", "const { Book } = require('./book.js')", find, ""},
		{"model of another library", "const cars = require('car-shop')\nmodule.exports = cars.model('Book', {})", "const Book = require('./book.js')", find, ""},
		{"function that is called model", "const model = (name) => ({ find: () => [] })\nmodule.exports = model('Book')", "const Book = require('./book.js')", find, ""},
		{"class of another Model", "class Model {}\nclass Book extends Model {}\nmodule.exports = Book", "const Book = require('./book.js')", save, ""},
		{"assigned again", mongo + "let B = mongoose.model('Book', shape)\nB = { find: () => [] }\nmodule.exports = B", "const Book = require('./book.js')", find, ""},
		{"exported twice", class + "module.exports = Book\nmodule.exports = { create: () => 1 }", "const Book = require('./book.js')", save, "mass_assignment_candidate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := analyzeFiles(t, map[string]string{
				"package.json": `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0","sequelize":"6.0.0"}}`,
				"book.js":      tc.model + "\n",
				"index.js":     "export { Book } from './book.js'\n",
				"server.js":    "const express = require('express')\n" + tc.imported + "\nconst app = express()\napp.use(express.json())\napp.post('/books', async (req, res) => { " + tc.use + " })\n",
			})
			got := ""
			for _, u := range r.Uses {
				if slices.Contains([]string{"nosql_query_candidate", "mass_assignment_candidate"}, u.Kind) {
					got = u.Kind
				}
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// TestExportedModelSchema: the schema of an exported model reaches the record of a query in
// another file, and a second model of the same name leaves it open.
func TestExportedModelSchema(t *testing.T) {
	const direct = "const mongoose = require('mongoose')\nmodule.exports = mongoose.model('Book', new mongoose.Schema({ title: String }))\n"
	for _, tc := range []struct {
		name, model, imported string
		schemas               int
	}{
		{"assigned call", direct, "const Book = require('./book.js')", 1},
		{"object with a call", "const mongoose = require('mongoose')\nmodule.exports = { Book: mongoose.model('Book', new mongoose.Schema({ title: String })) }\n", "const { Book } = require('./book.js')", 1},
		{"named export, imported Schema", "import { Schema, model } from 'mongoose'\nconst shape = new Schema({ title: String })\nexport const Book = model('Book', shape)\n", "import { Book } from './book.js'", 1},
		{"default export", "import mongoose from 'mongoose'\nexport default mongoose.model('Book', new mongoose.Schema({ title: String }))\n", "import Book from './book.js'", 1},
		{"schema of another file, second model of the name", "const mongoose = require('mongoose')\nconst { shape } = require('./shape.js')\nmodule.exports = mongoose.model('Book', shape)\n", "const Book = require('./book.js')\nconst mongoose = require('mongoose')\nmongoose.model('Book', new mongoose.Schema({ title: Object }))", 0},
		{"Schema of another library", "import { model } from 'mongoose'\nimport { Schema } from 'shapes'\nexport const Book = model('Book', new Schema({ title: String }))\n", "import { Book } from './book.js'", 0},
		{"two models of one name", direct, "const Book = require('./book.js')\nconst mongoose = require('mongoose')\nmongoose.model('Book', new mongoose.Schema({ title: Object }))", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := analyzeFiles(t, map[string]string{
				"package.json": `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0"}}`,
				"book.js":      tc.model,
				"server.js":    "const express = require('express')\n" + tc.imported + "\nconst app = express()\napp.use(express.json())\napp.post('/books', async (req, res) => { res.json(await Book.find({ title: req.body.title })) })\n",
			})
			queries, schemas := 0, 0
			for _, u := range r.Uses {
				if u.Kind != "nosql_query_candidate" {
					continue
				}
				queries++
				for _, e := range u.Context {
					if e.Kind == "model_schema" {
						schemas++
					}
				}
			}
			if queries != 1 || schemas != tc.schemas {
				t.Errorf("%d queries with %d schemas, want 1 with %d", queries, schemas, tc.schemas)
			}
		})
	}
}

// TestExportedModelTypes: in TypeScript a type can have the name of the model, and a path can
// be an alias of the project. Neither hides the model.
func TestExportedModelTypes(t *testing.T) {
	const mongo = "import mongoose from 'mongoose'\nconst shape = new mongoose.Schema({ title: String })\n"
	const class = "import { Model, DataTypes } from 'sequelize'\nimport { db } from './db'\n"
	const init = "Book.init({ title: DataTypes.STRING }, { sequelize: db })\n"
	for _, tc := range []struct{ name, model, imported, use, want string }{
		{"type of the name", mongo + "export type Book = mongoose.InferSchemaType<typeof shape>\nexport const Book = mongoose.model('Book', shape)\n", "import { Book } from './models/book'", "find({ title: req.body.title })", "nosql_query_candidate"},
		{"interface of the name", mongo + "export interface Book { title: string }\nexport const Book = mongoose.model<Book>('Book', shape)\n", "import { Book } from './models/book'", "find({ title: req.body.title })", "nosql_query_candidate"},
		{"interface of a class", class + "export interface Book { title: string }\nexport class Book extends Model {}\n" + init, "import { Book } from './models/book'", "create(req.body)", "mass_assignment_candidate"},
		{"namespace of a class", class + "export class Book extends Model {}\nexport namespace Book { export type Row = string }\n" + init, "import { Book } from './models/book'", "create(req.body)", "mass_assignment_candidate"},
		{"alias of a path", mongo + "export const Book = mongoose.model('Book', shape)\n", "import { Book } from '@/models/book'", "find({ title: req.body.title })", "nosql_query_candidate"},
		{"own export and export *", "export * from './old'\n" + mongo + "export const Book = mongoose.model('Book', shape)\n", "import { Book } from './models/book'", "find({ title: req.body.title })", "nosql_query_candidate"},
		{"own export of a package and export *", "export * from './old'\nexport { Book } from 'fake-store'\n", "import { Book } from './models/book'", "find({ title: req.body.title })", ""},
		{"module of a class", class + "export class Book extends Model {}\nexport module Book { export type Row = string }\n" + init, "import { Book } from './models/book'", "create(req.body)", "mass_assignment_candidate"},
		{"two index files", mongo + "export const Book = mongoose.model('Book', shape)\n", "import { Book } from './models'", "find({ title: req.body.title })", "nosql_query_candidate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := analyzeFiles(t, map[string]string{
				"package.json":        `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0","sequelize":"6.0.0"}}`,
				"tsconfig.json":       `{"compilerOptions":{"baseUrl":".","paths":{"@/*":["src/*"]}}}`,
				"src/models/book.ts":  tc.model,
				"src/models/old.ts":   mongo + "export const Book = mongoose.model('Shelf', shape)\n",
				"src/models/all.ts":   "export * from './book'\n",
				"src/models/index.ts": "export * from './book'\nexport * from './all'\n",
				"src/server.ts":       "import express from 'express'\n" + tc.imported + "\nconst app = express()\napp.use(express.json())\napp.post('/books', async (req, res) => { await Book." + tc.use + "; res.end() })\n",
			})
			if got := slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool {
				return u.Kind == "nosql_query_candidate" || u.Kind == "mass_assignment_candidate"
			}); got != (tc.want != "") {
				t.Errorf("a record: %v, want %q", got, tc.want)
			}
			if tc.want != "" && !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Kind == tc.want }) {
				t.Errorf("no %s", tc.want)
			}
		})
	}
}

// TestExportedModelTables: what the scanner knows of a model does not depend on how its file
// exports it: which field holds a credential, and which model another one belongs to.
func TestExportedModelTables(t *testing.T) {
	const head = "import mongoose from 'mongoose'\nimport crypto from 'node:crypto'\n"
	files := map[string]string{
		"Member": head + "const shape = new mongoose.Schema({ label: String, proof: { type: String, set: (v) => crypto.createHash('sha256').update(v).digest('hex') } })\n",
		"Book":   head + "const shape = new mongoose.Schema({ title: String, holder: { type: mongoose.Schema.Types.ObjectId, ref: 'Member' } })\n",
	}
	records := func(export, imported, last, other string) string {
		program := map[string]string{"a/other.js": other, "package.json": `{"type":"module","dependencies":{"express":"4.19.0","mongoose":"8.0.0"}}`}
		imports := ""
		for _, name := range []string{"Member", "Book"} {
			program[name+".js"] = files[name] + strings.ReplaceAll(export, "NAME", name) + "\n"
			imports += strings.ReplaceAll(imported, "NAME", name) + "\n"
		}
		program["server.js"] = "import express from 'express'\n" + imports + "const app = express()\napp.use(express.json())\n" +
			"app.get('/all', async (req, res) => { res.json(await Book.find({}).populate('holder')) })\n" +
			"app.get('/one/:id', async (req, res) => { const row = await Book.findById(req.params.id); res.json(row) })\n" + last + "\n"
		var out []string
		for _, u := range analyzeFiles(t, program).Uses {
			if u.Authorization != nil {
				out = append(out, fmt.Sprintf("%v with %d fields at line %d", u.Authorization.Facets, len(u.Authorization.ResponseFields), u.Sink.Span.StartLine))
			}
		}
		slices.Sort(out)
		return strings.Join(out, ", ")
	}
	want := records("export const NAME = mongoose.model('NAME', shape)", "import { NAME } from './NAME.js'", "", "")
	if strings.Count(want, "data_exposure") != 2 {
		t.Fatalf("the control has the records %q", want)
	}
	for _, form := range [][2]string{
		{"export default mongoose.model('NAME', shape)", "import NAME from './NAME.js'"},
		{"const M = mongoose.model('NAME', shape)\nexport default M", "import NAME from './NAME.js'"},
		{"exports.NAME = mongoose.model('NAME', shape)", "import { NAME } from './NAME.js'"},
		{"module.exports = { NAME: mongoose.model('NAME', shape) }", "import { NAME } from './NAME.js'"},
	} {
		if got := records(form[0], form[1], "", ""); got != want {
			t.Errorf("%s: got %q, want %q", form[0], got, want)
		}
	}
	// What the page exports itself, and a model of the same name that it does not load, change nothing.
	const own, use = "exports.NAME = mongoose.model('NAME', shape)", "import { NAME } from './NAME.js'"
	for _, last := range []string{
		"if (import.meta.main) { app.listen(3000) } else { module.exports = app }",
		"const server = module.exports = app.listen(3000)",
		"exports.start = function () { exports.server = app.listen(3000) }",
	} {
		if got := records(own, use, last, ""); got != want {
			t.Errorf("%s: got %q, want %q", last, got, want)
		}
	}
	for _, other := range []string{
		"import mongoose from 'mongoose'\nexport default mongoose.model('Book', new mongoose.Schema({ title: String }))\n",
		"import mongoose from 'mongoose'\nconst Member = mongoose.model('Member', new mongoose.Schema({ label: String }))\nawait Member.deleteMany({})\n",
	} {
		if got := records(own, use, "", other); got != want {
			t.Errorf("%s: got %q, want %q", other, got, want)
		}
	}
}

// TestModelBesideAnExport: a model that a file uses itself does not depend on what the file exports.
func TestModelBesideAnExport(t *testing.T) {
	for _, last := range []string{
		"if (require.main === module) { app.listen(3000) } else { module.exports = app }",
		"if (process.env.NODE_ENV === 'test') { module.exports = app }",
		"const server = module.exports = app.listen(3000)",
	} {
		r := analyzeFiles(t, map[string]string{
			"package.json": `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0"}}`,
			"server.js": "const express = require('express')\nconst mongoose = require('mongoose')\nconst app = express()\napp.use(express.json())\n" +
				"const Book = mongoose.model('Book', new mongoose.Schema({ title: String }))\n" +
				"app.post('/books', async (req, res) => { await Book.find({ title: req.body.title }); res.end() })\n" + last + "\n",
		})
		if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Kind == "nosql_query_candidate" }) {
			t.Errorf("no record with the last line %s", last)
		}
	}
}

// TestModelLabelTwice: a name leads to one definition of a model. A label, as in ref: 'Member',
// stands for each definition, so a seed script never hides the model that the page uses.
func TestModelLabelTwice(t *testing.T) {
	const head = "import mongoose from 'mongoose'\nimport crypto from 'node:crypto'\n"
	const member = head + "export const Member = mongoose.model('Member', new mongoose.Schema({ label: String, proof: { type: String, set: (v) => crypto.createHash('sha256').update(v).digest('hex') } }))\n"
	const seed = head + "mongoose.model('Member', new mongoose.Schema({ label: String }))\n"
	const linked, plain = "{ type: mongoose.Schema.Types.ObjectId, ref: 'Member' }", "String"
	book := func(holder string) string {
		return head + "export const Book = mongoose.model('Book', new mongoose.Schema({ title: String, holder: " + holder + " }))\n"
	}
	for _, tc := range []struct {
		name, holder, otherBook, load string
		want                          int
	}{
		{"loaded without a name", linked, "", "import './member.js'\n", 2},
		{"loaded by another file", linked, "", "import './load.js'\n", 2},
		{"no import of it at all", linked, "", "", 2},
		{"another Book refers to a member", plain, book(linked), "import './member.js'\n", 0},
		{"another Book does not", linked, book(plain), "import './member.js'\n", 2},
	} {
		r := analyzeFiles(t, map[string]string{
			"package.json": `{"type":"module","dependencies":{"express":"4.19.0","mongoose":"8.0.0"}}`,
			"member.js":    member, "a/seed.js": seed, "z/seed.js": seed, "a/book.js": tc.otherBook, "book.js": book(tc.holder), "load.js": "import './member.js'\n",
			"server.js": "import express from 'express'\n" + tc.load + "import { Book } from './book.js'\nconst app = express()\n" +
				"app.get('/all', async (req, res) => { res.json(await Book.find({}).populate('holder')) })\n" +
				"app.get('/one/:id', async (req, res) => { const row = await Book.findById(req.params.id); res.json(row) })\n",
		})
		got := 0
		for _, u := range r.Uses {
			if u.Authorization != nil {
				got++
			}
		}
		if got != tc.want {
			t.Errorf("%s: %d authorization records, want %d", tc.name, got, tc.want)
		}
	}
}

// TestStoredValueStaysInTheResult: a library returns the record that it stored, so the value
// that was sent to it still reaches what the page does with the result. That holds when the
// model is known, in its own file or in the same one.
func TestStoredValueStaysInTheResult(t *testing.T) {
	const head = "const express = require('express')\nconst fs = require('fs')\nconst { exec } = require('child_process')\nconst { Pool } = require('pg')\nconst pool = new Pool()\nconst app = express()\napp.use(express.json())\n"
	const mongoose = "const mongoose = require('mongoose')\nconst Invoice = mongoose.model('Invoice', new mongoose.Schema({ note: String }))\n"
	const sequelize = "const { Sequelize, Model, DataTypes } = require('sequelize')\nconst db = new Sequelize('sqlite::memory:')\nclass Invoice extends Model {}\nInvoice.init({ note: DataTypes.STRING }, { sequelize: db })\n"
	uses := map[string]string{
		"command_execution_candidate": "exec('ls ' + u.note)",
		"xss_candidate":               "res.send('<p>' + u.note + '</p>')",
		"open_redirect_candidate":     "res.redirect(u.note)",
		"path_traversal_candidate":    "fs.readFile('/data/' + u.note, () => {})",
		"ssrf_candidate":              "await fetch(u.note)",
		"sql_query_candidate":         "await pool.query(\"SELECT * FROM t WHERE a = '\" + u.note + \"'\")",
	}
	writes := map[string]string{
		"create":       "const u = await Invoice.create({ note: req.body.note });",
		"then":         "await Invoice.create({ note: req.body.note }).then(async (u) => { USE }); return;",
		"new and save": "const d = new Invoice({ note: req.body.note }); const u = await d.save();",
	}
	for library, model := range map[string]string{"mongoose": mongoose, "sequelize": sequelize} {
		for _, own := range []bool{false, true} {
			for form, write := range writes {
				for kind, use := range uses {
					text := strings.Replace(write+" USE", "USE", use, 1)
					files := map[string]string{
						"package.json": `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0","sequelize":"6.0.0","pg":"8.0.0"}}`,
						"server.js":    head + model + "app.post('/x', async (req, res) => { " + text + " })\n",
					}
					if own {
						files["invoice.js"] = model + "module.exports = Invoice\n"
						files["server.js"] = head + "const Invoice = require('./invoice')\napp.post('/x', async (req, res) => { " + text + " })\n"
					}
					r := analyzeFiles(t, files)
					if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Kind == kind && len(u.Dependencies) > 0 }) {
						t.Errorf("%s, own file %v, %s: no %s", library, own, form, kind)
					}
				}
			}
		}
	}
	r := analyzeFiles(t, map[string]string{
		"package.json": `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0"}}`,
		"server.js":    head + mongoose + "app.post('/x', async (req, res) => { const u = await Invoice.insertMany([{ note: req.body.note }]); exec('ls ' + u[0].note) })\n",
	})
	if !slices.ContainsFunc(r.Uses, func(u analysis.CandidateUse) bool { return u.Kind == "command_execution_candidate" }) {
		t.Error("insertMany: no command")
	}
}

// TestTwoServicesOneLabel: two services of a repository can use the same label. Every fact of a
// record comes from its own service, and a populate gives one record for each page.
func TestTwoServicesOneLabel(t *testing.T) {
	const head = "import mongoose from 'mongoose'\nimport crypto from 'node:crypto'\n"
	const app = "import express from 'express'\nconst app = express()\napp.use(express.json())\n"
	const pages = "app.post('/f', async (req, res) => { res.json(await Invoice.find({ owner: req.body.owner })) })\n" +
		"app.post('/c', async (req, res) => { await Invoice.create(req.body); res.end() })\n" +
		"app.get('/p', async (req, res) => { res.json(await Invoice.find({}).populate('payer')) })\n"
	const payer = head + "mongoose.model('Payer', new mongoose.Schema({ proof: { type: String, set: (v) => crypto.createHash('sha256').update(v).digest('hex') } }))\n"
	define := func(service string) string {
		return "mongoose.model('Invoice', new mongoose.Schema({ owner: String, " + service + ": String, payer: { type: mongoose.Schema.Types.ObjectId, ref: 'Payer' } }))\n"
	}
	for form, write := range map[string]func(service string) map[string]string{
		"same file": func(s string) map[string]string {
			return map[string]string{"server.js": head + app + "const Invoice = " + define(s) + pages}
		},
		"export const": func(s string) map[string]string {
			return map[string]string{"invoice.js": head + "export const Invoice = " + define(s), "server.js": "import { Invoice } from './invoice.js'\n" + app + pages}
		},
		"export default": func(s string) map[string]string {
			return map[string]string{"invoice.js": head + "export default " + define(s), "server.js": "import Invoice from './invoice.js'\n" + app + pages}
		},
	} {
		files := map[string]string{"package.json": `{"type":"module","dependencies":{"express":"4.19.0","mongoose":"8.0.0"}}`}
		services := []string{"alpha", "beta", "gamma"}
		for _, s := range services {
			files[s+"/payer.js"] = payer
			for name, text := range write(s) {
				files[s+"/"+name] = text
			}
		}
		records := map[string]int{}
		for _, u := range analyzeFiles(t, files).Uses {
			service, _, _ := strings.Cut(u.Sink.Span.File, "/")
			switch u.Kind {
			case "nosql_query_candidate", "mass_assignment_candidate", analysis.AuthorizationKind:
			default:
				continue
			}
			records[service+" "+u.Kind]++
			evidence := slices.Clone(u.Context)
			if u.Completeness != nil {
				for _, list := range u.Completeness.Evidence {
					evidence = append(evidence, list...)
				}
			}
			for _, e := range evidence {
				if e.Kind != "other_model_definition" && e.Span.File != "package.json" && !strings.HasPrefix(e.Span.File, service+"/") {
					t.Errorf("%s: %s of %s cites %s in %s", form, u.Kind, service, e.Kind, e.Span.File)
				}
			}
			if u.Authorization != nil && !strings.Contains(u.Authorization.SubjectClass, service+"/") {
				t.Errorf("%s: %s names %s", form, service, u.Authorization.SubjectClass)
			}
		}
		for _, s := range services {
			for _, kind := range []string{"nosql_query_candidate", "mass_assignment_candidate", analysis.AuthorizationKind} {
				if records[s+" "+kind] != 1 {
					t.Errorf("%s: %d of %s in %s, want 1", form, records[s+" "+kind], kind, s)
				}
			}
		}
	}
}

// TestUpdatedRow: a row that was read and then updated has the values that were written, and its
// other fields are still read from storage.
func TestUpdatedRow(t *testing.T) {
	const head = "const express = require('express')\nconst fs = require('fs')\nconst { exec } = require('child_process')\nconst { Pool } = require('pg')\nconst pool = new Pool()\nconst app = express()\napp.use(express.json())\nconst Invoice = require('./invoice')\n"
	models := map[string]string{
		"sequelize": "const { Sequelize, Model, DataTypes } = require('sequelize')\nconst db = new Sequelize('sqlite::memory:')\nclass Invoice extends Model {}\nInvoice.init({ note: DataTypes.STRING, other: DataTypes.STRING }, { sequelize: db })\nmodule.exports = Invoice\n",
		"mongoose":  "const mongoose = require('mongoose')\nmodule.exports = mongoose.model('Invoice', new mongoose.Schema({ note: String, other: String }))\n",
	}
	uses := map[string]string{
		"command_execution_candidate": "exec('ls ' + VALUE)",
		"xss_candidate":               "res.send('<p>' + VALUE + '</p>')",
		"open_redirect_candidate":     "res.redirect(VALUE)",
		"path_traversal_candidate":    "fs.readFile('/data/' + VALUE, () => {})",
		"ssrf_candidate":              "await fetch(VALUE)",
		"sql_query_candidate":         "await pool.query(\"SELECT * FROM t WHERE a = '\" + VALUE + \"'\")",
	}
	for name, row := range map[string]struct{ library, read, update string }{
		"findByPk":            {"sequelize", "Invoice.findByPk(1)", "update({ note: req.body.note })"},
		"findOne":             {"sequelize", "Invoice.findOne({})", "update({ note: req.body.note })"},
		"options":             {"sequelize", "Invoice.findByPk(1)", "update({ note: req.body.note }, { silent: true })"},
		"Mongoose, findOne":   {"mongoose", "Invoice.findOne({})", "updateOne({ note: req.body.note })"},
		"the whole body":      {"sequelize", "Invoice.findByPk(1)", "update(req.body)"},
		"a spread":            {"sequelize", "Invoice.findByPk(1)", "update({ ...req.body, other: 'x' })"},
		"a name for the data": {"sequelize", "Invoice.findByPk(1)", "update(data)"},
	} {
		for kind, use := range uses {
			body := "const data = { note: req.body.note }; const r = await " + row.read + "; if (!r) return res.sendStatus(404); const u = await r." + row.update + "; "
			records := func(field string) (out []analysis.CandidateUse) {
				for _, u := range analyzeFiles(t, map[string]string{
					"package.json": `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0","sequelize":"6.0.0","pg":"8.0.0"}}`,
					"invoice.js":   models[row.library],
					"server.js":    head + "app.post('/x', async (req, res) => { " + body + strings.Replace(use, "VALUE", "u."+field, 1) + " })\n",
				}).Uses {
					if u.Kind == kind {
						out = append(out, u)
					}
				}
				return out
			}
			found := records("note")
			if len(found) != 1 || !strings.HasPrefix(found[0].Dependencies[0].Source.Text, "req.body") {
				t.Errorf("%s, %s: want one record with the request value; got %+v", name, kind, found)
				continue
			}
			for _, g := range found[0].Completeness.Blockers {
				if g.Kind == "storage_origin_unresolved" {
					t.Errorf("%s, %s: the written value counts as stored", name, kind)
				}
			}
			if strings.Contains(row.update, "{ note: req.body.note }") {
				for _, u := range records("other") {
					if len(u.Dependencies) != 1 || u.Dependencies[0].StorageKey == "" {
						t.Errorf("%s, %s: a field that was not written is read from storage; got %+v", name, kind, u.Dependencies)
					}
				}
			}
		}
	}
}

// TestStoredOutputOfTwoServices: an output takes its writes from its own definition of the model.
// Each service has a writer and a page. WRITE of alpha must not decide the page of beta.
func TestStoredOutputOfTwoServices(t *testing.T) {
	const head = "import express from 'express'\nimport mongoose from 'mongoose'\nimport esc from 'escape-html'\nconst app = express()\napp.use(express.json())\n"
	const define = "mongoose.model('Invoice', new mongoose.Schema({ note: String }))\n"
	const page = "app.get('/r', async (req, res) => { const r = await Invoice.findOne({}); res.send('<p>' + r.note + '</p>') })\n"
	forms := map[string][2]string{ // the file of the model, and how the server gets it
		"module.exports": {"import mongoose from 'mongoose'\nmodule.exports = " + define, "const Invoice = require('./invoice')\n"},
		"export default": {"import mongoose from 'mongoose'\nexport default " + define, "import Invoice from './invoice.js'\n"},
		"export const":   {"import mongoose from 'mongoose'\nexport const Invoice = " + define, "import { Invoice } from './invoice.js'\n"},
		"the same file":  {"", "const Invoice = " + define},
	}
	const api = "app.get('/BETA/api', async (req, res) => { const r = await Invoice.findOne({}); res.json(r) })\n"
	const show = "fetch('/beta/api').then(r => r.json()).then(d => { document.getElementById('x').innerHTML = d.note })\n"
	const safe, raw, whole, fixed = "Invoice.create({ note: esc(req.body.note) })", "Invoice.create({ note: req.body.note })", "Invoice.create(req.body)", "Invoice.create({ note: 'fixed' })"
	for form, text := range forms {
		for _, tc := range []struct {
			name, alpha, beta string
			protection        string
			linked            bool
		}{
			{"alpha safe, beta whole", safe, whole, "raw", false},
			{"alpha safe, beta raw", safe, raw, "raw", true},
			{"alpha raw, beta fixed", raw, fixed, "raw", false},
			{"alpha raw, beta safe", raw, safe, "raw", false},
			{"alpha whole, beta safe", whole, safe, "raw", false},
			{"alpha safe, beta safe", safe, safe, "sanitized", true},
		} {
			files := map[string]string{"package.json": `{"type":"module","dependencies":{"express":"4.19.0","mongoose":"8.0.0","escape-html":"1.0.3"}}`}
			for service, write := range map[string]string{"alpha": tc.alpha, "beta": tc.beta} {
				files[service+"/server.js"] = head + text[1] + "app.post('/w', async (req, res) => { await " + write + "; res.end() })\n" + page + strings.Replace(api, "BETA", service, 1)
				if text[0] != "" {
					files[service+"/invoice.js"] = text[0]
				}
			}
			files["beta/public/a.js"] = show
			found := 0
			for _, u := range xssUses(analyzeFiles(t, files)) {
				if !strings.HasPrefix(u.Sink.Span.File, "beta/") {
					continue
				}
				found++
				for _, d := range u.Dependencies {
					for _, e := range append(slices.Clone(d.Transfers), d.Source) {
						if !strings.HasPrefix(e.Span.File, "beta/") {
							t.Errorf("%s, %s: beta cites %s", form, tc.name, e.Span.File)
						}
					}
				}
				if u.XSS.Protection != tc.protection || u.XSS.OriginResolved != tc.linked {
					t.Errorf("%s, %s: %s, linked %v; want %s, %v", form, tc.name, u.XSS.Protection, u.XSS.OriginResolved, tc.protection, tc.linked)
				}
			}
			if found != 2 {
				t.Errorf("%s, %s: %d outputs of beta, want the page and the script", form, tc.name, found)
			}
		}
	}
}

// TestStoredOutputJoins: one definition that two files use is one storage. A call that only names
// the label can mean every definition of it.
func TestStoredOutputJoins(t *testing.T) {
	const head = "const express = require('express')\nconst mongoose = require('mongoose')\nconst app = express()\napp.use(express.json())\n"
	const write = "app.post('/w', async (req, res) => { await Invoice.create({ note: req.body.note }); res.end() })\n"
	const page = "app.get('/r', async (req, res) => { const r = await Invoice.findOne({}); res.send('<p>' + r.note + '</p>') })\n"
	const model = "const mongoose = require('mongoose')\nmodule.exports = mongoose.model('Invoice', new mongoose.Schema({ note: String }))\n"
	const byName, byLabel = "const Invoice = require('./invoice')\n", "const Invoice = mongoose.model('Invoice')\n"
	for name, get := range map[string][2]string{
		"both by name": {byName, byName}, "write by label": {byLabel, byName}, "read by label": {byName, byLabel}, "both by label": {byLabel, byLabel},
	} {
		for _, second := range []string{"", model} {
			for _, field := range []string{"note", "_id"} { // an _id that the request writes is not a generated one
				uses := xssUses(analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0"}}`,
					"invoice.js": model, "other/invoice.js": second, "w.js": head + get[0] + strings.ReplaceAll(write, "note", field), "r.js": head + get[1] + strings.ReplaceAll(page, "note", field)}))
				if field == "note" {
					sent := xssUses(analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","mongoose":"8.0.0"}}`,
						"invoice.js": model, "other/invoice.js": second, "w.js": head + get[0] + write, "r.js": head + get[1] + "app.get('/api', async (req, res) => { const r = await Invoice.findOne({}); res.json(r) })\n",
						"public/a.js": "fetch('/api').then(r => r.json()).then(d => { document.getElementById('x').innerHTML = d.note })\n"}))
					if len(sent) != 1 || sent[0].Dependencies[0].Source.Text != "req.body.note" {
						t.Errorf("%s, second definition %v, sent as JSON: want one output with the write; got %+v", name, second != "", sent)
					}
				}
				if len(uses) != 1 || !uses[0].XSS.OriginResolved || uses[0].Dependencies[0].Source.Text != "req.body."+field {
					t.Errorf("%s, second definition %v, %s: want one output with the write; got %+v", name, second != "", field, uses)
				}
			}
		}
	}
}

// TestWholeWriteBesideASafeOne: a write whose fields are not all known can set any field, so a
// protected write beside it does not decide the output.
func TestWholeWriteBesideASafeOne(t *testing.T) {
	const head = "const express = require('express')\nconst esc = require('escape-html')\nconst mongoose = require('mongoose')\nconst { Sequelize, Model, DataTypes } = require('sequelize')\nconst { PrismaClient } = require('@prisma/client')\nconst prisma = new PrismaClient()\nconst db = new Sequelize('sqlite::memory:')\nconst app = express()\napp.use(express.json())\nconst M = mongoose.model('M', new mongoose.Schema({ t: String }))\nclass S extends Model {}\nS.init({ t: DataTypes.STRING }, { sequelize: db })\n"
	for name, tc := range map[string]struct{ safe, second, read string }{
		"Mongoose":           {"M.create({ t: esc(req.body.t) })", "M.create(req.body)", "M.findOne({})"},
		"Mongoose, a spread": {"M.create({ t: esc(req.body.t) })", "M.create({ ...req.body })", "M.findOne({})"},
		"Mongoose, brackets": {"M.create((({ t: esc(req.body.t) })))", "M.create((req.body))", "M.findOne({})"},
		"Mongoose, save":     {"M.create({ t: esc(req.body.t) })", "new M(req.body).save()", "M.findOne({})"},
		"Sequelize":          {"S.create({ t: esc(req.body.t) })", "S.create(req.body)", "S.findOne({})"},
		"Prisma":             {"prisma.m.create({ data: { t: esc(req.body.t) } })", "prisma.m.create({ data: req.body })", "prisma.m.findFirst({})"},
	} {
		for _, api := range []bool{false, true} {
			for _, second := range []string{"", tc.second} {
				files := map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","escape-html":"1.0.3","mongoose":"8.0.0","sequelize":"6.0.0","@prisma/client":"5.0.0"}}`}
				text := head + "app.post('/a', async (req, res) => { await " + tc.safe + "; res.end() })\n"
				if second != "" {
					text += "app.post('/b', async (req, res) => { const d = " + second + "; await d; res.end() })\n"
				}
				if api {
					text += "app.get('/api/r', async (req, res) => { const r = await " + tc.read + "; res.json({ o: r.t }) })\n"
					files["public/a.js"] = "fetch('/api/r').then(r => r.json()).then(d => { document.getElementById('x').innerHTML = d.o })\n"
				} else {
					text += "app.get('/r', async (req, res) => { const r = await " + tc.read + "; res.send('<b>' + r.t) })\n"
				}
				files["server.js"] = text
				uses := xssUses(analyzeFiles(t, files))
				if len(uses) != 1 {
					t.Errorf("%s, JSON %v: want one output; got %+v", name, api, uses)
				} else if protected := uses[0].XSS.Protection == "sanitized"; protected == (second != "") || !api && protected != uses[0].XSS.OriginResolved {
					t.Errorf("%s, JSON %v, second write %q: %s", name, api, second, uses[0].XSS.Protection)
				}
			}
		}
	}
}

// TestStoredResultFields: what the result of a write holds in each field.
func TestStoredResultFields(t *testing.T) {
	const head = "const express = require('express')\nconst esc = require('escape-html')\nconst { Sequelize, Model, DataTypes } = require('sequelize')\nconst db = new Sequelize('sqlite::memory:')\nconst app = express()\napp.use(express.json())\nclass S extends Model {}\nS.init({ t: DataTypes.STRING, o: DataTypes.STRING, c: { type: DataTypes.STRING, set (v) { this.setDataValue('c', esc(v)) } } }, { sequelize: db })\n"
	for body, want := range map[string]string{
		"const u = await S.create({ t: req.body.t }); res.send('<b>' + u.t)":                                                  "raw req.body.t",
		"const u = await S.create({ c: req.body.t }); res.send('<b>' + u.c)":                                                  "sanitized req.body.t",
		"const r = await S.findByPk(1); const u = await r.update({ c: req.body.t }); res.send('<b>' + u.c)":                   "sanitized req.body.t",
		"const r = await S.findByPk(1); r.o = req.body.o; const u = await r.update({ t: req.body.t }); res.send('<b>' + u.o)": "raw req.body.o",
		"const r = await S.findByPk(1); r.t = req.body.o; const u = await r.update({ t: req.body.t }); res.send('<b>' + u.t)": "raw req.body.t",
	} {
		uses := xssUses(analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","escape-html":"1.0.3","sequelize":"6.0.0"}}`,
			"server.js": head + "app.post('/x', async (req, res) => { " + body + " })\n"}))
		if len(uses) != 1 || len(uses[0].Dependencies) != 1 || uses[0].XSS.Protection+" "+uses[0].Dependencies[0].Source.Text != want {
			t.Errorf("%s: want %s; got %+v", body, want, uses)
		}
	}
}

// TestStoredObjectForms: a page shows the field t of a stored row. Each program has one write that
// encodes t, and WRITE beside it, for a model of the same file and one of its own file.
func TestStoredObjectForms(t *testing.T) {
	const esc = "const esc = require('escape-html')\n"
	const define = "mongoose.model('M', new mongoose.Schema({ t: String, o: String }))\n"
	const routes = "const express = require('express')\nconst app = express()\napp.use(express.json())\nasync function save(d) { await M.create(d) }\n" +
		"app.post('/a', async (req, res) => { await M.create({ t: esc(req.body.t) }); res.end() })\napp.post('/b', async (req, res) => { const b = req.body; WRITE; res.end() })\n" +
		"app.get('/r', async (req, res) => { const r = await M.findOne({}); res.send('<b>' + r.t) })\n"
	forms := map[string]bool{ // whether the page is protected
		"await M.create({ ...b, t: esc(b.t) })":                                                 true,
		"const r = new M(b); r.t = esc(b.t); await r.save()":                                    true,
		"const r = await M.create({ t: esc(b.t) }); r.o = b.o; await r.save()":                  true,
		"const r = await M.create({ o: b.o }); await r.save()":                                  true,
		"await M.create(b.a ? { t: esc(b.t) } : { t: esc(b.o) })":                               true,
		"const d = {}; d.t = esc(b.t); await M.create(d)":                                       true,
		"await M.create({ t: esc(b.t), ...(b.o && { o: b.o }) })":                               true,
		"await M.create(Object.assign({}, { t: esc(b.t) }))":                                    true,
		"await M.create((/* x */ { t: esc(b.t) }))":                                             true,
		"await M.create([{ t: esc(b.t) }])":                                                     true,
		"const r = await M.findOne({}); r.set({ t: esc(b.t) }); await r.save()":                 true,
		"await M.create(b.a || { t: esc(b.t) })":                                                false,
		"await M.create({ t: esc(b.t), ...b })":                                                 false,
		"const d = { t: esc(b.t) }; Object.assign(d, b); await M.create(d)":                     false,
		"const d = { t: esc(b.t) }; d[b.k] = b.v; await M.create(d)":                            false,
		"await M.create({ t: esc(b.t), [b.k]: b.v })":                                           false,
		"await M.create([{ t: esc(b.t) }, b])":                                                  false,
		"const { o, ...rest } = b; await M.create(rest)":                                        false,
		"await M.insertMany([b])":                                                               false,
		"const r = await M.findOne({}); r.set(b); await r.save()":                               false,
		"const r = await M.findOne({}); Object.assign(r, b); await r.save()":                    false,
		"const r = await M.findOne({}); r[b.k] = b.v; await r.save()":                           false,
		"const r = b.a ? await M.findOne({}) : b; await M.create(r)":                            false,
		"const d = { o: 'x' }; Object.assign(d, b); await M.create(d)":                          false,
		"const d = { o: 'x' }; d[b.k] = b.v; await M.create(d)":                                 false,
		"const r = await M.create({ o: b.o }); if (b.a) { r.t = esc(b.t) } await r.save()":      false,
		"const d = { o: b.o }; const r = new M(d); d.t = esc(b.t); await M.create(b.a ? r : d)": false,
		"const d = await load(req); await M.create(d)":                                          false,
		"await save(b)": false,
		"const d = { t: esc(b.t), o: '' }; Object.assign(d, { t: b.o }); await M.create(d)": false,
		"const r = await M.create({ o: b.o, t: 'x' }); await r.updateOne({ t: b.t })":       false,
	}
	for write, want := range forms {
		for own, files := range map[string]map[string]string{
			"same file": {"server.js": "const mongoose = require('mongoose')\nconst M = " + define + esc + routes},
			"own file":  {"m.js": "const mongoose = require('mongoose')\nmodule.exports = " + define, "server.js": "const M = require('./m')\n" + esc + routes},
		} {
			files["server.js"] = strings.Replace(files["server.js"], "WRITE", write, 1)
			files["package.json"] = `{"dependencies":{"express":"4.19.0","escape-html":"1.0.3","mongoose":"8.0.0"}}`
			uses := xssUses(analyzeFiles(t, files))
			if len(uses) != 1 {
				t.Errorf("%s, %s: want one output; got %+v", own, write, uses)
			} else if got := uses[0].XSS.Protection == "sanitized" && uses[0].XSS.OriginResolved; got != want {
				t.Errorf("%s, %s: protected %v, %s", own, write, got, uses[0].XSS.Protection)
			}
		}
	}
}

// TestUpdatedRowReads: the ways to read a field of the row that an update returned.
func TestUpdatedRowReads(t *testing.T) {
	const head = "const express = require('express')\nconst esc = require('escape-html')\nconst { exec } = require('child_process')\nconst { Sequelize, Model, DataTypes } = require('sequelize')\nconst db = new Sequelize('sqlite::memory:')\nconst app = express()\napp.use(express.json())\nclass S extends Model {}\nS.init({ note: DataTypes.STRING, other: DataTypes.STRING }, { sequelize: db })\n"
	found := func(body string) bool {
		for _, u := range analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","sequelize":"6.0.0","escape-html":"1.0.3"}}`,
			"server.js": head + "app.post('/x', async (req, res) => { " + body + "; res.end() })\n"}).Uses {
			if strings.HasPrefix(u.Kind, "command") && slices.ContainsFunc(u.Dependencies, func(d analysis.Dependency) bool { return strings.HasPrefix(d.Source.Text, "req.body") }) {
				return true
			}
		}
		return false
	}
	if !found("const r = await S.findByPk(1); r[req.body.k] = esc(req.body.v); exec('ls ' + r.note)") {
		t.Errorf("no command record for an encoded value under a key that is not known")
	}
	for _, row := range []string{"await S.findByPk(1)", "await S.create({ other: 'x' })"} {
		for _, read := range []string{
			"const u = await r.update({ note: req.body.note }); exec('ls ' + u.note)", "const u = await r.update({ note: req.body.note }); exec('ls ' + u.get('note'))",
			"const u = await r.update({ note: req.body.note }); exec('ls ' + u.getDataValue('note'))", "const u = await r.update({ note: req.body.note }); exec('ls ' + u.dataValues.note)",
			"const { note } = await r.update({ note: req.body.note }); exec('ls ' + note)", "const u = await r.update({ [req.body.k]: req.body.v }); exec('ls ' + u.note)",
			"const u = await r.update(req.body); exec('ls ' + u.note)", "const a = await r.update({ note: req.body.note }); const u = await a.update({ other: 'x' }); exec('ls ' + u.note)",
		} {
			if !found("const r = " + row + "; " + read) {
				t.Errorf("%s, %s: no command record with the request value", row, read)
			}
		}
	}
}

// TestUpdatedRowAsAWhole: the row that an update returned is the stored row, as it was before the
// update. A value that a call makes from it does not come from the request.
func TestUpdatedRowAsAWhole(t *testing.T) {
	r := analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","sequelize":"6.0.0"}}`,
		"server.js": "const express = require('express')\nconst { exec } = require('child_process')\nconst lib = require('some-lib')\nconst { Sequelize, Model, DataTypes } = require('sequelize')\nconst db = new Sequelize('sqlite::memory:')\nconst app = express()\napp.use(express.json())\nclass S extends Model {}\nS.init({ note: DataTypes.STRING }, { sequelize: db })\n" +
			"app.post('/x', async (req, res) => { const r = await S.findByPk(1); const u = await r.update({ note: req.body.note }); exec('ls ' + lib.token(u)); res.end() })\n"})
	for _, u := range r.Uses {
		if strings.HasPrefix(u.Kind, "command") && len(u.Dependencies) > 0 {
			t.Errorf("want no request value in the command; got %+v", u.Dependencies)
		}
	}
}

// TestRowsInObjects: a page of a row, or of an object made from rows. M stores t as it was sent,
// U stores it encoded.
func TestRowsInObjects(t *testing.T) {
	const head = "const express = require('express')\nconst esc = require('escape-html')\nconst mongoose = require('mongoose')\nconst app = express()\napp.use(express.json())\nconst M = mongoose.model('M', new mongoose.Schema({ t: String }))\nconst U = mongoose.model('U', new mongoose.Schema({ t: String }))\n" +
		"app.post('/w', async (req, res) => { await M.create({ t: req.body.t }); await U.create({ t: esc(req.body.t) }); res.end() })\n"
	for body, want := range map[string]string{
		"const r = req.query.a ? u : { x: req.query.b }; res.send('<b>' + r.t)":       "unknown",
		"const r = req.query.a ? { x: req.query.b } : u; res.send('<b>' + r.t)":       "unknown",
		"const r = req.query.a ? m : { x: req.query.b }; res.send('<b>' + r.t)":       "raw",
		"const l = await U.find({}); const r = l[req.query.i]; res.send('<b>' + r.t)": "sanitized",
		"const l = await M.find({}); const r = l[req.query.i]; res.send('<b>' + r.t)": "raw",
		"const r = [u][req.query.i]; res.send('<b>' + r.t)":                           "sanitized",
		"const r = req.query.a ? u : { x: 's' }; res.send('<b>' + r.t)":               "sanitized",
		"const r = req.query.a ? u : req.query; res.send('<b>' + r.t)":                "raw",
		"const r = req.query.a ? u : { t: esc(req.query.b) }; res.send('<b>' + r.t)":  "sanitized",
		"if (req.query.a) { u.t = esc(req.query.t) } res.send('<b>' + u.t)":           "sanitized",
		"if (req.query.a) { m.t = esc(req.query.t) } res.send('<b>' + m.t)":           "raw",
		"res.send('<b>' + m.t)":                                                        "raw",
		"res.send('<b>' + u.t)":                                                        "sanitized",
		"const v = { ...m, a: 1, b: u }; res.send('<b>' + v.t)":                        "raw",
		"const v = { ...u, a: 1, b: m }; res.send('<b>' + v.t)":                        "sanitized",
		"const v = { a: m, ...u }; res.send('<b>' + v.t)":                              "sanitized",
		"const v = { a: m, ...{ t: esc(req.query.t) } }; res.send('<b>' + v.t)":        "sanitized",
		"m[req.query.k] = esc(req.query.v); res.send('<b>' + m.t)":                     "raw",
		"u[req.query.k] = esc(req.query.v); res.send('<b>' + u.t)":                     "sanitized",
		"u[req.query.k] = req.query.v; res.send('<b>' + u.t)":                          "raw",
		"const n = await U.create({ t: esc(req.query.t) }); res.send('<b>' + n.other)": "unknown",
		"const n = await U.create({ t: esc(req.query.t) }); res.send('<b>' + n.t)":     "sanitized",
	} {
		uses := xssUses(analyzeFiles(t, map[string]string{"package.json": `{"dependencies":{"express":"4.19.0","escape-html":"1.0.3","mongoose":"8.0.0"}}`,
			"server.js": head + "app.get('/r', async (req, res) => { const m = await M.findOne({}); const u = await U.findOne({}); " + body + " })\n"}))
		got := ""
		if len(uses) > 0 {
			got = uses[0].XSS.Protection
		}
		if len(uses) > 1 || got != want {
			t.Errorf("%s: want %q; got %q, %d outputs", body, want, got, len(uses))
		}
	}
}
