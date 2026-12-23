# Next.js analysis

[Code Scan documentation](README.md) · [Detection capabilities](detection-capabilities.md) · [Entries in other Node.js frameworks](analysis/node-inputs.md) · [Rules for contributors](analysis/nextjs.md)

This page lists what Code Scan reads in a Next.js application: entries, request values, libraries, pages,
browser code and framework practice checks, and the limits. After an entry is found, the analysis is the
one for JavaScript and TypeScript, so the [weakness pages](detection-capabilities.md#vulnerability-families)
apply. The rules that the Next.js code of the scanner has to keep are in
[Next.js rules](analysis/nextjs.md).

The scan reads source only. It does not install packages, build or start the app, generate the
Prisma client, or send the requests it finds. [Build the scanner](getting-started.md#compile) · [Set
the key of a provider](decision-models.md#credentials-and-local-environment)

```sh
./bin/scan --routes /path/to/next-app
./bin/scan --analyze --judge gemini --output-dir /path/to/findings /path/to/next-app
```

## What is detected as a Next.js project

A directory is a Next.js project when its manifest declares `next` or it holds a `next.config.*`
file. The routable directories are `app/` or `src/app/` (App Router) and `pages/` or `src/pages/`
(Pages Router). Framework versions come from the manifest and lockfile; version-dependent facts are
not guessed when the version is unknown.

The project's own `tsconfig.json` `exclude` list removes directories from automatic selection (for
example a separate docs site, tests or Cypress specs). Each excluded directory is reported as a
`next_scope_excluded` gap with a file count, so nothing disappears silently. An explicit `--entry`
is never filtered. `tsconfig.json`/`jsconfig.json` `paths` and `baseUrl` aliases (such as `@/*`),
including `extends` chains, resolve imports for every TypeScript project, not only Next.js.
An import that names a TypeScript file by the JavaScript extension of its output, such as
`import { find } from './db.js'` for `db.ts`, resolves to that file, relative or through an alias,
as TypeScript does: `.js` names `.ts` or `.tsx`, `.jsx` names `.tsx` or `.ts`, `.mjs` names `.mts`
and `.cjs` names `.cts`. When the JavaScript file exists too, the import names the JavaScript file,
which is the one Node loads.

## Entries

| Next.js surface | Entry | Notes |
| --- | --- | --- |
| App Router Route Handler `app/**/route.ts` | One HTTP entry per exported method (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS`) | `export async function`, `export const X = async () =>`, `export const POST = withAuth(handler)`, `export { h as GET }` and one level of `export { GET } from "./x"` |
| Server Action (`"use server"` module or function) | `POST` entry, surface `server_action` | Path stays unresolved (`next_action_path_dynamic`): actions are posted to any page URL. Every argument is attacker-controlled request body data whatever its TypeScript type |
| Server Component page `app/**/page.tsx` | `GET` entry, surface `page` | `params` and `searchParams` props are request inputs; `generateMetadata` is a separate `page_metadata` entry for the same path |
| Pages Router API route `pages/api/**` | `ALL` entry, framework `nextjs-pages` | `export default function handler(req, res)` or a handler factory such as `export default endpoint(['POST'], async (req, res) => ...)` (also imported from a CommonJS `module.exports = { endpoint }`); reuses the Express-shaped `req.query` / `req.body` / `req.cookies` / `req.headers` vocabulary and `res.json` / `res.send` responses |
| Pages Router page with `getServerSideProps` | `GET` entry, framework `nextjs-pages`, surface `page` | `context.query`, `context.params` and `context.req` are request inputs. The `props` it returns are bound to the default-exported page component, whose server render is analyzed in the same flow (raw HTML and URL sinks as for Server Components; `useState(prop)` renders the prop). Pages without `getServerSideProps` or `getInitialProps` are analyzed as browser modules only |
| Root `middleware.ts` / `proxy.ts` | Not an entry: a lifecycle stage | Attached only to entries its literal `config.matcher` covers; a regex or `has`/`missing` matcher is `next_matcher_unresolved`. The page shows it on each covered entry as a [registered function](interpreting-results.md#registered-functions) |

Folder segments convert to the shared route syntax: `[id]` → `:id`, `[...p]` → `:p*`,
`[[...p]]` → `:p*?`. Route groups `(group)` disappear from the path. Private `_folders`, parallel
`@slots` and intercepting `(.)` routes produce no entry. A `route.ts` and `page.tsx` in the same
segment is a Next.js build error and is reported as `next_route_conflict` instead of either entry.
Literal `rewrites()` in `next.config` add public alias paths to the entries they reach.

`getInitialProps` of a Pages Router page supplies request values, as `Page.getInitialProps = ...` and as a static method or
field of a class, also of a class of the project that the page extends. `render()` of the class is then read with
`this.props`, and so are the methods that it calls. A page can stand inside a function such as `withRouter(Page)`, behind a decorator, or on a base
class that is not read. Then the entry has the gap `unresolved_handler`, and what `render()` writes is never Protected. Other values of `this`, such as
`this.state`, and methods that `render()` does not call, such as `componentDidMount`, are not followed and leave the gap `unknown_value`. A component that stands in another file than `getServerSideProps` leaves `unresolved_handler`. A `getInitialProps` that
a wrapper adds is not seen. `getStaticProps` runs at build time and supplies none. `export * from` in a `route.ts` is followed. Layouts and templates belong to
the page they wrap and are not entries of their own.

`--routes` lists route handlers and `pages/api` only. Pages and Server Actions appear with `--analyze`. A client call such as `api.post("/api/cart", body)` is not a
route.

## Request inputs (Web Request API)

App Router code reads requests through method calls, not `req.<part>.<field>` members. These reads
are origins, and each keeps the existing origin vocabulary, so the sink contracts do not change:

| Source | Origin |
| --- | --- |
| `request.nextUrl.searchParams.get(k)`, `new URL(request.url).searchParams`, page `searchParams` | `http.query` |
| `await request.json()`, `.text()`, `.formData()` then `.get(k)`, Server Action arguments | `http.body` |
| `formData.get(k)` file `.name` / `.type` / `.arrayBuffer()` | `http.upload_filename` / `http.upload_content_type` / `http.upload_content` |
| `request.headers.get(k)`, `(await headers()).get(k)` | `http.headers` |
| `request.cookies.get(k)`, `(await cookies()).get(k)` | `http.cookies` |
| `await params` / `(await context.params).id`, page `params` | `http.path` (typed `string`, or an array for catch-all segments) |
| `request.url`, `request.nextUrl.pathname` and other URL members | `http.url` |

The receiver must be the handler's own request, context or a value bound from them; a local
`headers` map is not an origin. Awaiting these reads (and awaiting a resolved local async helper) is
a modeled step, so it does not add the generic `async_response_unresolved` gap.

Validation helpers that wrap a zod schema (`parseBody(request, schema)`, `parseQuery(searchParams,
schema)`) are followed: the parsed data keeps the request origin and its field names, and the schema
definition is supplied to the model as evidence. A schema is never protection by itself. A
type-only rule such as `z.string()` still admits SQL text, `../` and URLs.

A direct `Schema.safeParse(req.body)` / `Schema.parse(...)` on a module-level zod schema is modeled the
same way, in App Router and Pages Router handlers.

Authorization wrappers (`withAuth`, `withAdminAuth`) and handler factories are resolved only when
the returned function forwards the same request and context to exactly one factory argument (the
handler); other arguments, such as an allowed-methods list, are configuration. Their checks, and
middleware redirects, are *authorization context*: they never make a SQL, path, SSRF or XSS claim
protected. A wrapper that swaps the request stays `unresolved_wrapper`.

<a id="library-contracts-added-for-nextjs-apps"></a>

## Libraries

These libraries are often used with Next.js. They are read in the same way in every Node.js application.

| Library | What is read | Contract |
| --- | --- | --- |
| Prisma raw SQL | `$queryRawUnsafe` / `$executeRawUnsafe` SQL text (argument 0). Tagged `$queryRaw` templates bind every value and produce no claim. The client binding is verified, including `@prisma/client` and a custom generator `output` that is not checked in | `prisma-raw-v1` |
| Prisma filter objects | `where: { email: body.email }` fed by an unvalidated JSON body can receive `{ "not": "" }` filter objects. Reported as NoSQL-style operator injection with engine `prisma` | `prisma-filter-object-v1` |
| better-sqlite3 | `db.exec(sql)` runs stacked statements (`sql_multi_statement`); `db.prepare(sql)` runs one (`sql_single_statement`) | `better-sqlite3-v1` |
| PGlite (`@electric-sql/pglite`) | `db.query(sql, params)` runs one statement with `$n` parameters bound (`sql_single_statement`); `db.exec(sql)` runs every statement and binds nothing (`sql_multi_statement`). The client is verified back to `new PGlite()` / `PGlite.create()`, also through a cached `getDatabase()` helper and a `globalThis` cache; that helper's setup queries are not request flow. Literal `SELECT ... FROM t` and `INSERT INTO t (cols) VALUES (...)` link stored values by table and column for stored XSS | `pglite-v1` |
| pino | `logger.<level>(mergeObject, message)` — both the object fields and the message are log content; `logger.child()` and an imported logger are followed | logging family |
| zod | Schema definitions and `safeParse`/`parse` helpers as validation evidence | `zod_schema_supplied` fact |
| Node `fs` | File operations, with `readdir`, `stat` and `lstat`, in their sync and promise forms | `node-fs-file-v1` |

## Route handler HTML responses

`new Response(body, init)` and `new NextResponse(body, init)` are HTML sinks only when the init
headers set a literal HTML `Content-Type`. Without one, a string body is `text/plain`, so JSON, CSV,
PDF, plain-text and untyped responses produce no XSS record. An unresolved type stays Review. The
[XSS analysis guide](analysis/xss.md#implemented-reflected-server-output) owns the full contract.

## Server-rendered pages

React encodes JSX text and attribute values, so `<h1>{searchParams.q}</h1>` produces **no record**.
The sinks recorded in a Server Component are raw HTML (`dangerouslySetInnerHTML`, `iframe srcDoc`)
and URL attributes (`href`, `src`, `action`, `formAction`) whose value does not start with a fixed
literal prefix. A literal or constant prefix (`/products/${id}`, `${DOCS_BASE_URL}/...`, a helper
whose every return is such a URL) fixes the scheme and produces no record. Constant HTML
produces no record either. `react-markdown` gives no record, also not with `rehype-raw`, which renders
HTML: check that use by hand.

`redirect()`, `permanentRedirect()`, `notFound()`, `forbidden()` and `unauthorized()` from
`next/navigation` throw, so code after `if (bad) redirect("/")` is on the guarded arm only. A local
function with one of those names is not an exit.

Inline `<script>` data: `JSON.stringify` alone does not protect a script context (`</script>` still
ends the element), so it is recorded raw; `JSON.stringify(v).replace(/</g, '\\u003c')` is the
standard script-embedding encoder and is recorded as protected. `JSON.parse(JSON.stringify(rows))`
in `getServerSideProps` is a copy that keeps stored-row origins.

In a Pages Router handler, `try`, `catch` and `finally` are followed apart: a check in `try` does
not count for the code in `catch`.

A server `fetch` whose origin is fixed (`${baseUrl}/api/products/${id}`) and whose request data is
only in the path is an outbound observation with `request_path_in_internal_url`, not SSRF. A
request-chosen URL is SSRF.

## Client Components (`"use client"`)

A module with the `"use client"` directive is browser code even without a React import. The browser
analysis adds:

- **Sources:** `useSearchParams().get(k)`, `useParams()`, `usePathname()`, `location`,
  `document.referrer`, storage and message sources.
- **React flow:** `useState` setters (direct and functional) join into their state; `useEffect`,
  `useCallback`, `useMemo`, JSX event handlers, promise callbacks and `forEach`/`map` callbacks are
  analyzed; `useRef<HTMLElement>` refs are DOM elements. Context and verified external-store hooks
  are state sources; their unmodeled transitions remain `react_shared_state_unresolved`.
- **Sinks:** `dangerouslySetInnerHTML`, `el.innerHTML`, navigation (`window.location.href = v`,
  `location.assign/replace`, `router.push/replace`). Navigation sinks carry the
  `browser_navigation_sink` fact: a `javascript:` URL executes script. Code that re-creates inserted
  `<script>` elements carries `script_reexecution`.
- **Links to the server:** a verified client helper such as `api.get(url)` (a wrapper whose member
  fixes the method and calls `fetch`) and `fetch` itself are matched to the Route Handler that
  produces the JSON response, including template URLs such as `` `/api/products/${id}/reviews` ``.
  Prisma `create/update/upsert({ data })` writes, raw SQL writes and `find*` reads link stored
  values (stored XSS). A raw SQL write is linked when its table and columns are literal and the
  Prisma schema maps them. Content the server fetched from a request-chosen URL and returned is an
  attacker-controlled origin (`xss_via_fetched_content`).

A `fetch` in a client module is browser traffic and never SSRF. The [unsafe
deserialization](detection-capabilities/unsafe-deserialization.md) check reads server handlers only,
not browser code.

## Framework practice observations

Some poor practice needs no model. The report shows these checks in a separate section, **Framework
practice observations** (JSON `practice_observations`). They are not vulnerability findings and send
no request. `review` marks a check that a person should confirm.

| Check | Observation |
| --- | --- |
| NX-BP-01 | An entry authorized only by the root middleware |
| NX-BP-02 | A middleware matcher covers a page but not the API routes in the same area (review) |
| NX-BP-03 | The resolved `next` version is in a range with a known boundary advisory (CVE-2025-29927 middleware bypass; CVE-2025-66478 / CVE-2025-55182 React Server Components). Manifest observation, not reachability |
| NX-BP-04 | A secret-like `NEXT_PUBLIC_*` variable read in a client module or declared in a `.env*` file (the name is reported, never the value) |
| NX-BP-05 | A client module imports a server-only module (fs, child_process, Prisma or secret env) without `server-only` |
| NX-BP-06 | A route handler returns `error.message` / `stack` in a JSON response |
| NX-BP-07 | `x-forwarded-for` / `x-real-ip` used as identity in SQL, storage or logs |
| NX-BP-08 | `rewrites()` expose an API handler under a non-`/api` (especially dotfile) path |
| NX-BP-09 | Public Server Action arguments reach a sink/write without an established enforcing validator or authorization context (review) |
| NX-BP-10 | Open redirect: a browser location value becomes the navigation target |
| NX-BP-11 | Verified cookie writes omit security flags or tie secure to NODE_ENV |
| NX-BP-12 | No security headers in `next.config` `headers()` or middleware |
| NX-BP-13 | Wildcard image hosts or enabled SVG optimization without a content policy |
| NX-BP-14 | Wildcards in Server Action allowedOrigins |
| NX-BP-15 | Shared caching with user-context reads and no established user key (review) |
| NX-BP-16 | `host` / `x-forwarded-host` / `x-forwarded-proto` builds a URL returned in a response |
| NX-BP-17 | A page grants access from a client-controlled header or cookie compared with a literal |
| NX-BP-18 | Sensitive fields or schema-established whole rows cross a JSON, action-return or client-prop boundary (review) |
| NX-BP-19 | Credential, session or user data stored in `localStorage` / `sessionStorage` (review) |
| NX-BP-20 | A credential-like parameter in a request URL |
| NX-BP-21 | Message data without origin comparison, or sensitive wildcard postMessage (review) |
| NX-BP-22 | Client-controlled role data gates admin UI without an established authorization check on the called API (review) |
| CLIENT-PATH | A location value inserted unencoded into a same-origin request path (client-side path traversal) |
| CLIENT-QUERY | A location value inserted unencoded into a same-origin query string |

## Limits

- Values given to a component through its props are followed into one imported component, and shared state of React is not followed
  ([following values](how-it-works/following-values.md#javascript-and-typescript)).
- Raw SQL with a table or column name that is not literal is not linked to stored values
  ([following values](how-it-works/following-values.md#javascript-and-typescript)).
- Exports chosen at run time, parallel and intercepting routes, and wrappers around the Next.js configuration are not followed completely
  ([entries](how-it-works/entries.md#limits-and-nuances)).
- The advisory check NX-BP-03 reads the version of `next` only. It is not a check of your dependencies
  ([Dependency Audit](../audit/README.md)) and does not show that the weakness can be reached.

The [Vulnerable Next.js example](../samples/vuln-nextjs/README.md) shows Pages Router
findings, the open questions and the safe controls.
