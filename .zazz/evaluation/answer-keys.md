# Answer keys of the comparison samples

Where the known vulnerabilities of each application in the [scanner comparison](scanner-comparison.md) are listed, how
each key was made and what it leaves out. Keys come from source review, never from a scanner's output alone, and stay
out of scanned source and model requests ([reference policy](../../docs/samples/reference-policy.md)).

| Application | Pin | Known rows used for scoring | Key |
|---|---|---:|---|
| OWASP Juice Shop | `f189f52` | 75 | [Guide](juice-shop-detection-guide.md), [cases.json](recall-gap-inventory/cases.json) (41 rows), [added rows](juice-shop-comparison-rows.json) (33), and `JS-SECRET-01` in the [comparison](scanner-comparison.md#owasp-juice-shop) |
| OSS OopsSec Store | `2d530ef` | 13 | [Guide](oss-oopssec-store-detection-guide.md), [cases.json](recall-gap-inventory/cases.json) |
| DVWA | `a1978a2` | 11 | [Guide](dvwa-detection-guide.md), [cases.json](recall-gap-inventory/cases.json) |
| VulnerableSymfony | `086f81f` | 30 | [Guide](vuln-symfony-detection-guide.md), [cases.json](recall-gap-inventory/cases.json) |
| vuln-nextjs | `aeae20a` | 77 | [Key in the application](https://github.com/zazzcode/vuln-nextjs/blob/aeae20a12b7fd100f96c43a4cdd86e374bec613c/tests/expected-scanner-findings.json), one file for each row and no line; 109 safe controls. Until 2026-12-24 `f5d47de`, with 13 rows and 16 safe controls |
| ThreatByte | `ede28f2` | 5 | [Cases](../../docs/samples/ThreatByte/cases.json), written for Code Scan; the rows `bound` and `encoded` are safe |
| capital | `70c0bfd` | 21 | [Guide](capital-detection-guide.md), [key](capital-key.json) |
| vulnapp-python | `700c477` | 55 | [Guide](vulnapp-python-detection-guide.md), [key](vulnapp-python-key.json) |
| vuln-django-play-plus | `70ea299` | 201 | [Key in the application](https://github.com/zazzcode/vuln-django-play-plus/blob/70ea2995ae4769b014f699d011e0c97520bc84ca/tests/expected-scanner-findings.json) |

**Not scored yet:** [OSTE-Vulnerable-Web-Application](oste-vulnerable-web-application-detection-guide.md) at `00f65b1`, in PHP, has 16 known
rows and two safe places. No scanner has run on it, so it is not in the comparison.

## The two Python keys

Written on 2026-12-22 by an agent (Claude Fable 5.2) that saw no scanner result. It read upstream documents and public
write-ups first, then the source. The lead checked every row against its source line. The applications were not run.

- **capital:** upstream has ten challenges, one for each OWASP API risk of 2019. They are `CAP-01` to `CAP-10`. The other
  11 rows come from source review. While listing the repository's issues the agent saw one scanner rule name in a pull
  request title, for `CAP-08`, after it had found that row.
- **vulnapp-python:** upstream says that `portal/` has 41 intended weaknesses and does not say where. `VAP-11` to
  `VAP-51` are our reading of them, not an upstream list. Ten rows are the top-level files and four are extra.
- **Safe code is listed too:** 11 places in capital and 36 in vulnapp-python. Results outside the keys were
  [reviewed in the source](scanner-runs-20261222.md#false-positive-review).
- **Doubtful cases are listed in each guide** and are not scored.

[Which rows each scanner found](python-samples-found-20261222.json) · [CodeQL's Juice Shop and OopsSec rows](codeql-found-20261222.json) ·
[Rows that Semgrep CE, OpenGrep and Bearer found in the other four applications](javascript-php-samples-found-20261222.json)

## The key of our Django lab

vuln-django-play-plus carries its own key, written with the application and generated from a hand-made catalogue. It has 201 weaknesses in
code, 98 safe twins and three dependency rows that are not scored. We wrote the application too, so this is not an independent key. The lead
compared each line with the scanned source: 298 match, and one row has no line.

## OWASP's key

BenchmarkPython carries [OWASP's own key](https://github.com/OWASP-Benchmark/BenchmarkPython/blob/f1291485808b66e20ddb6b01b10dc71b3df8c8ba/expectedresults-0.1.csv): 452 real vulnerabilities and 778 safe
cases, one for each test file. We did not change or review it.

## What the keys leave out

- **OopsSec, DVWA, VulnerableSymfony, vuln-nextjs and ThreatByte** hold only kinds of weakness that Code Scan checks. The OopsSec
  guide names what it leaves out, and DVWA's key covers the low security level.
- **Wider keys exist for six of them.** The [application scans of 2026-12-15](application-scans-20261215.md#how-the-keys-were-made)
  froze keys with 49 known weaknesses for OopsSec, 82 for DVWA, 35 for VulnerableSymfony, 76 for Juice Shop, 18 for vuln-nextjs and 21 for ThreatByte (that record counts 19 and 22, because its check added one row to each). They are in
  `<DEV_ROOT>/zazzcode/zazzles/_test-findings/app-scans-20261215/keys/`. That record does not publish their rows, because
  repair tests use some of these applications. The other scanners were not scored against them, except by hand on [ThreatByte](code-scan-sample-runs-20261224.md#threatbyte-with-a-wider-key).
