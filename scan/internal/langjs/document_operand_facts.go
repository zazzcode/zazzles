package langjs

import (
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Operand facts of a database package operation.
//
// The decision model that judges these records reads the request in one pass.
// In a judged baseline its remaining misses were steps it did not take on
// source it had: a check that answers the request and does not stop it, a check
// of a converted copy of a value, a sibling value that no check limits, a string
// in an aggregation expression, a catch that keeps the raw value, and a value
// that is the unconverted result of JSON.parse. Each step is a syntax fact the
// scanner can check. A fact names the code it is about and says what the code
// does; it never says whether the call is safe. A record with no such code gets
// no fact, so its request is unchanged.

const (
	maxOperandFacts    = 6
	maxOperandFactCode = 160
)

func (s *moduleSet) documentOperandFacts(u *analysis.CandidateUse) {
	if u.Completeness == nil || len(u.Dependencies) == 0 {
		return
	}
	var hm *sourceModule
	var body *sitter.Node
	for _, e := range u.Context {
		if e.Kind != "handler" {
			continue
		}
		if m := s.modules[e.Span.File]; m != nil {
			if n := parse.NodeAt(m.tree.RootNode(), e.Span.StartByte, e.Span.EndByte); n != nil && n.Kind() == "statement_block" {
				hm, body = m, n
			}
		}
		break
	}
	sm := s.modules[u.Sink.Span.File]
	if sm == nil {
		return
	}
	call := parse.NodeAt(sm.tree.RootNode(), u.Sink.Span.StartByte, u.Sink.Span.EndByte)
	if call == nil || call.Kind() != "call_expression" {
		return
	}
	values := s.operandValues(u, hm, body, sm, call)
	var facts []analysis.Evidence
	add := func(m *sourceModule, n *sitter.Node, text string) {
		if len(facts) >= maxOperandFacts {
			return
		}
		e := m.evidence(analysis.DocumentOperandFacts, n)
		e.ModelText = text
		for _, f := range facts {
			if f.ModelText == text {
				return
			}
		}
		facts = append(facts, e)
	}
	p := &operandProof{s: s, use: u, hm: hm, body: body, sm: sm, call: call}
	if hm != nil && body != nil {
		p.prior, p.site, p.siteCall, p.located = operandCallSite(hm, body, sm, call, u.Context)
	}
	// Facts about positions at the call hold wherever the call is.
	p.chosen = map[string]bool{}
	for _, f := range expressionPositions(sm, call, values) {
		add(sm, f.node, f.text)
		for _, v := range values {
			for _, name := range append(append([]string{}, v.names...), v.callNames...) {
				if strings.HasPrefix(f.text, "`"+name+"` (line") {
					p.choose(v)
				}
			}
		}
	}
	if len(p.prior) > 0 {
		for _, f := range p.checkFacts(values) {
			add(hm, f.node, f.text)
		}
	}
	for _, f := range p.parsedValueFacts(values) {
		add(f.m, f.node, f.text)
	}
	// Facts about what a value can be at the call, and about helpers whose
	// effect on keys the syntax shows.
	for _, f := range p.valueShapeFacts(values) {
		add(f.m, f.node, f.text)
	}
	// A value that another fact names, but whose own sentence could not be
	// stated, still gets a true sentence about where it comes from.
	for _, f := range p.provenanceFacts(values, facts) {
		add(f.m, f.node, f.text)
	}
	if len(facts) == 0 {
		return
	}
	if u.Completeness.Evidence == nil {
		u.Completeness.Evidence = map[string][]analysis.Evidence{}
	}
	u.Completeness.Evidence[analysis.DocumentOperandFacts] = facts
}

type operandFact struct {
	m    *sourceModule
	node *sitter.Node
	text string
}

// expressionStages are aggregation stages whose values are expressions.
var expressionStages = map[string]bool{"$addFields": true, "$set": true, "$project": true, "$replaceWith": true, "$replaceRoot": true, "$group": true}

// documentUpdateMethod reports whether the second argument can be a pipeline.
func documentUpdateMethod(method string) bool {
	_, ok := analysispacks.JSDocumentUpdates.Get(method)
	return ok
}

// expressionPositions finds request values that sit, in the call's own literal
// arguments, where MongoDB reads a string that begins with $ as a field path:
// inside $expr, or in an expression stage of an update or aggregation pipeline.
func expressionPositions(m *sourceModule, call *sitter.Node, values []operandValue) []operandFact {
	fn, args := call.ChildByFieldName("function"), call.ChildByFieldName("arguments")
	if fn == nil || args == nil {
		return nil
	}
	method := ""
	if fn.Kind() == "member_expression" {
		method = memberName(m, fn)
	}
	var out []operandFact
	operands := namedArgs(args)
	for ai, arg := range operands {
		pipeline := arg.Kind() == "array" && ((ai == 1 && documentUpdateMethod(method)) || (ai == 0 && method == "aggregate"))
		// A stage is the top-level key of an element of a pipeline array: the
		// call's own pipeline argument, a $lookup or $unionWith pipeline, or a
		// $facet output field. stage is the stage the walk is under, or "".
		// pipe marks a pipeline array, elem an element of one, facet the
		// object of a $facet stage.
		var walk func(x *sitter.Node, keys []string, stage string, pipe, elem, facet bool)
		walk = func(x *sitter.Node, keys []string, stage string, pipe, elem, facet bool) {
			switch x.Kind() {
			case "arrow_function", "function_expression", "function", "string", "template_string", "number":
				return
			case "array":
				for i := uint(0); i < x.NamedChildCount(); i++ {
					walk(x.NamedChild(i), keys, stage, false, pipe, false)
				}
				return
			case "object":
				for i := uint(0); i < x.NamedChildCount(); i++ {
					c := x.NamedChild(i)
					if c.Kind() != "pair" {
						walk(c, keys, stage, false, false, false)
						continue
					}
					k, v := c.ChildByFieldName("key"), c.ChildByFieldName("value")
					if k == nil || v == nil {
						continue
					}
					key := strings.Trim(k.Utf8Text(m.src), "'\"")
					next := stage
					if elem {
						next = key
					}
					nextPipe := facet || (key == "pipeline" && !elem && (stage == "$lookup" || stage == "$unionWith") && len(keys) > 0 && keys[len(keys)-1] == stage)
					walk(v, append(slices.Clone(keys), key), next, nextPipe, false, elem && key == "$facet")
				}
				return
			case "identifier", "shorthand_property_identifier", "member_expression":
				text := x.Utf8Text(m.src)
				hit := false
				for _, v := range values {
					if v.conv == "number" || v.conv == "boolean" {
						continue
					}
					// A name bound in the function that holds the call and not
					// rebound below it, or the value's own source at the call.
					named := v.namedAtCall(text) && !(x.Kind() == "identifier" && boundBelow(m, x, text, scopeOf(call)))
					src := v.dep.Source.Span.File == m.file && v.dep.Source.Span.StartByte == int(x.StartByte()) && v.dep.Source.Span.EndByte == int(x.EndByte())
					hit = hit || named || src
				}
				if !hit {
					if x.Kind() == "member_expression" {
						break
					}
					return
				}
				for _, k := range keys {
					if k == "$literal" {
						return
					}
				}
				where := ""
				// $expr is an aggregation expression only in the filter or the
				// pipeline, the call's first argument; not in options.
				for _, k := range keys {
					if k == "$expr" && ai == 0 {
						where = "inside `$expr` (an aggregation expression)"
						break
					}
				}
				// Only a stage is named; a value deeper under a stage whose
				// values are not expressions gets no sentence.
				if where == "" && expressionStages[stage] {
					kind := "an update pipeline (the update is an array)"
					if method == "aggregate" {
						kind = "an aggregation pipeline"
					}
					where = "a value of a `" + stage + "` stage of " + kind
				}
				if where != "" {
					out = append(out, operandFact{m, x, "`" + text + "` (line " + lineOf(x) + ") is " + where + ": " + ruleFieldPath})
				}
				return
			}
			for i := uint(0); i < x.NamedChildCount(); i++ {
				walk(x.NamedChild(i), keys, stage, false, false, false)
			}
		}
		walk(arg, nil, "", pipeline, false, false)
	}
	return out
}

// Rules of JavaScript, JSON and MongoDB that hold in any program. A sentence
// about the cited lines may be followed by one; they are the only sentences
// that are not about the lines, and
// TestOperandRulesPinned pins this list.
const (
	ruleBodyJSON          = "A field of a JSON request body can hold any JSON value, an object or an array included."
	ruleParseAny          = "JSON.parse returns any JSON value, an object or an array included."
	ruleFieldPath         = "there a string that begins with $ is read as a field path or variable, not as data; only `$literal` keeps it data."
	ruleBranchContinues   = "When the branch runs to its end, the statements after the `if` statement run next."
	ruleCatchContinues    = "When the block and any `finally` block run to their end, the statements after the try statement run next."
	ruleReviver           = "What a reviver returns replaces the parsed value, and MongoDB matches a regular expression object in a query filter as a pattern."
	ruleCatchWhenFalse    = "When that condition is false and the block and any `finally` block run to their end, the statements after the try statement run next."
	ruleCatchWhenAllFalse = "When those conditions are false and the block and any `finally` block run to their end, the statements after the try statement run next."
)

var operandRules = []string{ruleBodyJSON, ruleParseAny, ruleFieldPath, ruleBranchContinues, ruleCatchContinues, ruleReviver, ruleCatchWhenFalse, ruleCatchWhenAllFalse}
