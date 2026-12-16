# Scanner comparison — run record

**2026-11-24.** How the [scanner comparison](scanner-comparison.md) was produced.
The numbers live in that page and are not repeated here. This record gives the tools, the
inputs, the counting rules and the commands, so the tables can be reproduced.
Contract: [hardening lane, branch 2](../specifications/scan/juiceshop-nextjs-hardening-2.md).

The 2026-12-03 follow-ups score both providers against the existing keys for
[Juice Shop](fix-juiceshop-gaps-results.md#directory-and-document-reruns) and
[vuln-nextjs](fix-juiceshop-gaps-results.md#final-vuln-nextjs-paid-reruns).
The Juice Shop results record the Daybreak cases separately. The inputs below describe the
earlier comparison.

## Documents

| Document | Holds |
|---|---|
| [Scanner comparison](scanner-comparison.md) | The full results: one table per application, false positives, totals by class. The [short page for users](../../docs/scan/scanner-comparison.md) has the totals |
| [Semgrep results](semgrep-results.md) | Semgrep CE run identity, rule packs and hashes, results by rule |
| [Bearer results](bearer-results.md) | Bearer build and rule revision, results by rule |
| [Comparison history](comparison-history.md) | The 2026-10-31 and 2026-11-01 results and the authored-controls comparison |
| [Repeat protocol](bearer-comparison.md) | How a comparison run is set up |

## Inputs

| Application | Pin | Answer key | Code Scan report |
|---|---|---|---|
| OWASP Juice Shop | `f189f52` | `recall-gap-inventory/cases.json` (41 positives), [guide](juice-shop-detection-guide.md), and the committed key added in the summary | `a3-acceptance-juice-shop`, scanner `3318e27`, 84 requests |
| vuln-nextjs | `f5d47de` | The lab's `tests/expected-scanner-findings.json` (13 positives) | `a2-acceptance-vuln-nextjs`, scanner `ee777f4`, 27 requests |
| DVWA | `a1978a2` | `cases.json` (11 positives), [guide](dvwa-detection-guide.md) | `run-4266343441`, scanner `d368a68`, 205 requests ([published copy](../../docs/samples/dvwa/README.md)) |
| vuln-symfony | `086f81f` | `cases.json` (30 positives), [guide](vuln-symfony-detection-guide.md) | `run-1810616125`, scanner `8d97b93`, 84 requests ([published copy](../../docs/samples/vuln-symfony/README.md)) |

The Gemini column added on 2026-11-27, and the OopsSec and VulnPy rows, are recorded in the
[Gemini sample runs](gemini-sample-runs-20261127.md). In the table above, every Code Scan report is a judged run with OpenAI `gpt-6-luna`. The Juice Shop and vuln-nextjs
runs are the acceptance runs of hardening 3, recorded in the
[hardening results](juiceshop-hardening-results.md#hardening-3). The four upload candidates of
Juice Shop were judged in that run and are in Review; they are in no table.

Tool outputs are under `<DEV_ROOT>/zazzcode/zazzles/_test-findings/<application>/` in
`semgrep-20261124-1/` and `bearer-20261124-1/`. Curated copies with paths relative to each
sample root are committed under `docs/samples/<sample>/{semgrep,bearer}/20261124-comparison-01/`,
each with a `metadata.json` that gives the tool version, the rules and the result count.

**zizmor is not part of the comparison.** It was run on the four samples on 2026-11-24 and then
removed by the owner's decision: it audits GitHub Actions workflow files and does not read
application code, so it cannot be scored against application vulnerabilities.

## Counting rules

1. A row is a known vulnerability: a key row with expectation `positive`.
2. A tool result matches a row when it is in the row's file, its rule maps to the row's weakness
   class, and it is within three lines of the row's line. A row with no line matches on file and
   class. A result near two rows of one class belongs to the nearer one. The rule-to-class map
   is `RULE_CLASS` in [match-scanner-results.py](match-scanner-results.py).
3. Code Scan found a row when its judged outcome is Confirmed, or a practice finding where the
   table says so. A record in Review is a miss.
4. A false positive is a result on code that a key control or a source review shows to be safe.
   They are counted by location. Bearer's `logger_leak` and its `hardcoded_secret` results in
   test files are each one grouped row; the basis is in the
   [Bearer results](bearer-results.md) and the summary.
5. Any other result is unreviewed. It is counted and never called a false positive.

**Rows added to the Juice Shop table.** Eight documented Juice Shop vulnerabilities that a
compared scanner reported and the key did not hold: the open redirect, the profile-image SSRF,
the two code-execution routes, three file-read and file-write paths, and the committed signing
key. Each was read against the source before it was added. Hardening 3 made seven of them rows
of `cases.json` and added the read of another user's basket (`JS-AUTHZ-05`). The committed key
stays a row of the summary only: no analyzer owns it.

**False positives added by the hardening 3 run.** Two Code Scan records that the earlier run
did not report as findings were read against the source and are counted: the second record of
the like route (`routes/likeProductReviews.ts:50`) and the generated
`DELETE /api/Addresss/:id` (`server.ts:529`, behind the explicit handler at `:479`). Three
other records newly Confirmed in that run were read and are real: the read at
`routes/recycles.ts:12` (no authentication on `GET /api/Recycles/:id`) and the generated
deletes of `/api/BasketItems/:id` and `/api/Feedbacks/:id` (sign-in only, no owner test). They
are not key rows and are in no table.

**Corrections made by hand.** The control row `SYM-INFO-N01` is a whole-sample count, not a
location, and is left out of the false-positive table. Bearer's XSS result at
`routes/userProfile.ts:90` is the same output as the keyed row at `:101` and is counted once.

**Owner decisions of 2026-11-24.** The null-byte file read (`routes/fileServer.ts:32`) is not a
path-traversal row: the read cannot leave its directory. It left the Juice Shop table, and the
other scanners' path-traversal results on that line are counted with the three sibling handlers
as false positives. vuln-nextjs's redirect control is not counted as a Code Scan false positive:
its guard admits `/\\host`, so the report is correct.

**Broad Semgrep run and false-positive review of 2026-11-25.** The capability inventory below uses
the [broad run](semgrep-results.md#broad-run). New rule names were added to `RULE_CLASS` by what
each rule detects, before their locations were read; the focused Semgrep and Bearer scores are
unchanged by it. `JS-NOSQL-01` (`showProductReviews.ts:31-48`) and `JS-XSS-07`
(`userProfile.ts:34-104`) are counted as found by hand: the result covers the keyed line but starts
more than three lines above it. The committed key `JS-SECRET-01` is also counted by hand, as before.
Earlier counting rule 5 left results outside the key unreviewed; they are now sorted, and the false
positives of each tool are in [scanner-false-positives.json](scanner-false-positives.json).

**Juice Shop key extended on 2026-11-25.** The comparison's Juice Shop table grew from 42 to 75 rows.
The [33 rows](juice-shop-comparison-rows.json) are not in `cases.json`, which stays Code Scan's own
key, so `match-scanner-results.py` does not score them. Their cells were set by hand from every
result within three lines of an anchor whose rule reports the row's weakness. The inclusion rule was
fixed before scoring: a distinct weakness in first-party code that one of the 116 documented
challenges, a `vuln-line` marker, the detection guide or any scanner points to. Left out: puzzles,
seeded passwords, outdated components, contract snippets, rows already keyed, and undecided cases.
`JS-X-XSS-09` is the review row `JS-XSS-08` of `cases.json`, and `JS-X-DOS-01` its excluded row
`JS-DESER-X01`; both are documented challenges, so they count as rows here. `JS-HASH-02` is counted
as found for Semgrep and Bearer, whose hardcoded-key results describe its constant key. The rows and
cells were set by the agent that ran the comparison. The 13 rows where an existing analyzer fell short were
then read against source by a second session on 2026-11-25, and the first session rechecked the seven it
questioned. `JS-X-UPLOAD-01` was removed (the server does enforce a size) and kept as a control, two rows
changed class, one is a poor practice and three causes were corrected. The other 21 rows and their cells have
not been checked independently.

## Reproduce

```bash
# Code Scan outcomes per key row. reports.json maps each application to its judged report.
python3 .zazz/evaluation/recall-gap-inventory/check.py reports.json \
  --lab <DEV_ROOT>/zazzcode/vuln-nextjs --judged --json check.json

# One application's rows and each tool's results.
T=<DEV_ROOT>/zazzcode/zazzles/_test-findings
python3 .zazz/evaluation/match-scanner-results.py check.json juice-shop <DEV_ROOT>/juice-shop/ \
  semgrep=$T/juice-shop/semgrep-20261124-1/results.json \
  bearer=$T/juice-shop/bearer-20261124-1/results.json \
  --cases .zazz/evaluation/recall-gap-inventory/cases.json

python3 .zazz/evaluation/test_match_scanner_results.py

# Count the reviewed false positives and check that each tool reported each location.
python3 .zazz/evaluation/count-scanner-false-positives.py config.json
```

`VULN` lines are the table rows. A `SAFE` line with a tool result is a false positive of that
tool. The list after it is the unreviewed remainder by rule.

## Capability inventory

What each scanner demonstrated on these four applications. A cell is the number of known
vulnerabilities found out of those keyed. "No keyed case" means no run exercised the class, so
nothing is claimed for any scanner.

| Weakness class | In answer key | Code Scan | Semgrep CE | Bearer |
|---|---:|---:|---:|---:|
| Cross-site scripting | 19 | 18 | 3 | 5 |
| Missing authorization | 16 | 13 | 0 | 0 |
| SQL injection | 10 | 10 | 10 | 7 |
| Insecure configuration | 10 | 8 | 5 | 4 |
| Mass assignment | 7 | 7 | 0 | 0 |
| Path traversal | 7 | 7 | 1 | 2 |
| Code and template injection | 6 | 6 | 4 | 4 |
| Information exposure | 5 | 3 | 1 | 1 |
| OS command injection | 5 | 5 | 5 | 2 |
| NoSQL injection | 4 | 4 | 3 | 0 |
| Server-side request forgery | 4 | 4 | 0 | 1 |
| Unrestricted file upload | 2 | 2 | 0 | 0 |
| Business logic | 4 | 0 | 0 | 0 |
| Weak password hashing | 3 | 3 | 3 | 3 |
| Account enumeration | 3 | 3 | 0 | 0 |
| Open redirect | 3 | 3 | 1 | 2 |
| Hardcoded secret | 3 | 0 | 3 | 1 |
| Authentication flaws | 3 | 0 | 0 | 0 |
| Weak password recovery | 2 | 1 | 0 | 0 |
| Rate limits and CAPTCHA | 2 | 0 | 0 | 0 |
| Input validation | 3 | 0 | 0 | 0 |
| Sensitive data in logs | 1 | 1 | 0 | 0 |
| Cross-site request forgery | 1 | 0 | 0 | 0 |
| XML external entities | 1 | 0 | 0 | 0 |
| Token verification | 1 | 0 | 0 | 0 |
| Resource exhaustion | 1 | 0 | 0 | 0 |
| Weak cryptography | 1 | 0 | 0 | 0 |
| Race condition | 1 | 0 | 0 | 0 |
| Unsafe deserialization | 1 | 1 | 1 | 1 |
| **Total** | **129** | **99** | **40** | **33** |
| Prototype pollution, argument injection | No keyed case | — | — | — |

| Capability | Code Scan | Semgrep CE | Bearer CLI |
|---|---|---|---|
| Languages run here | JavaScript, TypeScript, PHP | The same | The same |
| Flow across files and through stored values | Yes: the stored and cross-tier XSS rows and the helper-held SQL rows depend on it | No in CE; cross-function and cross-file taint is Semgrep Pro, not run | Not shown: it found no row that needs it |
| Access rules read from framework configuration and middleware | Yes: the authorization, mass-assignment and enumeration rows depend on it | No such rule fired | No such rule fired |
| Reviewed false positives, a lower bound | 13 | 93 | 73 and two grouped rules |
| Committed secrets | No analyzer | Found the keyed row | Found the keyed row |
| Infrastructure files (Terraform, package-manager policy) | Dockerfile, web-server and cron files for PHP projects | Terraform and npm/pnpm rules fired | None fired |
| Output | JSON, HTML, SARIF | JSON, SARIF, text | JSON; SARIF not produced in this run |

This replaces the capability inventory of 2026-10-31, which described a scanner with SQL, NoSQL
and XSS analysis only. Its text is in the [history](comparison-history.md).

## Limits

- The keys were written for Code Scan's evaluation and favor the classes it analyzes. Only the
  Juice Shop table was widened with what the other scanners surfaced.
- DVWA's key covers the low security level. Results on its medium and high levels are
  unreviewed.
- Three of the four Code Scan columns come from runs recorded before this comparison.
- No finding of any scanner was confirmed at run time.
