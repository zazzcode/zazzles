package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

func joinedFacts(t *testing.T, handler string, extra map[string]string) string {
	t.Helper()
	return strings.Join(operandFactTexts(operandRecord(t, handler, extra)), "\n")
}

func wantFacts(t *testing.T, joined string, want, absent []string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(joined, w) {
			t.Errorf("want %q, got:\n%s", w, joined)
		}
	}
	for _, a := range absent {
		if strings.Contains(joined, a) {
			t.Errorf("unexpected %q:\n%s", a, joined)
		}
	}
}

const (
	branchRule = "its branch contains no `return`, `throw`, `break` or `continue` statement. When the branch runs to its end, the statements after the `if` statement run next."
	catchRule  = "contains no `return` or `throw` statement and no assignment to `key`. When the block and any `finally` block run to their end, the statements after the try statement run next."
)

// TestDocumentOperandTextOnly: the review of 4c3ed07e found three sentences
// that stated a consequence the lines cannot show (a for-of with var in the
// try, a response call whose argument throws, a reviver whose RegExp is
// rebound). The text sentence and a rule of JavaScript stay true on them. A
// branch that calls a function other than a response method is not selected
// (as on 3bd4741e), so the if form gets no sentence.
func TestDocumentOperandTextOnly(t *testing.T) {
	cases := []struct {
		name, handler string
		want          []string
	}{
		{"for-of with var in the try", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { for (var key of ['fixed']) {} key = new ObjectId(key); } catch {}
  return res.json(await items.findOne({ _id: key }));
}`, []string{"The catch block at line 5 " + catchRule}},
		{"response call whose argument throws, if form", `function fail() { throw new Error('x'); }
export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') res.status(400).json(fail());
  return res.json(await items.findOne({ name }));
}`, nil},
		{"response call whose argument throws, catch form", `function fail() { throw new Error('x'); }
export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch { res.status(400).json(fail()); }
  return res.json(await items.findOne({ _id: key }));
}`, []string{"The catch block at line 6 " + catchRule}},
		{"reviver with a hoisted var RegExp", `const revive = (key, value) => { if (typeof value === 'string') return new RegExp(value); var RegExp = String; return value; };
export default async function handler(req, res) {
  const { login = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login }));
}`, []string{"`JSON.parse` at line 5 is passed `revive`; the function at line 3 contains the expression `new RegExp(...)`."}},
		{"reviver with a module-level RegExp assignment", `RegExp = String;
