package langjs

import (
	"strings"
	"testing"
)

// TestDocumentOperandObservations covers the kept observation families: each
// has a form where its sentence is stated and a form where the sentence would
// not be literally true of the cited lines, so it is absent.
func TestDocumentOperandObservations(t *testing.T) {
	check := "export function mustString(v) { if (typeof v !== 'string') throw new Error('x'); }\nexport function validate(b) { return b; }\nexport function fail() { throw new Error('x'); }\n"
	helper := "import { MongoClient } from 'mongodb';\nconst items = new MongoClient('mongodb://x').db('d').collection('items');\n" +
		"export async function byName(n) {\n  return items.findOne({ name: n });\n}\n"
	cases := []struct {
		name, handler, want, absent string
		extra                       map[string]string
	}{
		// Body value: what the read statements contain.
		{"body value after a check that does not stop", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') res.status(400);
  return res.json(await items.findOne({ name }));
}`, "contain no `typeof` test of `name` outside the condition of the if statement at line 5", "", nil},
		{"body value after an emptiness test", `export default async function handler(req, res) {
  const { name } = req.body ?? {};
  if (!name) return res.status(400).json({});
  return res.json(await items.findOne({ name }));
}`, "can hold any JSON value", "Other checks", nil},
		{"body value behind an allow-list is listed", `const OPEN = ['a', 'b'];
export default async function handler(req, res) {
  const { team } = req.body || {};
  if (!OPEN.includes(team)) return res.status(400).json({});
  return res.json(await items.findOne({ team }));
}`, "contain no `typeof` test of `team`", "Other checks", nil},
		{"standard-library calls are not listed as unread", `export default async function handler(req, res) {
  const otp = req.body?.otp;
  if (!/^\d{6}$/.test(otp) || !Object.keys(req.body).length) return res.status(400).json({});
  return res.json(await items.findOne({ otp }));
}`, "contain no `typeof` test of `otp`", "which was not read", nil},
		{"body value passed to an unread check is listed", `import { mustString } from '../../lib/check.js';
export default async function handler(req, res) {
  const { name } = req.body || {};
  mustString(name);
  return res.json(await items.findOne({ name }));
}`, "It or its source is passed there to `mustString(name)` (line 6), which was not read.", "", map[string]string{"lib/check.js": check}},
		{"body value reaching a helper names the helper", `import { byName } from '../../lib/by.js';
export default async function handler(req, res) {
  const { name } = req.body || {};
  return res.json(await byName(name));
}`, "The function that holds the call, `byName`", "", map[string]string{"lib/by.js": helper}},
		{"body value after a stopping typeof check", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') return res.status(400).json({});
  return res.json(await items.findOne({ name }));
}`, "", "can hold any JSON value", nil},
		{"body value after an assert of its type", `import assert from 'node:assert';
export default async function handler(req, res) {
  const { name } = req.body || {};
  assert(typeof name === 'string');
  return res.json(await items.findOne({ name }));
}`, "", "can hold any JSON value", nil},
		{"body value with a type guard around the call", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name === 'string') { return res.json(await items.findOne({ name })); }
  return res.status(400).json({});
}`, "", "can hold any JSON value", nil},
		// A converted copy does not change the value the call receives: the
		// sentence about the raw value stays true; the copy gets none.
		{"body value converted before the call", `export default async function handler(req, res) {
  const { name } = req.body || {};
  const text = String(name);
  return res.json(await items.findOne({ name, text }));
}`, "`name` is read from the request body", "`text` is read from the request body", nil},
		{"body value under $eq", `export default async function handler(req, res) {
  const { name } = req.body || {};
  return res.json(await items.findOne({ name: { $eq: name } }));
}`, "", "can hold any JSON value", nil},
		// Item 1: a stopping typeof check that names the value by its source path.
		{"typeof check through the source path", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof req.body.name !== 'string') return res.status(400).json({});
  return res.json(await items.findOne({ name }));
}`, "", "can hold any JSON value", nil},
		// Item 2: a call that takes the value's source object is listed.
		{"source object passed to an unread call", `import { validate } from '../../lib/check.js';
export default async function handler(req, res) {
  const { name } = req.body || {};
  validate(req.body);
  return res.json(await items.findOne({ name }));
}`, "It or its source is passed there to `validate(req.body)`", "", map[string]string{"lib/check.js": check}},
		// A helper the value was traced through was read; it is not listed as unread.
		{"parsed through a traced helper", `import { decode } from '../../lib/token.js';
export default async function handler(req, res) {
  const claims = req.headers['x-pass'] ? decode(req.headers['x-pass']) : null;
  if (!claims?.sub) return res.status(401).json({});
  return res.json(await items.findOne({ login: claims.sub }));
}`, "JSON.parse returns any JSON value", "which was not read", map[string]string{"lib/token.js": "export function decode(token) {\n  return JSON.parse(Buffer.from(String(token), 'base64url').toString());\n}\n"}},
		// Item 4: a typeof branch that calls a function: the sentences say what
		// the branch contains as text, then a rule of JavaScript.
		{"typeof branch that calls a function", `import { fail } from '../../lib/check.js';
export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') fail();
  return res.json(await items.findOne({ name }));
}`, "contain no `typeof` test of `name` outside the condition of the if statement at line 6.", "", map[string]string{"lib/check.js": check}},
		{"typeof branch that answers and calls a function", `import { fail } from '../../lib/check.js';
export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') { res.status(400); fail(); }
  return res.json(await items.findOne({ name }));
}`, "The `if` statement at line 6 tests `typeof name !== 'string'`; its branch contains no `return`, `throw`, `break` or `continue` statement. After a branch without such a statement, the statements that follow run as well, unless a call in the branch throws or ends the process.", "", map[string]string{"lib/check.js": check}},
		// Item 5: long lists are capped.
		{"long lists are capped", `import { a, b, c, d, e, f, g } from '../../lib/many.js';
export default async function handler(req, res) {
  const { name } = req.body || {};
  a(name); b(name); c(name); d(name); e(name); f(name); g(name);
  return res.json(await items.findOne({ name }));
}`, "; and 2 more, which was not read.", "", map[string]string{"lib/many.js": "export const a = () => 1, b = () => 1, c = () => 1, d = () => 1, e = () => 1, f = () => 1, g = () => 1;\n"}},
		// JSON.parse result: what the read statements contain.
		{"parsed header", `export default async function handler(req, res) {
  const claims = JSON.parse(req.headers['x-claims'] ?? '{}');
  return res.json(await items.findOne({ name: claims.sub }));
}`, "JSON.parse returns any JSON value", "", nil},
		{"parsed header passed to an unread check is listed", `import { mustString } from '../../lib/check.js';
export default async function handler(req, res) {
  const claims = JSON.parse(req.headers['x-claims'] ?? '{}');
  mustString(claims.sub);
  return res.json(await items.findOne({ name: claims.sub }));
}`, "It or its source is passed there to `mustString(claims.sub)`", "", map[string]string{"lib/check.js": check}},
		{"parsed value converted by a constructor", `export default async function handler(req, res) {
  const claims = JSON.parse(req.headers['x-claims'] ?? '{}');
  const id = new ObjectId(claims.sub);
  return res.json(await items.findOne({ _id: id }));
}`, "", "JSON.parse returns any JSON value", nil},
		{"parsed value converted by a method", `export default async function handler(req, res) {
  const claims = JSON.parse(req.headers['x-claims'] ?? '{}');
  return res.json(await items.findOne({ name: claims.sub.toString() }));
}`, "", "JSON.parse returns any JSON value", nil},
		{"parsed value type-checked", `export default async function handler(req, res) {
  const claims = JSON.parse(req.headers['x-claims'] ?? '{}');
  if (typeof claims.sub !== 'string') return res.status(400).json({});
  return res.json(await items.findOne({ name: claims.sub }));
}`, "", "JSON.parse returns any JSON value", nil},
		// Key filters that stop at one level.
		{"top-level key filter", `function prune(value) {
  return Object.fromEntries(Object.entries(value || {}).filter(([key]) => !key.startsWith('$')));
}
export default async function handler(req, res) {
  const { name } = prune(req.body);
  return res.json(await items.findOne({ name }));
}`, "removes keys that begin with $ only at the level of the object it is given", "", nil},
		{"self-call only on arrays", `function prune(v) {
  if (Array.isArray(v)) return v.map((x) => prune(x));
  return Object.fromEntries(Object.entries(v || {}).filter(([k]) => !k.startsWith('$')));
}
export default async function handler(req, res) {
  const { name } = prune(req.body);
  return res.json(await items.findOne({ name }));
}`, "a nested object keeps its own keys that begin with $", "", nil},
		{"filter on values is not a key filter", `function prune(v) {
  return Object.fromEntries(Object.entries(v || {}).filter(([k, x]) => typeof x !== 'string' || !x.startsWith('$')));
}
export default async function handler(req, res) {
  const { name } = prune(req.body);
  return res.json(await items.findOne({ name }));
}`, "", "begin with $", nil},
		{"filter merged with its input is not a key filter", `function prune(v) {
  return { ...v, ...Object.fromEntries(Object.entries(v || {}).filter(([k]) => !k.startsWith('$'))) };
}
export default async function handler(req, res) {
  const { name } = prune(req.body);
  return res.json(await items.findOne({ name }));
}`, "", "begin with $", nil},
		// Revivers that can build patterns.
		{"reviver that builds patterns", `const revive = (key, value) => (typeof value === 'string' && value.length > 2 ? new RegExp(value.slice(1, -1)) : value);
export default async function handler(req, res) {
  const { login = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login }));
}`, "contains the expression `new RegExp(...)`", "", nil},
		{"reviver with a shadowed RegExp", `const revive = (key, value) => { const RegExp = String; return typeof value === 'string' ? new RegExp(value) : value; };
export default async function handler(req, res) {
  const { login = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login }));
}`, "contains the expression `new RegExp(...)`", "", nil},
		{"reviver whose parameter is named RegExp", `const revive = (key, value, RegExp) => (typeof value === 'string' ? new RegExp(value) : value);
export default async function handler(req, res) {
  const { login = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login }));
}`, "contains the expression `new RegExp(...)`", "", nil},
		{"reviver without patterns", `const revive = (key, value) => (key.startsWith('$') ? undefined : value);
export default async function handler(req, res) {
  const { login = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login }));
}`, "", "new RegExp", nil},
		// A catch that keeps the value: stated as what the catch does.
		{"catch keeps the value, then a later check", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch {}
  if (!(key instanceof ObjectId)) return res.status(400).json({});
  return res.json(await items.findOne({ _id: key }));
}`, "The catch block at line 5 contains no `return` or `throw` statement and no assignment to `key`. After such a block the statements that follow the try statement run as well, unless a call in the block throws or ends the process.", "can receive", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u := operandRecord(t, c.handler, c.extra)
			joined := strings.Join(operandFactTexts(u), "\n")
			if c.want != "" && !strings.Contains(joined, c.want) {
				t.Errorf("want a fact with %q, got:\n%s", c.want, joined)
			}
			if c.absent != "" && strings.Contains(joined, c.absent) {
				t.Errorf("unexpected fact with %q:\n%s", c.absent, joined)
			}
		})
	}
}
