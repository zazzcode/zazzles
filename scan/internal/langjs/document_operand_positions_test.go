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

// positionLines renders each entry as "source text: slot/position [key path] reason".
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
		out = append(out, fmt.Sprintf("%s: %s/%s %s%s", u.Dependencies[p.Dependency].Source.Text, slot, p.Position, path, reason))
	}
	slices.Sort(out)
	return slices.Compact(out)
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
		{"inline field value", "c.find({ k: req.body.k })", []string{"req.body.k: filter/field_value [k]"}},
		{"destructured field value", "const { k } = req.body; c.find({ k })", []string{"req.body: filter/field_value [k]"}},
		{"inline operator value", "c.find({ k: { $eq: req.body.k } })", []string{"req.body.k: filter/operator_value [k $eq]"}},
		{"inline whole filter", "c.find(req.body)", []string{"req.body: filter/whole []"}},
		{"variable whole filter", "const q = req.body; c.find(q)", []string{"req.body: filter/whole []"}},
		{"variable object literal", "const f = { k: req.body.k }; c.find(f)", []string{"req.body.k: filter/unknown null argument_not_literal"}},
		{"inline computed key", "c.find({ [req.query.f]: 1 })", []string{"req.query.f: filter/key [[computed]]"}},
		{"variable where text", `const w = req.body.w; c.find({ $where: "this.a == '" + w + "'" })`, []string{"req.body.w: filter/code_text [$where]"}},
		{"inline regex", "c.find({ k: { $regex: req.query.q } })", []string{"req.query.q: filter/pattern [k $regex]"}},
		{"variable RegExp", "const q = req.query.q; c.find({ k: new RegExp(q) })", []string{"req.query.q: filter/pattern [k]"}},
		{"inline expression", "c.aggregate([{ $match: { $expr: { $eq: ['$k', req.body.k] } } }])", []string{"req.body.k: pipeline/expression [0 $match $expr $eq 1]"}},
		{"inline literal", "c.aggregate([{ $match: { $expr: { $eq: ['$k', { $literal: req.body.k }] } } }])", []string{"req.body.k: pipeline/literal [0 $match $expr $eq 1 $literal]"}},
		{"variable set operand", "const u = req.body; c.updateOne({ _id: 1 }, { $set: u })", []string{"req.body: update/keys_and_values [$set]"}},
		{"inline whole document", "c.insertOne(req.body)", []string{"req.body: document/whole []"}},
		{"inline distinct field", "c.distinct(req.query.f)", []string{"req.query.f: field/field_name []"}},
		{"same value in two arguments", "const v = req.body.v; c.updateOne({ _id: v }, { $set: { owner: v } })",
			[]string{"req.body.v: filter/field_value [_id]", "req.body.v: update/field_value [$set owner]"}},
		// Renamed copies of the rows above give the same result.
		{"renamed destructured", "const { zq } = req.body; c.find({ zq })", []string{"req.body: filter/field_value [zq]"}},
		{"renamed whole", "const other = req.body; c.find(other)", []string{"req.body: filter/whole []"}},
		{"renamed where text", `const text = req.body.w; c.find({ $where: "this.a == '" + text + "'" })`, []string{"req.body.w: filter/code_text [$where]"}},
		{"renamed set operand", "const patch = req.body; c.updateOne({ _id: 1 }, { $set: patch })", []string{"req.body: update/keys_and_values [$set]"}},
		// A computed-key pair whose value holds an identifier.
		{"computed key or value", "const { a: v } = req.body; const name = 'n'; c.find({ [name]: v })", []string{"req.body: filter/unknown null key_or_value_ambiguous"}},
		// Attacks: each must stay unknown or keep its literal position.
		{"two dependencies in one argument", "c.find({ a: req.body.a, b: { $ne: req.query.b } })",
			[]string{"req.body.a: filter/field_value [a]", "req.query.b: filter/operator_value [b $ne]"}},
		{"logical arrays", "c.find({ $or: [{ a: req.body.a }, { b: { $in: [req.body.b] } }] })",
			[]string{"req.body.a: filter/field_value [$or 0 a]", "req.body.b: filter/operator_value [$or 1 b $in 0]"}},
		{"spread", "c.find({ ...req.body })", []string{"req.body: filter/keys_and_values []"}},
		{"spread replaces update", "c.updateOne({ _id: 1 }, { ...req.body })", []string{"req.body: update/keys_and_values []"}},
		{"conditional", "c.find({ k: cond ? req.body.a : req.body.b })", []string{"req.body.a: filter/field_value [k]", "req.body.b: filter/field_value [k]"}},
		{"template literal", "c.find({ k: `${req.body.k}` })", []string{"req.body.k: filter/field_value [k]"}},
		{"optional chaining", "c.find({ k: req.body?.k })", []string{"req.body?.k: filter/field_value [k]"}},
		{"type casts", "c.find({ k: req.body.k as string, j: req.body.j! })", []string{"req.body.j: filter/field_value [j]", "req.body.k: filter/field_value [k]"}},
		{"conversion", "c.find({ k: { $eq: String(req.body.k) } })", []string{"req.body.k: filter/operator_value [k $eq]"}},
		{"options object", "c.find({ k: 1 }, { limit: Number(req.query.n) })", []string{"req.query.n: options/field_value [limit]"}},
		{"argument without slot", "c.find({ a: 1 }, opts, req.body.x)", []string{"req.body.x: null/unknown null slot_unknown"}},
		{"update pipeline", "c.updateOne({ _id: 1 }, [{ $set: { a: req.body.a } }])", []string{"req.body.a: update/expression [0 $set a]"}},
		{"several pipeline stages", "c.aggregate([{ $match: { a: req.body.a } }, { $project: { x: req.body.x } }])",
			[]string{"req.body.a: pipeline/field_value [0 $match a]", "req.body.x: pipeline/expression [1 $project x]"}},
		{"function body", "c.aggregate([{ $addFields: { x: { $function: { body: req.body.f, args: [], lang: 'js' } } } }])",
			[]string{"req.body.f: pipeline/code_text [0 $addFields x $function body]"}},
		{"function arguments", "c.aggregate([{ $match: { $expr: { $function: { body: 'f', args: [req.body.a], lang: 'js' } } } }])",
			[]string{"req.body.a: pipeline/expression [0 $match $expr $function args 0]"}},
		{"chained declarations", "const q = req.body; const r = q; c.find(r)", []string{"req.body: filter/whole []"}},
		{"awaited declaration", "const q = await req.body; c.find({ k: q })", []string{"req.body: filter/field_value [k]"}},
		{"default projection", "const { k = 'd' } = req.body; c.find({ k })", []string{"req.body: filter/field_value [k]"}},
		{"rename update", "c.updateOne({ _id: 1 }, { $rename: { a: req.body.a } })", []string{"req.body.a: update/unknown null argument_not_literal"}},
		{"unknown operator", "c.find({ k: { $exists: req.body.k } })", []string{"req.body.k: filter/unknown null argument_not_literal"}},
		{"array value", "c.find({ k: [req.body.a] })", []string{"req.body.a: filter/unknown null argument_not_literal"}},
		{"nested document", "c.find({ a: { b: req.body.b } })", []string{"req.body.b: filter/unknown null argument_not_literal"}},
		{"method call result", "c.find({ k: req.body.k.trim() })", []string{"req.body.k: filter/unknown null argument_not_literal"}},
		{"helper call result", "c.find({ k: helper(req.body.k) })", []string{"req.body.k: filter/unknown null argument_not_literal"}},
		{"nested callback", "c.find({ k: (() => req.body.k)() })", []string{"req.body.k: filter/unknown null argument_not_literal"}},
		{"member of a bound value", "const b = req.body; c.find({ k: b.k })", []string{"req.body: filter/unknown null argument_not_literal"}},
		{"reassigned variable", "let q = req.body.a; if (cond) q = 'x'; c.find({ k: q })", []string{"req.body.a: filter/unknown null argument_not_literal"}},
		{"renamed destructuring alias", "const { k: alias } = req.body; c.find({ alias })", []string{"req.body: null/unknown null slot_unknown"}},
		{"shadowed RegExp", "const RegExp = (x) => x; c.find({ k: new RegExp(req.query.q) })", []string{"req.query.q: filter/unknown null argument_not_literal"}},
		{"shadowed String", "const String = (x) => ({ $ne: x }); c.find({ k: String(req.body.k) })", []string{"req.body.k: filter/unknown null argument_not_literal"}},
		{"conditional whole argument", "c.find(cond ? req.body : {})", []string{"req.body: filter/unknown null argument_not_literal"}},
		{"left of and", "c.find({ k: req.body.k && 'x' })", []string{"req.body.k: filter/unknown null argument_not_literal"}},
		{"right of and", "c.find({ k: cond && req.body.k })", []string{"req.body.k: filter/field_value [k]"}},
		{"spread arguments", "c.find(...req.body.args)", []string{"req.body.args: null/unknown null slot_unknown"}},
		{"comparison result", "c.find({ k: req.body.k === 'a' })", []string{"req.body.k: filter/unknown null argument_not_literal"}},
		{"sequence", "c.find({ k: (f(), req.body.k) })", []string{"req.body.k: filter/unknown null argument_not_literal"}},
		{"computed key in update", "c.updateOne({ _id: 1 }, { $set: { [req.body.f]: 1 } })", []string{"req.body.f: update/key [$set [computed]]"}},
		{"where under and", `c.find({ $and: [{ $where: "this.a == '" + req.body.w + "'" }] })`, []string{"req.body.w: filter/code_text [$and 0 $where]"}},
		{"literal under expr", "c.find({ $expr: { $eq: ['$a', { $literal: req.body.a }] } })", []string{"req.body.a: filter/literal [$expr $eq 1 $literal]"}},
		{"accumulator arguments", "c.aggregate([{ $group: { _id: 1, x: { $accumulator: { init: 'f', accumulateArgs: [req.body.a], accumulate: 'g', merge: 'h', lang: 'js' } } } }])",
			[]string{"req.body.a: pipeline/expression [0 $group x $accumulator accumulateArgs 0]"}},
		{"accumulator code", "c.aggregate([{ $group: { _id: 1, x: { $accumulator: { init: req.body.f, accumulate: 'g', merge: 'h', lang: 'js' } } } }])",
			[]string{"req.body.f: pipeline/code_text [0 $group x $accumulator init]"}},
		{"optional call", "c?.find({ k: req.body.k })", []string{"req.body.k: filter/field_value [k]"}},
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
			if strings.HasPrefix(line, "req.body.k:") && line != "req.body.k: null/unknown null slot_unknown" {
				t.Errorf("%s: request value attributed to the inner binding: %q", body, got)
			}
		}
		if !slices.Contains(got, "req.body.j: filter/field_value [j]") {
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
			"await repo.find({ k: req.body.k })", []string{"req.body.k: filter/unknown null argument_not_literal"}},
		{"method parameter as a field value", "class Repo {\n  constructor() { this.items = db.collection('items') }\n  find(v) { return this.items.findOne({ k: v }) }\n}\nconst repo = new Repo()\n",
			"await repo.find(req.body.k)", []string{"req.body.k: filter/unknown null argument_not_literal"}},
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
