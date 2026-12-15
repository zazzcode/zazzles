package langjs

import (
	"strings"
	"testing"
)

// TestDocumentOperandFactsLiterallyTrue: each case is a reviewer's input on
// which an earlier observation stated something the cited lines do not show.
// absent lists text that would be false here; want lists sentences that stay
// true and expose the weakness, so the fix withholds no more than it must.
func TestDocumentOperandFactsLiterallyTrue(t *testing.T) {
	lib := "export function fmt(v) { return v; }\nexport function badRequest() { throw new Error('x'); }\n"
	cases := []struct {
		name, handler string
		want, absent  []string
		extra         map[string]string
	}{
		// 1. A property of another object is not a test of the value.
		{"member property of another object", `export default async function handler(req, res) {
  const { name } = req.body;
  if (req.user.name !== "admin") return res.status(403).end();
  return res.json(await items.find({ name }).toArray());
}`, []string{"Handler lines "}, []string{"Other checks"}, nil},
		{"typeof of another request field", `export default async function handler(req, res) {
  const { name } = req.body;
  if (typeof req.query.name !== "string") return res.status(400).end();
  return res.json(await items.find({ name }).toArray());
}`, nil, []string{"Other checks", "no `typeof` expression"}, nil},
		// 2a. A check inside a callback does not stop the request.
		{"check inside a callback", `export default async function handler(req, res) {
  const { name } = req.body;
  const root = ["root"].find((x) => { if (x === name) return true; });
  return res.json(await items.findOne({ name, root }));
}`, []string{"Handler lines "}, []string{"Other checks"}, nil},
		// 2b. Names bound in the function that holds the call are not the handler's.
		{"name bound only in the helper", `export default async function handler(req, res) {
  const name = "admin";
  if (name.length > 100) return res.status(400).end();
  return res.json(await lookup(req.body.id));
}
async function lookup(id) {
  const name = id;
  return items.findOne({ name });
}`, nil, []string{"name.length"}, nil},
		// 2c. A callback parameter of the same name is another variable.
		{"callback parameter of the same name", `import { fmt } from '../../lib/x.js';
export default async function handler(req, res) {
  const { name } = req.body;
  const labels = ["a"].map((name) => fmt(name));
  return res.json(await items.findOne({ name, labels }));
}`, []string{"Handler lines "}, []string{"fmt(name)"}, map[string]string{"lib/x.js": lib}},
		{"block-scoped name of the same name", `export default async function handler(req, res) {
  const { name } = req.body;
  if (req.query.x) { const name = "a"; if (name === "b") return res.status(400).end(); }
  return res.json(await items.findOne({ name }));
}`, []string{"Handler lines "}, []string{"Other checks"}, nil},
		// 3. The call site is the resolved helper call, not the first call of a method of that name.
		{"helper call anchored on the resolved call", `export default async function handler(req, res) {
  const { id } = req.body;
  cache.get("k");
  if (typeof id !== "string") return res.status(400).end();
  return res.json(await repo.get(id));
}
const cache = { get(k) { return k; } };
const repo = { async get(id) { return items.findOne({ _id: id }); } };`, nil, []string{"no `typeof` expression"}, nil},
		{"helper defined in the handler", `export default async function handler(req, res) {
  const { id } = req.body;
  async function get(v) { return items.findOne({ _id: v }); }
  if (typeof id !== "string") return res.status(400).end();
  return res.json(await get(id));
}`, nil, []string{"no `typeof` expression"}, nil},
		// 4. A nested exit in the branch can stop the request.
		{"nested return in the branch", `export default async function handler(req, res) {
  const { name } = req.body;
  if (typeof name !== "string") { res.status(400).json({}); if (res.headersSent) return; }
  return res.json(await items.findOne({ name }));
}`, nil, []string{"its branch contains no `return`", "no `typeof` expression"}, nil},
		{"branch that reads beyond response calls", `export default async function handler(req, res) {
  const { name } = req.body;
  if (typeof name !== "string") { res.status(400); console.log("bad"); }
  return res.json(await items.findOne({ name }));
}`, []string{"The `if` statement at line 5 tests `typeof name !== \"string\"`; its branch contains no `return`, `throw`, `break` or `continue` statement."}, nil, nil},
		{"answer method on another object", `export default async function handler(req, res) {
  const { name } = req.body;
  if (typeof name !== "string") stream.end();
  return res.json(await items.findOne({ name }));
}`, []string{"The `if` statement at line 5 tests `typeof name !== \"string\"`; its branch contains no `return`, `throw`, `break` or `continue` statement."}, nil, nil},
		// 5. A catch that calls a function or exits at depth can stop the request.
		{"catch that calls a function", `import { badRequest } from '../../lib/x.js';
export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch (e) { badRequest(); }
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"still holds"}, map[string]string{"lib/x.js": lib}},
		{"catch with a nested return", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch (e) { if (e) return res.status(400).end(); }
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"still holds"}, nil},
		{"finally that reassigns", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch (e) {} finally { key = key || null; }
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"still holds"}, nil},
		{"try that changes the value twice", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = key.trim(); key = new ObjectId(key); } catch (e) {}
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"still holds"}, nil},
		{"earlier value kept only by a catch that calls a function", `import { badRequest } from '../../lib/x.js';
export default async function handler(req, res) {
  let { name } = req.body;
  try { name = normalize(name); } catch (e) { badRequest(e); }
  return res.json(await items.findOne({ name }));
}`, nil, []string{"is read from the request body"}, map[string]string{"lib/x.js": lib}},
		{"catch that only answers", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch (e) { res.status(400); }
  return res.json(await items.findOne({ _id: key }));
}`, []string{"The catch block at line 5 contains no `return` or `throw` statement and no assignment to `key`."}, nil, nil},
		{"empty catch", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch {}
  return res.json(await items.findOne({ _id: key }));
}`, []string{"The catch block at line 5 contains no `return` or `throw` statement and no assignment to `key`."}, nil, nil},
		// 6. A typeof test through another name of the body or a bracketed field.
		{"typeof through a body alias", `export default async function handler(req, res) {
  const body = req.body;
  if (typeof body.name !== "string") return res.status(400).end();
  return res.json(await items.findOne({ name: req.body.name }));
}`, nil, []string{"no `typeof` expression"}, nil},
		{"typeof of a bracketed field", `export default async function handler(req, res) {
  const { name } = req.body;
  if (typeof req.body["name"] !== "string") return res.status(400).end();
  return res.json(await items.findOne({ name }));
}`, nil, []string{"no `typeof` expression"}, nil},
		{"typeof through a renamed copy", `export default async function handler(req, res) {
  const { name } = req.body;
  const n = name;
  if (typeof n !== "string") return res.status(400).end();
  return res.json(await items.findOne({ name }));
}`, nil, []string{"no `typeof` expression"}, nil},
		{"typeof in a local helper", `export default async function handler(req, res) {
  const { name } = req.body;
  const ok = (v) => typeof v === "string";
  if (!ok(name)) return res.status(400).end();
  return res.json(await items.findOne({ name }));
}`, nil, []string{"no `typeof` expression"}, nil},
		// 7. A shadowed String is not the native conversion.
		{"shadowed String", `function String(v) { return v; }
export default async function handler(req, res) {
  const code = req.body?.code;
  if (String(code).trim().length < 6) return res.status(400).json({});
  return res.json(await items.findOne({ code }));
}`, nil, []string{"a converted copy"}, nil},
		// The non-stopping sentence stays where it is true.
		{"check that only answers", `export default async function handler(req, res) {
  const { name } = req.body;
  if (typeof name !== "string") res.status(400).json({});
  return res.json(await items.findOne({ name }));
}`, []string{"The `if` statement at line 5 tests `typeof name !== \"string\"`; its branch contains no `return`, `throw`, `break` or `continue` statement.",
			"contain no `typeof` expression outside the condition of the `if` statement at line 5."}, []string{"res`"}, nil},
		// 8. `res` is a name, not proof of the response: a catch parameter or a
		// closure can make the words false.
		{"catch parameter named res", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch (res) { res.status(400); }
  return res.json(await items.findOne({ _id: key }));
}`, []string{"The catch block at line 5 contains no `return` or `throw` statement and no assignment to `key`."}, []string{"response"}, nil},
		{"closure that writes the value, called in the try", `export default async function handler(req, res) {
  let key = req.body?.id;
  const reset = () => { key = null; };
  try { reset(); key = new ObjectId(key); } catch {}
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"still holds"}, nil},
		{"hoisted function that writes the value", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { reset(); key = new ObjectId(key); } catch {}
  return res.json(await items.findOne({ _id: key }));
  function reset() { key = null; }
}`, nil, []string{"still holds"}, nil},
		{"for-of that writes the value in the try", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { for (key of [null]) {} key = new ObjectId(key); } catch {}
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"still holds"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			joined := strings.Join(operandFactTexts(operandRecord(t, c.handler, c.extra)), "\n")
			for _, w := range c.want {
				if !strings.Contains(joined, w) {
					t.Errorf("want %q, got:\n%s", w, joined)
				}
			}
			for _, a := range c.absent {
				if strings.Contains(joined, a) {
					t.Errorf("false observation %q:\n%s", a, joined)
				}
			}
		})
	}
}

// TestDocumentOperandAbsenceWithheld: forms of a typeof test of the value that
// the absence sentence must not deny (renames, switch, ternary, short-circuit,
// optional chaining, labels, async callbacks, blocks). The sentence is
// withheld; the request keeps the source for the model.
func TestDocumentOperandAbsenceWithheld(t *testing.T) {
	for _, mid := range []string{
		"  const { name: n } = req.body;\n  if (typeof n !== 'string') return res.status(400).end();",
		"  switch (typeof name) { case 'string': break; default: return res.status(400).end(); }",
		"  const v = typeof name === 'string' ? name : '';",
		"  typeof name !== 'string' && res.status(400).end();",
		"  if (typeof req.body?.name !== 'string') return res.status(400).end();",
		"  outer: for (const k of [1]) { if (typeof name !== 'string') break outer; }",
		"  await Promise.all([1].map(async () => { if (typeof name !== 'string') throw new Error('x'); }));",
		"  { if (typeof name !== 'string') return; }",
		"  if (typeof req.body[field] !== 'string') return res.status(400).end();",
	} {
		t.Run(mid, func(t *testing.T) {
			handler := "export default async function handler(req, res) {\n  const field = 'name';\n  const { name } = req.body;\n" + mid + "\n  return res.json(await items.findOne({ name }));\n}"
			joined := strings.Join(operandFactTexts(operandRecord(t, handler, nil)), "\n")
			if strings.Contains(joined, "no `typeof` expression") {
				t.Errorf("the absence sentence denies a typeof test of the value:\n%s", joined)
			}
		})
	}
}

// TestDocumentOperandRouteMiddlewareForms: with middleware passed in an array
// or a fastify options object, the handler-lines sentence is still made and
// says nothing about middleware.
func TestDocumentOperandRouteMiddlewareForms(t *testing.T) {
	for _, c := range []struct{ name, pkg, server string }{
		{"express array", `{"dependencies":{"express":"4.18.0","mongodb":"6.0.0"}}`, `const express = require("express");
