# Scanner runs on seven samples — 2026-12-22

[Test configuration](scanner-test-configuration.md) · [Answer keys](answer-keys.md) · [Scanner comparison](scanner-comparison.md) ·
[Short page for users](../../docs/scan/scanner-comparison.md#runs-of-2026-12-22) ·
[Contract](../specifications/scan/scanner-comparison-six-samples.md)

Semgrep CE, OpenGrep, Bearer and CodeQL on seven sample applications. Semgrep CE, OpenGrep and Bearer are tuned. CodeQL is
shown out of the box and tuned. Code Scan's numbers will be added later.

## Known vulnerabilities found

Counted with the existing [rules](comparison-results.md#counting-rules).

**Key:** `Detected vulnerabilities` (`False positives`). A number without parentheses means that false positives were not measured
for that application.

| Application | Known | Code Scan | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned |
|---|---:|---|---:|---:|---:|---:|---:|
| [OWASP Juice Shop](https://github.com/juice-shop/juice-shop) | 75 | | 21 | 22 | 15 | 10 | 13 |
| [OSS OopsSec Store](https://github.com/kOaDT/oss-oopssec-store) | 13 | | 5 | 6 | 11 | 0 | 2 |
| [DVWA](https://github.com/digininja/DVWA) | 11 | | 6 | 8 | 6 | No PHP | No PHP |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) | 30 | | 8 | 8 | 7 | No PHP | No PHP |
| [capital](https://github.com/Checkmarx/capital) | 21 | | 4 (2) | 4 (2) | 1 (2) | 1 (0) | 2 (0) |
| [vulnapp-python](https://github.com/AquilaX-AI/vulnapp-python) | 55 | | 21 (4) | 21 (4) | 19 (5) | 21 (6) | 28 (9) |
| [vuln-django-play-plus](https://github.com/zazzcode/vuln-django-play-plus), our lab | 201 | | 63 (15) | 68 (18) | 39 (12) | 42 (8) | 49 (12) |
| [OWASP BenchmarkPython](#owasp-benchmarkpython), generated test cases | 452 | | 197 (110) | 197 (111) | 206 (31) | 114 (156) | 256 (184) |

**False positives** are results on code that the answer key lists as safe: 11 places in capital, 36 in vulnapp-python, 98 in
vuln-django-play-plus and 778 in BenchmarkPython. They are not a scanner's total, because results outside the keys were not
reviewed. The keys of the other four applications list too little safe code, or were written around Code Scan's checks, so nothing is shown there.
A safe place of a key counts once, however many of its lines a scanner reports. That differs from [counting rule 4](comparison-results.md#counting-rules),
which counts locations: on capital, Semgrep CE reports four lines of `CAP-S04` and one of `CAP-S05`, and its cell is (2).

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
| Key writer | Keys of capital and vulnapp-python | Fable 5.2 |
| Bearer rule author | Extra Bearer rules, without seeing applications, keys or results | Opus 5.6 |

Raw output, with SARIF, is in `<DEV_ROOT>/zazzcode/zazzles/_test-findings/<sample>/`: `semgrep-20261222-2-wide`,
`opengrep-20261222-4-wide-interfile`, `bearer-20261222-3-extended`, `codeql-20261222-1`, `codeql-20261222-2-tuned` and
`codeql-20261222-3-audit`. For vuln-django-play-plus, Bearer's
run is `bearer-20261222-1-extended`, and `source` is the scanned export.
