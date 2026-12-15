package analysispacks

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// Protection-form bases. A recognized form is one a recognizer records as the
// protection fact its family's policy requires; a judged form is one the
// scanner supplies evidence for and the decision model decides; a
// not-recognized form is a common repair no recognizer accepts.
const (
	ProtectionRecognized    = "recognized"
	ProtectionJudged        = "judged"
	ProtectionNotRecognized = "not_recognized"
)

// ProtectionForm is one catalog row: a JS/TS repair shape and what a rescan
// records for it. Form, Environment and Limit state every condition the
// recognizer needs; a row is never wider than the code that owns it.
type ProtectionForm struct {
	ID          string   `json:"id"`
	Kinds       []string `json:"kinds"`
	Languages   []string `json:"languages"`
	Basis       string   `json:"basis"`
	Library     string   `json:"library"`
	Methods     []string `json:"methods"`
	Form        string   `json:"form"`
	Environment string   `json:"environment"`
	Contexts    []string `json:"contexts"`
	Effect      string   `json:"effect"`
	NeedsModel  bool     `json:"needs_model"`
	Limit       string   `json:"limit"`
	Recognizer  string   `json:"recognizer"`
	// mode is the string verifiedOutputProtection returns for a library row.
	mode string
}

// RecognizerMode returns the mode the JS output-protection recognizer returns
// for a recognized XSS library row, and "" for every other row.
func (p ProtectionForm) RecognizerMode() string { return p.mode }

// XSSOutputContexts returns the single output contexts the JS XSS adapters
// record. "unknown" and "mixed" are not single contexts.
func XSSOutputContexts() []string {
	return []string{"html_text", "html_attribute", "unquoted_attribute", "url", "script", "style", "html_tag", "active_attribute", "template_code"}
}

const (
	xssKind         = "xss_candidate"
	pathKind        = "path_traversal_candidate"
	redirectKind    = "open_redirect_candidate"
	redirectSlot    = "destination"
	javascript      = "javascript"
	verifiedOutput  = "langjs.verifiedOutputProtection"
	replacementRule = "langjs.replacementMode"
	directCallShape = "called directly by its local name with exactly one argument and nothing else between the parentheses, not shadowed at the call and never reassigned in the module"
	memberCallShape = "with exactly one argument and nothing else between the parentheses, on a binding that is not shadowed at the call and never reassigned in the module"
	helperLimit     = "a call inside a project helper counts only when the scanner follows the value into that helper, which depends on how the helper is defined and called"
	memberChain     = "the recognizer also accepts any member chain after a named binding, such as `name.bind(null)(value)`, which is not this form"
	htmlEncodeLimit = "Entity encoding protects only HTML text and quoted non-active attributes; the recognizer does not check that the installed library exports the method; " + memberChain + "; " + helperLimit + "."
)

