package langjs

import (
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const operandClient = "import { MongoClient } from 'mongodb';\nexport const items = new MongoClient('mongodb://x').db('d').collection('items');\n"

// operandRecord analyzes one Next.js Pages API route and returns the database
// package operation recorded for it.
func operandRecord(t *testing.T, handler string, extra map[string]string) analysis.CandidateUse {
	t.Helper()
	files := map[string]string{"lib/client.js": operandClient, "pages/api/r.js": "import { ObjectId } from 'mongodb';\nimport { items } from '../../lib/client.js';\n" + handler}
	for k, v := range extra {
		files[k] = v
	}
	r, err := Analyze(nextRepo(t, files), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range r.Uses {
		if u.Kind == "nosql_query_candidate" && u.APIModel != nil && u.APIModel.ID == analysispacks.MongoDBDocumentContract {
			checkNoConsequence(t, operandFactTexts(u))
			return u
		}
	}
	t.Fatal("no database package operation recorded")
	return analysis.CandidateUse{}
}

// consequenceWords are phrases of a sentence that states a consequence (what
// a value holds, whether the request stops, what a function does) instead of
// what the cited lines contain. Owner rule, 2026-12-15: no observation states
// one. Every record built by operandRecord is checked.
var consequenceWords = []string{
	"stops the request", "still holds", "holds a", "only if", "so when", "unless",
	"can hold", "returns any", "is read as", "keeps", "removes", "not covered",
	"not read", "reaches the call", "the response", "a converted copy", "matches",
}

func checkNoConsequence(t *testing.T, facts []string) {
	t.Helper()
	for _, f := range facts {
		for _, w := range consequenceWords {
			if strings.Contains(f, w) {
				t.Errorf("an observation states a consequence (%q): %s", w, f)
			}
		}
	}
}

func operandFactTexts(u analysis.CandidateUse) []string {
	var out []string
	for _, e := range u.Completeness.Evidence[analysis.DocumentOperandFacts] {
		out = append(out, e.ModelText)
	}
	return out
}

// TestDocumentOperandFacts states, for each pattern, the fact the scanner can
// check about a request value's way to the call, on a vulnerable form, and its
// absence on the safe twin. A fact says what the code does, never a verdict.
func TestDocumentOperandFacts(t *testing.T) {
	cases := []struct {
		name, handler, want string
	}{
		// P1: a check that answers the request and does not stop it.
		{"check without return", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') res.status(400);
  return res.json(await items.findOne({ name }));
}`, "its branch contains no `return`"},
		{"check without return, safe twin", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') return res.status(400).json({});
  return res.json(await items.findOne({ name }));
}`, ""},
		// P1: a check of a converted copy of the value.
		{"check of a converted copy", `export default async function handler(req, res) {
  const code = req.body?.code;
  if (String(code).trim().length < 6) return res.status(400).json({});
  return res.json(await items.findOne({ code }));
}`, "contains `code` only inside"},
		{"check of a converted copy, safe twin", `export default async function handler(req, res) {
  const code = req.body?.code;
  if (typeof code !== 'string' || code.trim().length < 6) return res.status(400).json({});
  return res.json(await items.findOne({ code }));
}`, ""},
		// P1: a sibling value that no check or conversion limits: the body-value fact
		// states what was read about it (the sibling comparison was removed).
		{"sibling not checked", `export default async function handler(req, res) {
  const { name, secret, invite } = req.body || {};
  if (typeof name !== 'string' || typeof secret !== 'string') return res.status(400).json({});
  return res.json(await items.findOne(invite ? { name, invite } : { name, secret }));
}`, "`invite` appears at line"},
		{"sibling not checked, safe twin", `export default async function handler(req, res) {
  const { name, secret, invite } = req.body || {};
  if (typeof name !== 'string' || typeof secret !== 'string' || typeof invite !== 'string') return res.status(400).json({});
  return res.json(await items.findOne(invite ? { name, invite } : { name, secret }));
}`, ""},
		// P1: one value of a pair converted, the other not.
		{"one of a pair converted", `export default async function handler(req, res) {
  const { name, secret } = req.body ?? {};
  if (!name || !secret) return res.status(400).json({});
  return res.json(await items.findOne({ name: String(name), secret }));
}`, "`secret` appears at line"},
		{"one of a pair converted, safe twin", `export default async function handler(req, res) {
  const { name, secret } = req.body ?? {};
  if (!name || !secret) return res.status(400).json({});
  return res.json(await items.findOne({ name: String(name), secret: String(secret) }));
}`, ""},
		// P2: the unconverted result of JSON.parse.
		{"parsed header", `export default async function handler(req, res) {
  const claims = JSON.parse(req.headers['x-claims'] ?? '{}');
  return res.json(await items.findOne({ name: claims.sub }));
}`, "Line 4 contains `const claims = JSON.parse("},
		{"parsed header, safe twin", `export default async function handler(req, res) {
  const claims = JSON.parse(req.headers['x-claims'] ?? '{}');
  return res.json(await items.findOne({ name: String(claims.sub) }));
}`, ""},
		// P3: a string in an aggregation expression.
		{"string in $expr", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') return res.status(400).json({});
  return res.json(await items.findOne({ $expr: { $eq: ['$name', name] } }));
}`, "is inside `$expr`"},
		{"string in $expr, $literal twin", `export default async function handler(req, res) {
  const { name } = req.body || {};
  if (typeof name !== 'string') return res.status(400).json({});
  return res.json(await items.findOne({ $expr: { $eq: ['$name', { $literal: name }] } }));
}`, ""},
		{"number in $expr, safe twin", `export default async function handler(req, res) {
  const limit = Number(req.query.limit);
  return res.json(await items.find({ $expr: { $lte: ['$price', limit] } }).toArray());
}`, ""},
		{"string in an update pipeline", `export default async function handler(req, res) {
  const { label } = req.body || {};
  if (typeof label !== 'string') return res.status(400).json({});
  return res.json(await items.updateOne({ owner: 'me' }, [{ $set: { label } }]));
}`, "`$set` stage of the array passed as the second argument"},
		{"string in an update document, safe twin", `export default async function handler(req, res) {
  const { label } = req.body || {};
  if (typeof label !== 'string') return res.status(400).json({});
  return res.json(await items.updateOne({ owner: 'me' }, { $set: { label } }));
}`, ""},
		// P4: a catch that keeps the raw value.
		{"catch keeps the raw value", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); }
  catch { res.status(400); }
  return res.json(await items.findOne({ _id: key }));
}`, "The catch block at line 6 contains no `return` or `throw` statement and no assignment to `key`."},
		// A catch with a return at any depth may stop the request: no sentence.
		{"catch with a conditional return", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); }
  catch { if (!key) return res.status(400).json({}); }
  return res.json(await items.findOne({ _id: key }));
}`, ""},
		{"catch stops, safe twin", `export default async function handler(req, res) {
  let key = req.body?.id;
  try { key = new ObjectId(key); }
  catch { return res.status(400).json({}); }
  return res.json(await items.findOne({ _id: key }));
}`, ""},
		// Safe shapes: a number or JSON placed in JavaScript text get no sentence
		// (safe-leaning families are removed; see TestDocumentOperandFactsDeletedFamilies).
		{"number in $where text", `export default async function handler(req, res) {
  const limit = Number(req.query.limit);
  return res.json(await items.find({ $where: ` + "`this.price <= ${limit}`" + ` }).toArray());
}`, ""},
		{"raw text in $where, vulnerable twin", `export default async function handler(req, res) {
  const limit = req.query.limit;
  return res.json(await items.find({ $where: ` + "`this.price <= ${limit}`" + ` }).toArray());
}`, ""},
		{"reassigned number, vulnerable twin", `export default async function handler(req, res) {
  let limit = Number(req.query.limit);
  if (req.query.raw) limit = req.query.limit;
  return res.json(await items.find({ $where: ` + "`this.price <= ${limit}`" + ` }).toArray());
}`, ""},
		{"JSON in $where text", `export default async function handler(req, res) {
  const { category } = req.query;
  if (typeof category !== 'string') return res.status(400).json({});
  return res.json(await items.find({ $where: ` + "`this.category === ${JSON.stringify(category)}`" + ` }).toArray());
}`, ""},
		{"quoted text in $where, vulnerable twin", `export default async function handler(req, res) {
  const { category } = req.query;
  if (typeof category !== 'string') return res.status(400).json({});
  return res.json(await items.find({ $where: ` + "`this.category === '${category}'`" + ` }).toArray());
}`, ""},
		{"shadowed JSON, vulnerable twin", `const JSON = { stringify: (v) => v };
