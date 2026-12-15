package langjs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// positionRecord analyzes one Express handler `(req, res) => { … }` whose
// body starts with `const c = db.collection('items')` and returns the native
// document operation recorded for it, or false when there is none.
func positionRecord(t *testing.T, body string) (analysis.CandidateUse, bool) {
	t.Helper()
	return positionRecordWith(t, "", body)
}

// positionRecordWith adds module-level declarations before the route.
func positionRecordWith(t *testing.T, prelude, body string) (analysis.CandidateUse, bool) {
	t.Helper()
	head := "import express from 'express'\nimport { MongoClient } from 'mongodb'\n" +
		"const db = new MongoClient('mongodb://x').db('d')\nconst app = express()\napp.use(express.json())\n" + prelude
	root := t.TempDir()
	writeSource(t, root, "package.json", `{"type":"module","dependencies":{"express":"5.1.0","mongodb":"7.0.0"}}`)
	writeSource(t, root, "app.ts", head+"app.post('/r', async (req, res) => {\n  const c = db.collection('items')\n  "+body+"\n  res.json({})\n})\napp.listen(3000)\n")
	r, err := Analyze(root, "app.ts")
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range r.Uses {
		if u.Kind == "nosql_query_candidate" && u.APIModel != nil && u.APIModel.ID == analysispacks.MongoDBDocumentContract {
			return u, true
		}
	}
	return analysis.CandidateUse{}, false
}

// positionLines renders each entry as "dependency index source text:
// slot/position [key path] reason", one line per entry.
func positionLines(u analysis.CandidateUse) []string {
	var out []string
	for _, p := range u.OperandPositions {
		slot, reason := "null", ""
		if p.Slot != nil {
			slot = *p.Slot
		}
		if p.Reason != nil {
			reason = " " + *p.Reason
		}
		path := "null"
		if p.KeyPath != nil {
			path = "[" + strings.Join(p.KeyPath, " ") + "]"
		}
		out = append(out, fmt.Sprintf("%d %s: %s/%s %s%s", p.Dependency, u.Dependencies[p.Dependency].Source.Text, slot, p.Position, path, reason))
	}
	slices.Sort(out)
	return out
}

