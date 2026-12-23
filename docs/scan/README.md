# Code Scan user documentation

[Zazzles documentation](../README.md) · [Code Scan module](../../scan/README.md) · [Project introduction](../../README.md)

**Code Scan** (`scan/`) reads JavaScript, TypeScript, Python and PHP source and reports security
weaknesses, poor practices, open questions and protections. The scanner records evidence for one
security question about one operation at a time, a decision model answers closed questions about that
evidence, and scanner rules check the answers and set the result. Without a decision model you get
the evidence and what the scanner's own rules settle.

| Question | Answer |
|---|---|
| What does it detect in my language? | [Weaknesses by language](detection-capabilities.md#vulnerability-families), and [frameworks and entries](detection-capabilities.md#languages-and-entry-points) |
| Why is this in Review? | [How a result is decided](interpreting-results.md#how-a-result-is-decided). The page of each weakness lists its own Review cases |
| How do I run it in CI? | [Run in CI or on a schedule](../automation.md) |
| How do I change a detector? | [Decide: change, bind, add a form, or create](../../.zazz/standards/analyzers.md#decide-change-bind-add-a-form-or-create) |

## Run a scan

| Guide | What it covers |
|---|---|
| [Getting started](getting-started.md) | Requirements, building the scanner and local settings |
| [Running scans](running-scans.md) | Output folders, choosing entries and weaknesses, requirements, run manifests, offline use, speed and every flag |
| [Decision models](decision-models.md) | Providers, keys, request rates, cost, and what happens when requests fail |
| [CI reports](ci.md) | Keeping the report files of a build. The full guide is [Run in CI or on a schedule](../automation.md) |

## Read and use the result

| Guide | What it covers |
|---|---|
| [Interpreting results](interpreting-results.md) | What each result means, how it was decided, the model's answers, what to do, and the HTML report |
| [Where each problem is shown](interpreting-results.md#where-each-problem-is-shown) | The one place in the report where each problem is shown with all its records: settings, shared code and middleware, or its entry, and what links to it |
| [Shared code and middleware](interpreting-results.md#shared-code) | Functions that two or more entries reach, their problems and the list of callers with each one's own result. Registered functions, such as middleware, with the lines that hand them over |
| [Glossary](glossary.md) | Short meanings of the labels and words in a report |
| [Sample reports](../samples/README.md) | Nine project repositories, five saved Code Scan reports and how to verify a finding |
| [Saved evidence for remediation](../agent/code-scan-evidence.md) | Inspecting, comparing and verifying saved runs with `remediate` |
| [Rescan one caller](running-scans.md#rescan-one-caller-during-a-repair) | Scanning one route or resolver while you repair it |
| [Saved findings JSON](findings-schema.md) | The fields of `findings.json` and `scan-run.json`, for tools that read them |

## Coverage

- [How Code Scan works](how-it-works.md) follows one finding from the source to the result. Its
  [topic pages](how-it-works.md#topics) say how each part works, what it does well and where its limits are: entries, middleware, values, the decision
  model and settings.
- [Detection capabilities](detection-capabilities.md) lists the weaknesses with their languages, CWE
  and family name. Each has a page with what is recorded, what stays in Review and what is not covered.
- [Node.js servers](analysis/node-inputs.md), [Next.js](nextjs-support.md), [Python](python-support.md),
  [PHP](php-support.md) and [Symfony](symfony-support.md) list the entries and request values that are read
  and the limits.
- [Protection forms](protection-forms.md) lists, for JavaScript and TypeScript only, which repairs a
  rescan records as protection, which ones the decision model judges and which ones it does not recognize.
- [Scanner comparison](scanner-comparison.md) scores Code Scan, Semgrep CE, Bearer, OpenGrep and CodeQL on sample
  applications, in runs of 2026-11-24 to 2026-12-22, and says what the numbers do not show. The records behind
  it are in the [evaluation folder](../../.zazz/evaluation/).

## Change it

- [Analyzer standard](../../.zazz/standards/analyzers.md): when to change, bind, extend or create an
  analyzer, and what each needs.
- [Analysis rules](analysis/README.md): the questions, evidence and outcomes of each weakness.
- [Architecture](../../.zazz/architecture/README.md): how a scan runs, and which package does what.
- [Technical approach](../technical-approach.md): why it works this way, and
  [why detection is general](../technical-approach.md#generalize-detection) instead of a list of libraries.
- [Contributing](../contributing.md): setup, tests and pull requests.
  [Remediation philosophy](../philosophy.md): how repairs preserve behavior and existing protection.
