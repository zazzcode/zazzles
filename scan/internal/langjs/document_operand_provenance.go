package langjs

import (
	"regexp"
	"strconv"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// parsedValueFacts: a value whose last step that decides its type is JSON.parse
// with no reviver can be any JSON value, an object or an array included.
// assignsParse reports an assignment whose value is exactly the parse call.
func assignsParse(t, call analysis.Evidence) bool {
	if t.Kind != "assignment" {
		return false
	}
	_, right, ok := strings.Cut(t.Text, "=")
	return ok && strings.TrimSpace(right) == strings.TrimSpace(call.Text)
}

func (p *operandProof) parsedValueFacts(values []operandValue) []operandFact {
	s := p.s
	var out []operandFact
	for _, v := range values {
		var parsed *analysis.Evidence
		conv := false
		for i, t := range v.dep.Transfers {
			if strings.HasPrefix(strings.TrimSpace(t.Text), analysispacks.JSJSON+".parse(") {
				parsed, conv = &v.dep.Transfers[i], false
			} else if parsed != nil {
				// Only reads, assignments, returns and choices keep the parsed value
				// as it is; a call, a constructor or an operator may change it.
				conv = conv || !(s.unchanged(t) || assignsParse(t, *parsed))
			}
		}
		if parsed == nil || conv {
			continue
		}
		m := s.modules[parsed.Span.File]
		if m == nil {
			continue
		}
		n := parse.NodeAt(m.tree.RootNode(), parsed.Span.StartByte, parsed.Span.EndByte)
		if n == nil || n.Kind() != "call_expression" {
			continue
		}
		args := n.ChildByFieldName("arguments")
		if args == nil || len(namedArgs(args)) != 1 {
			continue
		}
		read, ok := p.readObservation(v, m)
		if !ok {
			continue
		}
		out = append(out, operandFact{m, n, "`" + v.label + "` comes from " + codeText(m, n) + " (line " + lineOf(n) + "). " + tracedSteps + spaced(p.alsoAssigns(v, m)) + spaced(read) + spaced(p.alsoTests(v, m)) + " " + ruleParseAny})
	}
	return out
}

// namedChangingStep is the first step of dep the scanner does not count as
// unchanged, skipping an argument list (the value passed as an argument), or
// nil.
func (p *operandProof) namedChangingStep(dep analysis.Dependency) *analysis.Evidence {
	for {
		t := p.firstChangingStep(dep)
		if t == nil {
			return nil
		}
		tm := p.s.modules[t.Span.File]
		if tm == nil {
			return t
		}
		if n := parseNodeAt(tm, t.Span.StartByte, t.Span.EndByte); n == nil || n.Kind() != "arguments" {
			return t
		}
		rest := dep
		for i := range dep.Transfers {
			if &dep.Transfers[i] == t {
				rest.Transfers = dep.Transfers[i+1:]
			}
		}
		dep = rest
	}
}

// alsoAssigns says which other lines of the handler body assign a name of
// the value: "Line M also assigns `x`: `<statement>`." Every assignment,
// compound assignment, update, var declaration and for-in/of target outside
// the traced steps counts, nested and hoisted functions included; at most
// maxListed are quoted, then the line numbers. It says nothing about which
// path runs.
func (p *operandProof) alsoAssigns(v operandValue, ref *sourceModule) string {
	m := p.hm
	if m == nil || p.body == nil {
		return ""
	}
	traced := func(n *sitter.Node) bool {
		for _, t := range v.dep.Transfers {
			if t.Span.File != m.file {
				continue
			}
			if (t.Span.StartByte >= int(n.StartByte()) && t.Span.EndByte <= int(n.EndByte())) || (int(n.StartByte()) >= t.Span.StartByte && int(n.EndByte()) <= t.Span.EndByte) {
				return true
			}
		}
		return false
	}
	var out, more []string
	seen := map[string]bool{}
	for _, name := range v.names {
		if !plainName.MatchString(name) {
			continue
		}
		var walk func(*sitter.Node)
		walk = func(x *sitter.Node) {
			hit := false
			switch x.Kind() {
			case "assignment_expression", "augmented_assignment_expression", "update_expression":
				hit = assignsTarget(m, x, name)
			case "for_in_statement":
				k := x.ChildByFieldName("kind")
				hit = (k == nil || k.Utf8Text(m.src) == "var") && patternDeclares(m, unwrapParens(x.ChildByFieldName("left")), name)
			case "variable_declarator":
				d := x.Parent()
				hit = d != nil && d.Kind() == "variable_declaration" && patternDeclares(m, x.ChildByFieldName("name"), name)
			}
			// A variable of that name bound below the handler body (a nested
			// function's parameter or variable, a block or catch binding) is
			// another variable. A var declaration binds the variable of the
			// function it is in: it is another variable inside a nested
			// function.
			if hit {
				if x.Kind() == "variable_declarator" || (x.Kind() == "for_in_statement" && x.ChildByFieldName("kind") != nil) {
					hit = !functionBetween(x, p.body)
				} else {
					hit = !boundBelow(m, x, name, p.body)
				}
			}
			if hit && !traced(x) {
				line := lineOf(x)
				if key := name + "@" + line; !seen[key] {
					seen[key] = true
					if len(out) < maxListed {
						out = append(out, "Line "+line+inFile(m, ref)+" also assigns `"+name+"`: "+codeTextNaming(m, statementOf(x), name)+".")
					} else {
						more = append(more, line)
					}
				}
			}
			for i := uint(0); i < x.NamedChildCount(); i++ {
				walk(x.NamedChild(i))
			}
		}
		walk(p.body)
	}
	// A write to the source path, or to a prefix of it, before the value is
	// read from it (req.body.email = …; const { email } = req.body).
	if v.dep.Source.Span.File == m.file {
		src := normText(strings.TrimSpace(v.dep.Source.Text))
		paths := []string{src}
		for _, t := range v.dep.Transfers {
			if t.Kind == "field_projection" && plainName.MatchString(t.Text) {
				paths = append(paths, paths[len(paths)-1]+"."+t.Text)
			}
		}
		var walk func(*sitter.Node)
		walk = func(x *sitter.Node) {
			if int(x.StartByte()) >= v.dep.Source.Span.StartByte {
				return
			}
			var left *sitter.Node
			switch x.Kind() {
			case "assignment_expression", "augmented_assignment_expression":
				left = unwrapParens(x.ChildByFieldName("left"))
			case "update_expression":
				left = unwrapParens(x.ChildByFieldName("argument"))
			}
			if left != nil && (left.Kind() == "member_expression" || left.Kind() == "subscript_expression") && !traced(x) {
				lp := normPath(m, left)
				root := rootIdentifier(left)
				hit := false
				for _, path := range paths {
					hit = hit || (lp != "" && (lp == path || strings.HasPrefix(path, lp+".")))
				}
				if hit && root != nil && !boundBelow(m, root, root.Utf8Text(m.src), p.body) {
					line := lineOf(x)
					if key := lp + "@" + line; !seen[key] {
						seen[key] = true
						if len(out) < maxListed {
							out = append(out, "Line "+line+inFile(m, ref)+" also assigns `"+left.Utf8Text(m.src)+"`: "+codeTextNaming(m, statementOf(x), root.Utf8Text(m.src))+".")
						} else {
							more = append(more, line)
						}
					}
				}
			}
			for i := uint(0); i < x.NamedChildCount(); i++ {
				walk(x.NamedChild(i))
			}
		}
		walk(p.body)
	}
	if len(more) > 0 {
		out = append(out, "Lines "+strings.Join(more, ", ")+inFile(m, ref)+" also contain such an assignment.")
	}
	return strings.Join(out, " ")
}

// functionBetween reports a function node between n and stop.
func functionBetween(n, stop *sitter.Node) bool {
	for q := n.Parent(); q != nil && !sameNode(q, stop); q = q.Parent() {
		if isFunctionNode(q) {
			return true
		}
	}
	return false
}

// requestOrigin names where a request source comes from, or "".
func requestOrigin(source string) string {
	switch {
	case requestBody.MatchString(source):
		return "the request body"
	case requestQuery.MatchString(source):
		return "the request query"
	case requestParams.MatchString(source):
		return "the route parameters"
	}
	return ""
}

var (
	requestQuery  = regexp.MustCompile(`^[A-Za-z_$][\w$]*\.query\b`)
	requestParams = regexp.MustCompile(`^[A-Za-z_$][\w$]*\.params\b`)
)

// valueKey identifies a value of the record.
func valueKey(v operandValue) string {
	return v.dep.Source.Span.File + ":" + strconv.Itoa(v.dep.Source.Span.StartByte) + ":" + v.label + ":" + strconv.Itoa(len(v.dep.Transfers))
}

// nameIf records an if statement that a fact of the record names.
func (p *operandProof) nameIf(st *sitter.Node) {
	if p.namedIfs == nil {
		p.namedIfs = map[uintptr]bool{}
	}
	p.namedIfs[st.Id()] = true
}

// choose records that a selection rule (a check, catch, converted-copy or
// position fact) chose the value.
func (p *operandProof) choose(v operandValue) {
	if p.chosen != nil {
		p.chosen[valueKey(v)] = true
	}
}

// inFunctions reports a function nested in n for which f is true.
func inFunctions(n *sitter.Node, f func(*sitter.Node) bool) bool {
	if n == nil {
		return false
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		c := n.NamedChild(i)
		if isFunctionNode(c) {
			if f(c) {
				return true
			}
			continue
		}
		if inFunctions(c, f) {
			return true
		}
	}
	return false
}

// parseTransfer is the last JSON.parse transfer of dep, or nil.
func parseTransfer(dep analysis.Dependency) *analysis.Evidence {
	var parsed *analysis.Evidence
	for i, t := range dep.Transfers {
		if strings.HasPrefix(strings.TrimSpace(t.Text), analysispacks.JSJSON+".parse(") {
			parsed = &dep.Transfers[i]
		}
	}
	return parsed
}

// statementOf is the innermost statement or declaration that holds n.
func statementOf(n *sitter.Node) *sitter.Node {
	st := n
	for st.Parent() != nil && !strings.HasSuffix(st.Kind(), "_statement") && st.Kind() != "lexical_declaration" && st.Kind() != "variable_declaration" {
		st = st.Parent()
	}
	return st
}

// provenanceFacts gives a value of known origin (request body, query, route
// parameters, or JSON.parse) a sentence on where it comes from when another
// fact of the record names it and its own value sentence was not stated
// (gate: a selection rule already chose the value). It says only what was
// traced: the statement with the source, and the first traced step that is
// not a read or an assignment of the value itself, or a later assignment of
// its name. It never says the value reaches the call without a conversion.
func (p *operandProof) provenanceFacts(values []operandValue, facts []analysis.Evidence) []operandFact {
	var out []operandFact
	done := map[string]bool{}
	for _, v := range values {
		if len(v.names) == 0 {
			continue
		}
		own := false
		for _, f := range facts {
			own = own || strings.HasPrefix(f.ModelText, "`"+v.label+"` is read from the request body") || strings.HasPrefix(f.ModelText, "`"+v.label+"` comes from")
		}
		if own || !p.chosen[valueKey(v)] {
			continue
		}
		sm := p.s.modules[v.dep.Source.Span.File]
		if sm == nil {
			continue
		}
		src := parseNodeAt(sm, v.dep.Source.Span.StartByte, v.dep.Source.Span.EndByte)
		if src == nil {
			continue
		}
		steps := v.dep
		if parsed := parseTransfer(v.dep); parsed != nil {
			for i := range v.dep.Transfers {
				if &v.dep.Transfers[i] == parsed {
					steps.Source, steps.Transfers = *parsed, v.dep.Transfers[i+1:]
				}
			}
		}
		step := p.namedChangingStep(steps)
		var text string
		if origin := requestOrigin(strings.TrimSpace(v.dep.Source.Text)); origin != "" {
			if p.firstChangingStep(v.dep) == nil {
				text = "`" + v.label + "` is read from " + origin + " at line " + lineOf(src) + ": " + codeTextNaming(sm, statementOf(src), v.names[0]) + "."
			} else {
				text = "`" + v.label + "` is traced back to " + origin + ", read at line " + lineOf(src) + ": " + codeTextNaming(sm, statementOf(src), v.names[0]) + "."
			}
		} else if parsed := parseTransfer(v.dep); parsed != nil {
			pm := p.s.modules[parsed.Span.File]
			if pm == nil {
				continue
			}
			pn := parseNodeAt(pm, parsed.Span.StartByte, parsed.Span.EndByte)
			if pn == nil {
				continue
			}
			sm, src = pm, pn
			verb := "comes from "
			if p.firstChangingStep(steps) != nil {
				verb = "is traced back to "
			}
			text = "`" + v.label + "` " + verb + codeText(pm, pn) + " at line " + lineOf(pn) + ": " + codeTextNaming(pm, statementOf(pn), analysispacks.JSJSON+".parse") + "."
		} else {
			continue
		}
		if step != nil {
			if tm := p.s.modules[step.Span.File]; tm != nil {
				if n := parseNodeAt(tm, step.Span.StartByte, step.Span.EndByte); n != nil {
					text += " A step the scanner does not count as unchanged is at line " + lineOf(n) + inFile(tm, sm) + ": " + codeText(tm, n) + "."
				}
			}
		}
		text += spaced(p.alsoAssigns(v, sm))
		if done[v.label] {
			continue // one fallback per value
		}
		done[v.label] = true
		out = append(out, operandFact{sm, src, text})
	}
	return out
}

// tracedSteps says what the scanner traced from the source to the call, never
// what every run of the program does.
const tracedSteps = "The steps the scanner traced from there to the call contain no conversion: each is a read, an assignment, an await, an argument or return, a default (`??` or `||`), a choice between it and null or between two objects, or an object or array that holds it or its fields."
