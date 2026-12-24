# Test configuration of the scanner comparison

How each scanner was set up for the [runs of 2026-12-22](scanner-runs-20261222.md), so that anyone can repeat or question
them. Guides with commands: [Semgrep CE](semgrep-ce-cheat-sheet.md), [Bearer](bearer-cheat-sheet.md),
[OpenGrep](opengrep-cheat-sheet.md). [Answer keys](answer-keys.md)

## The setups

Semgrep CE, OpenGrep and Bearer were tuned with more free rules and stronger analysis, to show what each can reach without
paying. CodeQL is shown twice: as GitHub sets it up, and tuned.

One setup was used for all applications. Rules were chosen by language and purpose, never by what an answer key holds.
**The tuned setups were made after a first run was scored.** They are not what a new user gets.

| Scanner | Setup |
|---|---|
| Semgrep CE 1.183.0 | 1,592 community rules |
| OpenGrep 2.2.0 | The same 1,592 rules, with cross-file analysis for all 203 taint rules |
| Bearer, source build `a7a87529` | Official rules `82c335f` plus rules written here for Flask, FastAPI, Next.js, PHP and Symfony input |
| CodeQL 2.27.7, out of the box | GitHub default setup, `security-extended` suite |
| CodeQL 2.27.7, tuned | GitHub Security Lab's configuration for vulnerable sample apps, plus its audit rules |

No paid edition, login or vendor cloud analysis was used, except that CodeQL ran on GitHub's free runners for public
repositories. Semgrep Pro and Bearer Pro would probably find more.

