# Code Scan on seven sample targets: 2026-12-24

[Sample reports](../../docs/samples/README.md) · [The six applications of 2026-12-23](code-scan-runs-20261223.md) ·
[Scanner comparison](../../docs/scan/scanner-comparison.md) · [Earlier sample runs](gemini-sample-runs-20261127.md)

One judged run on each of the seven sample targets whose published report was older than the scanner on `stage`. The reports are on the
[public sample page](https://zazzcode.github.io/zazzles/), together with those of the six applications of 2026-12-23. No scanner code changed.

## What was in scope

- **Goal:** every Code Scan report on the page comes from the current scanner, or its row gives the older date and the reason.
- **Scanner:** `stage` at `676776b3d`, the build of 2026-12-23. The code in `scan/` and `internal/` was the same on `stage` on 2026-12-24.
- **Model:** Google Gemini `gemini-decision-1`. Every record that can be judged was judged.
- **Not run:** VulnPy. Its last scan needed 656 requests, four times as many as all seven here, so its report of 2026-11-27 stays, with that date.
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
- **ThreatByte:** the two uploads are Poor practice now, and the path traversal at one of them is new.
- **Prototype pollution fixtures:** the safe `guarded.ts` is Protected now, and the safe `deny-path.ts` went from Protected to Review.
- **The earlier reports of most of these targets** used OpenAI `gpt-6-luna`, so a difference can come from the model or from the scanner.

## The earlier reports are test data now

20 Go test files in `scan/` and `agent/` read the published reports of November and December 3, and expect their exact records. The eleven files they need moved, unchanged, to
[`scan/testdata/saved-reports/`](../../scan/testdata/saved-reports). Only the paths in the tests changed. So a new report on the page no longer changes a test.

## Limits

- **One run for each target.** The model can answer differently in another run.
- **The verdicts are readings by an AI agent.**

| Agent | Role | Model |
|---|---|---|
| Lead | Runs, scoring, source reading, this page | Opus 5.6 |