const { MongoClient } = require("mongodb");
const items = new MongoClient("mongodb://x").db("d").collection("items");
const app = express();
app.use(express.json());
const onlyStrings = (req, res, next) => (typeof req.body.name === "string" ? next() : res.status(400).end());
async function handler(req, res) {
  const { name } = req.body;
  return res.json(await items.findOne({ name }));
}
app.post("/x", [onlyStrings], handler);
app.listen(3000);
`},
		{"fastify options", `{"dependencies":{"fastify":"4.0.0","mongodb":"6.0.0"}}`, `const fastify = require("fastify")();
const { MongoClient } = require("mongodb");
const items = new MongoClient("mongodb://x").db("d").collection("items");
const onlyStrings = async (request, reply) => { if (typeof request.body.name !== "string") return reply.code(400).send(); };
async function handler(request, reply) {
  const { name } = request.body;
  return items.findOne({ name });
}
fastify.post("/x", { preHandler: [onlyStrings] }, handler);
fastify.listen({ port: 3000 });
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeSource(t, root, "package.json", c.pkg)
			writeSource(t, root, "server.js", c.server)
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
				if !strings.Contains(joined, "Handler lines ") || strings.Contains(joined, "iddleware") {
					t.Errorf("want the handler-lines sentence and no middleware claim:\n%s", joined)
				}
			}
			if !found {
				t.Fatal("no MongoDB driver operation recorded")
			}
		})
	}
}

