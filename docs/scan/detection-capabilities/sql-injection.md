# SQL injection coverage

[Detection capabilities](../detection-capabilities.md) · [Analysis rules](../analysis/database-injection.md#sql-rules) · [CWE-89](https://cwe.mitre.org/data/definitions/89.html)

The claim is whether an external value can change executable SQL at a verified database call. Construction practice and field validation have their own outcomes.
In a judged scan, select this family with `--only-family sql`.

Driver contracts cover Sequelize, Prisma raw queries, sql.js, better-sqlite3 and other documented JavaScript adapters, Python sqlite3, Psycopg, PyMySQL and MySQL Connector, and PHP mysqli, PDO and SQLite3. A call that no contract covers is still recorded in JavaScript, Python and PHP when one argument is SQL statement text and a request, stored or session value reaches it. The scanner names no driver for these records, and the decision model judges whether the call runs SQL and whether the request can change the statement. A new driver needs no scanner change. [How contract-free records are judged](../analysis/database-injection.md#sql-calls-with-no-driver-contract)

## Java handlers

For [supported Java HTTP handlers](sensitive-data-logging.md#java-handlers), the reader follows a query or
header string through the body of the handler: local variables, assignments, `+`, branches, `try` blocks,
loops and methods of the same class, to a depth of three. Exactly one argument of the call must contain
recognizable SQL text.

Code that is not read does not end this for a request value. A call on the value that the reader does not
know, such as `value.trim()` or a method of another class, keeps the value and leaves a gap
`java_call_unread`; a method that a subclass could replace leaves `java_method_overridable`; a call in or
after a loop that changes a value which the call uses leaves `java_loop_unresolved`. The record lists these under its
coverage, so it cannot be reported as protected. The statement text itself is different: after an unread
call on it, such as `query.trim()` or `String.format(…)`, the text is not known any more, and the call
that takes the result has no record, only the gap.

A test can have an answer that the source fixes. When every value in the test of an `if`, `?:` or
`switch` is a `boolean`, a whole number or a `String` that comes from literals, the reader works the test out with
the rules of the Java language. It does not follow the branch that cannot run. A request value that only that branch
would pass on gets no record. The report has a gap `java_branch_not_walked` at each such test, so a reader sees where
code was skipped.

A local variable counts only when its declaration gives it such a value and nothing in the method assigns it again,
not even the same value. The name counts, so a second declaration or a field of the same name can keep the test open. Method parameters, fields, results of calls such as `"ABC".charAt(1)`, `null`, floating
point and `var` are not worked out. Nothing is worked out in a file with a Unicode escape, or in one whose comments and
strings the reader does not find at the same places as Java does. In all these cases both branches are followed.
The test of a loop is never worked out: the body of `while (false)` is followed, and so is the code behind `while (true)`.
A string longer than 4,000 bytes is not worked out either.

A record can go together with a branch that cannot run, although the value reaches the call: when it arrives only by a
way that the reader does not follow. Examples are a later round of a loop, a field, a collection, `StringBuilder.append`
or the message of a caught exception; there are more.
The gap `java_branch_not_walked` marks the test, so check the code around it.

A value that leaves the method through another class, a superclass,
a field or a collection is not followed, and neither is `StringBuilder.append`. For example, in `records.show("SELECT name FROM items WHERE id = ?", id)`,
the reader records `id` separately. In a statement built with `+`, the value is part of the text.
The same value can occupy both positions.

The reader establishes neither JDBC use nor execution. A call that prints a statement can also produce
a record. The reader can also follow a value to a call that it does not reach when the program runs, for
example after a check that it does not understand. Check the [statement analysis limits](../analysis/database-injection.md#sql-calls-with-no-driver-contract)
before interpreting a missing record.

### Java servlets

A top-level class with `@WebServlet` and one literal path is an HTTP entry for each of its methods `doGet` (GET) and
`doPost` (POST). The annotation and the types `HttpServletRequest` and `HttpServletResponse` must be imported by name or
written in full and come from the same API package, such as `javax.servlet` or `jakarta.servlet`. When `doGet` calls `doPost`,
a statement in `doPost` gives one record for each of the two entries.

A request value starts at a call on the request object whose result holds text that the sender wrote, such as
parameters, headers, cookies, the URL and its parts, the body, uploads, the locale and the name of the user. The table
`requestMethods` in `scan/internal/langjava/servlet.go` lists every method of the request interface and says which ones
are read. An element taken from an array, a map or an enumeration, as in `request.getParameterValues("x")[0]`, keeps
the value and leaves the gap `java_call_unread`. The reader does not know which element is taken.

These are not read:

| Form | In the report |
| --- | --- |
| Several paths, an array, a constant, a wildcard, the path `/` alone, or an annotation that does not resolve | Gap `java_servlet_unread` at the annotation |
| No `doGet` or `doPost` with the two parameters in the class itself, for example because a superclass has it | Gap `java_servlet_unread` at the annotation |
| A class with `@WebServlet` inside another class | Nothing |
| The request object given to another class, as in `new Helper(request)`, or put into an array | Gap `java_call_unread` when the result is used. No request value starts there |
| Any other call on the request object that returns an object, such as `getSession`, `getAttribute`, `startAsync`, `toString`, or `getFile` after a cast to a wider type | Gap `java_call_unread` when the result is used. No request value starts there |
| A call on the request object that returns a number, a truth value or nothing, such as `getIntHeader` | No request value and no gap. Inside statement text it counts as text that was not read, so such a record is not reported as protected |
| A servlet that only `web.xml` or `addServlet` maps | Nothing |
| `service`, `doPut`, `doDelete` and the other methods, beside `doGet` or `doPost` | Nothing |
| Values stored in the session or in request attributes | Gap `java_call_unread` where they are read. No request value starts there |
| The parameters of a lambda, as in `request.getParameterMap().forEach((k, v) -> …)`, and the body of an anonymous class | Nothing |
| The request object stored in a field, in an element of an existing array, or in another object by a call such as `helper.setRequest(request)` | Nothing |

## Recorded and decidable

| Form | Example | What the scanner can establish |
| --- | --- | --- |
| Interpolated SQL text | An application builds a `SELECT` string with a request field and passes it to a verified query API | Supported raw paths can be a Confirmed vulnerability. Executable-string construction can also produce a practice finding |
| Bound values | A literal statement with placeholders and a separate parameter argument | May be Protected for the bound values. Any interpolated identifier or raw clause is assessed separately |
| Structured Sequelize finders | A verified model finder with values in `where` | Ordinary finder values are bound. Raw SQL literal escapes are evaluated separately |
| Provider-specific literal escaping | Prisma raw SQL with quote doubling inside a single-quoted value | Recognized per operand for SQLite, PostgreSQL and CockroachDB |
| PHP operands escaped inside single quotes, a hash, an integer conversion or a digit-checked value | `mysqli_real_escape_string` on the query's own connection, then `mysqli_query` in the same run of plain assignments | Stated as facts when every operand fits the pattern. The judge decides, and construction practice stays separate |
| SQL text passed to a driver with no contract | `conn.execute("SELECT … WHERE id = " + req.query.id)` on any driver, or a JavaScript tagged template whose tag is in the scanned source | Recorded as `sql-text-v1`. The judge decides whether the call runs SQL and whether the request changes the statement. Protected needs a separately bound value and no scanner reading limit |
| PHP query part known by its name | `whereRaw('a = ' . $x)`, `DB::raw("count($x)")`, `where("a = '$x'")` of any query builder | Recorded as `sql-text-v1` with the gap `operation_from_name` when the name has `raw`, or is a clause word and the text compares. A value in another argument is bound. Never Protected |
| Doctrine DBAL and ORM | A prepared DBAL statement, ORM query, or QueryBuilder chain from a repository or the entity manager executes source-backed query text | Bound data and executable fragments carry separate evidence. Pagination and cache setters keep the chain's text. [Symfony coverage](symfony.md#operations) |

## Recorded in Review

Review is not "probably safe": the scan could not settle the record.
[How Code Scan decides a result](../interpreting-results.md#how-a-result-is-decided) explains the
answers for a call with no driver contract and the probability Protected needs.

| ID | Form | Example | Why it is in Review | Evidence needed |
| --- | --- | --- | --- | --- |
| `SQL-R01` | Unresolved query transformation | A custom helper transforms SQL text before execution | Review when the helper’s effect or a route guard is unresolved | Establish the effective SQL text and its source path |
| `SQL-R02` | Unknown external origin | Executed SQL is assembled from a value whose origin is unresolved | Review with `external_origin_not_established` for the construction claim | Link the value to its source |
| `SQL-R03` | Unresolved Doctrine query target | An unknown receiver has a query-shaped method | Dispatch or receiver identity stays unresolved | Trace the receiver to its declared Doctrine type |
| `SQL-R04` | Contract-free record with only bound or stored values | Request values reach only the parameter argument, or only stored values reach the call | A finding answer is Review (`bound_parameters_only`, or stored values only) | Show a request value in the statement text |
| `SQL-R05` | Tagged template with an unresolved tag | A SQL tagged template whose tag function is not in the scanned source | Review (`template_tag_unresolved`) | Scan the source that defines the tag |

## Not recorded

| ID | Form | Example | Boundary or evidence needed |
| --- | --- | --- | --- |
| `SQL-N01` | SQL text the contract-free recorder cannot read | Text built through a helper called by a helper, a comprehension, `map` or `filter`, a statement prepared and run in one chained expression, or a variable assigned in an included PHP file | Resolve the text so it reaches the call as SQL statement text |
| `SQL-N02` | SQL text with no request, stored or session value | A literal statement with no external value | Nothing for the claim to assess |

## Outside this claim

SQL text that is only constructed or logged has no database operation to assess.