// protectionForms is the phase A JS/TS catalog; ProtectionForms sorts it by ID.
var protectionForms = []ProtectionForm{
	{ID: "command.js.guard-contracts", Kinds: []string{"command_execution_candidate"}, Languages: []string{javascript}, Basis: ProtectionJudged,
		Form:        "A control that dominates the process call on every request-derived operand path and stops the request for values it does not allow; the scanner records the control and, for a recognised guard (numeric test, integer conversion, anchored or unanchored regex, allow-list membership), what it accepts.",
		Environment: "server", Contexts: []string{}, Effect: "model_judged", NeedsModel: true,
		Limit:      "The scanner never decides adequacy: Protected needs every applicable facet answered protected or constrained with complete coverage, and an allow-list contract is recognised by its call text, not by the list's content.",
		Recognizer: "judge.applyCommandPolicy"},
	{ID: "nosql.js.mongodb-data-only", Kinds: []string{"nosql_query_candidate"}, Languages: []string{javascript}, Basis: ProtectionJudged,
		Form:        "A native MongoDB driver operation (receiver derived from the mongodb package) where each request value arrives only as a compared primitive, an operand of $eq, $in or $literal, a number, one complete literal or one of the alternatives the code lists.",
		Environment: "server", Contexts: []string{}, Effect: "model_judged", NeedsModel: true,
		Limit:      "Protection rests entirely on the model answering request_control data_only and operation database_query; the scanner's operand facts are evidence, not a protection fact.",
		Recognizer: "judge.applyDocumentPolicy"},
	{ID: "path.js.allowlist", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "`LIST.includes(v)`, `SET.has(v)` or `v in OBJ` on the same value, negated on a branch that returns or throws before the file call or enclosing the call in its passing branch, where the collection is an inline array of string literals or a module-level binding, never reassigned, mutated or shadowed, of a non-empty string array, of `new Set([...])` of one, or of an object literal with literal keys.",
		Environment: "any", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit:      "A subscript test such as `OBJ[v]` and a collection declared inside the function are not this kind, a rejecting `indexOf(v) === -1` test is recorded as inverted_containment, and Protected still needs the model's finite_allowlist answer.",
		Recognizer: "parse.ClassifyPathGuardAST"},
	{ID: "path.js.commonpath", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "A condition on the same value that involves a member call spelled `.commonpath(`, in the condition or in a binding it reads, compared with `!=` or `!==` on a branch that returns or throws before the file call, or with `==` or `===` on the branch that contains the call.",
		Environment: "any", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit:      "The classifier is shared with Python and matches the call name only: Node's path module has no commonpath, so in JS this kind arises only from a project or library function of that name, whose behaviour the model judges.",
		Recognizer: "parse.ClassifyPathGuardAST"},
	{ID: "path.js.component_sanitizer", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "In a Next.js project, `value.replace(/[^chars]/g, 'x')` or `replaceAll` on the value's path, where the negated class (optionally followed by `+`) has no `/`, backslash or `]`, the flags start with `g`, and the quoted replacement has no `/` or backslash.",
		Environment: "server", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit:      "Outside a Next.js project the same replacement records no guard, and a class that keeps `/`, a class written with an escape such as `\\w`, or flags that do not start with `g` is not this kind.",
		Recognizer: "langjs.separatorStrippingReplace"},
	{ID: "path.js.framework_root", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "An Express `res.sendFile(value, { root: BASE })` with an object-literal options argument whose `root` is a string literal or another value the scanner reads as a constant path.",
		Environment: "server", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit:      "A request-derived or otherwise non-constant root records no guard, and Protected still needs the model's lexical_boundary answer.",
		Recognizer: "langjs.sendRootOption"},
	{ID: "path.js.library_entry_check", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "`zip.extractAllTo(dir)` or `extractAllToAsync` on a local `new AdmZip(data)` or `AdmZip(data)` from a verified adm-zip binding, with adm-zip declared at an exact version of 0.4.11 or later.",
		Environment: "server", Contexts: []string{analysis.PathSlotArchive}, Effect: "contained", NeedsModel: true,
		Limit:      "A version range or a missing declaration is unknown and records no guard; the guard covers the archive's entry names, not the destination argument.",
		Recognizer: "langjs.attachImplicitGuards"},
	{ID: "path.js.prefix_boundary", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "A `startsWith(...)` or `indexOf(...) === 0` test of the same value whose argument text contains `path.sep`, `os.sep` or `sep` as a word, a quoted string of only slashes or backslashes, or a `+` followed by a quoted string that starts with one, for example `p.startsWith(BASE + path.sep)`, gating the file call: in the passing branch, or after a failing branch that returns or throws.",
		Environment: "any", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit:      "The test is textual: a literal prefix that already ends in `/`, such as `startsWith('/srv/files/')`, is recorded as the non-enforcing prefix_bare, `startsWith(path.sep)` alone is classified like a bounded prefix, and the value need not have been resolved first.",
		Recognizer: "parse.ClassifyPathGuardAST"},
	{ID: "path.js.relative", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "A condition on the same value, or a binding derived from it, that involves a call spelled `.relative(` and tests for a `..` text or `isAbsolute`, on a branch that returns or throws before the file call.",
		Environment: "any", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit:      "The call's receiver is not checked and a `..` test without `isAbsolute` is accepted too; the model judges whether the test contains the path.",
		Recognizer: "parse.ClassifyPathGuardAST"},
	{ID: "path.js.single_component", Kinds: []string{pathKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "An Express `res.sendFile(path.resolve(BASE, name))` or `res.download` with that single argument, using `path.resolve` or `path.join` with exactly two arguments and a constant base, where `name` is an unmodified named route parameter (`req.params.name`) and a branch that excludes `/` from it (for example `if (name.includes('/')) return`) runs before the call.",
		Environment: "server", Contexts: []string{analysis.PathSlotFile}, Effect: "contained", NeedsModel: true,
		Limit:      "A query or body value, a decoding step or an unverified string helper after the check, or another file operation such as fs.readFileSync, records only a non-enforcing separator test.",
		Recognizer: "langjs.pathComponentProof"},
	{ID: "redirect.js.fixed-origin", Kinds: []string{redirectKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "A destination whose every value starts with one `/` and then a character other than `/`, a backslash, a tab or a line break: such a string literal, a `+` concatenation or template literal led by one, a `const` binding of one, a ternary whose branches all are, or the object `new URL(path, base)` with such a path; the scanner then records no open-redirect candidate.",
		Environment: "any", Contexts: []string{redirectSlot}, Effect: "fixed_origin", NeedsModel: false,
		Limit:      "The recognizer accepts `new URL(path, base)` whatever base is, but only a constant base fixes the origin, and `.href` of that object is not followed.",
		Recognizer: "langjs.fixedOriginDestination"},
	{ID: "redirect.js.fixed-prefix", Kinds: []string{redirectKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "A destination that is a `+` concatenation whose left operand is a string literal, or a template literal whose first part is literal text (directly or through a never-reassigned binding), where that literal starts with `?` or `#`, starts with `/` and then a character other than `/`, a backslash, a tab or a line break, or contains `://` after its first character with a `/` later, as in `https://host/`; the scanner then records no open-redirect candidate.",
		Environment: "any", Contexts: []string{redirectSlot}, Effect: "fixed_origin", NeedsModel: false,
		Limit:      "The scheme of an absolute prefix is not checked, the recognizer also accepts a tab or line break after a leading `/`, which browsers drop, and a prefix of `/` alone or an absolute origin without a following `/` is not this form.",
		Recognizer: "langjs.fixedLiteralPrefixRedirect"},
	{ID: "redirect.js.parsed-origin-compare", Kinds: []string{redirectKind}, Languages: []string{javascript}, Basis: ProtectionJudged,
		Form:        "`new URL(value, base)` or `new URL(value)` whose `origin` or `host` is compared with a fixed value on a branch that returns or throws before the redirect of the same value; the scanner records the guarded path and any predicate bypass facts.",
		Environment: "any", Contexts: []string{redirectSlot}, Effect: "model_judged", NeedsModel: true,
		Limit:      "Protected needs the model's parsed_origin_check answer with complete coverage and no recorded predicate bypass, such as a comparison with a request value.",
		Recognizer: "judge.applyInterpreterPolicy"},
	{ID: "sql.js.bound-parameters", Kinds: []string{"sql_query_candidate"}, Languages: []string{javascript}, Basis: ProtectionJudged,
		Form:        "A SQL statement-text record (contract sql-text-v1) whose request values reach only the sql_parameters slot, the arguments passed apart from the statement text, with no interpolation in that text.",
		Environment: "any", Contexts: []string{SQLTextParametersSlot}, Effect: "bound_parameter", NeedsModel: true,
		Limit:      "Bound values keep the record from being Confirmed on an injection answer alone, and Protected needs the model's runs_sql and data_only answers.",
		Recognizer: "judge.applySQLTextPolicy"},
	{ID: "ssrf.js.host-allowlist", Kinds: []string{"ssrf_candidate"}, Languages: []string{javascript}, Basis: ProtectionJudged,
		Form:        "The same destination value parsed as a URL with its scheme and host compared against trusted constants on a branch that stops the request before the outbound call, with redirects disabled or unable to leave the permitted hosts.",
		Environment: "server", Contexts: []string{analysis.OutboundSlotDestination}, Effect: "model_judged", NeedsModel: true,
		Limit:      "The scanner records the guarded paths; whether the check restricts the host, and how redirects are configured, are the model's answers.",
		Recognizer: "judge.applySSRFPolicy"},
	{ID: "xss.js.angular-default-sanitization", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "An Angular component template property binding `[innerHTML]`, `[href]` or `[src]` to a component field that holds a plain request or browser value: no call and no `bypassSecurityTrust*` wrapper on its path.",
		Environment: "client", Contexts: []string{"html_text", "url"}, Effect: "sanitized", NeedsModel: true,
		Limit:      "A field transformed by any call, a listed encoder included, is unknown, and `{{ }}` interpolation is not recorded.",
		Recognizer: "langjs.angularPathProtection"},
	{ID: "xss.js.allowlist-replace", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "`value.replace(/[^...]/g, '')` or `replaceAll` with a regex literal whose pattern is a negated class of only `\\w`, `\\d`, `a-z`, `A-Z`, `0-9`, `_` and `-`, optionally followed by `+` or `*`, with the g flag and an empty-string replacement.",
		Environment: "any", Contexts: []string{"html_text", "html_attribute", "unquoted_attribute", "url"}, Effect: "sanitized", NeedsModel: true,
		Limit:      "A non-empty replacement such as `'_'` is not this form; the recognizer does not read the y (sticky) flag, which stops the deletion at the first kept character, and does not check the receiver's type.",
		Recognizer: replacementRule},
	{ID: "xss.js.delete-angles", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "A global deletion of every `<`: `.replace` or `.replaceAll` with a g-flag regex literal `<`, `\\<` or a non-negated class without ranges that contains `<` (optionally `+` or `*`), or `.replaceAll('<', ...)`, with a replacement of `''` or `'&lt;'`; for html_attribute the class must also contain both quote characters and the replacement must be `''`.",
		Environment: "any", Contexts: []string{"html_text", "html_attribute"}, Effect: "sanitized", NeedsModel: true,
		Limit:      "It upgrades only a raw path, so an earlier unknown or ineffective step stays; a non-global deletion records a bypassable strip; the recognizer does not read the y (sticky) flag, which stops the deletion early.",
		Recognizer: replacementRule},
	{ID: "xss.js.dompurify", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Library: "dompurify", Methods: []string{"sanitize"},
		Form:        "`DOMPurify.sanitize(value)` on a default, namespace or require binding of dompurify, or `sanitize(value)` imported or destructured by that name (a local rename is allowed), " + memberCallShape + ".",
		Environment: "client", Contexts: []string{"html_text"}, Effect: "sanitized", NeedsModel: true,
		Limit:      "In server code the path is unknown, because DOMPurify without a DOM window returns its input; the browser adapter records an innerHTML-style write as html_text whatever the value's position in the assigned markup; " + memberChain + "; " + helperLimit + ".",
		Recognizer: verifiedOutput, mode: "sanitize_dom"},
	{ID: "xss.js.encoder-with-options", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionNotRecognized,
		Form:        "A listed encoder or sanitizer called with more than one argument, such as an options object, or with a comment between the parentheses.",
		Environment: "any", Contexts: []string{}, Effect: "none",
		Limit: "The recognizer reads only the default behaviour of a one-argument call."},
	{ID: "xss.js.entities-encode", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Library: "entities", Methods: []string{"encode", "encodeHTML", "escapeHTML"},
		Form:        "`entities.encode(value)`, `entities.encodeHTML(value)` or `entities.escapeHTML(value)` on a default, namespace or require binding of entities, or one of those names bound directly from the module by a named import, a destructured require or `require('entities').name` (a local rename is allowed), " + memberCallShape + ".",
		Environment: "any", Contexts: []string{"html_text", "html_attribute"}, Effect: "encoded", NeedsModel: true,
		Limit:      htmlEncodeLimit,
		Recognizer: verifiedOutput, mode: "encode"},
	{ID: "xss.js.escape-html", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Library: "escape-html", Methods: []string{},
		Form:        "`escapeHtml(value)`: any binding of an `import` or top-level `require` of escape-html, " + directCallShape + ".",
		Environment: "any", Contexts: []string{"html_text", "html_attribute"}, Effect: "encoded", NeedsModel: true,
		Limit:      "Entity encoding protects only HTML text and quoted non-active attributes, a member call on the binding is not this form, and " + helperLimit + ".",
		Recognizer: verifiedOutput, mode: "encode"},
	{ID: "xss.js.he-encode", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Library: "he", Methods: []string{"encode", "encodeHTML", "escapeHTML"},
		Form:        "`he.encode(value)`, `he.encodeHTML(value)` or `he.escapeHTML(value)` on a default, namespace or require binding of he, or one of those names bound directly from the module by a named import, a destructured require or `require('he').name` (a local rename is allowed), " + memberCallShape + ".",
		Environment: "any", Contexts: []string{"html_text", "html_attribute"}, Effect: "encoded", NeedsModel: true,
		Limit:      htmlEncodeLimit,
		Recognizer: verifiedOutput, mode: "encode"},
	{ID: "xss.js.isomorphic-dompurify", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Library: "isomorphic-dompurify", Methods: []string{"sanitize"},
		Form:        "`DOMPurify.sanitize(value)` on a default, namespace or require binding of isomorphic-dompurify, or `sanitize(value)` imported or destructured by that name (a local rename is allowed), " + memberCallShape + ".",
		Environment: "any", Contexts: []string{"html_text"}, Effect: "sanitized", NeedsModel: true,
		Limit:      "Sanitized markup is safe only as HTML text; " + memberChain + "; " + helperLimit + ".",
		Recognizer: verifiedOutput, mode: "sanitize"},
	{ID: "xss.js.json-script-escape", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "`JSON.stringify(value)` with the global, unshadowed `JSON`, later on the same path `.replace(/</g, '\\\\u003c')` or `.replaceAll` with that regex literal, the replacement a string literal written with an escaped backslash (`'\\\\u003c'` or `'\\\\x3c'`).",
		Environment: "any", Contexts: []string{"script"}, Effect: "encoded", NeedsModel: true,
		Limit:      "The recognizer does not check that the JSON text reaches the replacement unchanged (a call between them that strips the quotes is accepted), reads the literal as written (a single-backslash `'\\u003c'` is JavaScript's `<` and escapes nothing) and ignores the y flag; none of those is this form.",
		Recognizer: replacementRule},
	{ID: "xss.js.sanitize-html", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Library: "sanitize-html", Methods: []string{},
		Form:        "`sanitizeHtml(value)` with default options: any binding of an `import` or top-level `require` of sanitize-html, " + directCallShape + ".",
		Environment: "any", Contexts: []string{"html_text"}, Effect: "sanitized", NeedsModel: true,
		Limit:      "When the nearest manifest or lockfile pins an exact version before 1.4.3 or exactly 2.17.3 the path is ineffective (a version range is not matched), sanitized markup is safe only as HTML text, and " + helperLimit + ".",
		Recognizer: verifiedOutput, mode: "sanitize_html"},
	{ID: "xss.js.script-serializer", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionNotRecognized,
		Form:        "A serializer package for script context, not a project file, other than the `JSON.stringify` row, for example `serialize-javascript`.",
		Environment: "any", Contexts: []string{}, Effect: "none",
		Limit: "No recognizer reads a serializer package; the path stays unknown."},
	{ID: "xss.js.template-autoescape", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionRecognized,
		Form:        "An escaping output position: EJS `<%= %>`, Handlebars `{{ }}` (two braces) or Pug `#{}` in a view rendered by `res.render` under the configured Express view engine, a Vue `{{ }}` text interpolation in HTML text, or a React JSX expression that is the child of an element.",
		Environment: "any", Contexts: []string{"html_text", "html_attribute"}, Effect: "encoded", NeedsModel: true,
		Limit:      "Escaping covers only HTML text and quoted non-active attributes; a Handlebars SafeString on the path makes it raw, request-controlled render locals make it unknown, and a React text child in a Next.js client module produces no record.",
		Recognizer: "langjs.xssPathProtection"},
	{ID: "xss.js.unlisted-sanitizer", Kinds: []string{xssKind}, Languages: []string{javascript}, Basis: ProtectionNotRecognized,
		Form:        "A sanitizer or encoder package, not a project file, that no recognized row names, for example `xss`.",
		Environment: "any", Contexts: []string{}, Effect: "none",
		Limit: "No recognizer reads an unlisted package; the path stays unknown."},
	{ID: "redirect.js.table-lookup", Kinds: []string{redirectKind}, Languages: []string{javascript}, Basis: ProtectionNotRecognized,
		Form:        "A destination read from a constant object or `Map` by a request key.",
		Environment: "any", Contexts: []string{}, Effect: "none",
		Limit: "The lookup is not read as a fixed set of destinations; the path stays raw or unknown."},
}

// ProtectionForms returns the catalog sorted by ID. The result is a deep copy.
func ProtectionForms() []ProtectionForm {
	out := make([]ProtectionForm, len(protectionForms))
	for i, p := range protectionForms {
		p.Kinds = append([]string{}, p.Kinds...)
		p.Languages = append([]string{}, p.Languages...)
		p.Methods = append([]string{}, p.Methods...)
		p.Contexts = append([]string{}, p.Contexts...)
		out[i] = p
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// LookupProtectionForm returns the row with id.
func LookupProtectionForm(id string) (ProtectionForm, bool) {
	for _, p := range ProtectionForms() {
		if p.ID == id {
			return p, true
		}
	}
	return ProtectionForm{}, false
}

// ProtectionCatalogDigest is the lowercase hex SHA-256 of the canonical JSON of
// ProtectionForms().
func ProtectionCatalogDigest() string {
	data, err := json.Marshal(ProtectionForms())
	if err != nil {
		panic(fmt.Sprintf("protection catalog: %v", err))
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}