// TestDocumentOperandReviewR2: inputs of the second review of round 7. Each
// absent text would be false (or lean safe) on its input.
func TestDocumentOperandReviewR2(t *testing.T) {
	lib := "export const validator = { isEmail: (v) => true };\n"
	cases := []struct {
		name, handler string
		want, absent  []string
		extra         map[string]string
	}{
		// 1. The "other checks" clause is gone.
		{"throw caught in the branch", `export default async function handler(req, res) {
  const { name } = req.body;
  if (name.length > 100) { try { throw new Error("long"); } catch (e) {} }
  return res.json(await items.findOne({ name }));
}`, []string{"Handler lines "}, []string{"Other checks"}, nil},
		{"throw inside an outer try", `export default async function handler(req, res) {
  const { name } = req.body;
  try { if (name.length > 100) throw new Error("long"); } catch (e) {}
  return res.json(await items.findOne({ name }));
}`, nil, []string{"Other checks"}, nil},
		{"check on the query's own result", `export default async function handler(req, res) {
  const { name } = req.body;
  if (!(await items.findOne({ name }))) return res.status(404).end();
  return res.json({ ok: true });
}`, nil, []string{"Other checks"}, nil},
		{"check after the call in the same statement", `export default async function handler(req, res) {
  const { name } = req.body;
  if ((await items.findOne({ name })) === null || name.length > 3) return res.status(404).end();
  return res.json({});
}`, nil, []string{"Other checks"}, nil},
		// 2. Any typeof withholds the absence sentence.
		{"array destructuring copy", `export default async function handler(req, res) {
  const { name } = req.body;
  const [n] = [name];
  if (typeof n !== "string") return res.status(400).end();
  return res.json(await items.findOne({ name }));
}`, nil, []string{"no `typeof` expression"}, nil},
		{"array destructuring assignment", `export default async function handler(req, res) {
  const { name } = req.body;
  let n;
  [n] = [name];
  if (typeof n !== "string") return res.status(400).end();
  return res.json(await items.findOne({ name }));
}`, nil, []string{"no `typeof` expression"}, nil},
		{"property holder", `export default async function handler(req, res) {
  const { name } = req.body;
  const holder = {};
  holder.v = name;
  if (typeof holder.v !== "string") return res.status(400).end();
  return res.json(await items.findOne({ name }));
}`, nil, []string{"no `typeof` expression"}, nil},
		{"loop variable", `export default async function handler(req, res) {
  const { name } = req.body;
  for (const v of [name]) { if (typeof v !== "string") return res.status(400).end(); }
  return res.json(await items.findOne({ name }));
}`, nil, []string{"no `typeof` expression"}, nil},
		{"generator", `export default async function handler(req, res) {
  const { name } = req.body;
  function* g() { yield name; }
  for (const v of g()) { if (typeof v !== "string") return res.status(400).end(); }
  return res.json(await items.findOne({ name }));
}`, nil, []string{"no `typeof` expression"}, nil},
		{"another request path is not trusted", `export default async function handler(req, res) {
  const { name } = req.body;
  if (typeof req.query.page !== "string") return res.status(400).end();
  return res.json(await items.findOne({ name }));
}`, nil, []string{"no `typeof` expression"}, nil},
		// 3. The test itself can throw: the sentence speaks of the branch.
		{"test that can throw", `import { validator } from '../../lib/v.js';
export default async function handler(req, res) {
  const { email } = req.body;
  if (!validator.isEmail(email)) res.status(400).json({});
  return res.json(await items.findOne({ email }));
}`, []string{"The `if` statement at line 6 tests `!validator.isEmail(email)`; its branch contains no `return`, `throw`, `break` or `continue` statement."}, nil, map[string]string{"lib/v.js": lib}},
		// 4. Catch: loops in the try, a finally that can stop.
		{"assignment in a loop in the try", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { for (const _ of [1, 2]) key = new ObjectId(key); } catch {}
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"still holds"}, nil},
		{"finally that can stop", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch {} finally { if (typeof key !== "object") return res.status(400).end(); }
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"still holds"}, nil},
		{"catch wording", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch {}
  return res.json(await items.findOne({ _id: key }));
}`, []string{"The catch block at line 5 contains no `return` or `throw` statement and no assignment to `key`."}, nil, nil},
		// 5. Converted copy: the name is assigned in a read statement.
		{"name assigned after the copy check", `export default async function handler(req, res) {
  let { name } = req.body;
  if (String(name).length > 10) return res.status(400).end();
  if (req.query.s) { name = String(name); }
  return res.json(await items.findOne({ name }));
}`, nil, []string{"a converted copy"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			joined := strings.Join(operandFactTexts(operandRecord(t, c.handler, c.extra)), "\n")
			for _, w := range c.want {
				if !strings.Contains(joined, w) {
					t.Errorf("want %q, got:\n%s", w, joined)
				}
			}
			for _, a := range c.absent {
				if strings.Contains(joined, a) {
					t.Errorf("false observation %q:\n%s", a, joined)
				}
			}
		})
	}
}

// TestDocumentOperandPlainFormsExposed: the plain injectable forms keep the
// weakness-exposing sentence in each framework.
func TestDocumentOperandPlainFormsExposed(t *testing.T) {
	for ci, check := range []string{"", "  if (!name) return res.status(400).end();\n"} {
		for _, c := range []struct{ name, pkg, file, src string }{
			{"express", `{"dependencies":{"express":"4.18.0","mongodb":"6.0.0"}}`, "server.js", `const express = require("express");