export default async function handler(req, res) {
  const { category } = req.query;
  return res.json(await items.find({ $where: ` + "`this.category === ${JSON.stringify(category)}`" + ` }).toArray());
}`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u := operandRecord(t, c.handler, nil)
			facts := operandFactTexts(u)
			joined := strings.Join(facts, "\n")
			if c.want == "" {
				if len(facts) != 0 {
					t.Errorf("unexpected facts:\n%s", joined)
				}
				return
			}
			if !strings.Contains(joined, c.want) {
				t.Errorf("want a fact with %q, got:\n%s", c.want, joined)
			}
			for _, f := range u.Completeness.Evidence[analysis.DocumentOperandFacts] {
				if f.Span.File == "" || f.Span.StartLine == 0 || f.Text == "" {
					t.Errorf("a fact does not cite its code: %+v", f)
				}
			}
		})
	}
}

// TestDocumentOperandFactsThroughHelpers: the check is in the handler and the
// call is in a helper module or a method of the application's own class.
func TestDocumentOperandFactsThroughHelpers(t *testing.T) {
	queries := "import { MongoClient } from 'mongodb';\nconst db = new MongoClient('mongodb://x').db('d');\nexport async function first(name, criteria) {\n  return db.collection(name).findOne(criteria);\n}\n"
	repository := "export class People {\n  constructor(db) { this.people = db.collection('people'); }\n  async byPair(login, secret) {\n    return this.people.findOne({ login, passcode: secret });\n  }\n}\n"
	conn := "import { MongoClient } from 'mongodb';\nexport const db = new MongoClient('mongodb://x').db('d');\n"
	cases := []struct{ name, handler, want string }{
		{"converted copy before a helper", `import { first } from '../../lib/queries.js';
