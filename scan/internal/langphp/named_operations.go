package langphp

import (
	_ "embed"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// A named operation is a call of a package that was not read: redirect($url), $client->get($url),
// new HtmlResponse($html). What it does is taken from the words of its name, of the object
// or class that it is called on, and from the value that it gets. So no package is named
// here. The record has the limit operation_from_name: the model sees the code and decides,
// and the result is never Protected. A call whose function is in the project is not read
// here: its body is.
type namedOperation struct {
	call, callee *sitter.Node
	name         string
	// own are the words of the name, on those of what it is called on.
	own, on []string
	typed   bool // on is the type of the object, not the name of a variable
	created bool // new X(...)
	origin  phpValue
	nodes   []*sitter.Node
	values  []phpValue
}

// namedCall records a call that is known by its name only. receiver is the value of the
// object of a method.
func (f *phpFlow) namedCall(n *sitter.Node, receiver phpValue, nodes []*sitter.Node, values []phpValue) {
	if f.report == nil || !slices.ContainsFunc(values, func(v phpValue) bool { return len(v.deps) > 0 }) {
		return
	}
	m := f.module
	op := namedOperation{call: n, callee: phpCallee(n), name: f.callName(n), origin: receiver, nodes: nodes, values: values}
	switch n.Kind() {
	case "function_call_expression":
		if phpBuiltinFunction(op.name) && f.set.phpDeserializationBuiltin(m, op.callee) {
			return // syslog($level, $text) is PHP's own
		}
	case "member_call_expression":
		if d := receiver.classDecl; d != nil {
			if _, fn, _, _ := f.set.classIndex().method(d, op.name); fn != nil {
				return
			}
		}
		op.on = phpObjectWords(m, phpField(n, "object"))
		if receiver.class != "" && receiver.classDecl == nil {
			if phpBuiltinClass(receiver.class) {
				return // a method of a class of PHP: $file->openFile($mode) of SplFileInfo
			}
			op.on, op.typed = phpWords(receiver.class), true
		}
	case "scoped_call_expression":
		scope := phpField(n, "scope")
		class := f.set.classIndex().qualify(m, phpText(m, scope), scope.StartByte())
		if phpBuiltinClass(class) {
			return
		}
		op.on = phpWords(class)
	}
	f.namedUse(op)
}

// namedCreation does the same for new X(...) where X is not a class of the project.
func (f *phpFlow) namedCreation(n *sitter.Node, class string, nodes []*sitter.Node, values []phpValue) {
	callee := phpClassNode(n)
	if callee == nil || class == "" || len(f.set.classIndex().byName[strings.ToLower(class)]) > 0 || phpBuiltinClass(class) {
		return // new SplFileObject($path) is PHP's own
	}
	last := class[strings.LastIndex(class, `\`)+1:]
	f.namedUse(namedOperation{call: n, callee: callee, name: last, own: phpWords(last), created: true, nodes: nodes, values: values})
}

// phpBuiltins are the functions, classes and interfaces of PHP itself and of its bundled
// extensions, in lower case; a function ends with (). Their meaning is fixed, so they are
// never read by their name: what one of them does is known or it is not an operation. The
// list is made by PHP 8.6 with its bundled extensions:
//
//	php -r '$n = array_map(fn($f) => strtolower($f) . "()", get_defined_functions()["internal"]); foreach (array_merge(get_declared_classes(), get_declared_interfaces()) as $c) { if ((new ReflectionClass($c))->isInternal()) $n[] = strtolower($c); } $n = array_unique($n); sort($n); echo implode("\n", $n), "\n";'
//
//go:embed php_builtins.txt
var phpBuiltinsText string

var phpBuiltins = sync.OnceValue(func() map[string]bool {
	out := map[string]bool{}
	for _, name := range strings.Fields(phpBuiltinsText) {
		out[name] = true
	}
	return out
})

// phpBuiltinClass reports a class or interface of PHP itself: \SplFileObject.
func phpBuiltinClass(name string) bool {
	return phpBuiltins()[strings.ToLower(strings.TrimPrefix(name, `\`))]
}

// phpBuiltinFunction reports a function of PHP itself: syslog.
func phpBuiltinFunction(name string) bool {
	return phpBuiltins()[strings.ToLower(strings.TrimPrefix(name, `\`))+"()"]
}

func (f *phpFlow) namedUse(op namedOperation) {
	if op.own == nil {
		op.own = phpWords(op.name)
	}
	if f.report == nil || len(op.nodes) == 0 || len(op.values) < len(op.nodes) || !phpNamedWords(op) {
		return
	}
	before := len(f.report.Uses)
	for _, record := range []func(namedOperation) bool{f.namedRedirect, f.namedHTTPRequest, f.namedFile, f.namedHTML, f.namedLog} {
		if record(op) {
			break
		}
	}
	for i := before; i < len(f.report.Uses); i++ {
		u := &f.report.Uses[i]
		u.Gaps = append(u.Gaps, analysis.OperationFromNameGap(op.name, u.Sink.Span))
	}
}

// phpNamedWords reports a call whose words can make it a named operation: what the
// recorders below ask of the name and of the object, before they read the values. namedUse
// asks it first, and phpDangerousNode asks it to find the functions that hold such a call.
// So a word that a recorder starts to read belongs here, or a function that nobody calls
// loses its record. op needs call, name, own, on and created.
func phpNamedWords(op namedOperation) bool {
	own, on := op.own, op.on
	if phpHas(on, "request") && !phpHas(on, "client") {
		return false // $request->get($name) and $request->file($name) read the request
	}
	function := op.call.Kind() == "function_call_expression"
	// namedRedirect
	if phpHas(own, "header", "headers", "response") || phpHas(on, "header", "headers") || phpRedirectWord(own) ||
		phpHas(own, "location") && (phpHas(on, "response") || phpRedirectWord(on)) ||
		phpRedirectWord(on) && phpHas(own, "to", "away", "guest", "intended", "secure", "url") {
		return true
	}
	// namedHTTPRequest
	method := strings.TrimSuffix(strings.ToLower(op.name[strings.LastIndexAny(op.name, `\>:`)+1:]), "async")
	switch {
	case op.created:
	case function && phpHas(own, "get", "post", "put", "patch", "delete", "head", "request", "fetch"):
		return true
	case !function && (phpHTTPVerb(method) != "" || method == "request"):
		return true
	}
	// namedFile
	if !phpHas(own, "exception", "upload", "uploaded") && !phpHas(on, "cache") {
		switch {
		case op.created && phpHas(own, "file", "download", "open"),
			function && phpHas(own, "file", "download"),
			!op.created && !function && phpHas(own, "file", "download", "stream"),
			!op.created && !function && (phpHas(on, "filesystem") || op.call.Kind() == "scoped_call_expression" && phpHas(on, "file")) &&
				phpHas(own, "get", "put", "read", "write", "dump", "append", "delete", "remove", "copy", "move"):
			return true
		}
	}
	// namedHTML
	if phpHas(own, "response") || phpHas(on, "response") || phpHas(on, "body") && phpHas(own, "write") {
		return true
	}
	// namedLog
	switch {
	case op.created:
		return false
	case function:
		return !strings.EqualFold(op.name, "log") && !phpHas(own, "in", "out") && phpHas(own, "log", "logs", "logger", "logging", "syslog")
	}
	switch method {
	case "debug", "info", "notice", "warning", "warn", "error", "critical", "alert", "emergency", "log", "write", "record":
		return phpHas(on, "log", "logs", "logger", "logging", "syslog")
	}
	return false
}

// namedRedirect finds redirect($url), redirect()->away($url), new RedirectResponse($url),
// and a header Location. A Location header needs a call that says header or headers, in its
// name or in that of its object, or a call whose name says response or redirect; there an
// array of headers, written in the call or held in a variable, comes after the body.
// where('location', $city) and response()->json(['location' => $x]) are data. A Refresh
// header whose text holds url= sends the browser on as Location does. A word that starts
// with redirect counts: Redirector.
func (f *phpFlow) namedRedirect(op namedOperation) bool {
	use := func(node *sitter.Node, v phpValue) bool {
		if !phpChoosesHost(v, true) {
			return false
		}
		f.recordPHPRedirect(op.call, op.callee, node, v, op.name, analysispacks.NamedRedirectContract,
			"Destination of a call whose name or header says that it redirects; the package was not read.")
		return true
	}
	headers := phpHas(op.own, "header", "headers") || phpHas(op.on, "header", "headers")
	response := phpHas(op.own, "response") || phpRedirectWord(op.own)
	for i, node := range op.nodes {
		if !headers && !response {
			break
		}
		v := op.values[i]
		if header, ok := phpSQLText(v); ok && i+1 < len(op.nodes) {
			if strings.EqualFold(header, "location") {
				return use(op.nodes[i+1], op.values[i+1])
			}
			if to, ok := phpRefreshTarget(op.values[i+1]); ok && strings.EqualFold(header, "refresh") {
				return use(op.nodes[i+1], to)
			}
		}
		for key, field := range v.fields {
			if strings.EqualFold(key, "location") && (headers || i > 0) {
				return use(node, field)
			}
			if to, ok := phpRefreshTarget(field); ok && strings.EqualFold(key, "refresh") && (headers || i > 0) {
				return use(node, to)
			}
		}
		if lead, rest := phpLead(v); len(lead) >= len("location:") && len(v.pieces) > 0 && strings.EqualFold(lead[:len("location:")], "location:") && rest {
			v.pieces = append([]phpPiece{{text: strings.TrimSpace(lead[len("location:"):])}}, v.pieces[phpLeadPieces(v):]...)
			return use(node, v)
		}
	}
	// withLocation($u), setLocation($u) of a response or redirect, and $this->response->location($u)
	located := phpHas(op.own, "location") && (phpHas(op.own, "with", "set") && (headers || phpHas(op.on, "response") || phpRedirectWord(op.on)) ||
		len(op.own) == 1 && phpHas(op.on, "response"))
	named := located || phpRedirectWord(op.own) && !phpHas(op.own, "is", "has", "get", "add", "route")
	if phpRedirectWord(op.on) && phpHas(op.own, "to", "away", "guest", "intended", "secure", "url") {
		named = true
	}
	return named && op.nodes[0].Kind() != "array_creation_expression" && use(op.nodes[0], op.values[0])
}

// phpRedirectWord reports a word that starts with redirect: redirect, Redirector, redirection.
func phpRedirectWord(words []string) bool {
	return slices.ContainsFunc(words, func(w string) bool { return strings.HasPrefix(w, "redirect") })
}

// phpRefreshTarget is the address in the text of a Refresh header: '0; url=' . $u gives $u.
// The fixed text in front has to hold url=.
func phpRefreshTarget(v phpValue) (phpValue, bool) {
	lead, rest := phpLead(v)
	at := strings.Index(strings.ToLower(lead), "url=")
	if at < 0 || !rest || len(v.pieces) == 0 {
		return phpValue{}, false
	}
	v.pieces = append([]phpPiece{{text: strings.TrimSpace(lead[at+len("url="):])}}, v.pieces[phpLeadPieces(v):]...)
	return v, true
}

// namedHTTPRequest finds $client->get($url), $http->request('GET', $url), Http::post($url)
// and wp_remote_get($url). A cache, a collection and a repository also have get($key), so
// the object has to be a client, or the value has to start with http.
func (f *phpFlow) namedHTTPRequest(op namedOperation) bool {
	if op.created {
		return false
	}
	i := 0
	if verb, ok := phpSQLText(op.values[0]); ok && phpHTTPVerb(verb) != "" && len(op.nodes) > 1 {
		i = 1
	}
	v := op.values[i]
	if op.nodes[i].Kind() == "array_creation_expression" || !phpChoosesHost(v, false) || !slices.ContainsFunc(v.deps, func(d phpDep) bool { return d.dep.Source.Kind == "input_source" }) {
		return false // $search->get(['index' => 'users', 'id' => $id]) gets no URL
	}
	method := strings.TrimSuffix(strings.ToLower(op.name), "async")
	asks := phpHTTPVerb(method) != "" || method == "request"
	// A type Predis\Client or HttpCache is no HTTP client. A variable $client can be one.
	client := (phpHas(op.on, "http", "curl") || phpHas(op.on, "client") && !op.typed) && !phpHas(op.on, "cache", "session")
	if op.call.Kind() == "function_call_expression" {
		client = phpHas(op.own, "http", "curl", "remote")
		asks = phpHas(op.own, "get", "post", "put", "patch", "delete", "head", "request", "fetch")
	}
	if lead, _ := phpLead(v); !asks || !client && lead == "" {
		return false
	}
	f.phpDestinationUse(op.call, op.nodes[i], op.name, analysispacks.PackageHTTPClientContract, v, false)
	u := &f.report.Uses[len(f.report.Uses)-1]
	for _, e := range f.packageLines(op) {
		u.Context = append(u.Context, e)
		u.Completeness.Evidence["sink_binding"] = append(u.Completeness.Evidence["sink_binding"], e)
	}
	return true
}

// namedFile finds $response->download($path), new FileResponse('/data/' . $name),
// File::get($path) and send_file($path). $pdf->download($name) gives a name to the browser, so a
// text without a directory in front needs an object that surely has files.
func (f *phpFlow) namedFile(op namedOperation) bool {
	v := op.values[0]
	lead, _ := phpLead(v)
	if !phpTextFromOutside(v) || strings.Contains(lead, "://") || phpHas(op.own, "exception", "upload", "uploaded") || phpHas(op.on, "cache") {
		return false
	}
	file := phpHas(op.own, "file", "download", "stream")
	sure := file && phpHas(op.on, "response", "file", "filesystem")
	switch {
	case op.created:
		file = phpHas(op.own, "file", "download", "open")
		sure = file && phpHas(op.own[len(op.own)-1:], "file", "object", "response", "stream")
	case op.call.Kind() == "function_call_expression":
		file = phpHas(op.own, "file", "download") // stream_filter_remove($filter)
		sure = file && phpHas(op.own, "send", "read", "serve", "write", "delete", "remove")
	case phpHas(op.on, "filesystem") || op.call.Kind() == "scoped_call_expression" && phpHas(op.on, "file"):
		sure = phpHas(op.own, "get", "put", "read", "write", "dump", "append", "delete", "remove", "copy", "move")
		file = sure
	}
	if !file || !sure && !strings.Contains(lead, "/") || lead != "" && !strings.Contains(lead, "/") {
		return false
	}
	role := "read"
	if phpHas(op.own, "put", "write", "dump", "append", "delete", "remove") {
		role = "write"
	}
	f.pathUse(op.call, op.name, op.nodes[:1], op.values[:1], analysispacks.PHPNamedFileContract, role)
	return true
}

var phpMarkup = regexp.MustCompile(`<[A-Za-z!/][^<]*`)

// namedHTML finds a text with markup and a value that a response gets:
// response('<b>' . $name), $response->getBody()->write("<b>$name</b>"), new HtmlResponse($html).
// A call that the reader of a framework records itself is left to it: new Response($html) of
// Symfony in a Symfony project.
func (f *phpFlow) namedHTML(op namedOperation) bool {
	if !phpHas(append(slices.Clone(op.own), op.on...), "response") && !(phpHas(op.on, "body") && phpHas(op.own, "write")) || f.recordedAt(op.call) {
		return false
	}
	for _, v := range op.values {
		for key, field := range v.fields {
			if media, ok := phpSQLText(field); ok && strings.EqualFold(key, "content-type") && !strings.Contains(strings.ToLower(media), "html") {
				return false
			}
		}
	}
	for i, node := range op.nodes {
		if f.markupUse(op.call, node, op.values[i]) {
			return true
		}
	}
	return false
}

// recordedAt reports an HTML record of this entry whose operation is the call n.
func (f *phpFlow) recordedAt(n *sitter.Node) bool {
	span := parse.Span(f.module.file, n)
	return slices.ContainsFunc(f.report.Uses, func(u analysis.CandidateUse) bool {
		return u.Kind == "xss_candidate" && u.InvocationContextID == f.invocation.ID && u.Sink.Span == span
	})
}

// returnedHTML records the text with markup that the handler of a route returns. Most
// frameworks send such a text as HTML. In a function that the project does not call, the
// text has to hold a value read from a request (returned_html.go).
func (f *phpFlow) returnedHTML(n *sitter.Node, v phpValue) {
	if !f.general || f.depth > 0 || f.include > 0 || f.report == nil || len(v.deps) == 0 || f.entry.HTTP == nil && (f.entry.Function == nil || !holdsRequest(v)) {
		return
	}
	switch n.Kind() {
	case "binary_expression", "encapsed_string", "heredoc", "variable_name", "parenthesized_expression", "conditional_expression":
	case "function_call_expression":
		if sqlTextBuiltinName(f.module, n) != "sprintf" {
			return
		}
	default:
		return
	}
	if f.entry.HTTP == nil {
		v.gaps = append(slices.Clip(v.gaps), analysis.ReturnedTextGap(parse.Span(f.module.file, n)))
	}
	f.markupUse(n, n, v) // the entry says framework_unknown or function_origin_unread
}

func (f *phpFlow) markupUse(at, node *sitter.Node, v phpValue) bool {
	if node.Kind() == "array_creation_expression" || !slices.ContainsFunc(v.deps, func(d phpDep) bool {
		return d.protection != "encoded" && d.protection != "numeric" && d.protection != "non_content"
	}) {
		return false
	}
	pieces, _ := f.sqlTextRootRead(f.module, node, at.StartByte())
	text := ""
	for _, p := range pieces {
		text += p.Text
	}
	if !phpMarkup.MatchString(text) {
		return false
	}
	before := len(f.report.Uses)
	f.recordXSS(f.module.evidence("html_output", at), v, "html_text", f.pathContexts(node, v, ""))
	if len(f.report.Uses) == before {
		return false
	}
	f.report.Uses[before].APIModel = analysispacks.XSSContract(analysispacks.NamedHTMLContract, "")
	return true
}

// namedLog finds $logger->info($text), Log::error($text) and write_log($text). A record
// needs a name that says secret, as for every log call.
func (f *phpFlow) namedLog(op namedOperation) bool {
	words := op.on
	switch {
	case op.created:
		return false
	case op.call.Kind() == "function_call_expression":
		if strings.EqualFold(op.name, "log") || phpHas(op.own, "in", "out") {
			return false // a number, a login
		}
		words = op.own
	default:
		switch strings.ToLower(op.name) {
		case "debug", "info", "notice", "warning", "warn", "error", "critical", "alert", "emergency", "log", "write", "record":
		default:
			return false
		}
	}
	if !phpHas(words, "log", "logs", "logger", "logging", "syslog") {
		return false
	}
	var written phpValue
	for i, v := range op.values {
		v.configured = nil // what a configured secret does in a log of a package is not read
		written = phpCombine(written, phpSlot(phpTransfer(v, f.module.evidence("log_argument", op.nodes[i])), "message"))
	}
	f.phpLogUse(op.call, written, op.nodes...)
	return true
}

// packageLines are the lines that make or import the object of a call.
func (f *phpFlow) packageLines(op namedOperation) []analysis.Evidence {
	var out []analysis.Evidence
	for _, e := range op.origin.evidence {
		if e.Kind == "object_creation" {
			e.Kind = "sink_binding"
			out = append(out, e)
		}
	}
	names := []string{phpText(f.module, phpField(op.call, "scope")), op.origin.class[strings.LastIndex(op.origin.class, `\`)+1:]}
	for _, n := range f.set.functionUses().imports[f.module.file] {
		if phpImports(phpText(f.module, n), names) {
			out = append(out, f.module.evidence("sink_binding", n))
		}
	}
	return out
}

// phpObjectWords are the words of the names in a chain: $this->http->withToken($t) has
// http, with and token. A text in a call names what it gives: $container->get('logger').
func phpObjectWords(m *phpModule, n *sitter.Node) []string {
	var out []string
	for n != nil {
		switch n.Kind() {
		case "variable_name":
			if name := phpVarName(m, n); name != "this" {
				out = append(out, phpWords(name)...)
			}
			return out
		case "member_access_expression", "nullsafe_member_access_expression":
			out = append(out, phpWords(phpText(m, phpField(n, "name")))...)
			n = phpField(n, "object")
		case "member_call_expression", "nullsafe_member_call_expression", "function_call_expression", "scoped_call_expression":
			name, text, named := phpText(m, phpCallee(n)), "", false
			if args := phpArgs(n); len(args) == 1 {
				text, named = phpStringLiteral(m, args[0])
			}
			if phpHTTPVerb(name) != "" && !(named && !strings.ContainsAny(text, "/:")) {
				return out // what a request returned is no client: Http::get($url)->collect()->get($key)
			}
			out = append(out, phpWords(name)...)
			if named {
				out = append(out, phpWords(text)...)
			}
			out = append(out, phpWords(phpText(m, phpField(n, "scope")))...)
			n = phpField(n, "object")
		case "parenthesized_expression":
			n = n.NamedChild(0)
		case "object_creation_expression":
			return append(out, phpWords(phpText(m, phpClassNode(n)))...)
		default:
			return out
		}
	}
	return out
}

func phpClassNode(n *sitter.Node) *sitter.Node {
	for i := uint(0); i < n.NamedChildCount(); i++ {
		switch c := n.NamedChild(i); c.Kind() {
		case "name", "qualified_name", "relative_name":
			return c
		}
	}
	return nil
}

// phpWords splits a name into its words in lower case: HtmlResponse, wp_remote_get, GuzzleHttp\Client.
func phpWords(name string) []string {
	var out []string
	var word []rune
	end := func() {
		if len(word) > 0 {
			out = append(out, strings.ToLower(string(word)))
		}
		word = nil
	}
	runes := []rune(name)
	for i, c := range runes {
		switch {
		case !unicode.IsLetter(c) && !unicode.IsDigit(c):
			end()
			continue
		case unicode.IsUpper(c) && i > 0 && (unicode.IsLower(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1])):
			end()
		}
		word = append(word, c)
	}
	end()
	return out
}

func phpHas(words []string, any ...string) bool {
	return slices.ContainsFunc(words, func(w string) bool { return slices.Contains(any, w) })
}

// phpLead is the fixed text that a value starts with. rest says that a value follows it.
func phpLead(v phpValue) (lead string, rest bool) {
	if len(v.pieces) == 0 {
		return phpPrefixOf(v), len(v.deps) > 0
	}
	i := phpLeadPieces(v)
	for _, p := range v.pieces[:i] {
		lead += p.text
	}
	return lead, i < len(v.pieces)
}

func phpLeadPieces(v phpValue) int {
	if i := slices.IndexFunc(v.pieces, func(p phpPiece) bool { return p.dynamic }); i >= 0 {
		return i
	}
	return len(v.pieces)
}

// phpTextFromOutside reports a value that can hold text from outside: not a number, not a
// fact about the text.
func phpTextFromOutside(v phpValue) bool {
	return slices.ContainsFunc(v.deps, func(d phpDep) bool { return d.protection != "numeric" && d.protection != "non_content" })
}

// phpChoosesHost reports that outside text chooses where a URL goes: it is the start of the
// URL, or it stands where the host is. In the path of a fixed host, or after a name, it
// does not. A browser also leaves the site for "/" . "/evil.org".
func phpChoosesHost(v phpValue, browser bool) bool {
	lead, rest := phpLead(v)
	if !rest || v.chosenByName {
		return false // route('posts.show', $post): the fixed name chooses the destination
	}
	if i := phpLeadPieces(v); i < len(v.pieces) {
		first := v.pieces[i].val
		if !phpTextFromOutside(first) {
			return false // $base . '/a?b=' . $value
		}
	}
	switch lower := strings.ToLower(lead); {
	case !phpTextFromOutside(v):
		return false
	case lead == "":
		return true
	case strings.HasPrefix(lower, "http:") || strings.HasPrefix(lower, "https:") || strings.HasPrefix(lower, "ftp:") || browser && lower[0] == '/':
		return !phpFixedAuthority(lead) && !(browser && phpFixedRedirectPrefix(lead))
	}
	return false
}
