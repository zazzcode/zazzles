# 350 L · Logging a whole configured address

Shared code in Code Scan results · A · 2026-12-21. The project owner is the deliverable owner.
One tracked contract, one future draft from `report-log-address` to `stage`, human merge only.
**Proposal: it is built when the owner asks for it.** The owner's choices of 2026-12-21 ([section 10](#10-open-questions))
add one closed model question, a Protected rule for a host-only line and a new strategy. Where sections 0 to 9 say
otherwise, section 10 and the rows L.10 to L.12 govern; the design check of the build session brings sections 3 to 8
in line before the implementer starts. Its paid check runs after [07](07-middleware-report.md).
Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

An address that comes from the environment or the configuration often carries a credential: a token
in the path of a webhook, a key in the query, a user name and a password before the host.

```js
const hook = process.env.HOOK_URL              // https://hooks.example.test/T0/B0/s3cr3t
await axios.post(hook, payload)
console.log('notified ' + hook)                // the whole address is now in the log
```

Code Scan records this line today and leaves it in Review for good. The source cannot say whether
this address holds a secret, so no answer of the model could settle it, and the record is not sent.
A person reads “Configured value reaches a log” and has nothing to do.

**Owner decision (2026-12-21).** Writing the whole value of a configured address to a log is a
**Poor practice**, given by a scanner rule, with the repair “log the host only”. The claim is the
construction: such addresses often carry a credential. It does not claim that a secret was written.

**What was verified for this plan** (2026-12-21, the D2 build, free scans of the 15 applications and
of 25 synthetic routes and files in JavaScript, Python and PHP):

| Question | Result |
| --- | --- |
| How many records change? | 43 records, all in juice-shop, all at one log line in a function that 43 entries reach. The other 14 applications have no log record of a configured value. |
| What do the 43 have today? | Review, “Configured value reaches a log”, not sent: the check `configuredDestinationOnly` settles them with `configured_destination_credential_role_unresolved`. |
| Do all three languages save the facts that the rule needs? | Yes. Each saves the read of the configuration, its use as the destination of a request and what of it reaches the log: the text itself, the host of the address, a fact such as a length, or content after a step that was not read. |
| Is “the text itself” always the whole value? | In Python and PHP, yes: a part of the address is saved as unknown content. In JavaScript, no: a part of a parsed address (`new URL(hook).pathname`) and a cut by position (`hook.slice(0, 12)`) are saved like the whole text. |
| Does a logged value without a known use give a record? | No, in all three languages. A database address that is logged and handed to a driver gives no record today (`LOG-N02`). |
| What happens after the repair? | The line that writes only the host is a Review record in all three languages. A line that writes only a length is Protected. |
| Why does the sample line count as whole? | The value passes a styling call of one package that the JavaScript reader already knows to keep the text. The same call of a package that it does not know gives unknown content, and the record stays in Review. |

### What changes

1. **One saved fact.** A log record of a configured value says when the whole value of an address is
   written, with the read, the log argument and the destination. The fact is shown and not sent.
2. **One scanner rule.** A record with the fact is a Poor practice (section 4, rule L).
3. **JavaScript says when a part was taken,** as Python and PHP already do.
4. **The words and the repair.** Title, summary, advice and one line of the strategy card say “log
   the host only”.

No record is added or removed. No ID, no request and no answer changes. The record type, the
counts, the repair list and the SARIF level of the changed records follow their new status.

### Review model

One independent pull request against `stage`. It needs no paid request, and it is independent of
[350 O](350-outbound-destination.md) and [350 M](350-router-mount-identity.md): O asks about the
record of the outbound call, this step is about the log record beside it, and O.6 holds in either
order. The judged confirmation of the bundle runs once, after [07](07-middleware-report.md), as the
owner decided on 2026-12-21: middleware is completed before any paid run.