const { MongoClient } = require("mongodb");
const items = new MongoClient("mongodb://x").db("d").collection("items");
const app = express();
app.use(express.json());
app.post("/x", async (req, res) => {
  const { name } = req.body;
` + check + `  return res.json(await items.findOne({ name }));
});
app.listen(3000);
`},
			{"fastify", `{"dependencies":{"fastify":"4.0.0","mongodb":"6.0.0"}}`, "server.js", `const fastify = require("fastify")();
const { MongoClient } = require("mongodb");
const items = new MongoClient("mongodb://x").db("d").collection("items");
fastify.post("/x", async (request, res) => {
  const { name } = request.body;
` + check + `  return items.findOne({ name });
});
fastify.listen({ port: 3000 });
`},
			{"next pages", "", "pages/api/r.js", `import { items } from '../../lib/client.js';
export default async function handler(req, res) {
  const { name } = req.body;
` + check + `  return res.json(await items.findOne({ name }));
}
`},
			{"next app router", "", "app/api/r/route.js", `import { items } from '../../../lib/client.js';
export async function POST(req, res) {
  const { name } = await req.json();
` + strings.ReplaceAll(check, "res.status(400).end()", "Response.json({}, { status: 400 })") + `  return Response.json(await items.findOne({ name }));
}
`},
		} {
			t.Run(c.name+"/"+[]string{"no check", "emptiness check"}[ci], func(t *testing.T) {
				files := map[string]string{c.file: c.src, "lib/client.js": operandClient}
				if c.pkg != "" {
					files = map[string]string{c.file: c.src, "package.json": c.pkg}
				}
				r, err := Analyze(nextRepo(t, files), "")
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, u := range r.Uses {
					if u.Kind != "nosql_query_candidate" || u.APIModel == nil || u.APIModel.ID != "mongodb-document-query-v1" {
						continue
					}
					found = true
					if joined := strings.Join(operandFactTexts(u), "\n"); !strings.Contains(joined, "Handler lines ") {
						t.Errorf("no weakness-exposing sentence:\n%s", joined)
					}
				}
				if !found {
					t.Fatal("no MongoDB driver operation recorded")
				}
			})
		}
	}
}

// TestDocumentOperandSiblingField: a typeof of a different plain property of
// the same const object pattern does not withhold the sentence about what the
// lines read contain; it names the sibling. Every guard condition has a twin
// where the sentence is withheld.
func TestDocumentOperandSiblingField(t *testing.T) {
	const tail = "\n  return res.json(await items.findOne({ b }));\n}"
	head := "export default async function handler(req, res) {\n"
	cases := []struct {
		name, body string
		stated     bool
	}{
		{"sibling of the same pattern", "  const { a, b } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();", true},
		{"sibling with an empty-object default source", "  const { a, b } = req.body || {};\n  if (typeof a !== 'string') return res.status(400).end();", true},
		{"query merged into by a call", "  Object.assign(req.query, req.body);\n  const { b } = req.body;\n  if (typeof req.query.b !== 'string') return res.status(400).end();", false},
		{"query field written", "  const { b } = req.body;\n  req.query.b = b;\n  if (typeof req.query.b !== 'string') return res.status(400).end();", false},
		{"typeof of the value itself", "  const { a, b } = req.body;\n  if (typeof b !== 'string') return res.status(400).end();", false},
		{"let pattern", "  let { a, b } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();", false},
		{"rest element", "  const { a, b, ...rest } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();", false},
		{"computed key", "  const k = 'a';\n  const { [k]: a, b } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();", false},
		{"nested pattern", "  const { a: { x }, b } = req.body;\n  if (typeof x !== 'string') return res.status(400).end();", false},
		{"default on the tested binding", "  const { a = '', b } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();", false},
		{"default on the value", "  const { a, b = '' } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();", false},
		{"shadowed sibling", "  const { a, b } = req.body;\n  if (req.query.x) { const a = req.query.x; if (typeof a !== 'string') return res.status(400).end(); }", false},
		{"source written before", "  req.body.a = req.body.b;\n  const { a, b } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();", false},
		{"source passed to a call before", "  normalize(req.body);\n  const { a, b } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();", false},
		{"source aliased before", "  const body = req.body;\n  body.a = body.b;\n  const { a, b } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();", false},
		{"same property bound twice", "  const { b: a, b } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();", false},
		{"pattern of a call result", "  const { a, b } = pick(req.body);\n  if (typeof a !== 'string') return res.status(400).end();", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			joined := strings.Join(operandFactTexts(operandRecord(t, head+c.body+tail, nil)), "\n")
			if strings.Contains(joined, "contain no `typeof` expression") {
				t.Errorf("the lines apply typeof to a sibling, yet the sentence denies any typeof test:\n%s", joined)
			}
			if got := strings.Contains(joined, "apply `typeof` only to `a`, another property of the object pattern at line "); got != c.stated {
				t.Errorf("sibling sentence stated = %v, want %v:\n%s", got, c.stated, joined)
			}
		})
	}
}

// TestDocumentOperandWebRequestNoResponse: in a Web Request route handler the
// second parameter is a context, not a response.
func TestDocumentOperandWebRequestNoResponse(t *testing.T) {
	src := `import { items } from '../../../lib/client.js';