// TestDocumentOperandPositions states where each dependency lands in a native
// document operation. Every row is a shape the walk positively recognizes, or
// a shape it must leave unknown with the stated reason.
func TestDocumentOperandPositions(t *testing.T) {
	cases := []struct {
		name, body string
		want       []string
	}{
		// Each recognized shape, inline and through a declaration.
		{"inline field value", "c.find({ k: req.body.k })", []string{"0 req.body.k: filter/field_value [k]"}},
		{"destructured field value", "const { k } = req.body; c.find({ k })", []string{"0 req.body: filter/field_value [k]"}},
		{"inline operator value", "c.find({ k: { $eq: req.body.k } })", []string{"0 req.body.k: filter/operator_value [k $eq]"}},
		{"inline whole filter", "c.find(req.body)", []string{"0 req.body: filter/whole []"}},
		{"variable whole filter", "const q = req.body; c.find(q)", []string{"0 req.body: filter/whole []"}},
		{"variable object literal", "const f = { k: req.body.k }; c.find(f)", []string{"0 req.body.k: filter/unknown null argument_not_literal"}},
		{"inline computed key", "c.find({ [req.query.f]: 1 })", []string{"0 req.query.f: filter/key [[computed]]"}},
		{"variable where text", `const w = req.body.w; c.find({ $where: "this.a == '" + w + "'" })`, []string{"0 req.body.w: filter/code_text [$where]"}},
		{"inline regex", "c.find({ k: { $regex: req.query.q } })", []string{"0 req.query.q: filter/pattern [k $regex]"}},
		{"variable RegExp", "const q = req.query.q; c.find({ k: new RegExp(q) })", []string{"0 req.query.q: filter/pattern [k]"}},
		{"inline expression", "c.aggregate([{ $match: { $expr: { $eq: ['$k', req.body.k] } } }])", []string{"0 req.body.k: pipeline/expression [0 $match $expr $eq 1]"}},
		{"inline literal", "c.aggregate([{ $match: { $expr: { $eq: ['$k', { $literal: req.body.k }] } } }])", []string{"0 req.body.k: pipeline/literal [0 $match $expr $eq 1 $literal]"}},
		{"variable set operand", "const u = req.body; c.updateOne({ _id: 1 }, { $set: u })", []string{"0 req.body: update/keys_and_values [$set]"}},
		{"inline whole document", "c.insertOne(req.body)", []string{"0 req.body: document/whole []"}},
		{"inline distinct field", "c.distinct(req.query.f)", []string{"0 req.query.f: field/field_name []"}},
		{"same value in two arguments", "const v = req.body.v; c.updateOne({ _id: v }, { $set: { owner: v } })",
			[]string{"0 req.body.v: filter/field_value [_id]", "1 req.body.v: update/field_value [$set owner]"}},
		// Renamed copies of the rows above give the same result.
		{"renamed destructured", "const { zq } = req.body; c.find({ zq })", []string{"0 req.body: filter/field_value [zq]"}},
		{"renamed whole", "const other = req.body; c.find(other)", []string{"0 req.body: filter/whole []"}},
		{"renamed where text", `const text = req.body.w; c.find({ $where: "this.a == '" + text + "'" })`, []string{"0 req.body.w: filter/code_text [$where]"}},
		{"renamed set operand", "const patch = req.body; c.updateOne({ _id: 1 }, { $set: patch })", []string{"0 req.body: update/keys_and_values [$set]"}},
		// A computed-key pair whose value holds an identifier.
		{"computed key or value", "let v = req.body.v; if (cond) v = 'x'; const name = 'n'; c.find({ [name]: v })", []string{"0 req.body.v: filter/unknown null key_or_value_ambiguous"}},
		{"value under a computed key", "const { a: v } = req.body; const name = 'n'; c.find({ [name]: v })", []string{"0 req.body: filter/unknown null argument_not_literal"}},
		// Attacks: each must stay unknown or keep its literal position.
		{"two dependencies in one argument", "c.find({ a: req.body.a, b: { $ne: req.query.b } })",
			[]string{"0 req.body.a: filter/field_value [a]", "1 req.query.b: filter/operator_value [b $ne]"}},
		{"logical arrays", "c.find({ $or: [{ a: req.body.a }, { b: { $in: [req.body.b] } }] })",
			[]string{"0 req.body.a: filter/field_value [$or 0 a]", "1 req.body.b: filter/operator_value [$or 1 b $in 0]"}},
		{"spread", "c.find({ ...req.body })", []string{"0 req.body: filter/keys_and_values []"}},
		{"spread replaces update", "c.updateOne({ _id: 1 }, { ...req.body })", []string{"0 req.body: update/keys_and_values []"}},
		{"conditional", "c.find({ k: cond ? req.body.a : req.body.b })", []string{"0 req.body.a: filter/field_value [k]", "1 req.body.b: filter/field_value [k]"}},
		{"template literal", "c.find({ k: `${req.body.k}` })", []string{"0 req.body.k: filter/field_value [k]"}},
		{"optional chaining", "c.find({ k: req.body?.k })", []string{"0 req.body?.k: filter/field_value [k]"}},
		{"type casts", "c.find({ k: req.body.k as string, j: req.body.j! })", []string{"0 req.body.k: filter/field_value [k]", "1 req.body.j: filter/field_value [j]"}},
		{"conversion", "c.find({ k: { $eq: String(req.body.k) } })", []string{"0 req.body.k: filter/operator_value [k $eq]"}},
		{"options object", "c.find({ k: 1 }, { limit: Number(req.query.n) })", []string{"0 req.query.n: options/field_value [limit]"}},
		{"argument without slot", "c.find({ a: 1 }, opts, req.body.x)", []string{"0 req.body.x: null/unknown null slot_unknown"}},
		{"update pipeline", "c.updateOne({ _id: 1 }, [{ $set: { a: req.body.a } }])", []string{"0 req.body.a: update/expression [0 $set a]"}},
		{"several pipeline stages", "c.aggregate([{ $match: { a: req.body.a } }, { $project: { x: req.body.x } }])",
			[]string{"0 req.body.a: pipeline/field_value [0 $match a]", "1 req.body.x: pipeline/expression [1 $project x]"}},
		{"function body", "c.aggregate([{ $addFields: { x: { $function: { body: req.body.f, args: [], lang: 'js' } } } }])",
			[]string{"0 req.body.f: pipeline/code_text [0 $addFields x $function body]"}},
		{"function arguments", "c.aggregate([{ $match: { $expr: { $function: { body: 'f', args: [req.body.a], lang: 'js' } } } }])",
			[]string{"0 req.body.a: pipeline/expression [0 $match $expr $function args 0]"}},
		{"chained declarations", "const q = req.body; const r = q; c.find(r)", []string{"0 req.body: filter/whole []"}},
		{"awaited declaration", "const q = await req.body; c.find({ k: q })", []string{"0 req.body: filter/field_value [k]"}},
		{"default projection", "const { k = 'd' } = req.body; c.find({ k })", []string{"0 req.body: filter/field_value [k]"}},
		{"rename update", "c.updateOne({ _id: 1 }, { $rename: { a: req.body.a } })", []string{"0 req.body.a: update/unknown null argument_not_literal"}},
		{"unknown operator", "c.find({ k: { $exists: req.body.k } })", []string{"0 req.body.k: filter/unknown null argument_not_literal"}},
		{"array value", "c.find({ k: [req.body.a] })", []string{"0 req.body.a: filter/unknown null argument_not_literal"}},
		{"nested document", "c.find({ a: { b: req.body.b } })", []string{"0 req.body.b: filter/unknown null argument_not_literal"}},
		{"method call result", "c.find({ k: req.body.k.trim() })", []string{"0 req.body.k: filter/unknown null argument_not_literal"}},
		{"helper call result", "c.find({ k: helper(req.body.k) })", []string{"0 req.body.k: filter/unknown null argument_not_literal"}},
		{"nested callback", "c.find({ k: (() => req.body.k)() })", []string{"0 req.body.k: filter/unknown null argument_not_literal"}},
		{"member of a bound value", "const b = req.body; c.find({ k: b.k })", []string{"0 req.body: filter/field_value [k]"}},
		{"reassigned variable", "let q = req.body.a; if (cond) q = 'x'; c.find({ k: q })", []string{"0 req.body.a: filter/unknown null argument_not_literal"}},
		{"renamed destructuring alias", "const { k: alias } = req.body; c.find({ alias })", []string{"0 req.body: filter/field_value [alias]"}},
		{"shadowed RegExp", "const RegExp = (x) => x; c.find({ k: new RegExp(req.query.q) })", []string{"0 req.query.q: filter/unknown null argument_not_literal"}},
		{"shadowed String", "const String = (x) => ({ $ne: x }); c.find({ k: String(req.body.k) })", []string{"0 req.body.k: filter/unknown null argument_not_literal"}},
		{"conditional whole argument", "c.find(cond ? req.body : {})", []string{"0 req.body: filter/unknown null argument_not_literal"}},
		{"left of and", "c.find({ k: req.body.k && 'x' })", []string{"0 req.body.k: filter/unknown null argument_not_literal"}},
		{"right of and", "c.find({ k: cond && req.body.k })", []string{"0 req.body.k: filter/field_value [k]"}},
		{"spread arguments", "c.find(...req.body.args)", []string{"0 req.body.args: null/unknown null slot_unknown"}},
		{"comparison result", "c.find({ k: req.body.k === 'a' })", []string{"0 req.body.k: filter/unknown null argument_not_literal"}},
		{"sequence", "c.find({ k: (f(), req.body.k) })", []string{"0 req.body.k: filter/unknown null argument_not_literal"}},
		{"computed key in update", "c.updateOne({ _id: 1 }, { $set: { [req.body.f]: 1 } })", []string{"0 req.body.f: update/key [$set [computed]]"}},
		{"where under and", `c.find({ $and: [{ $where: "this.a == '" + req.body.w + "'" }] })`, []string{"0 req.body.w: filter/code_text [$and 0 $where]"}},
		{"literal under expr", "c.find({ $expr: { $eq: ['$a', { $literal: req.body.a }] } })", []string{"0 req.body.a: filter/literal [$expr $eq 1 $literal]"}},
		{"accumulator arguments", "c.aggregate([{ $group: { _id: 1, x: { $accumulator: { init: 'f', accumulateArgs: [req.body.a], accumulate: 'g', merge: 'h', lang: 'js' } } } }])",
			[]string{"0 req.body.a: pipeline/expression [0 $group x $accumulator accumulateArgs 0]"}},
		{"accumulator code", "c.aggregate([{ $group: { _id: 1, x: { $accumulator: { init: req.body.f, accumulate: 'g', merge: 'h', lang: 'js' } } } }])",
			[]string{"0 req.body.f: pipeline/code_text [0 $group x $accumulator init]"}},
		{"optional call", "c?.find({ k: req.body.k })", []string{"0 req.body.k: filter/field_value [k]"}},
		{"where function", "c.find({ $where: function () { return this.a == req.body.a } })", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u, ok := positionRecord(t, c.body)
			if !ok {
				t.Fatal("no document operation recorded")
			}
			if got := positionLines(u); !slices.Equal(got, c.want) {
				t.Errorf("positions\n got  %q\n want %q", got, c.want)
			}
		})
	}
}

