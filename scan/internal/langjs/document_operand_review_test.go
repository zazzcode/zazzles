package langjs

import (
	"strings"
	"testing"
)

// TestDocumentOperandFactsNotProvable: forms where a fact would claim more than
// the code guarantees. When a fact cannot be proven for the exact code, the
// scanner states none. Each case is a counter-example found in review.
func TestDocumentOperandFactsNotProvable(t *testing.T) {
	zod := "import { z } from 'zod';\n"
	helper := "import { MongoClient } from 'mongodb';\nconst items = new MongoClient('mongodb://x').db('d').collection('items');\n" +
		"export async function byName(n) {\n  if (typeof n !== 'string') throw new Error('name');\n  return items.findOne({ name: n });\n}\n"
	cases := []struct {
		name, handler, absent string
		extra                 map[string]string
	}{
		// B1: JSON placed inside a quoted literal of the template can end it.
		{"JSON.stringify inside quotes", `export default async function handler(req, res) {
  const { category } = req.query;
  return res.json(await items.find({ $where: ` + "`this.category === '${JSON.stringify(category)}'`" + ` }).toArray());
}`, "JSON text is one JavaScript literal", nil},
		// B2: a value derived from the looked-up value is not the looked-up value.
		{"lookup value changed later", `const NAMES = { place: 'bin', title: 'name' };
export default async function handler(req, res) {
  const { by = 'place' } = req.query;
  const field = Object.hasOwn(NAMES, by) ? NAMES[by] : NAMES.place;
  const path = field + req.query.by;
  return res.json(await items.distinct(path, { listed: true }));
}`, "always one of", nil},
		// B3: a self-call on array elements does not prune nested objects.
		{"self-call only on arrays", `function prune(v) {
  if (Array.isArray(v)) return v.map((x) => prune(x));
  return Object.fromEntries(Object.entries(v || {}).filter(([k]) => !k.startsWith('$')));
}
export default async function handler(req, res) {
  const { name } = prune(req.body);
  return res.json(await items.findOne({ name }));
}`, "at any depth", nil},
		// B4a: a filter that tests values, not keys.
		{"filter on values", `function prune(v) {
  return Object.fromEntries(Object.entries(v || {}).filter(([k, x]) => typeof x !== 'string' || !x.startsWith('$')).map(([k, x]) => [k, prune(x)]));
}
export default async function handler(req, res) {
  const { name } = prune(req.body);
  return res.json(await items.findOne({ name }));
}`, "begin with $", nil},
		// B4b: the original object is spread back in.
		{"filter result merged with the input", `function prune(v) {
  return { ...v, ...Object.fromEntries(Object.entries(v || {}).filter(([k]) => !k.startsWith('$'))) };
}
export default async function handler(req, res) {
  const { name } = prune(req.body);
  return res.json(await items.findOne({ name }));
}`, "begin with $", nil},
		// B4c: a reviver that drops string values, not keys.
		{"reviver drops values", `const revive = (key, value) => (typeof value === 'string' && value.startsWith('$') ? undefined : value);
export default async function handler(req, res) {
  const { login = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login }));
}`, "returns undefined for keys", nil},
		// B5a: a field destructured from the parse output, placed in text.
		{"field of a parse output in $where", zod + `const Entry = z.object({ login: z.string() });
export default async function handler(req, res) {
  const { login } = Entry.parse(req.body);
  return res.json(await items.find({ $where: ` + "`this.login == '${login}'`" + ` }).toArray());
}`, "zod schema", nil},
		{"field of a parse output in $regex", zod + `const Entry = z.object({ login: z.string() });
export default async function handler(req, res) {
  const { login } = Entry.parse(req.body);
  return res.json(await items.find({ login: { $regex: login } }).toArray());
}`, "zod schema", nil},
		// B5b: a local schema shadows the module-level one.
		{"shadowed schema", zod + `const Entry = z.object({ login: z.string() });
export default async function handler(req, res) {
  const Entry = z.object({ login: z.any() });
  const parsed = Entry.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({});
  return res.json(await items.findOne(parsed.data));
}`, "zod schema", nil},
		// B6: elements built as regular expressions.
		{"$in of built patterns", `export default async function handler(req, res) {
  const pats = (req.body?.names ?? []).map((n) => new RegExp(n));
  return res.json(await items.find({ name: { $in: pats } }).toArray());
}`, "cannot hold a regular expression", nil},
		// B7a: a guard in the statement that holds the call.
		{"guard around the call", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name === 'string') { return res.json(await items.findOne({ name })); }
  return res.status(400).json({});
}`, "it can be any JSON value", nil},
		{"guard with the call in else", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') return res.status(400).json({});
  else { return res.json(await items.findOne({ name })); }
}`, "it can be any JSON value", nil},
		{"guard in the helper that holds the call", `import { byName } from '../../lib/by.js';
export default async function handler(req, res) {
  const { name } = req.body || {};
  return res.json(await byName(name));
}`, "it can be any JSON value", map[string]string{"lib/by.js": helper}},
		// B7b: a constructor or method call after JSON.parse changes the value.
		{"parsed value converted by a constructor", `export default async function handler(req, res) {
  const claims = JSON.parse(req.headers['x-claims'] ?? '{}');
  const id = new ObjectId(claims.sub);
  return res.json(await items.findOne({ _id: id }));
}`, "can be any JSON value", nil},
		{"parsed value converted by a method", `export default async function handler(req, res) {
  const claims = JSON.parse(req.headers['x-claims'] ?? '{}');
  return res.json(await items.findOne({ name: claims.sub.toString() }));
}`, "can be any JSON value", nil},
		// A body value used only as the key of a lookup in a constant.
		{"body value chosen by a lookup", `const VIEWS = { floor: { team: 'floor' }, board: { team: 'board' } };
export default async function handler(req, res) {
  const view = Object.hasOwn(VIEWS, req.body?.view) ? VIEWS[req.body.view] : null;
  if (!view) return res.status(400).json({});
  return res.json(await items.find(view).toArray());
}`, "it can be any JSON value", nil},
		// S1: a typeof comparison inside a conjunction does not stop every other type.
		{"typeof inside a conjunction", `export default async function handler(req, res) {
  const { name, invite } = req.body || {};
  if (typeof name !== 'string' && !req.query.legacy) return res.status(400).json({});
  return res.json(await items.findOne({ name, invite }));
}`, "limited by a `typeof` check", nil},
		{"typeof object alternative", `export default async function handler(req, res) {
  const { name, invite } = req.body || {};
  if (typeof name !== 'string' && typeof name !== 'object') return res.status(400).json({});
  return res.json(await items.findOne({ name, invite }));
}`, "limited by a `typeof` check", nil},
		// S2: a sibling checked by an allow-list is not called unlimited.
		{"sibling behind an allow-list", `const OPEN = ['a', 'b'];
export default async function handler(req, res) {
  const { name, team } = req.body || {};
  if (typeof name !== 'string') return res.status(400).json({});
  if (!OPEN.includes(team)) return res.status(400).json({});
  return res.json(await items.findOne({ name, team }));
}`, "`team` also reach", nil},
		// S3: a check after the try limits the value.
		{"check after the try", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch {}
  if (!(key instanceof ObjectId)) return res.status(400).json({});
  return res.json(await items.findOne({ _id: key }));
}`, "can receive the request value unconverted", nil},
		// S4: a constant that other code can change.
		{"constant written through an alias", `const NAMES = { place: 'bin', title: 'name' };
