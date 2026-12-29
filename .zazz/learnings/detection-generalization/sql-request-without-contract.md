# SQL records judged without a driver contract

**Finding.** A request that carries nothing from a driver contract gave the same outcome as the contract request on 131 of 164
records. It missed its pass rule by one lost true finding. Adding a sentence about the one missed case made things worse;
a later statement about where the value lands helped that form, but it was false for ordinary programs and was
[removed on 2026-12-28](facts-in-requests.md). This supports
[sending a reading limit as code](../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite) and
[a request for one purpose](../../standards/decision-model-requests.md#a-request-for-one-purpose).

2026-11-26, Gemini `gemini-decision-1`, development samples. How the records are found is in
[SQL driver independence](sql-driver-independence.md). "Today" means before
[specification 21](../../specifications/scan/detection-generalization/21-sql-text-records.md), which put this request into the
scanner for records with no contract. Contract records keep their own request.

## The comparison

The first paid comparison (2026-11-26, Gemini `gemini-decision-1`, SQL family only, about 280 requests). The records are the
ones the contracts make today. Each was judged twice: with today's contract request, and with a request that sends no
contract text, no binding evidence and no blocker. Evidence: `_test-findings/detgen-sql-origin/runs-judged/` (reports,
traces, `PASS-RULE.md` written before the first request) and `ov-judge/` (the overlay).

### The driver-free request

Protocol `sql-text-operation-v1`, modelled on protocol v2 for MongoDB. It sends notes on SQL as a query language
that name no driver; the entry note where one exists; the call; the request values; the handler, the functions the values
pass through and the file of the call when it is under 16 KB; two closed questions (`operation`, `request_control`).
Protected needs `data_only` at 0.95 or more. Scanner blockers of the contract path are not applied.

| Sample | Records compared | Same outcome | Different |
|---|---:|---:|---:|
| vulnerable-flask-app, vuln-demo-app, vuln-nextjs, vuln-symfony, Juice Shop, oss-oopssec-store (counts only) | 27 | 27 | 0 |
| ThreatByte | 29 | 16 | 13 |
| DVWA (75 sent driver-free, 53 by contract; 33 not sent either way) | 108 | 88 | 20 |
| vulnpy, driver-free only; all 78 injectable by construction | 78 | 78 Confirmed | |

### The 33 disagreements, each labelled from the source

| Contract request | Driver-free request | Records | Truth | Reading |
|---|---|---:|---|---|
| Confirmed | Review | 1 | Injectable | `sqli/source/medium.php`: the value is escaped and placed unquoted. Answered `data_only` at 0.74. **A true finding lost** |
| Confirmed | Review 4, Protected 1 | 5 | Safe | `login.php`, `xss_s` medium and high: escaped inside a quoted literal. Five false findings of the contract request gone |
| Review, blocked | Confirmed | 2 | Injectable | `bac` low and medium: `X-Forwarded-For` inside a quoted literal of an `INSERT`. Two true findings gained |
| Review, blocked | Confirmed | 3 | Not a request injection | `bac`: the session user name concatenated into the text. The request listed a session value as a request value |
| Review | Protected | 2 | Safe | A digits check with `intval`; bound values |
| Protected | Review | 20 | Safe | `data_only` chosen at 0.62 to 0.94, below the floor. 12 in ThreatByte are plain bound values |

### Against the pass rule

1. *No true finding lost*: **failed by one record** (`sqli/source/medium.php:12`). The twin in `sqli_blind` was Confirmed.
2. *No injectable record Protected*: held.
3. *False findings not up*: held, 3 against 5, and of a different kind.

### What it shows

- **The contract is not what makes most SQL records judgeable.** With no contract text, 27 of 27 records in six samples and
  78 of 78 in vulnpy have the right outcome, including eight safe controls whose request data is only in bound values. The
  judge read the placeholder and the separate argument from the source.
- **Whole categories of scanner blocker were not needed by a reader.** The contract path withholds 22 DVWA records before
  sending (`php_loop_unresolved`, `storage_origin_unresolved`). Sent, two are true findings. Again,
  [a limit of the scanner is not a limit of a reader](../../standards/scan-design.md#facts-are-true-of-the-lines-they-cite).
- **The contract request confirms escaped quoted literals; the driver-free one does not.** Five against none. The same
  sentence about escaping is the likely cause of the one loss: the model accepted escaping where there are no quotes.
- **Protected is weaker.** 20 safe records fell to Review because the answer was not certain enough. The 0.95 floor was set
  for MongoDB documents; it was not tuned here. The weight left over went to `statement_text` in 40 of 44 such answers.
- **The request must say what kind of value it lists.** A session value sent as a "request value" was judged as one.
- **The requests are a quarter of the size where the handler is a function** (median 4 to 9 KB against 15 to 36 KB). On
  DVWA, whole included files make them 14 KB against 26 KB.

**How firm.** One run, one model, one wording. These are development samples. The 131 agreements were not labelled one by
one, so an outcome both requests share can still be wrong. DVWA and ThreatByte carry every disagreement; the other samples
are easy. The policy floor and the question were written once and not iterated.

## Round 2: one fix kept, one reverted

104 requests (DVWA 75, ThreatByte 29), pass rule written first. Two changes in one request version:

| Change | Result | Keep |
|---|---|---|
| Session and database values sent as `stored_values`; a record with only stored values is Review by policy | The three session records are no longer Confirmed. Both `X-Forwarded-For` findings stayed Confirmed. ThreatByte Protected went from 12 to 15 of 24 | **Yes** |
| "Escaping does not help outside a quoted literal" written into the `statement_text` and `data_only` choices | The target (`sqli/source/medium.php:12`) stayed `data_only` at 0.75, and two near twins that were Confirmed fell to Review (0.68 to 0.32, 0.62 to 0.46 for `statement_text`) | **No**, reverted |

- **Round 2 failed its pass rule**: three true findings in Review against one in round 1. No injectable record is Protected.
- **The escaped, unquoted number is a weak answer for this model, not a missing sentence.** The same call at the same line
  is Confirmed in one entry and Review in another, and a wording change moved two of five such records. Again,
  [a wording change](request-wording-and-agreement.md) reshuffles the weak answers and need not hit its target.
- **Today's contract request confirms all of them**, and also confirms the five escaped *quoted* values, which are safe. It
  does not tell the two cases apart either; it answers "vulnerable" to both.
- The five escaped quoted records stayed out of Confirmed in both rounds (two are now Protected, correctly).

**State of the overlay after round 2:** round 1 wording with `stored_values`. That combination was not sent as such.

## The Protected floor, from the answers collected

No new request. All `data_only` answers of the driver-free request for a record with a request value: 79 on a safe record,
3 on an injectable one (the `sqli` medium records, at 0.48, 0.67 and 0.75).

| Floor for Protected | Safe records Protected, of 79 | Injectable records Protected |
|---:|---:|---:|
| 0.95 (in use) | 43 | 0 |
| 0.90 | 58 | 0 |
| 0.85 | 67 | 0 |
| 0.80 | 74 | 0 |
| 0.76 | 76 | 0 |
| 0.70 | 76 | 1 |

- **A lower floor would keep most safe records Protected**: 0.85 keeps 67 of 79 with 0.10 above the worst wrong answer.
- **It is not a reason to lower it yet.** Three wrong answers in one run, one model and one wording set that margin, and
  certainty is still not correctness: on the MongoDB lab a wrong answer reached 0.98. The lowest safe answers (0.65) are plain bound values in
  ThreatByte, below the highest wrong one (0.75), so no floor separates the two.
- The floor is a cost setting, not an accuracy fix. What would move it is the injectable answers leaving `data_only`.

## Next steps written then, and their state

| Step, 2026-11-26 | State, 2026-12-15 |
|---|---|
| The escaped, unquoted case needs evidence, not wording: record whether the value sits inside quotes in the statement text and send that, on the six `sqli` medium records | Done, and removed on 2026-12-28 because it was false for ordinary programs: [where the value lands](facts-in-requests.md#where-the-value-lands-in-sql-text-2026-11-26-removed-2026-12-28) |
| Set the Protected floor from the answers collected (the weight below 0.95 goes to `statement_text` on plain bound values) | Not done. The floor is still 0.95 |
| The loop gap that withholds records | Done in [specification 20](../../specifications/scan/detection-generalization/20-sql-flow-wide-limits.md): the two real findings are Confirmed by the contract request, with one new false finding on Gemini. Its pull request was closed; the change reached `stage` with PR #56 |
| Build the recorder for drivers with no contract | Done: [records made with no contract](sql-driver-independence.md#records-made-with-no-contract-judged) |
