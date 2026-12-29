# Scan review finding reduction · Implementation plan

[Initiative](index.md) · [Why](#why-we-need-this) · [Baseline and measure](#the-baseline-and-the-measure) ·
[Deliverables](#the-deliverables) · [Alternative route](#the-alternative-route-contracts-02-03-and-04) ·
[Not built](#not-built-and-why) · [User documentation](#user-documentation) ·
[Shared decisions](#shared-design-and-decisions) · [Checkpoint](#the-checkpoint-of-every-deliverable) ·
[Pull requests](#pull-requests) · [Review record](#review-record) · [Decisions for the owner](#decisions-for-the-owner)

## Why we need this

A person who opens a Code Scan report of Juice Shop sees 311 records in Review and 70 decided ones. Line 40 of
`lib/webhook.ts` writes a whole configured webhook address to the log. It has 43 of the 311, one for each route that
reaches it. The owner decided on 2026-12-21 that this is a Poor practice. The rule is not built, so the line still asks
for a review.

The owner's goal (2026-12-28) is "we need less 'review' and more vulnerable or protected", with every decided record
right. A wrong Protected or a wrong Confirmed vulnerability is worse than a Review.

| Today | After the change | Who benefits |
| --- | --- | --- |
| 12 Review records say that the model found the output safe, beside a saved answer `vulnerable` | The reason names the disagreement | The person who reads the report, and whoever audits a result |
| 2 SQL injections are only a Poor practice, because the scanner no longer sends a definition | They are Vulnerable again | The person who repairs the code |
| 3 log lines write an `Authorization` header and stand in Review | Poor practice | The same |
| 43 records for one logged webhook address stand in Review | Poor practice, with the repair "log the host only" | The same |
| 9 records say "poor practice" in their reason and stand in Review | Poor practice, if the owner agrees | The same |
| Nobody knows how often a held-back answer was right, or whether a check in the code can be judged | Two measurements say it | Whoever decides the next change |

**What the first work gives, and what it does not.** The first five deliverables take verdicts from 787 to 842 records,
but only from 473 to 477 places in the code. All 55 new verdicts are Poor practice, and 43 of them are one line. This
work corrects results. It does not yet make the reports much more decided. That can come only from
[the label study](#a-label-study-then-rules-only-where-it-passes) and [the validation probe](#the-validation-probe), so
both should start early.

## Work bundle

The [initiative index](index.md) names the outcome, the owner and the sources. The order of the work follows two
things only: how many correct verdicts a change gives, and how sure it is.

| Review question | Where to look |
| --- | --- |
| What do we know today? | [The baseline and the measure](#the-baseline-and-the-measure) |
| What is built, and in which order? | [The deliverables](#the-deliverables) |
| What is specified and not recommended? | [The alternative route](#the-alternative-route-contracts-02-03-and-04) |
| How do we know that nothing else moved? | [The checkpoint](#the-checkpoint-of-every-deliverable) |
| What costs money, and is it approved? | [Paid parts](#paid-parts) |
| What does the owner decide? | [Decisions for the owner](#decisions-for-the-owner) |

## The baseline and the measure

**The baseline** is the judged scan of the eight samples of 2026-12-28: scanner Go code equal to `stage` `fb85dfe7b`,
`--judge gemini --judge-model gemini-decision-1`, 1,004 request attempts, no failed assessment. The numbers below were
counted from the raw `findings.json` files of that run. They are outside every worktree, under
`_test-findings/sample-baseline/run-20261228-stage-fb85dfe7b/`.

**This baseline is the only reference.** The saved reports under `docs/samples/` are not. The one of
vuln-django-play-plus was made from a tree that held the sample's own tests: 20 of its 115 judged requests carried lines
from `tests/`, each at least one from the answer key.

**Records and places are always given together.** A place is one kind of record at one source range. One line that 43
routes reach is 43 records and one place. The counts below are written "records (places)".

| Sample | Records | Vulnerable | Exposed | Poor practice | Protected | Not applicable | Verdicts (places) | Review (places) | Decided, of all | Decided, of records with a claim |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| juice-shop | 381 | 51 | 5 | 2 | 5 | 7 | 63 (52) | 311 (184) | 70 (18.4%) | 70 of 193 (36.3%) |
| vuln-nextjs | 447 | 73 | 0 | 2 | 35 | 0 | 110 (90) | 337 (332) | 110 (24.6%) | 110 of 180 (61.1%) |
| oss-oopssec-store | 131 | 23 | 2 | 0 | 0 | 0 | 25 (19) | 106 (78) | 25 (19.1%) | 25 of 35 (71.4%) |
| dvwa | 435 | 275 | 2 | 47 | 41 | 8 | 365 (114) | 62 (22) | 373 (85.7%) | 373 of 435 (85.7%) |
| vuln-symfony | 85 | 54 | 1 | 1 | 11 | 0 | 67 (54) | 18 (18) | 67 (78.8%) | 67 of 85 (78.8%) |
| ThreatByte | 66 | 6 | 0 | 3 | 44 | 0 | 53 (53) | 13 (13) | 53 (80.3%) | 53 of 63 (84.1%) |
| vuln-django-play-plus | 228 | 60 | 0 | 10 | 0 | 0 | 70 (59) | 158 (145) | 70 (30.7%) | 70 of 148 (47.3%) |
| vulnapp-python | 157 | 20 | 0 | 9 | 5 | 0 | 34 (32) | 123 (123) | 34 (21.7%) | 34 of 45 (75.6%) |
| **Total** | **1,930** | **562** | **10** | **74** | **141** | **15** | **787 (473)** | **1,128 (915)** | **802 (41.6%)** | **802 of 1,184 (67.7%)** |

**What holds the 1,128 Review records.** A place can stand in two rows, so the places add up to 917 and not to 915.

| Records (places) | Can Code Scan ask a question? | Sent to the model | Cause | Where in this plan |
| ---: | --- | --- | --- | --- |
| 530 (505) | No | No | A field without a declared field policy (`validation_evidence_missing`) | [Validation probe](#the-validation-probe), at most 131 of them. [05](#05--records-without-a-claim) |
| 135 (135) | No | No | The data of a JSON response (`xss_data_candidate`) | [05](#05--records-without-a-claim) |
| 76 (4) | No | No | An outbound call whose address is saved as a constant or from the environment | [05](#05--records-without-a-claim), [350 O](#350-o--tracked-not-planned) |
| 5 (3) | No, not until 350 O is built | No | An outbound call with a request value in its address, or an address of unknown origin | [350 O](#350-o--tracked-not-planned) |
| 43 (1) | Settled by a rule that is not built | No | One log line of a configured webhook address in Juice Shop | [350 L](#350-l--a-logged-configured-address) |
| 124 (90) | Yes | No | A scanner blocker, for example `$_DVWA` unresolved on 31 SQL records | [Not built](#not-built-and-why) |
| 215 (179) | Yes | Yes | Judged, and neither a problem nor a protection is established | [Label study](#a-label-study-then-rules-only-where-it-passes), [log repair](#the-python-log-repair-and-test-lines-in-a-request), [mass assignment](#mass-assignment-without-a-sensitive-field) |

**The measure has three numbers. All three are reported together, for each sample and for the total.**

1. **Verdicts:** the Vulnerable, Exposed, Poor practice and Protected records, with their places. 787 (473) today.
2. **Decided, of all records:** the share that is not in Review (`needs_review`, `needs_evidence`,
   `supported_potential`). It counts Not applicable as decided. A record without a question counts as **not** decided.
3. **Decided, of the records with a claim:** the second number without the 746 records of the first four rows above,
   for which Code Scan has no question today. This is the split that [05](#05--records-without-a-claim) prints: its rule reads
   only the kind of the record, a named check and the field policy, and no fact about an address. It is higher because it counts fewer records, not because the scan got better.

The base of the third number is 1,184 in this plan. "No question" says nothing about safety: the code at some of the
746 is weak.

**What each deliverable is expected to move.** Each row is counted alone, from today.

| After | Review (places) | Decided, of all | Verdicts (places) | Decided, of 1,184 | The number rests on |
| --- | ---: | ---: | ---: | ---: | --- |
| Today | 1,128 (915) | 802, 41.6% | 787 (473) | 67.7% | Measured, the judged baseline |
| 01 | 1,128 (915) | 802, 41.6% | 787 (473) | 67.7% | Replay of 28 saved answers |
| Issue 896 | 1,128 (915) | 802, 41.6% | 787 (473). Vulnerable 562 → 564, Poor practice 74 → 72 | 67.7% | A judged prototype, reported in the issue |
| Python log repair | 1,125 (912) | 805, 41.7% | 790 (476) | 68.0% | An offline trial. The judged result is unknown |
| 350 L | 1,085 (914) | 845, 43.8% | 830 (474) | 71.4% | The saved facts of the 43 records. Nothing is built |
| Mass assignment | 1,119 (914) | 811, 42.0% | 796 (473) | 68.5% | The saved answers of the 9 records |
| **All five together** | **1,073 (910)** | **857, 44.4%** | **842 (477)** | **72.4%** | The sum of the rows above |

**The scan does not find more because of these rows.** No row adds a record. 43 of the 55 new verdicts are one line of
code. 9 are on a line that already has Vulnerable records, so they add no place. Only the log repair (3 places) and
350 L (1 place) add a place with a verdict, and those places are in the report today, as Review.

The label study, the probe and [05](#05--records-without-a-claim) have no row. The yield of the first two is unknown until it
is measured, and 05 changes no status in the recommended form.

## The deliverables

### Why we need this

The order puts first what gives a correct result with the best evidence. After each step the report is right and
usable, also when the next step is never built.

| Order | Deliverable | Why we need this | What it is | Result after merge | Proof that no real weakness is hidden | What the owner must say |
| ---: | --- | --- | --- | --- | --- | --- |
| 1 | [01 · The reason text](01-render-reason.md) | A record says that the output is safe while its saved answer is `vulnerable` | Contract, ready | 12 reasons name both answers. No status changes | Replay on 28 saved records: 12 texts change, no status | In the [decisions](#decisions-for-the-owner): the start, the scope of 01 |
| 2 | [Issue 896](#issue-896--the-lost-sql-definition) | Two real SQL injections are shown as Poor practice since PR 672 | The issue is the contract | 2 records are Vulnerable again. The number of verdicts stays | The issue's points 6 and 7: judged before and after, and twins in both directions | In the [decisions](#decisions-for-the-owner): the start, the paid twins of point 7, the published samples |
| 3 | [The Python log repair, and test lines in a request](#the-python-log-repair-and-test-lines-in-a-request) | A logged `Authorization` header is only a hint in some functions. Lines of test files reach the model | [Issue 905](https://github.com/zazzcode/zazzles/issues/905) and [issue 906](https://github.com/zazzcode/zazzles/issues/906) are the contracts | 3 records become Poor practice. The 8 function entries of the baseline that show lines of test files lose them | Paired cases: the length of a header, an ordinary header and a body field stay as they are | In the [decisions](#decisions-for-the-owner): the start, the two issues, the published samples |
| 4 | [350 L](#350-l--a-logged-configured-address) | One line has 43 Review records for a decision that was made on 2026-12-21 | Contract, to be brought in line first | 43 records at 1 place become Poor practice | Its rows L.2 to L.4 and L.8: a part, a cut or an unread helper stays as it is, and exactly the 43 move | In the [decisions](#decisions-for-the-owner): the start, the time of L.11 |
| 5 | [Mass assignment](#mass-assignment-without-a-sensitive-field) | 9 records say "poor practice" in their reason and stand in Review | Outline. A short contract after the answer | 9 records at 1 place become Poor practice | The confirmed records keep their status; only the answer `no_sensitive_field` moves | Is it a Poor practice? |
| Beside 1 to 5 | [Label study](#a-label-study-then-rules-only-where-it-passes) and the free count for the probe | Nobody knows which held-back answers were right | Outline, no product code, no request | A count for each group | The labels are filed before the answers are joined | The pass marks |
| 6 | [Validation probe](#the-validation-probe) | Five known weaknesses of Juice Shop have a field record that was never asked | Outline. Waits for the proposal | A measured question, or the end of the idea | The pass rule of the proposal, fixed before the first request | The answer on the proposal, and at most 149 requests |
| 7 | [05 · Records without a claim](#05--records-without-a-claim), small form | Records without a question stand beside real questions, and nothing says so | Contract, reviewed and reworked | Honest words and the measure above. No status changes | No status changes, so nothing leaves Review | The small form, another form, or not at all. Also the changed tests and the published samples ([decisions](#decisions-for-the-owner)) |
| Last | [350 O](#350-o--tracked-not-planned) | Nobody asks who chooses an outbound address | Contract, not buildable as written | Not planned. 0 verdicts by its own table | — | Nothing now |

01, 896, the log repair, 350 L and mass assignment do not need each other. 896 and both drafts of the log repair change
the Python reader. Their drafts started from `stage` independently, so none waits for another. Contracts 02, 03 and 04 are
[not recommended](#the-alternative-route-contracts-02-03-and-04).

### 01 · The reason text

It is small, reviewed and corrected. The rule was tried on the saved answers of all 28 records with such a reason:
12 change (vuln-symfony 8, vuln-django-play-plus 3, vulnapp-python 1), and all 28 stay in Review. It needs no paid scan.

<a id="lost-results"></a>

### Results that differ from the saved reports

18 results of the saved reports (`docs/samples/`, scanner `676776b3d`) are gone or weaker in the baseline. The cause of
each is now known. Only 2 of them were lost by a defect of the scanner.

| Records | Saved → baseline | Cause | What follows |
| ---: | --- | --- | --- |
| 2 | Vulnerable → Poor practice, vuln-django-play-plus, SQL at `reports/views.py:69` and `:92` | Since PR 672 (`94472ba85`) the request holds a slice of the file, and an imported definition is missing from it | [Issue 896](#issue-896--the-lost-sql-definition). A regression |
| 2 | Exposed → Review, vuln-django-play-plus, log at `api/preview/middleware.py:18` and `api/usage.py:12` | No change of the scanner. The saved requests held lines of the sample's answer key. With the same tree both scanners send the same bytes | The old result was no valid measurement. The weakness is real, and [the log repair](#the-python-log-repair-and-test-lines-in-a-request) reads it from the code |
| 14 | Protected → Review, vuln-symfony, XSS | The old credit was given without checking where the field stands in the page | Tracked with [issue 864](https://github.com/zazzcode/zazzles/issues/864), and **not** expected back |

**The 14 are not a gain to count on.** Issue 864 says that on the sample as it is, 0 of 15 escaped fields keep their
credit, because the base template calls an Encore function whose package the project does not declare. Until that is
solved, Review is the right result there.

### Issue 896 · The lost SQL definition

**Why.** `reports/views.py:69` and `:92` put a request value into SQL text. Both statements also hold a constant from
another file. The scanner follows that constant and then leaves its definition out, because it cannot read the value as
text. The model answers `cannot_tell`, and a Vulnerable result became a Poor practice.

**What it is.** [Issue 896](https://github.com/zazzcode/zazzles/issues/896) is the contract: scope, limits and seven
acceptance points. It is built under the [bug process](../../../standards/bug-fixes.md) and only ordered and measured
here. The owner of the code is `scan/internal/langpy`, with one change of file order in `parse.AttachSQLTextSource`.

**Measure.** The number of verdicts stays 787 (473). Vulnerable goes from 562 to 564. The issue reports a judged
prototype: both queries were Confirmed again, with probabilities of 0.86 and 0.91. A third request changed and its
record stayed in Review. No other record moved. That run was not repeated for this plan.

**Proof.** Points 6 and 7 of the issue. Every moved record is listed with its direction, and a lost finding that is not
explained blocks the repair. In twin programs the bound value is never Confirmed, and the value in the text is never
Protected. The change of file order is shared code, so JavaScript and TypeScript are measured too.

**Paid.** The twins of point 7 are at least 4 requests, outside the proposed standing approval ([paid parts](#paid-parts)). The
row **Paid requests** of the [decisions](#decisions-for-the-owner) covers them.

### The Python log repair, and test lines in a request

These are two defects with one issue each: draft A is [issue 905](https://github.com/zazzcode/zazzles/issues/905) and draft B is
[issue 906](https://github.com/zazzcode/zazzles/issues/906). Each issue is the contract, under the
[bug process](../../../standards/bug-fixes.md).

**Draft A · A logged `Authorization` header is only a hint.** `log.info('client %s', header)` writes a credential. The
[logging guide](../../../../docs/scan/analysis/sensitive-data-logging.md) says that HTTP gives this header its meaning.
The Python reader applies that only when it knows the request object. In a function that the project does not call, it
saves a field-name hint, and the record stays in Review.

- **Wanted result:** in the forms that the issue names, an `Authorization` header read from `.headers` is a credential in
  the log record, also when the reader does not know the object.
- **The issue settles** how the reader does this and which forms it covers. No framework is named, and shared code gets
  no language condition.
- **Measure:** an offline trial of one repair moved 3 records at 3 places from Review to Poor practice,
  `api/preview/middleware.py:18` and `:32` and `api/usage.py:12`. No other log record of the sample moved. The model's
  answer to the new requests is unknown. An answer that nobody outside can set the value would return a record to Review.
- **Proof:** the length of the header stays a fact without content, an ordinary header gives no credential claim, and a
  body field named `authorization` stays a hint. The same operation is compared in every language.

**Draft B · Lines of test files reach the model.** When the scanner asks who calls a function, it lists lines that name
it, also from test files. A test can tell the model the answer.

- **In the baseline:** 8 function entries carry such lines: 5 in juice-shop, 2 in vuln-nextjs (`bound` in
  `pages/api/workshop/desk/enter.js` and `unlock.js`) and 1 in oss-oopssec-store. 2 of their records were judged:
  `lib/utils.ts:117`, Vulnerable, and `lib/api.ts:52`, Review.
- **Wanted result:** these 8 entries lose their test lines. Elsewhere, a line of a file that the issue counts as a test is
  not shown either, under one rule for every language. The issue names what the rule does not reach.
- **The issue settles before the build:** which files count as tests (`parse.TestFile` does not know a `tests.py` beside
  the code, the file that Django makes for each app), what happens to a line that a language reader records itself, as
  the Python reader does, and the mechanism with its files and cases.
- **Limits:** no line of another source file or of a configuration file is lost. The code of the entry itself stays in
  its request, also when its file has the name of a test.
- **Controls that do not change:** `lib/mongo.cjs:52` and `components/ApiConsole.js:6` of vuln-nextjs, and the page
  `vulnerabilities/csrf/test_credentials.php` of dvwa, an entry with 5 records, 4 of them judged.
- **Measure:** no verdict is expected to be added. The Vulnerable result at `lib/utils.ts:117` was given with such lines
  in view. If it changes without them, that is a finding about the baseline, and it is explained in the pull request.
- **Evidence from offline trials, not a promise:** a filter in the shared search changed exactly the 8 entries and lost no
  application line. Leaving the test files out of the searched files changed 12 entries and lost application lines.
  Neither trial covers `tests.py` or a line that a reader records.

### 350 L · A logged configured address

**Why.** A configured address often carries a credential in its path or query. On 2026-12-21 the owner decided that
writing the whole address to a log is a **Poor practice, given by a scanner rule**, with the repair "log the host only".
The contract is [350 L](../../report-shared-code-middleware/350-log-configured-address.md). It stays in its own
directory. This plan orders and measures it, and does not ask for its rule again.

**Measure.** Verdicts 787 → 830 records, 473 → 474 places. 43 records, one line of code: the report then shows one more
problem and not 43. All 43 have the saved facts that the rule needs. None is sent to the model.

**It cannot be built as written.** The rule still fits the code at `fb85dfe7b`. Before it starts:

1. Its sections 2 to 4 are brought in line with its rows L.10 to L.12. They still exclude a new strategy, a new question
   and a change to the Protected rule, which the owner decided afterwards.
2. It gets an estimate of its files. It has none of its own. The [first estimate in this
   plan](#pull-requests) is about 46.
3. It says what Java does. A Java log reader exists by now, and the contract names three languages.

Its prerequisite, step 07, is merged (PRs 518 and 591).

**L.11 later.** L.11 adds a question to the model for an address that passes a call that was not read. None of the 15
applications of its measurement had such a record. The recommendation is to build everything else first. This changes the
order inside the owner's decision and not the decision ([the row **350 L without L.11**](#decisions-for-the-owner)).

**Proof.** Its rows L.2 to L.4 and L.8: a part, a cut and an unread helper stay as they are, a record with the fact is
never Protected, and exactly the 43 records move. L.10 gives Protected to a line that writes only the host, so it needs
its negative cases in each language.

### Mass assignment without a sensitive field

**Why.** At `server.ts:529` of Juice Shop the request chooses the property names. For 9 records the model found no
sensitive field. Their reason says "poor practice, not a confirmed privilege defect", and their status is Review. That
is the [documented result](../../../../docs/scan/analysis/mass-assignment.md) today, so this is a decision and not a
repair.

**Measure.** Verdicts 787 → 796 records, and 473 places before and after: the line already has 6 Vulnerable
mass-assignment records.

**Before it starts.** The owner's answer, then a short contract: one policy outcome, its strategy and its guide.

**Proof.** The policy runs again on the saved answers. Only records with `request_chosen` and `no_sensitive_field`, no
adequate restriction and no gap move, and the 7 Vulnerable ones stay.

### A label study, then rules only where it passes

**Why.** The policy holds back 215 judged answers at 179 places. Some were right. Accepting them all was counted before
and gave more wrong findings than right ones ([tried and dropped](../../../learnings/tried-and-dropped.md)). So the
question is asked for one group at a time, on answers that are already saved. This is an outline. It sends no request
and changes no product code, so it runs beside deliverables 1 to 5.

1. Two labelling agents each read the place and the source. **They get only the source export that the baseline
   scanned,** without tests, documentation and key. The full tree of vuln-django-play-plus at its pin holds an answer
   key. They do not see the report or the answers. Each says weak, safe or cannot be decided, with the deciding lines.
2. A place where they differ is left out and counted. The labels are filed. Only then are they joined with the answers.
3. Each group (a kind of operation and the saved reason of the policy) gets its count.

**Only five groups are large enough,** with 8 places or more. Every other group stays unmeasured.

| Group | Records (places) | Samples | A rule could |
| --- | ---: | --- | --- |
| NoSQL: the answer "only a value" is below the floor | 29 (28) | vuln-nextjs only | Protect |
| XSS: the model says that the page makes the value safe, not verified | 26 (24) | vuln-symfony 15, vuln-django-play-plus 9, vulnapp-python 2. The 15 are the fields of [issue 864](https://github.com/zazzcode/zazzles/issues/864) | Protect |
| NoSQL: the protection rests on code that the scanner did not follow | 24 (23) | vuln-nextjs only | Protect |
| Path traversal: the answers contradict the scanner's facts | 16 (15) | 7 samples. It holds several blockers, so the study splits it, and a part can fall under 8 | Confirm, the only one |
| SQL: the protection rests on code that the scanner did not follow | 15 (12) | vuln-django-play-plus, dvwa, juice-shop | Protect |

**The pass mark is fixed before the first label.** Proposed, for the owner to confirm:

| A rule that | Passes when |
| --- | --- |
| Confirms | The group has at least 8 labelled places, at least 60% of the weak ones would be Confirmed, and no safe one. Then at most one safe program of 20 new weak and safe pairs is Confirmed |
| Protects | The group has at least 8 labelled places, and no weak one would be Protected, in the group or in the new pairs. 0 of 20 still allows an error rate near 14%, so 60 pairs are the stricter choice |

A group from one sample passes only with new pairs of other shapes. A group that passes gets a contract for that one
rule. A group that does not is written down as tried and dropped.

### The validation probe

**Why.** This is the place where a larger gain can come from. [Issue 429](https://github.com/zazzcode/zazzles/issues/429)
names five Juice Shop weaknesses, such as a role upgrade that an unknown payment mode gets without paying. For each of
the five a field record stands at the right place, in Review, and it was never asked. In total 131 of the 530 field
records are tested by the handler itself (a text estimate). There the code states its own rule, so a question about it
can be decided.

The probe belongs to the proposal `.zazz/proposals/input-validation-without-field-policy.md` (unmerged, no PR yet, not
finished). It has two steps:

1. **A free count,** which replaces the text estimate and fixes the number of requests. It can run now.
2. **One closed question on at most 149 requests:** does a value that fails the code's own test still reach the use?
   About 129 distinct reads and 20 small programs with the five shapes of issue 429. Labels and the pass rule are fixed
   before the first request.

The question of issue 429 as written, whether a value that nobody intended changes stored state, waits for the result.
Until the probe passes, no answer gives Protected. The yield is unknown.

### 05 · Records without a claim

**Why.** For 746 records at 647 places Code Scan has no question today: 530 fields without a declared policy, 135 JSON
data and 81 outbound calls. They stand beside the 382 records at 268 places that carry a question, and nothing in the
report says so. Some of their saved sentences are false, for example that no request value reaches an address.

**Recommended: the small form, which is what the [contract](05-observed-records.md) now specifies.** Every such record
stays in Review. Its title and summary say that there is no claim to assess, what was read and what was not judged. For
JSON data and an outbound call they also say where a claim would come from. The page, the text report and the
console print the split of Review into records and places with and without a claim, records with a claim come first in an
entry, and a filter that is off on load can hide the others.

No status, id, saved key, version or request changes. The saved title and summary of the 746 records do change. On 3 of
them, the outbound calls with a constant address, one sentence of `blocking_evidence` changes too. The SARIF messages and
the Agent's prose follow. One pull request, about 33 counted files and about 30 regenerated fixtures. A throwaway
build changed exactly 746 findings, in those texts only. The proposal on field validation asks for nearly the same.

**Why the full form is not recommended.** In the full form 741 records leave Review and get a seventh result, Observed.
Five outbound calls that a request may reach stay. The [contract](05-observed-records.md) specified it, and
[an independent review](#review-record) found:

- **It gives no verdict,** and costs about 100 files in two pull requests. Verdicts stay 787 (473), the decided share
  stays 41.6%, and 387 records at 271 places would be left in Review.
- **It takes away the only trace.** For 314 of the 530 field records no other record with a claim exists on the same
  read. Among them are all 11 at the places that issue 429 names.
- **Its outbound rule ignores facts that the record saves.** In small programs a request could choose the address, the
  record named the request value, and the rule still took it out of Review.
- 156 entries would keep only Observed records and so look finished.

**A narrowed form stays possible.** It moves only the 135 JSON records and the 216 fields whose read has another record
with a claim: 351 records, or 425 with 74 outbound calls under a stricter rule and after a reader defect is repaired. It still gives no verdict and still changes the six
columns of [issue 350](https://github.com/zazzcode/zazzles/issues/350) to seven, which the owner decided. The contract
describes it as an option in one section. A yes to it needs the contract reworked and reviewed again.

### 350 O · Tracked, not planned

[350 O](../../report-shared-code-middleware/350-outbound-destination.md) asks the model who chooses the address of an
outbound call. The owner settled its design on 2026-12-21, and it is built when the owner asks for it. This plan changes
none of it. It stands last because:

- By its own table it gives only Not applicable or Review. It adds 0 verdicts. Its second slice, which could confirm,
  is a later step of its own.
- It cannot be built as written. A Java outbound reader arrived on 2026-12-26, and the contract names no Java file,
  fixture or reader check. Its counts (90 records at 15 places in 15 applications) are of another sample set. The
  baseline has 81 records at 7 places.
- The line that lets a request redirect the call can be in another route and not in the request. A wrong `no_input` would
  hide an SSRF, so its paid check has to test that.

## The alternative route: contracts 02, 03 and 04

### Why it exists

These three contracts were the first plan. They **prove** that a record is harmless and show it as Not applicable, or
drop it. Each was reviewed by an independent agent and corrected by a third one. **None is ready to build:** each still
needs a fresh adversarial review of its corrected proof. **None adds a verdict,** and none is recommended.

| Contract | Records (places) that leave Review | What it takes | What stays |
| --- | --- | --- | --- |
| [02 · An outbound call to a fixed address](02-fixed-outbound-destination.md) → Not applicable | 75 of 81 (3): juice-shop 72, oss-oopssec-store 3 | About 600 lines of proof, about 24 files. The global `fetch` only | 6 outbound records, and every Axios and Node `http` call |
| [03 · A JSON response](03-json-response.md) → Not applicable | 129 of 135 (129): vuln-nextjs 110, juice-shop 19. A smaller form: only the 110 | About 800 lines of reader, 27 files. 02 is merged first | 6 juice-shop records |
| [04 · A parameter that the framework fills](04-framework-parameters.md) → no record | 17 of 59, all in vulnapp-python, with its recommended answers | 11 files, the Python reader only | 42 records whose provider gets the request, or whose file the reader does not trust |

| After | Records | Review | Decided, of all | Verdicts (places) |
| --- | ---: | ---: | ---: | ---: |
| 02 | 1,930 | 1,053 | 45.4% | 787 (473) |
| 02 and the smaller form of 03 | 1,930 | 943 | 51.1% | 787 (473) |
| 02 and 03 | 1,930 | 924 | 52.1% | 787 (473) |
| 02, 03 and 04 | 1,913 | 907 | 52.6% | 787 (473) |

**Why it is not recommended.** The decided share rises only because labels move. The scanner reports an address as
fixed, or a response as JSON, in forms where that is false. So each contract needs a positive proof, and each review
found forms that the proof settled wrongly. A mistake hides a real SSRF or XSS, and no report shows it. That is a
[sign of a fragile design](../../../standards/design-principles.md#4-nothing-fragile). 02 and 03 each have a stop rule:
one more class of wrongly settled code ends the slice. What each rule must not settle is in its contract.

04 could stand alone as a small correction, or wait for [Declared Facts](#how-it-relates-to-other-work).

### Two defects that this work found

They exist today, whichever route is chosen. Each is to be filed as an issue of its own. Until they are repaired, the
scanner misses these weaknesses. How many real applications have them is unknown; no baseline record is known to.

| Defect | Where it is described |
| --- | --- |
| **A request chooses an outbound address, the scanner records it as fixed, and there is no SSRF claim.** Examples: an options object spread from the request, a `baseURL` option, a request value written to `process.env`, a loop variable with the name of a constant | [02, the origin alone is not enough](02-fixed-outbound-destination.md#the-origin-alone-is-not-enough) |
| **The saved JSON content type is a constant, not a fact.** JSON that a handler sends as HTML is saved as `application/json` and gets no XSS claim. `NextResponse.json` with an HTML content type gives no record at all | [03, what the record is today](03-json-response.md#what-the-record-is-today) and its open question 4 |

These are missed Vulnerable results, so they serve the goal. They do not move the measure on the eight samples. The two
other defects that this work found are [drafts A and B](#the-python-log-repair-and-test-lines-in-a-request).

## Not built, and why

| Idea | Records | Why not |
| --- | ---: | --- |
| Ask the model whether a response is a page or data | 135 | The XSS claim is on the browser output, which is judged. It would cost up to 135 requests, 13% more, for a label |
| Ask the model whether the request fills a parameter | 59 | No verdict is possible, and a wrong "no" removes a real field |
| Ask the model about the 43 log lines | 43 | Whether the address holds a secret is decided by the deployment, not by the code. A question about whole log lines was [tested and not built](../../../learnings/detection-generalization/log-line-question.md). The rule of [350 L](#350-l--a-logged-configured-address) needs no such answer |
| Lower the 0.95 floor for a Protected NoSQL answer | 29 | No label says that the answers below it are right. One of them, at 0.919, passes a request value that no line seems to convert. Only the [label study](#a-label-study-then-rules-only-where-it-passes) can change the floor |
| Resolve `$_DVWA` | 31 | The sample ships only `config.inc.php.dist` and not the `config.inc.php` that sets it. The deciding code is not in the source, so Review is right |
| Send the held-back records in bulk | 124 | Measured in [issue 291](https://github.com/zazzcode/zazzles/issues/291): 13 of 34 weak records Confirmed, and 13 of 88 safe ones. What is left are small groups with different blockers |

Three redirects whose start is fixed looked like a near case. Review is their
[documented result](../../../../docs/scan/analysis/open-redirect.md), and their group is too small for the study.

## User documentation

| Slice | Guide | What must be true after the slice |
| --- | --- | --- |
| 01 | None. The text is in the record | — |
| Issue 896 | None. No described behavior changes | — |
| Log repair, draft A | [Logging analysis](../../../../docs/scan/analysis/sensitive-data-logging.md) and [logging coverage](../../../../docs/scan/detection-capabilities/sensitive-data-logging.md), if a sentence there becomes wrong | In the forms that the issue names, a header read from an unknown request object counts as the guide already says |
| Draft B | None for the behavior. The [sample's README](../../../../docs/samples/vuln-django-play-plus/README.md) is [a decision of its own](#decisions-for-the-owner) | — |
| 350 L | The five guides of its section 3: [logging coverage](../../../../docs/scan/detection-capabilities/sensitive-data-logging.md), [logging analysis](../../../../docs/scan/analysis/sensitive-data-logging.md), [detection capabilities](../../../../docs/scan/detection-capabilities.md), [findings schema](../../../../docs/scan/findings-schema.md), [interpreting results](../../../../docs/scan/interpreting-results.md) | Why the line is a Poor practice, that no secret is claimed, and what to change |
| Mass assignment | [Mass assignment](../../../../docs/scan/analysis/mass-assignment.md) | The guide gives the new outcome and its condition |
| 05 | See the [contract](05-observed-records.md); at least [interpreting results](../../../../docs/scan/interpreting-results.md) | A reader knows which records have no question, that this says nothing about safety, and how the measure counts them |
| 02, 03, 04, only if chosen | The guides that each contract lists | Which records left Review, on what proof, and what was not assessed |

The published sample reports under `docs/samples/` are from scanner `676776b3d`. Refreshing them is a separate step and
needs [the owner's approval](#decisions-for-the-owner).

## Shared design and decisions

### Not applicable by a scanner rule

**This is the shared design of the [alternative route](#the-alternative-route-contracts-02-03-and-04).** No recommended
deliverable uses it.

02 and 03 use the existing status `not_applicable`: "the evidence shows that the claim does not apply here". The word,
the column and the counts exist in every view. What is new is that a scanner rule gives this status to a record that was
never judged. The one precedent is `analysis.StoredDocumentOnly`.

- **No `finding_status` is written into an assessment that never ran.** The status comes from the saved facts, offline
  and judged. The precedent does write the word. Copying that would let a report without the proof pass.
- **Both readers prove the basis on every report, offline and judged,** the scanner's and the remediation Agent's. They
  refuse a Not applicable record without the proof, and refuse a `finding_status` on such a record.
- Each rule is one function in `scan/internal/analysis/claim_applicability.go`, which exists already. The send gate, the
  assessment, the finding and the scanner's reader call it. The Agent has its own copy, because it shares no report type.
- **02 owns the shared part:** the general form in `claim_applicability.go`, `analysis.NotApplicableByRule` and the
  readers' acceptance of a rule. 03 adds its function and keeps 02's tests. If 02 is dropped, 03 takes the shared part
  over.
- **An older scanner or Agent refuses the whole new report, not one record.** So both ship together, and the release
  notes say so.

### A scanner fact decides, never a name

Each rule reads a typed fact that a language package records. Shared code never asks which language or library it is.
Where a language package must read a new form, the contract names the form and justifies it under
[design principle 2](../../../standards/design-principles.md#2-one-rule-for-every-programming-language).

### A record says what was not assessed

A text on a record without a verdict has two parts: the fact that was read, and what the scanner did not look at. It
must be true for a reader who sees only that record, and it never calls the code safe.

### The checkpoint of every deliverable

Each behavior change ends with this check, on the sample sources **at the baseline pins**, as the export that the
baseline scanned. The reference is the baseline of 2026-12-28 and never `docs/samples/`.

**First, compare all requests offline** (free). Scan the eight samples with the binary of the base and of the branch, and
compare the request digests. The answer chooses the form of steps 1 to 3.

| Step | Form 1: no request changes (01, 350 L, mass assignment, 05, 02 to 04) | Form 2: requests change, on purpose or as a result (issue 896, drafts A and B) |
| --- | --- | --- |
| **1. Match the records** | By record id | By id. When an id changed, by kind, place and entry. A record without a partner is listed and explained |
| **2. Only the listed records move** | The contract holds the expected records for each sample. Another record that moves stops the deliverable | The contract or issue holds the expected records. **Every changed request is listed before the judged run,** by sample and with its cause, and a person reads each. A changed request without a cause stops the deliverable |
| **3. The rest is equal** | Every other record is equal field by field, and so is every request digest | Every record whose request did not change is equal field by field, apart from the order of the list. For a changed record, only the fields that the contract or issue names may differ |

No form loses a record, except the listed class of 04. Steps 1 to 3 are offline, and an offline scan has no judged
verdicts. They show that the policy gets the same input, or exactly which input is new.

4. **A person reads the moved records.** The lead lists each distinct source line that moved. The owner, or an evaluator
   who did not build the rule, answers one question for each: is the new status or text true of this line? One line that
   is wrong, or that the reader cannot confirm, stops the deliverable. For a large class the contract says how the lines
   are grouped.
5. **Judged results.**
   - **Form 1: replay.** The policy runs again on the saved answers of the baseline. This costs nothing. A judged scan is
     added only when the contract asks for it.
   - **Form 2: a judged scan** with `gemini-decision-1`, for each change on its own, on every sample with a changed
     request. A lost verdict that is not explained stops the deliverable.
   - A record whose request did not change and whose answer did is the model's variation. It is shown and is no result of
     this work.
   - Same request, same answers, other status, outside the listed class: a defect. It stops the deliverable.
   - Report the three numbers of [the measure](#the-baseline-and-the-measure), records and places.
6. **Other applications** (free): scan `capital`, `vulnerable-typescript-app` and `nodejs-goof` offline, before and
   after. Report every moved record apart, and a person reads each. A rule that was tested only on the samples it was
   written for is fragile.
7. **No known weakness is lost from view.** An evaluator who built nothing checks that no record that left Review
   without a problem verdict is the only record of a known weakness, and reports a count only. The builder opens no
   answer key.

**01 and the small form of 05** change only texts and counts. They need the offline comparison, the replay and step 4.

Steps 4 and 7 are the short form of the checks A2 and A4 of the Declared Facts baseline contract,
`.zazz/specifications/initiatives/scan-declared-facts/09-findings-baseline.md` (merged in
[PR #894](https://github.com/zazzcode/zazzles/pull/894)). The contract is on `stage`. Its `compare` tool,
`.zazz/evaluation/declared-facts-census.py`, is not there yet. When it is, this checkpoint can use the tool. Its whole
protocol then applies.

### Paid parts

The implementer makes no paid call. The lead runs the judged step. The sizes follow from the request attempts of the
baseline.

**Proposed standing approval, not answered by the owner on record:** one judged checkpoint for each built deliverable of
this plan, with `gemini-decision-1`, on the samples whose requests change. Until it is answered, each judged
checkpoint needs the owner's word. Any other model needs the owner in every case. This scope was put to the owner as
[a question](https://github.com/zazzcode/zazzles/pull/901#issuecomment-8172600819), and the
[execution standard](../../../standards/agent-execution.md#credentials-and-live-model-calls) has a narrower rule: one
judged scan when the owner asks for a live sample check.

| Checkpoint | Samples | Requests |
| --- | --- | ---: |
| 01, 350 L without L.11, mass assignment, 05 in the small form | None. Replay | 0 |
| Issue 896 | vuln-django-play-plus 126, and every other sample whose request changes | 126 or more |
| Log repair, draft A | vuln-django-play-plus 126, and every other sample whose request changes | 126 or more |
| Draft B | juice-shop 96, oss-oopssec-store 30, and every other sample whose request changes | 126 or more |
| 02 · 03 · 04, only if chosen | juice-shop and oss-oopssec-store · vuln-nextjs and juice-shop · vulnapp-python | 126 · 264 · 45 |

**Outside the proposed standing approval.** Each needs the owner's word. The row **Paid requests** of the
[decisions](#decisions-for-the-owner) says which have it.

| Part | Size |
| --- | --- |
| Twin programs of issue 896 (its point 7) | At least 4 requests: two forms, each bound and in the text. The lead states the number first |
| Validation probe | At most 149 |
| Pairs for each group of the label study that passes | At most 40 for 20 pairs, 120 for 60 pairs |
| The check of L.11 in 350 L | Not stated yet. Its contract asks for the count first |
| The check of 350 O | At most 60, by its contract. Not planned |
| The refresh of the published sample reports | Not counted yet. The baseline of the eight samples took 1,004 request attempts |

### How it relates to other work

| Work | Relation |
| --- | --- |
| [350 L](../../report-shared-code-middleware/350-log-configured-address.md) and [350 O](../../report-shared-code-middleware/350-outbound-destination.md) | Contracts of the owner's decisions of 2026-12-21, in their own directory. This plan [orders the first](#350-l--a-logged-configured-address) and [tracks the second](#350-o--tracked-not-planned) |
| Declared Facts (its plan and first contracts are on `stage`, [PR #894](https://github.com/zazzcode/zazzles/pull/894)) | Another mechanism on the same baseline. It owns the question which marker hands a parameter to a provider, which 04 answers for one framework. Edits to the same language reader go one after the other |
| The proposal on input validation without a field policy (`.zazz/proposals/input-validation-without-field-policy.md`, unmerged, no PR yet, not finished) | It classes all 530 field records. It proposes to show them apart with the status unchanged, which is the small form of 05 for these records. It counts all 59 injected parameters as removable; contract 04 found that 42 must stay. The probe is its next step |
| [Issue 330](https://github.com/zazzcode/zazzles/issues/330), one record per sink and source | It would join the 72 outbound and the 43 log records of Juice Shop. Not done here. Places show today what it would show |
| [Issue 429](https://github.com/zazzcode/zazzles/issues/429), a question about field validation | The source of the five known weaknesses. The proposal narrows it to the code's own tests first |
| [Issue 864](https://github.com/zazzcode/zazzles/issues/864), declared scalar types in Twig | Owns the 14 results of vuln-symfony, [not expected back](#results-that-differ-from-the-saved-reports) |

## Pull requests

Each slice is one branch and one draft pull request, with its contract beside the code or its issue linked. They are
built one after the other in the assigned worktree `scan-issues-350-429`. The plan and the contracts are one
documentation pull request. **01 is stacked on it:** its base is the branch `scan-issues-350-429`, and it is compared and
counted against that branch. It cannot merge before the plan. When the plan is merged, the base of 01 becomes `stage`.
**Issue 896 and drafts A and B do not wait for the plan:** each targets `stage` on its own, and their drafts were opened
before the plan was merged. Every slice after them starts from the current `stage` after the plan is merged. The
[initiative index](index.md#specifications) has the pull request and the state of each.

| Slice | Branch | Base | Estimated counted files | Prerequisites | Boundary check | State of `stage` after merge |
| --- | --- | --- | ---: | --- | --- | --- |
| Plan and contracts | `scan-issues-350-429` | `stage` | 8 | The owner agrees to the plan | Links and `doc-check` pass | Nothing behaves differently |
| 01 | `review-reduction-01-render-reason` | `scan-issues-350-429`, then `stage` | 5 | The plan is merged first | 12 records name the disagreement; no status differs | Reasons are consistent |
| Issue 896 | `fix-896-python-sql-definition-source` | `stage` | About 9 | The [owner's answers](#decisions-for-the-owner) on the paid twins and the published samples | The issue's seven points | Two SQL injections are Vulnerable again |
| Log repair, draft A | `fix-905-python-log-header-credential` | `stage` | About 10 | [Issue 905](https://github.com/zazzcode/zazzles/issues/905). The [owner's answer](#decisions-for-the-owner) on the published samples | 3 records are Poor practice; the paired cases stay | A logged credential header is found in functions that the project does not call, in the forms that the issue names |
| Draft B | `fix-906-test-lines-in-mentions` | `stage` | 8 to 13, the issue settles the mechanism | [Issue 906](https://github.com/zazzcode/zazzles/issues/906). The [owner's answer](#decisions-for-the-owner) on the published samples | The 8 entries lose their test lines; no application line is lost; the three controls do not change; any other changed entry is listed and explained | The 8 entries show no line of a test file. The issue names what the rule does not reach |
| 350 L, without L.11 | `report-log-address` | `stage` | About 46 | The contract is brought in line | Exactly the 43 records move; no request changes | One line has 43 Poor practice records. A line that logs only the host is Protected |
| Mass assignment | `review-reduction-mass-assignment` | `stage` | Estimate needed | The owner's answer; a short contract | Exactly the 9 records move | The status says what the reason says |
| 05, small form | `review-reduction-05-no-claim` | `stage` | About 33, and about 30 regenerated fixtures | Plan merged. The owner's answers on the form, the changed tests and the published samples | No status, id, saved key or request differs; 746 findings differ, in title and summary, and 3 of them also in one sentence of `blocking_evidence` | The report says which records have no question |

**What the estimates rest on.** They were made on 2026-12-28 from the texts and the code, before any of these four
slices was built. Each includes the plan and the two indexes, where the state is kept. Fixtures are counted apart.

| Slice | Counted files |
| --- | --- |
| Issue 896 | The 3 code files that the issue names (`sql_text_follow.go`, `sql_named.go`, `sql_text_source.go`), about 3 test files, 3 records |
| Draft A | 1 code file, the one that the trial changed, 1 test file in each of the 4 language packages, up to 2 guides, 3 records. More if the issue also repairs a form in another language |
| Draft B | A range, because the issue settles the mechanism. The trial's filter gives 8: 2 code files, 2 test files, 1 architecture page, 3 records. Up to 5 more if the issue also changes which files count as tests and the lines that the Python reader records |
| 350 L | Section 3 of its contract with L.10 and L.12: about 18 code files (both readers, three packages, the strategy table), 12 test files, 6 guides and schema, 2 architecture pages, 3 repair card pages, 1 evaluation page, and 4 records with the contract |

350 L is close to the [warning limit](../../../standards/pr-slices.md#limits-and-checkpoints). It is counted again when
its contract is brought in line. If it reaches the limit, the split is planned before the build starts. Mass assignment
gets its estimate with its contract.

The label study and the probe change no product code and have no slice. A rule that passes gets its contract and its row.
The full or narrowed form of 05 would need two slices, one for the readers and one for the scanner, and `stage` could not
read the published samples between the first merge and their refresh. The contract gives their files and checks.

**Going back.** 01, issue 896, the log repair, draft B, mass assignment and the small form of 05 can each be reverted
alone. 350 L adds a saved fact that both readers check, so the scanner and the Agent are reverted together, and reports
written in between are scanned again.

**Alternative route, only if the owner chooses it**

| Slice | Branch | Base | Estimated counted files | Prerequisites | Boundary check | State of `stage` after merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 02 | `review-reduction-02-fixed-outbound` | `stage` | 24 | Plan merged; fresh adversarial review of the proof; the owner's answers for 02 | 75 records are Not applicable; every hazard fixture stays; both readers prove the basis | Fixed `fetch` calls are settled. JSON data and fields are still in Review |
| 03 | `review-reduction-03-json-response` | `stage` | 27, for the full form | 02 merged; fresh adversarial review of the proof; the owner's answers for 03 | 129 records are Not applicable (110 in the smaller form); JSON sent as HTML stays | JSON responses are settled. The saved response type is a fact |
| 04 | `review-reduction-04-framework-parameters` | `stage` | 11 | Plan merged; fresh adversarial review; the owner's answers on the proposal and for 04 | 17 records are gone; the fixtures that must stay do; all other ids are equal | 17 injected parameters are no request fields |

02 owns the shared part, so 02 can be reverted after 03 only when 03 is reverted first. Neither changes the schema, but
03 changes the saved **value** of `content_type`. A report that was written with 02 or 03 is refused by a build without
them and must be scanned again. 04 can be reverted alone. 02 and 03 change existing tests that hold today's result, as 05
does. Each needs [the owner's approval](#decisions-for-the-owner) under the [testing standard](../../../standards/testing.md).

Every draft goes through the [review-fix loop](../../../../.agents/skills/pr-review-fix-loop/SKILL.md). The author, the
reviewer and the agent that fixes findings are three different agents.

## Verification and review

Each behavior change has its own [checkpoint](#the-checkpoint-of-every-deliverable). The combined result is the table of
the measure, filled in after each merge: the three numbers for each sample beside the baseline, records and places, and
the list of every record whose status differs.

### Review record

All reviews ran on 2026-12-28. Each reviewer was an Opus agent that had written none of the reviewed text. Another
agent made the corrections.

| Review | Finding and consequence | Decision and reason | Evidence or outstanding check |
| --- | --- | --- | --- |
| Contract 01 | 1 blocking, 1 should fix, 2 minor. The new text said "stays in Review", which a later step can make false | All taken in | The rule ran on the 28 saved records: 12 texts change, no status |
| Contract 02 | 4 blocking, 8 should fix, 6 minor. Three classes of calls were settled although a request can choose the address | All taken in. `fetch` only, accepted uses in place of a list of writes, a stricter stop rule | Throwaway build: 75 of 1,930 move. The corrected proof has had no fresh review |
| Contract 03 | 4 blocking, 7 should fix, 5 minor. Seven groups of handlers that send a page were settled | All taken in. A closed rule for every use of the response and for what runs before the handler | Throwaway build: 129 move, 6 stay. The corrected proof has had no fresh review |
| Contract 04 | 2 blocking, 4 should fix, 3 minor. A provider can return the request body, and skipping a record changed other ids | All taken in. 17 of the 59 leave | Throwaway build on two applications. The corrected rule has had no fresh review |
| This plan, first version | 5 blocking, 12 should fix, 5 minor. The offline check could not prove "no verdict changes"; 02 and 03 described two mechanisms; the plan's safety table contradicted 03 | Taken in, or already settled by the corrected contracts. The findings on what fits before the release no longer apply: the owner asked to stop planning around it | Reviewed again in the second round |
| Change of strategy | The proofs of 02 and 03 grew with each review and add no verdict. The owner asked for a different approach | Look first at lost results, measure before a new rule, and show records without a claim apart (05). 02 to 04 become the alternative | A strategy note by a design agent (Fable 5.2), counted on the raw baseline |
| Investigation of four results of vuln-django-play-plus | 2 SQL records are a regression of PR 672. 2 log records were never lost by the scanner: the saved run held lines of the answer key. Two defects were drafted | Issue 896 is ordered here. Drafts A and B are issues 905 and 906. The saved report of this sample is no reference | An Opus agent compared request digests of several revisions. The judged result of draft A is unknown |
| This plan, second round | 5 blocking, 13 should fix, 6 minor. The surest verdicts were not in the table, the causes of the lost results were outdated, the expected numbers had no places, plan and contract 05 disagreed on 746 or 741 records, and the checkpoint stopped every repair that changes a request | Taken in. The order is new, records and places stand together, and the checkpoint has a second form | The counts were repeated on the raw baseline. Read again in pass 1 of the pull request, below |
| Contract 05 | 4 blocking, 9 should fix, 6 minor. The outbound rule ignored saved request values, and for 314 of 530 fields the record is the only trace | The full form is no longer recommended. The small form is. The contract is reworked, with the narrowed form as an option | 41 small programs with an overlay build. The reworked contract was read in pass 1 of the pull request, below |
| Pull request 901, [pass 1](https://github.com/zazzcode/zazzles/pull/901#issuecomment-8170927576) | 11 pebbles, 2 sand. Plan and contract 05 disagreed on three points, one started deliverable hid an open answer, the base of 01 was unclear, and four estimates were missing | The 11 pebbles are fixed. The order of the entries in the specification history stays | The numbers were counted again on the raw baseline. The corrections were read in pass 2 |
| Pull request 901, [pass 2](https://github.com/zazzcode/zazzles/pull/901#issuecomment-8171183731) | 2 pebbles. Draft B, built as the plan said, changed 12 entries and not 8. 03 named test changes that 02 no longer makes | Both are fixed | Draft B was tried with three overlay builds, offline on the eight samples. The pull request holds the later passes |
| Pull request 901, [pass 3](https://github.com/zazzcode/zazzles/pull/901#issuecomment-8171458946) | 3 pebbles. Draft B promised more than its mechanism reaches, the table for the owner left out the changed tests of 05, and the samples were refreshed before 05 | The approach to draft B is changed: the plan keeps the result and the limits, and the issue settles the mechanism. The two others are fixed | The two open forms of draft B were reproduced on a small Python program, offline |
| Pull request 901, [pass 4](https://github.com/zazzcode/zazzles/pull/901#issuecomment-8171642855) | 1 pebble. The open answer on the published samples covered started deliverables, and the plan did not say so there. The third finding with this cause | The approach is changed: only [Decisions for the owner](#decisions-for-the-owner) says how a row is answered. For started work, other places name the subject and link | The pages and the pull request text were searched for every place that states an answer |

## Scope and next decisions

Out of scope: Declared Facts, issues 330 and 864, the repair of [the two defects](#two-defects-that-this-work-found), a
refresh of the published samples, and every outline until it has a contract. A plan alone gives no permission to
implement.

### Decisions for the owner

A contract refers to a row by its subject. Nothing starts without an answer in its row. Only this section says whether a
row is answered, and how. For the started deliverables, the other places name the subject and link here.

**Answered on 2026-12-28.** Every row, or part of a row, that is not in this list is open.

- **The first four rows.** The owner started deliverables 1 to 4: 01 for all three answers, issue 896, the log repair
  with draft B, and 350 L without L.11.
- **The published sample reports, for deliverables 1 to 4 only.** They may leave the published samples to one later
  refresh, and not one after each. 01 and 350 L already leave the samples out of their scope. Issues 896, 905 and 906 do
  not mention them. Still open: the exception for 05 and so its start, the time of the refresh, and its paid run.
- **Paid requests, for the twin programs of issue 896 only** (its point 7). They are approved.
- **The review of this plan.** A fifth pass may run, and the new limit is five
  ([record](https://github.com/zazzcode/zazzles/pull/901#issuecomment-8172433540)).

Three open rows also touch the started work: **The headline measure**, **Who reads the moved records** and **Judged
checkpoints**. Until they are answered, steps 4 and 5 of [the checkpoint](#the-checkpoint-of-every-deliverable) apply as
written, and each judged checkpoint needs the owner's word.

| Subject | Question | Recommendation | Blocks |
| --- | --- | --- | --- |
| **Start deliverables 1 to 4** | May 01, issue 896, the log repair with draft B, and 350 L be built, in this order? | Yes. They have the best evidence. Together: verdicts 787 → 833 records, 473 → 477 places | Deliverables 1 to 4 |
| **The scope of 01** | Does the text rule cover all three answers that call the output safe, or only `made_safe`? | All three. 12 reasons change and not 11 | 01 |
| **The two draft issues** | May [draft A and draft B](#the-python-log-repair-and-test-lines-in-a-request) be filed as issues? | Yes, both | The log repair, draft B |
| **350 L without L.11** | Shall the question to the model (L.11) wait? You decided L.11 on 2026-12-21, and it stays decided. Only its time changes | Yes. No measured application has such a record, and the 43 records need no question | The scope of the 350 L pull request |
| **Mass assignment** | Is "the request chooses property names, no restriction, no sensitive field found" a Poor practice? It is documented as Review today | Yes. The reason text says so already. 9 records on one line that already has Vulnerable records, so no new place | Deliverable 5 |
| **Records without a claim** | [05](#05--records-without-a-claim) in the small form, in a narrowed full form, or not at all? A full form changes your six columns of issue 350 to seven, and records leave Review without a verdict | The small form: honest words and the measure, no status change | 05 |
| **The tests of 05** | May 05 change [three existing test files and regenerate about 30 fixtures](05-observed-records.md#existing-tests-that-change) in the same pull request as the new texts? The testing standard asks for a separate one | Yes. They pin the sentences that 05 replaces, so neither can merge alone | 05 |
| **The headline measure** | Are the three numbers of [the measure](#the-baseline-and-the-measure) right, always together, with records and places? | Yes. A record without a question counts as not decided | How every result is stated |
| **The contaminated sample report** | May the report of vuln-django-play-plus be replaced from its source export, and the sentence in its README that scanners saw only the export be corrected? | Yes. Correct the sentence now. Replace the report after issue 896, the log repair and draft B. The one refresh in the next row covers it again | `docs/samples/vuln-django-play-plus/` |
| **The published sample reports** | [Scan design](../../../standards/scan-design.md#saved-records-are-contracts) asks each change to regenerate the published samples that it changes. May the deliverables of this plan leave that to one refresh, and when? | Yes. Once, from a judged scan of all samples, after 05 is merged. If 05 is not built, after deliverables 1 to 5 | `docs/samples/`, and the start of 05. Not the merge of deliverables 1 to 4, answered above |
| **The proposal on field validation** | May the model be asked about the code's own tests ([issue 429](https://github.com/zazzcode/zazzles/issues/429))? | Decide on the finished proposal. The free count can run now | The probe, and 04 if it is chosen |
| **The pass marks of the label study** | Are the [proposed marks](#a-label-study-then-rules-only-where-it-passes) right, with 20 or 60 pairs for a rule that protects? | The marks as proposed, and 60 pairs for Protected | The label study |
| **The 0.95 floor** | May a measured floor replace it? | Only when the study shows one with no wrong Protected. Until then it stays | A rule on the NoSQL records |
| **Judged checkpoints** | Do you give a [standing approval](#paid-parts) for one judged checkpoint for each built deliverable of this plan, with `gemini-decision-1`, on the samples whose requests change? ([asked here](https://github.com/zazzcode/zazzles/pull/901#issuecomment-8172600819)) | Yes, this scope. Any other model needs you in every case | Each judged checkpoint. Until this is answered, each needs your word |
| **Paid requests** | Which of the [parts outside the proposed standing approval](#paid-parts) may run? | Now: the twins of issue 896. The probe (149) after the proposal. The pairs (40 or 120 for each group) after the study. The refresh of the samples: when its own row says. L.11 and 350 O: not now | Each part that has no answer above |
| **Who reads the moved records** | The owner, or an evaluator who did not build the rule? | The evaluator reads all. The owner reads the lines that the evaluator cannot confirm | Step 4 of the checkpoint |
| **The two defects** | Open an issue for each of [them](#two-defects-that-this-work-found)? | Yes, now, apart from this initiative | Nothing that is recommended. 02, if it is chosen |
| **The alternative route** | Does the work on 02, 03 and 04 stop? | Yes. Keep them as a record | 02 to 04 |

**Only if the owner chooses the alternative route, or 04 alone:**

| Subject | Question | Recommendation | Blocks |
| --- | --- | --- | --- |
| **The tests of 02 and 03** | May 02 change one existing test and 03 the three listed files, in the same pull request as the behavior? The testing standard asks for a separate one | Yes to both. Behavior and expectation cannot merge apart | 02, 03 |
| **Difference between languages** | 02: Java stays in Review, and Python and PHP record nothing for a fixed address. Acceptable for now? | Yes, until a sample has such a Java record | 02 |
| **A type set by a package or a proxy** | 03: is it acceptable that it is not read? | Yes, stated in the record. The strict choice leaves nearly every Express record in Review | 03 |
| **A client that the reader does not follow** | 03: may the only row leave Review when, for example, jQuery renders the data? | Yes. The response itself is no XSS output, and the record warns of such a client | 03 |
| **The size of 03** | All of it, or without the reading of what runs before an Express handler? The smaller one moves the 110 records of vuln-nextjs and keeps the 25 of juice-shop | The smaller one. It drops the part with the most open forms, at the price of 19 records | 03 |
| **JSON sent as HTML** | 03: shall it become an XSS claim? | Later, as its own change, in the issue on the second defect | 03 |
| **An injected parameter** | 04: not recorded at all, or Not applicable? "Recall first" says never to reduce findings by hiding | Not recorded. It was never a request field, so no finding is hidden | 04 |
| **A provider that gets the whole request** | 04: does it count as provided? | No: 17 leave and 42 stay. With yes, 47 or 59 leave, and a route can lose its only trace of the request body | 04 |
