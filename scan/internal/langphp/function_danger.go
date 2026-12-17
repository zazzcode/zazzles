package langphp

import (
	"maps"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// phpDangerousNames are the last names of the operations that the analyzers of this package
// record, for a function and for a method alike. Looking for them is how functionRoots
// starts at the dangerous calls: only the functions that hold one, and those that call
// them, are read as roots. A name that is missing here is still found in a route, but not in
// a function that the project does not call, so a new operation also belongs in
// TestEachOperationOfAFunctionThatNobodyCalls. A name too many costs time only.
var phpDangerousNames = func() map[string]bool {
	names := map[string]bool{}
	for op := range phpCommandOps {
		names[op] = true
	}
	for _, name := range strings.Fields("pcntl_exec " +
		"file_get_contents fopen readfile file file_put_contents unlink copy move_uploaded_file move " +
		"eval assert create_function template_from_string twig_template_from_string createtemplate " +
		"print header redirect unserialize curl_init curl_setopt curl_setopt_array " +
		"mysqli_query mysqli_real_query mysqli_multi_query mysqli_prepare query real_query multi_query exec prepare " +
		"createquery createnativequery executequery executestatement setdql setsql where andwhere orwhere having andhaving orhaving orderby addorderby groupby addgroupby " +
		"fromshellcommandline render renderview") {
		names[name] = true
	}
	return names
}()

// phpDangerousClasses are the classes whose object is itself the operation: new Process($c).
var phpDangerousClasses = map[string]bool{"process": true, "binaryfileresponse": true, "redirectresponse": true}

// dangerousFunctions returns the functions that hold a dangerous call, also one inside a
// closure of theirs: the flow of a function reads its closures too. A call that a route has
// a record of counts: the path through another function has records of its own.
func (s *phpSet) dangerousFunctions() map[string]bool {
	holds := map[string]bool{}
	for _, d := range s.functionUses().dangerous {
		for p := d.n.Parent(); p != nil; p = p.Parent() {
			if phpIsFunction(p) {
				holds[phpFunctionPlace(d.m, p)] = true
			}
		}
	}
	return holds
}

// phpDangerousNode reports an operation that an analyzer of this package can record: a call
// by its name, output, an include, a command in backticks, and the text of a database
// statement in any call.
func phpDangerousNode(m *phpModule, n *sitter.Node, kind string) bool {
	switch kind {
	case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression":
		name := strings.ToLower(phpText(m, phpCallee(n)))
		name = name[strings.LastIndexAny(name, `\>:`)+1:]
		if name == "parse" && n.Kind() == "scoped_call_expression" { // Yaml::parse
			return strings.HasSuffix(strings.ToLower(phpText(m, phpField(n, "scope"))), "yaml")
		}
		return phpDangerousNames[name]
	case "object_creation_expression":
		name := strings.ToLower(phpText(m, n.NamedChild(0)))
		return phpDangerousClasses[name[strings.LastIndex(name, `\`)+1:]]
	case "echo_statement", "print_intrinsic", "shell_command_expression",
		"include_expression", "include_once_expression", "require_expression", "require_once_expression":
		return true
	case "expression_statement": // <?= $x ?>
		return phpShortEcho(m, n)
	case "string", "encapsed_string":
		text := phpText(m, n)
		return len(text) < 4000 && phpStatementWord(text) && parse.SQLStatementText(parse.SQLTextLiteral(strings.Trim(text, `'"`))).Matched
	}
	return false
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