const revive = (key, value) => (typeof value === 'string' ? new RegExp(value) : value);
export default async function handler(req, res) {
  const { login = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login }));
}`, []string{"the function at line 4 contains the expression `new RegExp(...)`."}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantFacts(t, joinedFacts(t, c.handler, nil), c.want, []string{"still holds", "holds a regular expression object", "stops the request"})
		})
	}
}

// TestDocumentOperandLineScope: the sentence names whole lines, so every node
// on them is searched: a typeof after the call on the same line, or in a
// parameter default on the first line, replaces the absence sentence by a
// quote of the typeof, and the value keeps its sentence about its source.
func TestDocumentOperandLineScope(t *testing.T) {
	cases := []struct{ name, handler, quote string }{
		{"typeof after the call on the same line", `export default async function handler(req, res) {
  const { b } = req.body;
  const r = await items.findOne({ b }); if (typeof b !== 'string') throw new Error('x');
  return res.json(r);
}`, "A `typeof` test is at line 5: `if (typeof b !== 'string') throw new Error('x');`."},
		{"typeof in a parameter default", `export default async function handler(req, res, t = typeof req.body.b) { const { b } = req.body; return res.json(await items.findOne({ b })); }`, "A `typeof` test is at line 3: `export default async function handler(req, res, t = typeof req.body.b) {"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantFacts(t, joinedFacts(t, c.handler, nil), []string{"`b` is read from the request body (line", c.quote}, []string{"no `typeof` test", "typeof` expression"})
		})
	}
	// Ordinary one-line code keeps the sentence.
	wantFacts(t, joinedFacts(t, `export default async function handler(req, res) { const { b } = req.body; return res.json(await items.findOne({ b })); }`, nil),
		[]string{"The handler statements read, lines 3 to 3 (those before the call and the one with it), contain no `typeof` test of `b`."}, nil)
}

// TestDocumentOperandFileNames: a sentence that gives lines in two files names
// the file of each line.
func TestDocumentOperandFileNames(t *testing.T) {
	t.Run("reviver in another module", func(t *testing.T) {
		wantFacts(t, joinedFacts(t, `import { revive } from '../../lib/revive.js';
export default async function handler(req, res) {
  const { login = '' } = JSON.parse(req.body.payload, revive);
  return res.json(await items.findOne({ login }));
}`, map[string]string{"lib/revive.js": "export function revive(key, value) {\n  return typeof value === 'string' ? new RegExp(value) : value;\n}\n"}),
			[]string{"`JSON.parse` at line 5 of `pages/api/r.js` is passed `revive`; the function at line 1 of `lib/revive.js` contains the expression `new RegExp(...)`."}, nil)
	})
	t.Run("parse in a helper module", func(t *testing.T) {
		wantFacts(t, joinedFacts(t, `import { decode } from '../../lib/token.js';
export default async function handler(req, res) {
  const claims = req.headers['x-pass'] ? decode(req.headers['x-pass']) : null;
  if (!claims?.sub) return res.status(401).json({});
  return res.json(await items.findOne({ login: claims.sub }));
}`, map[string]string{"lib/token.js": "export function decode(token) {\n  return JSON.parse(Buffer.from(String(token), 'base64url').toString());\n}\n"}),
			[]string{"(line 2). The steps the scanner traced", "The handler statements read, lines 5 to 7 of `pages/api/r.js`"}, nil)
	})
	t.Run("call in a helper module", func(t *testing.T) {
		wantFacts(t, joinedFacts(t, `import { byName } from '../../lib/by.js';
export default async function handler(req, res) {
  const { name } = req.body || {};
  return res.json(await byName(name));
}`, map[string]string{"lib/by.js": "import { MongoClient } from 'mongodb';\nconst items = new MongoClient('mongodb://x').db('d').collection('items');\nexport async function byName(n) {\n  return items.findOne({ name: n });\n}\n"}),
			[]string{"The function that holds the call, `byName` (line 3 of `lib/by.js`)", "The handler statements read, lines 5 to 6 (those"}, nil)
	})
}

// TestDocumentOperandStagePositions: only the top-level key of an element of
// a pipeline array (or of a nested pipeline) is a stage.
func TestDocumentOperandStagePositions(t *testing.T) {
	cases := []struct{ name, call, want, absent string }{
		{"$set nested under $match", "items.aggregate([{ $match: { x: { $set: b } } }]).toArray()", "", "stage of"},
		{"$expr in the options argument", "items.find({ x: 1 }, { projection: { $expr: b } }).toArray()", "", "inside `$expr`"},
		{"$set stage", "items.aggregate([{ $set: { y: b } }]).toArray()", "`b` (line 5) is a value of a `$set` stage of an aggregation pipeline", ""},
		{"$set stage in a $facet pipeline", "items.aggregate([{ $facet: { out: [{ $set: { y: b } }] } }]).toArray()", "is a value of a `$set` stage", ""},
		{"$set stage in a $lookup pipeline", "items.aggregate([{ $lookup: { from: 'o', pipeline: [{ $set: { y: b } }], as: 'o' } }]).toArray()", "is a value of a `$set` stage", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			joined := joinedFacts(t, "export default async function handler(req, res) {\n  const { b } = req.body || {};\n  return res.json(await "+c.call+");\n}", nil)
			var want, absent []string
			if c.want != "" {
				want = []string{c.want}
			}
			if c.absent != "" {
				absent = []string{c.absent}
			}
			wantFacts(t, joined, want, absent)
		})
	}
}

// TestDocumentOperandQuoteShortening: a long quote keeps the part that names
// the value, with the ellipsis outside the backticks; the converted-copy
// sentence says "the identifier".
func TestDocumentOperandQuoteShortening(t *testing.T) {
	joined := joinedFacts(t, `export default async function handler(req, res) {
  const { code } = req.body || {};
  if (String(req.query.aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa).length + String(req.query.bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb).length + String(req.query.ccccccccccccccccccccccccc).length + String(code).length > 6) return res.status(400).json({});
  return res.json(await items.findOne({ code }));
}`, nil)
	wantFacts(t, joined, []string{"The check …`", "String(code).length > 6)` (line 5)", "tests `String(code)`, not `code` itself."}, []string{" …` (line"})
}

// TestDocumentOperandLostFactShapes: shapes whose records lost every fact, or
// one of two, on 823c79de. Each keeps its facts.
func TestDocumentOperandLostFactShapes(t *testing.T) {
	cases := []struct {
		name, handler string
		want          []string
	}{
		{"converted in a try, catch answers with a callback", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch (e) { res.status(400).json([e].map((x) => { return String(x); })); }
  return res.json(await items.findOne({ _id: key }));
}`, []string{"The catch block at line 5 contains no `return` or `throw` statement and no assignment to `key` outside nested functions.", "`key` is read from the request body"}},
		{"converted in a try, catch answers", `export default async function handler(req, res) {
  let { id } = req.body;
  try {
    id = new ObjectId(id);
  } catch (err) {
    res.status(400);
  }
  return res.json(await items.findOne({ _id: id }));
}`, []string{"The catch block at line 7 contains no `return` or `throw` statement and no assignment to `id`.", "`id` is read from the request body"}},
		{"stopping test against undefined and the empty string", `export default async function handler(req, res) {
  const { name } = req.body;
  if (name === undefined || name === '') return res.status(400).json({});
  return res.json(await items.findOne({ name }));
}`, []string{"`name` is read from the request body"}},
		{"stopping test of an empty object", `export default async function handler(req, res) {
  const { filter } = req.body;
  if (!filter || !Object.keys(filter).length) return res.status(400).json({});
  return res.json(await items.find(filter).toArray());
}`, []string{"`filter` is read from the request body"}},
		{"two fields of a parsed header", `export default async function handler(req, res) {
  const s = JSON.parse(req.headers['x-session'] || '{}');
  return res.json(await items.findOne({ owner: s.user, org: s.org }));
}`, []string{"`s.user` comes from", "`s.org` comes from"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantFacts(t, joinedFacts(t, c.handler, nil), c.want, nil)
		})
	}
}

// operandPage analyzes one Next.js Pages API module (and extra files) and
// returns the fact texts of its MongoDB driver find or update record, with
// the same checks as operandRecord.
func operandPage(t *testing.T, page string, extra map[string]string) []string {
	t.Helper()
	files := map[string]string{"pages/api/r.js": "import { MongoClient, ObjectId } from 'mongodb';\nconst db = new MongoClient('mongodb://x').db('d');\n" + page}
	for k, v := range extra {
		files[k] = v
	}
	r, err := Analyze(nextRepo(t, files), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range r.Uses {
		if u.APIModel != nil && u.APIModel.ID == analysispacks.MongoDBDocumentContract && (strings.Contains(u.Sink.Text, "find") || strings.Contains(u.Sink.Text, "update")) {
			facts := operandFactTexts(u)
			for _, check := range operandFactChecks {
				check(t, facts)
			}
			checkFactBaseline(t, len(facts))
			return facts
		}
	}
	t.Fatal("no MongoDB driver operation recorded")
	return nil
}

// TestDocumentOperandRealShapes: three structures from real code whose records
// had facts on 3bd4741e and none from e5890379 to 306f5a96, each with two
// variations. Each fact text is pinned; every record keeps at least one.
func TestDocumentOperandRealShapes(t *testing.T) {
	wrap := map[string]string{"lib/db.js": "import { MongoClient } from 'mongodb';\nconst client = new MongoClient('mongodb://x');\nexport async function open() { await client.connect(); return client.db('d'); }\nexport const wrap = (fn) => async (req, res) => fn(req, res);\nexport const send = (res, v) => res.json(v);\n"}
	cases := []struct {
		name, page string
		extra      map[string]string
		want       []string
	}{
		// A. A conversion in a try whose catch exits only inside an if.
		{"A conditional return in the catch", `export default async function handler(req, res) {
  let id = req.body?.ref;
  try { id = new ObjectId(id); }
  catch { if (!id) return res.status(400).json({ error: 'ref is required.' }); }
  const rows = await db.collection('rows');
  const row = await rows.findOne({ _id: id }, { projection: { _id: 0, name: 1 } });
  return res.json(row);
}`, nil, []string{
			"The catch block at line 6 contains a `return` only inside the `if` statement at line 6, which tests `!id`, and no assignment to `id`. When that condition is false and the block and any `finally` block run to their end, the statements after the try statement run next.",
			"`id` is read from the request body (line 4). The steps the scanner traced from there to the call contain no conversion: each is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields. Line 5 also assigns `id`: `id = new ObjectId(id);`. The handler statements read, lines 4 to 8 (those before the call and the one with it), contain no `typeof` test of `id`. A field of a JSON request body can hold any JSON value, an object or an array included.",
		}},
		{"A conditional throw in a block", `export default async function handler(req, res) {
  let key = req.body.key;
  try {
    key = ObjectId.createFromHexString(key);
  } catch (err) {
    if (key == null) {
      throw new Error('key missing');
    }
  }
  return res.json(await db.collection('keys').findOne({ _id: key }));
}`, nil, []string{
			"The catch block at line 7 contains a `throw` only inside the `if` statement at line 8, which tests `key == null`, and no assignment to `key`. When that condition is false and the block and any `finally` block run to their end, the statements after the try statement run next.",
			"`key` is read from the request body (line 4). The steps the scanner traced from there to the call contain no conversion: each is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields. Line 6 also assigns `key`: `key = ObjectId.createFromHexString(key);`. The handler statements read, lines 4 to 12 (those before the call and the one with it), contain no `typeof` test of `key`. A field of a JSON request body can hold any JSON value, an object or an array included.",
		}},
		{"A two conditions in the catch", `export default async function handler(req, res) {
  let ref = req.body?.ref;
  try { ref = new ObjectId(ref); } catch (e) {
    if (!ref) return res.status(400).end();
    if (ref.length > 64) return res.status(413).end();
  }
  return res.json(await db.collection('rows').findOne({ _id: ref }));
}`, nil, []string{
			"The catch block at line 5 contains a `return` only inside the `if` statements at lines 6 and 7, which test `!ref` and `ref.length > 64` in that order, and no assignment to `ref`. When those conditions are false and the block and any `finally` block run to their end, the statements after the try statement run next.",
			"`ref` is read from the request body (line 4). The steps the scanner traced from there to the call contain no conversion: each is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields. Line 5 also assigns `ref`: `ref = new ObjectId(ref);`. The handler statements read, lines 4 to 9 (those before the call and the one with it), contain no `typeof` test of `ref`. A field of a JSON request body can hold any JSON value, an object or an array included.",
		}},
		// B. A copy of the body whose members a callback tests with typeof.
		{"B member test in a callback", `export default async function handler(req, res) {
  const patch = { ...req.body };
  const ok = Object.entries(patch).every(([k, v]) => ['name', 'mail'].includes(k) && typeof v === 'string');
  if (!ok || !Object.keys(patch).length) return res.status(400).json({ error: 'Unknown option.' });
  const rows = await db.collection('rows');
  const result = await rows.updateOne({ name: 'x' }, { $set: patch });
  return res.json(result);
}`, nil, []string{
			"`patch` is read from the request body (line 4). The steps the scanner traced from there to the call contain no conversion: each is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields. A `typeof` test is at line 5: `const ok = Object.entries(patch).every(([k, v]) => ['name', 'mail'].includes(k) && typeof v === 'string');`. The handler also tests `patch` at line 6: `if (!ok || !Object.keys(patch).length) return res.status(400).json({ error: 'Unknown option.' });`. A field of a JSON request body can hold any JSON value, an object or an array included.",
		}},
		{"B values tested with Object.values", `export default async function handler(req, res) {
  const update = { ...req.body };
  const valid = Object.values(update).every((x) => typeof x === 'number');
  if (!valid) return res.status(400).end();
  return res.json(await db.collection('scores').updateOne({ owner: 'me' }, { $set: update }));
}`, nil, []string{
			"`update` is read from the request body (line 4). The steps the scanner traced from there to the call contain no conversion: each is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields. A `typeof` test is at line 5: `const valid = Object.values(update).every((x) => typeof x === 'number');`. A field of a JSON request body can hold any JSON value, an object or an array included.",
		}},
		{"B member test in a loop", `export default async function handler(req, res) {
  const filter = { ...req.body };
  for (const [k, v] of Object.entries(filter)) {
    if (typeof v !== 'string') return res.status(400).end();
  }
  return res.json(await db.collection('people').findOne(filter));
}`, nil, []string{
			"`filter` is read from the request body (line 4). The steps the scanner traced from there to the call contain no conversion: each is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields. A `typeof` test is at line 6: `if (typeof v !== 'string') return res.status(400).end();`. A field of a JSON request body can hold any JSON value, an object or an array included.",
		}},
		// C. Values read by a computed key in a loop.
		{"C loop with a bound method defined later", `import { open, wrap, send } from '../../lib/db.js';
const FIELDS = ['name', 'mail'];
export default wrap(async (req, res) => {
  const wanted = {};
  for (const field of FIELDS) {
    const value = req.body?.[field];
    if (value === undefined || value === '') return res.status(400).json({ error: ` + "`${field} is required.`" + ` });
    wanted[field] = value;
  }
  const { findOne } = bound((await open()).collection('rows'));
  return send(res, await findOne(wanted));
});
const bound = (target) => ({ findOne: target.findOne.bind(target) });
`, wrap, []string{
			"`value` is read from the request body (line 8). The steps the scanner traced from there to the call contain no conversion: each is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields. The handler statements read, lines 6 to 13 (those before the call and the one with it), contain no `typeof` test of `value`. A field of a JSON request body can hold any JSON value, an object or an array included.",
		}},
		{"C loop in a plain handler", `const KEYS = ['team', 'site'];
export default async function handler(req, res) {
  const where = {};
  for (const key of KEYS) {
    const v = req.body[key];
    if (!v) return res.status(400).end();
    where[key] = v;
  }
  return res.json(await db.collection('teams').findOne(where));
}`, nil, []string{
			"`v` is read from the request body (line 7). The steps the scanner traced from there to the call contain no conversion: each is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields. The handler statements read, lines 5 to 11 (those before the call and the one with it), contain no `typeof` test of `v`. A field of a JSON request body can hold any JSON value, an object or an array included.",
		}},
		{"C loop through a name of the body", `const KEYS = ['a', 'b'];
export default async function handler(req, res) {
  const body = req.body ?? {};
  const q = {};
  for (const k of KEYS) {
    const item = body[k];
    if (item === '') return res.status(400).end();
    q[k] = item;
  }
  return res.json(await db.collection('items').findOne(q));
}`, nil, []string{
			"`item` is read from the request body (line 5). The steps the scanner traced from there to the call contain no conversion: each is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields. The handler statements read, lines 5 to 12 (those before the call and the one with it), contain no `typeof` test of `item`. A field of a JSON request body can hold any JSON value, an object or an array included.",
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			facts := operandPage(t, c.page, c.extra)
			if len(facts) == 0 {
				t.Fatal("the record has no fact")
			}
			wantFacts(t, strings.Join(facts, "\n"), c.want, nil)
		})
	}
}

// TestDocumentOperandTracedSteps: the final review of 9a14b7e1. A provenance
// sentence speaks about the steps the scanner traced, never about every run:
// other assignments are listed by line, rules hold whatever a finally block or
// an endless loop does, a lookup is "traced back", one fallback per value, the
// converted copy names what it converts, and type-tested values whose record
// had a fact on 3bd4741e keep it with the test quoted.
func TestDocumentOperandTracedSteps(t *testing.T) {
	lib := "export function fmt(v) { return v; }\n"
	repo := "export const repo = { async get(id) { return items.findOne({ _id: id }); } };\n"
	_ = lib
	cases := []struct {
		name, handler string
		extra         map[string]string
		want, absent  []string
	}{
		{"try converts on success, empty catch", `export default async function handler(req, res) {
  let key = req.body.id;
  try { key = new ObjectId(key); } catch {}
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"`key` is read from the request body (line 4). The steps the scanner traced from there to the call contain no conversion", "Line 5 also assigns `key`: `key = new ObjectId(key);`."}, []string{"reaches the call"}},
		{"for (var key …) in the try", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { for (var key of ['fixed']) {} key = new ObjectId(key); } catch {}
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"Line 5 also assigns `key`: `for (var key of ['fixed']) {}`."}, []string{"reaches the call"}},
		{"hoisted function assigns the value", `export default async function handler(req, res) {
  let { v } = req.body;
  fix();
  return res.json(await items.findOne({ v }));
  function fix() { v = String(v); }
}`, nil, []string{"`v` is read from the request body (line 4). The steps the scanner traced from there to the call contain no conversion", "Line 7 also assigns `v`: `v = String(v);`."}, []string{"reaches the call"}},
		{"finally that returns", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch {} finally { if (!key) return res.status(400).end(); }
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"`key` is read from the request body"}, []string{"The catch block", "run next"}},
		{"endless loop in the catch", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); } catch { for (;;) {} }
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"When the block and any `finally` block run to their end, the statements after the try statement run next."}, []string{"run as well"}},
		{"endless loop in the branch", `export default async function handler(req, res) {
  const { name } = req.body;
  if (typeof name !== 'string') { res.status(400); while (true) {} }
  return res.json(await items.findOne({ name }));
}`, nil, []string{"When the branch runs to its end, the statements after the `if` statement run next."}, []string{"run as well"}},
		{"lookup by the value is traced back", `const NAMES = { a: 'x', b: 'y' };
export default async function handler(req, res) {
  const { by } = req.body;
  const field = NAMES[by];
  if (typeof field !== 'string') res.status(400);
  return res.json(await items.findOne({ name: field }));
}`, nil, []string{"`field` is traced back to the request body, read at line 5: `const { by } = req.body;`. A step the scanner does not count as unchanged is at line 6:"}, []string{"`field` is read from the request body"}},
		{"one fallback per value", `export default async function handler(req, res) {
  let key = req.body?.id;
  const reset = () => { key = null; };
  try { reset(); key = new ObjectId(key); } catch {}
  return res.json(await items.findOne({ _id: key }));
}`, nil, []string{"`key` is read from the request body at line 4: `let key = req.body?.id;`."}, nil},
		{"converted copy of the value's own name", `export default async function handler(req, res) {
  const { name } = req.body;
  if (String(name).length > 9) return res.status(400).end();
  return res.json(await items.findOne({ name }));
}`, nil, []string{"The check `(String(name).length > 9)` (line 5) tests `String(name)`, not `name` itself. The steps the scanner traced from `name` to the call contain no conversion."}, []string{"a converted copy"}},
		{"type-tested value before a helper call keeps its fact", `export default async function handler(req, res) {
  const { id } = req.body;
  cache.get("k");
  if (typeof id !== "string") return res.status(400).end();
  return res.json(await repo.get(id));
}
const cache = { get(k) { return k; } };
const repo = { async get(id) { return items.findOne({ _id: id }); } };`, nil, []string{"A `typeof` test is at line 6: `if (typeof id !== \"string\") return res.status(400).end();`."}, []string{"no `typeof` test"}},
		{"type-tested bracketed field keeps its fact", `export default async function handler(req, res) {
  const { name } = req.body;
  if (typeof req.body["name"] !== "string") return res.status(400).end();
  return res.json(await items.findOne({ name }));
}`, nil, []string{"A `typeof` test is at line 5: `if (typeof req.body[\"name\"] !== \"string\") return res.status(400).end();`."}, []string{"no `typeof` test"}},
	}
	_ = repo
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			facts := operandFactTexts(operandRecord(t, c.handler, c.extra))
			wantFacts(t, strings.Join(facts, "\n"), c.want, c.absent)
			if c.name == "one fallback per value" {
				n := 0
				for _, f := range facts {
					if strings.HasPrefix(f, "`key` is") {
						n++
					}
				}
				if n != 1 {
					t.Errorf("want one sentence on the source of `key`, got %d:\n%s", n, strings.Join(facts, "\n"))
				}
			}
		})
	}
}

