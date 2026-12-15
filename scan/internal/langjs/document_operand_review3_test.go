package langjs

import (
	"strings"
	"testing"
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
	branchRule = "its branch contains no `return`, `throw`, `break` or `continue` statement. After a branch without such a statement, the statements that follow run as well, unless a call in the branch throws or ends the process."
	catchRule  = "contains no `return` or `throw` statement and no assignment to `key`. After such a block the statements that follow the try statement run as well, unless a call in the block throws or ends the process."
)

// TestDocumentOperandTextOnly: the review of 4c3ed07e found three sentences
// that stated a consequence the lines cannot show (a for-of with var in the
// try, a response call whose argument throws, a reviver whose RegExp is
// rebound). The text sentence and a rule of JavaScript stay true on them.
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
}`, []string{"The `if` statement at line 6 tests `typeof name !== 'string'`; " + branchRule}},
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
// parameter default on the first line, removes the sentence about typeof, and
// the value still gets its sentence about where it comes from.
func TestDocumentOperandLineScope(t *testing.T) {
	cases := []struct{ name, handler string }{
		{"typeof after the call on the same line", `export default async function handler(req, res) {
  const { b } = req.body;
  const r = await items.findOne({ b }); if (typeof b !== 'string') throw new Error('x');
  return res.json(r);
}`},
		{"typeof in a parameter default", `export default async function handler(req, res, t = typeof req.body.b) { const { b } = req.body; return res.json(await items.findOne({ b })); }`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantFacts(t, joinedFacts(t, c.handler, nil), []string{"`b` is read from the request body and reaches the call without a conversion"}, []string{"typeof` test", "typeof` expression"})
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
			[]string{"(line 2) and reaches the call", "The handler statements read, lines 5 to 7 of `pages/api/r.js`"}, nil)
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
	wantFacts(t, joined, []string{"The check …`", "String(code).length > 6)` (line 5)", "not the identifier `code` itself"}, []string{" …` (line"})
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
