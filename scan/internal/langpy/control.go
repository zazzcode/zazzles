package langpy

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func (f *pythonFlow) block(n *sitter.Node) bool {
	if n == nil {
		return false
	}
	if around := n.Parent(); around == nil || around.Kind() == "function_definition" {
		f.openLogWrites(n)
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if f.stmt(n.NamedChild(i)) {
			return true
		}
	}
	return false
}
func (f *pythonFlow) stmt(n *sitter.Node) bool {
	f.noteLogWritesUntil(n.StartByte())
	ended := f.readStmt(n)
	f.noteLogWritesUntil(n.EndByte())
	return ended
}

func (f *pythonFlow) readStmt(n *sitter.Node) bool {
	if f.report != nil {
		f.set.completeUses = len(f.report.Uses)
	}
	if pythonStatementHook != nil {
		pythonStatementHook(f.module, n)
	}
	since := f.begin()
	switch n.Kind() {
	case "expression_statement":
		for i := uint(0); i < n.NamedChildCount(); i++ {
			expr := n.NamedChild(i)
			before := f.valuesBefore(expr)
			v := f.eval(expr)
			f.readRest(since, before, expr)
			f.markGuard(expr, v)
		}
	case "return_statement":
		if n.NamedChildCount() > 0 {
			expr, recorded := n.NamedChild(0), 0
			if f.report != nil {
				recorded = len(f.report.Uses)
			}
			v := f.eval(expr)
			f.readRest(since, nil, expr)
			f.returns = pyCombine(f.returns, f.keepLate(v))
			if f.depth == 0 && !v.rendered && f.general() && f.route.function == nil && fromOutside(v) && hasMarkup(v) && !f.otherContent(expr, expr) && !returnsData(expr) {
				f.recordXSS(f.module.evidence(namedHTMLKind, expr), v, "html_text", nil)
			}
			if f.depth == 0 && !v.rendered && f.returnsHTML() {

				if len(v.deps) > 0 && v.binding != "json" && v.binding != "non_html" {
					f.recordXSS(f.module.evidence("html_return", expr), v, "html_text", nil)
				}
			}
			f.pageReturn(expr, v, recorded)
		}
		return true
	case "raise_statement":
		f.evalChildren(n)
		f.readRest(since, nil, n)
		return true
	case "if_statement":
		return f.conditional(n)
	case "with_statement":
		return f.withBlock(n)
	case "try_statement":
		return f.tryBlock(n)
	case "for_statement", "while_statement":
		var items pythonValue
		if n.Kind() == "for_statement" {
			items = f.eval(n.ChildByFieldName("right")) // it runs once, whether the body runs or not
		}
		f.readRest(since, nil, n.ChildByFieldName("left"), n.ChildByFieldName("right"), n.ChildByFieldName("condition"))
		b := f.clone()
		b.gaps = append(b.gaps, f.gap("python_loop_unresolved", "loop execution and mutation are not fully modeled", n))
		b.afterLogWrite(n, pythonValue{})
		b.loopItems(n.ChildByFieldName("left"), items)
		b.wsgiLoop(n)
		b.block(n.ChildByFieldName("body"))
		f.merge(f.clone(), b)
		if last := n.ChildByFieldName("alternative"); last != nil && f.secondOnly() { // it runs when no break ends the loop
			e := f.clone()
			e.block(pyBody(last))
			f.merge(f.clone(), e)
		}
	case "import_statement", "import_from_statement":
		// Local imports are resolved with lexical shadowing checks at their use sites.
		temp := *f.module
		temp.imports = map[string]pythonImport{}
		temp.declarations(n, false)
		for k, v := range temp.imports {
			f.imports[k] = v
		}
	case "function_definition":
		f.readHeader(n)
		made := f.clone()
		closure, own := map[string]pythonValue{}, pyLogSyntax{f.set, f.module}.Scope(n).Names
		for k, v := range f.env {
			_, local := own[k]
			closure[k] = pyCaptured(v, local, f.module.evidence("closure_capture", n))
		}
		f.env[pyText(f.module, n.ChildByFieldName("name"))] = pythonValue{callable: &pythonBoundCallable{module: f.module, fn: n, closure: closure, made: made}}
		f.readRest(since, nil, n)
		return false
	case "decorated_definition":
		fn := n.ChildByFieldName("definition")
		f.readHeader(fn)
		if fn != nil && fn.Kind() == "function_definition" {
			gap := f.gap("python_callback_unresolved", "Decorated local callback requires its wrapper contract", n)
			f.env[pyText(f.module, fn.ChildByFieldName("name"))] = pythonValue{unknown: true, gaps: []analysis.Gap{gap}}
			f.gaps = append(f.gaps, gap)
		}
		f.readRest(since, nil, n)
	case "class_definition":
		f.readHeader(n)
		f.readRest(since, nil, n)
	default:
		f.evalChildren(n)
		f.readRest(since, nil, n)
	}
	return false
}