// TestDocumentOperandPositionsLexical: a handler value and an inner-scope
// binding of the same name. The call uses the inner binding, so no entry
// locates the request dependency, even where the flow carried it by name.
func TestDocumentOperandPositionsLexical(t *testing.T) {
	for _, body := range []string{
		"const k = req.body.k; for (const k of ['a']) { c.find({ k, j: req.body.j }) }",
		"const k = req.body.k; try { f() } catch (k) { c.find({ k, j: req.body.j }) }",
		"const k = req.body.k; if (cond) { let k = 'x'; c.find({ k, j: req.body.j }) }",
	} {
		u, ok := positionRecord(t, body)
		if !ok {
			t.Fatalf("%s: no document operation recorded", body)
		}
		got := positionLines(u)
		for _, line := range got {
			if strings.Contains(line, " req.body.k:") && !strings.HasSuffix(line, ": null/unknown null slot_unknown") {
				t.Errorf("%s: request value attributed to the inner binding: %q", body, got)
			}
		}
		if !slices.ContainsFunc(got, func(line string) bool { return strings.HasSuffix(line, " req.body.j: filter/field_value [j]") }) {
			t.Errorf("%s: sibling dependency lost: %q", body, got)
		}
	}
}

// TestDocumentOperandPositionsHelpers: an operation inside a helper reads its
// argument through a parameter, whose value the walk does not read.
func TestDocumentOperandPositionsHelpers(t *testing.T) {
	for _, tc := range []struct {
		name, prelude, body string
		want                []string
	}{
		{"method parameter as the filter", "class Repo {\n  constructor() { this.items = db.collection('items') }\n  find(f) { return this.items.findOne(f) }\n}\nconst repo = new Repo()\n",
			"await repo.find({ k: req.body.k })", []string{"0 req.body.k: filter/unknown null argument_not_literal"}},
		{"method parameter as a field value", "class Repo {\n  constructor() { this.items = db.collection('items') }\n  find(v) { return this.items.findOne({ k: v }) }\n}\nconst repo = new Repo()\n",
			"await repo.find(req.body.k)", []string{"0 req.body.k: filter/unknown null argument_not_literal"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, ok := positionRecordWith(t, tc.prelude, tc.body)
			if !ok {
				t.Fatal("no document operation recorded")
			}
			if got := positionLines(u); !slices.Equal(got, tc.want) {
				t.Errorf("positions\n got  %q\n want %q", got, tc.want)
			}
		})
	}
}

