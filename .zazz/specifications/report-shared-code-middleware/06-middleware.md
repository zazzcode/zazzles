# 06 · Registered functions, collected without framework names

Shared code in Code Scan results · A · 2026-12-17. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-registrations` to `report-packet`,
human merge only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

A function can run for many entries without any of them calling it. The application hands
it to other code, and that code runs it before or after each handler. A problem inside such
a function reaches every one of those entries. Today the report cannot show that.

The earlier plan read these registrations with one adapter for each framework. Each adapter
knew the names of its framework. A framework without an adapter showed nothing.

```python
bus = Pipeline()                    # a framework that no reader knows
bus.before(check_token)             # line 2
bus.route("/orders", list_orders)   # line 3
bus.route("/pay", pay)              # line 4
```

With adapters this needs a new adapter for `Pipeline`. With this step the scanner records,
from the syntax alone: “`check_token` is handed to `bus` at line 2. Two recorded entries are
registered on `bus`: `/orders` and `/pay`. Whether and when it runs is not established.”

### What changes

One collector for JavaScript, TypeScript, Python and PHP records **registrations**. A
registration is a line that hands a function of the project to other code. The collector
names no framework, queue or library. It records three things.

| Fact | Question it answers | Example |
| --- | --- | --- |
| The line | Where is the function handed over, and which function is it? | `bus.before(check_token)` at line 2 |
| The object | On which object is the call made? | `bus` |
| The tie | Which recorded entries does the line share something with? | `/orders` and `/pay` are registered on `bus` |

It does **not** decide whether the function runs, when it runs or what it checks. A
registration is no finding and gives no status. Nothing is shown on a page yet.
[07](07-middleware-report.md) shows the facts. [08](08-registration-question.md) can ask
the decision model the one question that syntax cannot answer.

### Review model

One upper layer. Target the immediate parent while open and `stage` after it lands. The
collector, the saved rule and both readers land together so that no saved field is unread.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for the sequence diagram, bases, estimates and propagation rules. Use `gh-stack` in this lane.
Rebase only unpublished layers. Merge the updated base into published feature branches.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy), [saved results](../../architecture/saved-results.md#the-two-readers)
and [research](research-scan-data.md#7-what-does-the-scanner-collect-without-framework-names).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [05-agent-packet](05-agent-packet.md#2-invariants-and-cross-branch-contract).
Read [the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[tracing](../../standards/tracing.md) and [analyzer tenets](../../standards/analyzers.md#tenets).
Use [registered functions](design.md#24-registered-functions) for the saved shape and
[validation](design.md#25-identity-validation-and-compatibility). The
[original 06c](../scan/remediation-strategies/06-shared-code.md#7-semantics-middleware-definitions-06c)
is historical context only.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
This specification **supersedes section 7 of the original shared-code specification**,
including its deferred 06c references and AC-M1 through AC-M4. Keep implemented 06a and
06b. Rule 2 already carries cards. Rule 3 adds `shared_code.registrations` and
`shared_code.objects`. No new entry, use, problem, status, model evidence, access decision,
stage or SARIF result. A registration never feeds `EntryAccess`, controls, gaps or a request.

**How far to trace (owner's rule, binding).**

1. Start at the dangerous call. When the call itself makes the value safe, stop there.
2. Otherwise trace back only to collect the code between the input and the call. Tracing
   finds the pair and the source for the model. It does not prove in Go that something is safe.
3. The model decides whether that code allows an exploit, with a closed question about the operation.
4. Code that was not read is shown as a limit, and the result is then never Protected.

A protection holds for its own claim only. A function that checks the login does not protect
against SQL injection. For this step the rule means: Go collects lines and ties. It never
concludes that a registered function protects an entry. No status changes because of a row.

**Warning sign.** When a change needs a list of all the ways in which code can register a
function, and a review finds one more way, stop. Section 4 says what to do then.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change only listed paths and their
explicitly scoped fixtures. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| N | `scan/internal/parse/{registrations,registrations_test}.go` | The neutral part: ties, objects, budgets and interning. |
| N | `scan/internal/{langjs,langpy,langphp}/{registrations,registrations_test}.go` | What each language's syntax supplies: the value lines, the receiver, the marks and inline functions. |
| M | `scan/internal/{langjs,langpy,langphp}/function_uses.go` | Give the lines that are already collected for a function, without the start at a dangerous call. |
| M | `A/function_mentions.go` | Find a full name in text for the definitions of this step. |
| N | `A/{registrations,registrations_test}.go`, `C/{wire_registrations,wire_registrations_test}.go` | Rule 3 types, relations and both validators. |
| M | `A/{analysis,report_entries,shared_code,shared_code_check,shared_code_test}.go`, `scan/internal/parse/assemble.go` | Transport, merge, selection and the rule 3 check. |
| M | `A/{saved.go,saved_wire.go,saved_schema_test.go}`, `C/{wire_scan.go,wire_report.go,shared_code.go,wire_shape_test.go}` | Native presence, reference accounting, schema and independent Agent validation. |
| N | `scan/internal/langjs/registrations_readers.go` | Last phase: pass on what the existing Express and Next.js readers already know. |
| M | `scan/internal/langjs/{middleware_context,express_access,router_mounts,next_config}.go` | Expose those existing facts. No new reading rule. |
| M | `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md`, `.zazz/architecture/saved-results.md` | Optional fields, version conditions and legacy examples. |
| N | `scan/cli/registrations_test.go`, `scan/cli/testdata/registrations/` | The blind fixtures, the journeys and the capture. |
| M | `scan/cli/{shared_code_test.go,architecture_baseline_test.go,shared_helper_test.go,strategy_test.go}`, `scan/internal/judge/outbound_components_test.go` | Isolate additive bytes and keep old controls. Only affected captures in `scan/cli/testdata/{shared-code-capture/,strategy-capture/,architecture-baseline.json}` may change. |

**Excluded** · No page, text or packet change. No model request. No new reader for a
framework and no framework name in the new files. No removal of an existing reader. No
inspection of what a function checks. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- **Collect lines, by the grammar of the language.** A line is collected for a function,
  method or class of the project, or for an inline function, in three cases.

  | Case | What the line looks like | Example |
  | --- | --- | --- |
  | Name as a value | The name stands as a value: an argument, a decorator or attribute, an item of a list or object, a base class. Also when the function is called there and its result is the value. | `app.use(requireLogin)`, `@bus.before`, `[AuthGuard]`, `app.use(limit(10))` |
  | Inline function | A function written as an argument of a call. | `app.use((req, res, next) => { … })` |
  | Full name in text | A quoted string, or a line of a file that is no program, spells the full module path or namespaced name of the definition. | `'accounts.middleware.Trace'` in a list |

  The first case is the collection that function entries already use, extended as
  [issue 328](https://github.com/zazzcode/zazzles/issues/328) plans it for methods handed
  through their class or instance. Reuse it. Do not write a second collector. The third
  case looks up dotted and namespaced strings in the table of definitions. A string that
  resolves to no definition of the project is dropped. A plain word search is not used
  here: it gave unrelated lines for 12% of the handlers in one measured application.
- **Tie a line to entries in two ways, and no third.**

  | Tie | Rule | Example |
  | --- | --- | --- |
  | Own lines | The line is the entry's registration, or a mark on its handler or on the handler's class. For a function entry the own lines are its handed-over lines. | `router.get("/orders", requireLogin, list)` ties `requireLogin` to `GET /orders` |
  | Same object | The line is a call on an object, or a mark through it. An entry whose own lines name the same object is tied. | `bus.before(check_token)` and `bus.route("/pay", pay)` share `bus` |

  The object is the receiver of the call when it is a variable, parameter or field of the
  project. When the call is made on an imported name, the object is the name that the result
  is bound to: `server = make_server(interceptors=[audit])` gives `server`. Two names are the
  same object only when the language reader already resolves them to one binding. Otherwise
  they stay two objects and the row carries the limit `object_unresolved`.
- **Record one link between objects.** A line that hands an object with entries to another
  object is saved as `handed_to` on the first one: `app.use("/orders", ordersRouter)`. The
  report can then say “12 entries on `app` and 30 on objects handed to it”. Go does not
  decide that a function on `app` runs for the entries of `ordersRouter`.
- **Save a line only when it can matter.** Save every tied line. Save an untied line only
  when the project never calls the definition and the definition holds no handler of a
  recorded entry. Example · `{ provide: GUARD, useClass: SessionGuard }` names a class that
  no project code constructs. No entry shares its line or object. It is saved as untied.
  A service class that holds a route handler is not saved: it is the entry.
- **Keep budgets and show every cut.** At most 64 saved lines for one definition and 512
  untied rows for one scan, in source order. Each cut is a count on the row or the scan
  (`lines_left_out`, `untied_left_out`). The two numbers are starting values. The free
  measurement of section 7 sets them.
- **Say what was not read.** The closed list of limits is `conditional` (the line stands in
  a branch or loop), `object_unresolved`, `definition_unresolved` (the value is computed or
  comes from a spread), `lines_left_out` and `entries_left_out`. A row with a limit is still
  saved with what is known. Never invent a span.
- **A value from a package is counted, not listed.** `app.use(cors())` hands over no code of
  the project. Each object carries `package_values`, the number of such lines on it, and
  their first eight lines. They get no row of their own and no question.
- **Existing readers add precision through the same fields, last.** The Express and Next.js
  readers already know the order of a chain, which mount covers which route, and the project
  middleware file with its matcher. `registrations_readers.go` passes that on: a `placement`
  with `source: "reader"`, further tied entries, and a row with the site kind `reader` for
  the Next.js project file, which no line hands over. The general collector runs first and
  alone finds every row that a line can show. A test turns the readers off and still finds
  the Express rows, then with `runs` unknown. This phase adds no reading rule. It is the
  green boundary: when the size warning is reached, it becomes its own pull request.
- **When a review finds one more way to register a function, do not add a fourth case.**
  First check whether the line is one of the three cases and a bug hides it. If it is truly
  another way, write it down as a miss with its example in the run log and in the guide.
  The known ones are: a file convention, a class that other code finds by its base class or
  attribute with no line that names it, and a name built at run time. A function entry
  already covers such a function when it holds a dangerous call, and [08](08-registration-question.md)
  asks about it. Anything beyond that is a Feature issue with a measured example.
- **Selection.** `SelectEntries` keeps only present entry IDs on objects and rows. A row that
  loses every tie stays, as untied in this selection, when it would have been saved untied.
  Otherwise it goes. Never move a row to another entry.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Fixture author, before the collector exists | The three blind fixtures of section 7 and their expected rows, from section 0 alone |
| Contributor, if used | One language's `registrations.go` and its test. Return paths, results and risks before integration. |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Serialize overlapping work in this checkout.
Adapt helper names and test mechanics within scope. Stop for an unresolved decision, missing
reference input, unmatched standard, out-of-scope need or diff, three consecutive failures of
the same test, two failed formatting fixes, changed invariant, a failed pass rule of section 7,
a fourth collection case or contract drift. Record the issue. Obtain owner direction and update
the affected section and change log before a material change. A cost signal alone calls for investigation.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 06.1 | The three blind fixtures, with invented interface names, give exactly their expected rows, objects and ties in all three languages. | `TestRegistrationsBlindFixtures` |
| 06.2 | Each collection case and each tie has a positive and a negative example in each language: a called factory, an inline function, a mark through an object, a mark on a handler's class, a full name in a list of strings and in a file that is no program. An equal word that is no full name gives no row. | `TestRegistrationLines`, `TestRegistrationTies` |
| 06.3 | Identical original IDs, statuses, request bytes, access, gaps, stages, evidence and rule 2 card links on the same inputs. | `TestRegistrationsChangeNothingElse` |
| 06.4 | Untied rows appear only for a definition that the project never calls and that holds no entry handler. Budgets cut in source order and every cut is counted. Each limit of the closed list is produced by one fixture. | `TestRegistrationBudgets`, `TestRegistrationLimits` |
| 06.5 | Both readers accept an absent, an empty and a valid rule 3 and reject each mutation of ID, digest, reference, order, duplicate, unknown kind, unknown limit and stray field. Earlier and future rules keep their notices. | `TestSharedCodeRegistrations`, existing `TestReadSharedCode` |
| 06.6 | With the readers of the last phase turned off, the Express fixture keeps every row and tie and loses only `placement`. With them on, order and mount reach equal what the access evidence already records. The Next.js project file gives one row of kind `reader`. No existing stage or access result changes. | `TestRegistrationReaders` |
| 06.7 | The free measurement of section 7 passed before the saved shape was built, and its table is in the pull request. The held-out result is recorded, or the text says “not held out”. | Measurement record and [held-out check](00-performance.md#held-out-check) |
| 06.8 | The new files name no framework, queue or library. | `TestRegistrationCollectorNamesNothing` and review |
| 06.D | A reader of the JSON reference can find the registrations of one function and tell a tie from a call. | [User guide walkthrough](README.md#user-guide-walkthrough) 06 |
| 06.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 06.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

### Measure first, at no cost

**The pass rule, written before any count.** Build the collector only as far as it can list
rows on standard error. No saved field, no reader. Then:

1. **Found.** Every row of the table below has a collected line. Over the whole hand
   inventory of the pinned applications and the three blind fixtures, at least nine of ten
   registrations have one.
2. **True.** Every tie is true as stated: the entry's own line really names that object or
   really holds that function. One false tie fails the rule.
3. **Quiet enough.** At most one saved row in four is a line that a person reading it calls
   “clearly not for requests”, such as a callback of a start call. Count tied and untied rows apart.
4. **Affordable.** No timed application reaches a stop of [00](00-performance.md). The scan
   time and peak memory of each are reported against the base. The saved rows add at most
   1% to `findings.json`.

A failed point stops the step. Report the table to the owner before changing the plan.

**Write the inventory from the source first.** For each pinned application list every line
that registers a function for several entries, by hand, before the collector runs. These
rows are the minimum. They name sample code for the measurement only and enter no rule.

| Application | Must be found | Case and tie |
| --- | --- | --- |
| vulnerable-node | `requireLogin` and `requireApiToken` in the route registrations of `routes/`. The two inline functions on `app` in `server.js`. | Name as a value, own lines. Inline, same object. |
| nodejs-goof | `routes.current_user` on `app` in `app.js` | Name as a value, same object |
| juice-shop | `security.isAuthorized()` on `app` and in route registrations in `server.ts`. Its inline functions on `app`. | Called, same object and own lines. Inline. |
| vulnerable-typescript-app | The two inline functions on `app` in `src/server.ts` | Inline, same object |
| vuln-django-play-plus | The five project names in the `MIDDLEWARE` list of `vuln_django/settings.py` | Full name in text, untied |
| vulnerable-python-app | The function under `@app.errorhandler` in `app.py` | Mark through an object |
| VCX-nestjs-key | `publicScope` and the two inline hooks on `fastify` in `apps/gateway/src/edge/edge.ts`. `SessionGuard`, `AuthGuard` and `RolesGuard` in their provider lists. `LegacyTokenGuard` as a mark on a resolver. `JsonBodyMiddleware` in `consumer.apply(…)`. | Name as a value: untied, untied, own lines, untied |
| oss-oopssec-store | `middleware.ts` | **Expected miss** of the general rule. Found by the existing reader in the last phase. |
| vuln-nextjs | The exported `middleware` in `pages/secure/csp-enabled.js` | **Control.** No tie to any entry. |
| dvwa, vuln-symfony, ThreatByte | No registration found by hand | **Control.** Every row is read and explained. |

The NestJS gateway shows why the count matters. Its hook `publicScope` removes the security
headers and answers any origin. It is handed to the server object once and runs for every
route of the gateway, 140 recorded entries in a free scan of today. No route calls it.

**Blind fixtures.** Three small applications, one for each language, with invented names
such as `bus.before`, `hub.attach` and `Pipeline::guard`. Each has a registration on an
object, one in an entry's own line, a full name in text, a start callback as a control and
two unrelated objects in one file. Their author follows [the held-out check](00-performance.md#held-out-check).

**Other kinds of entry.** A registration can stand before a resolver, a service method or a
queue consumer as well as before a route. `TestRegistrationTies` therefore repeats the two
ties with entries that are not routes. Use the GraphQL and gRPC test applications under
`scan/internal/langjs/testdata/`, which the existing readers already turn into entries, and
add a function to each server object. Add two small GraphQL servers whose library no reader
names, one of them in the style of a schema built from a resolver map and handed to a
request handler. Their resolvers are function entries. The expected result is the same
kind of row as for a route: the function, the object and the entries on that object.

**User guide walkthrough 06.** From the JSON reference, find the registrations of one
function in the capture of 06.1, follow its object to the entries, and explain why a tie is
not a call. Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Start with a small synthetic application and the local stub pattern in `scan/cli/shared_code_test.go`.
Pin a new capture alongside the legacy control. Feed identical bytes to `analysis.ReadSaved`
and the Agent via `scan-inspect`, following `agent/cli/scan_packet_shared_test.go`. Mutate one
relation at a time in an unpaired copy so a manifest digest failure cannot mask a reader bug.
Reuse `TestSavedReportSchema`, `TestManifestClosedShapeAndAppliedScope` and the parity gates.
In `TestRegistrationCollectorNamesNothing` scan the new source files for the names of the
frameworks, queues and libraries that the repository's existing readers and test fixtures
mention. The list lives in the test alone.

**Use and cost** · The JavaScript reader resolves the uses of one function on demand. This
step asks for many functions. Measure the scan time on the application with the most entries
and on a synthetic file with 2,000 registrations on one object. Count lines visited, rows,
objects and saved bytes. Store one roster for each object, never one for each row. Run
[00](00-performance.md#7-test-strategy) before and after. Use
`go test ./scan/internal/parse ./scan/internal/langjs ./scan/internal/langpy ./scan/internal/langphp ./scan/internal/analysis ./scan/cli ./agent/internal/codescan ./agent/cli -count=1`
for the focused run. Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Commit the blind fixtures and their expected rows. Write the hand inventory. Pin the prior binary and reports.
2. Build the three cases and the two ties as far as a listing. Run the free measurement. Stop on a failed point.
3. Add rule 3, the schema and the two independent readers together. Replay mutation and old cases.
4. Add selection, budgets and limits. Run parity on the pinned requests.
5. Last phase: pass on the facts of the existing readers. Check the green boundary and the size.
6. Run the performance checkpoint and the held-out check.

**Starting shapes** · An adapter returns lines with their definition, receiver and marks.
`parse/registrations.go` builds objects and ties and interns rows. Internal names are
adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] The JSON reference ships with this change. The walkthrough in 06.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] The free measurement passed and its table is recorded. Every section 6 row has passing evidence.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

- The two budgets are starting values until the free measurement.
- The held-out application is not pinned. See the [held-out check](00-performance.md#held-out-check).

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 06 after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results, each recorded miss and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 06 in the assigned sibling checkout at its root on report-registrations.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/06-middleware.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and answers before editing.
Use section 5 for halts and assignments. Give explicitly labelled helpers disjoint files
in this same checkout. Copy "How far to trace" from section 2 into every brief of an agent
that changes or reviews the collector. Serialize overlaps and record each phase.
Run 00 before and after. Start with section 8: fixtures, inventory, then the free
measurement with its pass rule. Stop and report when a point of the rule fails.
Verify every criterion on the combined tip. Dispatch a fresh, explicitly modelled verifier
with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row, compatibility, costs and scope.
Look for a framework, queue or library name in the new files and for a list that grew.
Return PASS or FAIL with evidence, effects and corrections per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No paid calls, push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-16 · Owner guidance · Require a public guide walkthrough in 06.D.

2026-12-16 · Bundle review · Test the difference between registration and execution.

2026-12-17 · Owner direction on general detection · Rewritten. One collector for all three
languages replaces the Express and Next.js specific collection and the three adapters of the
former step 07. The page and the packet moved to [07](07-middleware-report.md). The comparison
of neighbors in a folder became the roster of an object.
