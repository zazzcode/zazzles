# Information exposure

[Detection capabilities](../detection-capabilities.md) · [Analysis rules](../analysis/information-exposure.md)

The `exposure` family records a diagnostic operation whose output reveals server configuration,
environment, runtime state or a call stack, when an HTTP entry reaches it. A judged scan can
report **Information exposure**
([CWE-200](https://cwe.mitre.org/data/definitions/200.html),
[CWE-215](https://cwe.mitre.org/data/definitions/215.html)). Use `--only-family exposure` with
`--analyze --judge` to assess this family alone. The family reads PHP, JavaScript and TypeScript.
Python has no adapter for it, so a Python application gets no exposure record.

The claim has no request source. It is about an operation that an entry reaches, not a value
that flows from a request.

| Operation | Recorded when |
| --- | --- |
| [`phpinfo()`](https://www.php.net/manual/en/function.phpinfo.php) | Always. A literal `INFO_*` flag is recorded |
| `debug_print_backtrace()` | Always |
| `var_dump`, `debug_zval_refcount`, and `var_export` or `print_r` that print | An argument is `$_SERVER`, `$_ENV`, `$GLOBALS`, `getenv()` with no argument, `get_defined_vars()`, `ini_get_all()` or `get_defined_constants()` |
| `echo`, `print`, a Symfony `Response` body or `setContent`, or a Twig output | The value comes from `getenv()` with no argument, `php_uname()`, `phpversion()`, `ini_get_all()`, or a returning `print_r` or `var_export` over one of the arrays above |
| Symfony `dump()` and `dd()` | Always, in Review (below) |

Plain PHP files under the scanned root and Symfony routes are both entries. An operation
inside a file that runs only from the command line has no entry and records nothing.

## Recorded and decidable

Each record names the operation, what it reveals (`configuration`, `environment`,
`runtime_state` or `stack`), and every condition that dominates it on the path, such as a role
check that throws. A condition is evidence, not a filter. The decision model judges whether it
restricts the caller.

## Recorded in Review

| Gap | Meaning |
| --- | --- |
| `diagnostic_output_environment_dependent` | Symfony `dump()` and `dd()` print only when the debug component is active. Whether a deployment enables it is not in the source |

## Not recorded

- A dump of an ordinary local value, such as an entity or a request object passed to
  `var_dump`. That is a code smell, not this claim.
- A returning `print_r` or `var_export` whose result is never output.
- Debug mode, the web profiler and other configuration-driven exposure.
- Error messages and stack traces returned by exception handling.

## Remediation

Remove the diagnostic call from served code. If a diagnostic page is required, restrict it to an
authenticated administrator and disable it outside development.

## JavaScript and TypeScript (Express)

The family also records these operations in Express applications. Each is a documented contract
of a library or of the Node.js `process` object, never a name.

| Operation | Recorded when |
| --- | --- |
| The [`errorhandler`](https://github.com/expressjs/errorhandler#readme) middleware | Passed to `app.use` or a route. It sends the stack trace of an error |
| prom-client `register.metrics()` | Sent as a response body. A constant bound to the registry one step away counts |
| swagger-ui-express `setup(...)` | Passed to `app.use` or a route. Resolves supported OpenAPI and Swagger operands and the initializer that serializes them |
| `process.env`, `process.memoryUsage()` and its siblings, an error's `stack` | The whole response body |

An `app.use(...)` call with no path is middleware, not a route; the scanner registers one
`USE /` entry for it so the record has an entry. A condition on `process.env.NODE_ENV` that
dominates the operation is recorded as a guard, never as a filter. Contract:
`node-diagnostic-output-v1`.


For static documentation, Code Scan can trace an unchanged inline object or a verified local
JSON or YAML read into the client initializer. A Confirmed data exposure requires a
sensitive content witness. A resolved public API description may be Not applicable for internal-state
disclosure. Dynamic content or an unresolved shared initializer stays in Review.
[Rendered-document analysis](../analysis/information-exposure.md#rendered-api-documentation)

## Credential fields in related response records

Use `--only-family authorization` to include credential disclosures from related records. This class is
read in JavaScript and TypeScript only.
The scanner follows a verified relationship read into a JSON body emitted by Express
(`res.json`, `res.send`) or a supported Next.js route handler (`Response.json`,
`NextResponse.json`). A model-bound digest setter or the field's use in a verified
credential verifier establishes its role. The finding cites the field path in the body
along with the entry's access evidence ([CWE-201](https://cwe.mitre.org/data/definitions/201.html)).
Its result is a Confirmed data exposure.

| ORM | Relationship forms | Field controls |
| --- | --- | --- |
| Sequelize v6 | Declared association, model or object-form `include`, literal aliases and up to two nested levels | Literal `attributes` allow-list and exclusion, related `defaultScope`, explicit `.unscoped()`, literal-object `toJSON` |
| Prisma | Model accessor linked to a nearby `prisma/schema.prisma`, literal `include` and nested `select` | Related `select` and explicit response projection |
| Mongoose | Literal query `populate` on a schema `ref` | Literal string field selection, schema `select: false`, schema `toJSON.transform` returning a literal object of same-named fields |

Response projections can remove related rows or choose individual fields. Dynamic projections
or unsupported serializers on a verified credential-bearing path stay in Review. Raw joins,
GraphQL, and unverified model or response bindings fall outside this coverage. To fix a
disclosure, allow-list the response fields and verify callers receive only the data they need.
