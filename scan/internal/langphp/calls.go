package langphp

import (
	"path"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Calls, summaries and logging need several categories at the same site. Index their
// disjoint names once, so an unrelated call costs a single unsuccessful lookup.
type phpBuiltinCall struct {
	command, witness, conversion               bool
	nonContent, logNonContent, stringTransform bool
	transform                                  analysispacks.PHPOutputTransform
	summaryMin, summaryMax                     int
	content                                    *analysispacks.PHPContentEffect
}

var phpBuiltinCalls = func() map[string]*phpBuiltinCall {
	calls := map[string]*phpBuiltinCall{}
	for _, name := range analysispacks.PHPCommandCalls.Names() {
		row, _ := analysispacks.PHPCommandCalls.Get(name)
		calls[name] = &phpBuiltinCall{command: true, witness: row.Witness}
	}
	// Cache the summary bounds here so a summary needs no second pointer read.
	// A zero minimum leaves the effect out of the summary set.
	for _, name := range analysispacks.PHPContentEffects.Names() {
		row, _ := analysispacks.PHPContentEffects.Get(name)
		calls[name] = &phpBuiltinCall{
			content: &row, summaryMin: row.SummaryMin, summaryMax: row.SummaryMax,
		}
	}
	for _, name := range analysispacks.PHPOutputTransforms.Names() {
		row, _ := analysispacks.PHPOutputTransforms.Get(name)
		calls[name] = &phpBuiltinCall{witness: true, transform: row}
	}
	for _, name := range analysispacks.PHPShellQuotes.Names() {
		row, _ := analysispacks.PHPShellQuotes.Get(name)
		calls[name] = &phpBuiltinCall{witness: true, transform: analysispacks.PHPOutputTransform{
			Protection: row.Protection, Evidence: row.Evidence,
		}}
	}
	// Digest calls keep their direct switch below. Index just the two
	// unary helpers so other names still miss in summary lookups.
	for _, name := range analysispacks.PHPDigestCalls.Names() {
		row, _ := analysispacks.PHPDigestCalls.Get(name)
		if row.Witness {
			calls[name] = &phpBuiltinCall{witness: true}
		}
	}
	for _, name := range analysispacks.PHPValidators.Names() {
		row, _ := analysispacks.PHPValidators.Get(name)
		calls[name] = &phpBuiltinCall{nonContent: true, logNonContent: row.LogNonContent}
	}
	for _, name := range analysispacks.PHPNumberResults.Names() {
		row, _ := analysispacks.PHPNumberResults.Get(name)
		calls[name] = &phpBuiltinCall{
			witness: row.Witness, conversion: !row.Length,
			nonContent: row.Length, logNonContent: row.Length,
		}
	}
	for _, name := range analysispacks.PHPStringTransforms.Names() {
		row, _ := analysispacks.PHPStringTransforms.Get(name)
		calls[name] = &phpBuiltinCall{stringTransform: true, witness: row.Witness}
	}
	return calls
}()

// builtin reports whether a called name is the unshadowed builtin. A locally
// defined function with the same name never carries a builtin contract.
// Variables live in a separate namespace from functions, so a same-named
// variable (`$file = ...; file($file)`) never shadows a builtin; variable
// function calls (`$fn()`) carry a `$` callee and match no builtin name.
func (f *phpFlow) builtin(name string) bool {
	_, local := f.module.funcs[name]
	return !local
}

// callName returns the callee text of any call shape.
func (f *phpFlow) callName(n *sitter.Node) string {
	return phpText(f.module, phpCallee(n))
}

func (f *phpFlow) call(n *sitter.Node) phpValue {
	nodes := phpArgs(n)
	values := make([]phpValue, len(nodes))
	var all phpValue
	callback := n.Kind() == "function_call_expression" && phpLanguageCallback(f.callName(n))
	for i, a := range nodes {
		if callback && phpIsClosure(a) {
			continue // it gets the other arguments
		}
		values[i] = f.eval(a)
		all = phpCombine(all, values[i])
	}
	for i, a := range nodes {
		if callback && phpIsClosure(a) {
			values[i] = f.callback(a, all)
			all = phpCombine(all, values[i])
		}
	}
	if callback {
		f.namedCallbacks(n, nodes, values)
	}
	f.massAssignmentCall(n, nodes, values)
	recorded, expansions := 0, 0
	if f.report != nil {
		recorded = len(f.report.Uses)
	}
	if f.work != nil {
		expansions = *f.work
	}
	result := f.callValues(n, nodes, values, all)
	f.pageCall(n, nodes, values, result, f.work != nil && *f.work != expansions, recorded)
	// A call no contract recorded may still pass SQL statement text. A call that
	// expanded a helper of the repository passes it on: the operation, if there
	// is one, is inside, where the hook sees it.
	if f.work == nil || *f.work == expansions {
		f.sqlTextCall(n, nodes, values, result, recorded)
	}
	v := f.keyGuardCall(n, nodes, f.diagnosticCall(n, nodes, f.accountCall(n, nodes, values, result)))
	// A call result is not the string its argument was built as.
	v.pieces = nil
	return v
}

// callValues shares the native API models with compiled witness recipes; only
// argument evaluation differs between the two callers.
func (f *phpFlow) callValues(n *sitter.Node, nodes []*sitter.Node, values []phpValue, all phpValue) phpValue {
	name := f.callName(n)
	f.deserializationCall(n, nodes, values)
	if n.Kind() == "member_call_expression" {
		return f.methodCall(n, nodes, values)
	}
	if n.Kind() == "scoped_call_expression" {
		// Static calls resolve like namespaced builtins; only class-method
		// helpers are modeled, via the class method table.
		return f.staticCall(n, nodes, values)
	}
	qname := strings.TrimPrefix(name, "\\")
	if qname == "" {
		return all
	}
	if v, ok := f.phpConfigurationCall(n, qname, nodes, values); ok {
		return v
	}
	if f.phpLoggingFunction(n, qname, nodes, values) {
		return phpValue{}
	}
	if v, ok := f.symfonyUploadNameCall(n, qname, nodes, values); ok {
		return v
	}

	fixedHost := f.phpURLBuiltin(n, qname, nodes, values)
	if f.symfony == nil {
		f.plainConfiguredOutbound(n, qname, nodes, values)
	}

	// Procedural SQL operations.
	switch qname {
	case analysispacks.PHPMySQLiConnect:
		if f.builtin(analysispacks.PHPMySQLiConnect) {
			return phpValue{binding: "db_connection", driver: "mysqli", evidence: []analysis.Evidence{f.module.evidence("sink_binding", n)}}
		}
	case analysispacks.PHPMySQLiQuery, analysispacks.PHPMySQLiRealQuery,
		analysispacks.PHPMySQLiMultiQuery:
		if f.builtin(analysispacks.PHPMySQLiQuery) && len(values) >= 2 {
			return f.sql(n, nodes, values, values[0], values[1], qname)
		}
		if f.builtin(analysispacks.PHPMySQLiQuery) && len(values) == 1 {
			return f.sql(n, nodes, values, phpValue{}, values[0], qname)
		}
	case analysispacks.PHPMySQLiPrepare:
		if f.builtin(analysispacks.PHPMySQLiPrepare) && len(values) >= 2 {
			return f.sqlPrepare(n, nodes, values, values[0], values[1], "mysqli", "")
		}
	case analysispacks.PHPMySQLiRealEscapeString:
		if f.builtin(analysispacks.PHPMySQLiRealEscapeString) && len(values) >= 2 {
			// A value transform recorded as evidence, never a protection verdict.
			v := phpTransfer(values[1], f.module.evidence("escape_transform", n))
			v = phpProtect(v, "escaped_routine")
			return v
		}
	case analysispacks.PHPMySQLiFetchAssoc, analysispacks.PHPMySQLiFetchArray,
		analysispacks.PHPMySQLiFetchRow, analysispacks.PHPMySQLiFetchObject:
		if f.builtin(qname) && len(values) >= 1 {
			return f.sqlFetch(n, values[0])
		}
	}

	call := phpBuiltinCalls[qname]
	if call != nil {
		switch {
		case call.command && f.builtin(qname):
			return f.commandUse(n, qname, []string{"shell_command"}, values, nodes)
		case call.nonContent:
			return phpTransfer(phpProtect(all, "non_content"), f.module.evidence("non_content", n))
		case call.conversion && f.builtin(qname) && len(values) >= 1:
			at := f.module.evidence("numeric_conversion", n)
			return phpTransfer(phpNumeric(values[0], analysis.CommandValueNumber, at), at)
		case call.stringTransform && f.builtin(qname) && len(values) >= 1:
			v := phpTransfer(phpCombine(values[0], phpProtect(sliceFrom(values, 1), "unknown")), f.module.evidence("string_transform", n))
			return v
		case call.transform.Protection != "" && len(values) > 0 && f.builtin(qname):
			row := call.transform
			v := phpProtect(values[0], row.Protection)
			at := f.module.evidence(row.Evidence, n)
			if row.Transfer {
				v = phpTransfer(v, at)
			}
			v.escapes = append(v.escapes, at)
			if row.Flags {
				flags := ""
				if len(nodes) > 1 {
					flags = phpText(f.module, nodes[1])
				}
				v.gaps = append(v.gaps, f.gap("php_escape_flags", "escape function "+qname+" flags: "+flags, n))
			}
			return v
		}
	}
	switch qname {
	case "explode":
		if f.builtin(qname) && len(values) >= 2 {
			// Every element is a substring of the subject: same sources,
			// same protection, no literal identity.
			v := phpTransfer(values[1], f.module.evidence("string_split", n))
			v.literals, v.constant, v.fields = nil, false, nil
			return v
		}
	case "define":
		if f.builtin(qname) && len(nodes) >= 2 {
			if name, ok := phpStringLiteral(f.module, nodes[0]); ok {
				if text, ok := phpSQLText(values[1]); ok {
					f.defineConstant(name, text)
				}
			}
			return phpValue{}
		}
	case "dirname":
		if f.builtin(qname) && len(values) == 1 {
			if text, ok := phpSQLText(values[0]); ok {
				return phpValue{literals: []phpLiteral{{text: path.Dir(text)}}, constant: true, evidence: []analysis.Evidence{f.module.evidence("path_transform", n)}}
			}
		}
	case "isset", "empty":
		return phpTransfer(phpProtect(all, "non_content"), f.module.evidence("non_content", n))
	case "basename":
		if f.builtin(qname) && len(values) >= 1 {
			v := phpProtect(values[0], "component")
			v.escapes = append(v.escapes, f.module.evidence("path_transform", n))
			return v
		}
	case "realpath":
		if f.builtin(qname) && len(values) >= 1 {
			v := phpProtect(values[0], "resolved")
			v.escapes = append(v.escapes, f.module.evidence("path_transform", n))
			return v
		}
	case analysispacks.PHPMD5, analysispacks.PHPSHA1, analysispacks.PHPHash,
		analysispacks.PHPPasswordHash, analysispacks.PHPCRC32, analysispacks.PHPHashHMAC:
		return phpTransfer(phpProtect(all, "non_content"), f.module.evidence("non_content", n))
	case "sprintf":
		if f.builtin(qname) && len(values) >= 1 {
			return phpTransfer(phpSprintf(values), f.module.evidence("string_transform", n))
		}
	case "implode", "join":
		if f.builtin(qname) && len(values) >= 1 {
			// The result is every element joined by the separator: same
			// sources and protections, no literal identity.
			v := phpTransfer(all, f.module.evidence("string_transform", n))
			v.literals, v.constant, v.fields = nil, false, nil
			return v
		}
	case "str_replace", "str_ireplace":
		if f.builtin(qname) && len(values) >= 3 {
			// A finite literal deny-list that leaves a shell metacharacter
			// intact cannot protect a shell string; for every other sink the
			// removal's effect stays unknown.
			protection := "unknown"
			if removed, ok := f.literalRemovals(nodes[0], nodes[1]); ok && phpShellMetaSurvives(removed) {
				protection = phpShellDenylist
			}
			v := phpTransfer(phpDenylistProtect(values[2], protection), f.module.evidence("string_transform", n))
			v = phpCombine(v, phpProtect(phpCombine(values[0], values[1]), "unknown"))
			v.literals, v.constant = nil, false
			return v
		}
	case analysispacks.PHPJSONDecode:
		// Decoding the raw request body is how plain PHP reads a JSON
		// request: the decoded fields are request values (acquisition, not a
		// transform). Any other argument keeps the content-effect contract.
		if f.builtin(qname) && f.phpBuiltinEffectName(qname) && len(values) >= 1 && len(values) <= 4 && phpRequestBody(values[0]) {
			v := phpTransfer(values[0], f.module.evidence("json_body_decode", n))
			v.literals, v.constant, v.fields = nil, false, nil
			return v
		}
	case "preg_match":
		if f.builtin(qname) {
			f.bindRegexMatches(n, nodes, values)
			return phpTransfer(phpProtect(all, "unknown"), f.module.evidence("string_transform", n))
		}
	case analysispacks.PHPPregReplace, analysispacks.PHPStrIStr, analysispacks.PHPStrIPos,
		analysispacks.PHPStrPos, analysispacks.PHPStrStr, analysispacks.PHPSubstr:
		if f.builtin(qname) {
			// Replacement/removal transforms keep content with unknown effect.
			v := phpTransfer(phpProtect(all, "unknown"), f.module.evidence("string_transform", n))
			return v
		}
	case "array_search":
		return phpTransfer(phpProtect(all, "non_content"), f.module.evidence("non_content", n))
	case analysispacks.PHPFileGetContents:
		if len(values) >= 1 {
			if text, ok := phpStringLiteral(f.module, nodes[0]); ok && text == "php://input" {
				return f.source(n, "INPUT", "http.body", "")
			}
			if !fixedHost {
				f.pathUse(n, analysispacks.PHPFileGetContents, nodes, values, "php-filesystem-v1", "read")
			}
			// The returned content derives from the file the path selects:
			// path control is content control for downstream sinks (eval,
			// render). Keep the path's dependency paths with a read transfer
			// and drop literal identity — the content is not the path text.
			v := phpTransfer(values[0], f.module.evidence("file_read", n))
			v.literals = nil
			v.constant = false
			if len(v.deps) == 0 {
				v.unknown = true
			}
			return v
		}
	case analysispacks.PHPFOpen, analysispacks.PHPReadFile, analysispacks.PHPFile,
		analysispacks.PHPFilePutContents, analysispacks.PHPUnlink:
		if f.builtin(qname) && len(values) >= 1 {
			role := "read"
			switch qname {
			case analysispacks.PHPFilePutContents, analysispacks.PHPUnlink:
				role = "write"
			}
			if !fixedHost {
				f.pathUse(n, qname, nodes, values, "php-filesystem-v1", role)
			}
			if qname == analysispacks.PHPFilePutContents || qname == analysispacks.PHPUnlink {
				f.noteAuthzFile(n, qname, values)
			}
			return phpValue{unknown: true}
		}
	case "move_uploaded_file":
		if f.builtin(qname) && len(values) >= 2 {
			f.pathUse(n, qname, nodes, values, "php-upload-move-v1", "write")
			f.uploadUse(n, nodes, values)
			return phpValue{unknown: true}
		}
	case "template_from_string", "twig_template_from_string":
		if f.builtin(qname) && len(values) >= 2 {
			f.templateUse(n, qname, values[1], nodes[1])
			return phpValue{unknown: true}
		}
	case "eval":
		// eval parses as a function_call_expression in this grammar.
		if f.builtin("eval") && len(values) >= 1 {
			f.codeUse(n, "eval", values[0], nodes[0])
			return phpValue{}
		}
	case "assert":
		if f.builtin("assert") && len(values) >= 1 {
			if _, isString := phpStringLiteral(f.module, nodes[0]); isString || nodes[0].Kind() == "encapsed_string" || nodes[0].Kind() == "binary_expression" {
				v := values[0]
				v.gaps = append(v.gaps, f.gap("php_assert_string", "string assert evaluates its argument as code before PHP 8", n))
				f.codeUse(n, "assert", v, nodes[0])
				return phpValue{}
			}
			return phpTransfer(phpProtect(all, "non_content"), f.module.evidence("non_content", n))
		}
	case "create_function":
		if f.builtin(qname) && len(values) >= 2 {
			v := phpCombine(values[0], values[1])
			f.codeUse(n, "create_function", v, n)
			return phpValue{}
		}
	case "header":
		if f.builtin("header") && len(values) >= 1 {
			f.headerUse(n, nodes[0], values[0])
			return phpValue{}
		}
	case "print":
		if len(values) >= 1 {
			f.diagnosticOutput(n, values[0])
			f.render(n, values[0])
			return phpValue{}
		}
	default:
		if phpExitName(qname) {
			return phpValue{}
		}
	}

	// User-defined helper in this module (or a same-set module by name).
	if fn := f.helperFunction(qname); fn != nil {
		return f.boundHelper(n, &phpBoundCallable{module: f.module, fn: fn}, values)
	}
	// A same-named helper in any other module resolves only when unique.
	if target := f.uniqueFunction(qname); target != nil {
		return f.boundHelper(n, target, values)
	}

	if !strings.HasPrefix(qname, "$") {
		f.namedCall(n, phpValue{}, nodes, values)
	}
	if f.general && phpRequestName(qname) {
		return f.outsideRequest(n, phpConstantKey(values))
	}

	// Keep the fallback's dependency/protection/evidence shape. The table closes
	// only the missing content effect; it does not turn a transform into protection.
	if call != nil && call.content != nil && f.phpBuiltinEffectName(qname) &&
		len(values) >= call.content.MinArgs && len(values) <= call.content.MaxArgs && len(all.deps) > 0 {
		effect := call.content
		v := phpContentValue(all)
		if effect.MutatesArgument {
			f.invalidateContentReceiver(nodes[effect.Argument])
		}
		return phpTransfer(v, f.module.evidence("call_argument_dependency", n))
	}

	if len(all.deps) > 0 {
		v := phpProtect(all, "unknown")
		v = phpTransfer(v, f.module.evidence("call_argument_dependency", n))
		v.gaps = append(v.gaps, f.gap("php_call_unresolved", "unmodeled return/content effect: "+qname, n))
		// A function of PHP itself has a fixed meaning: vsprintf('%s', [$u]) returns $u.
		v.chosenByName = !phpBuiltinFunction(qname) && phpChosenByName(f.module, phpWords(qname), nodes, values)
		return v
	}
	if len(all.configured) > 0 {
		all.configured = all.configured.Transfer(f.module.evidence("configuration_transform", n), analysis.ConfiguredUnknownContent)
	}
	return all
}

// phpRequestBody reports a value that is exactly the raw request body read
// (php://input) with no transform.
func phpRequestBody(v phpValue) bool {
	if len(v.deps) == 0 {
		return false
	}
	for _, d := range v.deps {
		// "body" is the Symfony Request::getContent acquisition of the same bytes.
		if d.container != "INPUT" && d.container != "body" || d.protection != "raw" || d.key != "" {
			return false
		}
	}
	return true
}

// bindRegexMatches binds the matches array of preg_match($re, $subject, $m)
// for a literal $re: $m holds substrings of the subject, so its elements keep
// the subject's paths with a regex_match transfer.
func (f *phpFlow) bindRegexMatches(n *sitter.Node, nodes []*sitter.Node, values []phpValue) {
	m := f.module
	if len(nodes) < 3 || len(values) < 2 {
		return
	}
	name := phpVarName(m, nodes[2])
	if name == "" {
		return
	}
	if _, ok := phpStringLiteral(m, nodes[0]); !ok {
		return
	}
	pattern, flags, ok := analysispacks.PHPRegexLiteral(phpText(m, nodes[0]))
	if !ok {
		return
	}
	v := phpTransfer(values[1], m.evidence("regex_match", n))
	v.literals, v.constant, v.fields = nil, false, nil
	v.regex = &phpRegex{pattern: pattern, flags: flags, text: phpText(m, nodes[0]), call: m.evidence("guard", n)}
	f.markDirty(name)
	f.env[name] = v
}

// regexCapture reads group n of a literal preg_match's matches array and
// records the capture as a transform on each path (close-findings-gaps D-4).
func (f *phpFlow) regexCapture(v phpValue, group int, n *sitter.Node) phpValue {
	re := v.regex
	sub, ok := analysispacks.CaptureSubPattern(re.pattern, group)
	out := phpTransfer(v, f.module.evidence("regex_capture", n))
	out.regex = nil
	out.deps = append([]phpDep{}, out.deps...)
	for i := range out.deps {
		d := &out.deps[i]
		if !ok {
			d.protection = "unknown"
			continue
		}
		class := analysispacks.ClassifyCapture(sub, analysispacks.FlavorPCRE, re.flags)
		d.dep.Transforms = append(append([]analysis.ValueTransform{}, d.dep.Transforms...), analysis.ValueTransform{Kind: "regex_capture", At: parse.Span(f.module.file, n),
			Flavor: analysispacks.FlavorPCRE, Pattern: re.pattern, Flags: re.flags, Group: group, SubPattern: sub, Class: class.Class, Alphabet: class.Alphabet, Regex: re.text, Tests: []string{re.call.Text}})
		if d.protection == "raw" || d.protection == "" {
			d.protection, d.regexGuard = phpRegexCapture, re.call
		}
	}
	return out
}

func firstNamedChild(n *sitter.Node) *sitter.Node {
	if n == nil {
		return nil
	}
	for i := uint(0); i < n.NamedChildCount(); i++ {
		return n.NamedChild(i)
	}
	return nil
}

func phpOperator(m *phpModule, n *sitter.Node) string {
	for i := uint(0); i < n.ChildCount(); i++ {
		if c := n.Child(i); c != nil && !c.IsNamed() {
			return strings.TrimSpace(c.Utf8Text(m.src))
		}
	}
	return ""
}

// phpCallee resolves the callee node of any call shape for sink evidence.
func phpCallee(n *sitter.Node) *sitter.Node {
	if fn := phpField(n, "function"); fn != nil {
		return fn
	}
	return phpField(n, "name")
}

// phpBuiltinEffectName excludes namespaces and imported function aliases. The
// legacy parser indexes only top-level function names, so inspect declarations
// throughout the source set before assigning a builtin contract.
func (f *phpFlow) phpBuiltinEffectName(name string) bool {
	if strings.ContainsAny(name, "\\$") {
		return false
	}
	f.set.indexBuiltinEffects()
	return !f.set.builtinEffects["functions:"+f.module.file] && !f.set.builtinEffects[strings.ToLower(name)]
}
func (s *phpSet) indexBuiltinEffects() {
	if s.builtinEffects != nil {
		return
	}
	s.builtinEffects = map[string]bool{}
	for _, file := range s.files {
		m := s.modules[file]
		if m == nil {
			continue
		}
		phpWalk(m.tree.RootNode(), func(n *sitter.Node) {
			if n.Kind() == "function_definition" {
				s.builtinEffects[strings.ToLower(phpText(m, phpField(n, "name")))] = true
			}
			// Summary witnesses refuse namespaced modules ("module:"). An
			// unqualified call in a namespace falls back to the global
			// function unless a function of that name is declared (any
			// declaration excludes the name above) or imported here
			// ("functions:").
			if n.Kind() == "namespace_definition" || n.Kind() == "namespace_use_declaration" {
				s.builtinEffects["module:"+file] = true
			}
			if n.Kind() == "namespace_use_declaration" && strings.HasPrefix(strings.TrimSpace(phpText(m, n)), "use function") {
				s.builtinEffects["functions:"+file] = true
			}
		})
	}
}

// phpContentValue retains provenance while forgetting shape and protection
// that a transform or a reindexed container can no longer justify.
func phpContentValue(v phpValue) phpValue {
	v = phpProtect(v, "unknown")
	return phpValue{deps: v.deps, gaps: v.gaps, evidence: v.evidence, unknown: v.unknown, built: v.built}
}
func (f *phpFlow) invalidateContentReceiver(n *sitter.Node) {
	for n != nil && n.Kind() == "subscript_expression" {
		n, _ = phpSubscriptParts(n)
	}
	if n == nil || n.Kind() != "variable_name" {
		return
	}
	name := phpVarName(f.module, n)
	if v, ok := f.env[name]; ok {
		f.env[name] = phpContentValue(v)
		f.markDirty(name)
	}
}

// phpSprintf combines a sprintf format with its arguments. With a literal
// format made only of sequential %s and numeric conversions, each argument
// keeps its own protection (%s) or becomes numeric (%d, %u, %f, %F, %e, %E,
// %x, %X, %o, %b). Any other format leaves the arguments' effect unknown.
func phpSprintf(values []phpValue) phpValue {
	fallback := phpCombine(values[0], phpProtect(sliceFrom(values, 1), "unknown"))
	format, ok := phpSQLText(values[0])
	if !ok {
		return fallback
	}
	out := values[0]
	arg := 1
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i >= len(format) {
			return fallback
		}
		if format[i] == '%' {
			continue
		}
		// Flags, width and precision change padding only. A positional
		// argument (%1$s) or custom pad character is outside this subset.
		for i < len(format) && strings.IndexByte("+-0 .123456789", format[i]) >= 0 {
			i++
		}
		if i >= len(format) || arg >= len(values) {
			return fallback
		}
		switch format[i] {
		case 's':
			out = phpCombine(out, values[arg])
		case 'd', 'u', 'f', 'F', 'e', 'E', 'x', 'X', 'o', 'b':
			out = phpCombine(out, phpProtect(values[arg], "numeric"))
		default:
			return fallback
		}
		arg++
	}
	if arg != len(values) {
		return fallback
	}
	return out
}