export async function POST(request, ctx) {
  const { name } = await request.json();
  if (typeof name !== "string") ctx.json({ e: 1 });
  return Response.json(await items.findOne({ name }));
}
`
	r, err := Analyze(nextRepo(t, map[string]string{"lib/client.js": operandClient, "app/api/r/route.js": src}), "")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, u := range r.Uses {
		if u.APIModel == nil || u.APIModel.ID != "mongodb-document-query-v1" {
			continue
		}
		found = true
		joined := strings.Join(operandFactTexts(u), "\n")
		if strings.Contains(joined, "response") || !strings.Contains(joined, "contain no `typeof` expression outside the condition of the `if` statement at line 4.") {
			t.Errorf("want the line-named exception and no word about a response:\n%s", joined)
		}
	}
	if !found {
		t.Fatal("no MongoDB driver operation recorded")
	}
}

// TestDocumentOperandSiblingMethodCheck: a request-method check before the
// pattern does not fail the sibling guard; any other use of the root does.
func TestDocumentOperandSiblingMethodCheck(t *testing.T) {
	cases := []struct {
		name, req, before string
		stated            bool
	}{
		{"method check", "req", "  if (req.method !== 'POST') return res.status(405).end();", true},
		{"method check on request", "request", "  if (request.method !== 'POST') return res.status(405).end();", true},
		{"method written", "req", "  req.method = 'POST';", false},
		{"method called", "req", "  req.method.call(null);", false},
		{"method with another use", "req", "  if (req.method !== 'POST' || !req.body) return res.status(405).end();", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := "export default async function handler(" + c.req + ", res) {\n" + c.before + "\n  const { a, b } = " + c.req + ".body;\n  if (typeof a !== 'string') return res.status(400).end();\n  return res.json(await items.findOne({ b }));\n}"
			joined := strings.Join(operandFactTexts(operandRecord(t, handler, nil)), "\n")
			if got := strings.Contains(joined, "apply `typeof` only to `a`, another property of the object pattern at line "); got != c.stated {
				t.Errorf("sibling sentence stated = %v, want %v:\n%s", got, c.stated, joined)
			}
		})
	}
}

// TestDocumentOperandSiblingAlias: the reviewer's input. The handler makes the
// sibling equal to the value through res.req.body, an alias of the request
// that names neither req nor the pattern's source, then tests the sibling. A
// sentence that denies any typeof test of the value is false here; the
// sentence says which names the lines apply typeof to, which stays true
// however the two were assigned.
func TestDocumentOperandSiblingAlias(t *testing.T) {
	handler := `export default async function handler(req, res) {
  res.req.body.a = res.req.body.b;
  const { a, b } = req.body;
  if (typeof a !== 'string') return res.status(400).end();
  return res.json(await items.findOne({ b }));
}`
	joined := strings.Join(operandFactTexts(operandRecord(t, handler, nil)), "\n")
	if strings.Contains(joined, "no `typeof` expression") {
		t.Errorf("the sentence denies a typeof test of `b`:\n%s", joined)
	}
	want := "Handler lines 4 to 7 apply `typeof` only to `a`, another property of the object pattern at line 5 that binds `b`."
	if !strings.Contains(joined, want) {
		t.Errorf("want %q, got:\n%s", want, joined)
	}
}

// TestDocumentOperandSiblingWordingForms: several siblings are listed, a
// later name of the value is named apart from the pattern binding, and a
// typeof in an answer-only if is still named by line.
func TestDocumentOperandSiblingWordingForms(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"two siblings", "  const { a, c, b } = req.body;\n  if (typeof a !== 'string' || typeof c !== 'string') return res.status(400).end();\n  return res.json(await items.findOne({ b }));",
			"apply `typeof` only to `a` and `c`, other properties of the object pattern at line 4 that binds `b`."},
		{"later name of the value", "  const { a, b } = req.body;\n  const v = b;\n  if (typeof a !== 'string') return res.status(400).end();\n  return res.json(await items.findOne({ v }));",
			"Line 4 contains `const { a, b } = req.body;`. Handler lines 4 to 7 apply `typeof` only to `a`, another property of the object pattern at line 4 that binds `b`."},
		{"answer-only if", "  const { a, b } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();\n  if (typeof b !== 'string') res.status(400);\n  return res.json(await items.findOne({ b }));",
			"apply `typeof` only to `a`, another property of the object pattern at line 4 that binds `b`, outside the condition of the `if` statement at line 6."},
		{"renamed sibling", "  const { x: a, b } = req.body;\n  if (typeof a !== 'string') return res.status(400).end();\n  return res.json(await items.findOne({ b }));",
			"apply `typeof` only to `a`, bound by another property (`x`) of the object pattern at line 4 that binds `b`."},
		{"renamed and shorthand siblings", "  const { x: a, c, b } = req.body;\n  if (typeof a !== 'string' || typeof c !== 'string') return res.status(400).end();\n  return res.json(await items.findOne({ b }));",
			"apply `typeof` only to `a` (bound by `x`) and `c`, other properties of the object pattern at line 4 that binds `b`."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			handler := "export default async function handler(req, res) {\n" + c.body + "\n}"
			joined := strings.Join(operandFactTexts(operandRecord(t, handler, nil)), "\n")
			if !strings.Contains(joined, c.want) {
				t.Errorf("want %q, got:\n%s", c.want, joined)
			}
		})
	}
}

// TestDocumentOperandTextOnly: the review of 4c3ed07e found three sentences
// that stated a consequence the lines cannot show (a for-of with var in the
// try, a response call whose argument throws, a reviver whose RegExp is
// rebound). Each observation now says only what the cited lines contain, which
// stays true on these inputs; no sentence uses a consequence word.
func TestDocumentOperandTextOnly(t *testing.T) {
	cases := []struct{ name, handler, want string }{
		{"for-of with var in the try", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { for (var key of ['fixed']) {} key = new ObjectId(key); } catch {}
  return res.json(await items.findOne({ _id: key }));
}`, "The catch block at line 5 contains no `return` or `throw` statement and no assignment to `key`."},
		{"response call whose argument throws, if form", `function fail() { throw new Error('x'); }
export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') res.status(400).json(fail());
  return res.json(await items.findOne({ name }));
}`, "The `if` statement at line 6 tests `typeof name !== 'string'`; its branch contains no `return`, `throw`, `break` or `continue` statement."},
		{"response call whose argument throws, catch form", `function fail() { throw new Error('x'); }
export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch { res.status(400).json(fail()); }
  return res.json(await items.findOne({ _id: key }));
}`, "The catch block at line 6 contains no `return` or `throw` statement and no assignment to `key`."},
		{"reviver with a hoisted var RegExp", `const revive = (key, value) => { if (typeof value === 'string') return new RegExp(value); var RegExp = String; return value; };
export default async function handler(req, res) {
  const { login = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login }));
}`, "`JSON.parse` at line 5 is passed `revive`; the function `revive` at line 3 contains the expression `new RegExp(...)`."},
		{"reviver with a module-level RegExp assignment", `RegExp = String;
const revive = (key, value) => (typeof value === 'string' ? new RegExp(value) : value);
export default async function handler(req, res) {
  const { login = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login }));
}`, "the function `revive` at line 4 contains the expression `new RegExp(...)`."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			joined := strings.Join(operandFactTexts(operandRecord(t, c.handler, nil)), "\n")
			if !strings.Contains(joined, c.want) {
				t.Errorf("want %q, got:\n%s", c.want, joined)
			}
		})
	}
}
