package langjs

import (
	"slices"
	"testing"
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

		{"model of another library", "const cars = require('car-shop')\nmodule.exports = cars.model('Book', {})", "const Book = require('./book.js')", find, ""},
		{"function that is called model", "const model = (name) => ({ find: () => [] })\nmodule.exports = model('Book')", "const Book = require('./book.js')", find, ""},
		{"class of another Model", "class Model {}\nclass Book extends Model {}\nmodule.exports = Book", "const Book = require('./book.js')", save, ""},
		{"assigned again", mongo + "let B = mongoose.model('Book', shape)\nB = { find: () => [] }\nmodule.exports = B", "const Book = require('./book.js')", find, ""},
		{"exported twice", class + "module.exports = Book\nmodule.exports = { create: () => 1 }", "const Book = require('./book.js')", save, ""},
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
