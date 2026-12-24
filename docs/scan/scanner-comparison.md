# Scanner comparison

[Code Scan documentation](README.md) · [Detection capabilities](detection-capabilities.md) · [Sample reports](../samples/README.md) · [Full results](../../.zazz/evaluation/scanner-comparison.md)

Known vulnerabilities that each static scanner detects in applications that are vulnerable on purpose, with its false positives in
parentheses. The other scanners ran on 2026-12-22, and Code Scan on 2026-12-23. The runs on vuln-nextjs and ThreatByte, and the one of Code Scan on capital, are of
2026-12-24.

<a id="runs-of-2026-12-22"></a>

## Vulnerabilities detected (false positives)

**Key:** `Detected vulnerabilities` (`False positives`). For example, `21 (5)` is 21 detected and 5 false positives.

| Application | Known | Zazzles Code Scan | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned |
|---|---:|---:|---:|---:|---:|---:|---:|
| [OWASP Juice Shop](https://github.com/juice-shop/juice-shop) | 75 | 44 (5) | 18 (34) | 20 (33) | 11 (21) | 10 (34) | 12 (14) |
| [OSS OopsSec Store](https://github.com/kOaDT/oss-oopssec-store), [short key](#short-keys) | 13 | 13 (1) | 3 (12) | 4 (15) | 10 (2) | 0 (3) | 2 (7) |
| [DVWA](https://github.com/digininja/DVWA), [short key](#short-keys) | 11 | 11 (8) | 6 (14) | 8 (15) | 6 (43) | No PHP | No PHP |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony), [short key](#short-keys) | 30 | 29 (1) | 8 (6) | 8 (6) | 7 (2) | No PHP | No PHP |
| [vuln-nextjs](https://github.com/zazzcode/vuln-nextjs), our lab, [short key](#short-keys) | 77 | 68 (3) | 12 (9) | 12 (9) | 11 (6) | 11 (0) | 6 (2) |
| [capital](https://github.com/Checkmarx/capital) | 21 | 0 (2) | 4 (2) | 4 (3) | 1 (7) | 1 (0) | 2 (2) |
| [vulnapp-python](https://github.com/AquilaX-AI/vulnapp-python) | 55 | 18 (0) | 21 (5) | 21 (5) | 19 (5) | 21 (7) | 28 (8) |
| [ThreatByte](https://github.com/anotherik/ThreatByte), [short key](#short-keys) | 5 | 5 (0) | 3 (15) | 3 (16) | 1 (3) | 1 (4) | 3 (3) |
| [vuln-django-play-plus](https://github.com/zazzcode/vuln-django-play-plus), our lab | 201 | 44 (2) | 61 (31) | 66 (36) | 39 (41) | 42 (29) | 48 (31) |
| [OWASP BenchmarkPython](#owasp-benchmarkpython-2026-12-22), generated test cases | 452 | Not run | 197 (110) | 197 (111) | 206 (31) | 114 (156) | 256 (184) |

The scanners are tuned for a balance: more free rules and stronger settings, without test files and without the rules that are mostly wrong on these
applications ([how they were chosen](#how-the-rules-were-balanced)). CodeQL has two columns, because many people run it as GitHub sets it up. Out of the box is GitHub's
default setup with its extended set of queries, which finds more than the set that GitHub turns on first. Code Scan
ran once on nine of the applications, with the decision model Google Gemini `gemini-decision-1`. It calls a paid model, and the others are free and run offline.

**Detected** counts known vulnerabilities, and **false positives** counts places in the code, so the two numbers do not add up to a scanner's
results. For BenchmarkPython both count test cases.

### What the Code Scan results show

- **JavaScript and PHP:** 165 of 206 detected. Four of these five keys are [short](#short-keys): 121 of 131 there, and 44 of 75 on Juice Shop. Code Scan was developed on all five, and on
  ThreatByte.
- **Python support is still being tuned:** 62 of 277 in capital, vulnapp-python and vuln-django-play-plus. The other scanners detect 59 to 91. ThreatByte is left out because of its [short key](#short-keys).
  Capital was, as far as our records show, not used in development. 20 of its 21 are of a kind that has no Python check yet.
- **Few false positives:** 22 in the nine applications. Semgrep CE has 128, OpenGrep 138 and Bearer 130. CodeQL has 77 out of the box and 67 tuned, in seven applications.
- **vuln-nextjs, our lab:** 68 of 77. Most of its rows are MongoDB queries, and Code Scan detects 55 of those 57. Its MongoDB support was built with these cases, so this row is not a neutral test. Of the 9 missed, 7
  are cookie settings.
- **Where more checks are needed:** 181 of the 256 missed are of a kind that has no check in that language yet. For Python these are, for example, access control, settings, password
  hashing and mass assignment. Secrets in the code have no check in any language.
- **Only confirmed findings are counted.** The reports also hold 1,165 records in Review, which Code Scan did not decide. 974 of them were not sent to the model, and 693 of those 974 are about input validation or outgoing requests.

Every row, miss and false positive of Code Scan: [six applications](../../.zazz/evaluation/code-scan-runs-20261223.md), [vuln-nextjs](../../.zazz/evaluation/code-scan-sample-runs-20261224.md#vuln-nextjs-at-its-current-version), [capital and
ThreatByte](../../.zazz/evaluation/code-scan-sample-runs-20261224.md#three-applications-in-the-scanner-comparison) · [Its earlier runs](#earlier-runs-with-code-scan)

<a id="short-keys"></a>

### Short answer keys favor Code Scan

The keys of OopsSec Store, DVWA, VulnerableSymfony, vuln-nextjs and ThreatByte hold only kinds of weakness that Code Scan checks. Other kinds are not in **Known**, so its share is higher there than with a wider key. The keys of
Juice Shop, capital, vulnapp-python and vuln-django-play-plus are wider.

**ThreatByte shows how much this matters.** All the other scanners report its weak password hash, and Semgrep CE and OpenGrep also its missing protection against cross-site requests. Both are real, and neither is among the 5. A wider key of
2026-12-15 has 21 weaknesses. Matched by hand with it, Code Scan detects 6, Semgrep CE 6, OpenGrep 6 and Bearer 3 ([which ones](../../.zazz/evaluation/code-scan-sample-runs-20261224.md#threatbyte-with-a-wider-key)). CodeQL was not matched with this key.

### How the rules were balanced

With every free rule switched on, the scanners detected a little more and reported far more that was false. Two things were changed, the same for every scanner:

1. **Test files are left out.** No known vulnerability is lost by that. Results outside the answer keys that the review judged real go too: 45 places for
   Semgrep CE and for OpenGrep, and 162 for Bearer, mostly passwords of seeded accounts that tests repeat.
2. **A rule is switched off when it is mostly wrong:** false at three places or more, and at more than twice as many places as it is real.

CodeQL out of the box is left as GitHub sets it up. The rules were chosen on the seven applications of 2026-12-22, and the same set was then used on vuln-nextjs and
ThreatByte. So those two rows show the setup on applications that it was not tuned on. On vuln-nextjs this
costs tuned CodeQL 5 of 11 detections: `js/path-injection`, `js/request-forgery`, `js/remote-property-injection` and `js/incomplete-sanitization` are off, and they find those five there.

| The seven applications of 2026-12-22 | All rules | Balanced | Rules switched off |
|---|---:|---:|---:|
| Semgrep CE | 128 (797) | 121 (104) | 32 |
| OpenGrep | 137 (800) | 131 (113) | 32 |
| Bearer | 98 (772) | 93 (121) | 11 |
| CodeQL, tuned | 94 (195) | 92 (62) | 14 |

- **We preferred fewer false positives to a few more detections.** Each scanner loses between 2 and 7 known vulnerabilities.
- **This favors these scanners.** The rules were chosen on the same applications that they are scored on. When an application is left out of the choice,
  Semgrep CE gets 123 (247) and not 121 (104). On your own code, expect a result closer to the first.
- **BenchmarkPython is the same with both setups.**

[What we learned from it](../../.zazz/learnings/competitor-scanners/rule-tuning.md) ·
[Every rule switched off and every detection lost](../../.zazz/evaluation/balanced-rules-20261223.json)

### How false positives were confirmed

A result that is not in the answer key is not automatically wrong. So every place that a scanner reported in the first seven applications
with all rules on, 2,977 in all, was looked up in the source before it was counted. The places that Code Scan confirmed, and those that the scanners reported in vuln-nextjs and
ThreatByte with the balanced rules, were decided by the same rules:

1. **The place is in the answer key.** A known vulnerability counts as detected. A result that claims a weakness in code that the key lists as
   safe is a false positive.
2. **The place is not in the key.** A reviewer read the code and followed the value to where it comes from. It is a false positive only when the
   source shows that the reported weakness cannot occur there. Each verdict has a reason and the line that proves it.
3. **The scanner is right and the key is not complete.** Then it is a real weakness, and not a false positive. In the first seven applications there are 420 such places, and
   half of them are in Juice Shop. They are not added to **Known** or **Detected**.
4. **The statement is true, but no attack follows from it,** for example a missing version pin. That is not a false positive either.
   The table below shows how many there are.

A place counts once for each scanner, and only when everything that the scanner says about it is false.

**vuln-nextjs is counted a little differently,** because its key names a route file and no line. A known vulnerability counts as detected when the scanner reports it in that file and the reader called
the report real. Code Scan often reports the database query in a shared file, once for each route that reaches it. Such a record counts for its route, and it is a false positive when the route is safe. That gives it 14 of its 68 and 1 of its 3.
CodeQL out of the box gets 1 of its 11 in the same way, from the routes that its result names.

**Two places that the key calls safe count as real,** because the reader found an attack: `pages/api/workshop/people/finder.js:6`, which Code Scan reports, and `pages/secure/ssrf.js:26`, which Bearer and CodeQL out of the box report. As false
positives, they would make it 4 for Code Scan and 1 for CodeQL. Bearer would stay at 6, because its other report at that line is true. [Script](../../.zazz/evaluation/score-vuln-nextjs.py)

**ThreatByte, tuned CodeQL: 3 (3) is generous.** It reports two known XSS cases at the line that renders the template, and not in the template. They count. And at seven more places a false report stands beside one of an audit rule that names no weakness
and is true, so these places do not count as false. Without both it has 1 (10).

Every place with its verdict, reason and proof: [seven applications](../../.zazz/evaluation/false-positive-review-20261222.json),
[vuln-nextjs](../../.zazz/evaluation/vuln-nextjs-places-20261224.json), [ThreatByte](../../.zazz/evaluation/added-scanner-places-20261224.json) ·
[How the review was checked](../../.zazz/evaluation/scanner-runs-20261222.md#false-positive-review)

### Why the results were false

Number of false positives in the seven applications of 2026-12-22 with the balanced rules, by the reason that the source gave:

| Reason | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned |
|---|---:|---:|---:|---:|---:|
| No outside value gets there | 19 | 20 | 47 | 8 | 24 |
| The value is not a secret or personal | 11 | 11 | 2 | 3 | 4 |
| A check or escape already stops it | 38 | 44 | 52 | 52 | 25 |
| The code never runs | 21 | 22 | 14 | 1 | 0 |
| Tests and developer scripts | 3 | 3 | 1 | 4 | 2 |
| Other | 12 | 13 | 5 | 5 | 7 |
| **Total** | **104** | **113** | **121** | **73** | **62** |
| Not counted: true, but no attack follows | 229 | 231 | 13 | 30 | 384 |

- **No single rule gives most of them any more.** The largest is Bearer's rule about raw HTML in PHP, false at 36 places of DVWA. It stays on,
  because it is real at 37.
- **Tuned CodeQL has the most results that are true but harmless:** 384 of the 669 places it reports. Most come from audit rules that
  list every place where outside data reaches a library, such as a value given to a template that then escapes it. The statement is true, so it is not
  counted as false, but a reader still has to look at it.
- **CodeQL's totals cover five applications and not seven,** because it has no result for the two PHP applications.
- **Out-of-the-box CodeQL has more than tuned CodeQL, 73 against 62, only because it was not balanced.** The same steps would give it 73 (23). Out of the box, 52 of its 73 are places where a check or
  escape already stops the attack.

### Limits of these runs

- **CodeQL cannot analyze PHP**, so it has no result for DVWA and VulnerableSymfony.
- **Tuning is not what a new user gets.** [How each scanner was set up](../../.zazz/evaluation/scanner-test-configuration.md),
  with every version, rule source and option.
- **More rules also give more noise.** With all rules on, Semgrep and OpenGrep each report over 770 results on Juice Shop.
- **vuln-django-play-plus is our own lab.** We wrote 177 of its 201 weaknesses, some of them to be hard for scanners, and used it to
  develop Code Scan. [Its page](../samples/vuln-django-play-plus/README.md) counts the 24 original ones apart.
- **The false positives were reviewed by AI agents, not by independent people.** They read the source and did not run the applications.
  Another reader would decide some places differently: a second reading of 208 places changed the count in 10 of 355 cases.
- **Code Scan ran once on each application.** Its model can answer differently in another run.
- **Six of the keys were written to evaluate Code Scan:** those of Juice Shop, OopsSec Store, DVWA, VulnerableSymfony and ThreatByte, and the one that vuln-nextjs, our lab, carries. The keys of capital and vulnapp-python were written from the source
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
| Zazzles Code Scan | Not run | | | |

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

The review of 2026-12-23 calls three more of these places false, two of which had been read as real. So Code Scan with Gemini has at least 6 on DVWA and at least 1 on
VulnerableSymfony in these runs.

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
