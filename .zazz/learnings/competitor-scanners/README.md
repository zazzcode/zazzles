# Learnings: competitor scanners

What we learned about Semgrep CE, OpenGrep, Bearer and CodeQL from running them for the [scanner comparison](../../../docs/scan/scanner-comparison.md) on
2026-12-22 and 2026-12-23: seven applications that are vulnerable on purpose, and OWASP BenchmarkPython.

## Verdicts

- **Scanners built on rules need rule tuning, and that is a chore nobody wants.** With many rules they find a little more and report far more that is false. With few
  rules they miss more. Finding the balance took a review of 2,977 places in the source. [What it takes](rule-tuning.md#the-chore-behind-the-balanced-numbers)
- **The work does not end.** Rules chosen on some applications are worth less on the next one, and new frameworks and rule versions start it again.
- **Not needing this is a main advantage of Zazzles (owner, 2026-12-23).** A user of Code Scan has no rule set to choose, extend or prune.
  [What supports that, and what does not yet](#why-this-matters-for-zazzles)
- **Even well tuned, they miss most of what is known.** The best of them detects 131 of the 406 known vulnerabilities, and 230 are found by none.
  [Why they miss so much](#why-they-miss-so-much)
- **The false alarms and the misses have the same root:** a rule sees the shape of the code and not what it means in this application.
  [Why so much is false](#why-so-much-is-false)

## The scanners at a glance

**Key:** `Detected vulnerabilities` (`False positives`), seven applications together, 406 known. CodeQL covers five of them, with 365 known.

| Scanner | All rules | Balanced | Tuning it needed |
|---|---:|---:|---|
| Semgrep CE | 128 (797) | 121 (104) | 1,592 rules collected, 32 names switched off, test files left out |
| OpenGrep | 137 (800) | 131 (113) | The same work, with 31 of the 32 names shared, and 203 rules changed so that they follow values between files |
| Bearer | 98 (772) | 93 (121) | 23 rule files written or changed, 11 rules switched off, test files left out |
| CodeQL, out of the box | 74 (73) | | None |
| CodeQL, tuned | 94 (195) | 92 (62) | Another configuration and audit queries added, 14 queries switched off, test files left out |

## Why they miss so much

Known vulnerabilities by what a scanner has to understand, with the balanced rules:

| What has to be understood | Known | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned | Any of them |
|---|---:|---:|---:|---:|---:|---:|---:|
| Input reaches a dangerous call: SQL, commands, paths, HTML and similar | 191 | 90 | 100 | 76 | 69 | 74 | 135 |
| Who may read or change what: access control, mass assignment | 60 | 0 | 0 | 0 | 0 | 2 | 2 |
| Everything else: settings, secrets, login, exposure, logs, business rules | 155 | 31 | 31 | 17 | 5 | 16 | 39 |
| **Total** | **406** | **121** | **131** | **93** | **74** | **92** | **176** |

- **Half of the known weaknesses are not a dangerous call.** Often something is missing: an owner check, a limit on login attempts, a log entry. There is no line that a
  pattern can match, and only the purpose of the application says that the check should be there. That explains 2 of 60.
- **On their own ground each finds only about half at best.** Together they find 135 of 191, and none finds more than 100. They miss different ones, because
  each knows other frameworks and calls.
- **Framework knowledge has to be on a list.** Without a rule for how a framework hands over a request, there is no input to follow. Bearer needed new
  rules for Flask, FastAPI and Next.js for this reason, and CodeQL out of the box found none of the 13 in OopsSec Store, a Next.js application.
- **The value gets lost on the way.** Semgrep CE follows it inside one function. OpenGrep, with the same rules, also follows it between functions and files and finds
  10 more.
- **Templates and stored values are hard.** 18 of 43 cross-site scripting weaknesses are found by none: the value is written in one place and shown in another.

The table is counted by [choose-balanced-rules.py](../../evaluation/choose-balanced-rules.py), which lists the kinds of each group. CodeQL has no result for the 41 known
vulnerabilities of the two PHP applications. The reasons are our reading of it and of the source, and were not tested one by one.

## Why so much is false

From the reasons that the review gave for each place, with all rules on ([full table](rule-tuning.md#why-results-were-false-with-all-rules-on)):

- **The rule reports a kind of code and not an attack.** No outside value gets there at 290 of the 797 false places of Semgrep CE. The rule never asked.
- **A check or an escape already stops it,** at 123 places of Semgrep CE and at 52 of the 73 of CodeQL out of the box. This is the main reason for a scanner that does
  follow values: it sees that input arrives, but not that the project's own check makes it safe.
- **A name is taken for a secret.** 509 of Bearer's 772: a made-up password in a test, or a log line that holds no personal data.
- **The code never runs, or is a test.** 255 of Semgrep CE's 797: example snippets, tests and developer scripts.
- **Noisy rules look like good ones.** The vendors' labels for confidence and severity did not separate them.

**So more rules cannot fix it.** A wider rule finds more and reports more that is safe, and a narrower rule does the opposite. Doing better on both needs
a judgment of what the code means in this application.

## Semgrep CE

- **What it is:** the free edition of Semgrep. It matches patterns in the code, and some rules follow a value inside one function. Everything depends on the rules.
- **Good at:** many languages and file types, Docker and configuration files included. Easy to install, and rules are easy to read.
- **Weak at:** values that pass between files. Most of its noise came from rules that report a kind of code, and not an attack: `detect-object-injection` alone was false
  at 368 places and detected nothing.
- **Tuning:** the most of all four. The choice of rule packs decides the result: 54 (51) with one pack, 128 (797) with all rules.
- [How to run it](../../evaluation/semgrep-ce-cheat-sheet.md)

## OpenGrep

- **What it is:** a community fork of Semgrep CE that runs the same rules and adds analysis between functions and files.
- **Good at:** the most detections of all. With the same rules it detects 9 more than Semgrep CE with all rules and 10 more when balanced, because it follows values between files.
- **Weak at:** the same noise as Semgrep CE, since the rules are the same. Its own rule collection was last changed in January 2025 and found less than Semgrep's packs.
- **Tuning:** the same as Semgrep CE. Following values between files also has to be switched on in each rule.
- [How to run it](../../evaluation/opengrep-cheat-sheet.md)

## Bearer

- **What it is:** a scanner for security and privacy that follows values from input to a dangerous call.
- **Good at:** few false alarms on OWASP BenchmarkPython, 31 where the others have 110 to 184. It is the best on OopsSec Store, with 10 of 13.
- **Weak at:** frameworks that its rules do not know. It also reports a lot about logs and passwords: one rule about log lines was false at 392 places.
- **Tuning:** needs rule writing, not only rule choice. No useful collection from others was found. Its default of skipping test files should stay on.
- [How to run it](../../evaluation/bearer-cheat-sheet.md)

## CodeQL

- **What it is:** GitHub's scanner. It turns the code into a database and follows values through the whole program with queries.
- **Good at:** a fair result without any tuning, 74 (73), and the best of all on vulnapp-python, 28 of 55 when tuned.
- **Weak at:** PHP, which it cannot analyze, and the two JavaScript applications: 10 of 75 and 0 of 13 out of the box.
- **Tuning:** more queries bring 20 more detections. They also raise the places that are true but harmless from 30 to 446, and somebody has to read them. 384 stay after balancing.
- [How it was set up](../../evaluation/scanner-test-configuration.md#codeql)

## Why this matters for Zazzles

A rule says what code looks dangerous. It cannot say whether this project's own check stops the attack, so somebody has to tune the rules or read the results. Code Scan splits
the work differently: the scanner records facts, and a decision model judges what they mean
([how it differs](../../../README.md#how-code-scan-differs-from-traditional-sast)). The user gets no rule set to tune.

**What supports it.** In the [runs of November](../../../docs/scan/scanner-comparison.md#earlier-runs-with-code-scan), on four applications with 129 known vulnerabilities:

| Scanner | Detected (false positives) |
|---|---:|
| Code Scan, Gemini | 99 (4) |
| Semgrep CE | 40 (93) |
| Bearer | 33 (73 and two grouped rules) |

The table supports that Code Scan found more with fewer false alarms and without a rule set to choose. It does not measure how much tuning work a user saves.

**What it does not show yet**

- **The November comparison favors Code Scan.** Its answer keys were written to evaluate Code Scan. The false positives are lower bounds, and the agent that ran
  the comparison also reviewed them. With the other decision model, gpt-6-luna, Code Scan had 9 false positives and not 4.
- **Semgrep CE and Bearer were not balanced in November** and had fewer rules, so their rows there are not their best setup.
- **Code Scan ran on six of the seven applications of December,** on 2026-12-23, and its false positives had the same kind of review: [results](../../evaluation/code-scan-runs-20261223.md).
- **We developed Code Scan with these samples,** so its numbers on them are favorable too.
- **The work is ours instead of the user's.** Some operations still need a library or framework that the scanner knows, and its questions to the model are measured and
  improved by us. [How we try to need less of that](../detection-generalization/README.md)
- **It has its own costs:** a decision model has to be called, its answers can vary, and it covers fewer languages and kinds of weakness than these scanners.

## Read more

| You want to | Read |
|---|---|
| Know which rules were noise, how the balanced rules were chosen and how firm that is | [Rule tuning](rule-tuning.md) |
| Repeat the runs | [Test configuration](../../evaluation/scanner-test-configuration.md) |
| See the results with all rules on | [Run record](../../evaluation/scanner-runs-20261222.md#known-vulnerabilities-found) |
| See every reported place with its verdict | [false-positive-review-20261222.json](../../evaluation/false-positive-review-20261222.json) |
| See every rule switched off and every detection lost | [balanced-rules-20261223.json](../../evaluation/balanced-rules-20261223.json) |
