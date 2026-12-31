package langphp

import (
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// phpDangerousNames are the last names of the operations that the analyzers of this package
// record, for a function and for a method alike. Looking for them is how functionRoots
// starts at the dangerous calls: only the functions that hold one, and those that call
// them, are read as roots. A name that is missing here is still found in a route, but not in
// a function that the project does not call, so a new operation also belongs in
// TestEachOperationOfAFunctionThatNobodyCalls. A name too many costs time only. A call that is
// known by its words is not listed: phpDangerousNode asks the word tests of its recorders.
var phpDangerousNames = func() map[string]bool {
	names := map[string]bool{}
	for _, op := range analysispacks.PHPCommandCalls.Names() {
		names[op] = true
	}
	for _, op := range analysispacks.PHPFileCalls.Names() {
		names[op] = true
	}
	for _, op := range analysispacks.PHPMySQLiCalls.Names() {
		row, _ := analysispacks.PHPMySQLiCalls.Get(op)
		if row.SelectFunction {
			names[op] = true
		}
	}
	for _, op := range analysispacks.PHPDoctrineBuilderTexts.Names() {
		row, _ := analysispacks.PHPDoctrineBuilderTexts.Get(op)
		if row.SelectFunction {
			names[op] = true
		}
	}
	for _, op := range analysispacks.PHPDoctrineDBALMethods.Names() {
		row, _ := analysispacks.PHPDoctrineDBALMethods.Get(op)
		if row.SelectFunction {
			names[op] = true
		}
	}
	for _, op := range analysispacks.PHPDoctrineORMMethods.Names() {
		row, _ := analysispacks.PHPDoctrineORMMethods.Get(op)
		if row.SelectFunction {
			names[op] = true
		}
	}
	for _, name := range strings.Fields("pcntl_exec " +
		"copy move_uploaded_file move " +
		"eval assert create_function template_from_string twig_template_from_string createtemplate " +
		"print header redirect unserialize curl_init curl_setopt curl_setopt_array " +
		"query real_query multi_query exec " +
		"fromshellcommandline render renderview") {
		names[name] = true
	}
	return names
}()

// phpDangerousClasses are the classes whose object is itself the operation: new Process($c).
var phpDangerousClasses = map[string]bool{"process": true, "binaryfileresponse": true, "redirectresponse": true}

// dangerousFunctions returns the functions that hold a dangerous call, also one inside a
// closure of theirs: the flow of a function reads its closures too. order selects the kind
// of call. A call that a route has a record of counts: the path through another function has
// records of its own.
func (s *phpSet) dangerousFunctions(order phpDangerOrder) map[string]bool {
	holds := map[string]bool{}
	for _, d := range s.functionUses().dangerous {
		if d.order != order {
			continue
		}
		for p := d.n.Parent(); p != nil; p = p.Parent() {
			if phpIsFunction(p) {
				holds[phpFunctionPlace(d.m, p)] = true
			}
		}
	}
	return holds
}

// phpNamesPage reports a call or an attribute that names a page of the project. The call can be one
// without a value: a page can have its values from calls before, as in $page->assign('q', $q);
// $page->display('list.tpl'). An attribute stands at the function that returns the values.
func (s *phpSet) phpNamesPage(m *phpModule, n *sitter.Node, kind string) bool {
	switch kind {
	case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression":
		return s.namesPage(m, phpField(n, "arguments"))
	case "attribute":
		return s.namesPage(m, phpField(n, "parameters"))
	}
	return false
}

// phpDangerousNode reports an operation that an analyzer of this package can record: a call
// by its name, a call known by its words (phpNamedWords, phpSQLFragmentWords), output, an
// include, a command in backticks, and the text of a database statement in any call.
//
// byWords marks a call that only its words make dangerous. Many calls of a library have
// such words, so functionRoots reads these functions after the others.
func (s *phpSet) phpDangerousNode(m *phpModule, n *sitter.Node, kind string) (dangerous, byWords bool) {
	switch kind {
	case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression":
		callee := phpText(m, phpCallee(n))
		name := strings.ToLower(callee)
		name = name[strings.LastIndexAny(name, `\>:`)+1:]
		if name == "parse" && n.Kind() == "scoped_call_expression" { // Yaml::parse
			return strings.HasSuffix(strings.ToLower(phpText(m, phpField(n, "scope"))), "yaml"), false
		}
		if phpDangerousNames[name] {
			return true, false
		}
		if !phpTakesValue(phpArgs(n)) {
			return false, false // a call known by its words records a value: Cache::get('key') gives none
		}
		own := phpWords(callee)
		if kind != "function_call_expression" && phpSQLFragmentWords(own) || s.namedDanger(m, n, callee, own) {
			return true, true
		}
		return false, false
	case "object_creation_expression":
		name := strings.ToLower(phpText(m, n.NamedChild(0)))
		if phpDangerousClasses[name[strings.LastIndex(name, `\`)+1:]] {
			return true, false
		}
		var args []*sitter.Node
		for _, a := range phpArguments(m, firstChildOfKind(n, "arguments")) {
			args = append(args, a.value)
		}
		if class := phpClassNode(n); class != nil && phpTakesValue(args) {
			last := phpText(m, class)
			last = last[strings.LastIndex(last, `\`)+1:]
			return phpNamedWords(namedOperation{call: n, name: last, own: phpWords(last), created: true}), true
		}
		return false, false
	case "echo_statement", "print_intrinsic", "shell_command_expression",
		"include_expression", "include_once_expression", "require_expression", "require_once_expression":
		return true, false
	case "expression_statement": // <?= $x ?>
		return phpShortEcho(m, n), false
	case "string", "encapsed_string":
		text := phpText(m, n)
		return len(text) < 4000 && phpStatementWord(text) && parse.SQLStatementText(parse.SQLTextLiteral(strings.Trim(text, `'"`))).Matched, false
	}
	return false, false
}

// phpTakesValue reports arguments that can hold a value from outside: anything but fixed
// text, a number, a constant or an array of them. A call known by its words records only
// such a value (namedCall, sqlFragment).
func phpTakesValue(args []*sitter.Node) bool {
	var fixed func(n *sitter.Node) bool
	fixed = func(n *sitter.Node) bool {
		switch n.Kind() {
		case "string", "integer", "float", "boolean", "null", "name", "qualified_name", "class_constant_access_expression", "nowdoc":
			return true
		case "encapsed_string", "heredoc", "array_creation_expression", "array_element_initializer", "heredoc_body", "argument":
			for i := uint(0); i < n.NamedChildCount(); i++ {
				switch c := n.NamedChild(i); c.Kind() {
				case "string_content", "string_value", "escape_sequence", "heredoc_start", "heredoc_end", "nowdoc_body", "string":
				default:
					if !fixed(c) {
						return false
					}
				}
			}
			return true
		}
		return false
	}
	return slices.ContainsFunc(args, func(a *sitter.Node) bool { return !fixed(a) })
}

// namedDanger asks phpNamedWords about a call, with the words of what it is called on as
// the flow takes them: the names in the chain of the object, the class of a static call,
// and, as the flow can know the class of an object, the classes that the function or its
// class declare or make.
func (s *phpSet) namedDanger(m *phpModule, n *sitter.Node, callee string, own []string) bool {
	op := namedOperation{call: n, name: callee, own: own}
	switch n.Kind() {
	case "member_call_expression", "nullsafe_member_call_expression":
		op.on = phpObjectWords(m, phpField(n, "object"))
	case "scoped_call_expression":
		scope := phpField(n, "scope")
		op.on = phpWords(s.classIndex().qualify(m, phpText(m, scope), scope.StartByte()))
	}
	if phpNamedWords(op) {
		return true
	}
	if n.Kind() != "member_call_expression" {
		return false
	}
	op.on = append(op.on, s.declaredClassWords(m, n)...)
	return phpNamedWords(op)
}

// declaredClassWords are the words of the classes that the class around n, or else the
// outermost function around it, names as a type or makes with new.
func (s *phpSet) declaredClassWords(m *phpModule, n *sitter.Node) []string {
	var scope *sitter.Node
outer:
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "class_declaration", "trait_declaration", "enum_declaration", "anonymous_class":
			scope = p
			break outer
		}
		if phpIsFunction(p) {
			scope = p
		}
	}
	if scope == nil {
		return nil
	}
	if s.classWords == nil {
		s.classWords = map[uintptr][]string{}
	}
	if words, ok := s.classWords[scope.Id()]; ok {
		return words
	}
	var words []string
	add := func(t *sitter.Node) {
		if t == nil {
			return
		}
		for _, name := range strings.FieldsFunc(phpText(m, t), func(r rune) bool { return r == '|' || r == '&' || r == '?' || r == '(' || r == ')' }) {
			words = append(words, phpWords(s.classIndex().qualify(m, strings.TrimSpace(name), t.StartByte()))...)
		}
	}
	phpWalk(scope, func(c *sitter.Node) {
		switch c.Kind() {
		case "simple_parameter", "property_promotion_parameter", "variadic_parameter", "property_declaration":
			add(phpField(c, "type"))
		case "object_creation_expression":
			add(phpClassNode(c))
		}
	})
	s.classWords[scope.Id()] = words
	return words
}

// phpStatementWord is a quick test before the rules of SQL statement text.
func phpStatementWord(text string) bool {
	lower := strings.ToLower(text)
	return slices.ContainsFunc([]string{"select", "insert", "update", "delete", "replace", "merge", "with", "create", "alter", "drop", "exec", "call", "where", "order", "values"},
		func(w string) bool { return strings.Contains(lower, w) })
}

// leadTo adds the functions that call these, also by a function of the language, and their
// callers. Code of a file is no function: it is an entry of its own.
func (u *phpFunctionUses) leadTo(holds map[string]bool) map[string]bool {
	reach, queue := maps.Clone(holds), slices.Sorted(maps.Keys(holds))
	for len(queue) > 0 {
		use := u.of(queue[0])
		queue = queue[1:]
		for _, caller := range append(slices.Clip(use.callers), use.byNameIn...) {
			if caller != "" && !reach[caller] {
				reach[caller] = true
				queue = append(queue, caller)
			}
		}
	}
	return reach
}
