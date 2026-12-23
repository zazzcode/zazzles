# 02 · Record the function or method around an operation

Shared code in Code Scan results · A · 2026-12-16. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-functions` to `stage`, human merge
only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

Two operations in one helper can look unrelated in a saved report. For instance, the
saved expression of a function assigned to `notify` starts after its name. A reader
would have to reopen the source to recognize that lines 18 and 40 belong together.

### What changes

A saved use can point at the smallest callable containing its whole operation.
Two operations inside a bound arrow can now refer to one `send` definition, and two inside a
function written in a call to one definition labelled by its file and line. Readers without
the source can locate it. The function is distinct from the entry handler and from any helper
that merely passed a value along.

### Review model

Stacked on `report-settings` (01) while 01 is open: the pull request targets `report-settings`, is retargeted to `stage` when 01 lands, and its parity compares with that stacked parent. Only the owner merges. It owns syntax and provenance. UI decisions and the unrelated setting producers can be reviewed separately.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for the sequence diagram, bases, estimates and propagation rules. Build on 01's schema, reader and fixture changes; there is nothing to reconcile.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy), [saved results](../../architecture/saved-results.md#the-two-readers)
and [research](research-scan-data.md#1-where-does-each-fact-go).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · No preceding implementation.
Read [adapter tenets](../../standards/analyzers.md#tenets).
Read [function JSON](design.md#22-the-function-containing-an-operation), [identity](design.md#25-identity-validation-and-compatibility)
and [language inventory](research-scan-data.md#2-what-can-each-language-supply).
Inspect `parse.Assemble`, `AnalysisReport.SelectEntries` and `RegisterInvocation` in
`scan/internal/parse/entry_context.go`.
Use section 3 for the source entry points and section 7 for existing examples.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
`functions[]` holds `id`, `name`, `span` and `sha256` once, and for a callback or a returned function the
function around it (`parent_id`, `returned`, section 4). `uses[].function_id`
is optional. `fn:v1:` identifies the coordinate in design 2.5. Missing table and present
empty table are distinct. `functions` and `function_id` are never null when present, and
`function_id` is never empty. A use may carry `function_id` only when the table is present,
and each reference needs its row in the table. No change to rule 1, handler metadata, exported route inventory,
`helper_definition`, `context` or `caller`. 03 consumes these exact references.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change the listed paths, their explicitly scoped fixtures and the
unlisted files that the [file-list rule](README.md#implementation-gates) admits, each with
one line of why. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `scan/internal/langjs/{analysis,inline_scripts}.go`, `scan/internal/{langpy,langphp}/modules.go` | Hand off spans before the existing sets close. |
| N | `scan/internal/{langjs,langpy,langphp}/{operation_function,operation_function_test}.go` | Name lexical declarations in each adapter. |
| N | `scan/internal/parse/operation_function.go` | Neutral position and lexical-boundary walk over already parsed data. |
| M | `A/{analysis,report_entries}.go` and `scan/internal/parse/assemble.go` | Table and use reference, merge, prune, canonicalize. |
| N | `A/{functions,functions_test}.go`, `C/{wire_functions,wire_functions_test}.go` | Identity, containment, validation. |
| N | `scan/cli/operation_function_test.go`, `agent/cli/scan_function_test.go` | Parity and both CLI journeys. |
| M | `A/{saved.go,saved_wire.go,saved_schema_test.go}`, `C/{wire_scan.go,wire_report.go,wire_shape_test.go}` | Native presence, reference accounting, schema and independent Agent validation. |
| M | `C/wire_native.go` | The Agent's required members and non-null lists: `functions` and a use's `function_id` are never null when present. |
| M | `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md` | Optional fields, version conditions and legacy examples. |
| M | `.zazz/architecture/saved-results.md` | List the table, the reference and both readers. |
| M | `scan/cli/{architecture_baseline_test.go,shared_helper_test.go}` | Remove `functions` and `function_id` before their digests and keep old controls. `scan/cli/{shared_code_test.go,strategy_test.go}` and `scan/internal/judge/outbound_components_test.go` compare whole bytes through their update flags, or compare fields, and stay unchanged. |
| M, fixtures | All seven captures in `scan/cli/testdata/shared-code-capture/`, the captures in `scan/cli/testdata/strategy-capture/`, `scan/cli/testdata/architecture-baseline.json` and step 01's five `scan/cli/testdata/setting-scope/capture-*.json` | Regenerated with their update flags, step 01's with `-update-setting-scope`. They gain the new fields only. Step 01's `parity-*.json` and `scope-*.json` do not change by one byte. |
| N, fixtures | `scan/cli/testdata/operation-function/` | The step's applications, pins and captures, the shared `mutations.json` that both readers read, and the caller audit inventory. |

**Excluded** · Expanding call coverage, reading files again, changing titles or producing cards. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- Follow the [language-independent terms](design.md#shared-code-across-languages).
  **A callable is named** when it is a declaration, a function expression with its own name
  (`function each() {…}`, wherever it stands), or the right side of a plain assignment or
  declaration whose left side is made of name tokens only, with no index and no computed part, such as `exports.index = function …`, `this.x = () => …`,
  `$this->cb = function …` or `obj.cb = lambda …`. The label is the name, or the target's name tokens joined as
  written, without whitespace or comments; a declared name that cannot be saved gives no reference. The same rule names a
  key: an object property, method or class field is named by its key when the key is a name
  token; a string, number or computed key gives no name. An operation belongs to a callable only
  when it lies in the callable's parameters or body; decorators and attributes attached to it,
  its name and a computed key are outside. A PHP property hook is a callable without a name. The identity stays the range of the expression, so a label never groups two
  definitions. An unnamed `export default` callable gets the label `default`, the name the
  language gives the export. A PHP method's label is `Class::method`, with the class as
  declared in its node and no namespace; the ID carries the file, so nothing collides. Include a method's
  proven declaring owner with the language's familiar separator when available. Retain a qualified name as display
  text. Names alone collide across files and nested scopes.
- Use the function node span, including its signature. For a bound expression take the name
  from the enclosing binding and the span from the expression. Ignore call-site aliases and
  computed properties. Stop at an unbound anonymous callable. Do not attribute its work to
  a named wrapper outside it.
- **A callable without a name gets a reference of its own** (2026-12-22, built with
  [07](07-middleware-report.md)): its own span, and the label that the entry of a function without
  a name has, `function (no name) (server.js:12)`, by the one rule of both (`functionAt`). Two
  operations in `app.use((req, res, next) => { … })`, the most common form of middleware, then
  name one definition. This holds for every callable whose own syntax gives no name: an argument,
  an IIFE, an array element, a string, number or computed key, a bound target that is no saveable
  name and a PHP property hook. A place that cannot be saved in 120 characters leaves
  `function (no name)`; the row's span has the place. The label is display text: two such
  functions on one line are two rows with one label, as the span is the identity. A syntax error
  inside the callable gives none, as for any callable.
- **A callable without a name returned by another function gets a
  reference of its own** (owner, 2026-12-21, built by [06](06-middleware.md#4-decisions)): its
  own span, labelled `function returned by` and the label of its nearest labelled factory. It
  never gets the factory's reference, which would attribute its work to a wrapper. A returned
  callable inside another returned one takes the nearest. Under a factory without a label, or one
  with a syntax error, it has the label of its file and line, as an argument and an IIFE have.
  Top-level code gives none. Until 06 a returned callable got no
  reference, and the caller audit counted the uses that end at a returned function, at an
  argument and at another unnamed place, for the owner at the checkpoint after 05.
- **One rule for every use, settings included.** No branch on the kind of use. Step 03
  places settings before it looks at functions.
- Resolve only source-backed sinks. For generated, inline or translated coordinates require
  a matching original digest and exact remapping. Otherwise leave the use without a reference.
  Unknown is preferable to a misleading declaration. Inconsistent saved facts fail validation.
- **A row says which function is around it** (2026-12-22, built with [07](07-middleware-report.md)). The row
  of a callable without a name has `parent_id`, the row of the callable directly around it, when it is that
  one's own code: not in a decorator, its name or a computed key, and not when the one around it has a
  syntax error or a name that cannot be saved. When that one returns it, the row has `returned` too. A
  callable with a name has both only when the function around it returns it, directly (`return function
  hit() {…}`) or by its plain name (`def hit(): …` and `return hit`). By its name it counts under one strict
  rule: the callable's own syntax binds the plain name, by its declaration or as the value of a variable, and
  not as an object key, a member or the own name of a function expression; the binding and the return are both
  statements of the function's body itself, the binding first; and the text of the name stands on exactly
  two tokens of the function, of whatever kind, these two. The binding is such a statement when the definition
  stands directly in the body, or directly in a statement there that is nothing but a binding. Each adapter
  lists those kinds of its grammar (`ReturnGrammar.Binding`): a declaration of variables, an assignment
  statement, a Python definition with its marks. Under a label, in a block, on a branch or in the head of a
  loop it is none, also where the language would let the name through. A Python definition with marks
  counts as the function that its marks give (`@wraps(view)`). Anything else gives neither member: a missing
  route is no failure, a wrong one is. No list of the forms that bind a name again is kept. A method and a property hook have
  neither: they run when the member is used. The rows that a row names are in the table too, step by step
  outward, also without a use of their own, and so is the row of a callback that is itself a function
  entry with a use. `function_id` stays the innermost callable. What a card makes of it is
  [07](07-middleware-report.md#the-block-of-a-function).
- **A callback without a name stops the search, always.** Example · inside `notify()` the line
  `items.forEach(i => fetch(i.url))` names the callback, never `notify`. It is tempting to add "but `forEach`,
  `map` and `then` run their callback at once". That is a list of library methods, and it grows
  with every review. Do not start it. Until 2026-12-22 such a use named no function, and the
  caller audit counted how many uses ended at such a callback, for each application.
- **Two different things are called function.** `entries[].function` exists since the function
  entries and describes **an entry**: a function that the project never calls. `functions[]`
  describes **the function around a line**. For a use of a function entry they are often the
  same function. No rule ties them. Say so in the JSON reference.
- For example `{"id":"u1","function_id":"fn:v1:abc…"}` references a definition shared
  with `u2`. No extra copy of the function body or handler is allowed.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Contributor, if used | One language-specific pair of files after the neutral interface is fixed. Return paths, results and risks before integration. |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Serialize overlapping work in this checkout.
Adapt helper names and test mechanics within scope. Stop for an unresolved decision, missing
reference input, unmatched standard, out-of-scope need or diff, three consecutive failures of
the same test, two failed formatting fixes, changed invariant, lost or duplicate home or
contract drift. Record the issue. Obtain owner direction and update the affected section and
change log before a material change. A cost signal alone calls for investigation.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 02.1 | JS and TS declarations, typed bound arrows, methods, nested and anonymous callbacks select exactly the intended name and bytes, or, without a name, their own bytes. | `TestOperationFunctionJS` |
| 02.2 | Python functions, qualified methods, assigned and unbound lambdas, PHP functions, methods, arrows and closures follow the same rule. Top-level operations have no reference, and neither has one in a callable with a syntax error. | `TestOperationFunctionPython` and `TestOperationFunctionPHP` |
| 02.3 | Two lines share one definition. Same names in different files or distinct declarations remain distinct. Mixed-language assembly, single-language and filtered paths leave no orphan references. | `TestOperationFunctionJourney` |
| 02.4 | Both readers accept absence or an empty table and valid references. They reject unknown IDs, rows that no use and no row names, a wrong function around a row, conflicting holders, bad labels, wrong digest and a sink crossing the boundary. v1 packet caller stays the dispatched callable. The Agent's comparison of the new bytes against a copy stripped of the new fields leaves out `work_id` and the digest pins, because work IDs contain the findings digest. | `TestFunctionReaders` and `TestScanFunctionCapture` |
| 02.7 | A callback names the function directly around it, a returned function the one that returns it, and every other row names none, in each language. A function with a name that an object key, a member, a parameter, a pattern, a nested function, an inner block or a branch could stand for is not returned. | `TestOperationFunctionParents` in `langjs`, `langpy` and `langphp`, `TestAttachFunctions` |
| 02.5 | Repeated input is deterministic. Editing above the declaration changes its snapshot ID. Existing records and exact request bodies match the same-source parent. | `TestOperationFunctionParity` |
| 02.6 | A source inventory, the original scan and the candidate account for each expected, extra, missing and unresolved caller separately by language. No new or lost caller pair. Each supported named operation has the correct enclosing definition. | Caller coverage audit and `TestOperationFunctionJourney` |
| 02.D | A reader can locate the definition behind two operations and explain a missing function reference. | [User guide walkthrough](README.md#user-guide-walkthrough) 02 |
| 02.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 02.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 02.** Use the saved findings guide and the 02.3 capture. Resolve two
use references to one method and compare its range with the route handler. Explain why
matching names alone are insufficient and why an edit can change the ID. Verify the guide
makes no promise of new UI yet.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

**Caller coverage audit.** Before implementation, review small neutral examples in
JavaScript, TypeScript, Python and PHP. Use the existing [baseline](research-scan-data.md#how-well-does-code-scan-recognize-shared-code-today)
and the fixtures below. Include a direct helper, a bound alias, two methods of one
service, a repeated use by one entry and an unresolved callback. For each supported
case write the expected entry, operation range and enclosing definition from source
before reading the result. The inventory lists function entries and routes known only by
their form too, since both are entries with uses. Add a use of a function entry that points
to the same function as the entry's own definition. Include an entry that does not use the operation. Match
entries by their registrations, accounting for selection and duplicate display names.
Restrict the comparison to operations the existing scan is intended to record.

Compare the expected pairs of entry and operation with the parent's saved uses, then
the candidate's. Record exact matches, expected pairs missing, unexpected pairs and
unresolved cases by language. Keep unsupported forms, parser-only checks and filtered
entries separate. Never count them as passes. Then compare definition references for
the recorded operations. Two different failure modes need different responses.

- A pre-existing missing or extra pair needs a minimal example and a stated coverage
  limit. Raise a separate scope decision if addressing it would change the original
  records. Never add a caller in the report to compensate.
- An unexplained difference, a changed pair between builds or an incorrect definition
  on a supported case fails 02.6. Check the original records before measuring cards.

Use the JS, Python and PHP `scan/cli/testdata/shared-code/` forms plus synthetic TS bindings.
Where current analysis emits no use for a language form, test naming against a parsed span
in the adapter. Include two service methods with different callers and same-named methods
on different types. Assert qualified labels, separate span identities and unchanged dispatch
in `TestOperationFunctionJourney`. Compare the same relationship across JavaScript,
TypeScript, Python and PHP with neutral records where necessary. Do not add discoveries to satisfy the test. Include identical names, nested
definitions, a wrapper, no helpers in context, synthetic inline locations and a multiline sink.
Keep an independently pinned capture with no table. In the TS journey assert one name,
two spans and the same ID at both without opening the target during export. Reuse existing
`TestSharedCodePlaceIDs` for place behavior and add the definition-specific edit check.

Start with a small synthetic application and the local stub pattern in `scan/cli/shared_code_test.go`. Pin the new captures in `scan/cli/testdata/operation-function/` alongside the legacy control. Feed identical bytes to `analysis.ReadSaved` and the Agent via `scan-inspect` and `scan-packet`, following `agent/cli/scan_packet_shared_test.go`. Mutate one relation at a time in an unpaired copy so a manifest digest failure cannot mask a reader bug. Also validate an intact pair. Reuse `TestSavedReportSchema`, `TestManifestClosedShapeAndAppliedScope` and the parity gates. Verify redacted diagnostics and no partial success.

**Use and cost** · Measure nodes visited, distinct definitions, reference bytes and peak memory. Confirm no extra file acquisitions or grammar passes. Do not retain syntax trees past close. Inspect a many-use helper and a file with no uses. Run [00](00-performance.md#7-test-strategy) before and after.
Record elapsed time, peak RSS and affected output sizes, compare an unchanged control and
investigate improvements. Use `go test ./scan/internal/langjs ./scan/internal/langpy ./scan/internal/langphp ./scan/internal/analysis ./scan/cli ./agent/cli ./agent/internal/codescan -count=1` for the focused run.
Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Record the source inventory and parent results for the caller coverage audit. Fail `TestOperationFunctionJourney` on two operations in one assigned arrow without the binding in its saved helper evidence.
2. Introduce the optional use reference and definition table. Index pending sinks by file and
   position. For each distinct sink range ask the live tree once, by its byte offsets, for
   the smallest named node that covers it, and climb its parents to the innermost named
   callable. Every tree an adapter holds has the length of its file, since masked and
   reparsed bytes stay in place, so the offsets are exact. No second walk of the tree.
3. Bind the adapters at `javascriptReport`, `pythonSet.report` and `phpSet.report` before
   tree disposal. Preserve partial and inline paths. Intern by coordinate and prune after selection.
4. Validate in both readers and schema. Reject conflicting names for the same coordinate.
5. Pin the emitted capture, finish the caller coverage audit, check the Agent's original caller and run parity and performance checks.

**Starting shapes** · `parse/operation_function.go` takes sink positions and callable boundaries,
emitting the innermost admissible identity. Each `operation_function.go` adapter supplies
`nameOfCallable(node) → name, known` using its local syntax. `A/functions.go` interns
`Function{ID, Name, Span, SHA256}` and resolves references. `C/wire_functions.go` checks
the independent representation by ID and coordinate. Internal names are adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] Public guidance ships with this change. The walkthrough in 02.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] Every section 6 row has passing evidence, including the focused command and manual checks.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

None for this bounded step. Report any contradiction with an owner decision before proceeding.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 02 after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 02 in the assigned sibling checkout at its root on report-functions.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/02-functions.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and answers before editing.
Use section 5 for halts and assignments. Give explicitly labelled helpers disjoint files
in this same checkout. Serialize overlaps, integrate their evidence and record each phase.
Run 00 before and after. Start with section 8's failing case. Verify every criterion on
the combined tip. Dispatch a fresh, explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row, compatibility, costs and scope.
Return PASS or FAIL with evidence, effects and corrections per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No paid calls, push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-16 · Owner guidance · Require a public guide walkthrough in 02.D.

2026-12-16 · Owner guidance · Compare source callers to both scans before treating
correct grouping as evidence of caller coverage.

2026-12-16 · Owner guidance · Sections 4 and 7 distinguish enclosing methods from
entry handlers and cover service members across the current language adapters.

2026-12-17 · Design review against `fef2aa39` and owner direction on general detection · Section 3
adds the architecture page. Section 4 forbids a list of library methods and separates the two
meanings of function. Section 7 puts function entries into the inventory. Section 8 allows one
look-up for each sink.

2026-12-17 · Review pass 7 · Section 0: 02 is stacked on 01 and retargeted to `stage`
when 01 lands. Section 3 lists `C/wire_native.go` and admits unlisted files by the file-list
rule of the implementation gates.

2026-12-17 · Step 02 design check against `8be1fb68` (step 01 built) · Section 2: the table
and the reference are never null when present, the reference never empty, and a reference
needs its row. Section 3: only `architecture_baseline_test.go` and `shared_helper_test.go`
change; all seven shared code captures and step 01's five setting captures gain the new
fields, while step 01's parity and scope pins stay byte equal; the new fixture folder
`operation-function/`. Section 4 (lead decisions): a callable bound to a member with a fixed
name is named, labelled as written; after review pass 1 of the 02 build, one rule by name
tokens replaces the node-kind lists, and a function expression with its own name is named
wherever it stands; after pass 2, keys follow the same rule, only parameters and body are the
callable's own code, and a PHP property hook is a callable without a name; an unnamed default export is `default`; a PHP method is
`Class::method` without namespace; a returned function gets no reference and the audit
counts it; one rule for every use. 02.4 leaves out work IDs and digest pins when comparing
with a stripped copy. Section 8 takes the look-up by byte offsets.

2026-12-21 · Owner direction, built by [06](06-middleware.md#4-decisions) (06.R) · A callable without a name that a function
returns gets a reference of its own, labelled `function returned by` its nearest labelled factory. The caller audit names it.

2026-12-22 · Built with [07](07-middleware-report.md) (07.15), so that "one card per function" holds for the most common
form of middleware, a function written in the call · Section 0: a use can name a callable without a name. Section 4: such a callable has a
row with its own span and the line label of a function entry, because its operations were
otherwise one card each; the search still stops at it, because its work is not the wrapper's; a returned one whose factory
gives no label has the line label too, because it is as nameless as an argument. Section 6: 02.1 and 02.2 follow. The files
that change are in [section 3 of 07](07-middleware-report.md#3-scope). Finding IDs, problem keys, statuses and request
bodies are byte equal. The notes above keep the words of their date.

2026-12-22 · Built with [07](07-middleware-report.md) (07.16) · Sections 4 and 6 (02.4, 02.7): `parent_id` and `returned`, because a card holds a
function with its callbacks and both readers must cut the same blocks from the saved report. No range or label changes.

2026-12-22 · Review pass 2 of [07](07-middleware-report.md) · Section 4 and 02.7: a function with a name is returned by one strict rule. The rule
before it compared labels and counted one kind of node, and gave a function the routes of a factory that returned another value of that name.
The statement of a binding is read from a table of the grammar, `ReturnGrammar.Binding`. A first draft took any statement that begins or ends
with the binding, which also let a label and the branch of an `if` through.
