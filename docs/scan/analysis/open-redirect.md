# Open redirect

[Analysis rules](README.md) · [Code injection](code-injection.md) · [Next.js](nextjs.md) · [Coverage and known gaps](../detection-capabilities/open-redirect.md)

The `redirect` family asks whether request data chooses an off-site redirect or navigation
destination. It uses `open_redirect_candidate`, protocol `redirect-components-v1` and CWE-601.
A navigation capable of executing a `javascript:` URL can also have an independent XSS claim;
`redirect.related_use` links records from the same invocation and sink.

## Verified operations

Supported bindings include Express/Next Pages `res.redirect`, response Location header writes with
an established redirect status, Fastify/Hapi redirects, imported Next navigation redirects,
`NextResponse.redirect`, Pages data-function redirect destinations, browser location assignments,
`assign`/`replace`, `window.open`, Next router navigation and JSX meta refresh. Next explicitly
[accepts external absolute URLs](https://nextjs.org/docs/app/api-reference/functions/redirect).
Python bindings include Flask/Django redirects, Starlette/FastAPI RedirectResponse and aiohttp
redirect exceptions. PHP bindings cover `header('Location: …')` under `php-header-redirect-v1`:
a Location value is an implied 302 (the `Location:` prefix is matched case-insensitively, matching
PHP behavior), non-Location headers are not redirects, and only the destination operand is the
claim.

A redirect of a package that no reader knows is known by its name (`named-redirect-v1`): a function, method or class
with `redirect` in its name, whose code is not in the project, gets the destination. The record has the limit
`operation_from_name`. A name of the Python standard library keeps its meaning: `contextlib.redirect_stdout` redirects an
output stream and gives no record. Because a name such as `record_redirect` or `is_redirect` can say something about a
redirect without sending one, the request asks one more closed question, `resolve_named_operation`
(`named-operation-v1`): does this call send the client a redirect to the operand (`sends_redirect`, `not_this_operation`,
`unknown`)? `not_this_operation` with a probability of 0.95 or more gives Not applicable; `unknown`, a weaker answer or no
answer turns a finding into Review. When the call redirects, the questions below decide, and the record is never Protected.

Only the destination operand is the claim. A body, unrelated header or data sent to a fixed
endpoint does not select the destination. Constants, query/fragment-only navigation and fixed
literal origins or relative path prefixes produce no redirect claim. Mutable variables do not inherit
an initializer's fixed-origin guarantee. Express `redirect('back')` derives its destination from
request Referer.

## Java servlet destinations

In an annotated Java HTTP method, the receiver and destination have separate declarations.
The receiver must be an unannotated `jakarta.servlet.http.HttpServletResponse` parameter,
written in full or resolved through one explicit import. The
[Servlet 6.0 contract](https://jakarta.ee/specifications/servlet/6.0/apidocs/jakarta.servlet/jakarta/servlet/http/HttpServletResponse.html#sendRedirect(java.lang.String))
for `sendRedirect(String)` accepts a relative or absolute location and specifies a 302 response.
The declaration and call establish the source contract. Whether the server deployed that method
or committed a response remains unknown.

A named HTTP query or header string can supply that location directly or through one
non-overridable helper in the same class. The reader keeps the receiver declaration, input,
call and argument positions. The response contributes no request field. A check on the same
field before the redirect leaves the effect of that check unresolved, even through another
parameter bound to that field. A fixed string contributes no request-controlled destination.

The Java reader does not apply the name-only rule. A similar name, receiver alias, field,
competing import or other overload cannot establish this operation. A direct `sendRedirect`
on an unresolved signature in the supported method prefix leaves a gap. Inheritance, writes,
branches and additional helper levels limit the trace. This binding covers neither headers
that might set a location nor browser navigation.

## Evidence and decisions

The questions separate destination control (`full_url`, `host`, `path_only`, `fixed_origin`, `none`,
`unknown`), restrictions and complete protection coverage. A single `/` prefix permits `//host` or
`/\host`, so it is insufficient. A scheme-only test restricts no host.

- A complete raw path with no effective restriction supports Confirmed vulnerability.
- A complete raw path that is, or may be, the request's own path or URL needs one more answer; see below.
- An enforcing parsed origin/host allowlist or relative-path check excluding double slash and
  backslash on every path supports Protected.
- An `includes`/`indexOf` test on the *raw destination string* is bypassable by allowed text in a
  query and supports Confirmed vulnerability. An array allowlist of parsed hostnames is a different operation.
- An enforced `startsWith` prefix containing a full trusted origin and trailing slash supports
  Protected. Other raw prefixes are poor practice.
- Unknown bindings, unresolved relevant helpers, missing status evidence and inconsistent answers
  remain Review. A model's `fixed_origin` answer cannot erase a source-established raw operand.

**A redirect to the request's own path.** `redirect(request.path)` on the route `/settings` can only go to `/settings`. On a
route that accepts any path, a request for `//evil.example` sends the visitor there. The questions above do not tell
the two apart. When the destination comes from the request's own path or URL, or the scanner does not know which part of the
request it comes from, the request asks one more closed question, `resolve_destination_start` (`destination-start-v4`):
can the sender choose the characters at the start of the destination? The model gets the call and the registered route.

| Answer | A finding that would be Confirmed |
| --- | --- |
| `sender_chooses_start` | stays Confirmed |
| `start_fixed`, `cannot_tell`, no answer | Review, with the gap `redirect_start_unresolved` |

The answer never gives Protected or Not applicable, and it changes no other outcome. A destination from the query, the body, a header or a cookie
does not get the question.

**What the scanner computes itself.** When the code writes fixed text before the value, the scanner tries attack values after that text and
reads the result as a browser does. After `/members/` or `https://site.example/` no value can change the host, so the finding is in Review and not
Confirmed. After `/` or `https://site.example` a value can. The same holds for a redirect to the full address of the request, which starts with the site's own host.

Prefer a small identifier mapped to trusted constant destinations. Otherwise parse and restrict the
same final URL on every path. Check after decoding and before navigation; an earlier check of a
subsequently reassigned value protects no later value.

Destinations fixed by construction are not candidates: a ternary whose every branch is a fixed
same-site path, concatenation or a template led by such a path, a module `const` literal, and
`new URL(fixedPath, base)` (an unshadowed `URL`). A fixed path is one `/` followed by a character
other than `/` or `\`. `let`, reassigned, `process.env` and request-led prefixes stay candidates.

For JS/TS validator predicates the scanner records which destination forms each path still permits
(fact `redirect_predicate_bypass`: `backslash_prefix`, `slash_backslash`, `protocol_relative`,
`absolute_url`, `origin_prefix`, `parsed_origin_unfixed`, `checked_operand_differs`,
`percent_encoded_after_decode`, `reassigned_after_check`) and what it excludes
(`redirect_predicate_excludes`). A `same_site_relative` or `parsed_origin_check` answer is not
effective while a bypass form is recorded, so `^\/[^/]` (which permits `/\host`) stays Review.
A literal pattern is classified the same way in `/pattern/.test(value)` and `value.match(/pattern/)`;
a class that excludes both the slash and the backslash after `^\/` records no bypass form.
`new URL(x, base).origin|host|hostname` compared with a literal, a `const` literal or the base's own
origin is a parsed-origin check only for the same unreassigned value. Python predicates are not yet
classified this way.

## Bounds

The scanner establishes source-level paths, not runtime redirect behavior, DNS, proxy policy or
site ownership. Location status inference is deliberately limited to dominating direct statements in
the same block and explicit `writeHead(3xx, ...)`; unknown status flow is not a confirmed redirect.
Unmodeled framework wrappers, dynamic HTML and multi-step navigation stay unresolved.

Use `--only-family redirect` with a judged scan to select this family.

## Symfony

Symfony matches the URL of the verified AbstractController::redirect helper and the first argument of RedirectResponse. A literal local destination or redirectToRoute internal route name produces no open-redirect record.

[Symfony analysis coverage](../symfony-support.md)
