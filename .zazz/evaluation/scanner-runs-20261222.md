# Scanner runs on seven samples — 2026-12-22

[Test configuration](scanner-test-configuration.md) · [Answer keys](answer-keys.md) · [Scanner comparison](scanner-comparison.md) ·
[Short page for users](../../docs/scan/scanner-comparison.md#runs-of-2026-12-22) ·
[Contract](../specifications/scan/scanner-comparison-six-samples.md)

Semgrep CE, OpenGrep, Bearer and CodeQL on seven sample applications. Semgrep CE, OpenGrep and Bearer are tuned. CodeQL is
shown out of the box and tuned. Code Scan's results are on [their own page](code-scan-runs-20261223.md).

**This page records the runs with all rules on.** Since 2026-12-23 the published table uses [balanced rules](#balanced-rules), which report far fewer
false positives.

## Known vulnerabilities found

Counted with the existing [rules](comparison-results.md#counting-rules).

**Key:** `Detected vulnerabilities` (`False positives`).

| Application | Known | Code Scan | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned |
|---|---:|---|---:|---:|---:|---:|---:|
| [OWASP Juice Shop](https://github.com/juice-shop/juice-shop) | 75 | 44 (5) | 21 (375) | 22 (378) | 15 (486) | 10 (34) | 13 (80) |
| [OSS OopsSec Store](https://github.com/kOaDT/oss-oopssec-store) | 13 | 13 (1) | 5 (160) | 6 (151) | 11 (160) | 0 (3) | 2 (54) |
| [DVWA](https://github.com/digininja/DVWA) | 11 | 11 (8) | 6 (101) | 8 (103) | 6 (48) | No PHP | No PHP |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) | 30 | 29 (1) | 8 (25) | 8 (25) | 7 (2) | No PHP | No PHP |
| [capital](https://github.com/Checkmarx/capital) | 21 | [0 (2)](code-scan-sample-runs-20261224.md#capital) | 4 (32) | 4 (32) | 1 (25) | 1 (0) | 2 (21) |
| [vulnapp-python](https://github.com/AquilaX-AI/vulnapp-python) | 55 | 18 (0) | 21 (8) | 21 (8) | 19 (5) | 21 (7) | 28 (9) |
| [vuln-django-play-plus](https://github.com/zazzcode/vuln-django-play-plus), our lab | 201 | 44 (2) | 63 (96) | 68 (103) | 39 (46) | 42 (29) | 49 (31) |
| [OWASP BenchmarkPython](#owasp-benchmarkpython), generated test cases | 452 | Not run | 197 (110) | 197 (111) | 206 (31) | 114 (156) | 256 (184) |

**False positives** are places (file and line) where the source shows that everything the scanner reported there cannot occur. All 2,977 reported
places in the first seven applications were reviewed: [how](#false-positive-review). For BenchmarkPython they are the safe cases of OWASP's key.

Every found row is listed, so each cell can be checked:
[Juice Shop, OopsSec Store, DVWA and VulnerableSymfony](javascript-php-samples-found-20261222.json) for Semgrep CE, OpenGrep and Bearer,
[CodeQL on Juice Shop and OopsSec Store](codeql-found-20261222.json), [capital and vulnapp-python](python-samples-found-20261222.json)
and [vuln-django-play-plus](django-lab-found-20261222.json).

### Cells decided by hand

- **Juice Shop, the same decisions as in the earlier comparison.** `JS-HASH-02` and `JS-SECRET-01` count for Semgrep, OpenGrep
  and Bearer, and `JS-NOSQL-01` for Semgrep and OpenGrep. `JS-XSS-07` counts for OpenGrep.
- **Juice Shop, CodeQL.** `JS-NOSQL-01`, `JS-NOSQL-02` and `JS-PATH-03` count, although CodeQL calls them code injection and
  template object injection. They are the same flaws at the same lines.
  **The `JS-X-SECRET-03` cell of tuned CodeQL is generous.** The row is the TOTP secret at `data/static/users.yml:151`. CodeQL reports
  the password on line 150, which is the same kind within three lines. Semgrep CE and OpenGrep report line 151 itself. Without it,
  tuned CodeQL has 12 on Juice Shop, not 13.
- **Juice Shop, added rows.** `JS-X-CONF-05`, `JS-X-SECRET-02` and `JS-X-SECRET-03` count for Semgrep CE and OpenGrep, as in the
  earlier comparison. Their CORS and secret rules report these rows, and the matcher has no class for those rule names.
- **Not counted.** `express-detect-notevil-usage` at `routes/b2bOrder.ts:23` is about an unmaintained package, not the code
  injection there. The rule `remote-property-injection` at `routes/currentUser.ts:31` does not describe the exposure there.
- **DVWA, OpenGrep.** `XSSR-001` and `XSSS-001` both count through one result on the shared page file
  `dvwa/includes/dvwaPage.inc.php`. The key gives that file as the place where both are printed, and one has no line.
  The path that OpenGrep shows starts at another page.
- **capital.** `CAP-07`, Redis without a password, counts for a rule about the exposed port. `CAP-15`, seeded passwords, counts for
  Semgrep and OpenGrep because of a token in an image URL on the same line. CodeQL reports the passwords themselves.
  **The `CAP-15` cell is generous.** The [key](capital-detection-guide.md#doubtful) says that this token is not a credential of the
  application. Without it, Semgrep CE and OpenGrep have 3 on capital, not 4.
- **vulnapp-python.** `VAP-09`, a container that runs as root, does not count for Semgrep's rule about the base image. `VAP-43`,
  template injection, does not count for Bearer's rule about raw HTML at that line. The secret rules report `portal/config.py:7`,
  which is `VAP-12`. The neighbours `VAP-11` and `VAP-13` do not count, because a result belongs to the nearest row.
  **The `VAP-43` cell is strict for Bearer.** The [key](vulnapp-python-detection-guide.md) says that this line is also reflected
  cross-site scripting, which is what Bearer's rule reports there. It is not counted because the row's kind is template injection.
  With it, Bearer has 20 on vulnapp-python, not 19.
- **One question for these cells.** `CAP-15`, `JS-X-SECRET-03` and `VAP-43` all follow the counting rule: file, kind and line. In the
  first two a result counts although it describes something else, and the third does not count although the result describes a
  real flaw of the row. The numbers follow the rule until the owner decides otherwise.

### How vuln-django-play-plus was scored

Its key gives a CWE for each row, so [score-by-cwe.py](score-by-cwe.py) matched results by the CWE that a rule states, with the same file
and line rules. A result that is nearest to a safe twin counts as a false positive.

- **The matching rules were fixed before any result was read.** That first scoring gave 53, 56, 35, 40 and 46 found, in the order of
  the table, and 13, 15, 12, 8 and 12 false positives.
- **Ten rules were then corrected**, because the CWE they state is not what they detect. Semgrep's Django ORM injection rules state
  CWE-203, for example. The corrections go by rule, so they count at safe twins too.
- **By origin,** the original application has 24 of the 201: Semgrep CE and OpenGrep found 9, Bearer 3, CodeQL 1 and 2.
- **No scanner found 113 of the 201.** Of the 27 on access control and mass assignment, only tuned CodeQL found one.

[Every matched row](django-lab-found-20261222.json)

The 53 to 46 and 13 to 12 above, and the false positives in [django-lab-found-20261222.json](django-lab-found-20261222.json), count the key's safe twins that were reported.
The table counts every false place, so its numbers are higher.

## False positive review

The owner asked on 2026-12-22 for the false positives of every application, each one confirmed in the source.
[Every verdict](false-positive-review-20261222.json) has the rules, a reason and the line that proves it.

| Application | Places reviewed | Real, but not in the key |
|---|---:|---:|
| Juice Shop | 1,364 | 223 |
| OopsSec Store | 467 | 51 |
| DVWA | 250 | 82 |
| VulnerableSymfony | 55 | 11 |
| capital | 180 | 5 |
| vulnapp-python | 88 | 6 |
| vuln-django-play-plus | 573 | 42 |
| **Total** | **2,977** | **420** |

**Rules, the same for every scanner**

- Each rule at a place gets one verdict: **real**, **false** (the claimed weakness cannot occur) or **practice** (the statement is true, but no attack
  follows from it, such as a missing version pin). A fourth, unclear, was allowed and not needed.
- The verdict is about what the rule claims. When a template escapes a value, an injection rule at that place is false, because it claims an attack
  that cannot happen. CodeQL's audit rules `untrusted-data-to-external-api` claim only that outside data reaches a library, so they are practice there.
  Places with a practice verdict and no real one: Semgrep CE 246, OpenGrep 248, Bearer 14, CodeQL 30 and tuned CodeQL 446.
- A place is a false positive for a scanner when all its rules there are false. Counting a place as soon as one rule is false, and none is real, would add at most
  3 to a cell, except for tuned CodeQL on vulnapp-python (17, not 9) and on vuln-django-play-plus (45, not 31).
- The answer key comes first. A place that counts as detected is never also a false positive, and code that the key lists as safe stays safe.
- Real places outside the key are more than three lines from every key row. They are places, not separate weaknesses: a password in ten
  test files is ten places. They are not added to the keys, because a key that is extended only from scanner results favors those scanners.

**How it was checked**

- **The reviewers were not told which places are in an answer key.** For 503 detections that were compared with the review, they had called the weakness real.
  For 11 they had not. Four are containers that run as root (`CAP-21`, `ORIG-024`), called practice. Seven are rows whose doubt the keys already
  record: `CAP-15`, `VAP-14` and `VAP-27`. All 11 stay detections.
- **A second reading** of 208 random places in the first four applications, by reviewers who did not see the first verdicts, agreed on 345 of 355
  counts of false positive or not. After reading the source, the lead corrected four verdicts, three of them because of this reading. The last three applications had no
  second reading, only the comparison with their keys.
- **The review of November** called 147 of these results false. 136 were judged false again. The path traversal reports at `routes/fileServer.ts:32` of Juice Shop were put back to
  false, because of the owner's decision of 2026-11-24. The others stay real or practice.
- **Limits.** Nothing was run. The packages of the applications were not installed, so what a library does is general knowledge. 128 places are Juice Shop's
  example snippets, and about 18 of those files were opened; the rest follow from the code that shows them as text.

These counts replace the earlier ones for capital, vulnapp-python and vuln-django-play-plus, which counted only results on code that the keys list as safe.

## Balanced rules

The owner asked on 2026-12-23 for a balance between detections and false positives, and preferred fewer false positives at the cost of a few detections.
[choose-balanced-rules.py](choose-balanced-rules.py) leaves out test files, and switches a rule off when it is
false at 3 places or more and at more than twice as many places as it is real.

| Application | Known | Semgrep CE | OpenGrep | Bearer | CodeQL, tuned |
|---|---:|---:|---:|---:|---:|
| Juice Shop | 75 | 18 (34) | 20 (33) | 11 (21) | 12 (14) |
| OopsSec Store | 13 | 3 (12) | 4 (15) | 10 (2) | 2 (7) |
| DVWA | 11 | 6 (14) | 8 (15) | 6 (43) | No PHP |
| VulnerableSymfony | 30 | 8 (6) | 8 (6) | 7 (2) | No PHP |
| capital | 21 | 4 (2) | 4 (3) | 1 (7) | 2 (2) |
| vulnapp-python | 55 | 21 (5) | 21 (5) | 19 (5) | 28 (8) |
| vuln-django-play-plus | 201 | 61 (31) | 66 (36) | 39 (41) | 48 (31) |
| BenchmarkPython | 452 | 197 (110) | 197 (111) | 206 (31) | 256 (184) |

- **CodeQL out of the box is not balanced**, because it shows GitHub's own setup. The same steps would give 73 (23) instead of 74 (73).
- **[Every rule switched off, every detection lost](balanced-rules-20261223.json)** and the counts with one application left out of the choice are in one file.
- **Checked with new scans.** The counts come from filtering the saved results. On 2026-12-23 Semgrep CE, OpenGrep and Bearer ran again on all seven applications
  with the final rules and without test files, and gave exactly the same rules, files and lines. CodeQL was not run again.
- **Setups that were compared, and how firm this is:** [learnings](../learnings/competitor-scanners/rule-tuning.md).

## Result counts

A count is not a score. Each cell is results / distinct file and line.

| Application | Pin | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned |
|---|---|---:|---:|---:|---:|---:|
| [OWASP Juice Shop](https://github.com/juice-shop/juice-shop) | `f189f52` | 771 / 587 | 778 / 592 | 675 / 667 | 93 / 91 | 297 / 248 |
| [OSS OopsSec Store](https://github.com/kOaDT/oss-oopssec-store) | `2d530ef` | 280 / 223 | 284 / 216 | 202 / 201 | 6 / 6 | 103 / 88 |
| [DVWA](https://github.com/digininja/DVWA) | `a1978a2` | 284 / 147 | 287 / 151 | 163 / 147 | No PHP | No PHP |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) | `086f81f` | 78 / 52 | 78 / 52 | 21 / 19 | No PHP | No PHP |
| [capital](https://github.com/Checkmarx/capital) | `70c0bfd` | 101 / 75 | 101 / 75 | 26 / 26 | 1 / 1 | 100 / 95 |
| [vulnapp-python](https://github.com/AquilaX-AI/vulnapp-python) | `700c477` | 75 / 45 | 81 / 47 | 29 / 25 | 29 / 28 | 125 / 63 |
| [vuln-django-play-plus](https://github.com/zazzcode/vuln-django-play-plus) | `70ea299` | 300 / 209 | 329 / 229 | 111 / 103 | 88 / 84 | 531 / 376 |

Each `metadata.json` under `docs/samples/<sample>/<scanner>/20261222-*/` has the counts by rule.

## OWASP BenchmarkPython

Added by the owner on 2026-12-22, with [its own table and discussion](../../docs/scan/scanner-comparison.md#owasp-benchmarkpython-2026-12-22).
Pin `f129148`, unmodified, scanned with the setups of the other applications. All scans finished with no lost file or timeout.

- **Scoring:** [score-owasp-benchmark.py](score-owasp-benchmark.py). A case is reported when a result in its file states an accepted CWE. Lines are not
  compared, as in OWASP's BenchmarkUtils. The accepted CWEs were fixed before any result was read and not changed after.
- **Difference from BenchmarkUtils:** that tool compares with one CWE for each kind and has exceptions for some scanners. Here all scanners
  get the same list of close relatives.
- **Rule corrections:** the ten rule corrections made for vuln-django-play-plus were already in place and apply here. One matters: Bearer's weak random
  number rule states CWE-327.
- **Tuned CodeQL scores lower with the audit suites that we added.** The Security Lab configuration alone gives 239 (156) and a score of 22.1.
  With the audit suites it is the published 256 (184) and 20.9: 17 more real cases and 28 more safe ones.
  [What the audit suites add](scanner-test-configuration.md#codeql)
- **Raw output** is in `_test-findings/benchmark-python/`, in folders named as for vuln-django-play-plus.

[Which cases each scanner reported](benchmark-python-found-20261222.json)

## Saved copies

[write-sample-copies.py](write-sample-copies.py) writes every `results.json` and `metadata.json` of these runs under `docs/samples/` from the raw
output. With `--check` it compares them and writes nothing.

## Agents

| Agent | Role | Model |
|---|---|---|
| Lead | Protocol, tuned runs, CodeQL, scoring, documents | Opus 5.6 |
| Semgrep, Bearer and OpenGrep runners | Setup and first runs | Opus 5.6 |
| False positive reviewers, 14 | One group of files each | Opus 5.6; Sonnet 5.6 for the tests of Juice Shop and OopsSec Store |
| Second readers, 2 | Blind second reading of 208 places | Opus 5.6 |
| Key writer | Keys of capital and vulnapp-python | Fable 5.2 |
| Bearer rule author | Extra Bearer rules, without seeing applications, keys or results | Opus 5.6 |

Raw output, with SARIF, is in `<DEV_ROOT>/zazzcode/zazzles/_test-findings/<sample>/`: `semgrep-20261222-2-wide`,
`opengrep-20261222-4-wide-interfile`, `bearer-20261222-3-extended`, `codeql-20261222-1`, `codeql-20261222-2-tuned` and
`codeql-20261222-3-audit`. For vuln-django-play-plus, Bearer's
run is `bearer-20261222-1-extended`, and `source` is the scanned export.