// pyAlternatives returns the elif clauses of an if statement in order, and its
// else clause. The grammar lists them all as alternatives of the statement.
func pyAlternatives(n *sitter.Node) (elifs []*sitter.Node, last *sitter.Node) {
	for i := uint(0); i < n.ChildCount(); i++ {
		if n.FieldNameForChild(uint32(i)) != "alternative" {
			continue
		}
		if c := n.Child(i); c.Kind() == "elif_clause" {
			elifs = append(elifs, c)
		} else {
			last = c
		}
	}
	return elifs, last
}

// pyChainConditions is how many failed conditions of one chain a later branch
// records. Every record repeats them, so without a limit the report of a chain
// grows with the square of its length.
const pyChainConditions = 32

// under records that the flow runs under a condition.
func (f *pythonFlow) under(kind string, test *sitter.Node, recorded bool) {
	e := f.module.evidence(kind, test)
	f.holds = append(f.holds, e)
	if recorded {
		f.context = append(f.context, e)
	}
}

// conditional walks an if statement with its elif and else clauses. It returns
// true when no branch falls through. All open branches join at once, so a long
// chain does not join the state before it again for each clause.
func (f *pythonFlow) conditional(n *sitter.Node) bool {
	elifs, last := pyAlternatives(n)
	late := f.late
	defer func() { f.late = late }()
	rest := f // the flow in which every condition so far does not hold
	var branches []*pythonFlow
	var shared, sharedHolds []analysis.Evidence // the context that all open branches have
	var failed *sitter.Node                     // the last condition that can go either way
	ended, decided, open := false, false, false
	// leave takes the result of a branch that does not fall through. The gaps of
	// a later branch stay on the entry; its records are all that shows them.
	leave := func(b *pythonFlow, kind string, test *sitter.Node, later bool) {
		f.returns = pyCombine(f.returns, pyTransfer(b.returns, f.module.evidence(kind, test)))
		if later {
			f.keepGaps(b.gaps)
		}
	}
	for i, clause := range append([]*sitter.Node{n}, elifs...) {
		// The condition of the first elif, and everything after its body, has the
		// limit of late branches. Only a first elif whose if never holds is read
		// like a plain if.
		open = open || i == 1 && failed != nil
		rest.late = late || i > 1 || open
		test := clause.ChildByFieldName("condition")
		since := rest.begin()
		rest.eval(test)
		rest.readRest(since, nil, test)
		outcome, known := rest.decided(test)
		if known && outcome {
			rest.late = late || i > 1
			rest.under("branch_precondition", test, true)
			ended, decided = rest.block(clause.ChildByFieldName("consequence")), true
			break
		}
		if !known {
			if failed == nil {
				rest = f.clone()
			}
			failed = test
			yes := rest.clone()
			yes.late = late || i > 1
			yes.under("branch_precondition", test, true)
			if yes.block(clause.ChildByFieldName("consequence")) {
				leave(yes, "branch_precondition", test, i > 0)
			} else {
				if len(branches) == 0 {
					shared, sharedHolds = slices.Clone(rest.context), slices.Clip(rest.holds)
				}
				branches = append(branches, yes)
			}
		}
		rest.under("branch_false_precondition", test, i < pyChainConditions)
		if i == 0 && len(elifs) > 0 && !known {
			rest.context = append(rest.context, f.module.evidence("branch_alternative", elifs[0]))
		}
	}
	if last != nil && !decided {
		rest.late = late || len(elifs) > 0
		if failed != nil {
			rest.context = append(rest.context, f.module.evidence("branch_alternative", last))
		}
		ended = rest.block(pyBody(last))
	}
	if failed == nil {
		return ended
	}
	if ended {
		leave(rest, "branch_false_precondition", failed, len(elifs) > 0)
	} else {
		branches = append(branches, rest)
	}
	switch len(branches) {
	case 0:
		return true
	case 1:
		f.merge(branches...)
		f.context, f.holds = branches[0].context, branches[0].holds
	default:
		f.merge(branches...)
		f.context, f.holds = shared, sharedHolds
	}
	if open && !late {
		// The first elif excludes nothing after the chain, as before: in another
		// round of a loop or another call of this function its branch can run. It
		// excludes like a plain if when the if before it never holds.
		first := f.module.evidence("branch_false_precondition", elifs[0].ChildByFieldName("condition"))
		f.holds = slices.DeleteFunc(slices.Clone(f.holds), func(e analysis.Evidence) bool { return e == first })
	}
	return false
}