const ALIAS = NAMES;
export default async function handler(req, res) {
  const { by = 'place', as } = req.query;
  ALIAS[by] = as;
  const field = Object.hasOwn(NAMES, by) ? NAMES[by] : NAMES.place;
  return res.json(await items.distinct(field, { listed: true }));
}`, "always one of", nil},
		{"exported constant", `export const NAMES = { place: 'bin', title: 'name' };
export default async function handler(req, res) {
  const { by = 'place' } = req.query;
  const field = Object.hasOwn(NAMES, by) ? NAMES[by] : NAMES.place;
  return res.json(await items.distinct(field, { listed: true }));
}`, "always one of", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u := operandRecord(t, c.handler, c.extra)
			joined := strings.Join(operandFactTexts(u), "\n")
			if strings.Contains(joined, c.absent) {
				t.Errorf("fact %q stated for code that does not guarantee it:\n%s", c.absent, joined)
			}
		})
	}
}

// TestDocumentOperandFactsStillStated keeps the proven forms next to the
// counter-examples above, so a narrowing does not remove every fact.
func TestDocumentOperandFactsStillStated(t *testing.T) {
	zod := "import { z } from 'zod';\n"
	cases := []struct{ name, handler, want string }{
		{"JSON.stringify outside quotes", `export default async function handler(req, res) {
  const { category } = req.query;
  return res.json(await items.find({ $where: ` + "`this.a === 'x' && this.category === ${JSON.stringify(category)}`" + ` }).toArray());
}`, "JSON text is one JavaScript literal"},
		{"self-call on entry values and array elements", `function prune(v) {
  if (Array.isArray(v)) return v.map(prune);
  if (v === null || typeof v !== 'object') return v;
  return Object.fromEntries(Object.entries(v).filter(([k]) => !k.startsWith('$')).map(([k, c]) => [k, prune(c)]));
}
export default async function handler(req, res) {
  const { name } = prune(req.body) || {};
  return res.json(await items.findOne({ name }));
}`, "no key that begins with $ is left at any depth"},
		{"whole safeParse output as a filter", zod + `const Entry = z.object({ login: z.string() });
export default async function handler(req, res) {
  const parsed = Entry.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({});
  return res.json(await items.findOne(parsed.data));
}`, "zod schema `Entry`"},
		{"whole parse output as a filter", zod + `const Entry = z.object({ login: z.string() });
export default async function handler(req, res) {
  const filter = Entry.parse(req.body);
  return res.json(await items.findOne(filter));
}`, "zod schema `Entry`"},
		{"$in of request values", `export default async function handler(req, res) {
  const without = ['board'].concat(req.body?.without ?? []);
  return res.json(await items.find({ team: { $nin: without } }).toArray());
}`, "whole operand of `$nin`"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u := operandRecord(t, c.handler, nil)
			joined := strings.Join(operandFactTexts(u), "\n")
			if !strings.Contains(joined, c.want) {
				t.Errorf("want a fact with %q, got:\n%s", c.want, joined)
			}
		})
	}
}

// TestDocumentOperandFactsDeterministic: the zod import name is taken from the
// schema expression itself, so two imports of zod give the same text every run.
func TestDocumentOperandFactsDeterministic(t *testing.T) {
	handler := "import { z } from 'zod';\nimport * as zz from 'zod';\nconst Entry = zz.object({ login: zz.string() });\n" + `export default async function handler(req, res) {
  const parsed = Entry.safeParse(req.body);
  if (!parsed.success) return res.status(400).json({});
  return res.json(await items.findOne(parsed.data));
}`
	first := ""
	for i := 0; i < 5; i++ {
		joined := strings.Join(operandFactTexts(operandRecord(t, handler, nil)), "\n")
		if i == 0 {
			first = joined
			if !strings.Contains(joined, "`zz.object`") {
				t.Fatalf("the schema's own zod name is not used:\n%s", joined)
			}
		} else if joined != first {
			t.Fatalf("facts differ between runs:\n%s\n---\n%s", first, joined)
		}
	}
}
