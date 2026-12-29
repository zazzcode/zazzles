# Scan review finding reduction 05 · A Review record says when it has no claim to assess

[Initiative](index.md) · [Plan](implementation-plan.md) · [Rule](#the-rule) · [Numbers](#the-numbers-of-the-baseline) ·
[Texts](#the-texts) · [Views](#what-each-view-shows) · [Acceptance](#6-acceptance-criteria) ·
[The full form](#option-the-full-form-with-a-seventh-result) · [Open questions](#10-open-questions)

**This deliverable changes words and counts. It does not change a result.** A record for which Code Scan has no question
stays in Review. It says that it has no claim to assess, and why. The report then counts the Review records with and
without a claim. The plan calls this **the small form**.

The first idea was the **full form**: a seventh result called Observed, which gave this file its name. A review showed
that it takes real weaknesses out of Review. It is an [option at the end](#option-the-full-form-with-a-seventh-result),
not recommended.

**Branch:** `review-reduction-05-no-claim`, from `stage`, in the assigned worktree `scan-issues-350-429`.
**Review shape:** one draft PR against `stage`, about 33 counted files ([scope](#3-scope)).
**Project and deliverable owner:** the project owner. **Milestone:** none.
**Prerequisite:** the plan and contracts are merged, and the owner has answered [section 10](#10-open-questions).
**Run log:** `.zazz/ephemeral/scan-review-finding-reduction-run-log.md`, section 05. No other tracker.
**Drafted:** 2026-12-28. Reworked on the same day after [its review](#13-implementation-and-review-change-log).

## 0. Capability

### Why we need this

A person opens the report of vuln-nextjs and sees 337 records in Review. For 267 of them Code Scan has no question: 157
are request fields without a known rule, and 110 say that a route returns JSON. Nothing in the report tells them apart
from the 70 that carry an open claim.

Some texts on these records are also wrong. A call `axios.get('/in', { baseURL: req.body.base })` says today "any request
values reach only headers or body", although the request chooses the host.

### What changes

1. **The record says it.** Title and summary of such a record say that there is no claim to assess, what was read and
   what was not judged. For JSON data and an outbound call they also say where a claim would come from. Every sentence is
   true for every record that shows it.
2. **The report counts it.** Beside the Review count stand the records and places without a claim, and those with one.
3. **The reader can go to the claims.** In an entry, Review records with a claim come first. A filter, off when the page
   opens, hides the others.

**What does not change:** every status, verdict, finding ID, strategy, advice, saved key and version, and every request.
Nothing leaves Review, so ["recall first"](../../../standards/scan-design.md#recall-first-confidence-informs) is kept.

### The rule

> A record carries no claim to assess when its kind has no question, or when it is a request field without a recorded
> field policy.

One function decides it: `NoClaim` in `scan/internal/analysispacks/no_claim.go`.

| Kind of record | Saved facts that are read | No claim when |
| --- | --- | --- |
| `input_validation_candidate` | `check`, `completeness.evidence.field_policy` | Both are absent |
| `xss_data_candidate` | `kind` | Always. The claim belongs to the browser output that renders the data |
| `outbound_http_candidate` | `kind` | Always. A request-chosen address that Code Scan establishes is another kind, `ssrf_candidate` |
| Every other kind | — | Never |

- **It does not read the assessment,** so the same record gets the same answer in every run: offline, judged, after a
  request limit, and with `--only-family input-validation`, which sends field records. Without a policy no answer can
  change such a record: `applyValidationPolicy` always ends in `needs_evidence`.
- **A record that this run did not ask still carries a claim.** This holds for a family exclusion, a request limit, a
  failed assessment, `evidence_too_large` and a scanner blocker. The 43 log records of
  [350 L](../../report-shared-code-middleware/350-log-configured-address.md) carry one too.
- **It is one list, not two.** The first half, "the kind has no question", is `Assessable` in the same file. The send
  gate `judge.AssessableUse` calls it in place of its own copy.
- It names no language, library or code form. An unknown kind carries a claim.
- Only the scanner reads it. It moves to `internal/scanmeaning` when the Agent needs it, and not before.

"No claim" is a statement about Code Scan, not about the code. The code at some of these places is weak:
[issue 429](https://github.com/zazzcode/zazzles/issues/429) names five known weaknesses
at which such a record stands.

### The numbers of the baseline

Counted on 2026-12-28 from the raw `findings.json` files of the [judged baseline](implementation-plan.md#the-baseline-and-the-measure).
A place is one kind at one source range. "Records (places)":

| Sample | Review | Field | JSON data | Outbound | **Without a claim** | **With a claim** |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| juice-shop | 311 (184) | 91 | 25 | 72 | **188 (117)** | **123 (67)** |
| vuln-nextjs | 337 (332) | 157 | 110 | 0 | **267 (267)** | **70 (65)** |
| oss-oopssec-store | 106 (78) | 87 | 0 | 9 | **96 (68)** | **10 (10)** |
| ThreatByte | 13 (13) | 3 | 0 | 0 | **3 (3)** | **10 (10)** |
| vuln-django-play-plus | 158 (145) | 80 | 0 | 0 | **80 (80)** | **78 (65)** |
| vulnapp-python | 123 (123) | 112 | 0 | 0 | **112 (112)** | **11 (11)** |
| dvwa | 62 (22) | 0 | 0 | 0 | **0** | **62 (22)** |
| vuln-symfony | 18 (18) | 0 | 0 | 0 | **0** | **18 (18)** |
| **Total** | **1,128 (915)** | **530 (505)** | **135 (135)** | **81 (7)** | **746 (647)** | **382 (268)** |

What the 746 records save, which the texts must not contradict:

| Records | Saved fact |
| ---: | --- |
| 210 of 530 fields | A call that Code Scan did not read receives the value. For 61 of them no record with a claim exists on the same read |
| 314 of 530 fields | No record with a claim exists on the same read, so this record is the only trace. For 216 one exists |
| 74 of 81 outbound | The address was read as fixed or configured, with no gap and no request value at the call (73 environment, 1 constant) |
| 2 of 81 outbound | The address was read as a constant, and a request value is recorded at the call: `app/api/ai-assistant/route.ts:149` in oss-oopssec-store |
| 5 of 81 outbound | A request value is in the address (3), or the origin is not established (2). All in oss-oopssec-store |

**The measure, before and after.** Verdicts stay 787 (473), Review stays 1,128 (915), and the decided share stays 802 of
1,930 (41.6%). New is the split: 746 (647) without a claim to assess, and 382 (268) with an open claim.

The third number of the [plan's measure](implementation-plan.md#the-baseline-and-the-measure) uses the same split. It
leaves out the 746 records, so its base is 1,184 and the share is 67.7%. The five outbound records in the last row above
are among the 746, because Code Scan has no question for them either.

## 1. Required reading

[AGENTS.md](../../../../AGENTS.md), [design principles](../../../standards/design-principles.md),
[agent execution](../../../standards/agent-execution.md), the [plan](implementation-plan.md),
[scan design](../../../standards/scan-design.md) ("Recall first", "Saved records are contracts"),
[records that are not sent](../../../architecture/decisions.md#records-that-are-not-sent),
[testing](../../../standards/testing.md) and [HTML reports](../../../standards/html-reports.md). Check the
[standards index](../../../standards/index.yaml) again before coding.

## 2. Invariants

1. Every record exists before and after, with the same finding ID, use ID, status, record type, strategy and advice.
2. Only a record that satisfies `NoClaim` changes, and there only `title`, `summary` and one sentence of
   `blocking_evidence`.
3. No request changes: the same records are sent with the same bytes.
4. The saved schema and all version numbers stay. Reports of the build before stay readable, and the reverse.
5. No text calls a record safe, protected, harmless or not applicable. No text says "not assessed" as if a run had
   skipped it: the reason is that there is no question.
6. Nothing is hidden when the page opens. The new filter never changes a count.

## 3. Scope

One PR, one review question: are the words true and the counts right? The estimate was counted on a throwaway build of
2026-12-28 that contains the whole change. The earlier estimate of 12 files was too low: it left out tests and guides.

| Area | Files | Change |
| --- | --- | --- |
| Rule | `scan/internal/analysispacks/no_claim.go` (new), `scan/internal/judge/schedule.go` | `Assessable` and `NoClaim`. `AssessableUse` calls `Assessable` |
| Texts and counts | `scan/internal/report/no_claim.go` (new) | The [texts](#the-texts) and the count |
| Texts of today | `scan/internal/report/{findings,ssrf_findings,xss_findings,p5_explain}.go` | Call the new texts. Remove the sentences that they replace |
| Views | `scan/internal/report/{homes,html,review,text}.go`, `report.html`, `report-sort.js`, `scan/cli/analysis.go` | [What each view shows](#what-each-view-shows) |
| New tests | One file each in `analysispacks`, `judge`, `report` and `scan/cli` | [Section 7](#7-test-strategy) |
| Changed tests | Three files | [The list](#existing-tests-that-change) |
| Guides | `docs/scan/interpreting-results.md`, `docs/scan/running-scans.md`, `docs/scan/analysis/{input-validation,ssrf,xss}.md`, `docs/scan/detection-capabilities/{input-validation,server-side-request-forgery}.md` | What "no claim to assess" means, the count, the filter, the console line. `VAL-R01`, `VAL-R02` and `SSRF-R04` keep Review and name the new words |
| Architecture | `.zazz/architecture/decisions.md` | `NoClaim` beside the records that are not sent |
| Records | This contract, the plan and both indexes | State and measure |

Counted: 14 product files, 7 test files, 8 guides and up to 4 records, **about 33**. About 30 fixture files are
regenerated and are counted apart.

**After the merge,** `stage` is complete. The PR can be reverted alone, and no report has to be scanned again.

**Out of scope**

- A status, a column, a question to the model, a field policy or new reader evidence.
- The [two defects](implementation-plan.md#two-defects-that-this-work-found), filed apart
  ([D-3](#d-3--relation-to-other-work)).
- Repair strategy and advice. A field record still names `enforce-the-field-policy`, and the Agent still gives the action
  `investigate`.
- Folding of equal records ([issue 330](https://github.com/zazzcode/zazzles/issues/330)).
- `docs/samples/` and its copies in `scan/testdata/saved-reports/`: see [D-2](#d-2--the-published-samples).

## 4. Decisions

### D-1 · The saved text changes, not only the page

**Decision.** `describe` writes the new title and summary into the record. HTML, text, JSON, SARIF and the Agent then say
the same.

**Why.** The false sentences of today are saved, and every export prints them. **This is the reason why the SARIF and
Agent texts change.** SARIF `kind`, `level`, rule, properties and number of results stay. In the Agent only the prose of
the item differs, and no Agent file changes.

**Rejected alternative.** A note that only the page and the text report add. The false sentence would stay below it, and
alone in JSON, SARIF and the Agent. Grouped records would also need a rule of their own; today a summary already groups them.

### The texts

The implementer uses these texts. Parts in `<…>` come from the record, and a part in square brackets appears only under
its condition.

| Kind | Title | Summary |
| --- | --- | --- |
| Field | Request field recorded; no claim to assess | Code Scan recorded this value as request input. It has no declared rule for it that it can check, so there is no claim to assess. This does not say that the value is validated, or that it needs no validation. What the code does with the value was not judged here. [Recorded about its use: `<details>`.] |
| JSON | JSON data recorded; no claim to assess | A JSON call returns data that Code Scan recorded. The call itself renders nothing, so there is no claim to assess here. Whether the response is really sent as JSON was not checked: if its content type is HTML, a browser runs markup in this data. A browser output that renders the data has the claim, on a record of its own, when Code Scan finds one. |
| Outbound | Outbound call recorded; no claim to assess | The code calls another system. `<origin>` [Values recorded at this call: `<values>`.] Code Scan has no question for this record, so there is no claim to assess. This does not say that the address is safe. Other arguments of the call, client-wide settings, redirects and the data that is sent were not judged. It becomes a claim when Code Scan establishes that a request value can choose the address. [`<destination evidence>`] |

- **The field text names no way to a claim,** because most of these records have none. Only the Python reader reads a
  declared rule from the code, and only for a form field (`fieldPolicy` in `scan/internal/langpy/validation.go`). A
  check in the `--checks` file is about an SQL, NoSQL, account creation or logging operation. It adds no claim to the
  field record.
- **`<details>`** are the distinct details of the saved gaps `input_validation_unresolved` and
  `input_validation_middleware`, joined with "; ". They are quoted and never searched for a word. This is how the 210
  records say "a call receives `req.body.relay` before the sink, and that call is not a proven validator".
- **`<values>`** are the distinct dependencies: the source text, then its kind in brackets with spaces, for example
  `req.body.base (input source)`. No kind is left out.
- **`<destination evidence>`** is today's sentence of `outboundProvenanceText`. Its part for a gap becomes: "A part of the
  address was not resolved, so it can also come from somewhere else; the gaps in the record say where."
- The sentence about the size of a folded row still follows the summary.

| `destination_origin` | `<origin>` |
| --- | --- |
| `constant` | Code Scan read the address as a constant. |
| `environment` | Code Scan read the address as a value from the environment. |
| `configuration` | Code Scan read the address as a configuration value. |
| `external_data` | Code Scan read the address as stored or fetched data. |
| `mixed` | Code Scan found more than one origin for the address. |
| `request` | A request value reaches the address, but Code Scan formed no SSRF claim for this call. |
| `unestablished`, or a word not listed | Code Scan did not establish where the address comes from. |

The words "read as" are chosen with care. A loop variable with the name of a constant is saved as a constant although a
request chooses it. "Code Scan read the address as a constant" is true there. "The address is a constant" is not.

**The other fields that a reader sees on such a record:**

| Field | After 05 |
| --- | --- |
| `blocking_evidence`, `constant_destination_no_request_dependency` | The kind stays. Detail: "Code Scan read the address as a constant, so no destination-control (SSRF) claim is formed for this call. Whether another argument can change the address was not checked." |
| Every other `blocking_evidence`, `input_validation`, `use_protection`, `uncertainty` | Unchanged. Each was read on the fixtures of [section 7](#7-test-strategy) and contradicts no new text |

Removed: `destinationOriginText`, the sentence "No request value reaches the destination operand; any request values
reach only headers or body", and "JSON output is not an HTML rendering sink".

### What each view shows

One count function in `report/no_claim.go` reads final outcome, `NoClaim`, kind and source range. Three views print its
one sentence:

> Review: 311 records at 184 places. Without a claim to assess: 188 at 117 places, where Code Scan recorded a request
> field, JSON data or an outbound call and has no question for it; that is not a safe result. With an open claim: 123 at
> 67 places.

| View | Change |
| --- | --- |
| HTML summary | The sentence, directly under the line with the record counts, which holds the Review count. The tiles count problems and stay |
| HTML record | The new title and summary. No new badge: the title says it |
| HTML entry | Among Review records, those with a claim come first. Rows, columns and column sorting stay |
| HTML filter | "Hide Review records without a claim to assess", beside the two filters of today. Off when the page opens, and offered only when such a record exists. It hides these records, and a row that then has no other result, gap, problem shown elsewhere or settings link. The status line names it as "Review without a claim". A link to a hidden record turns it off |
| Text report | The sentence, after the line "repair problems" |
| Console (stderr) | `scan: ` and the sentence, before the line on shared code |
| SARIF, JSON, Agent | The texts only (D-1) |
| Run manifest, exit code | Unchanged |

The sentence is left out when every Review record carries a claim. A grouped item counts as "without a claim" only when
all its records are. The page and the text report compute the count from the saved facts. So a report of an earlier build
shows the count and the filter too, with its own older texts.

### D-2 · The published samples

The [scan design](../../../standards/scan-design.md#saved-records-are-contracts) asks a change to regenerate the published
samples that it changes. This PR does not. The samples come from an older scanner, need a judged scan and stay readable.
They wait for the one refresh in the [plan's decisions](implementation-plan.md#decisions-for-the-owner), which comes after
this PR is merged. Until then their records without a claim show the older sentences.

### D-3 · Relation to other work

| Work | Relation |
| --- | --- |
| [350 O](../../report-shared-code-middleware/350-outbound-destination.md), who chooses the address | Not built. Outbound records keep today's status until it is. 05 changes no decision of it. When 350 O adds its question, that change takes the kind out of `Assessable`'s list, and the texts go with it |
| [350 L](../../report-shared-code-middleware/350-log-configured-address.md) | Not touched. Its 43 log records carry a claim |
| Proposal on input validation without a field policy, `.zazz/proposals/input-validation-without-field-policy.md` (unmerged, not finished) | 05 decides nothing about field policy. A field that later gets a question leaves `NoClaim` in the change that adds the question |
| [Issue 429](https://github.com/zazzcode/zazzles/issues/429) | Its records stay in Review. 05 only says that no question exists yet |
| 02, 03, 04 | Independent. 05 proves nothing about their records |

**Two defects to file apart.** 05 does not repair them. Its texts are true with them.

1. **A request chooses an outbound address, and the scanner saves it as fixed without an SSRF claim.** Reproduced for a
   `baseURL` or a spread object in the Axios options, a host in the second argument of Node `http.get`, a
   `process.env` write, an Axios interceptor, and a loop variable that has the name of a module constant. In the loop
   form the record names no request value. Only its gaps `unknown_value` and `unsupported_control_flow` show a doubt.
2. **The saved JSON content type is a constant.** `recordXSSData` always writes `application/json`, also after
   `res.type('html')`.

### The five questions

The [five questions](../../../standards/design-principles.md#before-you-build-five-questions):

1. Pattern: a record written down for context, for which no question exists.
2. Rule: `NoClaim`. Cases: a field, JSON data and an outbound call.
3. It reads saved facts that mean the same in every language. `analysispacks` owns it. **No language-specific conditional
   is added or changed.** Which records exist still differs by language
   ([outbound observations](../../../../docs/scan/interpreting-results.md#outbound-observations)).
4. Simplest version: the kinds alone. It would call a field with a declared rule a record without a claim.
5. How it fails: a new kind without a question counts as "with a claim", and `TestNoClaim` fails until someone classes it.

## 5. Agent implementation rules

- Follow [authorization](../../../standards/agent-execution.md#authorization-and-delivery) and
  [delegated agents](../../../standards/agent-execution.md#delegated-agents). Author, reviewer and fixer are three agents,
  each with an explicit, visible model.
- Run commands from the repository root. Make no paid call. Commit and push to the feature branch only. A person merges.
- **Stop and ask the owner** when:
  - a status, an ID, a strategy, a request or the set of sent records changes;
  - a record outside the 746 changes, or a field that invariant 2 does not name;
  - a text is false or misleading on a real record or a fixture. Correct the general text with the owner. Do not add a
    text for one form;
  - an existing test outside the [approved list](#existing-tests-that-change) fails;
  - the count of files reaches the warning limit.

## 6. Acceptance criteria

- **AC1 · The rule.** `NoClaim` is true for a field without `check` and `field_policy`, for JSON data, and for an outbound
  record of every origin. It is false for a field with either fact, and for every other registered kind. The answer is
  the same with the assessment `not_run`, `completed` and `failed`, and with each saved not-run reason. A registered kind
  that the test does not class fails it. Verified by `TestNoClaim`.
- **AC2 · One list.** For every registered kind, `AssessableUse` is false exactly where `Assessable` is false. The
  validation gate holds back every field record that satisfies `NoClaim` when no option selects it. Verified by `TestNoClaimGate`.
- **AC3 · The texts.** For each row of [the texts](#the-texts), each origin and each optional part, title and summary are
  exactly as written there. For the fixtures of section 7, title, summary and
  `blocking_evidence` do not contain "protected", "harmless", "only headers or body" or "not an HTML rendering sink", and
  "safe" stands only after "does not say that the address is". Verified by `TestNoClaimTexts`.
- **AC4 · A recorded value is named.** In the fixture where a request value stands in the call's options, the summary
  names that value. In the fixture where an unread call receives the field, the summary quotes that fact. In the fixture
  with an unresolved part of the address, the summary says so. Verified by `TestNoClaimAcrossLanguages`.
- **AC5 · The counts.** A report with three Review records of one kind at two places, two of them without a claim at one
  place, and one Protected record prints "Review: 3 records at 2 places", "Without a claim to assess: 2 at 1 place" and
  "With an open claim: 1 at 1 place" in the page, the text report and the console. A report whose Review records all carry
  a claim prints no such sentence and offers no filter. Verified by `TestReviewSplit`.
- **AC6 · Nothing hidden.** When the page opens, the filter is off, and the page shows the same records as before. With
  the filter on, exactly the records without a claim are hidden, a mixed row stays, and no printed total changes. A link
  to a hidden record shows it. Verified by `TestNoClaimFilter` with the page script.
- **AC7 · Order.** In one entry with both sorts of Review record, the record with a claim comes first, whatever its ID.
  Verified by a case in `TestNoClaimFilter`.
- **AC8 · Only these records and fields.** On the saved records of the judged baseline, 746 findings differ, by sample and
  kind as in [the table](#the-numbers-of-the-baseline). They differ in `title` and `summary`, and three also in
  `blocking_evidence`. All IDs, statuses, uses and shared code are equal, and so are the number, `kind` and `level` of the
  SARIF results. Verified by a comparison script whose output is in the PR.
- **AC9 · No request changes.** Request digests are equal before and after on the eight samples. Verified by the offline
  comparison of the [checkpoint](implementation-plan.md#the-checkpoint-of-every-deliverable).
- **AC10 · The PR.** It shows the split for each sample, records and places, and says in its first lines that no record was
  decided. `gofmt`, `go vet ./...`, `go test ./...` and `go test ./tools/docguard` pass. The diff holds only files of section
  3 and the approved tests, and the counter's summary is in the PR.

In step 4 of the checkpoint a person reads one record for each distinct pair of kind and conditional parts, and every
outbound line (7 places). The question is: is each sentence true of this line?

### Evidence that exists already

A throwaway build of the whole change ran on 2026-12-28, outside the checkout, on the saved baseline records:

- 746 findings differ, all as listed: `title` and `summary` on each, `blocking_evidence` on 3. IDs, statuses, uses, shared
  code, SARIF kinds and levels are equal. The printed split is that of the table, for each sample.
- The filter ran in a browser. juice-shop: 188 records hidden. vuln-nextjs: 267 hidden, 186 of 205 rows stay.
  oss-oopssec-store: 58 of 139 rows stay. Off again, everything is back.
- The new texts on the 41 small programs of the reviewer were read. None contradicts the saved facts.
- **Limit.** The findings were rebuilt from saved records, and request digests were not compared. AC9 does that. The field
  text of that build ended with one more sentence, which is now removed.

## 7. Test strategy

New tests are few and use tables. Names and shapes differ from the samples.

| Test | Layer | Cases |
| --- | --- | --- |
| `TestNoClaim` | `scan/internal/analysispacks` | AC1, over the list of registered kinds |
| `TestNoClaimGate` | `scan/internal/judge` | AC2 |
| `TestNoClaimTexts`, `TestReviewSplit`, `TestNoClaimFilter` | `scan/internal/report` | AC3, AC5, AC6, AC7 |
| `TestNoClaimAcrossLanguages` | `scan/cli`, offline scans | AC4 and the table below |

| Language | No claim, and what the text must say | Carries a claim |
| --- | --- | --- |
| JavaScript | `axios.get('/in', { baseURL: req.body.base })`: constant, and names `req.body.base`. `needle('get', req.body.relay)`: the field record quotes the unread call. `res.type('html').json({ word: req.query.word })`: content type not checked | `fetch(req.body.relay)`: an SSRF record |
| TypeScript | `fetch(process.env.RELAY_URL ?? choose(req))`, `choose` from a package: environment, and a part not resolved. A loop variable with the name of a module constant: "read as a constant" | A request value in the address of a verified `fetch` |
| Python | `requests.get(row[0])`: stored data. A FastAPI dependency `db: Store`: "recorded as request input" | A form field with `required` in its template |
| PHP | `file_get_contents($row['url'])`: stored data | The path record at the same call |
| Java | `headForHeaders("https://…")`: constant | None: the reader records only a fixed address |

`configuration` and `mixed` have no scan of their own: `TestNoClaimTexts` covers their words.

### Existing tests that change

Found by running all tests on the throwaway build. The [testing standard](../../../standards/testing.md#protect-existing-tests-during-a-repair)
asks for the owner's approval ([question 2](#10-open-questions)). Each fails because it pins a replaced sentence or the
digest of a report with one.

| File | What it pins |
| --- | --- |
| `scan/internal/judge/outbound_components_test.go` | Four report digests and the title of an outbound record |
| `scan/internal/report/explain_p5_test.go` | "headers or body" on a constant address |
| `scan/internal/report/html_test.go` | Two titles of field records |

**Regenerated fixtures,** each with its own command and never by hand: under `scan/cli/testdata/` the captures
`data-exposure`, `operation-function`, `registrations`, `shared-code-capture` and `strategy-capture`,
`architecture-baseline.json` and `registrations/parity/outputs.json`; and
`scan/internal/report/testdata/shared-code-section.html`. A script shows that only the texts, the count, the filter and
the digests that follow from them differ.

## 8. Execution sequence

1. Verify the checkout and the owner's answers. Save the offline reports of the eight samples and of the three other
   applications of the checkpoint on the base, at their pins.
2. Write the tests of section 7 and see them fail. Add the rule, the texts and the count, then the views.
3. Change the approved tests, regenerate the fixtures and update the guides.
4. Run AC8 and AC9, then the gates. Open the draft and start the
   [review-fix loop](../../../../.agents/skills/pr-review-fix-loop/SKILL.md).
5. The lead runs the free checkpoint and updates the plan and the indexes. No judged scan is needed: no request changes.

## 9. Definition of done

- [ ] The questions of section 10 are answered and logged, and changed tests and fixtures are approved.
- [ ] Every criterion has passing evidence in the PR, and a fresh agent has verified it.
- [ ] The guides say what "no claim to assess" means, and that it says nothing about safety.

## Option: the full form with a seventh result

**Not recommended.** The owner can still choose it. A yes needs this contract reworked and reviewed again.

**What it is.** Some of these records leave Review and get a result of their own, Observed: counted apart, never called
safe. The first version of this contract moved 741 records. Its review found that this is not honest: the rule took
records out of Review that name a request value themselves. Only a narrower rule holds:

| Part | Records | Condition |
| --- | ---: | --- |
| JSON data | 135 | With the JSON text above |
| Fields | 216 | Only when a record with a claim already stands on the same read |
| Outbound calls | 74 | Only with a constant, environment or configuration address, no destination gap and no request value among the dependencies, and only after the loop-variable defect is repaired |

| | JSON and fields | With outbound calls |
| --- | ---: | ---: |
| Records (places) that move | 351 (329) | 425 (332) |
| Records left in Review | 777 | 703 |
| Entries that lose their last Review record | 98 | 100 |
| Entries left with only Observed records, which look finished | 14 | 16 |
| New verdicts | 0 | 0 |

With the first, wider rule the entries were 293 and 156.

- **What stays.** The other 314 field records stay in Review until the question of
  [issue 429](https://github.com/zazzcode/zazzles/issues/429) exists. For them the record is the only trace of the value.
- **What it costs.** Two PRs of about 58 and 42 counted files (an estimate for the wider rule), a new saved status, a new
  rule version for both readers, and new scans of all reports. The six columns of
  [issue 350](https://github.com/zazzcode/zazzles/issues/350), which the owner decided, become seven. The field condition
  reads other records, so it is a second rule that both readers must check.
- **What it takes away.** The place in the Review list and the Agent's action `investigate`. When 350 O is built, its
  records would move back to Review in an offline scan.
- **Why not.** It adds no verdict, and one wrong saved fact takes a real weakness out of Review.

## 10. Open questions

All are for the owner. Nothing starts before they are answered. The
[plan's decisions](implementation-plan.md#decisions-for-the-owner) have a row for each.

1. **Which form?** (a) The small form, which this contract specifies: words and counts, no result changes. (b) The
   [full form](#option-the-full-form-with-a-seventh-result) with 351 or 425 records. (c) Nothing. Recommended: (a). It
   shows where the 382 open claims are and hides nothing.
2. **May this PR change the [three test files and the fixtures](#existing-tests-that-change)?** The testing standard asks
   for a separate PR. Recommended: yes. They pin the sentences that this PR replaces, so neither can merge alone.
3. **May the published samples wait for the [one refresh of the plan](implementation-plan.md#decisions-for-the-owner), after
   this PR is merged?** This is an exception to the rule in [D-2](#d-2--the-published-samples). Recommended: yes. They stay readable.

## 11. Run log

Section 05 of the shared run log holds the owner's answers, comparisons and test runs with their commands, regenerated
files, deviations and review findings.

## 12. Implementation prompt

```text
Implement .zazz/specifications/initiatives/scan-review-finding-reduction/05-observed-records.md on branch
review-reduction-05-no-claim, from the current stage, in the assigned worktree. Read AGENTS.md,
.zazz/standards/design-principles.md, .zazz/standards/agent-execution.md, the contract and section 05 of its run log
first. Do not start while a question of section 10 has no answer from the owner. Build the small form only: no status,
no saved key, no version and no request may change. Write the failing tests first. Make no paid model call. Change only
the approved tests. Stop on any condition of section 5. Finish with a draft PR against stage that gives the evidence for
AC1 to AC10. Do not merge.
```

## 13. Implementation and review change log

- **2026-12-28 · First version.** An Opus agent specified a seventh result, Observed, for 741 records in two PRs.
- **2026-12-28 · Independent review, model opus.** 4 blocking, 9 should fix, 6 minor. Blocking: the outbound rule ignored
  destination gaps and request values that the record saves; known request-chosen addresses would leave Review with
  nothing in their place; for 314 of 530 fields the record is the only trace; the rule read the state of the run.
- **2026-12-28 · Rework by a third agent, model opus.** The lead changed the deliverable to the small form, because the
  full form adds no verdict and hides weak code. The rule no longer reads the assessment. The texts were rewritten to be
  true on the reviewer's programs. The full form became an option with the corrected numbers. The estimate went from
  12 to about 33 files, counted on a build. This version has had no independent review yet.
- **2026-12-28 · Pass 1 of PR 901, reviewer and fixer model opus.** The title says what is specified, and the form has one
  name, the small form. The base of the plan's third number is 1,184 here too. The field text no longer promises a claim
  when a rule is declared: no JavaScript or TypeScript record and no Python path parameter could get one that way.
- **2026-12-28 · Pass 3 of PR 901, reviewer and fixer model opus.** The refresh of the published samples comes after this
  PR, here and in the plan. The plan's table for the owner now has a row for each question of section 10.
