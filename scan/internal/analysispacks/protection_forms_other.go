package analysispacks

import "github.com/zazzcode/zazzles/scan/internal/analysis"

// otherForms are the redirect, SQL, NoSQL, command and SSRF rows.
var otherForms = []ProtectionForm{
	{ID: "redirect.js.fixed-origin", Summary: "a literal path prefix such as `'/account/'`", Kinds: []string{redirectKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "Build the destination as a string literal that starts with `/` and then a letter or digit, followed by the value, as in `res.redirect('/account/' + value)`. If you build a URL object instead, give it a constant origin: `new URL('/account/' + value, 'https://site.example')`.",
		Example:     express + "app.get('/continue', (req, res) => {\n  res.redirect('/account/' + req.query.section);\n});\n",
		Environment: "any", Contexts: []string{redirectSlot}, Effect: "fixed_origin", NeedsModel: false,
		Limit: "The scanner then records no open-redirect candidate. Also accepted, but not this form: `new URL(path, base)` with a base chosen by the request, which lets the request choose the origin. " +
			"Not recognized: `.href` of the URL object, a `let` binding, and a prefix of `/` alone.",
		Recognizer: "langjs.fixedOriginDestination"},
	{ID: "redirect.js.fixed-prefix", Summary: "the application's own absolute URL as prefix", Kinds: []string{redirectKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "Start the destination with the application's own absolute URL and a path, as in `res.redirect('https://site.example/account/' + value)`.",
		Example:     express + "app.get('/continue', (req, res) => {\n  res.redirect('https://site.example/account/' + req.query.section);\n});\n",
		Environment: "any", Contexts: []string{redirectSlot}, Effect: "fixed_origin", NeedsModel: false,
		Limit: "The scanner then records no open-redirect candidate. A prefix of `?` or `#` is accepted too and keeps the current page. " +
			"Also accepted, but not this form: any scheme, so `'javascript://x/' + value` is accepted; a browser refuses a `javascript:` target in a Location redirect, but Express also writes the destination as a link in the redirect body, which runs script when followed; and a tab or line break after a leading `/`, which browsers drop, so the value can start a `//host` destination. " +
			"Not recognized: an absolute origin without a following `/`.",
		Recognizer: "langjs.fixedLiteralPrefixRedirect"},
	{ID: "redirect.js.parsed-origin-compare", Summary: "`new URL(value)` with its origin compared to a fixed value", Kinds: []string{redirectKind}, Languages: []string{javascript}, Basis: ProtectionJudged,
		Form:        "`new URL(value, base)` or `new URL(value)` whose `origin` or `host` is compared with a fixed value on a branch that returns or throws before the redirect of the same value; the scanner records the guarded path and any predicate bypass facts.",
		Environment: "any", Contexts: []string{redirectSlot}, Effect: "model_judged", NeedsModel: true,
		Limit:      "Protected needs the model's parsed_origin_check answer with complete coverage and no recorded predicate bypass, such as a comparison with a request value.",
		Recognizer: "judge.applyInterpreterPolicy"},
	{ID: "redirect.js.table-lookup", Summary: "a destination looked up in a constant table", Kinds: []string{redirectKind}, Languages: []string{javascript}, Basis: ProtectionNotRecognized,
		Form:        "A destination read from a constant object or `Map` by a request key.",
		Environment: "any", Contexts: []string{}, Effect: "none",
		Limit: "The lookup is not read as a fixed set of destinations; the path stays raw or unknown."},
	{ID: "sql.js.bound-parameters", Summary: "request values only as bound parameters", Kinds: []string{"sql_query_candidate"}, Languages: []string{javascript}, Basis: ProtectionJudged,
		Form:        "A SQL statement-text record (contract sql-text-v1) whose request values reach only the sql_parameters slot, the arguments passed apart from the statement text, with no interpolation in that text.",
		Environment: "any", Contexts: []string{SQLTextParametersSlot}, Effect: "bound_parameter", NeedsModel: true,
		Limit:      "Bound values keep the record from being Confirmed on an injection answer alone, and Protected needs the model's runs_sql and data_only answers.",
		Recognizer: "judge.applySQLTextPolicy"},
	{ID: "nosql.js.mongodb-data-only", Summary: "request values only as scalar data", Kinds: []string{"nosql_query_candidate"}, Languages: []string{javascript}, Basis: ProtectionJudged,
		Form:        "A native MongoDB driver operation (receiver derived from the mongodb package) where each request value arrives only as a compared primitive, an operand of $eq, $in or $literal, a number, one complete literal or one of the alternatives the code lists.",
		Environment: "server", Contexts: []string{}, Effect: "model_judged", NeedsModel: true,
		Limit:      "Protection rests on the model answering request_control data_only and operation database_query; the scanner's operand facts are evidence, not a protection fact.",
		Recognizer: "judge.applyDocumentPolicy"},
	{ID: "command.js.guard-contracts", Summary: "a rejecting control before the process call", Kinds: []string{"command_execution_candidate"}, Languages: []string{javascript}, Basis: ProtectionJudged,
		Form:        "A control that dominates the process call on every request-derived operand path and stops the request for values it does not allow; the scanner records the control and, for a recognised guard (numeric test, integer conversion, anchored or unanchored regex, allow-list membership), what it accepts.",
		Environment: "server", Contexts: []string{}, Effect: "model_judged", NeedsModel: true,
		Limit:      "The scanner never decides adequacy: Protected needs every applicable facet answered protected or constrained with complete coverage, and an allow-list contract is recognised by its call text, not by the list's content.",
		Recognizer: "judge.applyCommandPolicy"},
	{ID: "ssrf.js.host-allowlist", Summary: "a parsed URL checked against a host allow-list", Kinds: []string{"ssrf_candidate"}, Languages: []string{javascript}, Basis: ProtectionJudged,
		Form:        "The same destination value parsed as a URL with its scheme and host compared against trusted constants on a branch that stops the request before the outbound call, with redirects disabled or unable to leave the permitted hosts.",
		Environment: "server", Contexts: []string{analysis.OutboundSlotDestination}, Effect: "model_judged", NeedsModel: true,
		Limit:      "The scanner records the guarded paths; whether the check restricts the host, and how redirects are configured, are the model's answers.",
		Recognizer: "judge.applySSRFPolicy"},
}
