# Adding a language to Code Scan

**Keep the current split. Improve the tests at the boundaries first.** The Java reader could reuse the inventory,
runner order, entry records, report assembly and logging policy. The hardest errors crossed those boundaries.
A runner could handle the right files under the wrong name. A report could lose a file and still pass validation.
Two routes could trade arguments while every count stayed the same.

| Decision | Why | Independent review |
|---|---|---|
| Keep one name per runner in the pipeline | Moving runner code to a new file left every edit site in place. | [2026-12-25 · #651](https://github.com/zazzcode/zazzles/pull/651#issuecomment-8070284613) |
| Verify the file listing in both readers | Checking only declared runners missed deleted evidence. | [2026-12-25 · #656](https://github.com/zazzcode/zazzles/pull/656#issuecomment-8072338991) |
| Keep a binding per invocation | A helper can receive different values at the same parameter. Repeated parameter scans also wasted work. | [2026-12-25 · #664](https://github.com/zazzcode/zazzles/pull/664#issuecomment-8074156659) |

The [delivery plan](../../project/scan-language-foundation.md) and
[analyzer checklist](../../standards/analyzers.md#bind-another-language) describe how to extend support.

## What Java taught us

### Compare the independent versions of a fact

A supplied SQL check and a Java declaration can have the same ID on the
same handler. In the first trial a validation use increased the SQL count
from zero to one. [Check matching](../../../scan/internal/analysis/selectors.go)
and [coverage](../../../scan/internal/analysis/coverage.go) must separate
the source requirement from the supplied check. Test the collision in
both directions. Reload a standalone report as well as a pair. A manifest
caught an incorrect count that one standalone reader accepted.

A second trial kept the [deployment gap](../../../scan/internal/judge/configuration.go)
on the Java cookie setting while the displayed finding lost its reason
for Review. Follow a blocker through source, policy and presentation.
Change each location independently. Refresh the pair digest every time.
When the contract requires an empty list, test omission and null separately.

Before Go, run the table generator on disposable copies of all its output
pages at each feature boundary. The generated family and class lists read
files directly, so a Go source overlay alone can compare new code with old
pages. Verify the rendered rows after the change. Keep the correction
with the feature that introduces each new language binding.

### Change one declaration at a time

A Java HTTP example lost its entire route when a role annotation was
added beside the mapping. Before Go, compare registration counts and
caller identity after adding a declaration that says nothing about the
transport. Verify its source separately. A declared rule still needs
evidence that it runs on this invocation.

In the unpublished account trials, an unjudged warning disappeared
from one displayed result while the saved assessment kept its blocker.
Check that path independently of judged outcomes. Reverse the order
of languages sharing a SARIF rule and filter one away. Earlier trials
used the first operation's repair advice for every result. Finally,
remove adapter metadata from the report in a presentation test. Keep
the explanation and repair tied to the recorded operation whenever
its evidence is already sufficient.

### Separate versioned answers from report extensions

The Java object trials exposed two different compatibility rules. A
new key in a report object can be harmless. A new question in a completed
assessment can change the meaning of the claim. The first paired readers
accepted an owner question on a write without an owner association, even
though they rejected the same claim in its evidence.

Before Go, add three independent controls. Omit a required answer, add
one from a sibling version and replace a valid choice with an invented
one. Refresh the pair digests. Then add an unfamiliar field outside the
closed contract. Require both readers to preserve the original status,
blockers and installed routing for that extension.

Test a route twice, with and without a controller prefix. A suffix match
admitted a different caller in the Java field trial. Compare the complete
path, the language of the resolved method and the prefix citation. Keep
the signature evidence that invocation finalization records as a control.

### Verify what survives selection

A registration, a candidate method and a dispatched call answer different
questions. An entry filter keeps the methods that the selected dispatches
can call. A candidate method can still appear in the registration evidence
after it leaves the callable list. Before adding Go, test a complete
inventory with two identical signatures in separate owners. Then filter
to one entry and check the remaining owner, call and scope independently.

The [entry projection](../../../scan/internal/analysis/report_entries.go)
also explains why in-memory tests alone missed changes in saved results.
Check the [Agent wire types](../../../agent/internal/codescan/wire_scan.go)
beside the producer. Write out a real pair, change a field, refresh the
file digests and try each reader. Repeat after removing a summary gap while
leaving the entry's gap intact. A count alone cannot show which record lost
its evidence.

### Test the name separately from the work

Swapping the saved Python and PHP names left the dispatch test green. A sorted mixed-language list still contained
both names. Testing each language alone exposed the swap. Use the same mapping for selection names and diagnostics.
Keep scheduling in the pipeline, syntax in each reader and merging in shared assembly.

In the [fourth-runner rehearsal](../../evaluation/runner-ownership.md), moving runner code to a separate file
increased the production files touched from four to five with the same 13 edit sites. We kept the direct change.
The same test of a proposed abstraction worked for [argument containment](../argument-use-containment/README.md).
Keep the shared `parse.HoldsUse` comparison and let each caller supply sorted spans. A callback for building the
index saved no further edits in the trial.

### Check for evidence that disappeared

The first Java draft could lose its runner and thereby skip the check for missing source files.
[Review exposed the omission](https://github.com/zazzcode/zazzles/pull/656#issuecomment-8071197408).
Both [saved readers](../../architecture/saved-results.md#the-two-readers) now check recorded directory listings
against reads and exclusions. A nested file with no concrete method is a useful control. Removing its read must fail
even if there is no definition left to point at it. Preserve legitimate historical exclusions too.

[Listing a Go file](../../../docs/scan/running-scans.md#java-scan-scope-and-coverage) already works.
That says nothing about selecting a Go runner or enabling an analyzer. Java can inventory methods and directly
returned lambdas. Its supported annotated GET and POST handlers can feed [logging](../../specifications/scan/java-logging.md)
directly or through one bounded same-class helper. Coverage remains partial. A syntax-only file can have zero
findings while its code has never been analyzed for a weakness.

### Check who supplied each value

Consider this fragment of a controller with a bound logger. The two handlers call the same helper.

```java
@GetMapping("/first")
public void first(@RequestParam("token") String x) { save("fixed", x); }

@GetMapping("/second")
public void second(@RequestParam("password") String y) { save("fixed", y); }

private void save(String a, String b) { LOG.info(b); }
```

A report that assigns `password` to `/first` and `token` to `/second` still has two callers and one log statement.
The first call must bind `x` to `b`, the second `y` to `b`. Compare the entry, call site,
definition, parameter and source span for every transfer. A deliberate caller swap failed with unchanged totals in
[Python](../../specifications/scan/python-call-context.md) and [Java](../../specifications/scan/java-http-context.md).
Keep the helper signature and incoming call with the argument. When decisive evidence exceeds the limit, record a gap.

Reuse the bindings of the current invocation. Repeatedly reading a method's parameters for each logging call made
cost grow quickly. With 256 comments and 256 calls, median allocations fell from 154,985 to 21,600 in three runs of
[`BenchmarkLoggerFormals`](../../../scan/internal/langjava/logging_test.go) after
[the change](https://github.com/zazzcode/zazzles/pull/664#issuecomment-8074091180).
This measures parsing and discovery on one synthetic input. A helper still needs its own bindings.

Vary both the size of a declaration and the number of calls that use it.
With 128 modifier comments and 128 unfamiliar field calls, Java inspected
16,640 modifier children. Remembering whether a method is static reduced
that to 130. The [growth test](../../../scan/internal/langjava/outbound_growth_test.go)
also follows the unfamiliar calls with a known operation. In five runs,
median allocations for that fixture fell from 46,833 to 11,119. Before Go,
vary the number of declarations, uses and unrelated operations independently.
Check that the last operation still produces the expected evidence or gap.

A second measurement caught work hidden from the allocation check.
With 128 unfamiliar field calls and one known call in a helper, the scanner
looked up parameter lists 261 times. A long comment sequence before the list
can make each lookup expensive. Retaining the declaration and pairing each
formal with the incoming argument reduced the count to two, one per method.
Before Go, count visits inside parser operations as well as allocations.
Repeat with the declaration just beyond the excerpt limit. Check the gap
and the work required to reach it.

Check the directory map when changing a reader. For example, the Java
invocation walk reached 528 lines when it also handled helper declarations,
arguments and calls. Keeping these together in [helper.go](../../../scan/internal/langjava/helper.go)
leaves the walk focused on ordering and work limits. Look for the same
separation in each language. A helper with a single caller can stay beside
that caller when it has no independent contract.

Before Go, add an observation after a judged operation in the same
handler. Compare the finalized invocation, earlier use and exact request
bytes with the observation enabled and disabled on identical source. A
Java observation added no questions of its own, yet one shared control
changed the earlier request by 149 bytes.

Call a helper twice and put two operations in its body. Both readers keep
all four visits after the rows of the report are shuffled. Keep use IDs opaque.

Decide before Go what a saved reader checks. For Java fixed destinations
both readers first tried to prove from report excerpts that a call, its
field and a helper signature agree. In eleven reviews, 13 of 18 findings
were one more report, edited in several places at once, that was still
accepted. A
reader now checks roles, files, digests, ranges and order, and a review
changes one field at a time
([what the readers check](../../architecture/saved-results.md#what-the-readers-check)).
Which declaration and which parameter slot the source reader selected is
tested in the source reader, on real code: a parameter or a local that
hides the receiver, and the qualified field beside it.

### Check the effects of earlier calls

Two parameters can read the same query field. Checking one parameter before using the other can
change which calls run. Keep each parameter’s source span, but compare the field and role within
one invocation when deciding which earlier operations matter. Compare header names without regard
to case. Preserve case for query keys. A different input makes a useful negative control.
[The second file-read review](https://github.com/zazzcode/zazzles/pull/688#issuecomment-8080969837)
caught a missed association even though the argument reached the correct operation.

Place a known operation before and after a large batch of new work. One file-read trial lost the last
log after 4,000 calls. Reserve work for the old traversal first. When the reader resumes, compare
the ordered records across handlers as well as inside each helper. In a separate SQL rehearsal, two
lists of deferred calls put operations in the wrong order. A single list retained their positions.
Check an earlier call on the same input again after resuming.

A node count can miss repeated work. Move a long comment from one side of a method name to the
other and count how often the reader looks up the name. In [the third file-read review](https://github.com/zazzcode/zazzles/pull/688#issuecomment-8081240850),
one lookup per read became one per earlier call. The 1,024-read check kept both gaps and the same
charged node count. Measure allocations and request bytes separately. Compare original records
before adding any evidence used only by the test.

### Exchange valid references in both readers

A process argument can point to a valid excerpt from the wrong position. In the
[first command review](https://github.com/zazzcode/zazzles/pull/703#issuecomment-8082876174),
pointing the third operand at the executable passed both readers. The
[second review](https://github.com/zazzcode/zazzles/pull/703#issuecomment-8083103847)
found that the executable could borrow a request dependency. A fixed helper argument
could also lose its second reference while the formal stayed in place.

Build the expected association from the ordered operands. A dynamic operand has a path,
a source and a last transfer at its own position. A fixed helper argument has a formal
and a caller literal. Check the whole association in one shared rule. Test the manifest
pair and the report on its own. The two forms can reach different validation paths.

A request preview also needs a control for which questions were asked. In a redirect
trial the receiver and the destination were correct. The question about the start of
the request path still appeared for a named header because the reader had supplied
the origin in the invocation. Compare the actual questions with the known field and
the same record with the origin missing. Use supplied answers to check which outcomes
the guide can promise. This tests the decision rules without measuring model accuracy.

### Keep the browser separate

[Mixed project tests](../../../scan/internal/pipeline/web_ui_test.go) cover Java, Python and PHP with external
JavaScript or TypeScript in the backend tree or a sibling UI module. Compare browser identities with and without
the backend, then select the backend file alone. Sharing a directory proves neither a template inclusion nor a
client request to a particular handler. Test inline templates separately.

### Compare the invocation and the request separately

In the [Java SQL tests](../../../scan/internal/judge/java_sql_text_request_test.go), identical calls on
one line produced the same question. Their records still had different byte offsets and identities.
Before adding Go, repeat one call on the same line, change one argument, then swap callers while
keeping the counts fixed. Compare the source, call site, operand and record ID together. Check the
question bytes separately. A digest alone cannot count occurrences.

Check the saved evidence version before comparing two readers. Both readers rejected older judged
pairs after the statement question changed. Retain those files as rejection cases and select compatible
pairs for the comparison. Keep the same fixture inputs and measure both implementations on the same
integrated base. Otherwise a shared change in source selection can look like a language regression.

### Check which language owns the operation

A Java service can share a directory with browser scripts and a TypeScript service. A map update in the
Java handler supplies no evidence of a write to `Object.prototype`. The [prototype-write checks](../../../scan/internal/pipeline/java_prototype_test.go)
start with a supported script operation. They add a Java handler and compare the original script evidence.
A later Java log also proves the reader reached code beyond the map update. Without that control, a reader
that skipped the handler entirely could pass the exclusion test.

Before porting any analyzer, identify the object or operation its question is about. If the target
language has no equivalent, document the exclusion and test that the original language keeps working
in the same project. Revisit the choice if an embedded runtime can establish that operation.

### Separate method ownership, registration and invocation

The [shared Java method](../../specifications/scan/java-shared-methods.md) owns each operation in its body.
An incoming call supplies an argument. A [registration](../../specifications/scan/java-registration.md)
shows a handoff to the framework. Each fact has a different source span. Grouping a helper in a report
must preserve the caller and outcome for every use. Showing a handoff alone cannot establish that code
ran for a route or protected an operation.

### Check individual operations and the filtered result

The script and template claims share the `code` family. Adding Java to the family would
also advertise a template reader. The [class table](../../../scan/internal/report/docs_lists_test.go)
keeps its own language list for a claim that covers fewer languages. Compare both
generated rows after adding a single operation. Before Go, make this a routine check
for each family that groups more than one claim.

A second issue appeared when filtering a mixed report. Two copies of one callback can
pass the same count check as two distinct callbacks. Select each expected registration
again after filtering. Compare its entry, invocation, dispatch and callable with the
original record. Change one excerpt without changing an ID to exercise the comparison.

For imported types, check the first segment the project can own. A local type can
also own nested types. When testing Go selectors, include two packages with the same
local import name, a local shadow and a promoted method. Retain a located gap when
the evidence cannot establish the receiver. An unambiguous spelling alone is insufficient.

### Preserve uncertainty in the report

A Java field can identify an [object decoder](../../../docs/scan/analysis/deserialization.md#java-http-strings)
while leaving its version and type permissions unknown. The shared glossary used to
describe an impact that the Java call did not establish. Test the glossary for one
operation, mixed operations in both orders and a subsequent selection without that
operation. The last case must reproduce the earlier text exactly.

For Go, make the zero-argument case explicit when a parser returns a slice and a success
flag. Java returned a nil slice both for a successfully read empty list and for an argument
it could not bind. Checking the slice alone dropped a previously visible redirect gap.
Include an empty list, a comment-only list and an unresolved expression in each dispatch
comparison. Check the gaps as well as the operations.

### Scan real applications before the second analyzer

The Java reader took a handler only in one exact form, and dropped it, or its whole class, for one annotation
or parameter that it did not know. Fixtures written for that form passed for weeks. The first offline scan of
three real applications found 4 handlers of about 350 in one and none in the other two, and no record of any
analyzer. Keeping the entry and recording a gap for what is not read gave 259 entries with a small change to five files. The first review then found that the tests used a
controller type that the framework does not have: its real one is in another package than its mappings, and
every such class was still dropped. Take annotation and type names for a test from the real library.

For Go, scan two real applications offline as soon as the first entry form works, and count entries, inputs and
records. Count each early return of the reader, so that the largest reason is the next piece of work. An
unknown thing beside a known one is ignored when it cannot change the answer and is a gap when it can; it is
never a reason to drop what is known.

### Follow values with a walk, not with a list of statements

The first Java walk followed one statement form: a bare call on a handler parameter. A prototype showed that
adding declarations, assignments and `if` to it reached no SQL execution in a real application; `try` and
methods of any visibility were needed as well. The three older readers each have a value walk: names in order,
one function for every expression, branches copied and joined, and unread code that keeps the value and leaves
a gap. The same for Java, in about 1,000 lines, gave the first 20 records.

For Go, start with the value walk. Decide first what unread code does: it never ends the walk, it marks the
value and leaves a gap that the record carries.

### Check who triggers the walk

A Java handler with no request fields appeared in the route list, but the reader
skipped its body. A fixed HTTP call appeared only when an unrelated query parameter
was present. A test with two literal callers and one request caller exposed the
difference. The fixed calls now use work left after existing handlers.

For Go, exercise each observation in a handler with no input, with an unused input
and with a separate request-controlled operation. Check route ownership and the
absence of questions in the full pipeline. A parser test that always supplies a
parameter can pass while a real entry shape never reaches the reader.

## Recommended improvements before Go

In priority order, these are proposals for the next language.

1. **Make a reusable test for both saved readers.** Start with one real inert CLI bundle. Remove a runner, a nested
   file read and a required source span in separate copies. Require Scan and Agent to reject the same mutations
   and accept the original and the historical unsupported case. Include explicit, mixed and unselected inputs.
2. **Repeat the Java ownership checks on every new entry form.** Give two routes one helper with two operations.
   Check that grouping preserves each caller's result. Use a registered function and an unrelated function with
   the same name. Distinguish registration, execution and protection. Exercise the same checks for HTTP handlers, GraphQL
   resolvers and gRPC methods as each becomes available. The [common entry model](../../architecture/common-entry-dispatch.md)
   covers all three. Java support here is limited to HTTP.
3. **Try Go file and symbol selection offline.** Use inert packages with alternate build constraints, generated
   files, import aliases, same-named methods on different receivers and an interface with two possible targets.
   Compare a syntax-only reader with a bounded package-aware trial. Record unresolved targets, cost and exact
   spans without downloading dependencies or building the application. Decide the supported subset from the results.
4. **Prove one analyzer through the whole path.** Start with logging. Write its own contract and assign a dedicated
   implementer and an independent reviewer. Trace one input to the operation, offline request preview and saved
   report. Include an unrelated receiver and an ambiguous call. Enable another analyzer only with its own evidence.
5. **Interleave two kinds of work.** Check the original record on each side of a repeated new call.
   Compare the order, caller, input and uncertainty at the work limit. Test a new operation with the same
   method name on an unrelated receiver. Check what a family filter leaves in the report and in its coverage text.
6. **Try a valid but wrong reference.** Exchange two input indexes, attach an input to a fixed
   argument and drop the caller's evidence while keeping the formal. Require both readers to reject
   each change. Compare the preview's exact questions for a known field and an unknown origin.

For every step, repeat the [offline comparison](../../evaluation/runner-ownership.md#offline-controls) with one,
two and default workers. The organization trial matched 61 fixture reports and 30 request previews totaling
360,738 bytes per worker setting. Five archived pairs matched on 1,841 rows per side. Add Java to the regression
set before Go work. The Java trials used inert code. The archived reports tested reader compatibility on existing
evidence. We did not run the sample applications or a decision model. Accuracy on unseen Go code remains unknown.
