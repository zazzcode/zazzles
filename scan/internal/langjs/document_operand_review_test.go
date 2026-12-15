package langjs

import (
	"strings"
	"testing"
)

// deletedFamilyMarkers are phrases of the safe-leaning fact families removed
// under the owner's recall-first direction (2026-12-14). No request may carry
// one: no fact may lean toward data_only or Protected.
var deletedFamilyMarkers = []string{
	"numeric literal",                  // Number, parseInt or parseFloat placed in text
	"JSON text is one",                 // JSON.stringify placed in text
	"zod schema",                       // closed schema output
	"whole operand of",                 // $in, $nin and comparison operands
	"always one of",                    // constant-table lookup
	"string literals the code lists",   // literal computed key
	"at any depth",                     // recursive key filter
	"returns undefined for keys",       // reviver that removes keys
	"is limited by",                    // typeof or conversion sibling comparison
	"cannot hold a regular expression", // request data and patterns
}

// TestDocumentOperandFactsDeletedFamilies: each safe form that a removed family
// used to describe now gets no such sentence.
func TestDocumentOperandFactsDeletedFamilies(t *testing.T) {
	zod := "import { z } from 'zod';\n"
	cases := []struct{ name, handler string }{
		{"number in $where text", `export default async function handler(req, res) {
  const limit = Number(req.query.limit);
  return res.json(await items.find({ $where: ` + "`this.price <= ${limit}`" + ` }).toArray());
}`},
		{"JSON in $where text", `export default async function handler(req, res) {
  const { category } = req.query;
  return res.json(await items.find({ $where: ` + "`this.category === ${JSON.stringify(category)}`" + ` }).toArray());
}`},
		{"zod output as a filter", zod + `const Entry = z.object({ login: z.string() });
export default async function handler(req, res) {
  const parsed = Entry.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({});
  return res.json(await items.findOne(parsed.data));
}`},
		{"zod output as $set data", zod + `const Settings = z.object({ name: z.string(), mail: z.string().optional() });
export default async function handler(req, res) {
  const parsed = Settings.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({});
  return res.json(await items.updateOne({ owner: 'me' }, { $set: parsed.data }));
}`},
		{"array operand of $nin", `export default async function handler(req, res) {
  const without = ['board'].concat(req.body?.without ?? []);
  return res.json(await items.find({ team: { $nin: without } }).toArray());
}`},
		{"scalar comparison operands", `export default async function handler(req, res) {
  const { login, passcode } = req.body ?? {};
  return res.json(await items.findOne({ login: { $eq: login }, passcode: { $not: { $ne: passcode } } }));
}`},
		{"own-key lookup with a fallback", `const NAMES = { place: 'bin', title: 'name' };
export default async function handler(req, res) {
  const { by = 'place' } = req.query;
  const field = Object.hasOwn(NAMES, by) ? NAMES[by] : NAMES.place;
  return res.json(await items.distinct(field, { listed: true }));
}`},
		{"computed key of listed literals", `export default async function handler(req, res) {
  const { mode = 'and', bin = 'A' } = req.query;
  return res.json(await items.find({ [mode === 'or' ? '$or' : '$and']: [{ bin: String(bin) }, { n: 1 }] }).toArray());
}`},
		{"recursive key filter", `function prune(v) {
  if (Array.isArray(v)) return v.map(prune);
  if (v === null || typeof v !== 'object') return v;
  return Object.fromEntries(Object.entries(v).filter(([k]) => !k.startsWith('$')).map(([k, c]) => [k, prune(c)]));
}
export default async function handler(req, res) {
  const { name } = prune(req.body) || {};
  return res.json(await items.findOne({ name }));
}`},
		{"reviver that drops $ keys", `const revive = (key, value) => (key.startsWith('$') ? undefined : value);
export default async function handler(req, res) {
  const { login = '', code = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login, code }));
}`},
		{"typeof-checked sibling", `export default async function handler(req, res) {
  const { name, secret, invite } = req.body || {};
  if (typeof name !== 'string' || typeof secret !== 'string') return res.status(400).json({});
  return res.json(await items.findOne(invite ? { name, invite } : { name, secret }));
}`},
		{"converted sibling", `export default async function handler(req, res) {
  const { name, secret } = req.body ?? {};
  if (!name || !secret) return res.status(400).json({});
  return res.json(await items.findOne({ name: String(name), secret }));
}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			joined := strings.Join(operandFactTexts(operandRecord(t, c.handler, nil)), "\n")
			for _, marker := range deletedFamilyMarkers {
				if strings.Contains(joined, marker) {
					t.Errorf("a removed safe-leaning family is stated (%q):\n%s", marker, joined)
				}
			}
		})
	}
}

// TestDocumentOperandFactsRecallKept: under recall-first, the weakness-exposing
// observations stay on the forms that the earlier safe-leaning families cleared:
// the body value beside siblings typeof-checked by their bindings in the same
// const pattern is still described.
func TestDocumentOperandFactsRecallKept(t *testing.T) {
	handler := `export default async function handler(req, res) {
  const { name, secret, invite } = req.body || {};
  if (typeof name !== 'string' || typeof secret !== 'string') return res.status(400).json({});
  return res.json(await items.findOne(invite ? { name, invite } : { name, secret }));
}`
	joined := strings.Join(operandFactTexts(operandRecord(t, handler, nil)), "\n")
	if !strings.Contains(joined, "`invite` is read from the request body") {
		t.Errorf("the unchecked sibling is not described:\n%s", joined)
	}
	if strings.Contains(joined, "`name` is read from the request body") {
		t.Errorf("a typeof-checked value is described as unchecked:\n%s", joined)
	}
}

// TestDocumentOperandFactsNonStoppingWording: the sentence about a check that
// does not return says only that this statement does not stop the request; a
// later statement may still stop it. It says what the branch contains, then a
// rule of JavaScript.
func TestDocumentOperandFactsNonStoppingWording(t *testing.T) {
	handler := `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') res.status(400);
  if (res.headersSent) return;
  return res.json(await items.findOne({ name }));
}`
	joined := strings.Join(operandFactTexts(operandRecord(t, handler, nil)), "\n")
	if !strings.Contains(joined, "The `if` statement at line 5 tests `typeof name !== 'string'`; its branch contains no `return`, `throw`, `break` or `continue` statement. After a branch without such a statement, the statements that follow run as well, unless a call in the branch throws or ends the process.") {
		t.Errorf("the non-stopping check is not described:\n%s", joined)
	}
	if strings.Contains(joined, "still run") {
		t.Errorf("the sentence claims what later statements do:\n%s", joined)
	}
}

// TestDocumentOperandFactsRouteMiddleware: a route that passes callables before
// its handler gets the clause that route middleware is not covered.
func TestDocumentOperandFactsRouteMiddleware(t *testing.T) {
	for _, c := range []struct{ name, route string }{
		{"validation chain", `app.post("/x", body("name").isString(), handler);`},
		{"middleware function", `app.post("/x", onlyStrings, handler);`},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{
				"package.json": `{"dependencies":{"express":"4.18.0","mongodb":"6.0.0","express-validator":"7.0.0"}}`,
				"server.js": `const express = require("express");
const { body } = require("express-validator");
const { MongoClient } = require("mongodb");
const items = new MongoClient("mongodb://x").db("d").collection("items");
const app = express();
app.use(express.json());
const onlyStrings = (req, res, next) => (typeof req.body.name === "string" ? next() : res.status(400).end());
async function handler(req, res) {
  const { name } = req.body;
  return res.json(await items.findOne({ name }));
}
` + c.route + `
app.listen(3000);
`,
			}
			root := t.TempDir()
			for name, text := range files {
				writeSource(t, root, name, text)
			}
			r, err := Analyze(root, "")
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, u := range r.Uses {
				if u.Kind != "nosql_query_candidate" || u.APIModel == nil || u.APIModel.ID != "mongodb-document-query-v1" {
					continue
				}
				found = true
				joined := strings.Join(operandFactTexts(u), "\n")
				if !strings.Contains(joined, "can hold any JSON value") || !strings.Contains(joined, "Route middleware and validation that run before the handler are not covered") {
					t.Errorf("no middleware clause:\n%s", joined)
				}
			}
			if !found {
				t.Fatal("no MongoDB driver operation recorded")
			}
		})
	}
}
