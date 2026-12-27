# Detection capabilities

[Code Scan documentation](README.md) · [Interpreting results](interpreting-results.md) · [Analysis rules](analysis/README.md)

This page is the start for the question "what does Code Scan find in my language?".

1. Find the weakness in the [class table](#vulnerability-families). It shows the languages. The page
   of each weakness lists what is recorded, what stays in Review, and what is not recorded.
2. Check that your framework is in [languages and entry points](#languages-and-entry-points). Code
   that no supported entry reaches is not checked.
3. Check how your application is built in [supported scenarios](#supported-scenarios), such as
   middleware, mounted routers or message handlers.

A clean report says nothing about a weakness, language, framework or form that is not listed.
[What the statuses mean](interpreting-results.md#result-statuses)

<a id="vulnerability-families"></a>

## Vulnerability classes

<!-- begin generated weakness-classes: go test ./scan/internal/report -run TestGeneratedLists -update -->

| Class and coverage | CWE | Analyzer family | Languages | OWASP risk references |
|---|---|---|---|---|
| [SQL injection](detection-capabilities/sql-injection.md) | [CWE-89](https://cwe.mitre.org/data/definitions/89.html) | `sql` | JS/TS, Python, PHP, Java | [A05:2025 Injection](https://top10.owasp.org/2025/A05_2025-Injection/) |
| [NoSQL injection](detection-capabilities/nosql-injection.md) | [CWE-943](https://cwe.mitre.org/data/definitions/943.html) | `nosql` | JS/TS | — |
| [Cross-site scripting](detection-capabilities/cross-site-scripting.md) | [CWE-79](https://cwe.mitre.org/data/definitions/79.html) | `xss` | JS/TS, Python, PHP | [A05:2025 Injection](https://top10.owasp.org/2025/A05_2025-Injection/) |
| [OS command injection](detection-capabilities/command-injection.md) | [CWE-78](https://cwe.mitre.org/data/definitions/78.html) | `command` | JS/TS, Python, PHP, Java | [A05:2025 Injection](https://top10.owasp.org/2025/A05_2025-Injection/) |
| [Argument injection](detection-capabilities/argument-injection.md) | [CWE-88](https://cwe.mitre.org/data/definitions/88.html) | `command` | JS/TS, Python, PHP, Java | [A05:2025 Injection](https://top10.owasp.org/2025/A05_2025-Injection/) |
| [Path traversal](detection-capabilities/path-traversal.md) | [CWE-22](https://cwe.mitre.org/data/definitions/22.html) | `path` | JS/TS, Python, PHP, Java | [A01:2025 Broken Access Control](https://top10.owasp.org/2025/A01_2025-Broken_Access_Control/) |
| [Unrestricted file upload](detection-capabilities/file-upload.md) | [CWE-434](https://cwe.mitre.org/data/definitions/434.html) | `upload` | JS/TS, Python, PHP | [A06:2025 Insecure Design](https://top10.owasp.org/2025/A06_2025-Insecure_Design/) |
| [Server-side request forgery](detection-capabilities/server-side-request-forgery.md) | [CWE-918](https://cwe.mitre.org/data/definitions/918.html) | `ssrf` | JS/TS, Python, PHP | [A01:2025 Broken Access Control](https://top10.owasp.org/2025/A01_2025-Broken_Access_Control/) · [API7:2023 SSRF](https://api-security.owasp.org/editions/2023/en/0xa7-server-side-request-forgery/) |
| [Code injection](detection-capabilities/code-injection.md) | [CWE-95](https://cwe.mitre.org/data/definitions/95.html) | `code` | JS/TS, Python, PHP, Java | [A05:2025 Injection](https://top10.owasp.org/2025/A05_2025-Injection/) |
| [Server-side template injection](detection-capabilities/template-injection.md) | [CWE-1336](https://cwe.mitre.org/data/definitions/1336.html) | `code` | JS/TS, Python, PHP, Java | — |
| [Unsafe deserialization](detection-capabilities/unsafe-deserialization.md) | [CWE-502](https://cwe.mitre.org/data/definitions/502.html) | `deserialization` | JS/TS, Python, PHP, Java | — |
| [Information exposure](detection-capabilities/information-exposure.md) | [CWE-200](https://cwe.mitre.org/data/definitions/200.html), [CWE-215](https://cwe.mitre.org/data/definitions/215.html) | `exposure` | JS/TS, PHP | [A02:2025 Security Misconfiguration](https://top10.owasp.org/2025/A02_2025-Security_Misconfiguration/) |
| [Credential response disclosure](detection-capabilities/information-exposure.md#credential-fields-in-related-response-records) | [CWE-201](https://cwe.mitre.org/data/definitions/201.html) | `authorization` | JS/TS | [API3:2023 Broken Object Property Level Authorization](https://api-security.owasp.org/editions/2023/en/0xa3-broken-object-property-level-authorization/) |
| [Mass assignment](detection-capabilities/mass-assignment.md) | [CWE-915](https://cwe.mitre.org/data/definitions/915.html) | `mass-assignment` | JS/TS, PHP | [API3:2023 Broken Object Property Level Authorization](https://api-security.owasp.org/editions/2023/en/0xa3-broken-object-property-level-authorization/) |
| [Missing authorization](detection-capabilities/missing-authorization.md) | [CWE-862](https://cwe.mitre.org/data/definitions/862.html), [CWE-639](https://cwe.mitre.org/data/definitions/639.html), [CWE-291](https://cwe.mitre.org/data/definitions/291.html) | `authorization` | JS/TS, PHP | [A01:2025 Broken Access Control](https://top10.owasp.org/2025/A01_2025-Broken_Access_Control/) |
| [Account enumeration](detection-capabilities/account-enumeration.md) | [CWE-204](https://cwe.mitre.org/data/definitions/204.html) | `account` | JS/TS, PHP | [A07:2025 Authentication Failures](https://top10.owasp.org/2025/A07_2025-Authentication_Failures/) |
| [Weak password recovery](detection-capabilities/weak-password-recovery.md) | [CWE-640](https://cwe.mitre.org/data/definitions/640.html), [CWE-1287](https://cwe.mitre.org/data/definitions/1287.html) | `account` | PHP | [A07:2025 Authentication Failures](https://top10.owasp.org/2025/A07_2025-Authentication_Failures/) |
| [Weak password hashing](detection-capabilities/weak-password-hashing.md) | [CWE-916](https://cwe.mitre.org/data/definitions/916.html) | `account` | JS/TS, PHP | [A04:2025 Cryptographic Failures](https://top10.owasp.org/2025/A04_2025-Cryptographic_Failures/) |
| [Insecure configuration](detection-capabilities/insecure-configuration.md) | [CWE-548](https://cwe.mitre.org/data/definitions/548.html), [CWE-352](https://cwe.mitre.org/data/definitions/352.html), [CWE-1004](https://cwe.mitre.org/data/definitions/1004.html), [CWE-614](https://cwe.mitre.org/data/definitions/614.html), [CWE-489](https://cwe.mitre.org/data/definitions/489.html), [CWE-98](https://cwe.mitre.org/data/definitions/98.html), [CWE-732](https://cwe.mitre.org/data/definitions/732.html) | `configuration` | JS/TS, PHP | [A02:2025 Security Misconfiguration](https://top10.owasp.org/2025/A02_2025-Security_Misconfiguration/) |
| [Prototype pollution](detection-capabilities/prototype-pollution.md) | [CWE-1321](https://cwe.mitre.org/data/definitions/1321.html) | `pollution` | JS/TS | — |
| [Open redirect](detection-capabilities/open-redirect.md) | [CWE-601](https://cwe.mitre.org/data/definitions/601.html) | `redirect` | JS/TS, Python, PHP, Java | [A01:2025 Broken Access Control](https://top10.owasp.org/2025/A01_2025-Broken_Access_Control/) |
| [Sensitive data in logs](detection-capabilities/sensitive-data-logging.md) | [CWE-532](https://cwe.mitre.org/data/definitions/532.html) | `logging` | JS/TS, Python, PHP, Java | [A09:2025 Security Logging and Alerting Failures](https://top10.owasp.org/2025/A09_2025-Security_Logging_and_Alerting_Failures/) |

<!-- end generated weakness-classes -->

CWE identifies the weakness. OWASP Top 10 references use the edition they name and group weaknesses
into broader risks. [OWASP Web Top 10](https://top10.owasp.org/) · [OWASP API Top
10](https://api-security.owasp.org/)

**Languages** names the languages in which the class is read. A language that is not listed gets no
record of the class. Deployment files, such as a Dockerfile, web server or `php.ini` settings, are
read only when the scan includes PHP files.

**Analyzer family** is the name for [`--only-family` and
`--skip-family`](running-scans.md#analyzer-families). One family can cover several weaknesses. The
table is generated from the code.

**Libraries.** SQL text that reaches a call is recorded for any driver, and calls of the MongoDB
driver are found by following the client back to the package. Most other operations are recorded
only for the libraries that the page of the weakness names.
[Why](../technical-approach.md#generalize-detection)

## Practice checks and observations

| Check or observation | Selector | Coverage |
|---|---|---|
| Input validation | `input-validation` | [A declared rule for a field and its enforcement](detection-capabilities/input-validation.md) |
| Outbound calls | `outbound` | [Where the address of a call comes from](interpreting-results.md#outbound-observations-and-ssrf). JavaScript and TypeScript record every origin. Python and PHP record addresses from stored or fetched data. Java records a [fixed string passed to `RestOperations.headForHeaders(String)`](analysis/ssrf.md#java-fixed-destinations). A request-controlled address also gives an `ssrf` record in the calls that the [SSRF page](detection-capabilities/server-side-request-forgery.md) lists |
| Next.js practice checks | None. They need no model | [NX-BP checks](nextjs-support.md#framework-practice-observations) |

<a id="languages-frameworks-and-entries"></a>

## Languages and entry points

| Language | Entries | Pages |
|---|---|---|
| JavaScript and TypeScript | HTTP handlers in Express, Fastify and Hapi, and in [other frameworks](analysis/node-inputs.md#routes-of-other-frameworks) in which a route is a call, such as Koa, Hono and Restify; Next.js routes, pages and Server Actions; browser code; Apollo GraphQL resolvers; unary gRPC methods; [functions that the project does not call](analysis/node-inputs.md#functions-without-a-route) | [Node.js servers, GraphQL and gRPC](analysis/node-inputs.md) · [Next.js](nextjs-support.md) · [Browser code](analysis/xss.md#stored-and-browser-analysis) |
| Python | Flask, Flask-RESTX, FastAPI, Quart, Django, Falcon, Bottle, Pyramid, aiohttp and WSGI. Routes of any other framework by the form of the code, and functions that the project does not call | [Python](python-support.md#entries-and-request-values) |
| PHP | Each `.php` and `.phtml` file that the server can serve; Symfony routes from attributes, annotations and YAML; routes of any other framework by the form of the code, and functions that the project does not call | [PHP](php-support.md) · [Symfony](symfony-support.md), with [every form](detection-capabilities/symfony.md) · [Twig templates](detection-capabilities/twig.md) |

**Express routes that are found:** `get`, `post`, `put`, `patch`, `delete`, `head`, `options`, `all` and `use` with a path
that starts with `/`, `'*'`, a regular expression, or a list of them, also as a chain, `app.route('/path').get(handler).put(handler)`, and
behind another registration, `app.use(check).get('/path', handler)`. Path, verb and handler
can stand in a constant, a list, an object, a table with `for...of`, `forEach` or `map`, or another file, and a mounted router
has its full path ([what is read](analysis/node-inputs.md#values-of-a-route)). **A value that is not read,** such as `process.env.BASE`
or a list that the code changes, gives the gap `dynamic_path` or `dynamic_registration_unresolved` at that line. Compare the entries of a report with the routes of your application
([details](analysis/node-inputs.md#supported-http-boundary)).

**Access of an entry.** An Express entry records the authentication middleware in its chain, and a
Symfony route records the access that the security configuration requires. The
[authorization](detection-capabilities/missing-authorization.md) check uses it.

**Stored data in Express applications.** The exposure, mass assignment, authorization, account and
configuration checks also read applications that use Sequelize, Mongoose or a collection with
MongoDB-like methods
([details](detection-capabilities/information-exposure.md#javascript-and-typescript-express)).

**Java HTTP handlers.** With `--analyze`, the `callables` collection in `findings.json` includes methods with bodies and
lambdas they return directly. For example, `Runnable task() { return () -> {}; }` contributes the method `task` and its
lambda. An abstract declaration contributes neither. For supported annotated handlers the scanner follows a named
query or header value to a [logging call](detection-capabilities/sensitive-data-logging.md#java-handlers),
a [file read](detection-capabilities/path-traversal.md#recorded-and-decidable), a
[call with SQL text](detection-capabilities/sql-injection.md#java-handlers), a
[process argument](analysis/command-injection.md#java-process-arguments),
[Java script source](analysis/code-injection.md#java-script-source),
[inline template source](analysis/code-injection.md#java-inline-templates),
[a Java object decoder](analysis/deserialization.md#java-http-strings) or a
[servlet redirect](analysis/open-redirect.md#java-servlet-destinations). Each can occur directly
or in one same-class helper; a call with SQL text is
[followed further](detection-capabilities/sql-injection.md#java-handlers). A [fixed destination](analysis/ssrf.md#java-fixed-destinations)
of `RestOperations.headForHeaders(String)` is recorded separately without a decision.
See [Java scan scope and coverage](running-scans.md#java-scan-scope-and-coverage).

`--list` recognizes Go files. Go has no runner.

<a id="supported-scenarios"></a>

## Supported scenarios

This table shows how Code Scan handles common ways to build an application, by language. Each cell
gives one of three labels:

- **Supported:** Code Scan reads the form, and the result can be decided.
- **Partial:** Code Scan finds the problem, but part of the code is not read or no question is asked, so
  some results stay in Review or are never Protected. The cell says why.
- **Not covered:** Code Scan gives no record for this form.

When the answer depends on the framework, the cell gives a label for each group. Frameworks are named
only as examples. Follow the link in a cell for the details.

| # | Scenario | JavaScript and TypeScript | Python | PHP |
|---|---|---|---|---|
| 1 | **One helper that many entries reach** | **Supported.** One row under Shared code and middleware lists every caller with its own result ([shared code](interpreting-results.md#shared-code)) | **Supported.** Same ([shared code](interpreting-results.md#shared-code)) | **Supported.** Same ([shared code](interpreting-results.md#shared-code)) |
| 2 | **A function that the project never calls**, such as a hook or a handler that a package calls | **Partial.** Found as a `function` entry. The decision model is asked who sets its values. Never Protected (`function_origin_unread`). Not linked to the routes it runs for ([details](analysis/node-inputs.md#functions-without-a-route)) | **Partial.** Same ([details](python-support.md#functions-without-a-route)) | **Partial.** Same ([details](php-support.md#functions-without-a-route)) |
| 3 | **A route of a framework without its own reader**, such as Koa, Hono, NestJS, Laravel or Slim | **Partial.** Found by its form. Code that runs before the handler is not read, so the result is never Protected (`framework_unknown`). Login, authorization and field checks are not made for it ([details](analysis/node-inputs.md#routes-of-other-frameworks)) | **Partial.** Same for the route. The field check is made, for parameters of the handler only. Python has no login or authorization check ([details](python-support.md#routes-of-any-framework)) | **Partial.** Same ([details](php-support.md#routes-of-any-framework)) |
| 4 | **A mounted router or a route prefix** | **Partial.** Express mounts, the Fastify `prefix` and a router's `prefix` are read. A router handed with the application or another router to code that was not read, `mount(app, orders)`, keeps its own path, and the entry says that the path can lack a prefix. Known gap: a package that was not read, holds the application and mounts the router itself, `plugins.register(orders)`: the route shows `/orders` while the real address can be `/api/orders`, and no note is shown; no finding or status changes ([issue 424](https://github.com/zazzcode/zazzles/issues/424)). A group callback keeps its own path, and nothing says so ([details](analysis/node-inputs.md#values-of-a-route)) | **Partial.** A Blueprint or `APIRouter` mounted once with a literal prefix, and Django `include`, are read. A Blueprint or `APIRouter` mounted twice or not at all gives one route with the gap `route_mount_unresolved`; so does one mounted at a prefix that is not literal or with `**options`. Left out, and nothing says so: the prefix of a Blueprint mounted once on a Blueprint, the path of a mounted application whose router is mounted once, the prefix of a router of an unknown framework, and a Django `include` below a path that is not text ([details](how-it-works/entries.md#python-mounts-and-prefixes)) | **Partial.** A Symfony class route, `Route::prefix(...)->group(...)` and `$app->group(...)` are read. `Route::controller(...)->group(...)` is found under the function. A prefix that the framework adds itself, such as `/wp-json`, is not shown ([details](php-support.md#routes-of-any-framework)) |
| 5 | **Middleware handed to the server**, such as `app.use(check)`, `@app.before_request` or `$app->add($check)` | **Partial.** A problem inside it is found under a `function` entry, not on the routes that it runs for. A record on an Express route also shows the code of the middleware before it, and there `app.use('/path', check)` is an entry of its own; in an unknown framework the problem stands under the `function` entry. HTML that a Next.js `middleware.ts` returns is missed ([forms](how-it-works/middleware-by-language.md#html-that-is-missed)). A Next.js `middleware.ts` is read as a step of the routes that its literal matcher covers ([Express](analysis/node-inputs.md#supported-http-boundary), [Next.js](nextjs-support.md#entries)). The saved file records `app.use(check)` as a [registration](findings-schema.md#registered-functions) tied to the entries on `app`, an Express middleware that the access evidence records with its order, and `middleware.ts` as a row tied to the routes that its matcher covers. The page [shows the line as a fact](interpreting-results.md#registered-functions). A route of a call not named after an HTTP method, `hub.route(...)`, is no entry ([issue 271](https://github.com/zazzcode/zazzles/issues/271)) ([registrations](how-it-works/middleware-by-language.md#javascript-and-typescript)). | **Partial.** Found under a `function` entry, not on its routes ([details](python-support.md#functions-without-a-route)). Most HTML that it returns is missed ([forms](how-it-works/middleware-by-language.md#html-that-is-missed)). The saved file records `app.before_request(check)` and `@bus.before` as a registration tied to the entries on the object. The page [shows the line as a fact](interpreting-results.md#registered-functions) ([registrations](how-it-works/middleware-by-language.md#python)). | **Partial.** Found under a `function` entry, not on its routes ([details](php-support.md#functions-without-a-route)). HTML that it returns as text is missed ([forms](how-it-works/middleware-by-language.md#html-that-is-missed)). The saved file records `$app->add(...)` with a function, method or closure of the project as a registration tied to the entries on `$app`. The page [shows the line as a fact](interpreting-results.md#registered-functions). `$app->mount(path, Class::class)` is no entry ([issue 272](https://github.com/zazzcode/zazzles/issues/272)) ([registrations](how-it-works/middleware-by-language.md#php)). |
| 6 | **A middleware factory**, such as `app.use(isAuthorized())` | **Partial.** The function that the factory returns is a `function` entry with no name, shown as `(no name)` with its file and line. Its code is a function of its own in the report, `function returned by isAuthorized`, never the factory's. It is not linked to `app.use(...)` or to its routes ([details](analysis/node-inputs.md#functions-without-a-route)). The saved file records the line as a registration with `result_handed`, whose definition is the factory `isAuthorized` and not the function that it returns, tied to the entries on the object. The page [shows the line as a fact](interpreting-results.md#registered-functions) ([registrations](how-it-works/middleware-by-language.md#javascript-and-typescript)). | **Partial.** The inner function has a name and is a `function` entry. A returned `lambda` is a function of its own, `function returned by` its factory. Not linked to its routes ([details](python-support.md#functions-without-a-route)). The saved file records the line as a registration with `result_handed`, tied to the entries on the object. The page [shows the line as a fact](interpreting-results.md#registered-functions) ([registrations](how-it-works/middleware-by-language.md#python)). | **Partial.** A closure returned by the factory, as in `$app->add(auth())`, is a `function` entry with no name, shown as `(no name)` with its file and line. Its code is a function of its own in the report, `function returned by auth`. Not linked to `$app->add(...)` or to its routes ([details](php-support.md#functions-without-a-route)). The saved file records the line as a registration with `result_handed`, tied to the entries on the object. The page [shows the line as a fact](interpreting-results.md#registered-functions) ([registrations](how-it-works/middleware-by-language.md#php)). |
| 7 | **A middleware list in settings**, such as Django's `MIDDLEWARE` texts, a NestJS provider list or a list of `Foo::class` | **Partial.** A problem in a listed class is found under a `function` entry for its method. The list is not read as a link to routes ([details](analysis/node-inputs.md#functions-without-a-route)). **Not covered** as a registration: JavaScript has no full name in text, and a class in a provider list is neither saved nor counted ([registrations](how-it-works/middleware-by-language.md#javascript-and-typescript)). | **Partial.** A full dotted name in a text hands the class over: a problem inside is found under a `function` entry. A log line in such middleware is read. Not linked to its routes ([details](python-support.md#functions-without-a-route)). The saved file records the text as a registration of the site kind `text`, tied to no entry: the page [lists it](interpreting-results.md#registered-functions) when it has a problem inside, and else counts it ([registrations](how-it-works/middleware-by-language.md#python)). | **Partial.** A problem in a class named as `Foo::class` in a list is found under a `function` entry for its method. The list is not read as a link to routes ([details](php-support.md#functions-without-a-route)). A namespaced name in a string or in a file that is no program, such as `config/services.yaml` when `composer.json` maps the namespace, is saved as a registration of the site kind `text`, tied to no entry: the page [lists it](interpreting-results.md#registered-functions) when it has a problem inside, and else counts it ([registrations](how-it-works/middleware-by-language.md#php)). |
| 8 | **A login or check in the chain of a route**, such as `app.get('/a', login, show)` or `app.use(login)` before it | **Supported** in Express: the entry records its login, and one that perhaps runs gives `access_guard_uncertain`. **Partial** in other frameworks: see row 3 ([details](analysis/node-inputs.md#supported-http-boundary)) | **Not covered.** The authorization check does not read Python. For a guard written as a decorator, see row 9 ([details](python-support.md#families-without-python-support)) | **Supported** in Symfony: the route records the access that the security configuration requires. **Partial** in other frameworks: middleware is not read, see row 3 ([Symfony](detection-capabilities/symfony.md#entries)) |
| 9 | **A guard written as a mark**, such as `@UseGuards(AuthGuard)`, `@login_required` or `#[IsGranted]` | **Partial.** The route is found by its mark, but the guard is not read: never Protected, and no login or authorization check ([details](analysis/node-inputs.md#routes-of-other-frameworks)). The saved file records the guard named in the decorator as a registration tied to the routes it marks, and the page [shows it as a fact](interpreting-results.md#registered-functions). What it checks is still not read ([registrations](how-it-works/middleware-by-language.md#javascript-and-typescript)). | **Partial.** Another decorator on a route gives the gap `python_decorator_unresolved`: what it checks is not read. No authorization check in Python ([details](python-support.md#decorators-on-a-route)). A decorator defined in the project is saved as a registration tied to the route it marks when it is written below the decorator that registers the route; above it, it does not run for that route and gets no such tie. The page [shows it as a fact](interpreting-results.md#registered-functions). One of a package gives none ([registrations](how-it-works/middleware-by-language.md#python)). | **Supported** for Symfony `#[IsGranted]`, read as the route's access. **Partial** for the marks of other frameworks: not read ([Symfony](detection-capabilities/symfony.md#entries)). The saved file records the class named in an attribute, `#[UseGuard(AuthGuard::class)]`, as a registration tied to the routes it marks, and the page [shows it as a fact](interpreting-results.md#registered-functions) ([registrations](how-it-works/middleware-by-language.md#php)). |
| 10 | **GraphQL resolvers and gRPC methods** | **Supported** for Apollo GraphQL and unary gRPC: the schema gives the entry its name and its arguments. **Partial** for other libraries: a `function` entry, as in row 2 ([GraphQL](analysis/node-inputs.md#bounded-apollo-graphql-analysis), [gRPC](analysis/node-inputs.md#bounded-nodejs-unary-grpc-analysis)) | **Partial.** A `function` entry, as in row 2 ([details](how-it-works/other-entries.md#what-is-no-web-route)) | **Partial.** A `function` entry, as in row 2 ([details](php-support.md#functions-without-a-route)) |
| 11 | **Message and queue handlers, jobs, console commands and tools for AI models** | **Partial.** A `function` entry, as in row 2. A queue counts as outside unless the source shows that only fixed values are queued ([details](how-it-works/other-entries.md#messages-and-jobs)) | **Partial.** Same ([details](how-it-works/other-entries.md#messages-and-jobs)) | **Partial.** Same, also in a Symfony project ([details](how-it-works/other-entries.md#messages-and-jobs)) |
| 12 | **An outbound request whose address no request value chooses**, such as an address from the environment | **Partial.** Recorded as an outbound observation with the origin of the address, also an address from the environment or a constant. It stays in Review as "not run": no question is asked ([details](interpreting-results.md#outbound-observations-and-ssrf)) | **Partial** for an address from stored or fetched data: same as JavaScript. **Not covered** for an address from the environment or a constant: no record ([details](interpreting-results.md#outbound-observations-and-ssrf)) | **Partial** for an address from stored or fetched data: same as JavaScript. **Not covered** for an address from the environment or a constant: no record ([details](interpreting-results.md#outbound-observations-and-ssrf)) |
| 13 | **A log line that writes a configured address or secret** | **Partial.** A secret that the same route also uses as a credential is decided. An address whose only use is as the destination of a request stays in Review without a model request (`LOG-R04`) ([details](detection-capabilities/sensitive-data-logging.md#configured-uses)) | **Partial.** Same. A value read at the top of a file is not followed (`LOG-N08`) ([details](detection-capabilities/sensitive-data-logging.md#configured-uses)) | **Partial.** Same. An `Authorization` header counts only with the HTTP client of Symfony ([details](detection-capabilities/sensitive-data-logging.md#configured-uses)) |
| 14 | **A value that one request stores and another reads** | **Partial.** Linked for Mongoose, Sequelize, sql.js and stores inside a module. With no writer found, the record stays in Review (`storage_origin_unresolved`) ([details](analysis/xss.md#stored-and-browser-analysis)) | **Partial.** Linked for a page that shows a value from SQLite, when the statements that write and read it are literal. Otherwise Review, as in JavaScript ([details](how-it-works/following-values.md#python-stored-values)) | **Partial.** Linked for `$_SESSION`, and for database columns when the statements are literal. Otherwise Review ([details](php-support.md#entries-and-request-values)) |

An address that a request chooses is a [server-side request forgery](detection-capabilities/server-side-request-forgery.md)
record and is judged; see the [class table](#vulnerability-families).

<a id="which-rules-are-generic"></a>

<a id="second-order-and-stored-values"></a>

## Shared evidence and stored values

A value that one request stores and another reads can be linked when the scanner finds both the
write and the read. When no writer is found, the record can stay in Review with
`storage_origin_unresolved`. A request value that only selects a stored record does not say where
the content of the record comes from. [Stored and browser
analysis](analysis/xss.md#stored-and-browser-analysis)

Which stores are linked depends on the language: [JavaScript and
TypeScript](analysis/xss.md#stored-and-browser-analysis), [Python](how-it-works/following-values.md#python-stored-values) and
[PHP](php-support.md#entries-and-request-values).

In a Symfony project, Code Scan also finds out which stored fields hold a credential, the login name
or the source of a user's roles. It reads this from the security configuration and interfaces, never
from a field name; a name is only a hint. [Census
rules](analysis/mass-assignment.md#security-field-census)

<a id="prototype-pollution-known-gaps"></a><a id="prototype-pollution-coverage"></a>

The forms and gaps of prototype pollution are on [its page](detection-capabilities/prototype-pollution.md).

<a id="not-covered"></a>

## Coverage boundaries

Code Scan reads source. It does not find:

- **Vulnerable packages.** [Dependency Audit](../audit/README.md) does.
- **Weaknesses that only the running system shows**, such as network rules, the settings of a live server or
  data in a database.
- **Weaknesses without a check**, such as committed secrets, cross-site request forgery outside the
  Symfony setting, XML external entities, token verification, rate limits, business rules, races between a
  check and an update, an answer to a challenge that can be used again, a home-made token that is encoded and
  not signed, and input that expands without a limit. Checks for some of these, such as XML external entities
  and a rate limit on login attempts, are planned and give no result today
  ([the planned checks](../technical-approach.md#missing-protections)).
  [What the comparison missed](scanner-comparison.md#what-code-scan-misses)
