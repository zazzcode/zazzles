# 13 · No limit on login attempts

Shared code in Code Scan results · A and B · 2026-12-21. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-login-attempt-limit` to `stage`,
human merge only. **Proposal: it is built when the owner asks for it, and merged only when its
paid check passes.** Lead with bounded contributors, local series log, no tracker.

**Owner, 2026-12-21: built right after 07,** before [10](10-call-options.md),
[12](12-cross-site-change.md) and [11](11-route-checks.md). The number 13 is the step's name. It
does not give its place.

## 0. Capability

### Why we need this

A route that checks a password, a recovery answer or a one-time code should cap the number of
attempts in the application's own code. Without a cap a secret can be guessed without limit.

```js
app.post('/reset', limit({ max: 5 }), resetPassword)   // capped
app.post('/login', login)                              // nothing counts the attempts
```

Today Code Scan has no record for the second line. A penetration test reports it.

**Owner's rule (2026-12-21, binding).** The application's own code should cap login attempts, at
5, 10 or another number, just as it validates its own input. A proxy or a service in front does
not change the finding. The finding is **Poor practice, never a vulnerability**. No answer clears
it because of possible infrastructure outside the code.

### What changes

Go selects the routes that check or set a credential, from facts that are saved today. In a
judged scan each such route gets one request with one closed question.

```text
Does anything in this code limit how many attempts a caller can make on this route?
answer:  limited_by_registered_function | limited_by_option_or_setting | limited_in_the_handler
         | no_limit_seen | not_a_credential_check | cannot_tell
