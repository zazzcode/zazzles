# vuln-nextjs JavaScript and TypeScript lab

[All samples](../README.md) · [Project home](https://github.com/zazzcode/vuln-nextjs) ·
[Detection guide](../../../.zazz/evaluation/vuln-nextjs-detection-guide.md)

vuln-nextjs is the project’s maintained Next.js sample for JavaScript and TypeScript. The lab
includes the Pages Router application and fixture suites that cover particular weaknesses.
Each published report records the lab revision, scan scope and expected cases so readers can
compare results as the lab grows.

## Published reports

| Scan scope | Lab pin and date | HTML | JSON | SARIF | Provenance and results |
|---|---|---|---|---|---|
| Full Pages Router app | `aeae20a` · 2026-12-31 | [HTML](https://zazzcode.github.io/zazzles/vuln-nextjs/findings.html) | [JSON](findings.json) | [SARIF](findings.sarif) | [Metadata](metadata.json) · [68 of 77 known vulnerabilities detected](#full-application-scan) |
| Prototype pollution fixture export | `f5d47de` · 2026-12-31 | [HTML](https://zazzcode.github.io/zazzles/vuln-nextjs/reports/prototype-pollution/findings.html) | [JSON](reports/prototype-pollution/findings.json) | [SARIF](reports/prototype-pollution/findings.sarif) | [Metadata](reports/prototype-pollution/metadata.json) · [14 of 15 in-scope cases Vulnerable](#prototype-pollution-fixture-scan) |

Both scans used the scanner on `stage` at `986f079b0` (exact parity with the 2026-12-24 `676776b3d` baseline) and Google Gemini `gemini-decision-1`.
[Run record](../../../.zazz/evaluation/code-scan-sample-runs-20261224.md)

| Report | Entries | Records | Vulnerable | Exposed | Poor practice | Protected | Review | Requests | Input tokens |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Full application | 196 | 447 | 73 | 0 | 2 | 35 | 337 | 168 | 440,412 |
| Prototype pollution fixtures | 26 | 65 | 14 | 0 | 0 | 2 | 49 | 21 | 55,305 |

The files of the earlier reports are kept as test data: [application](../../../scan/testdata/saved-reports/vuln-nextjs/findings.json) ·
[fixtures](../../../scan/testdata/saved-reports/vuln-nextjs/reports/prototype-pollution/findings.json).

## Full application scan

The lab at `aeae20a` has 77 known vulnerabilities in code: the 13 of `f5d47de`, 57 MongoDB cases and 7 cookie settings. 109 examples are labelled safe.

- **Detected: 68 of 77.** All 13 older ones and 55 of the 57 MongoDB cases. 54 are reported in the route file itself, and 14 only in shared code that the route calls.
- **Not detected:** the 7 cookie settings `COOKIE-001` to `COOKIE-007`, and `MONGO-002` and `MONGO-051`, which are not Confirmed.
- **False positives: 3.** `pages/api/mongo/articles/topic.js:8`, `pages/api/workshop/stats/export.js:7`, and the query at `lib/workshop/queries.js:4` when the safe route `pages/api/workshop/desk/load.js` calls it.
- **Three examples labelled safe are not safe, and need a fix in the lab.** `pages/api/workshop/people/finder.js` lets the client set the whole filter, and Code Scan confirms it. `pages/secure/redirect.js` lets `/\host` pass, and
  `pages/secure/ssrf.js` trusts the `Host` header. Both are in Review.
- **Shared code and middleware:** 9 cards with 9 places in functions that two or more entries reach. 8 of them are Vulnerable.
- Records in Review are not findings: Code Scan did not decide them.

Code Scan's MongoDB support was built with these cases, so this is not a neutral test.
[Every place with its verdict](../../../.zazz/evaluation/vuln-nextjs-places-20261224.json) · [script](../../../.zazz/evaluation/score-vuln-nextjs.py)

### Full application scan of `f5d47de` on 2026-12-24

The same scanner and model on the revision before the MongoDB and cookie cases: 40 entries, 57 records, 13 Vulnerable, 9 Protected and 35 in Review, with 27 requests. All 13 known vulnerabilities were Vulnerable, and no
safe control was a finding.

### Full application scans of 2026-12-03

Both paid reruns of lab revision `f5d47de` used scanner `b07fe54b` on 2026-12-03.
Each ran all analyzers with that day's scanner defaults and produced 54 records across 37 entries.
The sample published then used Gemini.

| Decision model | Keyed positives Vulnerable | Poor practice | Protected | Review | Requests | Input tokens |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Google `gemini-decision-1` | 13/13 | 0 | 10 | 31 | 27 | 125,507 |
| OpenAI `gpt-6-luna` | 13/13 | 1 | 9 | 31 | 27 | 121,218 |

Both runs had zero provider failures, zero retries and zero Not applicable records. Luna's
Poor practice record is the redirect labeled as a safe control in the lab key. Gemini kept that claim in Review and
classified the same-origin outbound request control as Protected. Source review of the
redirect agrees with Luna's finding, so the comparison counts zero reviewed false positives
for each model.
[Run details](../../../.zazz/evaluation/fix-juiceshop-gaps-results.md#final-vuln-nextjs-paid-reruns) ·
[Scanner comparison](../../scan/scanner-comparison.md#vuln-nextjs)

### Full application scan of 2026-11-24

The 2026-11-24 full scan of lab revision `f5d47de` used OpenAI `gpt-6-luna` with scanner `ee777f4`
(PR #50, [results](../../../.zazz/evaluation/juiceshop-hardening-results.md#judged-runs-1)). These
are static source judgments, not runtime exploit confirmation.

- 37 entries, 54 analysis records: **13 Confirmed, 1 practice finding, 9 Protected, 31 Review**.
- 27 requests, 27 completed assessments, 121,218 input tokens. No provider failures.
- All 13 expected in-scope cases are Confirmed. The stored XSS case `XSS-002` was a practice
  finding in the previous report.
- The practice finding is the lab's redirect control, `pages/secure/redirect.js`. It is a correct
  report: the guard `/^\/[^/]/` admits `/\host`, so the control needs a fix in the lab.

[Comparison with Semgrep CE and Bearer](../../../.zazz/evaluation/scanner-comparison.md#vuln-nextjs)

<a id="current-report-rebuilt-2026-11-19"></a>

### Full application scan of 2026-11-19

The 2026-11-19 full scan at `ea10efb` used OpenAI `gpt-6-luna` with the model-assisted evidence resolution
scanner (`50d4a8f`, [results](../../../.zazz/evaluation/model-resolution-results.md)). The reference checkout stayed clean. These are static
source judgments, not runtime exploit confirmation.

- 37 entries, 54 analysis records: **12 Confirmed, 35 Review, 7 Protected**.
- 27 requests, 27 completed assessments, 132,645 input tokens. No provider failures.
- All 13 expected in-scope cases were found. Twelve were Confirmed, including the two code
  injection cases and open redirect. The stored XSS case `XSS-002` was a practice finding.
- None of the 16 scored controls produced a finding.

<a id="previous-report-published-2026-11-16"></a>

### Earlier full application scan

The 2026-11-16 scan used the same lab pin, with Next.js 13 Pages Router, PGlite, zod and
DOMPurify. The reference checkout stayed clean during this evaluation.

- 36 entries, 50 analysis records: **10 Confirmed, 33 Review, 7 Protected**.
- 42 completed OpenAI `gpt-6-luna` assessments: 10 Confirmed, 7 Protected, 25 inconclusive.
  All implemented analyzers were included, including standalone input validation (177,900 input tokens).
- 8 unassessed API data-transfer observations remain visible; these have no rendering claim to judge. No provider failures. 5 separate practice observations.

All 10 supported required positives are Confirmed: three SQL, one command, one path, one SSRF and
four XSS cases. Of 14 supported safe-control source rows, 6 are Protected, 6 remain Review and 2
React-text outputs produce no record; none is red. The seventh Protected report record is the
parameterized SQL operation in `pages/api/xss/comments.js`, rather than another safe-control row.

The fresh run `run-2372184294` used 42 paid requests and replayed 42/42 exactly. Publication replaces
only the JSON root with the public sample label and exports HTML/SARIF offline. No target execution.
Metadata records the original JSON hash and assessment usage.

## Prototype pollution fixture scan

The scan of 2026-12-24 read the lab's CWE-1321 fixture export at `f5d47de`. The fixtures are TypeScript text files in the lab.
Its export command writes them as one Next.js 13 project with a lockfile that pins Lodash 4.17.4,
`dset` 3.1.3 and `merge-deep` 3.0.2:

```bash
node scripts/export-prototype-pollution-fixtures.mjs --combined
```

These are static source judgments. The lab separately confirms each fixture's label by running
it in Node with its payload.

- No false positive and no false Protected against the lab's ground truth.
- 21 records of prototype pollution were sent to the model. The other 44 are observations with no claim to send, and stay in Review.
- **Changed since the report of 2026-11-21** (`gpt-6-luna`, lab `8d26f52`): the safe `guarded.ts` is now Protected and was in Review. The safe `deny-path.ts` is now in
  Review and was Protected. Two more records, both in Review, are for functions without a name: `app/api/flags/route.ts:7` and `lib/tiny-merge.ts:4`.

### Prototype pollution records against the ground truth

| Source | Exploitable | Scanner path | Outcome |
|---|---|---|---|
| `pages/api/merge.ts`, Lodash `merge` 4.17.4 | Yes | Raw | Confirmed vulnerability |
| `pages/api/lodash-set.ts`, Lodash `set` 4.17.4 | Yes | Raw | Confirmed vulnerability |
| `pages/api/lodash-defaults-deep.ts`, Lodash `defaultsDeep` 4.17.4 | Yes | Raw | Confirmed vulnerability |
| `pages/api/lodash-zip.ts`, Lodash `zipObjectDeep` 4.17.4 | Yes | Raw | Confirmed vulnerability |
| `app/api/settings/route.ts`, nested computed write | Yes | Raw | Confirmed vulnerability |
| `pages/api/deep-merge.ts`, merge over `Object.getOwnPropertyNames` | Yes | Raw | Confirmed vulnerability |
| `pages/api/set-path.ts`, array path | Yes | Raw | Confirmed vulnerability |
| `pages/api/unflatten.ts`, dotted keys | Yes | Raw | Confirmed vulnerability |
| `pages/api/reduce-path.ts`, regular-expression split and `reduce` | Yes | Raw | Confirmed vulnerability |
| `pages/api/deny-path-partial.ts`, deny-list for `__proto__` only | Yes | Raw, `constructor` open | Confirmed vulnerability, bypass identified |
| `pages/api/preferences.ts`, slot created when absent | Yes | Raw | Confirmed vulnerability |
| `pages/api/vendored.ts`, library source kept in the repository | Yes | Raw, write in `lib/tiny-merge.ts` | Confirmed vulnerability |
| `app/api/profile/route.ts`, bracket-flattened keys | Yes | Raw | Confirmed vulnerability |
| `app/api/flags/route.ts`, `reduce` merge | Yes | Raw | Confirmed vulnerability |
| `pages/api/set-path-compared.ts`, comparison without a type test | Yes | Review | Review |
| `pages/api/deny-path.ts`, whole-path deny-list | No | Guarded | Review |
| `pages/api/set-path-checked.ts`, type test and deny-list | No | Guarded | Protected |
| `pages/api/guarded.ts`, per-level key guard | No | Guarded | Protected |
| `pages/api/preferences-known.ts`, write behind a `Map` lookup | No | Review | Review |

Fourteen of the fifteen exploitable sources with a record are Confirmed vulnerability records. The fifteenth,
`set-path-compared.ts`, stays in Review: its guard compares array parts without a type test, the
scanner does not credit it, and it does not claim the bypass either. `deny-path.ts` is safe and
stays in Review because the model answered that the guard does not cover every path, which contradicts the
recorded guard. `preferences-known.ts` is safe behind a lookup the scanner does not read.

### Sources without a record

| Source | Exploitable | Why there is no record |
|---|---|---|
| `pages/api/dset.ts`, `dset` 3.1.3 (CVE-2024-21529) | Yes | Known gap: an installed dependency other than Lodash. A dependency audit reports it |
| `pages/api/merge-deep.ts`, `merge-deep` 3.0.2 (CVE-2021-26707) | Yes | The same known gap |
| `pages/api/parse.ts`, JSON parsing | No | No write |
| `pages/api/read-path.ts`, read-only walk | No | No write |
| `pages/api/shallow.ts`, one-level copy | No | No write to a prototype |

The patched pins (Lodash 4.17.21, `dset` 3.1.4, `merge-deep` 3.0.3) are separate lab projects,
because one lockfile resolves one version. Their Lodash calls have no record in an offline scan.

## Results of other scanners (2026-12-24)

On the lab at `aeae20a`, with 77 known vulnerabilities:

| Scanner | Known found | False positives | Results | Distinct places | Data |
| --- | ---: | ---: | ---: | ---: | --- |
| Semgrep CE | 12 | 9 | 31 | 23 | [Results](semgrep/20261224-balanced-rules-02/results.json) · [Provenance](semgrep/20261224-balanced-rules-02/metadata.json) |
| OpenGrep | 12 | 9 | 32 | 23 | [Results](opengrep/20261224-balanced-rules-02/results.json) · [Provenance](opengrep/20261224-balanced-rules-02/metadata.json) |
| Bearer | 11 | 6 | 24 | 22 | [Results](bearer/20261224-balanced-rules-02/results.json) · [Provenance](bearer/20261224-balanced-rules-02/metadata.json) |
| CodeQL, out of the box | 11 | 0 | 16 | 16 | [Results](codeql/20261224-security-extended-01/results.json) · [Provenance](codeql/20261224-security-extended-01/metadata.json) |
| CodeQL, tuned | 6 | 2 | 49 | 43 | [Results](codeql/20261224-tuned-01/results.json) · [Provenance](codeql/20261224-tuned-01/metadata.json) |

Semgrep CE, OpenGrep and Bearer ran with the [balanced rules](../../scan/scanner-comparison.md#how-the-rules-were-balanced) of the scanner comparison. Tuned CodeQL is counted without the rules that the comparison
switches off, which leaves 28 places. [Setup](../../../.zazz/evaluation/scanner-test-configuration.md#runs-of-2026-12-24-on-vuln-nextjs-and-threatbyte) ·
[every place with its verdict](../../../.zazz/evaluation/vuln-nextjs-places-20261224.json)

- **Tuned CodeQL finds 5 fewer than CodeQL out of the box** because of the switched-off rules. They report the file read, the outgoing request and three MongoDB cases here, and with them it finds 11 too. They were switched off because they were
  mostly wrong on the other applications.
- **MongoDB:** the other scanners detect 1 to 3 of the 57.

The same day, on the lab at `f5d47de` with 13 known vulnerabilities:

| Scanner | Known found | False positives | Results | Distinct places | Data |
| --- | ---: | ---: | ---: | ---: | --- |
| Semgrep CE | 10 | 5 | 25 | 17 | [Results](semgrep/20261224-balanced-rules-01/results.json) · [Provenance](semgrep/20261224-balanced-rules-01/metadata.json) |
| OpenGrep | 10 | 5 | 26 | 17 | [Results](opengrep/20261224-balanced-rules-01/results.json) · [Provenance](opengrep/20261224-balanced-rules-01/metadata.json) |
| Bearer | 10 | 4 | 19 | 17 | [Results](bearer/20261224-balanced-rules-01/results.json) · [Provenance](bearer/20261224-balanced-rules-01/metadata.json) |

- **Missed there:** Semgrep CE and OpenGrep miss the file read, the outgoing request and the open redirect. Bearer misses the file read, the open redirect and the code injection at `pages/vulnerable/eval-injection.js`.
  [Every place with its verdict](../../../.zazz/evaluation/added-scanner-places-20261224.json)
- **Older results** of November, with fewer rules: 7 of 13 for Semgrep CE and for Bearer. [Comparison](../../../.zazz/evaluation/scanner-comparison.md#vuln-nextjs)

## Living expectations and limits

For the full application scan, the source of truth is the lab’s
[`tests/expected-scanner-findings.json` at the report pin](https://github.com/zazzcode/vuln-nextjs/blob/aeae20a/tests/expected-scanner-findings.json),
generated from `lib/catalog.json`. Re-pin and re-evaluate changed source before publishing new results.
A safe control applies to the weakness named by its key. The fixture export has its own
[lab expectations](https://github.com/zazzcode/vuln-nextjs/blob/f5d47de/docs/vulnerabilities/prototype-pollution.md)
and [prototype pollution coverage limits](../../scan/detection-capabilities/prototype-pollution.md).

Dependency auditing for `SCA-001` is outside the scored cases. The nested React2Shell App Router
target is a separate project. Try/catch flow, child-component props and some other entry forms
remain bounded. [Next.js support](../../scan/nextjs-support.md)

These are static source judgments, not runtime exploit confirmation or exhaustive recall. Follow the
[reference policy](../reference-policy.md); repair an independent copy, leaving references unchanged.
Source excerpts belong to the upstream authors; the upstream license is preserved in
[UPSTREAM-LICENSE.txt](UPSTREAM-LICENSE.txt).
