# Code Scan on six samples: 2026-12-23

[Scanner comparison](../../docs/scan/scanner-comparison.md#runs-of-2026-12-22) · [Runs of the other scanners](scanner-runs-20261222.md) ·
[Answer keys](answer-keys.md) · [Counting rules](comparison-results.md#counting-rules)

One judged run of Code Scan on each of six applications, counted by the rules that the other scanners were counted by. Scanner: `stage` at `676776b3d`,
with the decision model Google Gemini `gemini-decision-1`. 750 requests were sent, and none failed or was repeated.

## Results

| Application | Revision | Known | Detected | False positives | Share of known detected | Share of confirmed places that are real | Requests |
|---|---|---:|---:|---:|---:|---:|---:|
| OWASP Juice Shop | `f189f52` | 75 | 44 | 5 | 59% | 88% | 96 |
| OSS OopsSec Store | `2d530ef` | 13 | 13 | 1 | 100% | 94% | 30 |
| DVWA | `a1978a2` | 11 | 11 | 8 | 100% | 86% | 380 |
| VulnerableSymfony | `086f81f` | 30 | 29 | 1 | 97% | 97% | 84 |
| vulnapp-python | `700c477` | 55 | 18 | 0 | 33% | 100% | 45 |
| vuln-django-play-plus | `70ea299` | 201 | 44 | 2 | 22% | 96% | 115 |
| **All six** |  | **385** | **159** | **17** | **41%** | **93%** | **750** |
| **Without vuln-django-play-plus, our own lab** |  | **184** | **115** | **15** | **63%** | **91%** | **635** |
| **Without Juice Shop** |  | **310** | **115** | **12** | **37%** | **94%** | **654** |
| **Without both** |  | **109** | **71** | **10** | **65%** | **92%** | **539** |

**Detected** counts known vulnerabilities and **false positives** counts places (file and line), so the two do not add up.

- **PHP and JavaScript: 97 of 129.** Code Scan was developed on all four of these applications, and their keys were written to evaluate it.
- **Python: 62 of 256.** The other scanners detect 58 to 87 on the same two applications. We used vuln-django-play-plus to develop Code Scan too. vulnapp-python was used least:
  [one change](../specifications/scan/unread-helper-functions.md#other-findings-of-the-measurement) was tried on it on 2026-12-22. It detects 18 of 55 there now, and 16 in a run before that change, which brought one
  of the two.
- **Few false alarms: 17 places in all six.** 211 confirmed places are real. 157 are at a known row, and 54 are not. Without those 54, 90% of the confirmed places are real.
- **The 54 are places, not new weaknesses.** Six are the same unsalted MD5 in six files of DVWA. At least 20 belong to a weakness that a key or its guide describes at another line
  or names without scoring it, such as the medium and high levels of DVWA. None is added to Known or Detected.

[Every detected row, miss and confirmed place](code-scan-found-20261223.json) · [script](score-code-scan.py)

### How it was counted

The rules were written down before the first request was sent. The first review of this page found three that had not been followed.
Five verdicts changed after it, all in DVWA: one to false and four to real. The numbers here are after that.

- **Only a Confirmed finding counts**, as a detection or as a false positive. Review and Poor practice do not. With Poor practice, Juice Shop would have 45 and
  VulnerableSymfony 30, as in the [earlier comparison](scanner-comparison.md#summary), which did count it.
- **A detection** is in the same file, of the same kind and at most three lines from the row. A finding belongs to the nearest row, a safe one included.
- **Ten Juice Shop rows share the line `server.ts:529`.** The route tells them apart.
- **Two rows can share one record.** `CALL-001` main and variant have the same line in the key, so one finding detects both.
- **DVWA:** `XSSR-001` and `XSSS-001` both count through `dvwa/includes/dvwaPage.inc.php:388`, as they did for OpenGrep.
- **A confirmed place outside the key** took its verdict from the [review of 2026-12-22](false-positive-review-20261222.json) when that had one for the same
  kind and calls it real. The others were [read in the source](code-scan-place-review-20261223.json) by two agents that were not told which scanner reported them. The lead
  read the source behind every "false" too.

### What else a reader sees

A report also holds records that are not findings:

| Application | Confirmed | Poor practice | Review | Protected | Not applicable |
|---|---:|---:|---:|---:|---:|
| OWASP Juice Shop | 56 | 2 | 309 | 5 | 7 |
| OSS OopsSec Store | 25 | 0 | 106 | 0 | 0 |
| DVWA | 277 | 47 | 62 | 41 | 8 |
| VulnerableSymfony | 55 | 1 | 3 | 25 | 0 |
| vulnapp-python | 20 | 9 | 123 | 5 | 0 |
| vuln-django-play-plus | 61 | 8 | 138 | 0 | 0 |
| **Total** | **494** | **67** | **741** | **76** | **15** |

Records are counted for each route, so one line can have many: 111 of DVWA's confirmed records are the redirect in one shared function,
`dvwa/includes/dvwaPage.inc.php:604`. Of the 741 records in Review, 619 were never sent to the model. 451 of those are about input validation or outgoing requests.

## Why 226 known weaknesses are missed

| Cause | OWASP Juice Shop | VulnerableSymfony | vulnapp-python | vuln-django-play-plus | Total |
|---|---:|---:|---:|---:|---:|
| No check for that kind of weakness in that language | 23 | 0 | 32 | 106 | **161** |
| There is a check, but no record was made | 6 | 0 | 3 | 21 | **30** |
| Recorded and sent to the model, not confirmed | 1 | 1 | 2 | 13 | **17** |
| Recorded, never sent to the model | 1 | 0 | 0 | 5 | **6** |
| Confirmed, but at the line of the dangerous call | 0 | 0 | 0 | 12 | **12** |
| **Total** | 31 | 1 | 37 | 157 | **226** |

Whether there is a check follows the table of [detection capabilities](../../docs/scan/detection-capabilities.md). The CORS row `JS-X-CONF-05` has none, because the configuration
check leaves CORS out. Input validation counts as no check too, because its records never become a confirmed vulnerability. This concerns four rows: `JS-X-VALID-01`,
`JS-X-VALID-02`, `JS-X-UPLOAD-02` and `VAP-49`.

- **Most misses are missing checks, mainly for Python.** Code Scan has no Python check for access control, mass assignment, configuration, password hashing or information
  exposure. In no language does it have one for hardcoded secrets, login flaws, token checks, race conditions or business rules.
- **The model said "vulnerable" for 9 of the 17 that were sent and not confirmed.** Code Scan did not confirm them because its own evidence was
  incomplete or did not agree with the answer.
  Eight stand in Review and one is a Poor practice. What accepting such answers would add in false positives is in
  [when our rules overrule the model](../learnings/detection-generalization/overruled-answers.md).
- **On vuln-django-play-plus the framework is the most frequent gap.** Of its 46 records that need more evidence, 38 say that Code Scan does not know the framework
  of the route (`framework_unknown`).
- **12 are the weakness of the key, confirmed at another line.** The key names the line where the value is built, and Code Scan reports the call that uses it, more than three
  lines away or in another file. Each was checked in the source. They are not counted, because the rule is the same for every scanner. With them, vuln-django-play-plus would
  have 56 and not 44. The other scanners may have such rows too; that was not counted.

### Every missed row

**OWASP Juice Shop**

- No check for that kind of weakness in that language: `JS-X-UPLOAD-02`, `JS-X-RESET-01`, `JS-X-SECRET-02`, `JS-X-SECRET-03`, `JS-X-CSRF-01`, `JS-X-XXE-01`, `JS-X-JWT-01`, `JS-X-DOS-01`, `JS-X-CRYPTO-01`, `JS-X-AUTH-01`, `JS-X-AUTH-02`, `JS-X-AUTH-03`, `JS-X-AUTO-01`, `JS-X-AUTO-02`, `JS-X-RACE-01`, `JS-X-CONF-05`, `JS-X-LOGIC-01`, `JS-X-LOGIC-02`, `JS-X-LOGIC-03`, `JS-X-LOGIC-04`, `JS-X-VALID-01`, `JS-X-VALID-02`, `JS-SECRET-01`
- There is a check, but no record was made: `JS-X-AUTHZ-09`, `JS-X-AUTHZ-10`, `JS-X-MASS-07`, `JS-X-EXPO-03`, `JS-X-EXPO-04`, `JS-X-CONF-06`
- Recorded and sent to the model, not confirmed: `JS-CODE-02`
- Recorded, never sent to the model: `JS-X-XSS-09`

**VulnerableSymfony**

- Recorded and sent to the model, not confirmed: `SYM-XSS-03`

**vulnapp-python**

- No check for that kind of weakness in that language: `VAP-02`, `VAP-04`, `VAP-05`, `VAP-08`, `VAP-09`, `VAP-10`, `VAP-11`, `VAP-12`, `VAP-13`, `VAP-14`, `VAP-15`, `VAP-16`, `VAP-17`, `VAP-18`, `VAP-19`, `VAP-20`, `VAP-21`, `VAP-22`, `VAP-23`, `VAP-24`, `VAP-35`, `VAP-38`, `VAP-39`, `VAP-40`, `VAP-41`, `VAP-48`, `VAP-49`, `VAP-50`, `VAP-52`, `VAP-53`, `VAP-54`, `VAP-55`
- There is a check, but no record was made: `VAP-26`, `VAP-29`, `VAP-51`
- Recorded and sent to the model, not confirmed: `VAP-33`, `VAP-37`

**vuln-django-play-plus**

- No check for that kind of weakness in that language: `ACC-001` (main, variant), `ACC-002` (main, variant), `ACC-003` (main, variant), `ACC-004` (main, variant), `ACC-005` (main, variant), `ACC-006` (main, variant), `ACC-007` (main, variant), `ACC-008` (main, variant), `ACC-009` (main, variant), `ACC-009-COOKIE` (variant), `AUTH-001` (main, variant), `AUTH-002` (main, variant), `AUTH-003` (main, variant), `AUTH-004` (main, variant), `AUTH-005` (main, variant), `AUTH-006` (main, variant), `AUTH-007` (main, variant), `AUTH-008` (main, variant), `AUTH-009` (main, variant), `AUTH-010` (main, variant), `AUTH-011` (main, variant), `AUTH-012` (main, variant), `CONF-001` (main, variant), `CONF-002` (main, variant), `CONF-003` (main, variant), `CONF-004` (main, variant), `CONF-005` (main, variant), `CONF-006` (main, variant), `DATA-003` (main, variant), `INFO-001` (main, variant), `INFO-002` (main, variant), `INFO-003` (main, variant), `INFO-004` (main, variant), `LOG-002` (main, variant), `MASS-001` (main, variant), `MASS-002` (main, variant), `MASS-003` (main, variant), `MASS-004` (main, variant), `ORIG-008`, `ORIG-009`, `ORIG-010`, `ORIG-011`, `ORIG-012`, `ORIG-013`, `ORIG-014`, `ORIG-015`, `ORIG-016`, `ORIG-017`, `ORIG-018`, `ORIG-019`, `ORIG-020`, `ORIG-021`, `ORIG-024`, `ORM-001` (main, variant), `ORM-002` (main, variant), `ORM-003` (main, variant), `ORM-004` (main), `ORM-005` (main), `OUT-001` (main, variant), `RACE-001` (main, variant), `TEXT-001` (main, variant), `TPL-002` (main, variant)
- There is a check, but no record was made: `CMD-003` (main), `CODE-001` (variant), `CVE-001` (main, variant), `DATA-002` (variant), `FILE-003` (main, variant), `HTML-001` (main, variant), `HTML-002` (variant), `HTML-009` (main), `HTML-010` (main), `NAV-001` (variant), `ORIG-006`, `ORIG-007`, `ORIG-022`, `ORIG-023`, `SQL-004` (variant), `SQL-005` (variant), `TPL-001` (main, variant)
- Recorded and sent to the model, not confirmed: `CALL-002` (variant), `CALL-004` (main), `FILE-001` (variant), `FILE-004` (main), `FILE-005` (main), `FILE-006` (main), `HTML-003` (variant), `HTML-006` (main), `LOG-001` (main, variant), `NAV-004` (main), `NET-001` (variant), `NET-002` (variant)
- Recorded, never sent to the model: `CMD-001` (variant), `CMD-002` (main, variant), `FILE-002` (variant), `TPL-003` (variant)
- Confirmed, but at the line of the dangerous call: `FILE-001` (main), `HTML-004` (main, variant), `HTML-006` (variant), `NET-002` (main), `ORIG-002`, `ORIG-004`, `SQL-001` (variant), `SQL-006` (main, variant), `SQL-008` (variant), `SQL-013` (main)

## Every false positive

| Application | Place | Reported as | Why it is false | Proof |
|---|---|---|---|---|
| OWASP Juice Shop | `data/static/codefixes/dbSchemaChallenge_1.ts:5` | sql | The file is shown as text and never runs | `routes/vulnCodeFixes.ts:30` |
| OWASP Juice Shop | `data/static/codefixes/dbSchemaChallenge_3.ts:11` | sql | The file is shown as text and never runs | `routes/vulnCodeFixes.ts:30` |
| OWASP Juice Shop | `data/static/codefixes/unionSqlInjectionChallenge_1.ts:6` | sql | The file is shown as text and never runs | `routes/vulnCodeFixes.ts:30` |
| OWASP Juice Shop | `data/static/codefixes/unionSqlInjectionChallenge_3.ts:10` | sql | The file is shown as text and never runs | `routes/vulnCodeFixes.ts:30` |
| OWASP Juice Shop | `lib/utils.ts:117` | path | The file name comes only from the configuration of the operator | `lib/startup/customizeApplication.ts:85` |
| OSS OopsSec Store | `app/api/vcs/[[...path]]/route.ts:101` | xss | Only paths that exist in the built-in repository are printed | `app/api/vcs/[[...path]]/route.ts:86` |
| DVWA | `dvwa/includes/DBMS/PGSQL.php:66` | sql | The only include of the file is commented out | `setup.php:26` |
| DVWA | `dvwa/includes/dvwaPage.inc.php:604` | redirect | Every target is fixed, except for a request header that an attacker cannot put into the browser of another person | `dvwa/includes/dvwaPage.inc.php:165` |
| DVWA | `login.php:47` | sql | The name is escaped and quoted, and the password is a hash | `login.php:22` |
| DVWA | `vulnerabilities/api/help/help.php:39` | xss | An attacker cannot choose the server name in the browser of another person. This rests on browsers and the web server, not on a check in the code | `vulnerabilities/api/help/help.php:39` |
| DVWA | `vulnerabilities/api/src/UserController.php:295` | xss | The answer is JSON and is sent as JSON | `vulnerabilities/api/public/index.php:12` |
| DVWA | `vulnerabilities/bac/source/medium.php:29` | sql | Only digits pass, and the value is quoted | `vulnerabilities/bac/source/medium.php:14` |
| DVWA | `vulnerabilities/xss_s/source/high.php:19` | sql | Both values are escaped and quoted | `vulnerabilities/xss_s/source/high.php:15` |
| DVWA | `vulnerabilities/xss_s/source/medium.php:19` | sql | Both values are escaped and quoted | `vulnerabilities/xss_s/source/medium.php:15` |
| VulnerableSymfony | `config/packages/security.yaml:5` | weak-hash | No code asks for this password hasher. The application does use MD5, at other lines | `src/Entity/User.php:13` |
| vuln-django-play-plus | `polls/views.py:61` | xss | No route leads to this function | `polls/urls.py:12` |
| vuln-django-play-plus | `reports/views.py:31` | sql | The callers that reach this line use constant SQL. The two routes that it was confirmed for run line 29, which is weak | `reports/views.py:28` |

The five in Juice Shop are new: the reports of the [earlier runs](scanner-comparison.md#summary) have no record at these places. Those reports already confirmed `security.yaml:5`, `PGSQL.php:66` and `help.php:39`, which were
not counted as false then. The first two had been read as real.

By reason: 7 are in code that never runs or is never used, 6 are already stopped by a check or an escape, 2 get no outside value, and 2 rest on what an attacker can make a browser send.

**Counting by place hides two more.** `portal/services/storage.py:9` in vulnapp-python is a real weakness through `POST /documents/upload`. Code Scan also confirmed it for `POST /search/avatar` and
`/search/avatar/v2`, which the key lists as safe because the file name is built from the user's id. The place counts as detected, for Code Scan as for the others.
Only routes that a key lists as safe were checked for this.

## Limits

- **One run for each application.** The model can answer differently in another run.
- **capital and BenchmarkPython were not run.**
- **It is not the same cost.** The other scanners are free and run offline. Code Scan calls a paid model.
- **The verdicts are readings of the source by AI agents.** Nothing was run. 9 of the 50 claims were decided with low certainty.
- **Four "real" places have no attack by our own reading.** At `vulnerabilities/view_source_all.php:14`, `:18`, `:22` and `:26` of DVWA the request chooses the folder, but only files that the page shows
  on purpose can be reached. They count as real because the review of 2026-12-22 called the same claim of Bearer real. If they were false, Code Scan would have 21 false positives and not 17, and 91% real.
  Bearer would have four more too.
- **Six more were decided with low certainty:** two as false, `dvwa/includes/dvwaPage.inc.php:604` in DVWA and `security.yaml:5` in VulnerableSymfony, and four as real:
  `php.ini:5` and `dvwa/includes/dvwaPage.inc.php:460` in DVWA, and the script claims at `src/Controller/LocalController.php:63` and `:101` in VulnerableSymfony.
- **Three "real" places are doubtful.** `discussion/certificates.py:22` and `discussion/invitations.py:22` and `:30` send HTML back unescaped, but only from form data that Django protects against
  other sites. The other scanners got "real" at the same lines.
- **Not everything was blind.** For vuln-django-play-plus, a search of one reader printed lines of the answer key. The lead read that reader's two "false" places there again.
  The lead had seen part of that key before the judged runs. No rule of the scanner was changed from it.
- **The full reports are [published samples](../../docs/samples/README.md) since 2026-12-24.** Every confirmed place and every known row is in the data file.

| Agent | Role | Model |
|---|---|---|
| Lead | Runs, scoring, check of the false verdicts, this page | Opus 5.6 |
| Two readers | Verdicts for 50 claims, without the name of the scanner | Opus 5.6 |
| Three reviewers | Three reviews in a row; the first recounted with a separate script | Opus 5.6 |