```

`no_limit_seen`, when everything that covers the route was read whole, gives one Poor practice
finding with this text: “No limit on login attempts was found in the scanned code.” Every other
answer gives no finding. An offline scan sends nothing and shows the fact line “checks a
credential; limit on attempts not judged”.

### Review model

One independent pull request against `stage` after [07](07-middleware-report.md) has landed. It
adds a model request, so it is reviewed alone, with its paid check. See
[branch ownership](README.md#pull-requests) for the base, the estimate and the cap.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates), the
[rules for steps 10 to 13](README.md#rules-for-steps-10-to-13) and
[performance](00-performance.md#7-test-strategy).
Prior contracts · [06-middleware](06-middleware.md#2-invariants-and-cross-branch-contract) and
[07-middleware-report](07-middleware-report.md#4-decisions).
Read [requests to the decision model](../../standards/decision-model-requests.md),
[how far to trace](../../standards/tracing.md#how-far-to-trace),
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[how a status is decided](../../architecture/decisions.md), the
[account security guide](../../../docs/scan/analysis/account-security.md) and
[credentials and live model calls](../../../AGENTS.md#credentials-and-live-model-calls).
Check [the index](../../standards/index.yaml) again against section 3 before editing.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold and
strategy. **Every existing model request keeps its exact bytes.** The new request has its own
purpose and is counted apart.

This step is a named exception to [rule 1](README.md#rules-for-every-implementation), as 08 is.
It adds these things and changes no other:

- one request purpose;
- one finding type, missing attempt limit, with findings that are Poor practice;
- one fact line on a credential route.

No account analyzer, none of its records and none of its requests changes. The collector and the
saved rows of [06](06-middleware.md) stay as they are.

**How far to trace (owner's rule, binding).**

1. Start at the dangerous call. When the call itself makes the value safe, stop there.
2. Otherwise trace back only to collect the code between the input and the call. Tracing
   finds the pair and the source for the model. It does not prove in Go that something is safe.
3. The model decides whether that code allows an exploit, with a closed question about the operation.
4. Code that was not read is shown as a limit, and the result is then never Protected.

For this step the rule means: Go finds the credential route and collects what covers it. It never
decides that a limit exists, and never that one is missing.

**A protection holds for its own claim only.** A `limited_…` answer says that attempts are
capped. It does not make the password check sound, and it protects nothing else on the route.

**Never more than Poor practice.** No answer gives Confirmed vulnerability, Review or Protected.

**No word about infrastructure.** The finding text, the fact lines and the question name no
proxy, no gateway and no service in front. There is no answer for “may be limited elsewhere”.
This is the one exception to “what the scan cannot see is said” in the
[rules for steps 10 to 13](README.md#rules-for-steps-10-to-13).

**Warning sign.** When the change needs a list of the ways code can limit attempts, and a review
finds one more way, stop. The question settles it.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests). Paths
are relative to the repository root. `A` means `scan/internal/analysis`, `J` means
`scan/internal/judge`, `R` means `scan/internal/report`. M means modify and N means new. The
[file-list rule](README.md#implementation-gates) admits the tables that every new saved field enters.

| Change | Files | Purpose |
| --- | --- | --- |
| N | `A/{attempt_limit,attempt_limit_test}.go` | The candidate builder: credential routes from saved account facts, and the rows that cover each. |
| N | `J/{attempt_limit,attempt_limit_test}.go` | The request, the answer, its floor and the result. |
| M | `J/{bundle,accounting}.go` | Send and count the new purpose. Existing purposes untouched. |
| N | `scan/internal/guidelines/` entry for the question, with its version | The fixed question text and answer choices. |
| M | `R/{finding_types,finding_types_test}.go` | The finding type missing attempt limit. |
| M | `R/{registrations,registrations_test}.go` | The fact lines and the finding text. |
| N | `scan/cli/attempt_limit_test.go` | Stub journeys, request parity and the fixtures. |
| M | `docs/scan/detection-capabilities.md`, `docs/scan/analysis/{account-security,node-inputs}.md`, `docs/scan/{php-support,python-support,decision-models,findings-schema}.md` | The supported scenario, its limits and what the question costs. |

**Excluded** · No judgment of whether an existing limit is sound: its key and its count belong to
[10](10-call-options.md). No field census for Python. No new collection of registrations. No
status above Poor practice. No change to an account analyzer. No retry or fallback beyond the
existing transport rules. No refresh of published samples.

## 4. Decisions

- **A credential route is found from saved account facts, not from a name.** It is a route whose
  handler, in one statement or query, puts a request value beside a stored field with the census
  role `credential` or `recovery_secret`: it compares them, or it writes the field from the
  request. Why: these facts exist today and come from evidence, such as a setter that stores a
  digest. No route name and no library name is read.

  | Saved fact | Gives |
  | --- | --- |
  | `password_hash_candidate` with the basis `sql_credential_column` or `credential_field` | The query or setter where a request value meets a password field |
  | `account_enumeration_candidate` | A lookup of an account by a request value |
  | `recovery_delivery_candidate` and the role `recovery_secret` | A recovery secret compared with a request value |
  | `account_creation_candidate`, and write records whose security fields hold `credential` | A route that sets a credential |

- **The candidate is the route whose handler holds the statement.** It is found through the
  place of the statement, not through the entry under which the record was saved. Why: a record
  at a model setter can be saved under the entry of another route, and that route checks no
  credential.
- **`sensitive-operation-review` selects nothing.** It is the finding type given to a use whose
  kind has no type of its own. It is not a saved kind and cannot mark a login route.
- **Go does not decide whether a limit exists.** Offline the route shows “checks a credential;
  limit on attempts not judged”. A candidate is a fact, not a finding.
- **One request per candidate.** It carries the route's line and its handler; every registration
  row that covers the route, also those for every route of its object; and the application-wide
  settings that [01](01-app-wide-settings.md) saves, as written. “Covers” means: the function is
  in the route's own lines, or a registration row on the same object has a string literal as
  first argument that is the route's path or a leading part of it.
- **Each covering row is sent as 06 saved it.** That is the whole registration statement as
  written, so a limiter call in that statement is there with its arguments; the import lines of
  the function handed over; and the head and body of a project function that was handed over or
  that returns the handed value (the `handed_to` links of 06, same step bound). Why: the question
  asks only whether a limit is there, and the statement shows that in the common forms.
- **A project name in a limiter's arguments that is defined on other lines is a limit.** The row
  is sent with the limit “argument not resolved”. Why: without [10](10-call-options.md) the
  definition is not attached, and the scan must not read absence from text it did not send.
- **The answers and their results.**

  | Answer | Meaning | Result |
  | --- | --- | --- |
  | `no_limit_seen` | Every covering row and the handler were read and none counts or caps attempts | **Poor practice**, finding type missing attempt limit: “No limit on login attempts was found in the scanned code.” With a covering row that has a limit (`lines_left_out`, `conditional`, `object_unresolved`, argument not resolved): no finding, and the fact line “limit on attempts not established: registrations not read whole” |
  | `limited_by_registered_function`, `limited_by_option_or_setting`, `limited_in_the_handler` | A limit covers the route. The answer names the line | No finding. The row says “limit on attempts seen (model answer)” with the line |
  | `not_a_credential_check` | The handler does not test or set a secret for a caller | No finding |
  | `cannot_tell`, or an answer below the existing confidence floor | | No finding. The fact line says “not decided” |

- **What 10a adds later.** When [10](10-call-options.md) part 10a has landed, the definitions of
  project names in a limiter's arguments and the package version are attached from the 10a row
  of the same call. No question, answer or result of this step changes. Fewer rows carry the
  limit. Part 10b then judges whether a limit that exists is sound. One route never gets both
  findings: 10b owns “the limit is weak”, this step owns “there is none”.
- **Cost is visible.** The run accounting shows the number of these requests apart.

**Limits, stated in the user docs.**

- **Python has no field census yet.** The census exists for JavaScript and PHP. A Python scan
  gives no candidate, and the scan prints that limit. The follow-up is a Feature, “a
  security-field census for Python”, which the lead files when this step is specified for
  building. It is not part of this step.
- A login done wholly inside a package, where the project never touches the credential field,
  gives no candidate.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Paid requests need the owner's word for this check, use `gemini` with `gemini-decision-1` unless
the owner names another, and are counted before they are sent. Only publish a draft with owner
permission. Never merge into integration or force-push.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, the pass rules, the free count, the paid check and its count, local log and final commands |
| Labeller, before any request | A hand label for every candidate route of the check, from the source alone |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Stop for an unresolved decision, a changed
byte in an existing request, a result above Poor practice, a failed pass rule, three consecutive
failures of the same test or contract drift. Record the issue and obtain owner direction.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 13.1 | Candidates are exactly the routes whose handler holds a statement of the table in section 4, on fixtures in JavaScript and PHP, with a positive and a negative each. A record saved under another entry gives no candidate there. Python fixtures give none, and the limit is printed. | `TestAttemptLimitCandidates` |
| 13.2 | With the local stub each answer gives exactly its result of section 4. `no_limit_seen` with a covering row that has a limit gives no finding and the “not established” line. An answer below the floor and a malformed answer count as `cannot_tell`. No answer gives more than Poor practice. | `TestAttemptLimitAnswers` |
| 13.3 | The finding text is the sentence of section 0. The text, the fact lines and the request hold no word about a proxy, a gateway or other infrastructure. | `TestAttemptLimitWords` |
| 13.4 | Every existing request body is byte for byte the pinned one. The new requests are counted under their own purpose. An offline scan differs from its parent only in the fact lines. | `TestAttemptLimitParity` |
| 13.5 | The step builds and passes with no code of 10a present. A fixture whose limiter takes an options object built on other lines gives the limit “argument not resolved”. [10](10-call-options.md#6-acceptance-criteria) lists the same fixture as the row that must lose the limit there. | `TestAttemptLimitWithoutCallOptions` |
| 13.6 | The free count and the paid check of section 7 passed, with their tables and the count of requests in the pull request. | Count and paid check record |
| 13.7 | The held-out result passed under the rule of the held-out check, or the pull request says “held out: failed” or “not held out”. Neither of the two is a pass: acceptance then needs the owner's recorded word. | [Held-out check](00-performance.md#held-out-check) |
| 13.U | [Supported scenarios](../../../docs/scan/detection-capabilities.md#supported-scenarios) gains the row “A login or credential route with no limit on attempts”: Poor practice with a decision model for JavaScript and PHP; offline “saved, not judged”; partial for Python (“no field census yet”) and for a login done wholly inside a package. “Coverage boundaries” loses “rate limits”. | Docs diff in the pull request, [README rule 9](README.md#rules-for-every-implementation) |
| 13.D | A reader knows why the finding is Poor practice, what the scan read and that a limit that was seen protects nothing else. | [User guide walkthrough](README.md#user-guide-walkthrough) |
| 13.P | Requests, added time and added bytes for each timed application recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 13.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

### Count first, at no cost

**The pass rule, written before the count.**

1. The login route of juice-shop is a candidate.
2. At most 15 candidates for one application.
3. No candidate comes from a record's saved entry alone.
4. At most one in five candidates has a covering row with the limit “argument not resolved”.
   Above that, this step waits for 10a.

Then count, on the [15 applications](README.md#rules-for-steps-10-to-13) and from 07's saved
reports: candidates per application, by the fact that made each; juice-shop in a row of its own,
against its 229 routes; and the covering rows that would carry “argument not resolved”.

Estimate from the source read for this plan, to be replaced by the count: about nine candidates
on juice-shop and about four findings, the login route among them. Its four limiters are all
written whole in their statement. The plan did not check whether a saved row of 06 holds the
whole registration statement when it spans several lines. The count checks that first.

### The paid check

Proposed, not requested. It needs the owner's word. `gemini` with `gemini-decision-1`.

**The pass rule, written before any request.**

1. **Labels first.** A labeller writes one of the six answers for every candidate of the check
   from the source, before a request is sent. The labels are not changed afterwards.
2. **Found.** Every route labelled without a limit gets `no_limit_seen`. The login route of
   juice-shop has a Poor practice finding.
3. **No false finding on a limited route.** No route labelled limited gets a finding. The
   controls are four limited routes of juice-shop, a fixture with a counter in the handler and a
   fixture limited by a setting.
4. **Unknown packages.** On fixtures with made-up limiter packages every answer equals its label
   or is `cannot_tell`.
5. **Nothing else moves.** No existing finding, status or request differs from the run without
   the question. No result of this step is above Poor practice.
6. **Cost.** At most 40 requests for the whole check. Report the number sent, the time and the
   share of each scan.

Scope: all candidates of juice-shop, dvwa, vuln-symfony and VCX-nestjs-key, and the fixtures. A
failed point means the step is not merged.

**Generalization test.** The same rule, with no change in Go, gives the same result for these forms.

| Form | JavaScript | Python, after a census | PHP |
| --- | --- | --- | --- |
| Limited by a registered function | A limiter call in the route's lines or on a path prefix | A limit mark on the view | A middleware name with a rate in a route group's list |
| Limited by a setting | An option of the server object | A throttle rate in the settings module | A login-throttling entry in the security settings file |
| Limited in the handler | A counter of failed attempts read and written before the compare | The same | A failed-login count and lock time in the script |
| No limit | The compare alone | The compare alone | The compare alone |

Fixtures are synthetic. Each form uses three providers, one of them a made-up package. Use the
local HTTP stub for every automated test. Pin the request bodies of the parent by use ID before
the first change, as in every step. Use
`go test ./scan/internal/judge ./scan/internal/analysis ./scan/internal/report ./scan/cli -count=1`
for the focused run. Names in section 6 are proposed tests.

## 8. TDD entry point and prescriptive execution sequence

1. Write the free pass rule. Count the candidates. Pin the parent's request bodies.
2. Fail `TestAttemptLimitCandidates` and `TestAttemptLimitParity`.
3. Build the candidates and the fact line. Build the request and the answer with the stub.
4. Add the finding type and the words. Fail and pass `TestAttemptLimitWords`.
5. Write the labels. State the count. With the owner's word, run the paid check once.
6. Update the guides. Run parity, performance, the held-out check and the gates.

## 9. Definition of done

- [ ] The owner asked for this step. The free count and the paid check passed and are recorded.
- [ ] Every section 6 row has passing evidence. Existing request bytes are unchanged.
- [ ] Public guidance ships with this change.
- [ ] Diff, size report and all series gates reviewed. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

- **Where the fact line is saved.** The plan is an additional field that both readers validate
  in this pull request ([rule 2](README.md#rules-for-every-implementation)). When a reader must
  reject a report without it, the saved rule is raised in this pull request, as 10a does. The
  lead decides this at the start of the build and records it.
- **The Python census** is a separate Feature (section 4).

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 13 after each phase. Include the pass rules as written
before the runs, the labels, each count of paid requests, deviations, evidence locations and the
verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 13 in the assigned sibling checkout at its root on report-login-attempt-limit.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/13-login-attempts.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and the owner's request for this
step before editing. Copy "How far to trace" from section 2 into every brief of an agent
that changes or reviews the question. Start with section 8: the free pass rule and the
count. Use the local stub for all tests. Write the labels and the paid pass rule before any
paid request, state the number of requests, and send them only with the owner's word, once,
with gemini and gemini-decision-1. Verify every criterion on the combined tip. Dispatch a
fresh, explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row. Check that no existing request
changed, that no result is above Poor practice, that no text names a proxy or a gateway,
and that no framework or library is named in Go or in the question. Return PASS or FAIL
with evidence per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-21 · Owner direction · New step. A missing limit on login attempts is Poor practice at
most, with its own question. The application's own code should cap attempts, so the finding
names no proxy or gateway. Built right after 07; it needs 06 and 07 only.
