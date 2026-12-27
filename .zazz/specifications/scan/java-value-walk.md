# Java: follow a request value through a handler body

## Outcome

In a Java HTTP handler, the scanner follows a request value through local variables, assignments, string
building, branches, `try` blocks, loops and methods of the same class, to the call that uses it. Code that it
cannot read does not end the walk: the value keeps its origin, is marked as not fully read, and the report has
a gap there. The first analyzer on the new walk is SQL text.

This is step 3 of the [Java MVP order](../../project/scan-language-foundation.md#java-mvp-order-and-finish-line).
It replaces, analyzer by analyzer, the straight-line walk of [Java HTTP entries](java-http-context.md),
acceptance step 2.

## Why

After [handlers in their ordinary forms](java-handler-forms.md) the scanner finds 259 HTTP entries and 191
inputs in WebGoat-test and still records no Java operation. The walk of a handler body follows only a statement
that is one bare call whose arguments are handler parameters. On WebGoat-test it stops at a local variable
declaration in 108 handlers, at an `if` in 59 and at a `try` in 8. So `String q = "SELECT …" + name;
statement.executeQuery(q);` gives nothing.

A design investigation compared four ways on. The JavaScript, Python and PHP readers each have their own value
walk: an ordered set of local values, one function that every expression passes through, and branches that are
copied and joined. There is no shared walk to reuse; `scan/internal/parse` holds shared recognizers. Java was
built without one by choice, and nothing in the syntax tree stands in the way. A throwaway prototype of such a
walk reached 9 SQL executions on WebGoat-test; following only declarations, assignments and `if` reached none.

## Required reading

[Design principles](../../standards/design-principles.md), [tracing](../../standards/tracing.md),
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[what was tried and dropped](../../learnings/tried-and-dropped.md) under "Finding the weak code",
[Java SQL text](java-sql-text.md), [handlers in their ordinary forms](java-handler-forms.md),
[what the readers check](../../architecture/saved-results.md#what-the-readers-check).

The walks to learn from, not to copy: JavaScript `scan/internal/langjs/flow.go` and `flow_expressions.go`;
Python `scan/internal/langpy/control.go`, `values.go`, `flow.go` and `calls.go`; PHP
`scan/internal/langphp/control.go` and `flow.go`. The prototype and its hit lists are in
`.zazz/ephemeral/scan-language-foundation/walk-design/` (not tracked; evidence only, do not adopt its code
without reading it against this contract).

## The five questions

1. **Pattern.** A value that comes from a request reaches an operation through names and expressions of the
   method that received it.
2. **Rule.** Every expression has a value: the request inputs that it can hold, and whether all of it was read.
   A statement changes the values of names, in order. Three cases: a query built in a local and executed in a
   `try` with resources; a value passed to a protected method of the same class that builds and executes the
   query; a query prepared in the initializer of a declaration after two early returns.
3. **Languages.** The same rule as the three other readers. Java needs its own reader of statements and
   expressions, because the syntax differs; the result has the same meaning. The recognizers of SQL text are
   the shared ones.
4. **Simplest version.** One environment of names, one `eval`, one walk of statements, a join for branches.
   No types, no aliasing of objects, no fields of other classes. Lost: values that leave through another
   class, a superclass or a collection.
5. **How it fails.** It can say that a value reaches a call that it does not reach at run time, for example
   after a check that the walk does not understand. That is a record for the decision model, with the gap
   beside it. It can miss a value that leaves the method. Then there is no record, and a missing record never
   means safe.

## Decisions

1. **Values.** A value holds the request inputs it can carry, each with the evidence of its handler parameter
   and the steps that carried it, and a mark that part of it was not read. A literal carries no input. Bound
   the number of inputs and steps per value; past the bound, keep the first ones and add a `work_limit` gap.
2. **Expressions.** One function evaluates every expression. A name gives its value. `+` on strings, a
   parenthesis, a cast, a conditional expression and an assignment give the join of their parts. A part that may not run, the right
   side of `&&` and `||` and each arm of a conditional expression, is evaluated on a copy of the names, and the
   copies are joined. A pattern variable takes the value of the expression that it is matched against, and is a name
   only where Java keeps it: where the match is known to have held, which includes the code after an `if`
   without `else` whose branch ended and after a loop that ends only when its condition is false. **One rule for scopes:** every body is a scope of its own, with or without braces: a block, a branch,
   a loop body, a group of a `switch`, a `catch`. A name that a body brings in, by a declaration or by a
   pattern, ends with that body, and the name then has the binding that it had before. The one exception is
   a declaration in a `switch` group, which the later groups of that `switch` know; a pattern name is never
   carried on. How far a pattern name reaches after its statement follows Java's rule of whether the
   statement can complete. One stated limit: after a labelled loop the name is dropped, and the label leaves
   `java_statement_unread`. A call that
   the walk does not know gives the join of its receiver and arguments, marked as not fully read, with one gap
   `java_call_unread` at the call when that join holds an input and the result is used: assigned, passed on
   or returned. A result that is dropped, or used only in a condition, gives no gap. An object creation and
   a field access that are not read give the same gap kind. A comparison and a logical operator carry no
   input. An expression kind that the function does
   not know evaluates its children, joins them, and is marked the same way. No expression ends the walk.
3. **Statements.** A local declaration and an assignment set the value of the name; a later assignment
   replaces it. A block, `if`/`else`, `switch`, `try` with resources, `catch` and `finally`, and the loops are
   walked: each branch starts from a copy of the values and the copies are joined after it. The scopes follow the one rule of Decision 2. A loop body is
   walked once and joined with the state before it; the body of a `do` always runs, so its state is not
   joined with the one before. When the body, the condition or the update of a loop
   changes a name that was set outside it, a later round can bring a value that the single walk did not
   see. Every record of a call inside that loop, and every record of a later call that uses a name which
   the loop changed, carries a gap `java_loop_unresolved` and that loop under its coverage. A name that
   the head of a `for` declares is exempt only when the value that the update gives it is fully read: no
   input, no gap and no open text. One case stays unseen and is a stated limit: when a request
   value enters a name only in a later round and no argument of the call holds an input after the single
   walk, there is no record to mark. An empty statement does nothing and is read. The default arm of a `switch` is found in each form that
   Java has for it, also `case null, default`. A `return` or `throw` ends its path. An exit that leaves a `try`
   (`break`, `continue`, `yield`, `return`) takes the state after its `finally`. A statement kind that
   the walk does not know is walked for the expressions inside it and gives one gap `java_statement_unread`.
4. **Methods of the same class.** A call without a receiver, or on `this`, to a method name that the class
   declares exactly once is entered, whatever its modifiers, with the values of its arguments bound to its
   parameters, to a depth of three. Its result is the join of the values that it returns. When the method can
   be overridden (not private, final or static, in a class that is not final), add one gap
   `java_method_overridable` at the call, also when the value that it returns holds no input: a subclass can
   return another statement. Two methods of one name, recursion past the depth, and the work limit
   of the file give a gap and the join of the arguments as the result.
   A handler without an input is not walked.
5. **Unread parameters and fields.** A handler parameter that is not read as request text
   ([Decision 4 there](java-handler-forms.md#decisions)) is a name with no input, as today. A field holds no
   input in this change.
6. **SQL text on the new walk.** A call whose argument is SQL statement text, by the
   [shared recognizer](../../../scan/internal/parse) and the rules of [Java SQL text](java-sql-text.md), is
   recorded when a value with an input is inside the statement text or in a separate argument. The record
   keeps the two apart as today. The receiver decides nothing: the rule is the statement text
   ([one rule, three languages, no driver named](../../standards/design-principles.md#desired-)). Text that only
   looks like SQL and goes to a page or a log is still a record of this family when the call takes statement
   text; a string that is never passed to a call is not.
   A record whose statement text is partly unread, or differs between branches, carries a gap
   `java_sql_text_unread` and that code under its coverage, so that it cannot be reported as protected.
7. **Nothing lost, and one walk in the end.** Every record and gap that the Java reader writes today on the
   tests and the samples is still written, with the same ID where the evidence is the same. In this change
   only SQL text is read by the new walk. The straight-line walk stays whole, also its SQL path, because
   that path decides how far it goes for the other analyzers. The new walk runs after it, on the work that
   is left of the file's limit, and adds only records that are not there yet. The straight-line walk is
   removed when the last analyzer has moved.
8. **Saved readers.** No new record shape and no reader change. A use keeps the kinds that
   `internal/scanreceipt` and both readers accept for Java SQL today. If a report of a sample is refused, find
   the rule and bring it to the lead before changing a reader.
9. **A failure of the walk is seen and loses nothing.** The new walk adds records to what the straight-line
   walk wrote. When it fails in a handler, what it added for that handler is taken back, because such a record
   could lack a limit; the records and gaps of the straight-line walk and of the other handlers stay, the
   file gets one gap `java_value_walk_failed`, and the scan goes on. It never ends the scan.
10. **Cost.** Work is bounded per file as today. The scan of each sample takes at most twice the time of the
   base.

## Scope and files

One pull request, on `scan-java-value-walk`, stacked on [#755](https://github.com/zazzcode/zazzles/pull/755).
Estimated 12–18 files.

| Action | Files | What |
|---|---|---|
| Add | `scan/internal/langjava/values.go`, `flow.go`, `flow_expressions.go`, `flow_calls.go` (names may differ; keep each file to one responsibility) | Decisions 1 to 5 |
| Edit | `scan/internal/langjava/sql_text.go`, `sql_source.go`, `source.go`, `invocation.go` | Decision 6 and the hand-over between the two walks |
| Add | `scan/internal/langjava/flow_test.go`, `sql_flow_test.go` | Acceptance steps 1 and 2 |
| Edit | existing `*_test.go` only where a case now gets a record or a gap that this contract asks for | Listed in the pull request |
| Edit | `docs/scan/detection-capabilities/sql-injection.md`, `docs/scan/analysis/` page for SQL, `docs/scan/detection-capabilities/sensitive-data-logging.md` | What is followed and what is not |
| Edit | `.zazz/specifications/spec-index.md`, `.zazz/project/scan-language-foundation.md`, `.zazz/learnings/scan-adding-new-language/README.md`, `.zazz/architecture/analysis-packs.md` if its Java row changes | Numbers after the change; the lesson |

Out of scope: every analyzer but SQL text; servlets; calls into another class or a superclass; fields that
hold a request value; collections; lambdas and inner classes as values; types; the decision model's questions.

## Acceptance

0. **Generated programs.** `TestJavaValueWalkGenerated` builds handler bodies at random, runs each in a small
   interpreter that is written apart from the walk, over all its paths to a bounded number of loop rounds,
   and compares with the walk. For every generated call: the walk does not panic; an input that can arrive
   at an argument within one round is in the record; an input that can arrive only in a later round is in
   the record, or the record carries `java_loop_unresolved`, or there is no record because no argument
   holds an input after one round (the stated loop limit); a record without a limit names no input that
   cannot arrive, outside the known over-approximation of `catch`. Only a call that itself has a
   `work_limit` gap is excused. The seeds are fixed; the test runs at least 20,000 programs in the ordinary
   test run and 1,000 under the race detector, prints the seed of a failure, and can run another range of
   seeds. Run it once with 200,000 for the pull request.
   - **It generates:** declarations, assignments, `+`, conditional expressions, `&&` and `||`, `if` with and
     without `else`, bodies with and without braces, `switch` with groups and fallthrough,
     `case null, default`, empty bodies, `try`/`catch`/`finally`, `for`, enhanced `for`, `while`, `do`,
     `break`, `continue`, `return`, `yield`,
     type patterns of `instanceof` with a field of the same name in the class, also negated before an exit,
     and same-class methods.
   - **It does not generate, and the table of step 1 holds these:** labels, lambdas, record patterns, type
     patterns and guards in `case`, `try` with resources, casts, `n++`, object creation, field access,
     arrays, comparisons, unread statements, arrow-form `switch`, recursion, depth past three and two
     methods of one name.
   - **Rules that the interpreter cannot see, held by the table of step 1 only:** the exemption of a `for`
     head name by its text, the overridable gap, and every rule about statement text. The interpreter
     follows inputs, not text.
   - Breaking one of these rules of the walk makes the generated test fail: the loop mark inside a loop, the
     loop mark on a value after it, `finally` for an exit, the scope of a pattern name.
1. **The walk.** `TestJavaValueWalk`, table-driven on small handlers, asserts for a marked call which inputs
   reach which argument and which gaps are written:
   - declaration, reassignment, `+=`, concatenation, a cast, a conditional expression;
   - a name set to a literal after it held an input: no input reaches the call;
   - `if` without `else`, `if`/`else` where one branch sets a literal, a value set in both branches;
   - `try` with resources, `catch`, `finally`, also a `finally` that follows a `try` which set the name and
     a `return` inside `finally`; a `for` with an update that changes the name, an enhanced `for`, a `while`
     and a `do`; a `switch` with and without a default arm, with a case label that is the text `"default"`,
     and with a local of one group used in the next;
   - a call in a loop whose text changes later in the body or in the update: `java_loop_unresolved` on the
     record; a call after a loop that changed a name of its statement or arguments: the gap; a call after
     a loop that uses no name which the loop changed: none; a loop that changes nothing from outside: none;
   - an assignment on the right side of `&&` and in both arms of a conditional expression: both values reach
     the call; a pattern variable of `instanceof` and of a `case`;
   - `return port.f(value)`: one `java_call_unread`;
   - `case null, default` with `:` and with `->`, as the arm that makes the `switch` complete or not; a
     `switch` as an unbraced branch; an empty body of `while`, `for` and `if`: no `java_statement_unread`,
     and the records after it carry no limit from it;
   - a negated pattern before an exit, `if (!(a instanceof String held)) break;`, in a `switch` group and in
     a loop body without braces, with a class field `held` used after the group or the loop: the field is
     no input;
   - a pattern variable whose name a later block declares again, in an `if`, a `for`, a `try` and a `switch`,
     and before a field of the same name in the statement text: no failure, and the field is no input;
   - a `for` whose head declares the statement text and whose update calls a method or reads a name that an
     earlier loop changed: `java_loop_unresolved`;
   - a `break` in a `try` whose `finally` changes the text, inside a `switch`: the later call has the value;
   - an overridable method that returns literal statement text: the gap on the record;
   - an assignment in the second arm of a conditional expression whose result is dropped; an assignment in
     `catch` that `finally` reads;
   - a body on which the walk is made to fail (test hook): the earlier records stay, one
     `java_value_walk_failed`, exit status as before;
   - a method that is final, a static method and a method of a final class: no `java_method_overridable`; an
     overridable method whose result is returned: the gap;
   - an early `return` before the call on one path;
   - an unknown call on the value (`value.trim()`, `URLDecoder.decode(value, "UTF-8")`): the input is kept, the
     value is marked, one `java_call_unread`;
   - a statement kind outside the list: `java_statement_unread`, and the call after it is still reached;
   - a same-class method that is private, protected and public; one that returns its parameter; two of one
     name; recursion; depth four;
   - two handlers that pass different inputs to one method: each record has its own input;
   - a parameter and a local of the same name in two methods do not mix;
   - an unread handler parameter carries no input.
2. **SQL.** `TestJavaSQLValueWalk` has the three cases of question 2 as inert sources shaped like
   `SqlInjectionAdvancedBlindArticle`, `SqlInjectionLesson5a` and `Assignment5` of WebGoat, each also with
   renamed variables and methods and with an invented driver type. Each gives one record with the input in the
   statement text. Controls: a `?` statement with the input as a separate argument is recorded as a separate
   argument; a query from literals only gives no record; SQL-looking text that is only returned gives none.
3. **Nothing lost.** Every existing test passes. A changed expectation is listed in the pull request with its
   reason. On the three samples every record and gap of the base is in the head report.
4. **Samples.** Scan WebGoat-test `06a8609b3`, BenchmarkJava-test `86d670ff5` and VulnerableApp-test `694994d26`
   offline, base and head. Report: Java records by kind, with the file and line of each SQL record of
   WebGoat-test and whether the call executes or prepares a statement or writes text; Java gaps by kind; the
   time of two runs each. WebGoat-test has at least the nine SQL executions that the prototype reached, or the
   report says for each missing one what stops it. Every record whose file is not a `.java` file is identical.
5. **Readers.** For each sample, a saved run passes `--validate-run` and the Agent's `scan-inspect`.
6. **Requests.** For the WebGoat-test records, build the offline request preview that the scanner makes for a
   decision model, without sending it, and report its size and one example. No live call.
7. **Gates.** `gofmt -l agent scan internal` prints nothing; `go vet ./...`; `go test -count=1 ./...`;
   `go test ./tools/docguard`; `go run ./tools/prsize -base scan-java-handler-forms`.

Stay offline. Write nothing into a sample application. Keep scan output under `.zazz/ephemeral/`.

## What must not be claimed

A record is no vulnerability: the walk reaches safe code too, and the decision model has not judged Java on
real applications. A missing record does not mean safe. Commands and paths do not work on WebGoat-test with
this change. The counts of the prototype are no scanner results.

## Review

[At most four passes](../../standards/pr-process.md#review-passes-run-in-series). A pass asks: does a record
name the input that really reaches the call; is every record and gap of the base still there; does unread code
leave a gap and keep the walk going; do both readers accept the reports of the samples; is the cost bounded.

## Change log

2026-12-26. Initial contract, after the design investigation of the Java body walk. Owner approval of the
approach the same day.

2026-12-26, after review pass 1 of [#760](https://github.com/zazzcode/zazzles/pull/760): a record inside a loop
whose values change in a later round carries `java_loop_unresolved`, as in the Python and PHP readers; parts of
an expression that may not run are evaluated on copies; pattern variables and locals of a `switch` group.

2026-12-26, after review pass 2: a pattern variable is a name only where Java keeps it, after a scan that
ended on valid Java; a failure of the walk leaves a gap and never ends the scan; the exemption of a `for`
head name is stated as a rule; exits from a `try` take the state after `finally`; the overridable gap does
not depend on inputs. The loop rule had failed in a third form, so its acceptance is now a test on generated
programs and no longer a list of shapes.

2026-12-26, after review pass 3: the scope of a name had failed in a third form (an input lost, a failed
scan, a name that outlived its body), so scopes are one rule in Decision 2 and no longer handled per
statement. Acceptance step 0 says what the generated test holds and what only the table holds, and excuses
only the call that has a `work_limit` gap.

2026-12-27, after review pass 4 and the owner's word to fix and review once more: `case null, default` is a
default arm; an empty statement is read. Both forms are generated.