// TestDocumentOperandAssignmentScope: the delta review of 5a2d6439. A write to
// a variable of the same name bound below the handler body (a nested
// function's parameter or variable, a block or catch binding) is another
// variable: it is not listed and does not withhold the body sentence. A
// hoisted function without its own binding still writes the value. A write
// to the source path, or a prefix of it, before the value is read is listed.
func TestDocumentOperandAssignmentScope(t *testing.T) {
	cases := []struct {
		name, handler string
		want, absent  []string
	}{
		{"parameter of a nested arrow", `export default async function handler(req, res) {
  let id = req.body?.ref;
  const tidy = (id) => { id = String(id).trim(); return id; };
  try { id = new ObjectId(id); } catch {}
  return res.json(await items.findOne({ _id: id, tag: tidy(req.query.t) }));
}`, []string{"`id` is read from the request body (line 4).", "Line 6 also assigns `id`: `id = new ObjectId(id);`."}, []string{"Line 5 also assigns"}},
		{"var in a nested function", `export default async function handler(req, res) {
  const { name } = req.body;
  const label = (function () { var name = 'x'; return name; })();
  return res.json(await items.findOne({ name, label }));
}`, []string{"`name` is read from the request body (line 4)."}, []string{"also assigns"}},
		{"destructured, default and rest parameters", `export default async function handler(req, res) {
  const { id } = req.body;
  const a = ({ id }) => { id = 1; return id; };
  const b = (id = 2) => { id++; return id; };
  const c = (...id) => { id = []; return id; };
  return res.json(await items.findOne({ id, x: [a, b, c] }));
}`, []string{"`id` is read from the request body (line 4)."}, []string{"also assigns"}},
		{"block, catch, function and class bindings", `export default async function handler(req, res) {
  let { id } = req.body;
  if (req.query.x) { let id = 1; id = 2; }
  try { JSON.parse('x'); } catch (id) { id = null; }
  function f(id) { id = 3; return id; }
  class C { m(id) { id = 4; return id; } }
  return res.json(await items.findOne({ id, f, C }));
}`, []string{"`id` is read from the request body (line 4)."}, []string{"also assigns"}},
		{"hoisted function without its own binding", `export default async function handler(req, res) {
  let { v } = req.body;
  fix();
  return res.json(await items.findOne({ v }));
  function fix() { v = String(v); }
}`, []string{"Line 7 also assigns `v`: `v = String(v);`."}, nil},
		{"write to the source path before the read", `export default async function handler(req, res) {
  req.body.email = req.body.email.toLowerCase();
  const { email } = req.body;
  return res.json(await items.findOne({ email }));
}`, []string{"Line 4 also assigns `req.body.email`: `req.body.email = req.body.email.toLowerCase();`."}, nil},
		{"write to a prefix of the source path before the read", `export default async function handler(req, res) {
  req.body = { ...req.body, email: 'x' };
  const { email } = req.body;
  return res.json(await items.findOne({ email }));
}`, []string{"Line 4 also assigns `req.body`:"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantFacts(t, strings.Join(operandFactTexts(operandRecord(t, c.handler, nil)), "\n"), c.want, c.absent)
		})
	}
}

