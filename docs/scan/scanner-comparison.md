# Scanner comparison

[Code Scan documentation](README.md) · [Detection capabilities](detection-capabilities.md) · [Sample reports](../samples/README.md) · [Full results](../../.zazz/evaluation/scanner-comparison.md)

Known vulnerabilities that each static scanner detects in applications that are vulnerable on purpose, with its false positives in
parentheses. Runs of 2026-12-22.

<a id="runs-of-2026-12-22"></a>

## Vulnerabilities detected (false positives)

**Key:** `Detected vulnerabilities` (`False positives`). For example, `21 (8)` is 21 detected and 8 false positives.

| Application | Known | Code Scan | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned |
|---|---:|---|---:|---:|---:|---:|---:|
| [OWASP Juice Shop](https://github.com/juice-shop/juice-shop) | 75 | | 21 (375) | 22 (378) | 15 (486) | 10 (34) | 13 (80) |
| [OSS OopsSec Store](https://github.com/kOaDT/oss-oopssec-store) | 13 | | 5 (160) | 6 (151) | 11 (160) | 0 (3) | 2 (54) |
| [DVWA](https://github.com/digininja/DVWA) | 11 | | 6 (101) | 8 (103) | 6 (48) | No PHP | No PHP |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) | 30 | | 8 (25) | 8 (25) | 7 (2) | No PHP | No PHP |
| [capital](https://github.com/Checkmarx/capital) | 21 | | 4 (32) | 4 (32) | 1 (25) | 1 (0) | 2 (21) |
| [vulnapp-python](https://github.com/AquilaX-AI/vulnapp-python) | 55 | | 21 (8) | 21 (8) | 19 (5) | 21 (7) | 28 (9) |
| [vuln-django-play-plus](https://github.com/zazzcode/vuln-django-play-plus), our lab | 201 | | 63 (96) | 68 (103) | 39 (46) | 42 (29) | 49 (31) |
| [OWASP BenchmarkPython](#owasp-benchmarkpython-2026-12-22), generated test cases | 452 | | 197 (110) | 197 (111) | 206 (31) | 114 (156) | 256 (184) |

The scanners are tuned with more free rules and stronger settings. CodeQL has two columns, because many people run it as GitHub sets it up. Out of the box is GitHub's
default setup with its extended set of queries, which finds more than the set that GitHub turns on first. The Code Scan
column is empty until it is run on these applications again. [Its earlier results](#earlier-runs-with-code-scan) are below.

**Detected** counts known vulnerabilities, and **false positives** counts places in the code, so the two numbers do not add up to a scanner's
results. For BenchmarkPython both count test cases.

### How false positives were confirmed

A result that is not in the answer key is not automatically wrong. So every place that a scanner reported in the first seven applications,
2,977 in all, was looked up in the source before it was counted:

1. **The place is in the answer key.** A known vulnerability counts as detected. A result that claims a weakness in code that the key lists as
   safe is a false positive.
2. **The place is not in the key.** A reviewer read the code and followed the value to where it comes from. It is a false positive only when the
   source shows that the reported weakness cannot occur there. Each verdict has a reason and the line that proves it.
3. **The scanner is right and the key is not complete.** Then it is a real weakness, and not a false positive. There are 420 such places, and
   half of them are in Juice Shop. They are not added to **Known** or **Detected**.
4. **The statement is true, but no attack follows from it,** for example a missing version pin. That is not a false positive either.
   The table below shows how many there are.

A place counts once for each scanner, and only when everything that the scanner says about it is false.

[Every place with its verdict, reason and proof](../../.zazz/evaluation/false-positive-review-20261222.json) ·
[How the review was checked](../../.zazz/evaluation/scanner-runs-20261222.md#false-positive-review)

### Why the results were false

Number of false positives in the seven applications, by the reason that the source gave:

| Reason | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned |
|---|---:|---:|---:|---:|---:|
| No outside value gets there | 290 | 287 | 67 | 8 | 89 |
| The value is not a secret or personal | 59 | 59 | 509 | 3 | 13 |
| A check or escape already stops it | 123 | 133 | 54 | 52 | 46 |
| The code never runs | 144 | 145 | 67 | 1 | 4 |
| Tests and developer scripts | 111 | 104 | 55 | 4 | 25 |
| Other | 70 | 72 | 20 | 5 | 18 |
| **Total** | **797** | **800** | **772** | **73** | **195** |
| Not counted: true, but no attack follows | 246 | 248 | 14 | 30 | 446 |

- **A few rules give most of them.** One rule about reading an object with a variable key, `detect-object-injection`, is at 46% of the false
  positives of Semgrep CE and of OpenGrep. Bearer's rule about sensitive data in logs is at 51% of Bearer's. Turning those rules off would change the
  totals a lot.
- **Tuned CodeQL has the most results that are true but harmless:** 446 of the 870 places it reports. Most come from audit rules that
  list every place where outside data reaches a library, such as a value given to a template that then escapes it. The statement is true, so it is not
  counted as false, but a reader still has to look at it.
- **CodeQL has far fewer false positives.** Out of the box it follows a value from its source to the risky call, so it seldom reports a call that no input
  reaches. The rules added by tuning do that more often. It has no result for the two PHP applications, so its total covers five applications and not seven.
- **Juice Shop has many because it is large** and holds 128 reported places in example code snippets, which it shows as text and never runs.
- **Tuning adds false positives as well as detections.** CodeQL is shown both ways: tuned, it detects more in every application and has more false positives in every one.

### Limits of these runs

- **CodeQL cannot analyze PHP**, so it has no result for DVWA and VulnerableSymfony.
- **Tuning is not what a new user gets.** [How each scanner was set up](../../.zazz/evaluation/scanner-test-configuration.md),
  with every version, rule source and option.
- **More rules also give more noise.** Tuned Semgrep and OpenGrep each report over 770 results on Juice Shop.
- **vuln-django-play-plus is our own lab.** We wrote 177 of its 201 weaknesses, some of them to be hard for scanners, and used it to
  develop Code Scan. [Its page](../samples/vuln-django-play-plus/README.md) counts the 24 original ones apart.
- **The false positives were reviewed by AI agents, not by independent people.** They read the source and did not run the applications.
  Another reader would decide some places differently: a second reading of 208 places changed the count in 10 of 355 cases.
- **Four of the keys were written to evaluate Code Scan.** The keys of capital and vulnapp-python were written from the source
  and public write-ups, by an agent that was given no scanner's result. [Answer keys](../../.zazz/evaluation/answer-keys.md)

[Counts, lost files and decisions](../../.zazz/evaluation/scanner-runs-20261222.md)

## OWASP BenchmarkPython, 2026-12-22

[BenchmarkPython](https://github.com/OWASP-Benchmark/BenchmarkPython) is OWASP's own test for scanners of Python code. It is not a real application but 1,230 small generated
pages: 452 with a real vulnerability and 778 that look like one and are safe. OWASP wrote the answer key, so nobody can say that we wrote
both the test and the answers. This section adds the rates and the score that OWASP uses.

| Scanner | Detected (false positives) | Detection rate | False positive rate | Score |
|---|---:|---:|---:|---:|
| CodeQL, tuned | 256 (184) | 52% | 31% | 21 |
| Bearer | 206 (31) | 25% | 4% | 21 |
| Semgrep CE | 197 (110) | 53% | 36% | 17 |
| OpenGrep | 197 (111) | 53% | 37% | 17 |
| CodeQL, out of the box | 114 (156) | 32% | 21% | 11 |
| Code Scan | | | | |

**Detection rate** is the share of real cases that a scanner detected, and **false positive rate** the share of safe cases that it reported.
**Score** is the first minus the second: 100 is perfect, and a scanner that reports at random gets about 0. It is calculated
before rounding, so OpenGrep's 53.3 − 36.6 shows as 17.

The rates are averages over 14 kinds of weakness, which is OWASP's method. That is why they differ from the counts divided by 452 and 778.

### By kind of weakness

**Key:** `Detected vulnerabilities` (`False positives`)

| Kind | Known | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned |
|---|---:|---:|---:|---:|---:|---:|
| Command injection | 13 | 13 (7) | 13 (7) | 2 (0) | 11 (2) | 13 (7) |
| Code injection | 20 | 20 (33) | 20 (33) | 4 (7) | 12 (16) | 20 (33) |
| Unsafe deserialization | 18 | 18 (12) | 18 (12) | 16 (8) | 13 (6) | 18 (12) |
| Weak hash | 71 | 71 (0) | 71 (0) | 71 (0) | 0 (0) | 71 (0) |
| LDAP injection | 16 | 0 (0) | 0 (0) | 0 (0) | 0 (0) | 0 (0) |
| Path traversal | 65 | 2 (2) | 2 (2) | 7 (7) | 45 (65) | 45 (65) |
| Open redirect | 13 | 1 (1) | 1 (1) | 0 (0) | 10 (11) | 10 (11) |
| Cookie without Secure | 24 | 24 (15) | 24 (15) | 0 (0) | 0 (0) | 0 (0) |
| SQL injection | 5 | 5 (4) | 5 (5) | 0 (0) | 0 (0) | 2 (0) |
| Trust boundary | 18 | 0 (0) | 0 (0) | 0 (0) | 0 (0) | 0 (0) |
| Weak random number | 99 | 35 (0) | 35 (0) | 99 (0) | 0 (0) | 54 (0) |
| XPath injection | 51 | 0 (0) | 0 (0) | 7 (9) | 19 (40) | 19 (40) |
| Cross-site scripting | 31 | 0 (16) | 0 (16) | 0 (0) | 0 (7) | 0 (7) |
| XML external entity | 8 | 8 (20) | 8 (20) | 0 (0) | 4 (9) | 4 (9) |

### Discussion

- **The scores are close at the top, for opposite reasons.** Tuned CodeQL detects the most and reports 184 safe cases. Bearer detects
  less, but reports only 31.
- **Some detections are not analysis.** Semgrep CE, OpenGrep and tuned CodeQL report all 20 real code injections and all 33 safe ones.
  They report the risky call and do not tell whether an attacker can reach it.
- **The large differences are in rules, not engines.** Semgrep CE and OpenGrep, with the same rules, differ by one case. Tuning takes CodeQL from 0
  to 71 weak hashes.
- **Some kinds are missed by all.** No scanner detected an LDAP injection, a trust boundary violation or a cross-site scripting case. 117 of the 452
  real cases were detected by none.
- **One kind can move the average a lot.** SQL injection has 5 real cases and weak random number has 99, and both weigh the same.

### Limits

- **These are not official OWASP scorecards.** We used OWASP's key and method with
  [our own script](../../.zazz/evaluation/score-owasp-benchmark.py). It accepts the same closely related CWEs from every scanner.
- **Generated code is not real code.** A good score here does not promise one on an application.
- **The test is public and early.** Scanner makers may have tuned for it, and this is version 0.1.
- **The setups are the tuned ones above.** The extra Bearer rules, which we wrote for Flask among others, apply here too.
- **Our tuning lowers CodeQL's score here.** Tuned CodeQL is GitHub Security Lab's configuration plus audit queries that we added.
  Without them it detects 239 (156) and scores 22. [What they add](../../.zazz/evaluation/scanner-test-configuration.md#codeql)

[Results of each scanner](../samples/benchmark-python/README.md)

## Earlier runs, with Code Scan

Code Scan, Semgrep CE and Bearer on four applications, in runs of 2026-11-24 to 2026-12-03. Later changes to Code Scan are not in these
numbers. Semgrep CE and Bearer had fewer rules than in the runs above. The sections from here to the end of the page are about these runs.

Known vulnerabilities that each scanner found. Code Scan has two columns, one for each decision model.

| Application | Known | Code Scan, Gemini | Code Scan, gpt-6-luna | Semgrep CE | Bearer |
|---|---:|---:|---:|---:|---:|
| [OWASP Juice Shop](https://github.com/juice-shop/juice-shop) | 75 | 45 | 45 | 19 | 15 |
| [vuln-nextjs](https://github.com/zazzcode/vuln-nextjs) | 13 | 13 | 13 | 7 | 7 |
| [DVWA](https://github.com/digininja/DVWA) | 11 | 11 | 11 | 6 | 6 |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) | 30 | 30 | 30 | 8 | 5 |
| **Total** | **129** | **99** | **99** | **40** | **33** |

False positives that a review of the source confirmed, counted by place in the code:

| Application | Code Scan, Gemini | Code Scan, gpt-6-luna | Semgrep CE | Bearer |
|---|---:|---:|---:|---:|
| OWASP Juice Shop | 0 | 0 | 50 | 36 and two grouped rules |
| vuln-nextjs | 0 | 0 | 3 | 4 |
| DVWA | 4 | 9 | 17 | 31 |
| VulnerableSymfony | 0 | 0 | 23 | 2 |
| **Total** | **4** | **9** | **93** | **73 and two grouped rules** |

## How to read the earlier runs

- **Known** is the number of vulnerabilities in an answer key that was written from the source of the
  application. It is not a complete list of what is wrong in the application.
- **Found** means the same file, the same kind of weakness and at most three lines away. Where the key
  gives no line, the file and the kind are enough. Four results of Semgrep and Bearer were counted as found by
  hand. For Code Scan it also means a finding: a vulnerability or a poor practice. A record in Review
  counts as missed.
- **A false positive** is a result at a place where the weakness cannot occur. Results that a reader
  could not decide from the source are not counted, so every count is a lower bound. Bearer's results
  are the least completely read.
- A result outside the answer key is not counted as wrong.

<a id="what-code-scan-misses"></a>

## What Code Scan misses

Both decision models miss the same 30 vulnerabilities, all in Juice Shop. Only the Juice Shop key
was extended with every weakness that could be established from the source, whether or not a scanner
found it. So this says nothing about misses in the other three applications.

- **18 are of a kind that Code Scan had no check for:** hardcoded secrets, business rules, authentication
  flaws, rate limits and CAPTCHA, cross-site request forgery, XML external entities, token
  verification, resource exhaustion, weak cryptography and race conditions.
- **12 are of a kind that it checks, but in a form that it did not settle or did not see.** For example, a
  response property that the request chooses, JSONP, CORS, and session cookies set with `res.cookie`.

[Every missed row and its cause](../../.zazz/evaluation/scanner-comparison.md#what-code-scan-misses)

## What it does not show

- **How Code Scan does on your code.** It was developed against these four applications. The rules of
  Semgrep and Bearer were not.
- **One full scan of Juice Shop.** Reviews of earlier runs found false positives. Code Scan was then
  changed, the kinds of weakness concerned were judged again, and the saved judgments of the others were
  reused. The numbers in the tables are those after the last change
  ([runs](../../.zazz/evaluation/fix-juiceshop-gaps-results.md#directory-and-document-reruns)).
- **A fair total for the four keys.** They were written to evaluate Code Scan, so they favor the kinds
  of weakness that it checks. Only the Juice Shop key was extended from other sources.
- **The paid products.** Semgrep CE ran with 23 public rule packs and follows values inside one
  function. The paid Semgrep engine and Bearer Pro were not run.
- **The same cost.** Semgrep CE and Bearer are free and run offline. A judged Code Scan calls a paid
  model provider.
- **An independent review.** The agent that ran the comparison also reviewed the false positives.

<a id="owasp-juice-shop"></a><a id="vuln-nextjs"></a>

## Every row and the method

The full results list every known vulnerability with its place and what each scanner reported, every
false positive with the reason, the results by weakness, the versions and the counting rules:
[OWASP Juice Shop](../../.zazz/evaluation/scanner-comparison.md#owasp-juice-shop) ·
[vuln-nextjs](../../.zazz/evaluation/scanner-comparison.md#vuln-nextjs) ·
[DVWA](../../.zazz/evaluation/scanner-comparison.md#dvwa) ·
[VulnerableSymfony](../../.zazz/evaluation/scanner-comparison.md#vuln-symfony) ·
[By weakness](../../.zazz/evaluation/scanner-comparison.md#by-weakness-class) ·
[Method and limits](../../.zazz/evaluation/scanner-comparison.md#method-and-limits)

To run the scanners yourself on the same applications, see the guides for
[Semgrep CE](../../.zazz/evaluation/semgrep-ce-cheat-sheet.md), [Bearer](../../.zazz/evaluation/bearer-cheat-sheet.md) and
[OpenGrep](../../.zazz/evaluation/opengrep-cheat-sheet.md), and the