**Since 2026-12-23 the published numbers use fewer rules and no test files.** The rules below were all on, and test files included, in the runs of 2026-12-22.
Then test files were left out and the rules that were mostly false were switched off: 32 names each for Semgrep CE and OpenGrep, 31 of them shared, 11 for Bearer and 14 for tuned CodeQL.
[How they were chosen](scanner-runs-20261222.md#balanced-rules) · [The list](balanced-rules-20261223.json). To repeat it, remove those names from the Semgrep and
OpenGrep rule file, and pass them to Bearer with `--skip-rule`. A name can stand for several rules of different sources: 37 rules go, and 1,555 stay, in both rule files.

## The same for every scanner

- **Applications:** seven, each at a fixed revision, unmodified and not installed or built. For vuln-django-play-plus the scanners got
  its source export, which leaves out the key, tests and documentation. Revision and clean state were
  checked before and after every local run.
- **Left out:** `node_modules`, `vendor`, `.github`, `dist`, `build`, `var`, `.next`, `test-results`, `*.min.js` and one
  copy of three.js. Test files were scanned. CodeQL used its own exclusions instead.
- **Scoring:** the same [counting rules](comparison-results.md#counting-rules) and keys. A result counts when the file and
  the kind of weakness match and it is at most three lines away.
- **Kinds were matched by what a rule detects.** Eight rule names were added to the [matcher](match-scanner-results.py) for
  these runs, because it did not know them. Each one only adds found rows.

  | Rule name | Helps | Rows it adds |
  |---|---|---|
  | `node_ssrf` | Semgrep CE, OpenGrep | `JS-SSRF-01`. For OpenGrep also `OOPS-SSRF-01` |
  | `non-literal-fs-filename` | Semgrep CE, OpenGrep | `JS-PATH-02` |
  | `express_lfr` | OpenGrep | `JS-PATH-03` |
  | `insecure-document-method`, `insecure-innerhtml` | Semgrep CE, OpenGrep | `OOPS-XSS-01` |
  | `lang_logger`, in place of `logger_leak` | Bearer | `OOPS-LOG-01`, `OOPS-LOG-02` |
  | `WarnSystemExec`, `WarnCryptoFunc` | Semgrep CE, OpenGrep | None: other rules already match those rows |
- **vuln-django-play-plus** is matched by CWE instead: [how](scanner-runs-20261222.md#how-vuln-django-play-plus-was-scored).
- **OWASP BenchmarkPython** is an eighth target with the same setups and its own scoring:
  [how](scanner-runs-20261222.md#owasp-benchmarkpython).

## Semgrep CE

| Item | Value |
|---|---|
| Version | 1.183.0 from Homebrew. 1.190.0 was current |
| Rules | See [the wide rule set](#the-wide-rule-set) |

| Option | Why |
|---|---|
| `--oss-only`, `--metrics=off` | Free engine only, and nothing sent to the vendor |
| `--x-ignore-semgrepignore-files` | Test folders are skipped by default |
| `--max-target-bytes 0` | Files over 1 MB are skipped by default |
| `--timeout 30 --timeout-threshold 0` | By default a rule stops after 5 seconds and a file is dropped after three timeouts |

## OpenGrep

| Item | Value |
|---|---|
| Version | 2.2.0 release binary, SHA-256 `d7883ca8…f26618`, equal to GitHub's digest. The signature was not checked |
| Rules | The wide rule set, with `taint_interfile: true` added to each of its 203 taint rules |

The options are Semgrep's, plus `--taint-intrafile` (follows values between functions of a file) and `--enable-interfile`
(follows values between files). OpenGrep has no `--oss-only` or `--metrics`, and it ran without `--timeout-threshold 0`: no rule
timed out. `--enable-interfile` works only for rules that ask for it, which is why the flag was added. The 10 taint rules that carried
Semgrep's `interfile` option have `taint_interfile` in its place, because OpenGrep rejects a rule with both. Nothing else in a rule was changed.

**OpenGrep's own rules are not in the tables.** Its repository was last changed on 2025-01-26. In a first run they
found 12 known weaknesses in Juice Shop where a set of 28 Semgrep packs found 19, 3 in OopsSec where the packs found 2, and as many
as the packs in DVWA and VulnerableSymfony.

## The wide rule set

| Source | Revision | Licence | Rules kept |
|---|---|---|---:|
| Semgrep's public registry, `https://semgrep.dev/c/r/all` | 2026-12-22, SHA-256 `97fd0c93…` | Set by each rule | 1,545 |
| [elttam](https://github.com/elttam/semgrep-rules) | `24426856` | MIT | 35 |
| [Kondukto](https://github.com/kondukto-io/semgrep-rules) | `e5d44652` | No licence file seen | 7 |
| [Patched](https://github.com/patched-codes/semgrep-rules) | `1118d798` | MIT | 3 |
| [GitLab](https://gitlab.com/gitlab-org/security-products/sast-rules) | `33f1b38c` | GitLab's | 2 |

- **Kept:** rules for JavaScript, TypeScript, Python, PHP, HTML, Docker, YAML, JSON, Terraform, shell and plain text that are
  marked as security or name a CWE. Exact copies were dropped.
- **Checked and not needed:** Trail of Bits' rules (`31390b3a`) are already in the registry. Six smaller collections added
  nothing for these languages.
- **Built by** [build-wide-rules.py](build-wide-rules.py). SHA-256 of the result: `042404d7…` for Semgrep, `6b73e2cd…` for
  OpenGrep. Rule text is not in this repository because of its licences.
- **Commands:** [Semgrep CE](semgrep-ce-cheat-sheet.md#scan-an-app) and [OpenGrep](opengrep-cheat-sheet.md).

## Bearer

| Item | Value |
|---|---|
| Version | Built from source at `a7a87529`, six commits after v2.1.3 |
| Official rules | [bearer-rules](https://github.com/Bearer/bearer-rules) at `82c335f`, the newest |
| Added | 5 new and 18 changed rule files, written for this comparison. SHA-256 of their checksum list: `81eb5f73…` |

The options, with reasons, are in the [guide](bearer-cheat-sheet.md#scan). Test files, ignored files and paths with `..` were included.

**Why rules were written.** No useful third-party pack was found. The official rules know the input of Django, Express and AWS
Lambda, but not of Flask, FastAPI or Next.js, so they had little input to follow in those applications.

| Added | What |
|---|---|
| Flask, FastAPI, Starlette | Request attributes, route parameters and body models |
| Next.js | Route handlers, `next/headers`, page parameters, API handlers and `getServerSideProps` |
| PHP, Symfony | More superglobals, `php://input`, request bags, uploads, forms, and controllers that extend a class |
| SQL calls | sqlite3, psycopg 3, asyncpg, SQLAlchemy, Prisma, better-sqlite3, PDO, mysqli and Doctrine |
| Safe conversions | `int()`, `parseInt`, `intval` and similar end the path |

- **The author worked blind.** An agent wrote the rules from framework documentation. It read no application source, scanner
  result or answer key, and ran Bearer only on its own examples and Bearer's tests. It had seen the applications' names.
- **Checked:** the rules find all 162 vulnerable lines of the examples and none of the 106 safe ones; the official rules find 4
  and report 2. The examples were written with the rules, so this shows that they work, not how exact they are.
- **Nothing official was removed.** Bearer's own test files give the same findings with and without the additions.
- **One wide rule:** `.execute()`, `.query()` and similar calls count as SQL when the text starts like SQL and holds input, also when
  the library is unknown.
- **Where they are:** `<DEV_ROOT>/zazzcode/zazzles/_test-findings/bearer-rules/20261222-extended/`, with `CHANGES.md` and a full diff.

## CodeQL

| Item | Value |
|---|---|
| Where | GitHub Actions, in six public copies of the applications: [Juice Shop](https://github.com/zazzcode/codeql-juice-shop), [OopsSec](https://github.com/zazzcode/codeql-oss-oopssec-store), [capital](https://github.com/zazzcode/codeql-capital), [vulnapp-python](https://github.com/zazzcode/codeql-vulnapp-python), [vuln-django-play-plus](https://github.com/zazzcode/codeql-vuln-django-play-plus), [BenchmarkPython](https://github.com/zazzcode/codeql-benchmark-python) |
| Version | 2.27.7 |
| Out of the box | Code scanning default setup, `security-extended` suite, default threat model |
| Tuned | [`configs/synthetics.yml`](https://github.com/GitHubSecurityLab/CodeQL-Community-Packs/blob/7e4deb801728aa1e22ff411811640e1f610d86da/configs/synthetics.yml) of the CodeQL Community Packs at `7e4deb80`, not modified |

GitHub Security Lab wrote that configuration for the widest coverage of synthetic applications. It runs every built-in security
query, also experimental and low-precision ones, and the community queries, and it treats local input as untrusted. It leaves
out audit queries and test folders.

- `main` of each copy is the unmodified pinned revision, with the application's own workflows turned off. The branch
  `codeql-tuned` adds one workflow file and nothing else.
- **The audit suites ran separately**, from the branch `codeql-audit`, because the Security Lab's `configs/audit.yml` failed: it names
  a Rust suite that does not exist. Only the JavaScript and Python audit suites were loaded, with local input untrusted. The
  tuned column holds the results of both runs.
- **What the audit suites add to the tuned column.** They are our addition to the Security Lab's configuration, and they report
  a risky call whether or not input reaches it.

  | Target | Security Lab configuration alone | With the audit suites, as published |
  |---|---:|---:|
  | vulnapp-python | 27 (7) | 28 (9) |
  | vuln-django-play-plus | 46 (8) | 49 (12) |
  | BenchmarkPython | 239 (156), score 22.1 | 256 (184), score 20.9 |

  The false positives of vulnapp-python and vuln-django-play-plus in this table are only those on code that the key lists as safe, not
  [the full count](scanner-runs-20261222.md#false-positive-review). The detections of Juice Shop, OopsSec Store and capital do not change. On BenchmarkPython the added false positives outweigh the added detections, so
  **the published score of tuned CodeQL is 1.2 lower than that of the Security Lab's configuration alone.**

**CodeQL cannot analyze PHP**, so DVWA and VulnerableSymfony have no result.

## Runs of 2026-12-24 on vuln-nextjs and ThreatByte

Semgrep CE, OpenGrep and Bearer got two more applications, vuln-nextjs at `f5d47de` and ThreatByte at `ede28f2`. The setup is the balanced one of 2026-12-23, not chosen again for these two. Only this one setup ran, so there is no
result with all rules on.

| Scanner | Version | Rules |
|---|---|---|
| Semgrep CE | 1.183.0 | The [wide rule set](#the-wide-rule-set) without the 37 rules (32 names) that are switched off: 1,555 rules. SHA-256 of the file `e7b5257e…` |
| OpenGrep | 2.2.0 | 1,555 rules of the same set, without its own 32 names. `taint_interfile` is on for its 190 taint rules. SHA-256 `1d7eec7f…` |
| Bearer | Source build `a7a87529` | The [official rules and our additions](#bearer), without the 11 that are switched off |

**Do the rules fit the applications?** vuln-nextjs is JavaScript (Next.js, React) and ThreatByte is Python (Flask) with HTML and JavaScript. The rule file for Semgrep CE has 413 rules for Python, 334 for JavaScript and 210 for
TypeScript. By name, 72 are about Express, 43 about Flask and 9 about React. Bearer has our additions for the input of Flask and Next.js.

- **The options** are those of the sections above, with four jobs. The same folders were left out, and test files too: folders named `test`, `tests`, `__tests__`, `cypress`, `e2e` or `testing`, and the files `*.spec.*`, `*.test.*`,
  `test_*.py`, `*_test.py` and `conftest.py`.
- **Which rules are off:** [the list](balanced-rules-20261223.json). The full hashes, options and dates are in the `metadata.json` beside each [saved result](../../docs/samples/README.md#results-of-other-scanners).
- **Nothing was lost:** no error record from Semgrep CE or OpenGrep, and no failed file from Bearer.
- **Discarded:** a first Bearer run, because it got a wrong list of rules to skip. No result of it was used.
- **Two rule names were added to the [matcher](match-scanner-results.py):** `template-unescaped-with-safe` is cross-site scripting, and `B608` is SQL injection. No earlier number changes.
- **CodeQL on ThreatByte** ran on GitHub in our public copy, branch `codeql-comparison` ([run](https://github.com/zazzcode/ThreatByte/actions/runs/51642095830)), with the two setups of [CodeQL](#codeql). None of the 14 switched-off rules
  reported anything there.

**vuln-nextjs again, at `aeae20a`.** The same day all three ran on the current version of the lab, with the same rule files, options and versions. CodeQL ran there too, on GitHub in the lab's own repository, branch `codeql-comparison-main`
([run](https://github.com/zazzcode/vuln-nextjs/actions/runs/51639768587)), with the two setups of [CodeQL](#codeql). For the tuned count the 14 rules of [the list](balanced-rules-20261223.json) are left out afterwards. The saved results
hold them all. OpenGrep has four records there which say that its search between files stopped at a depth of three, one for each of four rules. Semgrep CE has none.

## Files and rules that were lost

| Scanner | Lost |
|---|---|
| Semgrep CE | Juice Shop has 115 error records: 73 rule timeouts and 42 full or partial parse failures. OopsSec has 5, DVWA 2, capital 1 and vuln-django-play-plus 21, all parse failures. The 21 are partial, in HTML templates |
| OpenGrep | Parse failures: 43 in Juice Shop, 21 in vuln-django-play-plus, 2 in DVWA and 1 in OopsSec. It also logs 62 warnings over five applications |
| Bearer | `portal/deps.py` of vulnapp-python and `app/api/routes/authentication.py` of capital failed. Only the debug output says so. Bearer reads no Twig, HTML, Pug or Handlebars files |
| CodeQL | One Python file of capital and two TypeScript files of OopsSec were not read. The tuned setup leaves out test folders |

## Discarded runs

- **OpenGrep, first tuned run:** the script that prepared the rules damaged them, and the scan reported rule errors on all
  six applications. The numbers were thrown away.
- **Bearer, first run:** it skipped paths with `..` in the name, such as Next.js `[...path]` routes. Later runs use
  `--ignore-git`. The reported run is the third, with the added rules.

## Not checked

- **The false positives were reviewed by AI agents that read the source.** Nothing was run, and only the first four applications had a second
  reading. [How it was checked](scanner-runs-20261222.md#false-positive-review).
- **One operator.** One agent (Claude Opus 5.6) led the runs and the scoring. The Python keys were written by a separate agent
  that was given no scanner result. While searching public write-ups it saw one scanner rule name, for `CAP-08`, after it had
  found that row.
