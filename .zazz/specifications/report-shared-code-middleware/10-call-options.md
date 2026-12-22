# 10 · Options of a call

Shared code in Code Scan results · A and B · 2026-12-21. The project owner is the deliverable
owner. One tracked contract in two parts, two future drafts: **10a** from `report-call-options`
to `stage`, and **10b** from `report-call-options-question` to `report-call-options`. Human
merge only. **Proposal: each part is built when the owner asks for it. 10b is merged only when
its paid check passes.** Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

A library can be told to be unsafe, or left unsafe because an option was not given.

```js
tokens.verify(token, key)                       // no list of accepted algorithms
app.use(limit({ key: (req) => req.headers['x-forwarded-for'] }))   // the caller chooses the key
res.cookie('session', value)                    // no flags
```

Today no record exists for a parser told to resolve entities, a token check with no list of
accepted algorithms, a rate limit keyed by a value the caller sends, a cross-origin policy for
every origin, a cookie set without flags, or a constant signing secret. A reader for each
library would be a list that never ends. Go cannot know each library. It can save the call as
written and ask.

This step takes over the part “settings of frameworks no reader knows” of
[09](09-security-headers.md) and widens it to the whole argument list of a call. 09 keeps
headers and deployment.

### What changes

**10a, free.** Go saves one row for a call on a value that is not project code, with its whole
argument list as written. Because the whole list is saved, an option that is absent is visible
as absent. The rows are shown nowhere and change no finding.

**10b, one question.** In a judged scan each saved row gets one request.

```text
Do the arguments of this call, including options that are not given, leave a weakness for requests?
effect:  an_input_can_exploit_it | weak_setting | safe_as_written | not_a_security_setting | cannot_tell
kind:    parser_resolves_external_content | token_accepted_without_fixed_algorithm | limit_keyed_by_caller_value
         | any_origin_allowed | cookie_without_protection_flags | constant_secret | other
```

An input that can exploit the call gives a Confirmed vulnerability when the whole path was
read, otherwise Review. A weak setting gives Poor practice, “in the code that was scanned”.
The safe answers give no finding. An offline scan sends nothing.

### Review model

