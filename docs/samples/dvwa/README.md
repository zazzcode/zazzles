# DVWA (PHP) sample

[Project home](https://github.com/digininja/DVWA) · [All samples](../README.md) · [HTML](https://zazzcode.github.io/zazzles/dvwa/findings.html) · [JSON](findings.json.gz) ·
[SARIF](findings.sarif.gz) · [Provenance](metadata.json) ·
[Detection guide](../../../.zazz/evaluation/dvwa-detection-guide.md) ·
[Results](../../../.zazz/evaluation/dvwa-results.md#judged-run-after-the-pr-47-review) ·
[Command bypass results](../../../.zazz/evaluation/command-bypass-support-results.md) ·
[PHP evaluation](../../../.zazz/evaluation/php-support-results.md)

**Other scanners, 2026-12-22:** [Semgrep CE](semgrep/20261222-wide-rules-01/results.json) ·
[OpenGrep](opengrep/20261222-wide-rules-01/results.json) ·
[Bearer](bearer/20261222-extended-rules-01/results.json) ·
[what they found](../../scan/scanner-comparison.md#runs-of-2026-12-22)

## Current report (2026-12-23, Google Gemini)

A full scan of DVWA at `a1978a2` with the scanner on `stage` at `676776b3d` and Google Gemini
`gemini-decision-1`. These are judgments from reading the source. Nothing was run. [Run record](../../../.zazz/evaluation/code-scan-runs-20261223.md) · [Provenance](metadata.json)

| Entries | Records | Vulnerable | Exposed | Poor practice | Protected | Review | Not applicable |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 179 | 435 | 275 | 2 | 47 | 41 | 62 | 8 |

- **Answer key:** 11 of 11 known vulnerabilities detected, with 8 false positives. Only a Vulnerable or Exposed record counts. [The one with the most records](../../../.zazz/evaluation/code-scan-runs-20261223.md#what-else-a-reader-sees) is the redirect in the shared function `dvwaRedirect`: 111 records at one line. [Every false positive](../../../.zazz/evaluation/code-scan-runs-20261223.md#every-false-positive)
- **Exposed:** `phpinfo.php:8` and `dvwa/includes/dvwaPage.inc.php:388`.
- Records in Review are not findings: Code Scan did not decide them.
- **Shared code and middleware:** 5 cards with 5 places in functions that two or more entries reach.
- **Usage:** 380 requests, 3,219,658 input tokens, no failures. 52 records were not sent to the model.

## Previous report (2026-11-27, Google Gemini)

A full static scan of DVWA revision `a1978a2` with scanner `81d4731` (`stage` through PR #56)
and Google Gemini `gemini-decision-1` produced 308 records across 174 entries. The report
presents 166 Vulnerable, 42 Poor practice, 50 Review (34 needs-review and 16 needs-evidence),
42 Protected and 8 Not applicable. The scanner now also records the PHP SQL operand facts of
PR #52 and the contract-free SQL records of PR #56, so the record count grew from 265.
[Run record](../../../.zazz/evaluation/gemini-sample-runs-20261127.md#dvwa)

- **Answer key:** all 11 keyed positives are Confirmed vulnerability records; no protected control is a finding.
- **Three real defects left in Review by the previous report are now Confirmed vulnerability records:** the session
  cookie without `Secure` (`dvwa/includes/dvwaPage.inc.php:72`), `allow_url_include` in the
  root `php.ini:5`, and the unguarded user update at
  `vulnerabilities/authbypass/change_user_details.php:48` (missing authorization).
- **False positives:** four of the nine SQL locations the
  [source review](../../../.zazz/evaluation/scanner-false-positives.json) of 2026-11-25 marked
  safe are still Confirmed vulnerability records of SQL injection: `login.php:47`, `bac/source/medium.php:29`, and
  `xss_s/source/medium.php:19` and `high.php:19`. The other five now carry only the
  construction-practice finding.
- **New outside the key:** the setup insert at `dvwa/includes/DBMS/PGSQL.php:66` is a Confirmed vulnerability.
  It builds `$_SERVER['PHP_SELF']`, which carries request-chosen path text, into the statement,
  so it is a real injection. It was read in this session and not independently reviewed.
  The review of 2026-12-23 calls it false: the only include of the file is commented out.
- **Still not recorded:** reads of other users' records (`authbypass/get_user_data.php`, the
  `bac` module), the API module's defects, CSRF, weak session identifiers, brute force, CAPTCHA
  bypass, CSP bypass and cryptography.
- **Usage:** 257 completed assessments from 266 attempts (12 transient retries), 2,251,990 input
  tokens, zero failures. 51 records stay in Review without a request.

The files of this report are kept as [test data](../../../scan/testdata/saved-reports/dvwa/findings.json.gz).

## Previous report (2026-11-23, gpt-6-luna, plain-PHP recall, configuration v6)

A full static scan of DVWA revision `a1978a2` with scanner `d368a68` and OpenAI `gpt-6-luna`
produced 265 records across 174 entries. The report presents 159 Confirmed, 39 practice findings,
49 Review (34 needs-review and 15 needs-evidence), and 18 Protected.

- **One new finding: a session cookie readable by script.** `dvwa/includes/dvwaPage.inc.php:72`
  passes `httponly` as `false` below the `impossible` level (`:55`), and the application starts
  and checks its session (`:98`, `:125`). With those facts joined, the model found the setting in
  effect and a weakness (0.82). It was in Review in the previous report.
- **Three records stay in Review, and all three are real defects.** The session cookie without
  `Secure` (same call, `$secure = false` at `:60`) and `allow_url_include` in the root
  `php.ini:5` are in effect, but the model left their weakness unknown (0.70 and 0.50). The
  user update at `vulnerabilities/authbypass/change_user_details.php:48` is request-selected and
  unguarded, but plain PHP has no access model, so who may call the page stays unknown (0.87).
- **Nothing else moved.** The other 264 records have the same status as the previous report, so
  the answer key stands: all 11 keyed positives Confirmed and no protected control a finding.
- **False positives:** nine SQL findings, by the
  [source review](../../../.zazz/evaluation/scanner-false-positives.json) of 2026-11-25. Seven have
  every request value escaped into a quoted literal, and two require digits only. They are outside
  the key.
- **Still not recorded.** Reads of other users' records (`authbypass/get_user_data.php`, the
  `bac` module), the API module's defects, CSRF, weak session identifiers, brute force, CAPTCHA
  bypass, CSP bypass and cryptography have no analyzer that covers them. These are recall gaps
  of the scanner, not clean results.
- **Usage:** 208 assessments from 205 requests, three shared across equivalent contexts,
  1,727,093 input tokens, zero failures. 57 records stay in Review without a request because
  their blockers have no model-resolvable question.

The evidence is in the [DVWA results](../../../.zazz/evaluation/dvwa-results.md#judged-run-after-the-pr-47-review).

## Previous report (2026-11-23, plain-PHP recall, configuration v5)

A full static scan of DVWA revision `a1978a2` with scanner `63835df` (formerly `681843f`) and OpenAI `gpt-6-luna`
produced 265 records across 174 entries. The report presents 158 Confirmed, 39 practice findings,
50 Review (34 needs-review and 16 needs-evidence), and 18 Protected.

- **Twelve new findings, all weak password hashing.** DVWA stores passwords as MD5. The
  password-change pages of the `csrf` and `captcha` modules (`low.php`, `medium.php`,
  `high.php`) write `md5` of the submitted password to `users.password`, which `login.php:46`
  compares. Each page is recorded under its `index.php` entry and its own file entry, and all
  twelve are Confirmed.
- **Four new records are in Review, and all four are real defects.**
  `vulnerabilities/authbypass/change_user_details.php:48` updates the user a request names with
  no ownership check; the model found the row request-selected and unguarded, and could not
  establish who may call the page, because plain PHP has no access model.
  `dvwa/includes/dvwaPage.inc.php:72` sets the session cookie without `Secure` and, below the
  `impossible` level, without `HttpOnly`. Root `php.ini:5` turns on `allow_url_include`. For
  those three the model found the setting in effect and left its weakness unknown.
- **Nothing else moved.** The 249 earlier records have the same status as the previous report,
  so the answer key stands: all 11 keyed positives Confirmed and no protected control a finding.
- **Still not recorded.** Reads of other users' records (`authbypass/get_user_data.php`, the
  `bac` module), the API module's defects, CSRF, weak session identifiers, brute force, CAPTCHA
  bypass, CSP bypass and cryptography have no analyzer that covers them. These are recall gaps
  of the scanner, not clean results.
- **Usage:** 208 assessments from 205 requests, three shared across equivalent contexts,
  1,726,639 input tokens, zero failures. 57 records stay in Review without a request because
  their blockers have no model-resolvable question. Offline replay was not repeated.

The evidence is in the [DVWA results](../../../.zazz/evaluation/dvwa-results.md#judged-run-after-branch-5).

## Previous report (2026-11-23, application-security analyzers)

A full static scan of DVWA revision `a1978a2` with scanner `8d97b93` and OpenAI `gpt-6-luna`
produced 249 records across 174 entries. The report presents 146 Confirmed, 39 practice findings,
46 Review (34 needs-review and 12 needs-evidence), and 18 Protected.

- **Two new findings, both information exposure.** `phpinfo.php:8` calls `phpinfo()` for any
  logged-in user. `setup.php` prints the PHP version and server state through
  `dvwa/includes/dvwaPage.inc.php:388`. Both are Confirmed. They come from the information
  exposure analyzer, which is newer than the previous report.
- **Nothing else moved.** The other 247 records have the same status as the previous report,
  so the answer key stands: all 11 keyed positives Confirmed and no protected control a finding.
- **What the newer analyzers do not record here.** DVWA stores passwords as MD5
  (`login.php:27`, `vulnerabilities/csrf/source/low.php:12`), and its authorisation bypass
  pages update any user's record (`vulnerabilities/authbypass/change_user_details.php:47`).
  The weak password hashing and missing authorization analyzers record no candidate for
  either. The configuration analyzer reads nothing that matters: the root `php.ini` is
  outside the listed deployment directories, the Dockerfile has no schedule, and the one
  `.htaccess` holds rewrite rules. These are recall gaps of the scanner, not clean results.
- **Usage:** 192 assessments from 189 requests, three shared across equivalent contexts,
  1,659,153 input tokens, zero failures. 57 records stay in Review without a request because
  their blockers have no model-resolvable question. Offline replay was not repeated.

The evidence is in the [DVWA results](../../../.zazz/evaluation/dvwa-results.md#judged-run-after-branch-4).

## Previous report (2026-11-20, command bypass support)

A full static scan of DVWA revision `a1978a2` with scanner `ea8640a` and OpenAI `gpt-6-luna`
produced 247 records across 174 entries. The report presents 144 Confirmed, 39 practice findings,
46 Review (34 needs-review and 12 needs-evidence), and 18 Protected.

- **Answer key:** all 11 keyed positives are Confirmed, and no protected control is a finding.
- **PC-CMD-02 is Protected.** The four records for `vulnerabilities/exec/source/impossible.php`
  (lines 22 and 26, two entries) were one Confirmed and three Review in the previous report. The
  path now cites the `is_numeric` check and states the characters it accepts, and the question
  asks for command text of the request's choosing. Each record keeps a `Hardening:` note: the
  check still admits a line break.
- **Nothing else moved.** The other 243 records have the same status as the previous report. Only
  the 17 command records have a new request.
- **Usage:** 190 assessments from 187 requests, three shared across equivalent contexts,
  1,645,909 input tokens, zero failures. 57 records stay in Review without a request because
  their blockers have no model-resolvable question. All 190 assessments replayed exactly offline.

The evidence is in the
[command bypass support results](../../../.zazz/evaluation/command-bypass-support-results.md#paid-dvwa-run).

## Previous report (2026-11-20, pre-merge for PR #33)

A full static scan of DVWA revision `a1978a2` with scanner `ebf366a` and OpenAI
`gpt-6-luna` produced 247 records across 174 entries. The report presents 145 Confirmed,
39 practice findings, 49 Review (34 needs-review and 15 needs-evidence), and 14 Protected.

The judge completed 190 assessments from 187 requests, including three assessments shared
across equivalent contexts. The scanner kept 57 records in Review because their blockers
have no model-resolvable question. Provider usage was 1,644,037 input tokens with zero
failures. All 190 assessments replayed exactly offline.

All 11 keyed positives were Confirmed. One protected control, PC-CMD-02 at
`vulnerabilities/exec/source/impossible.php:26`, was a false positive against the key.
The results and release decision are in the [PR evaluation](../../../.zazz/evaluation/judge-request-size-reduction-results.md#pre-merge-dvwa-scan).

## Previous report (2026-11-19)

Fresh full scan at the same pin with OpenAI `gpt-6-luna` on the model-assisted evidence resolution
scanner (`50d4a8f`, [results](../../../.zazz/evaluation/model-resolution-results.md)). The reference checkout stayed clean. These are static
source judgments, not runtime exploit confirmation.

- 174 entries, 240 analysis records: **120 Confirmed, 102 Review, 15 Protected, 2 practice, 1 not applicable**.
- 169 requests, 172 completed assessments (3 shared by equivalent entry contexts), 1,751,729 input tokens. No provider failures. 61 records are not sent because their scanner blocker has no question the model could answer.
- **Answer key:** 9 of 10 expected positives found, 1 Review; no keyed control is a finding.
- **One model-resolved finding:** the medium-level file inclusion `vulnerabilities/fi/index.php:36`. The model cited the chain `$_GET['page']` → two `str_replace` calls → `include`, which the scanner verified. Source review confirms it: `....//` becomes `../`, and absolute paths pass.
- The upload page (`upload/source/low.php`) stays Review: `basename()` blocks path traversal, and its real flaw (any file type) is outside our analyzers.
- No Confirmed record comes only from impossible-level code. The earlier false positive `brute/source/impossible.php:90` (a bound PDO `execute()`) is now Protected: the record carries its prepared SQL text.
- 7 shared-render stored-XSS records exceed the 64KB request limit and stay Review without a request.

## Previous report (published 2026-11-17)

Fresh full-tree static analysis of [DVWA](https://github.com/digininja/DVWA) at revision
`a1978a2` (full pin in metadata) with the plain-PHP adapter: server-mapped file entries,
superglobal input facts, include dispatch, and the SQL/command/XSS/path/code/redirect families.
The reference checkout stayed clean during this evaluation.

- 174 entries, 296 analysis records: **107 Confirmed, 39 Review (30 needs-evidence, 9 stored-XSS
  practice), 150 practice, 9 Protected**.
- 292 completed OpenAI `gpt-6-luna` assessments (2,417,921 input
  tokens); 4 shared-render-sink stored-XSS records exceed the 64KB request wire limit and stay
  needs_review with byte accounting retained. No provider failures.
- Every cataloged required positive of the
  [detection guide](../../../.zazz/evaluation/dvwa-detection-guide.md) is Confirmed — sqli,
  sqli_blind, brute, csrf, exec, xss_r, xss_s (INSERT construction), fi, open_redirect and the
  view_help eval — and no record whose dependency sources are exclusively impossible-level is red.
  Impossible-level controls are sibling paths inside dispatch-merged records with their own
  recorded protections, plus standalone Protected/Review outcomes (upload basename control,
  PDO prepare/bind, numeric address parts; corrected 2026-12-15, the text named escapeshellarg).
- The final run `run-1226915911` replayed 292/292 exactly offline.

Publication replaces only the JSON root with the public sample label and exports HTML/SARIF
offline; the complete JSON/SARIF are stored gzip to stay below hosting file-size limits.
Metadata records the original JSON hash and assessment usage. No target execution; static source
judgments, not runtime exploit confirmation or exhaustive recall. Follow the
[sample reference policy](../reference-policy.md) before reusing these reports.

## Living expectations and limits

The source of truth is the pinned DVWA revision; re-review changed modules and re-pin the guide
before publishing new results. Limits recorded in the 2026-11-17 run: cross-entry
`$_SESSION` write ordering and the `bac_log` `NOW()` column keep three stored reads
origin-unresolved (Review); the four wire-limited stored-XSS render records; captcha's UPDATE
interpolates `md5`-hashed and session-sourced operands (candidate, not a raw request→SQL path);
upload's destination is basename-guarded at every level (Protected/Review, not a Confirmed
vulnerability).
See [PHP support](../../scan/php-support.md) for the adapter's full bounds.
