# Scanner comparison

[Code Scan documentation](README.md) · [Detection capabilities](detection-capabilities.md) · [Sample reports](../samples/README.md) · [Full results](../../.zazz/evaluation/scanner-comparison.md)

This page compares Code Scan with two other static scanners, Semgrep CE and Bearer, on four
applications that are vulnerable on purpose. The runs are of 2026-11-24 to 2026-12-03. Later changes to
Code Scan are not in these numbers.

## Result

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

## How to read it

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

To run Semgrep CE yourself on the same applications, see the
[Semgrep CE cheat sheet](../../.zazz/evaluation/semgrep-ce-cheat-sheet.md).