A real scan always uses a decision model. A scan without one is a development tool. So this step is
judged by the judged result: the same Poor practice, because these records are not sent.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order) and
[implementation gates](README.md#implementation-gates). Read
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
[how a status is decided](../../architecture/decisions.md#from-the-assessment-to-the-finding),
[repair strategies](../../architecture/decisions.md#repair-strategies),
[the two readers](../../architecture/saved-results.md#the-two-readers),
[configured sources in logs](../../../docs/scan/analysis/sensitive-data-logging.md#configured-sources)
and [the uses that count](../../../docs/scan/detection-capabilities/sensitive-data-logging.md#configured-uses).
Check [the index](../../standards/index.yaml) again against section 3 before editing.

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, each judgment, each fold and each strategy ID on
the same source. **Every model request keeps its exact bytes,** and no record that is not sent today
is sent. The one new saved fact is optional, and both readers validate it in the same pull request
([rule 2](README.md#rules-for-every-implementation)).

**What the rule may give.** Poor practice, and nothing else. (A separate rule, L.10, gives Protected for a line
that writes only the host; that line carries no fact of this kind.)

- **Never Protected.** A record with the fact is never Protected, with or without an answer.
- **Never Vulnerable or Exposed by the rule.** Only a completed assessment that the log policy
  accepts gives a Confirmed data exposure, as today.
- **A fact that is not proved leaves the record as it is.** That is Review today.

**How far to trace (owner's rule, binding).**

1. Start at the dangerous call, here the log call. When the call itself makes the value safe, stop there.
2. Otherwise trace back only to collect the code between the read and the call. Tracing finds the
   pair and the source for the model. It does not prove in Go that something is safe.
3. The model decides whether that code allows an exploit, with a closed question about the operation.
4. Code that was not read is shown as a limit, and the result is then never Protected.

A protection holds for its own claim only. That a line writes only the host says nothing about the
other values of the same line.

**Warning sign.** When the change needs a list of all the ways in which code can take a part of a
text, or of all the calls that open a connection, stop. Whole is what the reader proves from a short
list of steps that keep every character. Everything else is not whole, and the record stays in Review.

## 3. Scope

**Approved shape** · One pull request. Paths are relative to the repository root. M means modify and
N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `scan/internal/parse/configured_logging.go`, with tests | The mark “a part was taken” on a path, and the fact, written once for all languages. |
| M | `scan/internal/langjs/configured_logging.go`, `scan/internal/langjs/flow.go`, with tests | The two JavaScript forms that take a part say so. |
| N | Fixture tests in `scan/internal/langjs`, `scan/internal/langpy`, `scan/internal/langphp` | The rule in each language. Python and PHP: tests only. |
| M | `scan/internal/analysis/` record type, saved wire, `saved.go` | The field, its validation and the practice basis of a configured log record. |
| M | `scan/internal/report/log_findings.go`, `guidance.go`, the HTML and text views, with tests | The rule, its words and the fact on the record. |
| M | `agent/internal/codescan/` reader and `wire_protection.go`, with tests | The second reader validates the field and the practice basis and shows the fact. |
| M | `agent/assets/remediate/references/strategies/keep-secrets-out-of-output.md`, `internal/scanmeaning/testdata/strategy-verdicts.json` | One repair line and one line under “Looks fixed, is not”. One verdict record. |
| M | `docs/scan/detection-capabilities/sensitive-data-logging.md`, `docs/scan/analysis/sensitive-data-logging.md`, `docs/scan/detection-capabilities.md`, `docs/scan/findings-schema.md` and its schema file, `docs/scan/interpreting-results.md` | Row `LOG-R04`, the result table, the Supported scenarios row, the field. |
| M | `.zazz/architecture/decisions.md`, `.zazz/architecture/sensitive-data-logging.md` | The rule in the list of practice rules and beside the send check. |
| M | `.zazz/evaluation/juice-shop-detection-guide.md` | The row for the log line, written by the evaluator, so that the tracked key holds it. |

**Excluded** · No new record: a logged configured value without a known use stays unrecorded. No
new client, driver or logger, and no name of one in new Go code. No new question and no change to
the log questions, the log policy or the send check. No new strategy ID. No change to the rule for
Protected ([open question 2](#10-open-questions)). No change to the record of the outbound call.
No refresh of published samples.

## 4. Decisions

- **Rule L, for every language.** A log record of a configured value is a Poor practice when three
  facts hold for one read of the configuration.
  1. **It is an address.** The same value is the destination of a request that the reader follows,
     or the fixed start of it (`base + '/v1/items'`). This is the saved use `configured_destination`.
     A name such as `HOOK_URL` is no evidence.
  2. **The whole value is written.** The saved path to the log has the content itself (`log_content`),
     and no step on it took a part.
  3. **The log call is verified:** the logger and the call are bound, as the log policy requires.

  *Why:* each of the three is a fact of the source. None needs the configured value, which the scan
  never has.
- **Whole is proved, never assumed.** Between the read and the log argument only these steps keep
  the value whole: a name for it (an assignment, a parameter, a default, a return), text built around
  it (a concatenation, a template, a format argument), and a conversion that keeps every character
  and that the reader already follows as such. The full text of a parsed address counts as whole.

  | The line writes | Saved today | With this step |
  | --- | --- | --- |
  | `'notified ' + hook` | `log_content` | Poor practice |
  | The host, the port or the scheme of the parsed address | `log_url_metadata` | Review, as today |
  | The path, the query or the user part of the parsed address | Unknown content in Python and PHP, `log_content` in JavaScript | Review, as today. JavaScript marks the part. |
  | A cut by position, such as `hook.slice(0, 12)` or `hook[:12]` | The same split | Review, as today. JavaScript marks the part. |
  | `mask(hook)` with a body that was not read, or a call of a package that the reader does not know | Unknown content | Review, as today |
  | `len(hook)`, `hook.length` | `log_non_content` | Protected, as today |

- **JavaScript marks a part and keeps the slot.** A part of a secret is still content for the claim
  about a credential, so the slot stays `log_content` and no request changes. The mark is a flag on
  the path in `parse`. It is set for a part of a parsed address other than its full text, and for the
  three cuts by position of the language's own text type. No package is named.
- **The fact is saved once, in `parse`.** `logged_addresses` on the record lists, for each read, the
  read itself, the log argument and the destination operand. It is written where the paths and the
  uses are joined, so the three languages cannot differ. It is never sent. Both readers refuse a
  fact that is not on a log record, or whose read is not the source of a `log_content` path and of a
  `configured_destination` use of the same record.
  *Why a field and not a gap or a transfer:* both are part of a request. A record with a second use,
  such as a key in a header, is sent, and its bytes must not move.
- **The origin is not established: nothing changes.**
  - The value does not come from a read that the reader follows, such as a table entry or a name set
    at the top of a Python file (`LOG-N07`, `LOG-N08`): no record, as today.
  - The value has no use as a destination, such as a database address handed to a driver: no record,
    as today (`LOG-N02`, [open question 1](#10-open-questions)).
  - One path comes from the configuration and another from a fixed text or the request: the rule
    holds for the configured path. The request path belongs to the other log records and to SSRF.
- **The record is still not sent.** `configuredDestinationOnly` stays. No answer could change the
  result: the policy accepts no exposure for a value whose only use is a destination, Protected
  needs a line without the content, and an answer that the value is ordinary does not remove a
  practice.
- **Rule and answer, for a record that is sent.** A record is sent when the same line also logs a
  value with a credential use, such as a key that is also the `Authorization` header.

  | Assessment | Final result |
  | --- | --- |
  | Not run, or failed | Poor practice |
  | The policy accepts that a credential is written | Confirmed data exposure. One finding. The fact stays on the record, so the repair covers the address too. |
  | The answer says exposed, and the policy does not accept it | Poor practice |
  | The answer says protected or not applicable | Poor practice. The answer speaks about a secret. The rule speaks about the construction. |

  This is the [existing order](../../architecture/decisions.md#from-the-assessment-to-the-finding)
  of a rule and an answer. No policy code changes.
- **The six outcomes.** The rule gives Poor practice. Vulnerable is never given to a log record.
  Exposed comes only from an accepted assessment: the rule that proves a disclosure without an
  answer still excludes every configured record. Review stays for every record without the fact.
  Protected and Not applicable are never given to a record with the fact.
- **The strategy stays `keep-secrets-out-of-output`,** now with the basis `practice_rule` and
  `established`. “Log the host only” is the advice of the record and one line of the card.
  *Why no new ID:* the selection reads the kind, the answers and three closed codes. A new ID needs a
  fourth code, a new card and a new selector row for a repair that is one sentence. IDs are permanent.
- **The words.** Title: “A whole configured address is written to a log”. Summary: “This line writes
  the whole value of a configured address that the same code sends a request to. Such addresses often
  carry a credential: a token in the path or the query, or a user name and a password. Log the host
  only.” Uncertainty: “The scan does not know the configured value. It does not claim that a secret
  was written.” Advice: “Take the host with the address parser of the language and log that.”

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
No paid request. Only publish a draft with owner permission. Never merge into integration or force-push.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, the free comparison, local log and final commands |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |
| Evaluator | The answer-key row. The lead does not read the key as a design input |

Use explicit model labels and report the agent table. Stop for an unresolved decision, a changed
byte in a request, a moved ID, a record that changes and is not in the list of section 7, three
consecutive failures of the same test or contract drift. Record the issue and obtain owner direction.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| L.1 | In JavaScript, Python and PHP a route that sends a request to a configured address and logs the whole value gives one Poor practice with the title of section 4, the fact and the strategy `keep-secrets-out-of-output` with the basis `practice_rule`. Each language has two clients and two loggers that the reader follows today, an address used as the fixed start of a destination, and a read with a default. | `TestLoggedAddressRule` in each language package |
| L.2 | The same routes with a part of the parsed address other than the host, a cut by position and a length keep the status that the parent gives them, and have no fact. The host only is L.10; a helper that was not read is L.11. | `TestLoggedAddressNotWhole` |
| L.3 | A fixed address in the code, an address from the request and a configured value that is only logged give no record of this kind, as on the parent. | `TestLoggedAddressOrigin` |
| L.4 | A record with the fact is never Protected, Vulnerable or Not applicable, for every combination of answers that the log questions allow. It is a Confirmed data exposure exactly when the policy accepts the exposure, and a Poor practice otherwise. | `TestLoggedAddressOutcomes`, a table over the answers |
| L.5 | A record whose only use is a destination is not sent, with the reason it has today. The request of a record with a second use has the bytes of the parent. | `TestLoggedAddressNotSent`, request comparison |
| L.6 | Both readers accept a report with the fact, refuse a fact whose read is not a `log_content` source and a destination of the same record, and refuse a Poor practice on a configured log record without it. | Reader tests in `scan/internal/analysis` and `agent/internal/codescan` |
| L.7 | The JavaScript mark changes no slot: for every fixture the dependencies, the gaps and the request body are those of the parent. | `TestConfiguredPartKeepsSlot` |
| L.8 | On the 15 free applications every entry, use and finding ID and every request body is identical to the parent's. The records whose status differs are the 43 of section 7 and no other, and the pull request lists them. | Free comparison, section 7 |
| L.9 | New Go code names no framework, client, driver or logger. | Review of the diff by the verifier |
| L.10 | Owner, 2026-12-21. In JavaScript, Python and PHP, a line that writes only the host, port or scheme of a configured address, taken through the language's own address parser, whose value has no use but the destination of a followed request, is Protected by a scanner rule, for the claim of that log line only. Any other use of the value, any other part, or code that was not read leaves it as on the parent. | `TestLoggedHostOnlyProtected`, positive and negative fixtures per language |
| L.11 | Owner, 2026-12-21. A configured address that reaches the log through a call that was not read gets one closed question: `whole_address`, `host_only`, `a_part` or `not_shown`. Only `whole_address` gives Poor practice with the fact; every other answer, an unclear answer or none leaves Review with its reason. The answer alone never gives Protected. The request is a new purpose, counted apart; existing requests keep their bytes. The paid check after 07 states its count and labels first. | `TestLoggedAddressUnreadQuestion`, request comparison, paid check table |
| L.12 | Owner, 2026-12-21. A record with the fact carries the new strategy `log-host-only` (“log the host only”): its closed code, card and the Agent's selector row, in both readers, with a selector fixture. `keep-secrets-out-of-output` is no longer given to these records. | `TestStrategyLogHostOnly`, strategy fixture |
| L.D | A reader knows why the line is a Poor practice, that no secret is claimed, and what to change. | [User guide walkthrough](README.md#user-guide-walkthrough) |
| L.U | The [Supported scenarios](../../../docs/scan/detection-capabilities.md) table has the row “a configured address written to a log”, with one cell for each language: supported for the whole value beside a request that the reader follows, partial for a part or an unread helper (Review), not covered for a value without a known use. The [logging guide](../../../docs/scan/analysis/sensitive-data-logging.md) states the rule and its three facts, and row `LOG-R04` of the capability page says what stays in Review. | Docs diff in the pull request, [README rule 9](README.md#rules-for-every-implementation) |
| L.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) |

## 7. Test strategy

**Fixtures are synthetic.** Each language has one small application with one route or file for each
row of the table in section 4. No name of a sample enters a fixture.

**Free measurement, done for this plan.** 15 applications, the D2 build, guarded, one at a time.

| | Before | After |
| --- | --- | --- |
| Log records of a configured value | 43, in one application | 43 |
| Their status | Review | Poor practice |
| Places | One log line | The same line |
| Entries with something to repair at that place | 0 | 43 |
| Requests | 0 of the 43 are sent | The same |
| The other 14 applications | No such record | No change |

The item of that line enters the repair list with 43 entries behind it, so it ranks high among the
Poor practice items. The implementer states the rank before review. Of the synthetic routes, three
change in JavaScript, three in Python and two in PHP: the whole value, the fixed start of a
destination and a read with a default.

**Answer keys.** The evaluator reads them, last.

| Row | Today | With this step |
| --- | --- | --- |
| `LOG-R04` (capability page) | Review | The whole value is a Poor practice and moves to the table of decidable forms. The row stays for a part, an unread helper and the host. |
| `LOG-N02`, `LOG-N07`, `LOG-N08` | No record | No change. They name where the rule cannot see. |
| Private keys of the 12 applications that have one | No row for the changed line, neither as a problem nor as a safe case | One new row for the line. No row marked safe is flagged. |
| A key row for a database address written to a log at startup | Missed | Still missed: no entry reaches it, and the driver call is no known use. |

The reports of earlier runs that say “Review” for the line stay as written: they are records of
their date.

Use `go test ./scan/internal/parse ./scan/internal/langjs ./scan/internal/langpy ./scan/internal/langphp ./scan/internal/analysis ./scan/internal/report ./agent/internal/codescan ./internal/scanmeaning -count=1`
for the focused run. Names in section 6 are proposed tests.

## 8. TDD entry point and prescriptive execution sequence

1. Pin the parent's free outputs and request bodies of the 15 applications and of the fixtures.
2. Write the fixtures. `TestLoggedAddressOrigin` passes on the parent: it pins what is built.
3. Fail `TestConfiguredPartKeepsSlot` and `TestLoggedAddressNotWhole` for JavaScript. Add the mark.
4. Fail `TestLoggedAddressRule`. Add the fact, the wire, the rule and its words.
5. Fail the reader tests. Add the validation and the practice basis to both readers.
6. Add the card lines and the verdict record. Update the guides and the architecture pages.
7. Run the free comparison and the gates. The evaluator adds the key row.

## 9. Definition of done

- [ ] The owner asked for this step.
- [ ] Every section 6 row has passing evidence. No request byte and no ID moved.
- [ ] Public guidance ships with this change.
- [ ] Diff, size report and all series gates reviewed. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

Each is a decision of the owner. The plan above is the first answer in each case, except where it
says otherwise.

1. **What counts as an address: decided** (owner, 2026-12-21): the plan, a request destination only. A model
   question for logged configured values without a known use, such as a database address, is a follow-up
   specification. As first offered: the plan: only a value that is the destination of a request that
   the reader follows. It changes 43 records and sends nothing. A database address is then covered
   only where its use is one that the reader knows, which is nowhere today. Or every logged
   configured value without a known use gets a record and one closed question, “an address, a
   secret or an ordinary value”: this covers a database address with any driver, adds records and
   requests, and is its own specification. A list of driver calls in Go is not offered: the
   [general rule](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)
   excludes it.
2. **The line after the repair: decided** (owner, 2026-12-21): Protected by a scanner rule (L.10). As first offered: a line that writes only the host of such an address is a Review
   record today, in all three languages, and is not sent. The plan leaves that as it is, because the
   other answer changes the rule for Protected in three places. **Recommended:** a scanner rule
   gives Protected when the only use of the value is a destination and the line writes only its
   host, port or scheme through the address parser of the language. The log policy accepts the same
   facts as Protected for a record that is judged. Then the advised repair closes the record. Or
   such a record is sent to the model.
3. **A value that passes a call that was not read: decided** (owner, 2026-12-21): one closed question (L.11). As first offered: the plan: Review, as today. The sample line
   counts as whole only because the reader already knows the styling calls of one package. Or one
   closed question for such a record, “the whole address, only its host, a part, or not shown”,
   where only “the whole address” gives Poor practice. No application of the 15 has such a record.
4. **The strategy: decided** (owner, 2026-12-21): a new strategy, “log the host only” (L.12). As first offered: the plan: the existing ID, with the repair in the advice and on the card. Or a
   new ID for “log the host only”, with a fourth closed code and its own card.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest commits
before resuming. Append under 350 L after each phase: the fixtures, the free counts, the list of
changed records, deviations and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 350 L in the assigned sibling checkout at its root on report-log-address.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/350-log-configured-address.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware series log.
Confirm path, branch, parent, standards, scope and the owner's request before editing. Copy
"How far to trace" and "What the rule may give" from section 2 into every brief of an agent that
changes or reviews log records. Start with section 8: pin the parent, then the fixtures. Send no
paid request. Verify every criterion on the combined tip. Dispatch a fresh, explicitly modelled
verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff, repeat the
focused checks and assess each acceptance row. Check that no request byte and no ID changed, that
no record with the fact is Protected, that the fact is true of the lines it cites and that new Go
code names no framework, client, driver or logger. Return PASS or FAIL with evidence per row.
Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-21 · Owner decision at the 350 checkpoint · New proposal, from open question 4 of
[350 O](350-outbound-destination.md#10-open-questions): a scanner rule gives Poor practice when the
whole value of a configured address is written to a log.
