package langjs

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

var answerMethods = map[string]bool{"status": true, "sendStatus": true, "json": true, "send": true, "end": true, "writeHead": true}

// answers reports a call in n that answers the request (res.status(400) and the like).
func answers(m *sourceModule, n *sitter.Node) bool {
	found := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if found {
			return
		}
		if x.Kind() == "call_expression" {
			if fn := x.ChildByFieldName("function"); fn != nil && fn.Kind() == "member_expression" && answerMethods[memberName(m, fn)] {
				found = true
				return
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return found
}

// disjuncts splits a test into its top-level || operands.
func disjuncts(m *sourceModule, n *sitter.Node) []*sitter.Node {
	n = unwrapParens(n)
	if n == nil {
		return nil
	}
	if n.Kind() == "binary_expression" {
		if op := n.ChildByFieldName("operator"); op != nil && op.Utf8Text(m.src) == "||" {
			return append(disjuncts(m, n.ChildByFieldName("left")), disjuncts(m, n.ChildByFieldName("right"))...)
		}
	}
	return []*sitter.Node{n}
}

// checkFacts reads the if and try statements that run before the call.
func (p *operandProof) checkFacts(values []operandValue) []operandFact {
	m, prior := p.hm, p.prior
	var out []operandFact
	for _, st := range prior {
		switch st.Kind() {
		case "if_statement":
			test, cons := st.ChildByFieldName("condition"), st.ChildByFieldName("consequence")
			if test == nil || cons == nil {
				continue
			}
			var refs []*valueRefs
			named := false
			for _, v := range values {
				r := p.refs(v)
				refs = append(refs, r)
				named = named || r.containsStrict(test)
			}
			if !named {
				continue
			}
			// A branch with no else that does not end in a return or throw and
			// only calls response methods chooses the values its test names
			// (selection only, as on 3bd4741e).
			answerOnlyBranch := st.ChildByFieldName("alternative") == nil && onlyAnswerCalls(m, cons)
			if answerOnlyBranch && !exitsBlock(m, cons) {
				for i, v := range values {
					if refs[i].containsStrict(test) {
						p.choose(v)
					}
				}
			}
			// Selected: such a branch that answers the request (res.status(400))
			// and contains no statement that leaves it. The sentence says what
			// the branch contains, then a rule of JavaScript.
			if answerOnlyBranch && !containsKindOutside(cons, exitKinds) && answers(m, cons) {
				label := ""
				for i, v := range values {
					if refs[i].containsStrict(test) && label == "" && len(v.names) > 0 {
						label = v.names[len(v.names)-1]
					}
				}
				p.nameIf(st)
				out = append(out, operandFact{m, st, "The `if` statement at line " + lineOf(st) + " tests " + codeTextNaming(m, unwrapParens(test), label) + "; its branch contains no `return`, `throw`, `break` or `continue` statement" + outsideFunctions(inFunctions(cons, func(f *sitter.Node) bool { return containsKind(f, exitKinds) })) + ". " + ruleBranchContinues})
				continue
			}
			if !mayExit(m, cons) || hasFunction(test) {
				continue
			}
			for i, v := range values {
				if copyCall := convertedCopy(m, refs[i], test); copyCall != nil && !v.converted() && len(v.names) > 0 {
					p.choose(v)
					if assignsAny(m, p.read(), v.names) {
						continue // the value's own provenance sentence stands in
					}
					// Name what is inside the conversion; speak of the traced
					// steps only when it is the value's own name.
					inner := copyCall
					if args := namedArgs(copyCall.ChildByFieldName("arguments")); len(args) > 0 {
						inner = unwrapParens(args[0])
					}
					innerText := inner.Utf8Text(m.src)
					text := "The check " + codeTextNaming(m, test, innerText) + " (line " + lineOf(st) + ") tests " + codeText(m, copyCall) + ", not `" + innerText + "` itself."
					if inner.Kind() == "identifier" && slices.Contains(v.names, innerText) && p.movesUnchanged(v.dep) {
						text += " The steps the scanner traced from `" + innerText + "` to the call contain no conversion."
					}
					p.nameIf(st)
					out = append(out, operandFact{m, test, text})
				}
			}
		case "try_statement":
			out = append(out, p.catchFacts(st, values)...)
		}
	}
	return out
}

// convertedCopy returns the native conversion call of the value in test when
// the test has no identifier outside native conversion calls (so it reads
// nothing but converted copies), or nil.
func convertedCopy(m *sourceModule, r *valueRefs, test *sitter.Node) *sitter.Node {
	var copyCall *sitter.Node
	other := false
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if other {
			return
		}
		if x.Kind() == "call_expression" && nativeConversion(m, x) {
			if r.containsStrict(x.ChildByFieldName("arguments")) {
				copyCall = x
			}
			return
		}
		if x.Kind() == "identifier" {
			other = true
			return
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(test)
	if other {
		return nil
	}
	return copyCall
}

// assignsAny reports an assignment of one of names in the statements.
func assignsAny(m *sourceModule, stmts []*sitter.Node, names []string) bool {
	for _, st := range stmts {
		for _, name := range names {
			if assigns(m, st, name) {
				return true
			}
		}
	}
	return false
}

// hasFunction reports a nested function in n.
func hasFunction(n *sitter.Node) bool {
	if isFunctionNode(n) {
		return true
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if hasFunction(n.NamedChild(i)) {
			return true
		}
	}
	return false
}

var conversionCallees = map[string]bool{analysispacks.JSString: true, analysispacks.JSNumber: true, analysispacks.JSBoolean: true, analysispacks.JSParseInt: true, analysispacks.JSParseFloat: true, analysispacks.JSJSON + ".stringify": true}

// onlyAnswerCalls reports a branch whose every call is a response method by
// name (res.status(400).json(...)); selection only.
func onlyAnswerCalls(m *sourceModule, n *sitter.Node) bool {
	ok := true
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if !ok {
			return
		}
		if x.Kind() == "call_expression" || x.Kind() == "new_expression" {
			fn := x.ChildByFieldName("function")
			if fn == nil || fn.Kind() != "member_expression" || !answerMethods[memberName(m, fn)] {
				ok = false
				return
			}
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(n)
	return ok
}

// catchShape reports a try statement whose block writes name and whose catch
// block, outside nested functions, contains no write of name and either no
// return or throw statement or each one only inside the consequence of an if
// statement with no else (catchExitIfs). It selects the catch fact.
func catchShape(m *sourceModule, st *sitter.Node, name string) bool {
	block, handler := st.ChildByFieldName("body"), st.ChildByFieldName("handler")
	if block == nil || handler == nil || !writesNameText(m, block, name) {
		return false
	}
	cbody := handler.ChildByFieldName("body")
	if cbody == nil || writesNameOutside(m, cbody, name) {
		return false
	}
	_, _, ok := catchExitIfs(cbody)
	return ok
}

// catchKeepsValue reports a try statement that does not count as a
// reassignment of name for the body-value fact (selection only): the catch
// shape above, or a catch block that does not end in a return or throw and
// does not assign name, with no finally block.
func catchKeepsValue(m *sourceModule, st *sitter.Node, name string) bool {
	if catchShape(m, st, name) {
		return true
	}
	h := st.ChildByFieldName("handler")
	return h != nil && h.ChildByFieldName("body") != nil && !exitsBlock(m, h.ChildByFieldName("body")) && !assigns(m, h, name) && st.ChildByFieldName("finalizer") == nil
}

var catchExitKinds = map[string]bool{"return_statement": true, "throw_statement": true}

// catchExitIfs finds the return and throw statements of cbody outside nested
// functions. ok is false when one is not inside the consequence of an if
// statement of cbody, or when the nearest such if has an else. ifs are those
// if statements in order; kinds are the exit statements found.
func catchExitIfs(cbody *sitter.Node) (ifs []*sitter.Node, kinds map[string]bool, ok bool) {
	kinds = map[string]bool{}
	ok = true
	var walk func(*sitter.Node)
	walk = func(x *sitter.Node) {
		if !ok || isFunctionNode(x) {
			return
		}
		if catchExitKinds[x.Kind()] {
			kinds[x.Kind()] = true
			var q *sitter.Node
			for a := x.Parent(); a != nil && !sameNode(a, cbody); a = a.Parent() {
				if a.Kind() == "if_statement" {
					q = a
					break
				}
			}
			cons := (*sitter.Node)(nil)
			if q != nil {
				cons = q.ChildByFieldName("consequence")
			}
			if q == nil || q.ChildByFieldName("alternative") != nil || cons == nil || x.StartByte() < cons.StartByte() || x.EndByte() > cons.EndByte() {
				ok = false
				return
			}
			if !slices.ContainsFunc(ifs, func(n *sitter.Node) bool { return sameNode(n, q) }) {
				ifs = append(ifs, q)
			}
			return
		}
		for i := uint(0); i < x.NamedChildCount(); i++ {
			walk(x.NamedChild(i))
		}
	}
	walk(cbody)
	return ifs, kinds, ok
}

// outsideFunctions qualifies a "contains no" sentence when nested functions
// in the block contain what the sentence names.
func outsideFunctions(nested bool) string {
	if nested {
		return " outside nested functions"
	}
	return ""
}

// catchFacts: a try whose block writes a name of the value, with a catch
// block of the catch shape. The sentence says what the block contains, then
// a rule of JavaScript; nothing about what the name holds.
func (p *operandProof) catchFacts(st *sitter.Node, values []operandValue) []operandFact {
	m := p.hm
	handler := st.ChildByFieldName("handler")
	var out []operandFact
	for _, v := range values {
		for _, name := range v.names {
			if !plainName.MatchString(name) || !catchShape(m, st, name) {
				continue
			}
			p.choose(v)
			if f := st.ChildByFieldName("finalizer"); f != nil && containsKindOutside(f, catchExitKinds) {
				continue // a finally block that returns or throws: the source sentence stands in
			}
			cbody := handler.ChildByFieldName("body")
			nested := inFunctions(cbody, func(f *sitter.Node) bool { return containsKind(f, catchExitKinds) || writesNameText(m, f, name) })
			ifs, kinds, _ := catchExitIfs(cbody)
			if len(ifs) == 0 {
				out = append(out, operandFact{m, st, "The catch block at line " + lineOf(handler) + " contains no `return` or `throw` statement and no assignment to `" + name + "`" + outsideFunctions(nested) + ". " + ruleCatchContinues})
				continue
			}
			exit := "a `return`"
			switch {
			case kinds["return_statement"] && kinds["throw_statement"]:
				exit = "a `return` or `throw`"
			case kinds["throw_statement"]:
				exit = "a `throw`"
			}
			var lines, tests []string
			for _, q := range ifs {
				p.nameIf(q)
				lines = append(lines, lineOf(q))
				tests = append(tests, codeTextNaming(m, unwrapParens(q.ChildByFieldName("condition")), name))
			}
			where, rule := "the `if` statement at line "+lines[0]+", which tests "+tests[0], ruleCatchWhenFalse
			if len(ifs) > 1 {
				where, rule = "the `if` statements at lines "+andList(lines)+", which test "+andList(tests)+" in that order", ruleCatchWhenAllFalse
			}
			text := "The catch block at line " + lineOf(handler) + " contains " + exit + " only inside " + where + ", and no assignment to `" + name + "`. " + rule
			if nested {
				text = "Outside nested functions, the catch block at line " + lineOf(handler) + " contains " + exit + " only inside " + where + ", and no assignment to `" + name + "`. " + rule
			}
			out = append(out, operandFact{m, st, text})
		}
	}
	return out
}

// assignsTarget reports an assignment, compound assignment or update of name.
func assignsTarget(m *sourceModule, x *sitter.Node, name string) bool {
	switch x.Kind() {
	case "assignment_expression", "augmented_assignment_expression":
		left := unwrapParens(x.ChildByFieldName("left"))
		return left != nil && (left.Utf8Text(m.src) == name || patternDeclares(m, left, name))
	case "update_expression":
		arg := x.ChildByFieldName("argument")
		return arg != nil && unwrapParens(arg).Utf8Text(m.src) == name
	}
	return false
}

// assigns reports an assignment, compound assignment or update of name in n,
// at any depth.
func assigns(m *sourceModule, n *sitter.Node, name string) bool {
	if assignsTarget(m, n, name) {
		return true
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if assigns(m, n.NamedChild(i), name) {
			return true
		}
	}
	return false
}