// TestDocumentOperandAlsoTests: an if statement before the call whose
// condition tests the value is quoted, never judged ("The handler also tests
// `x` at line N: `<if statement>`."). A mention that does not test the value
// (an index, a call inside a && operand), a check after the call, a shadowed
// name, an if another fact names, an if in a nested function, or one under
// another condition (an if, else, switch case, ternary, catch, finally, or
// after a break or continue in the same loop) is not quoted; at most five
// are quoted.
func TestDocumentOperandAlsoTests(t *testing.T) {
	head := "export default async function handler(req, res) {\n  const { name } = req.body || {};\n"
	tail := "\n  return res.json(await items.findOne({ name }));\n}"
	cases := []struct {
		name, mid    string
		want, absent []string
	}{
		{"regex test", "  if (!/^[a-z]+$/.test(name)) return res.status(400).end();", []string{"The handler also tests `name` at line 5: `if (!/^[a-z]+$/.test(name)) return res.status(400).end();`."}, nil},
		{"length", "  if (name.length > 64) return res.status(400).end();", []string{"The handler also tests `name` at line 5: `if (name.length > 64) return res.status(400).end();`."}, nil},
		{"equality with undefined or empty", "  if (name === undefined || name === '') return res.status(400).end();", []string{"The handler also tests `name` at line 5:"}, nil},
		{"Array.isArray", "  if (Array.isArray(name)) return res.status(400).end();", []string{"The handler also tests `name` at line 5: `if (Array.isArray(name)) return res.status(400).end();`."}, nil},
		{"Object.keys length", "  if (!Object.keys(name).length) return res.status(400).end();", []string{"The handler also tests `name` at line 5:"}, nil},
		{"allowlist includes", "  if (!['a', 'b'].includes(name)) return res.status(400).end();", []string{"The handler also tests `name` at line 5:"}, nil},
		{"check inside a loop", "  for (const k of [1]) { if (!name) return res.status(400).end(); }", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"index is not a test", "  const cache = {};\n  if (cache[name]) return res.status(304).end();", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"call inside a && operand is not a test", "  const other = 1;\n  if (other === 1 && console.log(name)) res.status(200);", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"shadowed name", "  [1].forEach((name) => { if (!name) return; });", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"check inside a callback", "  const list = [{ name: 'a' }];\n  const found = list.find((u) => { if (u.name === name) return true; });", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"if inside an if", "  if (req.query.mode === 'strict') { if (!/^\\w+$/.test(name)) return res.status(400).end(); }", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"if under an else", "  if (req.query.a) { res.status(200); } else if (!name) return res.status(400).end();", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"if in a switch case", "  switch (req.query.m) { case 'a': if (!name) return res.status(400).end(); }", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"if in a ternary arm", "  const f = req.query.a ? (() => { if (!name) return 1; })() : 0;", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"if in a catch block", "  try { JSON.parse('x'); } catch { if (!name) return res.status(400).end(); }", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"if in a finally block", "  try { JSON.parse('x'); } finally { if (!name) return res.status(400).end(); }", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"if after a conditional continue", "  for (const k of [1, 2]) { if (k === 1) continue; if (!name) return res.status(400).end(); }", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"if in a plain block", "  { if (!name) return res.status(400).end(); }", []string{"`name` is read from the request body (line 4)."}, []string{"also tests"}},
		{"limit of five", "  if (!name) return res.status(400).end();\n  if (name === '') return res.status(400).end();\n  if (name.length > 9) return res.status(400).end();\n  if (name[0] === '$') return res.status(400).end();\n  if (/x/.test(name)) return res.status(400).end();\n  if (name in {}) return res.status(400).end();\n  if (name === 'admin') return res.status(403).end();",
			[]string{"The handler also tests `name` at line 9:", "Lines 10, 11 also test it."}, []string{"at line 10:"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantFacts(t, strings.Join(operandFactTexts(operandRecord(t, head+c.mid+tail, nil)), "\n"), c.want, c.absent)
		})
	}
	t.Run("check after the call", func(t *testing.T) {
		joined := strings.Join(operandFactTexts(operandRecord(t, head+"  const r = await items.findOne({ name });\n  if (!name) return res.status(400).end();\n  return res.json(r);\n}", nil)), "\n")
		wantFacts(t, joined, []string{"`name` is read from the request body (line 4)."}, []string{"also tests"})
	})
}

