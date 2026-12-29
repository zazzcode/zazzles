# Cross-site scripting analysis

[Analysis index](README.md) · [Result interpretation](../interpreting-results.md) · [Coverage and known gaps](../detection-capabilities/cross-site-scripting.md)

XSS is a source-to-rendering claim in a specific browser output context. Runtime input types and
validation do not replace context-appropriate encoding or HTML sanitization. The same value may
be protected in an escaped edit form and dangerous in a different raw template output.

## Implemented: reflected server output

The JS/TS adapter resolves verified Express receivers, direct handlers, named relative ESM imports
and literal CommonJS requires/exported functions. Shadowed or reassigned bindings are not trusted.
Request fields reaching `res.send` with string HTML, or `res.write`/`res.end` with an established HTML
content type, produce rendering claims. `res.json` and explicit non-HTML content types are negatives.
An unresolved content type stays Review. Response parameter names are taken from the handler,
rather than assumed to be `res`. `res.send` with an object literal is JSON, not HTML.

In a Next.js route handler or page server stage, a web-standard `new Response(body, init)`, or
`new NextResponse(body, init)` imported from `next/server`, is an HTML response only when
`init.headers` sets a literal `text/html` or `application/xhtml+xml` `Content-Type`. The headers
can be an object literal or `new Headers({...})`. The Fetch constructor sends a string body as
`text/plain` when no type is set, so an omitted or non-HTML type produces no record. A headers
variable, a non-literal type, or a spread that can replace the type stays Review. A locally bound
`Response` or a `NextResponse` from another module is not trusted. The claim uses the
`html-output-v1` contract with library `fetch-response`, following the
[Response constructor](https://developer.mozilla.org/en-US/docs/Web/API/Response/Response).

A template literal gives each substitution an output context from the markup before it. That context
follows the value through local wrappers such as `layout(title, body)`, and a helper that returns markup
establishes an HTML response. One response with raw values in two contexts produces one claim per
context. Inline callbacks that write the handler's response, such as `http.get(url, cb)` or
`stream.on("end", cb)`, are followed with the handler's closure bindings; their parameters are external
results, not request data.

Static Express render configuration links render locals to EJS and Handlebars template outputs.
Raw EJS `<%- … %>` and Handlebars `{{{…}}}` output is distinguished from escaped `<%= … %>` and
`{{…}}`. A page of another engine is read by the decision model, as described below. Templates are bounded to the target root and their
source locations/hashes appear in the evidence. Template expressions not yet resolved do not become
protected claims. Pug raw/escaped output and verified file-read/replacement/compile/render flows are also modeled.
Unresolved template expressions and configured file origins stay Review.

When the scanner cannot read what a page does with a value, it adds the page to the request: the one template file that the call names,
the templates that it includes, the project helpers that it uses and the lines that set up its engine. The decision model is then asked what
happens to the value. The finding is a Confirmed vulnerability only when the shown code writes the value raw or escapes it in a way that is
not enough at that place. Every other answer stays Review, and nothing is Protected this way. A finding is not sent when
its page is not found, when several files have its name and no template folder is tied to the route, or when the page has more engine settings or
helpers than a request shows.

The call does not have to be a render that the scanner knows. A call of any package or of the project itself counts when one of its fixed texts names
exactly one page file of the application and it hands request values to that page (`named-page-call-v1`):

```js
await page(ctx, 'lessons/list.mst', { instrument: ctx.query.instrument })
view.set('q', req.query.q); view.show('list')
```

The name can also stand in a decorator or an attribute of the handler that returns the values, or in the call that made the object which gets them
(`view('list')->with('q', $q)`). When the call itself names no page, the scanner follows a name to the one place that gives it: a constant, the texts of another call in the arguments, or the call that made the function which is called now. An argument that carries a value of the request is not followed, unless it falls back to a file with its extension: `request.args.get('view') or 'list.html'`.

```js
const show = compile(viewFile('list.pug'))
res.send(show({ q: req.query.q }))
```

It follows a variable only when the code gives it exactly one value, and when neither an outer function nor the file gives the same name a value. It does not decide what a function such as `viewFile` does with the name: the request shows each place on the way, with the code of the project functions, and the first question asks whether this code renders the page. When the name goes through a call first, the question also asks whether the same name comes out. If another one does, the record is Review.
A page is a file with HTML tags, or an indented one with an HTML element inside of another, as in Pug, Haml and Slim. A name without the extension of the file, such as `'list'`, also needs a place in the page that writes a value: a known template tag, or the name of the value between marks, as in `[[q]]` or `%q%`.

A value that is handed over by name counts only when a shown part of the page uses the name. One value by itself, as in `cache.set('list', q)`, does not count, but
a whole part of the request does (`show('list', req.query)`). In JavaScript and Python, a call whose result is not used counts only when it gets a parameter or a callback of the handler, or is called on something of `this` or `self`.
When the result reaches an output that has its own finding, as in `res.send(show('list', { q }))`, that finding gets the page and the questions, and there is no second one. An output that writes the results of
several page calls gets the page of each.
The request then asks two questions: whether this code renders that page (`renders_page`, `not_this_operation`, `unknown`), and what the page does with the value.
Only `renders_page` together with an unsafe output gives a Confirmed vulnerability. The scanner asks only when it can show that the value is still there when the page gets it: the call writes the map itself, or the map is in a variable that the code mentions exactly twice, where it gets the map and where the call hands it over,
or the call hands over a whole part of the request that the code names nowhere else. For `req.body` that means nowhere else in the handler, and for `$_GET` or an imported `request` nowhere else in the file.
Any other map, such as one that is filled line by line or logged first, may be replaced before the page is shown. Such a finding has the gap `page_value_unresolved`, is not sent, and stays Review: check by hand
whether the page still has the value ([issue 544](https://github.com/zazzcode/zazzles/issues/544)).

A value that an earlier line gave the object of the page has a finding of its own: `view.set('q', q)` or `ctx.state.q = q`, and later `view.show('list')` or `ctx.render('list')`. The request gets one more question, whether the page still has this value under this name (`arrives`, `replaced`, `not_this_page`, `cannot_tell`), and shows
all code from that line to the page call. Only `arrives` together with an unsafe output gives a Confirmed vulnerability; everything else is Review. The finding is held with the gap above when the line stands in a branch that has ended, so that the program cannot get from it to the page call (not in a function that can run again with the same object, as in `rows.forEach(...)`), when other code gets the object in between, when there is too much code to show, when more than 30 earlier values reach one page call,
when the scanner cannot follow the object to a variable, as in `load(id).view.show('list')`, or when the name stands inside of other data, as in `set('user', { q })`. When the result of the call is itself the output, as in `return show('list', data)` or `echo show(...)`, there is one finding, the one of the output. It is judged without the page and does not have the gap. `not_this_operation` with a probability of 0.95 or more gives Not applicable, everything else is Review.
An output that has its own finding is judged as one without a page then, or is Review when the code sets no content type.
A route, a key or a message can have the name of a page: `redirect()->route('users.index', ['q' => $q])` is recorded, and the first question tells it from a render.
Values from a database and a page that a class setting names are not recorded this way. Neither is a value on an object that shares no variable with the page call, or one that another function or a middleware set.

For Express, the scanner itself reads a page only with the settings that it can tie to the route. Settings that another file makes are
shown to the decision model. They never choose the page and never decide whether it is safe.

These contracts follow the official [Express response API](https://expressjs.com/en/api.html#res.send),
[EJS tags](https://ejs.co/index.html), and [Handlebars escaping](https://handlebarsjs.com/guide/security.html).

## Output context and protection

The adapter distinguishes HTML text, quoted non-active attributes, URL attributes, script/style
content, active attributes and unresolved/mixed contexts. HTML escaping establishes protection only
for HTML text and quoted non-active attributes. It does not establish URL scheme policy, JavaScript
encoding, safe CSS or protection in an unquoted attribute.

### Where a template field appears

The context of a field in an EJS, Handlebars or Twig page comes from the markup that the page writes before it, read with the
tokenizer states of the [HTML standard](https://html.spec.whatwg.org/multipage/parsing.html#tokenization). The scanner reads
the tags of the page from left to right and follows the output as long as it knows what each piece writes.

- A raw EJS field with a literal `<script>` in the render call puts the next field into a script. An escaped one leaves it in
  text. In Handlebars a helper can win over the literal, so a raw field there is output that was not read.
- An engine can remove the whitespace next to a tag, and a comment writes nothing. So two pieces join only in text, inside a
  quoted attribute value and in the body of a script or style element. A tag, a comment or a closing delimiter that is split
  over two pieces gives no placement.
- After output that was not read, no later escaped field has a placement. Such output is a raw value from a call, an include, a
  block, EJS code, a helper, an escaped Handlebars value from code that was not read, or a delimiter that is not part of a tag that
  the scanner knows, such as `\{{`, `<%%` or a stray `%>`. A `}}` without an opener is plain text in Handlebars.
- The first loop of an EJS page (`rows.forEach(function (r) { … })`) is followed when no output comes before it, its body starts
  and ends in plain text, and it has only escaped outputs. A raw output that is alone in the body has its own place, and no field after it has one. A
  body that opens a script gives its fields no placement, because the body runs again.
- Some markup has two readings. A script, style, title or similar element after a `<svg>`, `<math>` or `<select>`, a script
  with an HTML comment opener and then `<script`, and a CDATA section give no placement.

In a Twig template:

- A string in the array of the render call, or that the template writes itself, is known text. Twig writes a
  string of the template as it is, so `{{ '<script>' }}` opens a script. An explicit escape stays in force through `raw`.
- A comment, `{% set %}`, `{% autoescape %}`, an import and the definition of a macro write nothing.
- A field in an `if`, a `for`, a `with` or an included template has a place when the body leaves the page as it was, or starts and
  ends in plain text. A branch inside an inline script is such a body. After a body that can leave a script or a tag open or can
  end one, no place is known. In such a loop no field has one.
- With `{% extends %}` the scanner reads the parents and starts a block where the topmost template writes it. Everything before
  that place must be known. `parent()`, `block()`, `use`, `embed` and a parent that is not found give no place.
- A block or an included template that does not start in plain text gives its fields no place, because their records do not show
  the markup around it.
- Any other tag ends the known part of the page.
- An included template has a place only when every include of the render was read. After a list of names, a computed name, an
  `embed`, a `use`, imported macros or a tag that the scanner does not know, the same template can stand at a second place. Then
  no field of an included template has one. The fields of the page itself keep theirs.
- An autoescaped value counts as escaped for the later fields only when it is known not to be a `Twig\Markup` object: a literal, a
  read of the request, or an expression of such parts. A variable counts when it has one assignment and every other mention only
  reads it. A value that a method of the project returns, such as the getter of an entity, does not count. The numbers and
  booleans of `loop` in a `for` are read.
- The result of a Twig function or filter that the project declares does not count as escaped, so the fields after it have no
  known place.
- In a URL attribute only text that is always written before the field fixes the scheme. A prefix in a branch, a loop or a
  captured text does not.
- After a raw field of unknown content no later field has a place. That includes a raw request value, which has its own record.
- A name is known until the template can give it another value: a `set`, a `for`, a `with`, or a name before a single `=` in any
  tag. In a `with` whose argument is not one list of fixed names, and in a `with` with `only`, no outer name is known.
- `encore_entry_script_tags` and `encore_entry_link_tags` count as complete elements, or none, when `composer.json` requires
  `symfony/webpack-encore-bundle` and the project declares no function of that name. In a script, a title, a tag or an attribute
  the place after them is not known. Any other function that returns markup is not read.
- When one action renders a template more than once, each path keeps its own context. The record has the context, the protection
  and the reason of the weakest path.

An escaped or sanitized field without a placement keeps its input and its place in the file. Its context is `unknown`, it has
the limit `render_protection_unresolved`, and no escaping is credited. A raw field that nothing protects stays raw, because no
place in a page protects it. Its context is then the one that the text of the page shows.

In JavaScript, a name that a loop writes can hold what an earlier round left there. One reading of the body does not show
that value, so it has the limit `loop_value_unresolved`. The limit stays with the value when it is stored, sent as JSON or signed
into a token, and when it meets another value in a condition. A write or an answer that holds only such a value counts too.
An output with this limit and only encoded or sanitized values has the protection `unknown`: the model is asked what
the output does, and the answer is never Protected. Three kinds of names have no such limit: one that the loop only adds to with
statements such as `out += part`, one that gets only constants, and one that the round sets before it reads it. Every write to an
element or a field has the limit, also when the loop does not read it: a safe page built with `parts[i] = escape(item)` is in Review.

Where two objects meet in JavaScript, in a list, a condition, `a || b`, a call or a spread, a field can come from each of them.
When one of them holds outside data and does not name the field, code that was not followed can still have set it. The page then
has the protection `unknown` and is in Review. This includes safe pages such as `r = ok ? { t: escape(a) } : { error: b }`, and
one object of which only one branch sets the field: `o = { x: b }; if (ok) o.t = escape(a)`. A copy of an object that is written
in place with all its parts, as in `{ t: escape(a), ...{ x: b } }`, adds only the fields that it names. A field that the object
names keeps the value that was read. A change of it in code that was not read, as in `list.push(…)`, is not seen.

The placement does not check the value itself: an escaped Handlebars field in a known place counts as encoded, also when its value
comes from code that was not read and can be a SafeString ([issue 804](https://github.com/zazzcode/zazzles/issues/804)).

Verified imports for `entities`/`he` HTML encoders, `escape-html`, `sanitize-html` and DOMPurify
sanitization supply bounded protection contracts for appropriate contexts. Plain `dompurify` is trusted only in
browser code (without a window it returns its input); a verified Handlebars `SafeString` disables
`{{…}}` escaping. A global negated allow-list `replace` (for example `[^\w-]+` to `''`) is
sanitization in text, attribute and URL contexts; removing only line breaks is neutral. Other deletions
follow the [replacement rules](#sanitizer-advisories-and-replacements) below. Unknown functions,
same-name fake libraries, shadowed imports and custom sanitizer options are not trusted. Every
modeled path must be protected; protection on one branch does not protect a raw sibling branch.

In PHP each path states its own context (`xss.paths[].output_context`): the markup position where
that path's value lands in the constructed string, including markup built in a helper and echoed
later. A record states the context its raw paths share; when they differ it keeps the echo-level
context, and each path still carries its own.

A cookie is request input the client sends, like a query or form field. A raw cookie value
rendered into markup is a supported source path. Whether an attacker can set another user's cookie
is a delivery question the scanner does not establish, so it alone does not make exposure unknown.

When the output context is unresolved (`unknown`), the record-level protection is `unknown` too:
raw, encoded or sanitized are relative to a context. Per-path protection facts keep what each path
showed.

A response `Content-Type` read from a closed constant map resolves to the map's values. The map is
closed when it is a module-level `const` object literal with literal keys and string values that is
only read by subscript (never assigned, exported or passed out), the type is a `const` set from
`MAP[key]`, and a missing-key branch returns or throws before the response. If every value is a
non-HTML type (for example raster images) the response cannot render markup and no XSS record is
made. Any HTML-capable value, including `image/svg+xml` and other XML types, leaves the record at
Review with a `content_type_map_html_capable` gap naming the values.

## Stored and browser analysis

Model-field writes/reads are linked for bounded Mongoose and Sequelize shapes. Storage identity,
field, originating request and rendering evidence are retained; unresolved origins remain Review.
A read with no write stays visible, but cannot hide a complete unsafe sibling path. Such a record
carries `stored_origin` write-set evidence (every write found for its storage key, whether each is
literal, whether the read query is static, whether the store is closed); it stays Review, and whether
a request value can reach the stored data is left to judgment over that evidence.

A Next.js server helper that fetches a same-origin GET route of the repository and returns
`response.json()` yields that route's response. A field read from it takes the origin the route gives
the field: a stored row column is a storage read (Review until its writers are judged), a value the
handler built from the request stays request-derived. The request value that built the URL is
recorded as `api_selector` context. When no single route (a dynamic route is preferred over static
siblings the URL template does not name) or field origin is established, the previous flow is kept. A generated Mongoose
`_id` with no request write is not a claim.

A keyed read of a server-owned in-module store (`this.tokenMap[key]` on a const object literal, or a
module-level `const {}`/`Object.create(null)`) yields stored state: the request-derived key selects an
entry but is not the value. This applies only when the store is not aliased, spread, returned,
exported or written in the same flow. The read is recorded as a storage read with no linked writer:
writes by other requests or other modules are second-order flows the scanner does not model. Any claim,
in any family or language, whose operand comes only from unlinked storage reads carries
`storage_origin_unresolved` and stays Review; it is neither request-derived nor proven safe.

SQL-backed storage covers sql.js connections and Sequelize raw queries. Bound `INSERT` and `UPDATE`
columns of a verified sql.js connection are writes. Literal `SELECT` text, including through local query
helpers, is a read; `.map` results keep their row fields. A Sequelize raw `SELECT` resolves through the
model's literal `tableName`. Other SQL clients are not modeled, and a same-named receiver with no
verified `sql.js` binding is not storage.

A Sequelize attribute setter runs on written values, so its branches and sanitizers stay on the stored
path. A finale-rest resource makes each string attribute writable by its collection `POST`, unless that
`POST` is registered with `denyAll` in the same module, and returns rows from `GET` minus
`excludeAttributes`. Sinks with many stored paths keep one path per source, write and protection class,
and record how many were omitted.
<a id="sanitizer-advisories-and-replacements"></a>

Markdown with marked's `sanitize` option is an unsafe-rendering contract for versions with a listed advisory
(see [upstream PR 592](https://github.com/markedjs/marked/pull/592)). Sanitizer bypasses come from a cited advisory table in `scan/internal/langjs/xss_versions.go`. An advisory applies only to
an exact resolved version in its affected range, and only to a call with default options; a version range or
custom options never match. The version is resolved for the source file that calls the library: a lockfile from
the nearest workspace upward (npm, pnpm, Yarn) is authoritative, otherwise the nearest ancestor `package.json`
that declares the dependency supplies a literal pin, so monorepo workspaces resolve independently. It currently lists marked before 0.3.6
([CVE-2016-10531](https://github.com/advisories/GHSA-vfvf-mqq8-rwqc)), sanitize-html before 1.4.3
([CVE-2016-1000237](https://advisories.gitlab.com/pkg/npm/sanitize-html/CVE-2016-1000237)) and sanitize-html 2.17.3
([CVE-2026-44990](https://github.com/advisories/GHSA-rpr9-rxv7-x643)). Advisories that need non-default options are
not listed. An unlisted version keeps its ordinary contract, so this is not a dependency audit.

`replace`/`replaceAll` deletions are classified by what they remove. Removing every `<`, or replacing every `<` with
`&lt;`, protects HTML text; also removing both quote characters protects a quoted attribute. A deletion that can
match a tag fragment, such as `/<[^>]*>/g`, `/(<…>)/`, an alternative starting with `<`, or a literal `'<script>'`,
is ineffective, because one pass can reassemble a tag; so is any non-global deletion. A deletion after an encoder
leaves the value encoded. Any other pattern or replacement is unknown. Unknown versions/configurations are
not treated as protected. Each source path must retain its own transformations and blockers.
Every branch body that can fall through is explored, including `else`, `catch` and `finally`; a
branch-only path records its condition as a precondition. When paths at one sink differ, `xss.paths`
gives each one's protection and writing entry. A raw path stays a finding beside unknown siblings,
and an unknown sibling keeps an otherwise escaped sink out of Protected.
Local helpers whose branch conditions are content-neutral (lengths, `typeof`, literal-token tests without
HTML-significant characters) and that never return early are followed precisely; other branching
helpers stay unknown, because their conditions may guard content. `a += b` string building keeps both
operands, including DOM `innerHTML +=` sinks.

Browser entries have their own identity, component/source location and sink context. Supported
bounded patterns include location/URL parameters, explicit DOM/window events, verified DOM nodes and HTML,
text, URL and string-code sinks, imported jQuery, React JSX, Vue single-file script/template output,
and Angular injected sources/trust APIs with template bindings. An unlinked trust bypass is Review.
A browser output that reads an API response field is linked to its origin only when exactly one server
route or finale-rest resource matches the request method and path pattern and provides that field, from
request data or a storage column with an established write. Each browser path keeps its own field, and
`map((r) => r.field)` in a service method projects the response.

Angular links are bounded by source edges, never by field name alone. A trusted field reaches a template
through an iteration variable only when the template declares it (`let row`), and also through gallery
`args`. A dialog is linked only when its template renders `MAT_DIALOG_DATA` at that field, a component
opens that dialog, and that component's selector appears in the template of the component that trusted
the value. A verified `jwt-decode` claim links to a model field only when a verified `jsonwebtoken` sign
call holds that model at the same claim path. Unmatched claims and fields stay Review.

Literal `addEventListener` registrations for `click`, `input`, `change`, `submit` and
`message` on verified DOM/window bindings have explicit event entries. Inline callbacks and
immutable local named functions retain registration/callback locations and independent invocation
contexts, including when a callback is registered twice. Direct `event.target.value` reads and
`message.data` reads have event-input provenance; location and independent DOM reads retain their
own origins. A message-origin condition is control evidence and does not establish HTML encoding.
The report retains registrations with no discovered sink and unresolved callback bindings.

Discovery is bounded to traversed source, with four callback levels, 128 callback expansions per
file and eight receiver-alias resolution levels. Dynamic/unsupported event names, custom receivers,
mutated receivers or callbacks, destructured callback parameters and unreached registrations retain
explicit gaps. Mutated input projections are not seeded; mutable captured values remain unresolved.
Mutation checks are conservative across same-name lexical bindings. Imported callbacks, event-object
aliases/destructuring and arbitrary event-property projections are outside the supported binding
subset. Imported helper registrations are inventoried in their own module with a caller-context
gap when reached through another module. Existing unbound script/component observations retain their exposure limitations; discovery
of a registration does not prove the application executes it or a runtime exploit succeeds.

Default Angular protection requires a demonstrated plain-value path, not merely absence of a known
bypass. Unknown trusted-wrapper transformations remain Review. Whole-object request render locals
can control engine options/layout; escaped field syntax alone cannot make that flow Protected.

## Selected interpretation and method provenance

Supported rendering claims select registered XSS questions, validated language guidance and one
primary rendering contract, with context/protection and applicable stored/browser/response roles.
Selected material does not certify a sanitizer or fill a missing source path. JSON-only observations
remain unassessed. An answer of a question version that this build does not ask, such as `xss-use-v1`,
is kept unchanged and confirms nothing: the record's status then comes from the scanner's own rules.
Such an answer is not yet treated as not judged in every place
([issue 356](https://github.com/zazzcode/zazzles/issues/356)). Changed material, context, origin or
request method rejects replay.

Browser fetch without options, with unshadowed `undefined`, or with a direct method-free literal
options object uses GET. A direct
literal `method` uses that method, normalized to uppercase. Dynamic methods/options, Request objects,
spreads, duplicate/computed properties and unsupported aliases retain a method gap and no guessed
server producer. GET and POST at the same path cannot exchange origins or protection facts.

## Outcomes and limits

- **Poor practice:** a supported source path reaches verified raw output without appropriate
  protection. Other uncertain paths remain in the evidence.
- **Review:** unknown source, context, origin, options, sanitizer or transformation.
- **Protected:** verified output binding, exact context and appropriate protection on every
  modeled path, without relevant unresolved options/transformations. This applies only to that output.
- **Confirmed vulnerability:** complete consistent `xss-components-v1` answers and source evidence establish a static XSS claim.
  Runtime confirmation and independent review remain separate.

A rendering record whose evidence is over the request limit is judged in path groups: one ordinary
request per group of dependency paths (by source file, packed while a request still fits; every group is
judged), each stating how many paths it withholds per source file. One Confirmed vulnerability group makes the
record a Confirmed vulnerability for that path; Protected needs every group judged and Protected; anything else is
Review. Groups still over the limit are reported, never read as safe.

The protocol asks output context, encoding adequacy, sanitizer effectiveness, path protection and
exposure. Provider confidence/probabilities are retained for audit but never establish a verdict.
Unknown middleware and unsupported paths remain visible. No output or finding is not a safety verdict.

HTML has separate Server/API and Browser/client headings. Hide protected results changes the view
only; canonical JSON/SARIF retain all records. Reusable source-reviewed sample references belong in
[the sample baseline documentation](../../samples/reference-policy.md), outside detector/model inputs.
The shared facts use language-neutral source/context/protection/storage/entry fields. The [Python adapter](../python-support.md) supplies those facts for bounded Flask, Quart, FastAPI,
Django, Pyramid, Bottle, aiohttp, Falcon, WSGI and Jinja flows, in the forms listed under
[Python entries](../python-support.md#entries-and-request-values), and literal inline browser scripts. Unresolved renderer settings, template constructs and
storage origins remain Review. The [PHP adapter](../php-support.md) supplies them for `echo`/`print`
render values (`render.php-html-output-v1`): reflected claims from superglobal HTML values, stored
claims linked through `php-sql:<table>.<column>` keys with exact-count-or-skip INSERT attribution,
and `htmlspecialchars`/`htmlentities` transforms as encoding evidence on the value paths.

In a route of a framework that the scanner does not know (gap `framework_unknown`), HTML output is known by its form
(`unknown-framework-html-v1`): the handler returns a text whose string literals hold a tag, or hands such a text to a call
of a package named `html`, `HTMLResponse`, `Response` or `make_response`; a call whose name says HTML needs no tag. A
comparison such as `len(n)<limit` is no markup, and a returned dictionary is sent as JSON, so neither gives a record. A
response that says it is not HTML gives none either: a string literal in it is, as a whole, a media type (`application/json`,
`text/plain`, `octet-stream`), or the body is what a call with `json` in its name returned (`json.dumps(...)`,
`jsonify(...)`). A literal that holds markup (`'<script type="application/ld+json">'`) and a header made by such a call
say nothing. The name of a variable says nothing: `user_json` can hold markup, and markup around `json.dumps(value)` is
still HTML. Whether the browser renders the text as HTML depends on the framework, so the
request asks one more closed question, `resolve_named_operation` (`named-operation-v1`): is this value written to the HTTP
response as HTML (`writes_html`, `not_this_operation`, `unknown`)? `not_this_operation` with a probability of 0.95 or more
gives Not applicable; in a judged record `unknown`, a weaker answer or no answer turns a finding into Review, also the Poor
practice of raw HTML output. When the value is HTML, the XSS questions decide, and the record is never Protected. A record
that was not judged, or whose judging failed, keeps the Poor practice of the scanner rule, as without a model.

Finite Express table registrations and local literal-argument handler factories retain separate
closure/control contexts. A factory's encoded branch cannot protect a raw sibling registration.
Bounded generated Flask/FastAPI handlers also resolve source-backed registry names before evaluating
supported literal conditions; raw HTML concatenation is associated with its actual generated route.
An unrelated unknown template-content value does not erase an established raw-output witness, while
unknown transformations or relevant guards still prevent protection claims. Runtime registration data,
mutation, unknown wrappers, unresolved callbacks and reached limits remain explicit gaps. See the
[Python subset and limits](../how-it-works/entries.md#python-generated-routes).

## Symfony

Symfony HTML responses use argument 0 of a verified HttpFoundation Response. A literal non-HTML content type excludes the HTML claim. Twig records the output context and the outermost filter or function. The context follows [what the template writes before the field](#where-a-template-field-appears). Raw output and autoescape-disabled regions carry no encoding evidence. Unknown template paths, transformations, and storage writers remain explicit gaps.

[Symfony analysis coverage](../symfony-support.md)