Two pull requests. 10a follows [rule 1](README.md#rules-for-every-implementation) like
[06](06-middleware.md) and is reviewed as a change of saved data, with both readers. 10b adds a
model request, so it is reviewed alone, with its paid check. See
[branch ownership](README.md#pull-requests) for bases, estimates and caps.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates), the
[rules for steps 10 to 13](README.md#rules-for-steps-10-to-13) and
[performance](00-performance.md#7-test-strategy).
Prior contracts · [06-middleware](06-middleware.md#2-invariants-and-cross-branch-contract),
[07-middleware-report](07-middleware-report.md#4-decisions) and
[13-login-attempts](13-login-attempts.md#4-decisions).
Read [requests to the decision model](../../standards/decision-model-requests.md),
[how far to trace](../../standards/tracing.md#how-far-to-trace),
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[how a status is decided](../../architecture/decisions.md),
[saved results](../../architecture/saved-results.md) and
[credentials and live model calls](../../../AGENTS.md#credentials-and-live-model-calls).
Check [the index](../../standards/index.yaml) again against section 3 before editing.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold and
strategy. **Every existing model request keeps its exact bytes.**

**10a obeys [rule 1](README.md#rules-for-every-implementation).** It adds saved rows under a new
saved rule, with both readers in the same pull request. It sends no request, shows the rows
nowhere and changes no ID, status, request byte or page.

**10b is a named exception to rule 1**, as 08 is. It adds these things and changes no other:

- one request purpose, counted apart;
- findings of its own, with new finding types for the six named kinds.

No existing finding, status or request changes. The Next.js practice observation NX-BP-12 stays
as it is; section 4 says how a response header is not counted twice.

**How far to trace (owner's rule, binding).**

1. Start at the dangerous call. When the call itself makes the value safe, stop there.
2. Otherwise trace back only to collect the code between the input and the call. Tracing
   finds the pair and the source for the model. It does not prove in Go that something is safe.
3. The model decides whether that code allows an exploit, with a closed question about the operation.
4. Code that was not read is shown as a limit, and the result is then never Protected.

For this step the rule means: Go saves the call and its arguments as written. It holds no option
name and never decides that a setting is weak or safe.

**A protection holds for its own claim only.** `safe_as_written` closes only this row's
question. A registered rate limit does not protect a route from anything else. A token check
with a fixed algorithm does not decide whose data a user may read.

**Go names no library, option, header or cookie flag.** Go holds no word such as `cors`,
`algorithms`, `httpOnly` or `csrf`. `kind` is a list of weakness classes, not of libraries.

**Warning sign.** Rows are saved in three places (section 4). A fourth place found in review is
the warning sign: stop and ask whether the question settles it.

## 3. Scope

**Approved shape** · Only this step's two rows of the [slice table](README.md#pull-requests).
Paths are relative to the repository root. `A` means `scan/internal/analysis`, `J` means
`scan/internal/judge`, `R` means `scan/internal/report`, `C` means `agent/internal/codescan`.
M means modify and N means new. The [file-list rule](README.md#implementation-gates) applies.

**10a · about 34 counted files.**

| Change | Files | Purpose |
| --- | --- | --- |
| N | `scan/internal/parse/{call_options,call_options_test}.go` | The neutral part: the three places, the argument text, the definitions of project names, budgets. |
| N | `scan/internal/{langjs,langpy,langphp}/{call_options,call_options_test}.go` | What each language's syntax supplies: the call, its receiver, its arguments and the import lines. |
| M | `scan/internal/parse/assemble.go`, `A/{analysis,report_entries,shared_code,shared_code_check}.go` | Transport, merge, selection and the check of the new rule. |
| N | `A/{call_options,call_options_test}.go`, `C/{wire_call_options,wire_call_options_test}.go` | The row type, its relations and both validators. |
| M | `A/{saved,saved_wire,saved_schema_test}.go`, `C/{wire_scan,wire_report,wire_native,wire_shape_test}.go` | Native presence, reference accounting, schema and independent Agent validation. |
| M | `internal/reportversion/{reportversion,reportversion_test}.go` | The new saved rule and its rescan message. |
| M | `docs/scan/schema/` findings schema, `docs/scan/findings-schema.md`, `.zazz/architecture/saved-results.md` | The new fields and the version condition. |
| N | `scan/cli/call_options_test.go`, `scan/cli/testdata/call-options/` | The fixtures, the listing for the free count and `TestCallOptionsChangeNothingElse`. |
| M | `scan/cli/{shared_code_test,architecture_baseline_test,strategy_test}.go` | Isolate additive bytes and keep old controls. |

**10b · about 24 counted files.**

| Change | Files | Purpose |
| --- | --- | --- |
| N | `J/{call_options,call_options_test}.go` | The request, the answer, its floor and the result. |
| M | `J/{bundle,accounting}.go` | Send and count the new purpose. Existing purposes untouched. |
| N | `scan/internal/guidelines/` entry for the question, with its version | The fixed question text and answer choices. |
| M | `R/{finding_types,finding_types_test,findings,findings_test}.go` | Six finding types and the words of each result. |
| M | `R/{registrations,registrations_test}.go`, `C/{registration_context,registration_context_test}.go` | “options checked (model answer)” and “not decided” on a row, equal in the report and the Agent. |
| M | `A/{call_options,call_options_test}.go`, `C/{wire_call_options,wire_call_options_test}.go` | The saved answer of a row, validated by both readers. |
| N | `scan/cli/call_options_question_test.go` | Stub journeys, request parity and the safe twins. |
| M | `docs/scan/detection-capabilities.md`, `docs/scan/analysis/{configuration,node-inputs}.md`, `docs/scan/{python-support,php-support,interpreting-results,decision-models,findings-schema}.md`, `docs/agent/code-scan-evidence.md` | The two scenarios, one example per language, what an answer means and what it costs. |

**Excluded** · No list of callee names, option names or packages. No new reader for a library. No
change to an existing request or analyzer verdict. No finding in 10a. No header finding for a
deployment: that stays with [09](09-security-headers.md). No key in a file: that is
[issue 426](https://github.com/zazzcode/zazzles/issues/426). No retry or fallback beyond the
existing transport rules. No refresh of published samples.

## 4. Decisions

### 10a · What Go collects

- **One form: a call on a value that is not project code, saved with its whole argument list as
  written.** “Not project code” means an imported name, a value made from one, or the request or
  response object of an HTTP handler. Why: one form needs no list of libraries, and a whole list
  shows what is absent.
- **What a row holds.** The call's line and statement, the import lines of the callee as
  [06](06-middleware.md) attaches them, the text of every argument, and the definitions of
  project names used in the arguments: a constant, an options object built on earlier lines, an
  inline function. A name Go could not resolve is saved as a limit of the row.
- **A row is saved only in one of three places.** Each is a grammar or tracing fact that exists
  today. Why: saving every call on an imported name would be most of a project.

  | Place | Example by kind | From |
  | --- | --- | --- |
  | **P1 · The call makes a registered value.** Its result is handed over in a row of 06, directly or through project functions that return it, followed as 06 follows `handed_to`, with the same step bound | `app.use(limit({ key: fn }))` · `guard = () => checkToken({ secret })`, then `app.get(path, guard())` | Rows of 06 |
  | **P2 · The call receives a value traced from the request,** directly or inside an object built on earlier lines. An existing record at the line stays. The row carries its own claim | `parser.fromString(body, { option })` · `tokens.verify(token, key)` | Existing value tracing, with [issue 328](https://github.com/zazzcode/zazzles/issues/328) |
  | **P3 · The call is on the response object of a handler or registered function, and its first argument is a string literal** | `res.cookie('session', value)` · `response.set_cookie("session", value)` | Kind of entry: HTTP |

- **A call on a project function gives no row.** The package call that it returns gives one.
- **A call inside a string of code is not a call for the grammar.** The visible call is the one
  that runs the string. P2 saves that call with the definitions of its object argument, and the
  model reads the string. The free count checks such a row first.
- **P3 in PHP is decided by the free count.** PHP has no response object, so
  `setcookie(name, value)` is a stretch of P3. Either the PHP reader already knows the call as
  response output, and P3 reads “a language function that sets a response value”, or the PHP
  cell of 10.U is partial. No name is added to decide it.
- **Saved under a new saved rule, with both readers.** The rows are shown nowhere. A report of
  another rule gets the rescan message ([design 2.5](design.md#25-identity-validation-and-compatibility)).
- **What 13 gains.** [13](13-login-attempts.md#4-decisions) attaches the definitions and the
  package version of a limiter call from its 10a row. The fixture of 13.5 loses the limit
  “argument not resolved”.

### 10b · The closed question

- **One request per saved row.** It carries the row; the package name and the version from the
  project's manifest when the import resolves to one; for P2 the code between the input and the
  call, which is the existing collected path; and for P1 the entries behind the registration in
  neutral words, such as “registered for 3 routes” or “for every route on this object”. Why the
  version: a default can differ between versions, and the model must not guess it.
- **The answers and their results.**

  | `effect` | Meaning | Result |
  | --- | --- | --- |
  | `an_input_can_exploit_it` | A request value reaches this call and the arguments let it do harm | **Confirmed vulnerability** when the row is P2 and the path has no limit. With a limit, or for P1 and P3: **Review** |
  | `weak_setting` | The setting is weaker than good practice. No input was shown to exploit it | **Poor practice**, “in the code that was scanned” |
  | `safe_as_written` | The arguments and the defaults of this version are safe | No finding. The row says “options checked (model answer)”. It protects no other claim |
  | `not_a_security_setting` | Compression, a logging format and the like | No finding |
  | `cannot_tell`, an answer below the existing confidence floor, or `other` with no words | A default depends on a version or a value that was not shown | P2: **Review**. P1 and P3: no finding, and the row says “not decided” |

- **`kind` maps a finding to its finding type.** This step adds a type for each of the six named
  kinds. `other` keeps the model's short reason and gives Review at most. `kind` is closed at
  seven. Why: a seventh named kind found in review would be the growing list.
- **A row with an unresolved argument is asked with that limit stated.** It can never be
  `safe_as_written`: Go reads that answer as `cannot_tell`.
- **One claim, one finding.** A secret literal that is an argument of a row belongs here. A key
  in a file belongs to issue 426. A response header that NX-BP-12 already reports gets no second
  finding from a row at the same line. A limit that exists and is weak belongs here; a route
  with no limit belongs to [13](13-login-attempts.md).
- **Cost is visible.** The run accounting shows the number of these requests apart.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
10a sends no request. For 10b, paid requests need the owner's word for this check, use `gemini`
with `gemini-decision-1` unless the owner names another, and are counted before they are sent.
Only publish a draft with owner permission. Never merge into integration or force-push.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, the hand inventory, the pass rules, the free count, the paid check and its count, local log and final commands |
| Inventory writer, before the collector runs | The hand inventory of section 7, from the source alone |
| Labeller, before any request | A hand label of `effect` and `kind` for every row of the paid check, from the source alone |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Stop for an unresolved decision, a changed
byte in an existing request, a fourth place, a name of a library or option in Go, a failed pass
rule, three consecutive failures of the same test or contract drift. Record the issue and
obtain owner direction.

## 6. Acceptance criteria

| ID | Part | Observable result | Verifier |
| --- | --- | --- | --- |
| 10.1 | 10a | Each place has a positive and a negative fixture in JavaScript, Python and PHP. A call on a project function gives no row; the package call it returns gives one. An absent option and a present one give rows that differ only in the argument text. | `TestCallOptionRows` |
| 10.2 | 10a | 10a changes no ID, status, request byte or page. Both readers accept the new rule and reject a broken row. A report of another rule gets the rescan message. | `TestCallOptionsChangeNothingElse`, reader tests |
| 10.3 | 10a | The fixture of [13.5](13-login-attempts.md#6-acceptance-criteria), a limiter with an options object built on other lines, has a row with the definitions attached, and step 13 sends it without the limit “argument not resolved”. | `TestCallOptionsResolveLimiterArguments` |
| 10.4 | 10a | The free count of section 7 passed, with its table in the pull request. | Count record |
| 10.5 | 10b | With the local stub each `effect` gives exactly its result of the table, for P1, P2 and P3. A limit turns Confirmed into Review and forbids `safe_as_written`. `other` gives Review at most. | `TestCallOptionAnswers` |
| 10.6 | 10b | Every existing request body is byte for byte the pinned one. The new purpose is counted apart. An offline scan and a scan with a judge that is not asked equal 10a. | `TestCallOptionQuestionParity` |
| 10.7 | 10b | The request holds the row, the package name and version, the path for P2 and the entries for P1, in three languages, for three providers per form, one of them a made-up package. It names no library and no option outside the source lines. | `TestCallOptionRequest` |
| 10.8 | 10b | A row at a line where NX-BP-12, a finding of issue 426 or a finding of step 13 holds the same claim adds no second finding. | `TestCallOptionOneClaim` |
| 10.9 | 10b | The paid check of section 7 passed, with its count of requests and its table in the pull request. The held-out result is stated as in [08.6](08-registration-question.md#6-acceptance-criteria). | Paid check record, [held-out check](00-performance.md#held-out-check) |
| 10.U | 10b | [Supported scenarios](../../../docs/scan/detection-capabilities.md#supported-scenarios) gains the rows “Options handed to a library call” and “A cookie set by the application”, per language: supported with a decision model, partial offline (“saved, not judged”). “Coverage boundaries” loses XML external entities and token verification. The three language pages show one example each. With 10a alone the JSON reference explains the rows. | Docs diff in the pull request, [README rule 9](README.md#rules-for-every-implementation) |
| 10.D | Both | A reader can tell a saved row from a finding, knows that “options checked” protects nothing else and reads “in the code that was scanned” on a result from absence. | [User guide walkthrough](README.md#user-guide-walkthrough) |
| 10.P | Both | Rows, requests, added time and added bytes for each timed application recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 10.G | Both | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

### Count first, at no cost (10a)

**The pass rule, written before the count.**

1. **Found.** A hand inventory is written first, from the source alone. For juice-shop it lists:
   the parser call at `lib/xml.ts:38` with its option constant at `:35`; the token check behind
   a project function at `lib/insecurity.ts:52` and the direct ones at `:55` and `:189`; the
   rate limit with its key function at `server.ts:371-374`; the cross-origin registrations at
   `:183-184`; the cookie secret at `:317`; the cookie sets at
   `routes/updateUserProfile.ts:42` and `lib/insecurity.ts:192`. Every one has a row. Over all
   applications at least nine of ten inventory rows are found.
2. **Affordable.** The rows of an application are at most 20% of the requests that a judged scan
   of it sends today, and at most 80. Above that, narrow a place by grammar, never by names:
   first P2 to calls with two or more arguments or an object argument.
3. **Cheap to save.** The rows add at most 1% to `findings.json`. No stop of
   [00](00-performance.md) is reached.

Then count on the [15 applications](README.md#rules-for-steps-10-to-13), from 10a's listing on
standard error before any saved field: rows by place; rows per application; rows whose arguments
hold an unresolved name; added scan time and bytes. juice-shop has a row of its own.

Estimate from the source read for this plan, to be replaced by the count: about 40 P1 rows on
juice-shop, 2 to 4 P3 rows, and P2 unknown. P2 is the number that decides. Fewer than 20 rows
for each other application. A failed point stops the step. Report the table to the owner before
changing the plan.

### The paid check (10b)

Proposed, not requested. It needs the owner's word. `gemini` with `gemini-decision-1`.

**The pass rule, written before any request.**

1. **Labels first.** A labeller writes `effect` and `kind` for every row of the check from the
   source, before a request is sent. The labels are not changed afterwards.
2. **Weak rows are found.** Of the rows labelled weak, at least nine of ten get
   `an_input_can_exploit_it` or `weak_setting` with the labelled `kind`. The six juice-shop
   challenges xxeFileDisclosure, xxeDos, deprecatedInterface, jwtUnsigned, jwtForged and
   resetPasswordMorty each have a finding that is not Review.
3. **Few false findings.** Of the rows labelled safe or not a setting, at most one in ten gets a
   finding, and none gets Confirmed.
4. **Safe twins.** Each safe twin in the fixtures, the same call with the safe option given,
   gets `safe_as_written`.
5. **Unknown packages.** On the made-up packages every answer equals its label or is `cannot_tell`.
6. **Nothing else moves.** No existing request, status or finding differs from the run without
   the question.
7. **Cost.** At most 250 requests for the whole check. Report the number sent, the time and the
   share of each scan.

Scope: all rows of juice-shop, vuln-django-play-plus and VCX-nestjs-key, and the fixtures. A
failed point means 10b is not merged. The rows of 10a stay.

**Generalization test.** The same rule, with no change in Go, gives the same result for these forms.

| Kind | JavaScript | Python | PHP |
| --- | --- | --- | --- |
| Parser told to resolve entities, request body in | A parse call with an options object or a flag constant | A parser object made with `resolve_entities=True`, then `fromstring(body)` | `loadXML($body, LIBXML_NOENT)` style flags |
| Token check without a fixed algorithm | `verify(token, key)` with no options | `decode(token, key)` with no `algorithms` argument | A decode call with the key alone |
| Cookie without flags | A response cookie call with name and value only | `set_cookie(name, value)` on the response | `setcookie(name, value)`, see section 4 |
| Any origin, constant secret | A registered factory call with no arguments, or a literal | The same as a registered call, or a settings value handed to a call | The same |

The library names in this table are examples in fixtures. No Go code holds them.

Fixtures are synthetic. Each form uses three providers, one of them a made-up package. Use the
local HTTP stub for every automated test. Pin the request bodies of the parent by use ID before
the first change, as in every step. Use
`go test ./scan/internal/parse ./scan/internal/judge ./scan/internal/analysis ./scan/internal/report ./scan/cli ./agent/internal/codescan -count=1`
for the focused run. Names in section 6 are proposed tests.

## 8. TDD entry point and prescriptive execution sequence

**10a.**

1. Write the hand inventory and the free pass rule. Pin the parent's request bodies.
2. Fail `TestCallOptionRows` and `TestCallOptionsChangeNothingElse`.
3. Build the neutral part and the three language collectors. Print the listing. Run the free
   count and check its pass rule before any saved field.
4. Add the saved rule and both readers. Pass 10.2 and 10.3. Update the JSON reference.

**10b**, on the branch of 10a.

1. Fail `TestCallOptionAnswers` and `TestCallOptionQuestionParity`.
2. Build the request and the answer with the stub. Add the finding types and the words.
3. Write the labels. State the count. With the owner's word, run the paid check once.
4. Update the guides. Run parity, performance, the held-out check and the gates.

## 9. Definition of done

- [ ] The owner asked for the part. For 10a the free count passed. For 10b the paid check passed. Both are recorded.
- [ ] Every section 6 row of the part has passing evidence. Existing request bytes are unchanged.
- [ ] Public guidance ships with the change.
- [ ] Diff, size report and all series gates reviewed. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

- **P2 can be large** in an application that passes request data to many packages. The free
  count decides, and the narrowing by grammar of section 7 is ready.
- **P3 in PHP** is supported or partial by the free count (section 4).
- **A wrong default.** The model can state a default that the installed version does not have.
  The version is sent, and point 3 of the paid pass rule measures it.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 10a or 10b after each phase. Include the hand inventory,
the pass rules as written before the runs, the labels, each count of paid requests, deviations,
evidence locations and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only the named part of 10 in the assigned sibling checkout at its root, 10a on
report-call-options or 10b on report-call-options-question.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/10-call-options.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and the owner's request for this
part before editing. Copy "How far to trace" from section 2 into every brief of an agent
that changes or reviews collection or the question. Start with section 8. For 10a write the
hand inventory and the free pass rule before the collector runs. For 10b use the local stub
for all tests, write the labels and the paid pass rule before any paid request, state the
number of requests, and send them only with the owner's word, once, with gemini and
gemini-decision-1. Verify every criterion on the combined tip. Dispatch a fresh, explicitly
modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row of the part. Check that no existing
request changed, that Go holds no name of a library, option, header or cookie flag, that
rows are saved in three places only, and that safe_as_written protects no other claim.
Return PASS or FAIL with evidence per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-21 · Owner direction · New step in two parts. It takes over “settings of frameworks no
reader knows” from 09 and widens it to the whole argument list of a call. 10a collects and saves
for free. 10b asks one closed question and is a named exception to rule 1.
