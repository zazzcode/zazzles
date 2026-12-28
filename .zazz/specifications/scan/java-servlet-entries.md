# Java: servlets as entries, and reads from the request object

## Outcome

A class that `@WebServlet` maps to a path is an HTTP entry for each of its methods `doGet` and `doPost`. The
handler's request parameter is its one input, a request object. A call on that object that returns text of
the sender is where a request value starts, and the [value walk](java-value-walk.md) follows it to SQL text.
BenchmarkJava, with an expected result for each of its 2,740 servlets, then gives the first Java score that
covers missed weaknesses and false alarms.

This is the servlet part of step 4 of the [Java MVP order](../../project/scan-language-foundation.md#java-mvp-order-and-finish-line).

## Why

Offline scans of the three samples, built from `342bd12ef`:

| Sample | Java HTTP entries | Inputs | Java SQL records |
|---|---:|---:|---:|
| BenchmarkJava-test `86d670ff5` | 3 | 0 | 0 |
| WebGoat-test `06a8609b3` | 259 | 191 | 20 |
| VulnerableApp-test `694994d26` | 10 | 3 | 0 |

All 2,740 test classes of BenchmarkJava carry `@WebServlet(value = "/…")` and declare `doGet` and `doPost`. In
2,524 of them `doGet` only calls `doPost`. The other two samples have no servlet. Of the 2,740 test cases, 504 are of the
category `sqli`: 272 weak and 232 safe.

A throwaway prototype of this contract, built with Go's `-overlay` so that no source file changed, recorded SQL
in 196 of the 272 weak cases and in 97 of the 232 safe ones. With only `getParameter` and `getHeader` it was 49
and 25. The numbers are evidence for the decisions, and the implementation reports its own.

## Required reading

[Design principles](../../standards/design-principles.md), [one rule for every language](../../standards/scan-design.md#one-rule-for-every-language),
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[handlers in their ordinary forms](java-handler-forms.md), [the value walk](java-value-walk.md),
[what the readers check](../../architecture/saved-results.md#what-the-readers-check) and
[tried and dropped](../../learnings/tried-and-dropped.md#saved-reports).

## The five questions

1. **Pattern.** A declaration on a class registers the class for a path, and the name of a method says which HTTP
   verb it serves. The method gets the request as an object and reads values from it.
2. **Rule.** The mapping gives the path, the method the verb, and the type of the parameter says that it is the request
   object. Three cases: the `javax` API, the `jakarta` API, and an invented package with the same three types.
3. **Languages.** The same model as JavaScript: the request parameter is an input of role `http.request`, and the
   expression that reads from it is the source of the value. Python and PHP also record the read as the source. Java
   needs its own reader for the annotation and the method names, because no shared code reads them.
4. **Simplest version.** One input per handler, one table of reads, one new dispatch mechanism in the shared reader check.
   Lost: servlets that are mapped elsewhere or to several paths, and reads made in another class.
5. **How it fails.** The request interface is fixed, and a table says what each of its methods returns. A call on the object is a source,
   a number or truth value, or code that is not read; the last leaves a gap. A method that is wrongly called no read loses the source
   and still leaves the gap, so no judgment about a method makes a used result silent. What stays silent is in the stated limits: above all
   the object given to a call whose result is dropped.
   A mapping that is not read leaves a gap on the class.

## Decisions

1. **Servlet class.** A top-level class is a servlet when an annotation named `WebServlet` resolves, by explicit
   import or full name, to a package `P.annotation`. `P` is not listed: the types of Decision 2 must be of the same `P`.
   A superclass is not required, because the annotation is the registration. A class that also has a controller
   mark stays what it is today. The path is one plain literal: the unnamed argument, or the pair `value` or `urlPatterns`.
   Other pairs are ignored.
   - An array, two paths, a constant, a wildcard such as `/a/*`, the path `/` alone, which is the default servlet and serves
     every path without another match, or an annotation that does not resolve gives no
     entry and one gap `java_servlet_unread` at the annotation.
   - *Gives up:* one entry per path of an array. No sample has one; it is the first form to add.
2. **Handler method.** `doGet` serves GET and `doPost` serves POST when the method is concrete, not private and not static, and
   its two parameters are `P.http.HttpServletRequest` and `P.http.HttpServletResponse`. `protected` counts: it is how the
   servlet API declares them. A method of one of these two names with other parameters is no handler. A servlet
   class in which no handler is found, for example because a superclass has it, gets the gap of Decision 1.
   - **Each method is its own entry**, also when `doGet` only calls `doPost`. The two verbs are two
     ways in, as two routes with one helper are today. The walk enters `doPost` from `doGet`, so one statement gives two
     records, one per entry. *Gives up:* a small number of records; a score counts files, not records.
   - `service`, `doPut`, `doDelete`, `doPatch`, `doHead` and `doOptions` are no handlers and leave no gap: both readers accept only GET
     and POST.
   - Servlets that only `web.xml` or `addServlet` maps have no entry and no gap. That is a stated limit.
3. **Input.** The handler has one input: the request parameter, role `http.request`, no projection, evidence
   `input_source` at the parameter. The response is no input and is not reported as unread.
   - **A read is a source, not an input.** When a value of the record comes from `request.getHeader("x")`, the
     dependency's source is that call, with the kind `input_source`. The decision model gets its text as the
     request value. The entry's list of inputs does not grow with the body.
   - *Why not one input per read:* an input binds a handler parameter. As inputs, reads would need the walk to run before the
     entry is saved, a rule for the same header read twice, the limit of 16 inputs, and a reader rule for a place in
     another method. *Why not reads as steps from the parameter:* the model would get `HttpServletRequest request`
     as the value and not which field it is.
   - *Gives up:* which part of the request a value comes from is visible in the source text only, not as a
     field. JavaScript, Python and PHP save it in `input_facts`, which the scanner refuses for Java today
     (`scan/internal/analysispacks/select.go`). SQL does not use it. The redirect and outbound analyzers do, so it comes
     when they move to the new walk.
4. **Reads.** A call on a request object gives request text when the table of the interface calls its method a read. The table is
   `requestMethods` (`scan/internal/langjava/servlet.go`): every method of `ServletRequest` and `HttpServletRequest`, in `javax` and `jakarta`
   through Servlet 6, with what it returns (an object, a primitive or nothing) and whether it is a read. A method is a
   read when its result holds text that the sender wrote, also inside an object that the caller then reads. In doubt it
   is a read: a missed read loses the source, and an extra one gives the model a record to judge. The table gives the reason for each
   doubtful one. The argument does not have to be a literal. These are the reads. The third column is the name that the other languages use for the part; it is not saved.

   | Method | What it gives | Part | Files in BenchmarkJava |
   |---|---|---|---:|
   | `getParameter` | text | `http.query_or_form` | 281 |
   | `getParameterValues`, `getParameterMap`, `getParameterNames` | array, map, names | `http.query_or_form` | 510, 265, 256 |
   | `getHeader` | text | `http.headers` | 257 |
   | `getHeaders`, `getHeaderNames` | enumerations | `http.headers` | 400, 138 |
   | `getCookies` | array of cookies | `http.cookies` | 664 |
   | `getQueryString` | text | `http.query` | 295 |
   | `getRequestURI`, `getRequestURL`, `getPathInfo`, `getPathTranslated` | text | `http.url_path` | 724 with one of the first two |
   | `getInputStream`, `getReader` | stream | `http.body` | 6, 0 |
   | `getPart`, `getParts` | uploads | `http.upload` | 0 |
   | `getServerName`, `getContentType`, `getRequestedSessionId` | text of a header or cookie | `http.headers` | 0 |
   | `getCharacterEncoding`, `getLocale`, `getLocales`, `getTrailerFields`, `newPushBuilder` | text or an object made from headers | `http.headers` | 0 |
   | `getServletPath`, `getContextPath`, `getHttpServletMapping`, `getRealPath` | a part of the URL; `getRealPath` holds its argument | `http.url_path` | 0 |
   | `getMethod`, `getProtocol`, `getScheme` | words of the request line, or of a proxy header | none | 0 |
   | `getRemoteUser`, `getUserPrincipal`, `getAuthType`, `getRemoteAddr`, `getRemoteHost` | who sent it | none | 0 |

   - **The collection forms are in this step.** They cost nothing: the value of the call holds the input, and what the
     code does next (`values[0]`, `map.get(k)`, `headers.nextElement()`, `cookie.getValue()`) is an unread call or
     expression that already keeps its inputs, with a gap `java_call_unread`. Leaving them out would lose 147 of
     the 196 weak cases. *Gives up:* the walk does not know which element is taken, so names and values of one map are not told apart.
   - **The outcome follows from the declaration.**

     | Call on the request object | Outcome |
     |---|---|
     | A read | A source |
     | Returns a primitive or nothing: `getIntHeader`, `isSecure`, `setAttribute` | No input and no gap: it cannot hold the request. In the statement text it counts as text that was not read (`java_sql_text_unread`), because the sender chooses it and a cast makes a number a character |
     | Any other method of the interface: `getSession`, `getAttribute`, `startAsync`, `getServletContext` | Code that is not read and that got the request object (Decision 5): no input, and the gap `java_call_unread` when the result is used |
     | A name that the interface does not have | The same |

     Two earlier versions listed methods as harmless, and a wrong entry was silent: `request.startAsync().getRequest()` is the request again.
     Now only the return type, a fact of the interface, can make a call silent.
   - Values stored in the session or in request attributes are not followed. The gap stands where they are read.
   - A cast or a type pattern keeps the mark, so the receiver can be a wider type, as in `((MultipartHttpServletRequest) request).getFile("f")`.
     `toString`, `hashCode`, `equals` and `getClass` are not in the interface and have no exception: the string of a request can hold its URL.
     The table goes by name, so an overload that a wider type adds to a method with a primitive result is taken for that method.
   - The table holds method names of an interface and no provider. A name counts only on a value that is known to be the request object.
5. **The request object in the walk.** It is a mark on the value, without an input of its own. A declaration, an assignment, a
   cast, a parenthesis and an argument of an entered same-class method keep the mark. A join keeps it when
   the other values hold no input and no text, such as `null`; any other mixed join drops it. A read makes
   a value with a new source; the same call read twice by the walk has one source.
   - **One rule for the rest.** Wherever the request object goes into an expression or a join that does not keep the mark, the result
     carries one gap `java_call_unread`: something of the request can be in it. That holds for an array, a `+`, a record pattern
     and a call alike, also a call on the object itself that is no read and returns an object. The gap stands at the place where the object is lost,
     also when a later step drops the result, as in `request.getSession().setAttribute("q", x)`. A test such as `request == null` gives a truth value and no gap. A read from an object that carries gaps keeps them.
     An object stored in a field, or put into an existing array by an assignment, is not followed, like every other value.
   - Handing the object to code that is not entered (`new Helper(request)`, `util.find(request)`) gives no input, and one gap
     `java_call_unread` when the result is used. *Why no input:* nothing of the request was read there. Measured, an input
     would add 16 weak and 44 safe cases. Entering methods of other classes answers it properly. In
     JavaScript the result of an unknown `helper(req)` holds no request value either.
   - Calls on `this` in a servlet get no `java_method_overridable`: the mapping names the class that runs. Handlers
     of a controller keep the gap.
6. **Only the new walk.** A servlet handler does not go through the straight-line walk. Nothing in that walk changes.
   *Gives up:* the analyzers that still depend on it (redirect, outbound, command, path, logging, script,
   template, deserialization) record nothing in a servlet, and leave no gap that says so. The user documentation says it.
7. **Saved form.** The entry keeps the evidence kind `java_http_mapping` and the framework `java-annotation`; both entries of a
   class cite the same annotation. The dispatch has a new mechanism, `java_class_handler`.
8. **Both saved readers.** The only change is in `internal/scanreceipt/java_http.go`, which both use:
   - *Dispatch.* `java_http_handler`: the method contains the mapping, as today. `java_class_handler`: the mapping is in the
     same file and digest and ends before the method starts. The two exclude each other, so a wrong mechanism is
     rejected.
   - *Input.* Role `http.query` or `http.header` with one non-empty projection, as today, or `http.request`
     with none. Everything else stays: external origin, kind `input_source`, inside the method of the entry,
     unique name, source order.
   - A read in `doPost` below the entry `doGet` needs no rule, because it is no input. Path and source of a record are checked as
     for every Java SQL record today.
   - *No longer caught:* a class-mapped dispatch that points to a later method of the same file, also one of another class. The
     report has no range of the class, and [a reader does not prove that a report is true](../../architecture/saved-results.md#what-the-readers-check).
   - The version marks do not change. An installed Agent refuses a report with a servlet entry with `invalid_reference: invalid Java
     HTTP provenance`. It does not ask for a rescan: that message is for the version marks only, and raising one would refuse
     every saved report of every language.

## Java-specific branches in shared code

`internal/scanreceipt/java_http.go` is shared by both saved readers and holds only checks for Java entries. This
change touches three conditions there. The rule that needs the justification is
[design principle 2](../../standards/design-principles.md#2-one-rule-for-every-programming-language).

| Branch | Language difference | Why shared code chooses | What stays the same |
|---|---|---|---|
| `reaches`: mechanism `java_class_handler` beside `java_http_handler` | A Java annotation is source text with a place. On a method it lies inside the handler; on a class it lies before it. The other languages register a route by a call, which the readers check as a call. | Both readers must apply the same structural check, and the Agent cannot import the scanner's Java package. The mechanism is a saved fact, so the reader selects the check by that fact and not by reading source. | File, digest, range and order are checked for every entry. An entry of another language never takes this branch: `JavaCatalog` holds only entries whose mapping is a Java file. |
| `javaInput`: role `http.request` without a projection, beside `http.query` and `http.header` with one | Java names a query or header field on the parameter, so those inputs carry the field. A request object carries none, as in JavaScript. | The Java check alone restricts roles and projections, because it joins the input to the method's range. Without the branch it would refuse the role that the other languages already save. | The role names and their meaning are those of every language. Origin, evidence kind, order and uniqueness are unchanged. |
| `Dispatch` for an entry that is not Java: refuses `java_class_handler` as well as `java_http_handler` | Both mechanisms say how a Java annotation reaches its method. No other language saves either. | The check needs the entry and its dispatch together, and only the shared catalog sees both. Without it an entry of another language could claim a Java check that never ran for it. | Every other mechanism of the other languages is accepted as before. |

No other condition on Java in shared code changes in this layer.

No status, confidence, limit, reason, order or recommendation depends on these branches: they decide only whether a saved
report is accepted.

## Scope and files

One pull request on `scan-java-servlet-entries` against `stage`, on top of the value walk of [#760](https://github.com/zazzcode/zazzles/pull/760), which is merged. 21 files.

| Action | Files | What |
|---|---|---|
| Add | `scan/internal/langjava/servlet.go`, `servlet_test.go` | Decisions 1 to 4 |
| Edit | `scan/internal/langjava/http.go`, `source.go`, `registrations.go` | A second name for the path pair; servlet classes in `discover`; the class mark |
| Edit | `scan/internal/langjava/values.go`, `flow.go`, `flow_calls.go`, `flow_expressions.go` | Decision 5 |
| Edit | `internal/scanreceipt/java_http.go` and the tests of both readers | Decision 8 |
| Edit | `docs/scan/findings-schema.md`, `docs/scan/running-scans.md`, `docs/scan/detection-capabilities/sql-injection.md`, `docs/scan/detection-capabilities/sensitive-data-logging.md` | The new mechanism and role; which servlets and reads are read; which analyzers do not see them |
| Edit | `.zazz/specifications/spec-index.md`, `.zazz/project/scan-language-foundation.md` | This row; the score |

Out of scope: a request object in a controller method (32 parameters in WebGoat-test and VulnerableApp-test, no new SQL record in the prototype; the
reader rule already allows it); several paths; `web.xml`; other verbs; `input_facts` for Java; other analyzers; methods of
other classes; values put into an object by a call; the shared SQL recognizer; the questions to the decision model.

## Acceptance

1. **Entries.** `TestJavaServletEntries`, table-driven, with the expected entries, inputs and gaps:
   - `javax`, `jakarta` and an invented package; the types imported and written in full;
   - the path unnamed, as `value` and as `urlPatterns`, with other pairs beside it: the same path;
   - `doGet` and `doPost`: two entries with two IDs and one mapping; only one of them: one entry;
   - `public` and `protected`: entries; `private`, `static`, and another parameter list: none;
   - an annotation of one `P` with a request type of another: no entry, one `java_servlet_unread`;
   - an array, two paths, a constant, a wildcard, `/` alone, an unresolved annotation, a class without a handler: no entry, one gap;
   - `HttpServlet` without the annotation, and `service` or `doPut` beside `doGet`: nothing for them, and the scan goes on;
   - `--routes` and the analysis list the same entries.
2. **Reads.** `TestJavaRequestReads` asserts source, steps and gaps of a marked call:
   - `TestJavaRequestReadTable`: its own list of the interface by return type, and for each method the outcome from a scan: a read is a
     source, a primitive or nothing gives nothing, any other object gives the gap; a name outside the interface, also `toString`,
     `hashCode`, `equals` and `getClass`: the gap. It fails for a method of the table that the list lacks, and the reverse;
   - a number, a truth value, a number through a local, a number cast to `char` and a number added to a `char` in the statement,
     beside a read: the record has the limit `java_sql_text_unread`;
   - the request again through `startAsync` and `getAsyncContext`, also in a lambda; a session or request attribute in the statement: the gap;
   - a method of a wider type after a cast and after a type pattern, `getRequest` of a wrapper: the gap; beside a read in one
     statement: the record has the gap;
   - a read inside a `+`: the saved `sql_argument` is the call, not the whole expression;
   - a name that is no literal;
   - a method named `getHeader` on an object that is no request: no source;
   - the read in `doPost` below the entry `doGet`; in a same-class helper that gets the request under another name; through a local alias;
   - the same header read twice in the body: two sources; one read walked twice by a loop or a `finally`: one source;
   - `values[0]`, `map.get`, `nextElement`, and `getValue` in a loop over cookies: the input, and `java_call_unread`;
   - the request in an array creation, an array initializer, a `+` and a record pattern: the gap; set in one branch or in a `try` after
     `null`: the read; joined with a text, an input or a wrapper of it: the gap;
   - the request handed to a constructor or another class: no input; the gap when the result is used, none when it is dropped;
   - a value set to a literal after a read: no input;
   - no `java_method_overridable` in a servlet; still there in a controller.
3. **Readers.** One test table for both readers. The unchanged report is accepted. Each of these single-field changes is
   rejected: the mechanism of a servlet dispatch set to `java_http_handler`, and the reverse on an annotated method; the range of the
   entry or of the registration; the range of the method, set to start before the end of the mapping; file or digest of the mapping or of the method; the resolution; the kind of the method; the role
   of the input set to `http.query`, `http.header` or an unknown role; a projection added to `http.request`; the projection
   removed from `http.query`; the input outside the method; its origin kind; its evidence kind; the verb set to PUT.
4. **Nothing lost.** Every existing test passes unchanged, also `TestJavaValueWalkGenerated` with its fixed seeds. The reports of
   WebGoat-test and VulnerableApp-test are byte-identical to the base (they were in the prototype). In BenchmarkJava-test every base record and gap is
   still there.
5. **Samples.** Offline, base and head: entries, inputs by role, Java records and gaps by kind, time of two runs, size of
   `findings.json`. BenchmarkJava-test has 5,483 Java HTTP entries, 5,480 of them from its 2,740 servlets. Its scan takes at most twice the
   time of the base (prototype: 3.0 s and 3.2 s). Its report grows from 6 MB to about 61 MB; both limits are 512 MB.
6. **Score.** For the category `sqli` of `expectedresults-1.2.csv`, count each test case once: a case has a record when its
   file has at least one `sql_query_candidate`.

   | Prototype | Record | No record |
   |---|---:|---:|
   | Weak (272) | 196 | 76 |
   | Safe (232) | 97 | 135 |

   At least 196 weak cases have a record, or the pull request says for each lost one why. Report the safe cases without a goal. Count
   the cases without a record by the causes below. No case of another category has an SQL record.
7. **Readers on samples.** For each sample a saved run passes `--validate-run` and the Agent's `remediate scan-inspect`.
8. **Requests.** Build the offline preview for one record of `BenchmarkTest00018` and show that `request_values` holds the
   `getHeaders` call. No live call.
9. **Gates.** `gofmt -l agent scan internal` prints nothing; `go vet ./...`; `go test -count=1 ./...`; `go test ./tools/docguard`;
   `go run ./tools/prsize -base origin/stage`.

Stay offline. Write nothing into a sample application. Keep scan output under `.zazz/ephemeral/`.

## Stated limits

The 211 `sqli` cases without a record, by cause, from the prototype and a text search:

| Cause | Weak | Safe | What would change it |
|---|---:|---:|---|
| The request goes into another class (`SeparateClassRequest`) | 17 | 62 | Entering methods of other classes |
| The value is put into a list or map by a call and read back | 29 | 31 | A call that is not read also changes its receiver |
| The statement holds a fixed value; nothing of the request reaches it | 0 | 20 | Nothing: this is the right result |
| The statement is `{call …}`, which the shared recognizer does not take as SQL text | 30 | 22 | A small change of the recognizer, for every language |

So a safe case without a record is no proof of precision: only 20 of the 135 are right for the right reason. Of the 97 safe
cases with a record, about 47 are safe through a condition or a `switch` whose result is always the same. The walk does not
evaluate it and leaves it to the decision model. [Fixed values](java-fixed-values.md) is the step that evaluates it.

**What a judged check would add.** The table then has three columns for a record: confirmed, Review and not applicable or
protected. A confirmed safe case is a false alarm; a protected weak case is the worst error. The prototype gives 1,064
records, up to as many requests, because GET and POST each have their own and some calls only print the statement. The
check runs on the owner's word and is no part of this step.

**Lost without a gap.** The walk does not follow these for any value, so nothing says that a request value was there:

- the parameters of a lambda, as in `request.getParameterMap().forEach((k, v) -> run(v[0]))`;
- the body of an anonymous class, as in `new Runnable() { public void run() { … } }`;
- the request object given to a call whose result is not used, as in `dao.save(request)` or `helper.setRequest(request)` (Decision 5). What
  that code does with it, or keeps of it for later, is not seen;
- the request object stored in a field or in an element of an existing array. What is read from there later has no mark;
- the request object as the qualifier of a creation, as in `((MyRequest) request).new Inner()`: only the arguments are evaluated;
- a string template, as in `STR."…"`, a preview feature that Java removed;
- a value thrown inside an exception and read in the `catch`, as in `throw new IllegalStateException(q)` and `e.getMessage()`.

**Likely first extension.** `import javax.servlet.http.*;` gives no entry and the gap `java_servlet_unread`, because a wildcard import
does not say where a name comes from. It is common in servlets that are written by hand; BenchmarkJava has none.

## What must not be claimed

A record is no vulnerability, and the score without a model is no detection rate. It covers one category and one
generated application, whose names and shapes this step was measured on. Commands, paths, scripts and the other
categories of BenchmarkJava stay without a result.

## Review

[At most four passes](../../standards/pr-process.md#review-passes-run-in-series). A pass asks: is each entry really registered by its
annotation; does a source name the call that read the value; is every form that is not read left out or marked as this contract
says; do both readers accept what the scanner writes and reject each single change; are the other samples unchanged.

## Change log

2026-12-27. Initial contract. The owner approved the same day that both readers accept a Java entry whose mapping is on the
class, and values read from the request object in the body.

2026-12-27. Fix pass 1. The list of reads classifies the whole request interface (Decision 4). One rule leaves a gap wherever the
request object loses its mark, and a join with `null` keeps it (Decision 5). `/` alone is a wildcard (Decision 1).

2026-12-27. After the standards update on `stage`: the justification of the Java branches in the shared reader check, and the
pull request targets its parent `scan-java-value-walk`.

2026-12-27. Fix pass 2. A call on the request object with a name that the interface does not have is unread code and leaves the gap
(Decisions 4 and 5). The table with every method is in production code. The section on Java branches lists every condition.

2026-12-27. Fix pass 3. The approach to calls on the request object changed. Three passes each found the request lost without a gap,
because a person judged method by method which results are harmless and a wrong judgment was silent. Now only a primitive or no result is silent,
and every other call that is no read leaves the gap (Decisions 4 and 5). The input order in the shared reader check is as before this
contract: the added start changed no result. Forms that are lost without a gap are in the stated limits.

2026-12-27. Fix pass 4. A number or truth value of the request in the statement text no longer marks the text as unread (Decision 4).
The stated limits name every form that is lost without a gap, also a dropped call, a qualified creation and a string template.

2026-12-27. Fix pass 5. The code change of fix pass 4 is taken back, and Decision 4 is corrected instead: a number or truth value of
the request in the statement text counts as text that was not read. Pass 5 showed that a number cast to `char` is text the sender
chooses, and a rule for the cast would start a list. Such a record cannot be reported as protected. The stated limits name a value
thrown in an exception.

2026-12-27. #760 is merged. This pull request targets `stage`; `stage` is merged in.