export default async function handler(req, res) {
  const otp = req.body?.otp;
  if (String(otp).length < 6) return res.status(400).json({});
  return res.json(await first('people', { otp }));
}`, "contains `otp` only inside"},
		{"one of a pair converted before a method", `import { People } from '../../lib/repository.js';
import { db } from '../../lib/conn.js';
export default async function handler(req, res) {
  const { login, passcode } = req.body ?? {};
  if (!login || !passcode) return res.status(400).json({});
  return res.json(await new People(db).byPair(` + "`${login}`" + `, passcode));
}`, "`passcode` appears at line"},
		{"both converted before a method, safe twin", `import { People } from '../../lib/repository.js';
import { db } from '../../lib/conn.js';
export default async function handler(req, res) {
  const { login, passcode } = req.body ?? {};
  if (!login || !passcode) return res.status(400).json({});
  return res.json(await new People(db).byPair(` + "`${login}`" + `, String(passcode)));
}`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{"lib/client.js": operandClient, "lib/queries.js": queries, "lib/repository.js": repository, "lib/conn.js": conn, "pages/api/r.js": c.handler}
			r, err := Analyze(nextRepo(t, files), "")
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, u := range r.Uses {
				if u.Kind != "nosql_query_candidate" || u.APIModel == nil || u.APIModel.ID != analysispacks.MongoDBDocumentContract {
					continue
				}
				found = true
				joined := strings.Join(operandFactTexts(u), "\n")
				if c.want == "" && joined != "" {
					t.Errorf("unexpected facts:\n%s", joined)
				}
				if c.want != "" && !strings.Contains(joined, c.want) {
					t.Errorf("want a fact with %q, got:\n%s", c.want, joined)
				}
			}
			if !found {
				t.Fatal("no database package operation recorded")
			}
		})
	}
}

// TestDocumentOperandFactsLeaveSafeHelpersToTheModel: protections the scanner
// does not model (a per-character regex escape, a Map allow-list lookup) get no
// fact; the code that protects is
// in the request source, and no sentence about the value is added.
func TestDocumentOperandFactsLeaveSafeHelpersToTheModel(t *testing.T) {
	cases := []struct{ name, handler, shown string }{
		{"escaped pattern", `export default async function handler(req, res) {
  const { badge } = req.body ?? {};
  if (typeof badge !== 'string') return res.status(400).json({});
  return res.json(await items.find({ badge: { $regex: ` + "`^${badge.split('').map((c) => (/\\w/.test(c) ? c : `[\\\\${c}]`)).join('')}$`" + ` } }).toArray());
}`, "badge.split"},
		{"allow-list map", `const EXTRA = new Map([['a', [{ $match: { x: 1 } }]], ['b', []]]);
export default async function handler(req, res) {
  const plus = EXTRA.has(req.query.plus) ? req.query.plus : 'a';
  return res.json(await items.aggregate([{ $unionWith: { coll: plus, pipeline: EXTRA.get(plus) } }]).toArray());
}`, "const EXTRA"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u := operandRecord(t, c.handler, nil)
			if facts := operandFactTexts(u); len(facts) != 0 {
				t.Errorf("unexpected facts: %v", facts)
			}
			shown := false
			for _, e := range u.Context {
				shown = shown || strings.Contains(e.Text, c.shown)
			}
			if !shown {
				t.Errorf("the protecting code %q is not in the record's source", c.shown)
			}
		})
	}
}

// TestReferencedDefinitionsMemberFallback: a name used only through a member
// that resolves to nothing (a Set's has) brings its module-level value
// declaration; a handler parameter used the same way (res.status) never brings
// the handler's own declaration.
func TestReferencedDefinitionsMemberFallback(t *testing.T) {
	handler := `const FIELDS = new Set(['login', 'email']);
export const handler = async (req, res) => {
  const wanted = Object.fromEntries(Object.entries(req.query).filter(([f]) => FIELDS.has(f)));
  if (!Object.keys(wanted).length) return res.status(400).json({});
  return res.json(await items.findOne(wanted));
};
export default handler;
`
	u := operandRecord(t, handler, nil)
	fields, self := 0, 0
	for _, e := range u.Context {
		if e.Kind != "referenced_definition" {
			continue
		}
		if strings.Contains(e.Text, "const FIELDS") {
			fields++
		}
		if strings.Contains(e.Text, "export const handler") {
			self++
		}
	}
	if fields != 1 || self != 0 {
		t.Errorf("referenced definitions: FIELDS %d, handler %d", fields, self)
	}
}
