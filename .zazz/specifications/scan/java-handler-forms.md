# Java HTTP handlers in their ordinary forms

## Outcome

A Java method with an HTTP mapping annotation in a controller class is an HTTP entry, also when the class, the
method or a parameter carries something that the reader does not know. What the reader cannot read becomes a
located gap on that entry. It no longer removes the entry, or every entry of the class.

This is step 2 of the [Java MVP order](../../project/scan-language-foundation.md#java-mvp-order-and-finish-line).
It changes [Java HTTP entries](java-http-context.md), acceptance step 1. Servlets, path variables and request
bodies are out and get their own specifications.

## Why

An offline scan of three sample applications found 4 Java HTTP entries in WebGoat-test, where the source has
about 350 Spring mappings, and none in the other two. No Java analyzer recorded anything. Counting each early
return of `scan/internal/langjava/http.go` on WebGoat-test gave:

| Reason for dropping | Count |
|---|---:|
| The class has an annotation other than the controller mark or its prefix | 165 classes |
| A class annotation is of another package than the controller mark | 161 classes |
| The method has an annotation that is no GET or POST mapping | 32 methods |
| A parameter is not a `String` with one named annotation | 43 methods |
| The mapping path is not one plain literal | 18 methods |

A dropped class hides the reasons of its methods, so the method counts are lower bounds.

## Required reading

[Design principles](../../standards/design-principles.md), [the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[Java HTTP entries](java-http-context.md), [the entry model](../../architecture/common-entry-dispatch.md),
[what the readers check](../../architecture/saved-results.md#what-the-readers-check) and
[the Java MVP order](../../project/scan-language-foundation.md#java-mvp-order-and-finish-line).

## The five questions

1. **Pattern.** An annotation registers a method for an HTTP verb and path. Other annotations beside it, and
   parameters that are no request text, do not undo the registration.
2. **Rule.** What the reader knows decides; what it does not know is ignored when it cannot change the answer and
   is a gap when it can. Three cases: a class with a logging annotation of another package; a method with a
   response annotation beside its mapping; a handler with one named `String` and one parameter of another type.
3. **Languages.** The rule is the one that the JavaScript, Python and PHP readers already follow: an entry is kept
   and an unread value is a gap. Only Java dropped the entry. No new adapter.
4. **Simplest version.** Ignore unknown annotations and keep the entry with a gap per unread parameter. Lost: nothing
   that is recorded today. Not gained yet: path variables, request bodies, servlets.
5. **How it fails.** An annotation that is ignored could change the path or the verb in a way that the reader does
   not see. The decisions below name the annotations that count, and the sample counts show the result.
   One known case: an annotation of the project that itself carries a prefix mapping, beside the controller
   mark, gives a path without that prefix. No entry of the samples has it. A second: an annotation of the
   project that is named `Controller` marks a class as one; its methods are entries only with a verb mapping
   that resolves, so the path and the verb are still read from a real mapping.

## Decisions

1. **Class.** A class is a controller when exactly one annotation resolves, by explicit import or full name, to
   the role `Controller` or `RestController`, of any package. Spring's `Controller` is in another package than
   its mappings, so the package of the mark decides nothing. A `RequestMapping` on the class gives the prefix,
   as today. A `Controller` with an argument gives the prefix when the mark is of the package of the method's
   mapping, as in Micronaut; otherwise the argument is a name and is ignored, as is the argument of a
   `RestController`. A class annotation whose simple name is none of these three is ignored, whatever its
   package and whether it resolves or not. Two controller marks or two prefixes still give no controller.
2. **Method.** A method is a handler when exactly one of its annotations resolves, by explicit import or full
   name, to a verb mapping. The package of that mapping is the package that the prefix of the class and the
   request-field annotations of the parameters must have. A prefix of another package gives no handler. A method annotation whose simple name is no mapping name is ignored. Two verb
   mappings, also when one is of another package, still give no handler, and so does a method that carries
   `PutMapping`/`Put`, `DeleteMapping`/`Delete`, `PatchMapping`/`Patch` or `RequestMapping`, alone or beside
   a GET or POST mapping. The verbs stay `GetMapping`/`Get`
   and `PostMapping`/`Post`: both saved readers accept only GET and POST for a Java entry
   (`scan/internal/analysis/entry_validation.go`, `agent/internal/codescan/wire_evidence.go`), and a change of
   what a saved report may hold is a decision of its own. The samples have 6 handlers with another verb
   against 364 with these two. A `RequestMapping` on a method stays out: its verb is a second value to read.
3. **Mapping arguments.** The path is the single unnamed argument, or the one pair named `value` or `path`.
   Other named pairs, such as `consumes` and `produces`, are ignored. Both `value` and `path`, or an array,
   a constant or a concatenation as the path, give no handler, as today. The allowed characters of a path do
   not change in this specification.
4. **Parameters.** A `String` parameter with exactly one annotation of the mapping's package and role
   `RequestParam`/`QueryValue` or `RequestHeader`/`Header` is an input, as today. An annotation beside it whose
   simple name is none of these four is ignored. The key is the literal of the unnamed argument or of the pair
   `value` or `name`; other pairs are ignored. A query parameter without such an argument, with no arguments
   at all or only pairs such as `required`, takes the name of the parameter as its key. A header without a
   literal name is not read: the default name differs between frameworks. The servlet response is read as
   today. Every other parameter, also a `String` with array brackets after its name, gives one gap
   `java_http_parameter_unread` at the parameter, with its type in the detail, and no input. The handler stays.
   - **An unread parameter still hides a field.** Its name reaches the walk of the body as a hidden name, in a
     set of its own and not as an argument, so that a call on it is never taken as a call on a field of the
     same name.
   - **No gap is lost.** A handler with an unread parameter reports, once each, the unresolved operations
     that it reports today, when its signature is rejected, unless the walk has decided the call: recorded
     it, followed it into a helper, or found that it holds no request value.
   A parameter list that the reader cannot walk at all (a receiver parameter, a duplicate name, more than the
   argument limit) gives no handler, as today.
5. **Unchanged.** Top-level classes only, public concrete instance methods only, the limits on path length,
   helper expansion and work, the rule for an inherited class with a response parameter, entry and route
   IDs, and every record of a handler that is an entry today. One exception: handlers share the work limit
   of their file. A handler that is newly an entry and has no unread parameter is walked in source order and
   can use work that a later handler had before; a handler with an unread parameter is walked after the
   others. No file of the samples reaches the limit.
6. **Saved readers.** No new record shape. The entry, registration, dispatch, invocation and input records keep
   their kinds, so `internal/scanreceipt/java_http.go` and both readers need no change. If a reader refuses a
   report of one of the samples, that is a defect of this change: find the rule that the report breaks and bring
   the question to the lead before changing a reader.

## Scope and files

One pull request against `stage`, on `scan-java-handler-forms`, stacked on
[#722](https://github.com/zazzcode/zazzles/pull/722) until that merges. Estimated 8–12 files.

| Action | Files | What |
|---|---|---|
| Edit | `scan/internal/langjava/http.go`, `scan/internal/langjava/source.go`, `scan/internal/langjava/invocation.go`, `scan/internal/langjava/fields.go`, `scan/internal/langjava/helper.go` | Decisions 1 to 4; hidden names and kept gaps |
| Add | `scan/internal/langjava/http_forms_test.go` | The cases of acceptance step 1 |
| Edit | `scan/internal/langjava/*_test.go`, `agent/cli/*_test.go` where a test expects a dropped handler | Expect the entry and the gap instead; say in the pull request which tests changed and why |
| Edit | `docs/scan/detection-capabilities/sensitive-data-logging.md` | Which Java handlers are read |
| Edit | `.zazz/specifications/scan/java-http-context.md`, `.zazz/specifications/spec-index.md`, `.zazz/project/scan-language-foundation.md`, `.zazz/learnings/scan-adding-new-language/README.md` | Point to this specification; the sample counts after the change; the lesson |

Out of scope: a class or mapping that cannot be read gives no entry and no gap, as today; PUT, DELETE and PATCH, servlets (`@WebServlet`, `doGet`, `doPost`), `{name}` in a path and `@PathVariable`, `@RequestBody`,
`RequestMapping` on a method, a path in a constant, non-public handlers, nested classes, the application's own
mapping annotation in VulnerableApp-test, and any change to how a handler body is walked.

## Acceptance

1. **Forms.** `TestJavaHandlerForms` in `scan/internal/langjava`, table-driven, each case with the expected
   entries, inputs and gaps:
   - a class with a second annotation of another package, one that does not resolve, and one with arguments:
     the handlers of the class are entries;
   - the real types of Spring: `org.springframework.stereotype.Controller` with mappings of
     `org.springframework.web.bind.annotation`, with and without a name argument, and a `RestController` with
     a name argument: entries, with the prefix of a class `RequestMapping` and no prefix from the name;
     a Micronaut `Controller("/p")`: the prefix `/p`;
   - a handler with an unread parameter and a redirect to a literal, a script call with a literal, and a call
     to a helper in which the walk records the operation: no unresolved-operation gap;
   - two handlers of which the first has an unread parameter: the second is walked first;
   - a method with a response annotation and a security annotation beside its mapping: one entry;
   - GET and POST, in the Spring and the Micronaut spelling, and in an invented package that is imported
     explicitly;
   - a mapping with `value`, with `path`, and with `consumes` and `produces` beside the path: the same path;
   - `@RequestParam String q` and `@RequestParam(required = false) String q`: key `q`;
     `@RequestParam(value = "x", required = false) String q`: key `x`; `@RequestHeader String h`: a gap;
   - a GET mapping beside a PUT mapping, and a PUT mapping alone: no entry, and the scan goes on;
   - a handler with an input and an unread parameter whose walk stops before an operation: the
     unresolved-operation gap of today, once;
   - a handler with a named `String`, an `int`, a model object and a request body: one entry, one input and
     three `java_http_parameter_unread` gaps at the three parameters;
   - a handler whose unread parameter has the name of a client field and calls a method on it: no record of
     a call on the field, and the gap that the call leaves today;
   - a handler with one unread parameter that it passes to an operation: the unresolved-operation gap of
     today (`TestJavaDeserializationUnresolved`, case "non-string input"), now beside one entry;
   - still no handler: two verb mappings, a verb mapping of another package beside one of the mark's package,
     two controller marks, a prefix of another package than the mapping,
     a locally declared annotation with a mapping name, a path in a constant, a static or private method.
2. **Nothing lost.** Every existing Java test passes. A test that asserted a dropped handler is changed to
   assert the entry and its gap, and is listed in the pull request.
3. **Samples.** Scan WebGoat-test `06a8609b3`, BenchmarkJava-test `86d670ff5` and VulnerableApp-test `694994d26`
   offline (`--analyze --json --output-dir ""`, no `--judge`) before and after. Report for each: Java HTTP
   entries, Java inputs, Java records by kind, Java gaps by kind, and the time. The entries of WebGoat-test rise
   from 4. Every record whose file is not a `.java` file is identical before and after. Also report the
   remaining reasons for dropping a handler, counted as in [Why](#why).
4. **Readers.** For each of the three samples, save a run with `--run-manifest` to a directory outside the
   sample and pass it through the scanner's own reader (`--validate-run`) and the Agent's intake. Both accept.
5. **Gates.** `gofmt -l agent scan internal` prints nothing; `go vet ./...`; `go test -count=1 ./...`;
   `go test ./tools/docguard`; `go run ./tools/prsize -base "$(git merge-base origin/stage HEAD)"`.

Stay offline. Write nothing into a sample application. Keep scan output under `.zazz/ephemeral/`.

## Review

[At most four passes](../../standards/pr-process.md#review-passes-run-in-series). A pass asks: is every method
that is taken as a handler really registered by its annotation; does a handler that was an entry before keep
its records; do both readers accept the reports of the samples.

## Change log

2026-12-26. Initial contract, after the first offline scan of the three Java samples.

2026-12-26, after review pass 1 of [#755](https://github.com/zazzcode/zazzles/pull/755): the controller mark may be of
another package than the mappings, as in Spring; a name argument of the mark is ignored; a call that the walk
decided gets no unresolved-operation gap; the shared work limit is named as an exception.