// TestDocumentOperandAlsoTestsSiblingRule: an if is quoted only when its
// statement list also holds, later, the statement with the database call
// (or the handler statement that reaches it). Whatever skips the check (a
// throw caught around it, an outer condition, a break) then skips the call.
func TestDocumentOperandAlsoTestsSiblingRule(t *testing.T) {
	head := "export default async function handler(req, res) {\n  const { name } = req.body || {};\n"
	quote := []string{"The handler also tests `name` at line 6:"}
	cases := []struct {
		name, body string
		quoted     bool
	}{
		{"check and call in the same try", "  try {\n    if (name.trim() === '') return res.status(400).end();\n    return res.json(await items.findOne({ name }));\n  } catch (e) { console.error(e); }\n  return res.end();\n}", true},
		{"check in its own try", "  try { if (name.trim() === '') return res.status(400).end(); } catch (e) { console.error(e); }\n  return res.json(await items.findOne({ name }));\n}", false},
		{"check in a labelled block", "  check: { if (!name) return res.status(400).end(); }\n  return res.json(await items.findOne({ name }));\n}", false},
		{"check in a loop over request data", "  for (const k of Object.keys(req.body)) { if (!name) return res.status(400).end(); }\n  return res.json(await items.findOne({ name }));\n}", false},
		{"check and call inside an if", "  if (req.query.mode) {\n    if (!name) return res.status(400).end();\n    return res.json(await items.findOne({ name }));\n  }\n  return res.end();\n}", true},
		{"check and call in one loop body", "  for (const k of [1]) {\n    if (!name) return res.status(400).end();\n    return res.json(await items.findOne({ name }));\n  }\n  return res.end();\n}", true},
		{"call in finally, check in the try", "  try {\n    if (!name) return res.status(400).end();\n  } finally {\n    await items.findOne({ name });\n  }\n  return res.end();\n}", false},
		{"check in the outer block, call in the inner one", "  {\n    if (!name) return res.status(400).end();\n    { return res.json(await items.findOne({ name })); }\n  }\n}", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			joined := strings.Join(operandFactTexts(operandRecord(t, head+c.body, nil)), "\n")
			want := []string{"`name` is read from the request body (line 4)."}
			var absent []string
			if c.quoted {
				want = append(want, quote...)
			} else {
				absent = []string{"also tests"}
			}
			wantFacts(t, joined, want, absent)
		})
	}
}
