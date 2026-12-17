# Judge model comparison: Gemini and gpt-6-luna

2026-11-26 to 2026-12-16. What was measured when the same requests were judged by OpenAI `gpt-6-luna` and Gemini `gemini-decision-1`.
Supports [measure a change on the judge that runs it](../../standards/decision-model-requests.md#measure-a-change-to-a-request-or-question)
and [one judge per scan](../../standards/scan-design.md#one-judge-per-scan). [Results](../../evaluation/detection-generalization-results/19.md) own the tables; this page owns the reading.
The first table applies to native MongoDB driver records only.

## The finding

**On the native-driver lab Gemini was more accurate than gpt-6-luna on identical requests.** For other applications and
families the evidence is [below](#four-applications-all-families-with-a-label-2026-12-15) and limited. Since 2026-12-16
`gemini-decision-1` is the standard model, by the owner's decision on [eleven applications](#eleven-applications-all-families-2026-12-16).

| Same requests | gpt-6-luna | Gemini |
|---|---|---|
| Lab, protocol v1: found of 57, false of 71 | 46, 17 (73%) | 50, 7 (88%) |
| Lab, protocol v2, each adapter's own choice order: found of 57, false of 71 | 46, 15 (75%) | 52, 4 (93%) |
| Lab, protocol v2, choices in Gemini's order | 43, 10 (81%) | 52, 4 (93%) |
| NodeGoat, protocol v2: true found of 3, safe Confirmed of 4 | 2, 1 | 3, 1 |
| Vulnerable route marked Protected, any scanner run | 0 | 0 |

The percentage is the share of Confirmed routes that are vulnerable.

## Juice Shop, all families (2026-11-27)

On one full Juice Shop scan each, with identical evidence, Gemini found 36 of 41 keyed positives and `gpt-6-luna` 41 ([run record](../../evaluation/gemini-sample-runs-20261127.md#juice-shop-model-or-scanner)). A `gpt-6-luna` rerun on the same scanner reproduced the published report byte for byte, so the gap is the model. Four of the five rows are mass-assignment writes of an owner foreign key (`UserId`) that the request carries only as a name hint; `gpt-6-luna` called them privileged at 0.07 to 0.64, Gemini not sensitive at 0.52 to 0.74. Where the evidence leaves a question open, the two models fall on different sides of it; adding the source fact is the fix, not choosing the model.

## Four applications, all families with a label (2026-12-15)

245 original requests of scanner build `38642830`, in the form the Gemini adapter sends, were sent once and judged by the scanner's own policy offline.
The `gpt-6-luna` answers are the saved ones from the same evidence. Counts are Confirmed findings. A lab row is a route.

| Application | Label | Records | `gpt-6-luna` | Gemini |
|---|---|---:|---:|---:|
| Lab, JavaScript | True | 72 | 69 | 70 |
| | False | 77 | 13 | 3 |
| DVWA, PHP | True | 40 | 37 | 36 |
| | False | 9 | 9 | 3 |
| vulnerable-node, JavaScript | True | 12 | 12 | 12 |
| ThreatByte, Python | True | 7 | 5 | 5 |
| | False | 1 | 0 | 0 |
| **All** | **True** | **131** | **123** | **123** |
| | **False** | **87** | **22** | **6** |

- **On the lab: the same recall within one route (70 against 69 of 72), and 3 false findings against 13.**
- **Outside the lab recall can hardly favor Gemini.** True and false records there were both chosen among what `gpt-6-luna`
  confirmed or called poor practice. The totals carry that bias.
- Gemini confirmed no false finding in these records that `gpt-6-luna` did not.
- **No true finding was Protected** by Gemini.
- **Gemini is surer when right.** Its confirmed true findings are below 0.70 in 10 of 113 answers, against 21 of 111. This leaves out
  the 17 DVWA records chosen because `gpt-6-luna` was weak on them.
- **Gemini is not stable near the line.** One neutral sentence changed the outcome of 5 of 54 weak records.
- Two of its four misses against `gpt-6-luna` are XSS findings it called vulnerable at 0.76 and 0.80. The policy sent them
  to Review because it answered the encoding question `unknown`, which contradicts the first answer.

**The switch rule fixed before the run fails.** It asked, in every application, for at most 2% fewer true findings and for
fewer false ones. DVWA lost one of 37. Two applications show no fewer false findings, because they have one false record
between them. A false finding that only Gemini makes outside the lab is not counted at all. Only one family has ten or more
false records: MongoDB on the lab. Juice Shop above still stands at 36 of 41 against 41.

## Eleven applications, all families (2026-12-16)

602 requests for each model, the same records of one scanner build. Both gave the same answer on 501 records. The others were labeled
from the source before the answers were shown. A mistake that both models make is not seen here.

| Where they differ | `gpt-6-luna` | Gemini |
|---|---:|---:|
| True weaknesses (19): Confirmed | 5 | 12 |
| Poor practice | 5 | 2 |
| Review | 9 | 3 |
| Protected, wrongly | 0 | 2 |
| Safe code (59): Confirmed, wrongly | 6 | 0 |
| Protected, rightly | 1 | 40 |

24 more are debatable; 19 of them are a cookie value printed on a DVWA page. One record of the table had the same own answer on both models;
only the answer about a neighboring record made its result different.

**The rule fixed before the run asked for no wrong Protected that only Gemini gives, and two records broke it.**

- `vuln-nextjs` `pages/secure/ssrf.js:26` compares the allowed host with the `Host` header, which the caller sets. One sentence in the SSRF
  guidance fixes it: the trusted host must come from the code or its configuration. With it all 3 wrong Protected of the test are gone and all 4
  safe ones stay. Of the 12 SSRF records of the eleven applications only this one changes.
  The new answer for this record is weak: "no restriction" at 0.55 against "incomplete" at 0.42.
  On `gpt-6-luna` the sentence helps some cases and hurts others. The test had JavaScript and Python only: no PHP check of a host was measured.
- `juice-shop` `routes/fileServer.ts:32` cannot leave its folder, so Protected is right for the question. Its real weakness is a check of the file ending that a
  null byte gets around, and no question asks for that
  ([issue 274](https://github.com/zazzcode/zazzles/issues/274)). Two sentences for the path guidance were tested and dropped: safe cases lost their protection.

The owner decided for Gemini with the second one open: until issue 274 is done, that weakness of Juice Shop is not shown.

## What makes the comparison fair, and what does not

| Point | Detail |
|---|---|
| Same bytes | Evidence and questions were identical. The adapters ordered the answer choices differently (Gemini's alphabetically, OpenAI's as written); with the order made the same the gap stayed: nine findings and six false positives |
| Protocol v1 was written against gpt-6-luna | Gemini was still better on it, so the v1 gap is not wording fit |
| Protocol v2 was tuned against Gemini | Part of the v2 gap may be wording fit. The same rewording cost gpt-6-luna five findings and cost Gemini none |
| One lab | 128 near-twin routes, read during development. On NodeGoat the two were about equal, each with one different false positive |
| One family | On 2026-11-26 no other family had been judged by Gemini. *Replaced by* [four applications](#four-applications-all-families-with-a-label-2026-12-15). Mongoose and MarsDB on their own contracts: 7 of 8 found and no false positive on Gemini |

## Other differences that matter for the work

- **Gemini repeats itself.** 128 lab requests sent twice gave 128 identical answers and probabilities. A difference between two
  variants on Gemini is an effect of the text. On gpt-6-luna about 6 of 128 weak answers move with any neutral change.
- **Both are text-sensitive.** See [request wording and agreement](request-wording-and-agreement.md).
- **Both make the same kind of false positive**: an update whose written keys the code fixes, answered `written_fields`.
- **Wrong answers are certain on both.** In a direct probe gpt-6-luna answered one vulnerable route `data_only` at 0.98.
  Through the scanner, in the adapter's own choice order, no vulnerable route was Protected.
- **Where both models confirm, the result is Gemini's.** The two give the same outcome on 100 of 128 lab routes. Both confirm
  45 vulnerable routes and 4 controls, and those four are exactly Gemini's four false positives. Using both adds nothing to
  using Gemini.
- **Choice order matters on gpt-6-luna.** Sorted, 43 found and 10 false; in written order, 46 and 15.

## How to use this

1. Fix the request and the question first. Both models moved more from that than from the swap: one model went from 16
   Confirmed to 47 on a request built for the question.
2. Then compare models on identical bytes, reading the wire request of each adapter.
3. Measure a wording on the model that will run it. A wording is not portable.
4. A scan uses one judge. Changing the project's judge needs every family measured on the new one, not this family alone.

**`gpt-6-luna` is safe and noisier** (measured 2026-11-26, 128 requests). On it no vulnerable route is
Protected, so the earlier concern about a wrong clear at 0.98 is closed. About one Confirmed in four is a safe control there.
The 93% holds only for a scan judged by Gemini. The series bar is 95%: for Gemini on a lab of near twins that is a difference of one
route, for gpt-6-luna it is not close.

## Not measured

- False findings that both models make outside the lab. The run over eleven applications labeled only the records where the
  two differ.
- Families with fewer than ten true or ten false records. Outside MongoDB and SQL most have one to five.
- Cost and speed side by side. The owner states the cost is equivalent (2026-11-26).
- A third model.