func (f *pythonFlow) withBlock(n *sitter.Node) bool {
	since := f.begin()
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		if c.Kind() == "with_clause" {
			for j := uint(0); j < c.NamedChildCount(); j++ {
				item := c.NamedChild(j)
				before := f.valuesBefore(item)
				v := item.ChildByFieldName("value")
				if v == nil && item.NamedChildCount() > 0 {
					v = item.NamedChild(0)
				}
				if v != nil && v.Kind() == "as_pattern" {
					value := f.eval(v.NamedChild(0))
					alias := v.ChildByFieldName("alias")
					if alias != nil {
						f.afterLogWrite(alias, pythonValue{})
						f.env[pyText(f.module, alias)] = f.keepLate(value)
					}
				} else {
					f.eval(v)
				}
				f.readRest(since, before, item)
			}
		}
	}
	return f.block(n.ChildByFieldName("body"))
}

func (f *pythonFlow) tryBlock(n *sitter.Node) bool {
	// Except handlers see possible prefixes of the try body, not only its final state.
	base := f.clone()
	body := f.clone()
	var branches []*pythonFlow
	var final *sitter.Node
	for i := uint(0); i < n.NamedChildCount(); i++ {
		if c := n.NamedChild(i); c.Kind() == "finally_clause" {
			final = c
			gap := f.gap("python_finally_unresolved", "finally may override earlier returns or mutate their values", c)
			f.gaps = append(f.gaps, gap)
			base.gaps = append(base.gaps, gap)
			body.gaps = append(body.gaps, gap)
		}
	}
	body.context = append(body.context, f.module.evidence("try_precondition", n.ChildByFieldName("body")))
	prefixes := []*pythonFlow{base.clone()}
	terminated := false
	tryBody := n.ChildByFieldName("body")
	if tryBody != nil {
		for i := uint(0); i < tryBody.NamedChildCount(); i++ {
			terminated = body.stmt(tryBody.NamedChild(i))
			prefixes = append(prefixes, body.clone())
			if terminated {
				break
			}
		}
	}
	base.merge(prefixes...)
	if !terminated {
		for i := uint(0); i < n.NamedChildCount(); i++ {
			if c := n.NamedChild(i); c.Kind() == "else_clause" {
				terminated = body.block(pyBody(c))
			}
		}
	}
	if terminated {
		f.returns = pyCombine(f.returns, body.returns)
	} else {
		branches = append(branches, body)
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		if c.Kind() != "except_clause" && (c.Kind() != "except_group_clause" || !f.secondOnly()) {
			continue
		}
		branch := base.clone()
		branch.context = append(branch.context, f.module.evidence("exception_precondition", c))
		for j, since := uint(0), branch.begin(); j < c.NamedChildCount(); j++ {
			if part := c.NamedChild(j); part.Kind() != "block" {
				branch.readRest(since, nil, part)
			}
		}
		if branch.block(pyBody(c)) {
			f.returns = pyCombine(f.returns, branch.returns)
		} else {
			branches = append(branches, branch)
		}
	}
	if len(branches) > 0 {
		f.merge(branches...)
	}
	if final != nil && f.block(pyBody(final)) {
		return true
	}
	return len(branches) == 0
}

func (f *pythonFlow) methodCondition(n *sitter.Node) (bool, bool) {
	if n == nil || n.Kind() != "comparison_operator" || n.NamedChildCount() != 2 {
		return false, false
	}
	a, b := n.NamedChild(0), n.NamedChild(1)
	literal, ok := pyLiteral(f.module, b)
	if !ok {
		a, b = b, a
		literal, ok = pyLiteral(f.module, b)
	}
	if !ok || f.qualified(pyText(f.module, a)) != "flask.request.method" {
		return false, false
	}
	if f.route.route.Method == anyMethod {
		return false, false
	}
	op := pyText(f.module, n.ChildByFieldName("operators"))
	switch op {
	case "==":
		return f.route.route.Method == literal, true
	case "!=":
		return f.route.route.Method != literal, true
	}
	return false, false
}
