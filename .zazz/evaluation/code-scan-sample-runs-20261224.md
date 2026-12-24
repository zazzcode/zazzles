# Code Scan on eight sample targets: 2026-12-24

[Sample reports](../../docs/samples/README.md) · [The six applications of 2026-12-23](code-scan-runs-20261223.md) ·
[Scanner comparison](../../docs/scan/scanner-comparison.md) · [Earlier sample runs](gemini-sample-runs-20261127.md)

One judged run on each of the seven sample targets whose published report was older than the scanner on `stage`, and one on [capital](#capital), which had no published report. The reports are on the
[public sample page](https://zazzcode.github.io/zazzles/samples.html), together with those of the six applications of 2026-12-23. No scanner code changed.

## What was in scope

- **Goal:** every Code Scan report on the page comes from the current scanner, or its row gives the older date and the reason.
- **Scanner:** `stage` at `676776b3d`, the build of 2026-12-23. The code in `scan/` and `internal/` was the same on `stage` on 2026-12-24.
- **Model:** Google Gemini `gemini-decision-1`. Every record that can be judged was judged.
- **Not run:** VulnPy. Its last scan needed 656 requests, more than three times as many as all eight here, so its report of 2026-11-27 stays, with that date.
- **Accepted when:** every number on the page is in a saved file, no published file has a local path, and two reviews and CI are done.

## Results

| Target | Revision | Entries | Records | Vulnerable | Exposed | Poor practice | Protected | Review | Known found | Requests |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| ThreatByte | `ede28f2` | 24 | 66 | 6 | 0 | 3 | 44 | 13 | 5 of 5 | 62 |
| nodejs-goof | `add14ba` | 20 | 39 | 8 | 2 | 0 | 2 | 27 | 8 of 8 | 23 |
| vulnerable-typescript-app | `7f8b240` | 20 | 29 | 9 | 0 | 0 | 0 | 20 | 7 of 7 | 10 |
| vulnerable-flask-app | `a67cbe5` | 19 | 32 | 11 | 0 | 0 | 1 | 20 | 4 of 4 | 15 |
| python-insecure-app | `b188493` | 1 | 3 | 2 | 0 | 0 | 0 | 1 | 3 of 3 | 2 |
| vuln-nextjs | `f5d47de` | 40 | 57 | 13 | 0 | 0 | 9 | 35 | 13 of 13 | 27 |
| vuln-nextjs, prototype pollution fixtures | `f5d47de` | 26 | 65 | 14 | 0 | 0 | 2 | 49 | 14 of 15 | 21 |
| **Total** |  | **150** | **291** | **63** | **2** | **3** | **58** | **165** |  | **160** |

The published report of vuln-nextjs is no longer the one of this table. It is the scan of the [current version](#vuln-nextjs-at-its-current-version).

A count with offline stand-in answers, before the first paid request, gave 159 to 162. No request failed.

- **Known found** uses the short answer key of each sample, not the keys of the [scanner comparison](../../docs/scan/scanner-comparison.md). These keys were written while Code Scan was developed on
  the same applications, so they do not say how it does on other code.
- **No safe control of a key is a finding.** Records outside the keys had no full review.
- **Records in Review are not findings.** Code Scan did not decide them.

## Confirmed outside the keys

The lead read the source at these places. Nothing was run.

| Target | Place | Reported as | Our reading |
|---|---|---|---|
| vulnerable-flask-app | `vulnerable-flask-app.py:51` | Template injection | Real |
| vulnerable-flask-app | `vulnerable-flask-app.py:58`, `:119` | Command injection | Real |
| vulnerable-flask-app | `vulnerable-flask-app.py:59`, `:120` | XSS of the command output | Real |
| vulnerable-flask-app | `vulnerable-flask-app.py:77`, `:129` | Path traversal | Real |
| vulnerable-typescript-app | `src/server.ts:40`, `:41` | Session cookie without `secure` and `httpOnly` | Real |
| ThreatByte | `server/routes.py:264` | Path traversal | Real |
| nodejs-goof | `routes/index.js:71` | The e-mail address of the user in a log, Exposed | Real |
| nodejs-goof | `app.js:80` | Error page with internal details, Exposed | Undecided: on only in development mode, which is the default of Express |
| nodejs-goof | `routes/index.js:313` | XSS | Undecided |

## What changed against the earlier reports

- **Python insecure app:** the template injection at `app/main.py:41` is new. All 3 expected positives are found.
- **ThreatByte:** two more records, both open redirect in Review, at `server/routes.py:256` and `:260`.
- **Vulnerable TypeScript app, one real finding lost:** the password in a log at `src/server.ts:74` was Vulnerable and is in Review now. It is `TS-LOG-01` of the
  [guide](vulnerable-typescript-app-detection-guide.md), not one of the 7 counted. The session cookie at `:40` and `:41` is new, and is `TS-SESSION-01` there.
- **vuln-nextjs:** the safe control `pages/secure/ssrf.js:26` went from Protected to Review.
- **Prototype pollution fixtures:** the safe `guarded.ts` is Protected now, and the safe `deny-path.ts` went from Protected to Review.
- **The earlier reports of most of these targets** used OpenAI `gpt-6-luna`, so a difference can come from the model or from the scanner.

## Three applications in the scanner comparison

[capital](#capital) had no published result. vuln-nextjs and ThreatByte have an answer key too, so they joined the [comparison](../../docs/scan/scanner-comparison.md) with it. All three are
counted like the six of 2026-12-23: only a Confirmed record counts, at most three lines from the row. The comparison now shows vuln-nextjs at [its current version](#vuln-nextjs-at-its-current-version), so the row here is history. [Every row and place](code-scan-found-20261224.json) · [script](score-code-scan.py)

| Application | Known | Detected | False positives | Confirmed places | Records | Confirmed | Poor practice | Protected | Review | Requests |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| capital | 21 | 0 | 2 | 2 | 94 | 2 | 5 | 13 | 74 | 21 |
| vuln-nextjs | 13 | 13 | 0 | 13 | 57 | 13 | 0 | 9 | 35 | 27 |
| ThreatByte | 5 | 5 | 0 | 6 | 66 | 6 | 3 | 44 | 13 | 62 |

With these three, the nine applications had 863 records in Review. 725 were never sent to the model, and 550 of those are about input validation or outgoing requests, server-side request forgery
included. The record of 2026-12-23 counts 451 without that kind, and it would be 454 with it.
With the current vuln-nextjs the numbers are 1,165, 974 and 693.

### capital

**As far as our records show, Code Scan was not developed on it.** The [plan for final checks](../specifications/scan/detection-parity/90-final-validation.md) held it back, and no rule or test of Code Scan names it. So this
is the fairest test in the comparison, and the result is bad: **0 of 21, with 2 false positives.** The application is known now. The next test of this kind needs another one. No rule was changed because of what this scan shows.

**It was not the first scan.** A judged run of 2026-12-22 with an older build, `0a5f60424`, and the same model gave the same 94 records with the same statuses. It was not published. The [key](capital-key.json) was saved five minutes
before that run, by its file time, by an agent that was given no scanner result.

**20 of the 21 are of a kind that has no check in Python:**

| Kind | Known weaknesses |
|---|---|
| Access to records and routes | `CAP-01`, `CAP-05`, `CAP-11`, `CAP-12` |
| Login and passwords | `CAP-02`, `CAP-18`, `CAP-19` |
| Card data in a response, a token in browser storage | `CAP-03`, `CAP-20` |
| No upper limit for a list | `CAP-04` |
| Fields that the request may write | `CAP-06` |
| Settings and containers | `CAP-07`, `CAP-13`, `CAP-21` |
| An old login version that never checks the password | `CAP-09` |
| Security events that nobody records | `CAP-10` |
| Secrets in the code | `CAP-14`, `CAP-15`, `CAP-16` |
| Account enumeration | `CAP-17` |

**One was recorded and not confirmed: the command injection `CAP-08`** at `app/api/routes/debug.py:19`. The code runs a text of the client in a shell when it starts with `uptime`, so `uptime; id` passes. The model answered that the
shell text is vulnerable and that it does not know what the check means. Code Scan's table of such checks has no entry for a test of how a text begins, so the record stays in Review. The table is the same for every language.

**Both confirmed places are false:** SQL text built by formatting at `app/db/migrations/versions/fdf8821871d7.py:237` and `:249`. The functions get only fixed text from the same file, while the server starts. The key lists the place as
safe (`CAP-S04`), and the blind reader came to the same answer.

### Other scanners on vuln-nextjs and ThreatByte

Semgrep CE, OpenGrep and Bearer ran on both on 2026-12-24, with the balanced rules of the comparison. [Setup](scanner-test-configuration.md#runs-of-2026-12-24-on-vuln-nextjs-and-threatbyte)

| Application | Scanner | Results | Places | Detected | False | Real | True, no attack | Missed |
|---|---|---:|---:|---:|---:|---:|---:|---|
| vuln-nextjs | Semgrep CE | 25 | 17 | 10 of 13 | 5 | 10 | 2 | `FS-001`, `REDIR-001`, `SSRF-001` |
| vuln-nextjs | OpenGrep | 26 | 17 | 10 of 13 | 5 | 10 | 2 | `FS-001`, `REDIR-001`, `SSRF-001` |
| vuln-nextjs | Bearer | 19 | 17 | 10 of 13 | 4 | 11 | 2 | `FS-001`, `JS-001`, `REDIR-001` |
| ThreatByte | Semgrep CE | 38 | 31 | 3 of 5 | 15 | 10 | 6 | `TB-XSS-04`, `TB-OUT-01` |
| ThreatByte | OpenGrep | 49 | 40 | 3 of 5 | 16 | 10 | 14 | `TB-XSS-04`, `TB-OUT-01` |
| ThreatByte | Bearer | 8 | 7 | 1 of 5 | 3 | 2 | 2 | `TB-XSS-01`, `TB-XSS-02`, `TB-XSS-04`, `TB-OUT-01` |
| ThreatByte | CodeQL, out of the box | 9 | 9 | 1 of 5 | 4 | 3 | 2 | `TB-XSS-01`, `TB-XSS-02`, `TB-XSS-04`, `TB-OUT-01` |
| ThreatByte | CodeQL, tuned | 68 | 43 | 3 of 5 | 3 | 7 | 33 | `TB-XSS-04`, `TB-OUT-01` |

- **Every place outside the keys was read in the source** by an agent that was not told which scanner reported it. The lead checked every false one. [Every place with its verdict](added-scanner-places-20261224.json)
- **One place that the key calls safe counts as real:** `pages/secure/ssrf.js:26` of vuln-nextjs. Its check compares the address with the `Host` header, which the client can set. Code Scan has it in Review. The lab needs a fix there.
- **Older numbers:** Semgrep CE and Bearer had 7 (3) and 7 (4) on vuln-nextjs in November, with fewer rules. On ThreatByte they had been run on 2026-11-01 and never scored.
- **The key of ThreatByte is short.** It holds only kinds that Code Scan checks, so ThreatByte is not in the total for Python. [With a wider key](#threatbyte-with-a-wider-key)
- **CodeQL on ThreatByte** ran later that day in our [public copy](https://github.com/zazzcode/ThreatByte). A second agent (Opus 5.6) read 14 of its claims without knowing the scanner, and the verdicts of the first reading were kept for the others.
  It reports XSS where a template is rendered, and two such reports count for the known rows in those templates. On vuln-nextjs it ran at the [current version](#vuln-nextjs-at-its-current-version).

### vuln-nextjs at its current version

The owner asked for a second comparison on the lab's `main`, `aeae20a`. It adds 57 MongoDB cases and 7 cookie settings to the 13 known vulnerabilities, so there are 77, and 109 examples labelled safe. The published report is this one.

**Code Scan:** same scanner and model, 168 requests, none failed. 196 entries and 447 records: 73 Vulnerable, 2 Poor practice, 35 Protected, 337 in Review. With it, all runs of this page took 349 requests.

| Scanner | Results | Places | Detected | False | Real | True, no attack |
|---|---:|---:|---:|---:|---:|---:|
| Code Scan | 73 | 66 | 68 of 77 | 3 | 64 | 0 |
| Semgrep CE | 31 | 23 | 12 of 77 | 9 | 12 | 2 |
| OpenGrep | 32 | 23 | 12 of 77 | 9 | 12 | 2 |
| Bearer | 24 | 22 | 11 of 77 | 6 | 14 | 2 |
| CodeQL, out of the box | 16 | 16 | 11 of 77 | 0 | 14 | 2 |
| CodeQL, tuned, without the 14 switched-off rules | 49 with them | 28 | 6 of 77 | 2 | 8 | 18 |

- **Which ones:** the [script](score-vuln-nextjs.py) prints every row and false positive from [every place with its verdict](vuln-nextjs-places-20261224.json).
- **How it is counted:** the key names a route file and no line, so a row is detected when its weakness is reported in that file and the reader called the report real. A report in a shared file counts for the route that
  reaches it. Without this Code Scan has 54 and CodeQL out of the box 10. The same rule adds its third false positive: `lib/workshop/queries.js:4` is real for unsafe routes and false for the safe `workshop/desk/load.js`, so 2 of its 66 places are
  false for every route.
- **Code Scan misses** the 7 cookie settings, for which it made no record, and `MONGO-002` and `MONGO-051`, which it recorded and did not confirm.
- **This is not a neutral test.** The MongoDB cases were read while the MongoDB support was built ([results 19](detection-generalization-results/19.md)).
- **Tuned CodeQL** has `js/path-injection`, `js/request-forgery`, `js/remote-property-injection` and `js/incomplete-sanitization` switched off. They report five known vulnerabilities here, so with them it detects 11.
- **The reader** was an agent (Opus 5.6) that was not told which scanner made a claim. It broke two rules of its brief: it ran one small function on two sample addresses, and it saw two files of the lab with sample inputs. Those files do not
  say which example is safe.
- **Changed after the reading:** a review of the pull request found five verdicts that did not fit our own rules, and the lead changed them. Two passwords that Bearer reports count as real, as in Juice Shop. A CodeQL report in
  `lib/query-tree.cjs:16` counts as real for `MONGO-006`. Two reports of a CodeQL rule that names no weakness count as true without an attack. Bearer had 8 false positives before, and CodeQL out of the box 10 detections.
  The rows of the older version above were not changed. By the same rule Bearer would have 3 false positives there.
- **Labels to fix in the lab:** `pages/api/workshop/people/finder.js` and `pages/secure/ssrf.js` are labelled safe and are not, and neither is `pages/secure/redirect.js`. A report on the first two is counted as real.
- **The prototype pollution fixtures** did not change between the two versions, so their result, 14 of 15, still holds. They are not in the 77.

### ThreatByte with a wider key

A key of [2026-12-15](application-scans-20261215.md) has 21 weaknesses. It is not published. CodeQL was not matched with it. The second and third reviewers matched the other results of 2026-12-24 with it by hand:

| Scanner | Detected of 21 | Which |
|---|---:|---|
| Code Scan | 6 | The 5 of the short key, and the path traversal at `server/routes.py:264` |
| Semgrep CE, OpenGrep | 6 each | SQL injection, two XSS, the MD5 password hash, missing protection against cross-site requests, a container that runs as root |
| Bearer | 3 | SQL injection, the MD5 password hash, debug mode |

The record of 2026-12-15 says 8 of 22 for Code Scan: 5 Confirmed and 3 records of Poor practice, which are not counted here. One of the three, the DOM XSS, is Vulnerable now. The check of that record added one row to the key.

### BenchmarkPython

Not run. A count with offline stand-in answers gives **175 requests**. The owner decides whether it runs.

## The earlier reports are test data now

20 Go test files in `scan/` and `agent/` read the published reports of November and December 3, and expect their exact records. The eleven files they need moved, unchanged, to
[`scan/testdata/saved-reports/`](../../scan/testdata/saved-reports). Only the paths in the tests changed. So a new report on the page no longer changes a test.

## One large pull request

The pull request is over the [size limit](../standards/pr-slices.md). 20 of its counted files are the Go tests in which only the path of a saved report changed, and without them it is under the limit. That move could have
landed alone, before the reports. It stayed in one pull request because the task asked for one, so its text declares a mechanical exception. The owner accepted one pull request on 2026-12-24.

## Limits

- **One run for each target.** The model can answer differently in another run.
- **The verdicts are readings by an AI agent.**

| Agent | Role | Model |
|---|---|---|
| Lead | Runs, scoring, source reading, this page | Opus 5.6 |
| Two blind readers | 4 claims of Code Scan, then 57 and 8 claims of the other scanners | Opus 5.6 |
| Reviewers, one for each pass | Reviews of the pull request, one after the other. The second and third also matched ThreatByte with the wider key | Opus 5.6 |