// positionRecordNext analyzes one Next.js App Router POST handler `(req) =>`
// over an imported native collection `items`.
func positionRecordNext(t *testing.T, body string) (analysis.CandidateUse, bool) {
	t.Helper()
	root := nextRepo(t, map[string]string{"lib/client.js": operandClient,
		"app/api/r/route.js": "import { items } from '../../../lib/client.js';\nexport async function POST(req) {\n  " + body + "\n  return Response.json({})\n}\n"})
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range r.Uses {
		if u.Kind == "nosql_query_candidate" && u.APIModel != nil && u.APIModel.ID == analysispacks.MongoDBDocumentContract {
			return u, true
		}
	}
	return analysis.CandidateUse{}, false
}

// TestDocumentOperandPositionsMembers: several fields read from one bound
// request object each keep the slot and position of their own field, by
// dependency index; a whole-object use belongs only to the object's own
// dependency; a spread of a literal object classifies the keys it adds.
func TestDocumentOperandPositionsMembers(t *testing.T) {
	express := []struct {
		name, body string
		want       []string
	}{
		{"two members over two arguments", "const b = req.body; c.updateOne({ _id: b.id }, { $set: { name: b.name } })",
			[]string{"0 req.body: filter/field_value [_id]", "1 req.body: update/field_value [$set name]"}},
		{"renamed two members over two arguments", "const payload = req.body; c.updateOne({ _id: payload.id }, { $set: { name: payload.name } })",
			[]string{"0 req.body: filter/field_value [_id]", "1 req.body: update/field_value [$set name]"}},
		{"three members over two arguments", "const b = req.body; c.updateOne({ _id: b.id, k: b.k }, { $set: { name: b.name } })",
			[]string{"0 req.body: filter/field_value [_id]", "1 req.body: filter/field_value [k]", "2 req.body: update/field_value [$set name]"}},
		{"three members over three arguments", "const b = req.body; c.findOneAndUpdate({ _id: b.id }, { $set: { name: b.name } }, { upsert: b.up })",
			[]string{"0 req.body: filter/field_value [_id]", "1 req.body: update/field_value [$set name]", "2 req.body: options/field_value [upsert]"}},
		{"member and spread of the object", "const b = req.body; c.updateOne({ _id: b.id }, { $set: { ...b } })",
			[]string{"0 req.body: filter/field_value [_id]", "1 req.body: update/keys_and_values [$set]"}},
		{"member and the object as a value", "const b = req.body; c.insertOne({ owner: b.owner, doc: b })",
			[]string{"0 req.body: document/field_value [owner]", "1 req.body: document/field_value [doc]"}},
		{"member and the object as an argument", "const b = req.body; c.updateOne({ _id: b.id }, b)",
			[]string{"0 req.body: filter/field_value [_id]", "1 req.body: update/whole []"}},
		{"nested members", "const b = req.body; c.find({ x: b.a.x, y: b.a.y })",
			[]string{"0 req.body: filter/field_value [x]", "1 req.body: filter/field_value [y]"}},
		{"computed member", "const b = req.body; c.find({ x: b['k'] })", []string{"0 req.body: filter/unknown null argument_not_literal"}},
		{"member copied to a local first", "const b = req.body; const k = b.k; c.find({ k, j: b.j })",
			[]string{"0 req.body: filter/field_value [k]", "1 req.body: filter/field_value [j]"}},
		{"member used twice", "const b = req.body; c.find({ a: b.k, x: { $ne: b.k } })",
			[]string{"0 req.body: filter/field_value [a]", "1 req.body: filter/operator_value [x $ne]"}},
		{"destructured nested object", "const { a } = req.body; c.find({ x: a.x, y: a.y })",
			[]string{"0 req.body: filter/field_value [x]", "1 req.body: filter/field_value [y]"}},
		{"conditional spread of a field", "const status = req.body.status; c.find({ ...(status && { status }) })",
			[]string{"0 req.body.status: filter/field_value [status]", "0 req.body.status: filter/unknown null argument_not_literal"}},
		{"conditional spread of an operator", "const q = req.query.q; c.find({ ...(q ? { name: { $eq: q } } : {}) })",
			[]string{"0 req.query.q: filter/operator_value [name $eq]"}},
		{"conditional spread in an update", "const t = req.body.t; c.updateOne({ _id: 1 }, { $set: { ...(t !== undefined && { title: t }) } })",
			[]string{"0 req.body.t: update/unknown null argument_not_literal", "1 req.body.t: update/field_value [$set title]"}},
	}
	for _, c := range express {
		t.Run(c.name, func(t *testing.T) {
			u, ok := positionRecord(t, c.body)
			if !ok {
				t.Fatal("no document operation recorded")
			}
			if got := positionLines(u); !slices.Equal(got, c.want) {
				t.Errorf("positions\n got  %q\n want %q", got, c.want)
			}
		})
	}
	next := []struct {
		name, body string
		want       []string
	}{
		{"JSON body members over two arguments", "const body = await req.json(); await items.updateOne({ _id: body.id }, { $set: { name: body.name } })",
			[]string{"0 req.json(): filter/field_value [_id]", "1 req.json(): update/field_value [$set name]"}},
		{"renamed JSON body members", "const input = await req.json(); await items.updateOne({ _id: input.id }, { $set: { name: input.name } })",
			[]string{"0 req.json(): filter/field_value [_id]", "1 req.json(): update/field_value [$set name]"}},
		{"destructured JSON body", "const { id, name } = await req.json(); await items.updateOne({ _id: id }, { $set: { name } })",
			[]string{"0 req.json(): filter/field_value [_id]", "1 req.json(): update/field_value [$set name]"}},
		{"three JSON body members over three arguments", "const body = await req.json(); await items.findOneAndUpdate({ _id: body.id }, { $set: { name: body.name } }, { upsert: body.up })",
			[]string{"0 req.json(): filter/field_value [_id]", "1 req.json(): update/field_value [$set name]", "2 req.json(): options/field_value [upsert]"}},
		{"whole JSON body", "const body = await req.json(); await items.find(body)", []string{"0 req.json(): filter/whole []"}},
		{"search parameter", "const q = req.nextUrl.searchParams.get('q'); await items.find({ q })",
			[]string{"0 req.nextUrl.searchParams.get('q'): filter/field_value [q]"}},
		{"search parameter from a URL", "const { searchParams } = new URL(req.url); const q = searchParams.get('q'); await items.find({ q })",
			[]string{"0 searchParams: filter/field_value [q]"}},
	}
	for _, c := range next {
		t.Run("next "+c.name, func(t *testing.T) {
			u, ok := positionRecordNext(t, c.body)
			if !ok {
				t.Fatal("no document operation recorded")
			}
			if got := positionLines(u); !slices.Equal(got, c.want) {
				t.Errorf("positions\n got  %q\n want %q", got, c.want)
			}
		})
	}
}

