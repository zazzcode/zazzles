package langjs

import (
	"strings"
	"testing"
)

// TestDocumentOperandShapes states what a value can be at the call where the
// syntax settles it, on each vulnerable or safe form and on its twin.
func TestDocumentOperandShapes(t *testing.T) {
	zod := "import { z } from 'zod';\n"
	cases := []struct{ name, handler, want, not string }{
		// A JSON body value with no stopping check or conversion.
		{"body value after a check that does not stop", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') res.status(400);
  return res.json(await items.findOne({ name }));
}`, "it can be any JSON value", ""},
		{"body value after a check that stops, safe twin", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') return res.status(400).json({});
  return res.json(await items.findOne({ name }));
}`, "", "it can be any JSON value"},
		{"body value in $eq, safe twin", `export default async function handler(req, res) {
  const { name } = req.body || {};
  return res.json(await items.findOne({ name: { $eq: name } }));
}`, "", "it can be any JSON value"},
		{"body value behind an allow-list, safe twin", `const OPEN = ['a', 'b'];
export default async function handler(req, res) {
  const { team } = req.body || {};
  if (!OPEN.includes(team)) return res.status(400).json({});
  return res.json(await items.findOne({ team }));
}`, "", "it can be any JSON value"},
		{"query value, not the body", `export default async function handler(req, res) {
  return res.json(await items.findOne({ name: req.query.name }));
}`, "", "it can be any JSON value"},
		// Key-removing helpers.
		{"recursive key pruner", `const prune = (v) => Array.isArray(v) ? v.map(prune) : v === null || typeof v !== 'object' ? v : Object.fromEntries(Object.entries(v).filter(([k]) => !k.startsWith('$')).map(([k, c]) => [k, prune(c)]));
export default async function handler(req, res) {
  const { name, secret } = prune(req.body) || {};
  return res.json(await items.findOne({ name, secret }));
}`, "no key that begins with $ is left at any depth", "top-level object only"},
		{"top-level key pruner, vulnerable twin", `function prune(value) {
  return Object.fromEntries(Object.entries(value || {}).filter(([key]) => !key.startsWith('$')));
}
export default async function handler(req, res) {
  const { name, secret } = prune(req.body);
  return res.json(await items.findOne({ name, secret }));
}`, "top-level object only", "at any depth"},
		{"reviver that drops $ keys", `const revive = (key, value) => (key.startsWith('$') ? undefined : value);
export default async function handler(req, res) {
  const { login = '', code = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login, code }));
}`, "returns undefined for keys that begin with $", "regular expression"},
		{"reviver that builds patterns, vulnerable twin", `const revive = (key, value) => (typeof value === 'string' && value.length > 2 ? new RegExp(value.slice(1, -1)) : value);
export default async function handler(req, res) {
  const { login = '', code = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login, code }));
}`, "can hold regular expression objects", "returns undefined"},
		// A closed zod schema of primitives.
		{"zod object of primitives", zod + `const Entry = z.object({ login: z.coerce.string().min(1), code: z.union([z.string(), z.number()]) });
export default async function handler(req, res) {
  const parsed = Entry.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({});
  return res.json(await items.findOne(parsed.data));
}`, "`code`: a string or a number; `login`: a string", ""},
		{"zod passthrough, vulnerable twin", zod + `const Entry = z.object({ login: z.string() }).passthrough();
export default async function handler(req, res) {
  const parsed = Entry.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({});
  return res.json(await items.findOne(parsed.data));
}`, "", "zod schema"},
		{"zod field of any type, vulnerable twin", zod + `const Entry = z.object({ login: z.string(), code: z.any() });
export default async function handler(req, res) {
  const parsed = Entry.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({});
  return res.json(await items.findOne(parsed.data));
}`, "", "zod schema"},
		// A constant lookup behind an own-key test.
		{"own-key lookup with a fallback", `const NAMES = { place: 'bin', title: 'name' };
export default async function handler(req, res) {
  const { by = 'place' } = req.query;
  const field = Object.hasOwn(NAMES, by) ? NAMES[by] : NAMES.place;
  return res.json(await items.distinct(field, { listed: true }));
}`, "always one of 'bin', 'name'", ""},
		{"lookup in a written object, vulnerable twin", `const NAMES = { place: 'bin', title: 'name' };
export default async function handler(req, res) {
  const { by = 'place', as } = req.query;
  NAMES[by] = as;
  const field = Object.hasOwn(NAMES, by) ? NAMES[by] : NAMES.place;
  return res.json(await items.distinct(field, { listed: true }));
}`, "", "always one of"},
		// A computed key from listed literals.
		{"computed key of listed literals", `export default async function handler(req, res) {
  const { mode = 'and', bin = 'A' } = req.query;
  return res.json(await items.find({ [mode === 'or' ? '$or' : '$and']: [{ bin: String(bin) }, { n: 1 }] }).toArray());
}`, "one of the string literals the code lists: '$and', '$or'", ""},
		{"computed key from the request, vulnerable twin", "export default async function handler(req, res) {\n  const { mode = 'and', bin = 'A' } = req.query;\n  return res.json(await items.find({ [`$${mode}`]: [{ bin: String(bin) }, { n: 1 }] }).toArray());\n}", "", "string literals the code lists"},
		// The whole operand of $nin.
		{"array operand of $nin", `export default async function handler(req, res) {
  const without = ['board'].concat(req.body?.without ?? []);
  return res.json(await items.find({ team: { $nin: without } }).toArray());
}`, "is the whole operand of `$nin`", ""},
		{"value beside $nin, vulnerable twin", `export default async function handler(req, res) {
  const without = req.body?.without;
  return res.json(await items.find({ team: without }).toArray());
}`, "it can be any JSON value", "operand of `$nin`"},
		{"scalar comparison operand gets no sentence", `export default async function handler(req, res) {
  const { login, passcode } = req.body ?? {};
  if (!login || !passcode) return res.status(400).json({});
  return res.json(await items.findOne({ login: { $eq: login }, passcode: { $not: { $ne: passcode } } }));
}`, "", "whole operand of"},
		{"scalar comparison operand is not called any JSON value", `export default async function handler(req, res) {
  const { login } = req.body ?? {};
  return res.json(await items.findOne({ login: { $eq: login } }));
}`, "", "it can be any JSON value"},
		{"zod output as update data, vulnerable twin", zod + `const Settings = z.object({ name: z.string(), mail: z.string().optional() });
export default async function handler(req, res) {
  const parsed = Settings.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({});
  return res.json(await items.updateOne({ owner: 'me' }, { $set: parsed.data }));
}`, "", "zod schema"},
		{"zod output as a whole replacement, vulnerable twin", zod + `const Settings = z.object({ name: z.string() });
export default async function handler(req, res) {
  const parsed = Settings.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({});
  return res.json(await items.replaceOne({ owner: 'me' }, parsed.data));
}`, "", "zod schema"},
		{"unchecked sibling in a chosen selector", `export default async function handler(req, res) {
  const { name, secret, invite } = req.body || {};
  if (typeof name !== 'string' || typeof secret !== 'string') return res.status(400).json({});
  return res.json(await items.findOne(invite ? { name, invite } : { name, secret }));
}`, "`invite` is a value of the JSON request body", "`name` is a value of the JSON request body"},
		{"empty test is not a type test", `export default async function handler(req, res) {
  const { name } = req.body ?? {};
  if (!name) return res.status(400).json({});
  return res.json(await items.findOne({ name }));
}`, "it can be any JSON value", ""},
		{"catch keeps the raw value", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); }
  catch { if (!key) return res.status(400).json({}); }
  return res.json(await items.findOne({ _id: key }));
}`, "`key` is a value of the JSON request body", ""},
		{"catch stops, safe twin", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); }
  catch { return res.status(400).json({}); }
  return res.json(await items.findOne({ _id: key }));
}`, "", "it can be any JSON value"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u := operandRecord(t, c.handler, nil)
			joined := strings.Join(operandFactTexts(u), "\n")
			if c.want != "" && !strings.Contains(joined, c.want) {
				t.Errorf("want a fact with %q, got:\n%s", c.want, joined)
			}
			if c.not != "" && strings.Contains(joined, c.not) {
				t.Errorf("unexpected fact with %q:\n%s", c.not, joined)
			}
		})
	}
}
