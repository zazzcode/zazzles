# Detection capabilities

[Code Scan documentation](README.md) · [Interpreting results](interpreting-results.md) · [Analysis rules](analysis/README.md)

This page is the start for the question "what does Code Scan find in my language?".

1. Find the weakness in the [class table](#vulnerability-families). It shows the languages. The page
   of each weakness lists what is recorded, what stays in Review, and what is not recorded.
2. Check that your framework is in [languages and entry points](#languages-and-entry-points). Code
   that no supported entry reaches is not checked.

A clean report says nothing about a weakness, language, framework or form that is not listed.
[What the statuses mean](interpreting-results.md#result-statuses)

<a id="vulnerability-families"></a>

## Vulnerability classes

<!-- begin generated weakness-classes: go test ./scan/internal/report -run TestGeneratedLists -update -->

| Class and coverage | CWE | Analyzer family | Languages | OWASP risk references |
|---|---|---|---|---|
| [SQL injection](detection-capabilities/sql-injection.md) | [CWE-89](https://cwe.mitre.org/data/definitions/89.html) | `sql` | JS/TS, Python, PHP | [A05:2025 Injection](https://top10.owasp.org/2025/A05_2025-Injection/) |
| [NoSQL injection](detection-capabilities/nosql-injection.md) | [CWE-943](https://cwe.mitre.org/data/definitions/943.html) | `nosql` | JS/TS | — |
| [Cross-site scripting](detection-capabilities/cross-site-scripting.md) | [CWE-79](https://cwe.mitre.org/data/definitions/79.html) | `xss` | JS/TS, Python, PHP | [A05:2025 Injection](https://top10.owasp.org/2025/A05_2025-Injection/) |
| [OS command injection](detection-capabilities/command-injection.md) | [CWE-78](https://cwe.mitre.org/data/definitions/78.html) | `command` | JS/TS, Python, PHP | [A05:2025 Injection](https://top10.owasp.org/2025/A05_2025-Injection/) |
| [Argument injection](detection-capabilities/argument-injection.md) | [CWE-88](https://cwe.mitre.org/data/definitions/88.html) | `command` | JS/TS, Python, PHP | [A05:2025 Injection](https://top10.owasp.org/2025/A05_2025-Injection/) |
| [Path traversal](detection-capabilities/path-traversal.md) | [CWE-22](https://cwe.mitre.org/data/definitions/22.html) | `path` | JS/TS, Python, PHP | [A01:2025 Broken Access Control](https://top10.owasp.org/2025/A01_2025-Broken_Access_Control/) |
| [Unrestricted file upload](detection-capabilities/file-upload.md) | [CWE-434](https://cwe.mitre.org/data/definitions/434.html) | `upload` | JS/TS, Python, PHP | [A06:2025 Insecure Design](https://top10.owasp.org/2025/A06_2025-Insecure_Design/) |
| [Server-side request forgery](detection-capabilities/server-side-request-forgery.md) | [CWE-918](https://cwe.mitre.org/data/definitions/918.html) | `ssrf` | JS/TS, Python, PHP | [A01:2025 Broken Access Control](https://top10.owasp.org/2025/A01_2025-Broken_Access_Control/) · [API7:2023 SSRF](https://api-security.owasp.org/editions/2023/en/0xa7-server-side-request-forgery/) |
| [Code injection](detection-capabilities/code-injection.md) | [CWE-95](https://cwe.mitre.org/data/definitions/95.html) | `code` | JS/TS, Python, PHP | [A05:2025 Injection](https://top10.owasp.org/2025/A05_2025-Injection/) |
| [Server-side template injection](detection-capabilities/template-injection.md) | [CWE-1336](https://cwe.mitre.org/data/definitions/1336.html) | `code` | JS/TS, Python, PHP | — |
| [Unsafe deserialization](detection-capabilities/unsafe-deserialization.md) | [CWE-502](https://cwe.mitre.org/data/definitions/502.html) | `deserialization` | JS/TS, Python, PHP | — |
| [Information exposure](detection-capabilities/information-exposure.md) | [CWE-200](https://cwe.mitre.org/data/definitions/200.html), [CWE-215](https://cwe.mitre.org/data/definitions/215.html) | `exposure` | JS/TS, PHP | [A02:2025 Security Misconfiguration](https://top10.owasp.org/2025/A02_2025-Security_Misconfiguration/) |
| [Credential response disclosure](detection-capabilities/information-exposure.md#credential-fields-in-related-response-records) | [CWE-201](https://cwe.mitre.org/data/definitions/201.html) | `authorization` | JS/TS | [API3:2023 Broken Object Property Level Authorization](https://api-security.owasp.org/editions/2023/en/0xa3-broken-object-property-level-authorization/) |
| [Mass assignment](detection-capabilities/mass-assignment.md) | [CWE-915](https://cwe.mitre.org/data/definitions/915.html) | `mass-assignment` | JS/TS, PHP | [API3:2023 Broken Object Property Level Authorization](https://api-security.owasp.org/editions/2023/en/0xa3-broken-object-property-level-authorization/) |
| [Missing authorization](detection-capabilities/missing-authorization.md) | [CWE-862](https://cwe.mitre.org/data/definitions/862.html), [CWE-639](https://cwe.mitre.org/data/definitions/639.html), [CWE-291](https://cwe.mitre.org/data/definitions/291.html) | `authorization` | JS/TS, PHP | [A01:2025 Broken Access Control](https://top10.owasp.org/2025/A01_2025-Broken_Access_Control/) |
| [Account enumeration](detection-capabilities/account-enumeration.md) | [CWE-204](https://cwe.mitre.org/data/definitions/204.html) | `account` | JS/TS, PHP | [A07:2025 Authentication Failures](https://top10.owasp.org/2025/A07_2025-Authentication_Failures/) |
| [Weak password recovery](detection-capabilities/weak-password-recovery.md) | [CWE-640](https://cwe.mitre.org/data/definitions/640.html), [CWE-1287](https://cwe.mitre.org/data/definitions/1287.html) | `account` | PHP | [A07:2025 Authentication Failures](https://top10.owasp.org/2025/A07_2025-Authentication_Failures/) |
| [Weak password hashing](detection-capabilities/weak-password-hashing.md) | [CWE-916](https://cwe.mitre.org/data/definitions/916.html) | `account` | JS/TS, PHP | [A04:2025 Cryptographic Failures](https://top10.owasp.org/2025/A04_2025-Cryptographic_Failures/) |
| [Insecure configuration](detection-capabilities/insecure-configuration.md) | [CWE-548](https://cwe.mitre.org/data/definitions/548.html), [CWE-352](https://cwe.mitre.org/data/definitions/352.html), [CWE-1004](https://cwe.mitre.org/data/definitions/1004.html), [CWE-614](https://cwe.mitre.org/data/definitions/614.html), [CWE-489](https://cwe.mitre.org/data/definitions/489.html), [CWE-98](https://cwe.mitre.org/data/definitions/98.html), [CWE-732](https://cwe.mitre.org/data/definitions/732.html) | `configuration` | JS/TS, PHP | [A02:2025 Security Misconfiguration](https://top10.owasp.org/2025/A02_2025-Security_Misconfiguration/) |
| [Prototype pollution](detection-capabilities/prototype-pollution.md) | [CWE-1321](https://cwe.mitre.org/data/definitions/1321.html) | `pollution` | JS/TS | — |
| [Open redirect](detection-capabilities/open-redirect.md) | [CWE-601](https://cwe.mitre.org/data/definitions/601.html) | `redirect` | JS/TS, Python, PHP | [A01:2025 Broken Access Control](https://top10.owasp.org/2025/A01_2025-Broken_Access_Control/) |
| [Sensitive data in logs](detection-capabilities/sensitive-data-logging.md) | [CWE-532](https://cwe.mitre.org/data/definitions/532.html) | `logging` | JS/TS, Python, PHP | [A09:2025 Security Logging and Alerting Failures](https://top10.owasp.org/2025/A09_2025-Security_Logging_and_Alerting_Failures/) |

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
| Outbound calls | `outbound` | [Where the address of a call comes from](interpreting-results.md#outbound-observations-and-ssrf). JavaScript and TypeScript record every origin; Python and PHP only an address from stored or fetched data. A request-controlled address also gives an `ssrf` record in the calls that the [SSRF page](detection-capabilities/server-side-request-forgery.md) lists |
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

Go and Java files are listed by `--list` and not analyzed.

<a id="which-rules-are-generic"></a>

<a id="second-order-and-stored-values"></a>

## Shared evidence and stored values

A value that one request stores and another reads can be linked when the scanner finds both the
write and the read. When no writer is found, the record can stay in Review with
`storage_origin_unresolved`. A request value that only selects a stored record does not say where
the content of the record comes from. [Stored and browser
analysis](analysis/xss.md#stored-and-browser-analysis)

Which stores are linked depends on the language: [JavaScript and
TypeScript](analysis/xss.md#stored-and-browser-analysis), [Python](python-support.md#stored-values) and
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
  Symfony setting, XML external entities, token verification, rate limits, races and business rules.
  [What the comparison missed](scanner-comparison.md#what-code-scan-misses)