// TestDocumentOperandPositionsSearchBound: an argument whose reference search
// stops at its bound gives walk_limit, with the slot kept.
func TestDocumentOperandPositionsSearchBound(t *testing.T) {
	list := strings.TrimSuffix(strings.Repeat("1, ", 300), ", ")
	u, ok := positionRecord(t, "c.find({ a: { $in: ["+list+"] }, k: req.body.k })")
	if !ok {
		t.Fatal("no document operation recorded")
	}
	if got, want := positionLines(u), []string{"0 req.body.k: filter/unknown null walk_limit"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	u, _ = positionRecord(t, "c.find({ a: { $in: [1, 2] }, k: req.body.k })")
	if got, want := positionLines(u), []string{"0 req.body.k: filter/field_value [k]"}; !slices.Equal(got, want) {
		t.Errorf("control: got %q, want %q", got, want)
	}
}

// TestDocumentOperandPositionsChains: a dependency's occurrence is where its
// own chain enters the call. A name declared by an earlier step of the chain
// belongs to the dependency that stops there, and a name another dependency
// with the same chain reads in its own read is that dependency's.
func TestDocumentOperandPositionsChains(t *testing.T) {
	const objectID = "const ObjectId = (x) => x\n  "
	shapes := []struct {
		name, body string
		want       []string
	}{
		{"converted copy beside the object", "const b = BODY; const _id = new ObjectId(b.id); c.updateOne({ _id }, { $set: b })",
			[]string{"0 SRC: filter/unknown null argument_not_literal", "1 SRC: update/keys_and_values [$set]"}},
		{"destructured copy beside the object", "const b = BODY; const { id } = b; c.updateOne({ id }, { $set: b })",
			[]string{"0 SRC: filter/field_value [id]", "1 SRC: update/keys_and_values [$set]"}},
		{"member copy beside the replacement", "const b = BODY; const id = b.id; c.replaceOne({ id }, b)",
			[]string{"0 SRC: filter/field_value [id]", "1 SRC: document/whole []"}},
		{"derived value beside a spread document", "const b = BODY; const slug = f(b.title); c.insertOne({ ...b, slug })",
			[]string{"0 SRC: document/keys_and_values []", "1 SRC: document/unknown null argument_not_literal"}},
		{"derived value beside a spread update", "const b = BODY; const slug = f(b.title); c.updateOne({ _id: b.id }, { $set: { ...b, slug } })",
			[]string{"0 SRC: filter/field_value [_id]", "1 SRC: update/keys_and_values [$set]", "2 SRC: update/unknown null argument_not_literal"}},
		{"converted field beside the field", "const { id } = BODY; const _id = new ObjectId(id); c.updateOne({ _id }, { $set: { id } })",
			[]string{"0 SRC: filter/unknown null argument_not_literal", "1 SRC: update/field_value [$set id]"}},
		{"one field in two arguments", "const { email, name } = BODY; c.updateOne({ email }, { $set: { email, name } })",
			[]string{"0 SRC: filter/field_value [email]", "1 SRC: update/field_value [$set email]", "2 SRC: update/field_value [$set name]"}},
		{"renamed one field in two arguments", "const { mail, label } = BODY; c.updateOne({ mail }, { $set: { mail, label } })",
			[]string{"0 SRC: filter/field_value [mail]", "1 SRC: update/field_value [$set mail]", "2 SRC: update/field_value [$set label]"}},
		{"three-step chain", "const b = BODY; const p = b; const q = p; c.updateOne({ _id: q.id }, { $set: q })",
			[]string{"0 SRC: filter/field_value [_id]", "1 SRC: update/keys_and_values [$set]"}},
		{"three-step member chain", "const b = BODY; const id = b.id; const k = id; c.updateOne({ k }, { $set: b })",
			[]string{"0 SRC: filter/field_value [k]", "1 SRC: update/keys_and_values [$set]"}},
		{"shared chain but the last step", "const b = BODY; const a = b.a; const x = a.x; const y = a.y; c.updateOne({ x }, { $set: { y } })",
			[]string{"0 SRC: filter/field_value [x]", "1 SRC: update/field_value [$set y]"}},
		{"object rebuilt with a spread", "const b = BODY; const doc = { ...b, at: 1 }; c.updateOne({ _id: b.id }, { $set: doc })",
			[]string{"0 SRC: filter/field_value [_id]", "1 SRC: update/unknown null argument_not_literal"}},
		{"same object in three arguments", "const b = BODY; c.findOneAndUpdate(b, b, { ...b })",
			[]string{"0 SRC: filter/whole []", "0 SRC: options/keys_and_values []", "0 SRC: update/whole []"}},
	}
	for _, s := range shapes {
		for _, framework := range []struct{ name, body, src string }{{"express", "req.body", "req.body"}, {"next", "await req.json()", "req.json()"}} {
			t.Run(framework.name+" "+s.name, func(t *testing.T) {
				body := objectID + strings.ReplaceAll(s.body, "BODY", framework.body)
				var u analysis.CandidateUse
				var ok bool
				if framework.name == "express" {
					u, ok = positionRecord(t, body)
				} else {
					u, ok = positionRecordNext(t, strings.ReplaceAll(body, " c.", " await items."))
				}
				if !ok {
					t.Fatal("no document operation recorded")
				}
				var want []string
				for _, line := range s.want {
					want = append(want, strings.Replace(line, "SRC", framework.src, 1))
				}
				if got := positionLines(u); !slices.Equal(got, want) {
					t.Errorf("positions\n got  %q\n want %q", got, want)
				}
			})
		}
	}
	// A value that returns to an earlier name: the variable is reassigned.
	u, _ := positionRecord(t, "let x = req.body.a; const y = x; x = y; c.find({ x })")
	if got, want := positionLines(u), []string{"0 req.body.a: null/unknown null slot_unknown"}; !slices.Equal(got, want) {
		t.Errorf("returned value: got %q, want %q", got, want)
	}
	// Helpers one and two levels down keep each dependency's own slot.
	const helpers = "const ObjectId = (x) => x\nfunction save(c, b) {\n  const _id = new ObjectId(b.id)\n  return c.updateOne({ _id }, { $set: b })\n}\n" +
		"function outer(c, b) {\n  return save(c, b)\n}\n"
	for _, call := range []string{"await save(c, req.body)", "await outer(c, req.body)"} {
		u, ok := positionRecordWith(t, helpers, call)
		if !ok {
			t.Fatalf("%s: no document operation recorded", call)
		}
		want := []string{"0 req.body: filter/unknown null argument_not_literal", "1 req.body: update/unknown null argument_not_literal"}
		if got := positionLines(u); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", call, got, want)
		}
	}
}
